package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
)

// Migration 201 stellt die laufenden Ausleihen aus der bisherigen Bibliothekssoftware auf das Ende ihres Fristtags, im Winter wie
// im Sommer am selben Kalendertag der Schule. Eine Frist des Programms und jede zurückgegebene
// Ausleihe bleiben stehen. Ein zweiter Lauf ändert nichts.
func TestMigration201_FristBisTagesende(t *testing.T) {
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

	var titelID, leserID string
	if _, err := tx.Exec(ctx, `DELETE FROM ausleihen`); err != nil {
		t.Fatalf("Ausleihen anderer Tests ausblenden: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO buecher_titel (titel) VALUES ('Migration 201') RETURNING id`).Scan(&titelID); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
		VALUES ('M201-LESER', 'Kim', 'Probe', '07H1', 2030) RETURNING id`).Scan(&leserID); err != nil {
		t.Fatalf("Leser anlegen: %v", err)
	}

	zeilen := []struct{ barcode, frist, zurueck, danach string }{
		{"M201-WINTER", "2027-01-15 00:00+00", "", "2027-01-15 23:59:59+01"},
		{"M201-SOMMER", "2027-07-02 00:00+00", "", "2027-07-02 23:59:59+02"},
		{"M201-PROGRAMM", "2027-01-15 23:59:59+01", "", "2027-01-15 23:59:59+01"},
		{"M201-ZURUECK", "2026-06-05 00:00+00", "2026-06-05 00:00+00", "2026-06-05 00:00+00"},
	}
	for _, z := range zeilen {
		if _, err := tx.Exec(ctx, `
			WITH e AS (INSERT INTO buecher_exemplare (titel_id, barcode_id) VALUES ($1, $2) RETURNING id)
			INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
			SELECT id, $3, '2026-06-01 00:00+00', $4::text::timestamptz, NULLIF($5::text, '')::timestamptz FROM e`,
			titelID, z.barcode, leserID, z.frist, z.zurueck); err != nil {
			t.Fatalf("%s anlegen: %v", z.barcode, err)
		}
	}

	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "201_frist_bis_tagesende.sql"))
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
		var frist time.Time
		var gleich bool
		if err := tx.QueryRow(ctx, `
			SELECT a.rueckgabe_frist, a.rueckgabe_frist = $2::text::timestamptz
			FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id WHERE e.barcode_id = $1`,
			z.barcode, z.danach).Scan(&frist, &gleich); err != nil {
			t.Fatalf("%s lesen: %v", z.barcode, err)
		}
		if !gleich {
			t.Errorf("%s: Frist %v, erwartet %s", z.barcode, frist, z.danach)
		}
	}
}
