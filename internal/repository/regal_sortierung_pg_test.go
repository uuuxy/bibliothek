package repository_test

import (
	"context"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
)

// Die Regalansicht ordnet am Server, vor der Kappung. Die vier Titel sind so gewählt, dass jede
// Spalte eine eigene Reihenfolge ergibt; gleiche Werte (zweimal „Bauer“) stehen auch absteigend in
// der Reihenfolge des Regals.
func TestLadeTitelUnterSignatur_Sortierung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	for _, b := range []struct{ titel, autor, kuerzel string }{
		{"Cäsar", "Zander", "Ab"},
		{"Älteste Wege", "Bauer", "Mo"},
		{"Zebra", "", "Kl"},
		{"Mond", "Bauer", "Pa"},
	} {
		id := testdaten.LegeTitelMitSignaturAn(t, pool, b.titel, "REG Sort / "+b.kuerzel)
		if b.autor != "" {
			if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET autor = $2 WHERE id = $1`, id, b.autor); err != nil {
				t.Fatalf("Autor setzen: %v", err)
			}
		}
	}

	titel := func(sortierung repository.Sortierung, grenze int) []string {
		t.Helper()
		zeilen, err := repository.LadeTitelUnterSignatur(ctx, pool, "REG Sort", grenze, false, sortierung)
		if err != nil {
			t.Fatalf("LadeTitelUnterSignatur(%+v): %v", sortierung, err)
		}
		namen := make([]string, 0, len(zeilen))
		for _, z := range zeilen {
			namen = append(namen, z.Titel)
		}
		return namen
	}

	for _, f := range []struct {
		spalte     string
		absteigend bool
		want       []string
	}{
		{"", false, []string{"Cäsar", "Zebra", "Älteste Wege", "Mond"}},
		{"signatur", false, []string{"Cäsar", "Zebra", "Älteste Wege", "Mond"}},
		{"signatur", true, []string{"Mond", "Älteste Wege", "Zebra", "Cäsar"}},
		{"titel", false, []string{"Älteste Wege", "Cäsar", "Mond", "Zebra"}},
		{"titel", true, []string{"Zebra", "Mond", "Cäsar", "Älteste Wege"}},
		{"autor", false, []string{"Zebra", "Älteste Wege", "Mond", "Cäsar"}},
		{"autor", true, []string{"Cäsar", "Älteste Wege", "Mond", "Zebra"}},
	} {
		sortierung := repository.Sortierung{Spalte: f.spalte, Absteigend: f.absteigend}
		if diff := cmp.Diff(f.want, titel(sortierung, 10)); diff != "" {
			t.Errorf("LadeTitelUnterSignatur(%+v) (-erwartet +ist):\n%s", sortierung, diff)
		}
	}

	// Geordnet wird vor der Kappung: Die ersten zwei nach dem Titel absteigend sind die letzten
	// zwei des Alphabets, nicht die ersten zwei des Regals.
	sortierung := repository.Sortierung{Spalte: "titel", Absteigend: true}
	if diff := cmp.Diff([]string{"Zebra", "Mond"}, titel(sortierung, 2)); diff != "" {
		t.Errorf("LadeTitelUnterSignatur(%+v) mit Grenze 2 (-erwartet +ist):\n%s", sortierung, diff)
	}
}
