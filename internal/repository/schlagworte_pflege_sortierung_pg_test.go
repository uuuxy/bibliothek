package repository

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Die Pflegeseite ordnet nach jeder Spalte am Server, vor der Kappung auf 200 Zeilen. Gleiche Werte
// (drei Wörter, die kein Filter sind) stehen auch absteigend im Alphabet.
func TestLadeSchlagworteZurPflege_Sortierung(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()

	ids := pflegeStand(t, pool, map[string][]string{
		"Sortier-Titel 1": {"Ähre", "Apfel"},
		"Sortier-Titel 2": {"Ähre", "Apfel"},
		"Sortier-Titel 3": {"Ähre", "Zitrone"},
	})
	if _, err := pool.Exec(ctx, `INSERT INTO schlagworte (wort) VALUES ('Birne')`); err != nil {
		t.Fatal(err)
	}
	if err := SetzeSchlagwortFilter(ctx, pool, ids["Zitrone"], true); err != nil {
		t.Fatal(err)
	}

	woerter := func(sortierung Sortierung) []string {
		t.Helper()
		liste, err := LadeSchlagworteZurPflege(ctx, pool, "", sortierung)
		if err != nil {
			t.Fatalf("LadeSchlagworteZurPflege(%+v): %v", sortierung, err)
		}
		namen := make([]string, 0, len(liste.Zeilen))
		for _, z := range liste.Zeilen {
			namen = append(namen, z.Wort)
		}
		return namen
	}

	for _, f := range []struct {
		spalte     string
		absteigend bool
		want       []string
	}{
		{"", false, []string{"Ähre", "Apfel", "Birne", "Zitrone"}},
		{"wort", false, []string{"Ähre", "Apfel", "Birne", "Zitrone"}},
		{"wort", true, []string{"Zitrone", "Birne", "Apfel", "Ähre"}},
		{"titel", false, []string{"Birne", "Zitrone", "Apfel", "Ähre"}},
		{"titel", true, []string{"Ähre", "Apfel", "Zitrone", "Birne"}},
		{"filter", false, []string{"Zitrone", "Ähre", "Apfel", "Birne"}},
		{"filter", true, []string{"Ähre", "Apfel", "Birne", "Zitrone"}},
	} {
		sortierung := Sortierung{Spalte: f.spalte, Absteigend: f.absteigend}
		if diff := cmp.Diff(f.want, woerter(sortierung)); diff != "" {
			t.Errorf("LadeSchlagworteZurPflege(%+v) (-erwartet +ist):\n%s", sortierung, diff)
		}
	}

	// Geordnet wird vor der Kappung: Hinter 250 Wörtern ohne Titel steht „Ähre“ mit den meisten
	// Titeln trotzdem vorn, wenn nach der Titelzahl absteigend geordnet ist.
	if _, err := pool.Exec(ctx, `
		INSERT INTO schlagworte (wort)
		SELECT 'Aaa ' || lpad(g::text, 3, '0') FROM generate_series(1, 250) g`); err != nil {
		t.Fatal(err)
	}
	sortierung := Sortierung{Spalte: "titel", Absteigend: true}
	got := woerter(sortierung)
	if len(got) != schlagwortPflegeTrefferMax {
		t.Fatalf("LadeSchlagworteZurPflege(%+v): %d Zeilen, erwartet %d", sortierung, len(got), schlagwortPflegeTrefferMax)
	}
	if got[0] != "Ähre" {
		t.Errorf("LadeSchlagworteZurPflege(%+v): zuerst %q, erwartet „Ähre“", sortierung, got[0])
	}
}
