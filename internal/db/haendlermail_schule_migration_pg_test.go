package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bibliothek/internal/pgtest"
)

// Migration 217 gibt der Händler-Mail das Ende mit dem Namen der Schule, wo noch das der Saat
// steht, auch unter einem umformulierten Text; ein eigenes Ende bleibt, und ein zweiter Lauf ändert
// nichts.
func TestMigration217_NurDasEndeDerSaatWirdErsetzt(t *testing.T) {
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
	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "217_haendlermail_nennt_die_schule.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	const neu = "\n\nMit freundlichen Grüßen\n\nDas Bibliotheksteam\n{{.Schule}}"
	for name, fall := range map[string]struct{ vorher, nachher string }{
		"Ende der Saat":              {"Anbei.\n\nMit freundlichen Grüßen\nSchulbibliothek", "Anbei." + neu},
		"mit Komma":                  {"Eigener Text.\n\nMit freundlichen Grüßen,\nSchulbibliothek", "Eigener Text." + neu},
		"mit Leerzeile dahinter":     {"Anbei.\n\nMit freundlichen Grüßen\nSchulbibliothek\n\n", "Anbei." + neu},
		"eigener Name":               {"Anbei.\n\nMit freundlichen Grüßen\nM. Muster\nSchulbibliothek", "Anbei.\n\nMit freundlichen Grüßen\nM. Muster\nSchulbibliothek"},
		"eigene Zeile dahinter":      {"Anbei.\n\nMit freundlichen Grüßen\nSchulbibliothek\nRaum 12", "Anbei.\n\nMit freundlichen Grüßen\nSchulbibliothek\nRaum 12"},
		"anderer Gruß":               {"Anbei.\n\nViele Grüße\nSchulbibliothek", "Anbei.\n\nViele Grüße\nSchulbibliothek"},
		"schon mit Namen der Schule": {"Anbei." + neu, "Anbei." + neu},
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
