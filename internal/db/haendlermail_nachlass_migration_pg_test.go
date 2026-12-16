package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bibliothek/internal/pgtest"
)

// Migration 213 zieht den unveränderten Betreff der Händler-Mail auf die Fassung mit dem Nachlass
// nach; ein umformulierter Betreff bleibt, und ein zweiter Lauf ändert nichts.
func TestMigration213_NachlassImBetreffNurBeiDerSaat(t *testing.T) {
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
	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "213_haendlermail_nachlass_im_betreff.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	const (
		saat  = "Buchbestellung {{.Mittel}} vom {{.Datum}}, Kundennummer {{.Kundennummer}}"
		neu   = "Buchbestellung {{.Mittel}}, {{.Nachlass}}, vom {{.Datum}}, Kundennummer {{.Kundennummer}}"
		eigen = "Bestellung der Schulbibliothek {{.Datum}}"
	)
	for _, fall := range []struct{ vorher, nachher string }{{saat, neu}, {eigen, eigen}} {
		if _, err := tx.Exec(ctx, `UPDATE mail_vorlagen SET betreff = $1 WHERE typ = 'BESTELLUNG_HAENDLER'`, fall.vorher); err != nil {
			t.Fatalf("Betreff setzen: %v", err)
		}
		for lauf := 1; lauf <= 2; lauf++ {
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				t.Fatalf("Lauf %d: %v", lauf, err)
			}
		}
		var betreff string
		if err := tx.QueryRow(ctx, `SELECT betreff FROM mail_vorlagen WHERE typ = 'BESTELLUNG_HAENDLER'`).Scan(&betreff); err != nil {
			t.Fatalf("Betreff lesen: %v", err)
		}
		if betreff != fall.nachher {
			t.Errorf("aus %q wurde %q, erwartet %q", fall.vorher, betreff, fall.nachher)
		}
	}
}
