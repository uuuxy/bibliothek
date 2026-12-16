package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
)

// Migration 196 holt nach, was Migration 194 im Papierkorb ausließ: Ein Ehemaliger aus der bisherigen Bibliothekssoftware, der dort
// mit dem Grund des Löschens liegt, kommt nach dem Wiederherstellen gesperrt als Ehemaliger zurück, mit
// der Uhr der Karenz vom letzten Stand der Zeile. Ein Grund aus der bisherigen Bibliothekssoftware bleibt. Aktive Schüler aus
// der bisherigen Bibliothekssoftware, Ehemalige anderer Herkunft, Anonymisierte und Zeilen außerhalb des Papierkorbs bleiben, wie
// sie sind. Ein zweiter Lauf ändert nichts.
func TestMigration196_EhemaligeAusAltsoftwareImPapierkorb(t *testing.T) {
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

	const (
		geloescht   = "Systematisch gelöscht"
		altsoftware = "In der bisherigen Bibliothekssoftware gesperrt am 12.03.2024: Ausweis verloren"
	)
	// grund ist der Sperrgrund im Papierkorb; soll ist der Stand nach Migration und Wiederherstellen.
	zeilen := []struct {
		barcode, klasse, herkunft, grund, stand string
		ehemalig, imPapierkorb, anonym          bool
		soll                                    string
	}{
		{"M196-1", "Ab", "altsoftware:1", geloescht, "2026-12-03 18:00", true, true, false,
			repository.KlasseEhemalige + "|true|" + repository.AbgaengerSperrgrund + "|2026-12-03 18:00|2026"},
		{"M196-2", "Ab", "altsoftware:2", altsoftware, "2026-12-31 23:30", true, true, false,
			repository.KlasseEhemalige + "|true|" + altsoftware + "|2026-12-31 23:30|2027"},
		{"M196-3", "07H1", "altsoftware:3", geloescht, "2026-12-03 18:00", false, true, false, "07H1|false|||2027"},
		{"M196-4", "13T5", "4711", geloescht, "2026-12-03 18:00", true, true, false, "13T5|false|||2027"},
		{"M196-5", "Ab", "altsoftware:5", geloescht, "2026-12-03 18:00", true, true, true, "Ab|true|" + geloescht + "||2027"},
		{"M196-6", "Ab", "altsoftware:6", "", "2026-12-03 18:00", true, false, false, "Ab|false|||2027"},
	}
	for _, z := range zeilen {
		if _, err := tx.Exec(ctx, `
			INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr, ist_abgaenger, lusd_id,
			                      ist_gesperrt, block_reason, deleted_at, anonymized_at, aktualisiert_am)
			VALUES ($1, 'Vor', $1, $2, 2027, $3, $4, $5 <> '', NULLIF($5, ''),
			        CASE WHEN $6 THEN now() END, CASE WHEN $7 THEN now() END, ($8 || '+00')::timestamptz)`,
			z.barcode, z.klasse, z.ehemalig, z.herkunft, z.grund, z.imPapierkorb, z.anonym, z.stand); err != nil {
			t.Fatalf("%s anlegen: %v", z.barcode, err)
		}
	}

	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "196_ehemalige_aus_altsoftware_im_papierkorb.sql"))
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
		var id string
		if err := tx.QueryRow(ctx, `SELECT id FROM schueler WHERE barcode_id = $1`, z.barcode).Scan(&id); err != nil {
			t.Fatalf("%s finden: %v", z.barcode, err)
		}
		if z.imPapierkorb && !z.anonym {
			if _, err := repository.StelleLeserWiederHer(ctx, tx, id); err != nil {
				t.Fatalf("%s wiederherstellen: %v", z.barcode, err)
			}
		}
		var ist string
		if err := tx.QueryRow(ctx, `
			SELECT concat_ws('|', klasse, ist_gesperrt::text, coalesce(block_reason, ''),
			       coalesce(to_char(abgaenger_seit AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI'), ''), abgaenger_jahr)
			FROM schueler WHERE id = $1`, id).Scan(&ist); err != nil {
			t.Fatalf("%s lesen: %v", z.barcode, err)
		}
		if ist != z.soll {
			t.Errorf("%s: %q, erwartet %q", z.barcode, ist, z.soll)
		}
	}
}
