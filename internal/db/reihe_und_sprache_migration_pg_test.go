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

// Migration 221 bringt Reihe und Sprache, die die Übernahme bei der Herkunft gespeichert hat, in eigene
// Spalten und in ihre Form. Was am Titel schon steht, bleibt; der Wortlaut bei der Herkunft und die
// Änderungszeit ebenso. Nur ein Titel ohne Sprache steht der DNB danach wieder zur Frage. Ein zweiter
// Lauf ändert nichts.
func TestMigration221_ReiheUndSpracheKommenAusDerHerkunft(t *testing.T) {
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
	const isbn = "9783123456787"
	// „-“ steht für NULL. gefragt: die ISBN, zu der die DNB schon geantwortet hat.
	zeilen := []struct {
		name                                               string
		herkunftReihe, herkunftSprache, reihe, sprache     string
		wantReihe, wantSprache, wantSuchtext, wantAbgleich string
	}{
		{"eine Sprache", "Königs Erläuterungen", "englisch", "-", "-", "Königs Erläuterungen", "Englisch", "konigs erlauterungen|englisch", isbn},
		{"deutsch zählt nicht zum Suchtext", "-", "deutsch", "-", "-", "-", "Deutsch", "|", isbn},
		{"zwei Sprachen", "-", "deutsch-französisch", "-", "-", "-", "Deutsch, Französisch", "|franzosisch", isbn},
		{"beide Richtungen", "-", "deutsch-englisch - englisch-deutsch", "-", "-", "-", "Deutsch, Englisch", "|englisch", isbn},
		{"drei Sprachen", "-", "deutsch-englisch-französisch", "-", "-", "-", "Deutsch, Englisch, Französisch", "|englisch, franzosisch", isbn},
		{"Leerraum in der Reihe", "rowohlts  monographien ", "-", "-", "-", "rowohlts monographien", "-", "rowohlts monographien|", "-"},
		{"leere Angaben", "", " ", "-", "-", "-", "-", "|", "-"},
		{"ohne Herkunft", "-", "-", "-", "-", "-", "-", "|", "-"},
		{"trägt schon beides", "alt", "englisch", "Meine Reihe", "Türkisch", "Meine Reihe", "Türkisch", "meine reihe|turkisch", isbn},
		{"trägt schon die Reihe", "alt", "englisch", "Meine Reihe", "-", "Meine Reihe", "Englisch", "meine reihe|englisch", isbn},
		{"trägt schon die Sprache", "alt", "englisch", "-", "Türkisch", "alt", "Türkisch", "alt|turkisch", isbn},
		{"länger als die Spalte", lang, lang, "-", "-", lang[:len("ä")*255], "Ä" + lang[:len("ä")*119], strings.Repeat("a", 255) + "|" + strings.Repeat("a", 120), isbn},
	}
	for i, z := range zeilen {
		if _, err := tx.Exec(ctx, `
			INSERT INTO buecher_titel (titel, isbn, reihe, sprache, erweiterte_eigenschaften, aktualisiert_am)
			VALUES ($1, NULL, NULLIF($2, '-'), NULLIF($3, '-'),
			        jsonb_strip_nulls(jsonb_build_object('altsoftware_reihe', NULLIF($4::text, '-'), 'altsoftware_sprache', NULLIF($5::text, '-'))),
			        '2026-01-02 03:04+00')`,
			fmt.Sprintf("M221-%d", i), z.reihe, z.sprache, z.herkunftReihe, z.herkunftSprache); err != nil {
			t.Fatalf("%s anlegen: %v", z.name, err)
		}
	}
	// Der Vermerk steht ohne die ISBN am Titel: Die Titel trügen sonst alle dieselbe. Der Trigger für die
	// Änderungszeit ist danach wieder an, wie ihn die Migration vorfindet.
	for _, anweisung := range []string{
		`ALTER TABLE buecher_titel DISABLE TRIGGER trg_buecher_titel_aktualisiert_am`,
		`UPDATE buecher_titel SET angaben_abgleich_isbn = '` + isbn + `' WHERE titel LIKE 'M221-%'`,
		`ALTER TABLE buecher_titel ENABLE TRIGGER trg_buecher_titel_aktualisiert_am`,
	} {
		if _, err := tx.Exec(ctx, anweisung); err != nil {
			t.Fatalf("Vermerk setzen (%s): %v", anweisung, err)
		}
	}

	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "221_reihe_und_sprache_am_titel.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	for lauf := 1; lauf <= 2; lauf++ {
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("Lauf %d: %v", lauf, err)
		}
		for i, z := range zeilen {
			var reihe, sprache, suchtext, abgleich string
			var unberuehrt, herkunftDa bool
			if err := tx.QueryRow(ctx, `
				SELECT coalesce(reihe, '-'), coalesce(sprache, '-'),
				       split_part(suchtext, E'\n', 5) || '|' || split_part(suchtext, E'\n', 6),
				       coalesce(angaben_abgleich_isbn, '-'), aktualisiert_am = '2026-01-02 03:04+00',
				       coalesce(erweiterte_eigenschaften->>'altsoftware_reihe', '-') = $2
				       AND coalesce(erweiterte_eigenschaften->>'altsoftware_sprache', '-') = $3
				FROM buecher_titel WHERE titel = $1`, fmt.Sprintf("M221-%d", i), z.herkunftReihe, z.herkunftSprache).
				Scan(&reihe, &sprache, &suchtext, &abgleich, &unberuehrt, &herkunftDa); err != nil {
				t.Fatalf("%s lesen: %v", z.name, err)
			}
			if reihe != z.wantReihe || sprache != z.wantSprache {
				t.Errorf("Lauf %d, %s: Reihe %q und Sprache %q, erwartet %q und %q", lauf, z.name, reihe, sprache, z.wantReihe, z.wantSprache)
			}
			if suchtext != z.wantSuchtext {
				t.Errorf("Lauf %d, %s: im Suchtext steht %q, erwartet %q", lauf, z.name, suchtext, z.wantSuchtext)
			}
			if abgleich != z.wantAbgleich {
				t.Errorf("Lauf %d, %s: Vermerk der DNB %q, erwartet %q", lauf, z.name, abgleich, z.wantAbgleich)
			}
			if !unberuehrt {
				t.Errorf("Lauf %d, %s: Die Änderungszeit hat sich verschoben", lauf, z.name)
			}
			if !herkunftDa {
				t.Errorf("Lauf %d, %s: Der Wortlaut bei der Herkunft ist weg", lauf, z.name)
			}
		}
	}

	var an bool
	if err := tx.QueryRow(ctx, `SELECT tgenabled = 'O' FROM pg_trigger WHERE tgname = 'trg_buecher_titel_aktualisiert_am'`).Scan(&an); err != nil {
		t.Fatalf("Trigger lesen: %v", err)
	}
	if !an {
		t.Error("Der Trigger für die Änderungszeit ist nach der Migration abgeschaltet")
	}
}

