package db_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bibliothek/internal/pgtest"
)

// Migration 220 bringt den Hinweis der bisherigen Bibliothekssoftware von der Herkunft in seine eigene
// Spalte und nimmt genau ihn aus der Notiz: Der Grund einer Sperre davor und der Zusatz des Programms
// dahinter bleiben, ebenso jede andere Notiz. Zugang und Änderungszeit bleiben, wie sie sind, und ein
// zweiter Lauf ändert nichts.
func TestMigration220_HinweisKommtAusDerHerkunft(t *testing.T) {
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

	lang := strings.Repeat("ä", 300)
	breit := strings.Repeat("a", 254) + " b"
	const grund = "In der bisherigen Bibliothekssoftware: nicht auffindbar"
	const zusatz = " | Automatisch ausgesondert"
	// herkunft, notiz und hinweis vor der Migration, danach notiz und hinweis; „-“ steht für NULL.
	zeilen := []struct {
		name                     string
		herkunft, notiz, hinweis string
		wantNotiz, wantHinweis   string
	}{
		{"nur der Hinweis", "1 CD", "1 CD", "-", "-", "1 CD"},
		{"Grund und Hinweis", "1 CD", grund + "; 1 CD", "-", grund, "1 CD"},
		{"Hinweis und Zusatz", "1 CD; neu 2001", "1 CD; neu 2001" + zusatz, "-", "Automatisch ausgesondert", "1 CD; neu 2001"},
		{"Grund, Hinweis und Zusatz", "1 CD", grund + "; 1 CD" + zusatz, "-", grund + zusatz, "1 CD"},
		{"Notiz inzwischen leer", "1 CD", "", "-", "", "1 CD"},
		{"Notiz fehlt", "1 CD", "-", "-", "-", "1 CD"},
		{"Notiz ersetzt", "1 CD", "Wasserschaden, 1 CD fehlt", "-", "Wasserschaden, 1 CD fehlt", "1 CD"},
		{"ohne Hinweis", "-", "Automatisch generiert", "-", "Automatisch generiert", "-"},
		{"länger als die Spalte", lang, lang, "-", lang, lang[:len("ä")*255]},
		{"trägt schon einen", "1 CD", "1 CD", "2 CDs", "1 CD", "2 CDs"},
		{"Leerraum am Rand", " 1 CD ", "1 CD", "-", "-", "1 CD"},
		{"nur Leerraum", "  ", "Wasserschaden", "-", "Wasserschaden", "-"},
		{"Leerzeichen an der Schnittstelle", breit, "-", "-", "-", breit[:254]},
	}
	var titelID string
	if err := tx.QueryRow(ctx, `INSERT INTO buecher_titel (titel) VALUES ('Migration 220') RETURNING id`).Scan(&titelID); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}
	for i, z := range zeilen {
		// Der Zugang ist unbekannt und die Zeile alt; der Trigger beim Einfügen setzt beides anders.
		if _, err := tx.Exec(ctx, `
			ALTER TABLE buecher_exemplare DISABLE TRIGGER trg_exemplar_zugangsdatum_neu`); err != nil {
			t.Fatalf("Trigger abschalten: %v", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO buecher_exemplare (titel_id, barcode_id, zustand_notiz, hinweis, erweiterte_eigenschaften, aktualisiert_am)
			VALUES ($1, $2, NULLIF($3, '-'), NULLIF($4, '-'),
			        CASE WHEN $5 = '-' THEN '{}'::jsonb ELSE jsonb_build_object('altsoftware_hinweis', $5::text) END,
			        '2026-01-02 03:04+00')`,
			titelID, fmt.Sprintf("M220-%d", i), z.notiz, z.hinweis, z.herkunft); err != nil {
			t.Fatalf("%s anlegen: %v", z.name, err)
		}
	}

	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "220_hinweis_am_exemplar.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	for lauf := 1; lauf <= 2; lauf++ {
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("Lauf %d: %v", lauf, err)
		}
		for i, z := range zeilen {
			var notiz, hinweis string
			var unberuehrt bool
			if err := tx.QueryRow(ctx, `
				SELECT coalesce(zustand_notiz, '-'), coalesce(hinweis, '-'),
				       zugang_am IS NULL AND aktualisiert_am = '2026-01-02 03:04+00'
				FROM buecher_exemplare WHERE barcode_id = $1`, fmt.Sprintf("M220-%d", i)).Scan(&notiz, &hinweis, &unberuehrt); err != nil {
				t.Fatalf("%s lesen: %v", z.name, err)
			}
			if notiz != z.wantNotiz || hinweis != z.wantHinweis {
				t.Errorf("Lauf %d, %s: Notiz %q und Hinweis %q, erwartet %q und %q", lauf, z.name, notiz, hinweis, z.wantNotiz, z.wantHinweis)
			}
			if !unberuehrt {
				t.Errorf("Lauf %d, %s: Zugang oder Änderungszeit hat sich verschoben", lauf, z.name)
			}
		}
	}

	var aus int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM pg_trigger WHERE tgenabled = 'D'
		AND tgname IN ('trg_exemplar_zugangsdatum', 'trg_buecher_exemplare_aktualisiert_am')`).Scan(&aus); err != nil {
		t.Fatalf("Trigger lesen: %v", err)
	}
	if aus != 0 {
		t.Errorf("%d Trigger sind nach der Migration abgeschaltet", aus)
	}
}
