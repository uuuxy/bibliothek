package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bibliothek/internal/pgtest"
)

// Migration 218 streicht den Halbsatz der Saat, der immer einen Bogen ankündigte, auch in einem
// umformulierten Text; eigene Worte zum Bogen bleiben, und ein zweiter Lauf ändert nichts.
func TestMigration218_NurDerHalbsatzDerSaatFaelltWeg(t *testing.T) {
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
	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "218_haendlermail_ohne_bogen_im_text.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	const (
		satz      = "anbei erhalten Sie unsere Buchbestellung vom {{.Datum}} zur Kundennummer {{.Kundennummer}}"
		halbsatz  = " sowie den zugehörigen Barcode-Bogen zur Vorab-Beklebung der Exemplare"
		alterSatz = "anbei erhalten Sie unsere Buchbestellung vom {{.Datum}} (Kundennummer: {{.Kundennummer}})"
	)
	for name, fall := range map[string]struct{ vorher, nachher string }{
		"Text der Saat":                {satz + halbsatz + ".\n\nEnde", satz + ".\n\nEnde"},
		"Text der Saat mit Klammern":   {alterSatz + halbsatz + ".\n\nEnde", alterSatz + ".\n\nEnde"},
		"umformuliert, Halbsatz steht": {"Guten Tag, hier die Bestellung" + halbsatz + ". Danke.", "Guten Tag, hier die Bestellung. Danke."},
		"eigene Worte zum Bogen":       {"Anbei die Bestellung und der Barcode-Bogen.", "Anbei die Bestellung und der Barcode-Bogen."},
		"schon ohne den Halbsatz":      {satz + ".", satz + "."},
	} {
		if _, err := tx.Exec(ctx, `UPDATE mail_vorlagen SET text_body = $1 WHERE typ = 'BESTELLUNG_HAENDLER'`, fall.vorher); err != nil {
			t.Fatalf("%s: Text setzen: %v", name, err)
		}
		for lauf := 1; lauf <= 2; lauf++ {
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				t.Fatalf("%s, Lauf %d: %v", name, lauf, err)
			}
		}
		var text string
		if err := tx.QueryRow(ctx, `SELECT text_body FROM mail_vorlagen WHERE typ = 'BESTELLUNG_HAENDLER'`).Scan(&text); err != nil {
			t.Fatalf("%s: Text lesen: %v", name, err)
		}
		if text != fall.nachher {
			t.Errorf("%s: aus %q wurde %q, erwartet %q", name, fall.vorher, text, fall.nachher)
		}
	}
}
