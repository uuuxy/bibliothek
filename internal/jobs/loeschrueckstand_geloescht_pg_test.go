package jobs

import (
	"context"
	"os"
	"testing"

	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestLoeschRueckstand_GeloeschtesLandesExemplarWartetAufDieNacht: Die Spur eines Buchs des Landes
// hält die lange Frist, solange es das Exemplar gibt. Wird es gelöscht, folgt sie der Frist der
// Schülerbücherei und ist sofort fällig. Der Wächter meldet sie erst, wenn der Nachtlauf sie einmal
// in der Hand hatte; vorher wäre „kritisch“ ein Fehlalarm, samt Mail an die Admins.
func TestLoeschRueckstand_GeloeschtesLandesExemplarWartetAufDieNacht(t *testing.T) {
	ctx, pool, schuelerID := legeLoeschProbeAn(t, "geloeschtland")
	muss := schreiberIn(ctx, t, pool)
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "Atlas", "Erd 1")
	muss(`UPDATE buecher_titel SET ist_lernmittel = true WHERE id = $1`, titel)
	exemplar := testdaten.LegeExemplarAn(t, pool, titel, "B-LAND-WEG", true, "")
	muss(`INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		VALUES ($1, $2, NOW() - interval '12 days', NOW() - interval '11 days', NOW() - interval '10 days')`, exemplar, schuelerID)
	for aktion, vor := range map[string]string{"CHECKOUT": "12 days", "RETURN": "10 days"} {
		muss(`INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details, timestamp)
			VALUES ('ausleihen', $1, $2::uuid, 'USER', jsonb_build_object('schueler_id', $3::text), NOW() - $4::text::interval)`,
			aktion, exemplar, schuelerID, vor)
	}

	pruefe := func(fall string, erwartet int) {
		t.Helper()
		pruefeLesehistorie(ctx, t, pool, fall, erwartet)
	}
	pruefe("vor dem Löschen", 0)

	loescheMitBuchzeile(muss, exemplar, "B-LAND-WEG", "Atlas", mitteltopf.Land)
	pruefe("eben gelöscht", 0)

	muss(`UPDATE geloeschte_exemplare SET geloescht_am = NOW() - interval '30 hours' WHERE exemplar_id = $1`, exemplar)
	pruefe("gestern gelöscht, keine Nacht gelaufen", 2)

	NewZeitplan(pool, repository.NewProtokollAbfragen(pool)).fuehreNaechtlicheDSGVOAus(ctx)
	pruefe("nach dem Nachtlauf", 0)
}

// TestLoeschRueckstand_GeloeschtesVerliehenesBuchWartetAufDieNacht: Ein Buch der Schülerbücherei
// ist noch verliehen, als es gelöscht wird (Titel löschen nach Rückfrage, Verlust endgültig
// löschen). Mit der Ausleihe fällt, was seine Spur hielt; sie ist sofort fällig und wartet wie die
// eines Buchs des Landes auf die Nacht.
func TestLoeschRueckstand_GeloeschtesVerliehenesBuchWartetAufDieNacht(t *testing.T) {
	ctx, pool, schuelerID := legeLoeschProbeAn(t, "geloeschtverliehen")
	muss := schreiberIn(ctx, t, pool)
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "Roman", "Rom 1")
	exemplar := testdaten.LegeExemplarAn(t, pool, titel, "B-SB-WEG", true, "")
	muss(`INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
		VALUES ($1, $2, NOW() - interval '12 days', NOW() + interval '2 days')`, exemplar, schuelerID)
	muss(`INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details, timestamp)
		VALUES ('ausleihen', 'CHECKOUT', $1::uuid, 'USER', jsonb_build_object('schueler_id', $2::text), NOW() - interval '12 days')`,
		exemplar, schuelerID)
	pruefeLesehistorie(ctx, t, pool, "vor dem Löschen", 0)

	loescheMitBuchzeile(muss, exemplar, "B-SB-WEG", "Roman", mitteltopf.Schultraeger)
	pruefeLesehistorie(ctx, t, pool, "eben gelöscht", 0)

	muss(`UPDATE geloeschte_exemplare SET geloescht_am = NOW() - interval '30 hours' WHERE exemplar_id = $1`, exemplar)
	pruefeLesehistorie(ctx, t, pool, "gestern gelöscht, keine Nacht gelaufen", 1)

	NewZeitplan(pool, repository.NewProtokollAbfragen(pool)).fuehreNaechtlicheDSGVOAus(ctx)
	pruefeLesehistorie(ctx, t, pool, "nach dem Nachtlauf", 0)
}

// legeLoeschProbeAn legt die Probe-Datenbank an: eine Lesehistorie von einem Tag und ein Schüler.
func legeLoeschProbeAn(t *testing.T, name string) (context.Context, *pgxpool.Pool, string) {
	t.Helper()
	adminDSN := os.Getenv(datenbankVariable)
	if adminDSN == "" {
		t.Skipf("%s nicht gesetzt — Test übersprungen", datenbankVariable)
	}
	_, dsn := legeProbeDatenbankAn(t, adminDSN, name)
	befuelleQuelle(t, dsn)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("Pool: %v", err)
	}
	t.Cleanup(pool.Close)
	schreiberIn(ctx, t, pool)(`INSERT INTO system_einstellungen (schluessel, wert) VALUES ('lesehistorie_tage', '1')
		ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`)

	var schuelerID string
	if err := pool.QueryRow(ctx, `SELECT id FROM schueler WHERE barcode_id = 'S-DRILL-1'`).Scan(&schuelerID); err != nil {
		t.Fatalf("Probeschüler: %v", err)
	}
	return ctx, pool, schuelerID
}

// schreiberIn führt eine Anweisung aus und bricht den Test ab, wenn sie scheitert.
func schreiberIn(ctx context.Context, t *testing.T, pool *pgxpool.Pool) func(sql string, argumente ...any) {
	t.Helper()
	return func(sql string, argumente ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, argumente...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
}

// loescheMitBuchzeile löscht wie loescheExemplareMitBuchzeile: Die Ausleihe fällt, das Exemplar
// fällt und hinterlässt seine Zeile im Abgangsbuch; das Protokoll bleibt.
func loescheMitBuchzeile(muss func(string, ...any), exemplar, barcode, titel, topf string) {
	muss(`DELETE FROM ausleihen WHERE exemplar_id = $1`, exemplar)
	muss(`DELETE FROM buecher_exemplare WHERE id = $1`, exemplar)
	muss(`INSERT INTO geloeschte_exemplare (exemplar_id, barcode, titel, topf, grund)
		VALUES ($1, $2, $3, $4, 'VERLUST')`, exemplar, barcode, titel, topf)
}

// pruefeLesehistorie vergleicht den Rückstand des Wächters: so viele Zeilen der Schülerbücherei,
// keine der Lernmittel.
func pruefeLesehistorie(ctx context.Context, t *testing.T, pool *pgxpool.Pool, fall string, erwartet int) {
	t.Helper()
	stand := rueckstandAlsMap(ctx, t, repository.NewBetriebszustandAbfragen(pool))
	if n := stand["Lesehistorie Schülerbücherei"]; n != erwartet {
		t.Errorf("%s: Wächter meldet %d überfällige Zeilen der Schülerbücherei, erwartet %d", fall, n, erwartet)
	}
	if n := stand["Lesehistorie Lernmittel"]; n != 0 {
		t.Errorf("%s: Wächter meldet %d überfällige Zeilen der Lernmittel, erwartet keine", fall, n)
	}
}
