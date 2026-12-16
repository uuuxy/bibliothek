package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/betrag"
)

// Migration 215 rechnet die Summe jeder Bestellung mit Nachlass je Zeile neu: 30 × 9,95 € und
// 3 × 24,95 € bei 12 % sind 262,68 € und 65,87 €, je Exemplar gerundet standen dort 262,80 € und
// 65,88 €. Eine Bestellung von vor dem Nachlass behält ihre Summe, auch wenn ihre Positionen eine
// andere ergäben (die Übernahme bringt die Summe der bisherigen Bibliothekssoftware mit); ein
// zweiter Lauf ändert nichts.
func TestMigration215_RechnetDieSummeJeZeile(t *testing.T) {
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
	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "215_bestellsumme_je_zeile.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	type position struct {
		menge int
		preis string
	}
	faelle := []struct {
		name       string
		nachlass   *int
		vorher     string
		positionen []position
		nachher    betrag.Cent
		id         string
	}{
		{name: "mit Nachlass", nachlass: satz(12), vorher: "328.68",
			positionen: []position{{30, "9.95"}, {3, "24.95"}}, nachher: 32855},
		{name: "vor dem Nachlass", vorher: "262.68", positionen: []position{{30, "8.76"}}, nachher: 26268},
		{name: "null Prozent", nachlass: satz(0), vorher: "74.85", positionen: []position{{3, "24.95"}}, nachher: 7485},
		{name: "ohne Positionen", nachlass: satz(10), vorher: "0", nachher: 0},
	}
	for i := range faelle {
		f := &faelle[i]
		if err := tx.QueryRow(ctx, `
			INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, gesamtbetrag, nachlass)
			VALUES ('Migration 215', 'm215@example.invalid', $1::numeric, $2) RETURNING id::text`,
			f.vorher, f.nachlass).Scan(&f.id); err != nil {
			t.Fatalf("%s: Bestellung anlegen: %v", f.name, err)
		}
		for _, p := range f.positionen {
			if _, err := tx.Exec(ctx, `
				INSERT INTO bestellungen_positionen (bestellung_id, titel_name, menge, einzelpreis)
				VALUES ($1, 'Titel', $2, $3::numeric)`, f.id, p.menge, p.preis); err != nil {
				t.Fatalf("%s: Position anlegen: %v", f.name, err)
			}
		}
	}
	for lauf := 1; lauf <= 2; lauf++ {
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("Lauf %d: %v", lauf, err)
		}
		for _, f := range faelle {
			var summe betrag.Cent
			if err := tx.QueryRow(ctx, `SELECT gesamtbetrag FROM bestellungen_verlauf WHERE id = $1`, f.id).Scan(&summe); err != nil {
				t.Fatalf("%s: Summe lesen: %v", f.name, err)
			}
			if summe != f.nachher {
				t.Errorf("Lauf %d, %s: Summe %d, erwartet %d", lauf, f.name, summe, f.nachher)
			}
		}
	}
}

func satz(n int) *int { return &n }
