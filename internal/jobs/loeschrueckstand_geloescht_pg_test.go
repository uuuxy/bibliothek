package jobs

import (
	"context"
	"os"
	"testing"

	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestLoeschRueckstand_GeloeschtesLandesExemplarWartetAufDieNacht: Die Spur eines Buchs des Landes
// hält die lange Frist, solange es das Exemplar gibt. Wird es gelöscht, folgt sie der Frist der
// Schülerbücherei und ist sofort fällig. Der Wächter meldet sie erst, wenn der Nachtlauf sie einmal
// in der Hand hatte; vorher wäre „kritisch“ ein Fehlalarm, samt Mail an die Admins.
func TestLoeschRueckstand_GeloeschtesLandesExemplarWartetAufDieNacht(t *testing.T) {
	adminDSN := os.Getenv(datenbankVariable)
	if adminDSN == "" {
		t.Skipf("%s nicht gesetzt — Test übersprungen", datenbankVariable)
	}
	_, dsn := legeProbeDatenbankAn(t, adminDSN, "geloeschtland")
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

	waechter := repository.NewBetriebszustandAbfragen(pool)
	pruefe := func(fall string, erwartet int) {
		t.Helper()
		stand := rueckstandAlsMap(ctx, t, waechter)
		if n := stand["Lesehistorie Schülerbücherei"]; n != erwartet {
			t.Errorf("%s: Wächter meldet %d überfällige Zeilen der Schülerbücherei, erwartet %d", fall, n, erwartet)
		}
		if n := stand["Lesehistorie Lernmittel"]; n != 0 {
			t.Errorf("%s: Wächter meldet %d überfällige Zeilen der Lernmittel, erwartet keine", fall, n)
		}
	}
	pruefe("vor dem Löschen", 0)

	// Wie das Löschen eines Exemplars (loescheExemplareMitBuchzeile): Die Ausleihe fällt, das
	// Exemplar fällt und hinterlässt seine Zeile im Abgangsbuch; das Protokoll bleibt.
	muss(`DELETE FROM ausleihen WHERE exemplar_id = $1`, exemplar)
	muss(`DELETE FROM buecher_exemplare WHERE id = $1`, exemplar)
	muss(`INSERT INTO geloeschte_exemplare (exemplar_id, barcode, titel, topf, grund)
		VALUES ($1, 'B-LAND-WEG', 'Atlas', 'land', 'VERLUST')`, exemplar)
	pruefe("eben gelöscht", 0)

	muss(`UPDATE geloeschte_exemplare SET geloescht_am = NOW() - interval '30 hours' WHERE exemplar_id = $1`, exemplar)
	pruefe("gestern gelöscht, keine Nacht gelaufen", 2)

	NewZeitplan(pool, repository.NewProtokollAbfragen(pool)).fuehreNaechtlicheDSGVOAus(ctx)
	pruefe("nach dem Nachtlauf", 0)
}
