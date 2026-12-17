package repository_test

import (
	"context"
	"fmt"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
)

// Die Regalansicht ordnet nach jeder Spalte am Server, vor der Kappung. Die vier Titel sind so
// gewählt, dass jede Spalte eine eigene Reihenfolge ergibt; gleiche Werte (zweimal „Bauer“, zweimal
// ein Exemplar, zweimal nichts verliehen) stehen auch absteigend in der Reihenfolge des Regals.
func TestLadeTitelUnterSignatur_Sortierung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	for i, b := range []struct {
		titel, autor, kuerzel string
		exemplare, verliehen  int
	}{
		{"Cäsar", "Zander", "Ab", 2, 2},
		{"Älteste Wege", "Bauer", "Mo", 3, 0},
		{"Zebra", "", "Kl", 1, 1},
		{"Mond", "Bauer", "Pa", 1, 0},
	} {
		id := testdaten.LegeTitelMitSignaturAn(t, pool, b.titel, "REG Sort / "+b.kuerzel)
		if b.autor != "" {
			if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET autor = $2 WHERE id = $1`, id, b.autor); err != nil {
				t.Fatalf("Autor setzen: %v", err)
			}
		}
		for n := range b.exemplare {
			exemplar := testdaten.LegeExemplarAn(t, pool, id, fmt.Sprintf("RS-%d-%d", i, n), true, "")
			if n < b.verliehen {
				leser := testdaten.LegeSchuelerAn(t, pool, fmt.Sprintf("S-RS-%d-%d", i, n), "Mia", "5a")
				testdaten.LegeAusleiheVorZweiTagenAn(t, pool, exemplar, leser)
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
		{"exemplare", false, []string{"Zebra", "Mond", "Cäsar", "Älteste Wege"}},
		{"exemplare", true, []string{"Älteste Wege", "Cäsar", "Zebra", "Mond"}},
		{"verliehen", false, []string{"Älteste Wege", "Mond", "Zebra", "Cäsar"}},
		{"verliehen", true, []string{"Cäsar", "Zebra", "Älteste Wege", "Mond"}},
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
