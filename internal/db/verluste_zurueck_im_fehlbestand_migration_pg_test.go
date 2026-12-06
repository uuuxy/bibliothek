package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bibliothek/internal/pgtest"
)

// Migration 198 trägt im Fehlbestandsbericht den Fund der Bücher ein, die vor
// repository.trageFundEin an der Theke, beim Nachbuchen oder in der Buchakte zurückkamen: offene
// Zeile, das Exemplar gibt es noch, und es ist kein Verlust mehr (im Bestand, gesperrt oder aus
// anderem Grund ausgesondert). Steht es wieder als Verlust da oder ist es gelöscht, bleibt die
// Zeile offen; eine schon gefundene behält ihren Tag. Ein zweiter Lauf ändert nichts.
func TestMigration198_VerlusteZurueckImFehlbestand(t *testing.T) {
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

	var titelID, laufID string
	if err := tx.QueryRow(ctx, `INSERT INTO buecher_titel (titel) VALUES ('Migration 198') RETURNING id`).Scan(&titelID); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO inventur_sessions (scope_type) VALUES ('global') RETURNING id`).Scan(&laufID); err != nil {
		t.Fatalf("Lauf anlegen: %v", err)
	}

	zeilen := []struct {
		barcode                  string
		ausleihbar, ausgesondert bool
		grund                    string
		geloescht, schonGefunden bool
		gefunden                 bool
	}{
		{"M198-REGAL", true, false, "", false, false, true},
		{"M198-GESPERRT", false, false, "", false, false, true},
		{"M198-AUSSORTIERT", false, true, "AUSSORTIERT", false, false, true},
		{"M198-VERLUST", false, true, "VERLUST", false, false, false},
		{"M198-GELOESCHT", true, false, "", true, false, false},
		{"M198-SCHON", true, false, "", false, true, true},
	}
	for _, z := range zeilen {
		var exemplarID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, ist_ausgesondert, aussonderung_grund)
			VALUES ($1, $2, $3, $4, NULLIF($5, '')) RETURNING id`,
			titelID, z.barcode, z.ausleihbar, z.ausgesondert, z.grund).Scan(&exemplarID); err != nil {
			t.Fatalf("%s anlegen: %v", z.barcode, err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO inventur_verluste (session_id, exemplar_id, barcode_id, titel, gefunden_am)
			VALUES ($1, $2, $3, 'Migration 198', CASE WHEN $4 THEN '2026-10-05 09:00+02'::timestamptz END)`,
			laufID, exemplarID, z.barcode, z.schonGefunden); err != nil {
			t.Fatalf("%s im Bericht anlegen: %v", z.barcode, err)
		}
		if z.geloescht {
			if _, err := tx.Exec(ctx, `DELETE FROM buecher_exemplare WHERE id = $1`, exemplarID); err != nil {
				t.Fatalf("%s löschen: %v", z.barcode, err)
			}
		}
	}

	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "198_verluste_zurueck_im_fehlbestand.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	for lauf, soll := range []int64{3, 0} {
		tag, err := tx.Exec(ctx, string(sql))
		if err != nil {
			t.Fatalf("Lauf %d: %v", lauf+1, err)
		}
		if tag.RowsAffected() != soll {
			t.Errorf("Lauf %d: %d Zeilen geändert, erwartet %d", lauf+1, tag.RowsAffected(), soll)
		}
	}

	for _, z := range zeilen {
		var gefunden, alterTag bool
		if err := tx.QueryRow(ctx, `
			SELECT gefunden_am IS NOT NULL, coalesce(gefunden_am = '2026-10-05 09:00+02'::timestamptz, false)
			FROM inventur_verluste WHERE barcode_id = $1`, z.barcode).Scan(&gefunden, &alterTag); err != nil {
			t.Fatalf("%s lesen: %v", z.barcode, err)
		}
		if gefunden != z.gefunden {
			t.Errorf("%s: gefunden %v, erwartet %v", z.barcode, gefunden, z.gefunden)
		}
		if z.schonGefunden && !alterTag {
			t.Errorf("%s: Der Tag eines schon eingetragenen Funds hat sich geändert", z.barcode)
		}
	}
}