// Die Form der Sprachen gilt an jeder Tür, auch für getippte Werte.
func TestSprachenNormalform(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.Pool(t)
	for roh, want := range map[string]string{
		"deutsch":                  "Deutsch",
		"Deutsch und Englisch":     "Deutsch, Englisch",
		"Deutsch/Englisch":         "Deutsch, Englisch",
		"Deutsch-Englisch":         "Deutsch, Englisch",
		"Lateinisch - Deutsch":     "Lateinisch, Deutsch",
		" Deutsch ;  Türkisch ":    "Deutsch, Türkisch",
		"Deutsch + Türkisch":       "Deutsch, Türkisch",
		"Deutsch, deutsch":         "Deutsch",
		"Serbo-Kroatisch":          "Serbo-Kroatisch",
		"Mittelhochdeutsch":        "Mittelhochdeutsch",
		"Deutsche Gebärdensprache": "Deutsche Gebärdensprache",
		" ,  ":                     "(NULL)",
	} {
		var got string
		if err := pool.QueryRow(ctx, `SELECT coalesce(sprachen_normalform($1), '(NULL)')`, roh).Scan(&got); err != nil {
			t.Fatalf("%q: %v", roh, err)
		}
		if got != want {
			t.Errorf("sprachen_normalform(%q) = %q, erwartet %q", roh, got, want)
		}
	}
}
