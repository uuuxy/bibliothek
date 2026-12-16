package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
)

// Migration 194 stellt die Ehemaligen aus der bisherigen Bibliothekssoftware hin wie jeder andere Weg einen Ehemaligen: gesperrt,
// die Uhr der Karenz vom letzten Stand der Zeile, das Abgangsjahr am Kalendertag der Schule und die
// Klasse der Ehemaligen. Ein Grund aus der bisherigen Bibliothekssoftware bleibt. Aktive Schüler aus der bisherigen Bibliothekssoftware, Ehemalige aus dem
// Abgleich und Zeilen im Papierkorb bleiben, wie sie sind. Ein zweiter Lauf ändert nichts.
func TestMigration194_EhemaligeAusAltsoftwareWieJederEhemalige(t *testing.T) {
	ctx := context.Background()
	tx, err := pgtest.Pool(t).Begin(ctx)
	if err != nil {
		t.Fatalf("Transaktion öffnen: %v", err)
	}
	t.Cleanup(func() {
		if err := tx.Rollback(context.Background()); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	})

	const altsoftware = "In der bisherigen Bibliothekssoftware gesperrt am 12.03.2024: Ausweis verloren"
	// stand ist der letzte Stand der Zeile; 23:30 Uhr UTC am 31. Dezember ist in der Schule schon Januar.
	zeilen := []struct {
		barcode, klasse, herkunft, grund, stand string
		ehemalig, geloescht                     bool
		soll                                    string
	}{
		{"M194-1", "Ab", "altsoftware:1", "", "2026-12-03 18:00", true, false,
			repository.KlasseEhemalige + "|true|" + repository.AbgaengerSperrgrund + "|2026-12-03 18:00|2026"},
		{"M194-2", "Ab", "altsoftware:2", altsoftware, "2026-12-31 23:30", true, false,
			repository.KlasseEhemalige + "|true|" + altsoftware + "|2026-12-31 23:30|2027"},
		{"M194-3", "07H1", "altsoftware:3", "", "2026-12-03 18:00", false, false, "07H1|false|||2027"},
		{"M194-4", "Ab", "altsoftware:4", "", "2026-12-03 18:00", true, true, "Ab|false|||2027"},
		{"M194-5", "13T5", "4711", "", "2026-12-03 18:00", true, false, "13T5|false|||2027"},
	}
	for _, z := range zeilen {
		if _, err := tx.Exec(ctx, `
			INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr, ist_abgaenger, lusd_id,
			                      is_manually_blocked, block_reason, deleted_at, aktualisiert_am)
			VALUES ($1, 'Vor', $1, $2, 2027, $3, $4, $5 <> '', NULLIF($5, ''),
			        CASE WHEN $6 THEN now() END, ($7 || '+00')::timestamptz)`,
			z.barcode, z.klasse, z.ehemalig, z.herkunft, z.grund, z.geloescht, z.stand); err != nil {
			t.Fatalf("%s anlegen: %v", z.barcode, err)
		}
	}

	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "194_ehemalige_aus_altsoftware.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	for lauf, soll := range []int64{2, 0} {
		tag, err := tx.Exec(ctx, string(sql))
		if err != nil {
			t.Fatalf("Lauf %d: %v", lauf+1, err)
		}
		if tag.RowsAffected() != soll {
			t.Errorf("Lauf %d: %d Zeilen geändert, erwartet %d", lauf+1, tag.RowsAffected(), soll)
		}
	}

	for _, z := range zeilen {
		var ist string
		if err := tx.QueryRow(ctx, `
			SELECT concat_ws('|', klasse, ist_gesperrt::text, coalesce(block_reason, ''),
			       coalesce(to_char(abgaenger_seit AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI'), ''), abgaenger_jahr)
			FROM schueler WHERE barcode_id = $1`, z.barcode).Scan(&ist); err != nil {
			t.Fatalf("%s lesen: %v", z.barcode, err)
		}
		if ist != z.soll {
			t.Errorf("%s: %q, erwartet %q", z.barcode, ist, z.soll)
		}
	}
}
