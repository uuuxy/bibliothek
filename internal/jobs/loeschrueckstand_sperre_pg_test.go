package jobs

import (
	"context"
	"os"
	"testing"

	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestLoeschRueckstand_KulanzZaehltAbDemEndeDerSperre hält die Lesehistorie der Schülerbücherei
// mit einem Tag Frist fest: Eine Rückgabe oder eine bezahlte Forderung von heute macht Zeilen
// fällig, die älter sind als Frist und Kulanz. Der Wächter darf sie erst anmahnen, wenn der
// Nachtlauf sie einmal in der Hand hatte, muss aber jede Sperre melden, die länger als die
// Kulanz zurückliegt; der Lauf selbst nimmt sie in der nächsten Nacht wie zuvor.
func TestLoeschRueckstand_KulanzZaehltAbDemEndeDerSperre(t *testing.T) {
	adminDSN := os.Getenv(datenbankVariable)
	if adminDSN == "" {
		t.Skipf("%s nicht gesetzt — Test übersprungen", datenbankVariable)
	}
	_, dsn := legeProbeDatenbankAn(t, adminDSN, "kulanzsperre")
	befuelleQuelle(t, dsn)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("Pool: %v", err)
	}
	t.Cleanup(pool.Close)
	muss := func(sql string, argumente ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, argumente...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	muss(`INSERT INTO system_einstellungen (schluessel, wert) VALUES ('lesehistorie_tage', '1')
		ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`)

	var schuelerID string
	if err := pool.QueryRow(ctx, `SELECT id FROM schueler WHERE barcode_id = 'S-DRILL-1'`).Scan(&schuelerID); err != nil {
		t.Fatalf("Probeschüler: %v", err)
	}
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "Der Roman", "Ro Mus")

	// leihe legt eine Ausleihe an, die vor ausgeliehen begann und vor zurueck endete, mit ihren
	// Einträgen CHECKOUT und RETURN von damals (Intervalle als Text, in SQL gerechnet).
	type leihe struct{ exemplar, ausleihe string }
	leiheAn := func(barcode, ausgeliehen, zurueck string) leihe {
		t.Helper()
		l := leihe{exemplar: testdaten.LegeExemplarAn(t, pool, titel, barcode, true, "")}
		if err := pool.QueryRow(ctx, `INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
			VALUES ($1, $2, NOW() - $3::text::interval, NOW() + interval '14 days', NOW() - $4::text::interval) RETURNING id`,
			l.exemplar, schuelerID, ausgeliehen, zurueck).Scan(&l.ausleihe); err != nil {
			t.Fatalf("Ausleihe %s: %v", barcode, err)
		}
		for aktion, vor := range map[string]string{"CHECKOUT": ausgeliehen, "RETURN": zurueck} {
			muss(`INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details, timestamp)
				VALUES ('ausleihen', $1, $2::uuid, 'USER', jsonb_build_object('schueler_id', $3::text), NOW() - $4::text::interval)`,
				aktion, l.exemplar, schuelerID, vor)
		}
		return l
	}
	forderung := func(l leihe) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO schadensfaelle (exemplar_id, ausleihe_id, schueler_id, beschreibung, betrag)
			VALUES ($1, $2, $3, 'Wasserschaden', 12.00) RETURNING id`, l.exemplar, l.ausleihe, schuelerID).Scan(&id); err != nil {
			t.Fatalf("Forderung: %v", err)
		}
		return id
	}

	waechter := repository.NewBetriebszustandAbfragen(pool)
	pruefe := func(fall string, erwartet int) {
		t.Helper()
		if n := rueckstandAlsMap(ctx, t, waechter)["Lesehistorie Schülerbücherei"]; n != erwartet {
			t.Errorf("%s: Wächter meldet %d überfällige Zeilen, erwartet %d", fall, n, erwartet)
		}
	}

	// Vor drei Tagen ausgeliehen, vor einer Stunde zurück: Der Eintrag der Ausleihe ist älter als
	// Frist und Kulanz, aber erst seit der Rückgabe fällig.
	heuteZurueck := leiheAn("B-HEUTE-ZURUECK", "3 days", "1 hour")
	pruefe("heute zurückgegeben", 0)

	// Vor zehn Tagen mit Schaden zurück, die Forderung eben bezahlt: Ausleihe und beide Einträge
	// sind erst seit der Zahlung fällig.
	heuteBezahlt := leiheAn("B-HEUTE-BEZAHLT", "12 days", "10 days")
	muss(`UPDATE schadensfaelle SET ist_bezahlt = true WHERE id = $1`, forderung(heuteBezahlt))
	pruefe("Forderung heute bezahlt", 0)

	// Seit 30 Stunden zurück: Die Nacht dazwischen hätte den Eintrag der Ausleihe nehmen müssen.
	leiheAn("B-GESTERN-ZURUECK", "4 days", "30 hours")
	pruefe("gestern zurückgegeben, keine Nacht gelaufen", 1)

	// Forderung vor 30 Stunden bezahlt: Ausleihe und beide Einträge sind seit einer Nacht fällig.
	gesternBezahlt := leiheAn("B-GESTERN-BEZAHLT", "12 days", "10 days")
	muss(`INSERT INTO schadensfaelle (exemplar_id, ausleihe_id, schueler_id, beschreibung, betrag, ist_bezahlt, aktualisiert_am)
		VALUES ($1, $2, $3, 'Eselsohren', 3.00, true, NOW() - interval '30 hours')`,
		gesternBezahlt.exemplar, gesternBezahlt.ausleihe, schuelerID)
	pruefe("Forderung gestern bezahlt, keine Nacht gelaufen", 4)

	NewZeitplan(pool, repository.NewProtokollAbfragen(pool)).fuehreNaechtlicheDSGVOAus(ctx)
	pruefe("nach dem Nachtlauf", 0)

	// Der Lauf nimmt, was heute fällig wurde, in derselben Nacht wie vorher.
	var traegtCheckout, ausleiheZugeordnet bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit_log WHERE tabelle = 'ausleihen'
		AND aktion = 'CHECKOUT' AND datensatz_id = $1 AND details ? 'schueler_id')`, heuteZurueck.exemplar).Scan(&traegtCheckout); err != nil {
		t.Fatalf("Eintrag lesen: %v", err)
	}
	if traegtCheckout {
		t.Error("heute zurückgegeben: Der Nachtlauf ließ dem Eintrag der Ausleihe den Schüler")
	}
	if err := pool.QueryRow(ctx, `SELECT schueler_id IS NOT NULL FROM ausleihen WHERE id = $1`, heuteBezahlt.ausleihe).Scan(&ausleiheZugeordnet); err != nil {
		t.Fatalf("Ausleihe lesen: %v", err)
	}
	if ausleiheZugeordnet {
		t.Error("Forderung heute bezahlt: Der Nachtlauf ließ der Ausleihe den Schüler")
	}
}
