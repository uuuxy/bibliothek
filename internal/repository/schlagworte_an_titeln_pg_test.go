package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Ein Schlagwort an mehreren Titeln: Die übrigen Wörter jedes Titels bleiben, und zurückgenommen wird
// nur, was hinzukam. Geschrieben wird über SetzeSchlagworte; seine Regeln prüft schlagworte_pg_test.go.

func TestSetzeSchlagwortAnTiteln_GibtUndNimmtNurDasEine(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()
	hoehle, mammut, momo := legeSchlagwortTitelAn(t, pool, "Die Höhle"), legeSchlagwortTitelAn(t, pool, "Mammut"), legeSchlagwortTitelAn(t, pool, "Momo")
	vorher := map[string][]string{hoehle: {"Kunst", "Steinzeit"}, mammut: {"Tiere"}, momo: {"Zeit"}}
	for id, woerter := range vorher {
		if _, err := SetzeSchlagworte(ctx, pool, id, woerter); err != nil {
			t.Fatal(err)
		}
	}
	pruefe := func(was string, soll map[string][]string) {
		t.Helper()
		for id, woerter := range soll {
			if ist, err := LadeSchlagworteDesTitels(ctx, pool, id); err != nil || !slices.Equal(ist, woerter) {
				t.Errorf("%s: Titel %s trägt %q (%v), erwartet %q", was, id, ist, err, woerter)
			}
		}
	}

	// Doppelt und in Großbuchstaben genannt ist ein Titel derselbe.
	wort, geaendert, err := SetzeSchlagwortAnTiteln(ctx, pool, SchlagwortAnTiteln{Wort: "  steinzeit ", TitelIDs: []string{hoehle, mammut, strings.ToUpper(mammut)}})
	if err != nil {
		t.Fatal(err)
	}
	if wort != "Steinzeit" || !slices.Equal(geaendert, []string{mammut}) {
		t.Errorf("geliefert %q an %q, erwartet die vorhandene Schreibweise und nur den Titel, dem sie fehlte", wort, geaendert)
	}
	pruefe("nach dem Hinzufügen", map[string][]string{hoehle: {"Kunst", "Steinzeit"}, mammut: {"Steinzeit", "Tiere"}, momo: {"Zeit"}})

	if _, geaendert, err = SetzeSchlagwortAnTiteln(ctx, pool, SchlagwortAnTiteln{Wort: wort, TitelIDs: []string{mammut, momo}, Entfernen: true}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(geaendert, []string{mammut}) {
		t.Errorf("entfernt an %q, erwartet nur an %q", geaendert, mammut)
	}
	pruefe("nach dem Rücknehmen", vorher)
}

// Wer eine umgeleitete Schreibweise einträgt, bekommt ihr Ziel, und „Rückgängig“ nimmt das Ziel.
func TestSetzeSchlagwortAnTiteln_VerweisFuehrtZumZiel(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()
	krabat, momo := legeSchlagwortTitelAn(t, pool, "Krabat"), legeSchlagwortTitelAn(t, pool, "Momo")
	if _, err := SetzeSchlagworte(ctx, pool, krabat, []string{"Fantasy"}); err != nil {
		t.Fatal(err)
	}
	var zielID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM schlagworte WHERE wort = 'Fantasy'`).Scan(&zielID); err != nil {
		t.Fatal(err)
	}
	if _, err := SetzeSchlagwortVerweis(ctx, pool, "Tierfantasy", zielID); err != nil {
		t.Fatal(err)
	}

	for _, entfernen := range []bool{false, true} {
		wort, geaendert, err := SetzeSchlagwortAnTiteln(ctx, pool, SchlagwortAnTiteln{Wort: "tierfantasy", TitelIDs: []string{momo}, Entfernen: entfernen})
		if err != nil || wort != "Fantasy" || !slices.Equal(geaendert, []string{momo}) {
			t.Errorf("entfernen=%v: %q an %q (%v), erwartet das Ziel „Fantasy“ an %q", entfernen, wort, geaendert, err, momo)
		}
	}
	if woerter, err := LadeSchlagworteDesTitels(ctx, pool, krabat); err != nil || !slices.Equal(woerter, []string{"Fantasy"}) {
		t.Errorf("der andere Titel trägt %q (%v), erwartet unverändert „Fantasy“", woerter, err)
	}
}

func TestSetzeSchlagwortAnTiteln_AlleOderKeiner(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()
	momo, voll := legeSchlagwortTitelAn(t, pool, "Momo"), legeSchlagwortTitelAn(t, pool, "Lexikon")
	viele := make([]string, SchlagworteJeTitelMax)
	for i := range viele {
		viele[i] = fmt.Sprintf("Wort %d", i)
	}
	if _, err := SetzeSchlagworte(ctx, pool, voll, viele); err != nil {
		t.Fatal(err)
	}

	for was, fall := range map[string]struct {
		wort   string
		titel  []string
		fehler error
	}{
		"unbekannter Titel":         {"Steinzeit", []string{momo, "00000000-0000-4000-8000-000000000001"}, ErrTitelNichtGefunden},
		"voller Titel":              {"Steinzeit", []string{momo, voll}, ErrSchlagwortUngueltig},
		"leeres Wort":               {" \t ", []string{momo}, ErrSchlagwortUngueltig},
		"zu langes Wort":            {strings.Repeat("x", SchlagwortMaxZeichen+1), []string{momo}, ErrSchlagwortUngueltig},
		"zu viele Titel auf einmal": {"Steinzeit", slices.Repeat([]string{momo}, schlagwortTitelMax+1), ErrSchlagwortUngueltig},
	} {
		if _, geaendert, err := SetzeSchlagwortAnTiteln(ctx, pool, SchlagwortAnTiteln{Wort: fall.wort, TitelIDs: fall.titel}); !errors.Is(err, fall.fehler) || geaendert != nil {
			t.Errorf("%s: %v, geändert %q; erwartet %v und nichts geändert", was, err, geaendert, fall.fehler)
		}
		if woerter, err := LadeSchlagworteDesTitels(ctx, pool, momo); err != nil || len(woerter) != 0 {
			t.Errorf("%s: der gültige Titel trägt %q (%v), erwartet keins", was, woerter, err)
		}
	}
	if _, geaendert, err := SetzeSchlagwortAnTiteln(ctx, pool, SchlagwortAnTiteln{Wort: "Steinzeit", TitelIDs: slices.Repeat([]string{momo}, schlagwortTitelMax)}); err != nil || len(geaendert) != 1 {
		t.Errorf("an der Grenze: geändert %q (%v), erwartet den einen Titel", geaendert, err)
	}
}

// Zwei Plätze geben denselben Titeln zugleich verschiedene Wörter, der eine in umgekehrter Folge. Läse
// einer die Wörter, bevor er den Titel sperrt, überschriebe er das Wort des anderen.
func TestSetzeSchlagwortAnTiteln_ZweiPlaetzeVerlierenNichts(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()
	titel := make([]string, 6)
	for i := range titel {
		titel[i] = legeSchlagwortTitelAn(t, pool, fmt.Sprintf("Band %d", i))
	}
	umgekehrt := slices.Clone(titel)
	slices.Reverse(umgekehrt)

	const runden = 20
	for runde := range runden {
		var beide sync.WaitGroup
		fehler := make([]error, 2)
		for platz, ids := range [][]string{titel, umgekehrt} {
			beide.Go(func() {
				_, _, fehler[platz] = SetzeSchlagwortAnTiteln(ctx, pool, SchlagwortAnTiteln{Wort: fmt.Sprintf("Platz %d Runde %d", platz, runde), TitelIDs: ids})
			})
		}
		beide.Wait()
		if err := errors.Join(fehler...); err != nil {
			t.Fatalf("Runde %d: %v", runde, err)
		}
	}
	for _, id := range titel {
		if woerter, err := LadeSchlagworteDesTitels(ctx, pool, id); err != nil || len(woerter) != 2*runden {
			t.Errorf("ein Titel trägt %d Wörter (%v), erwartet %d: Eins ging verloren", len(woerter), err, 2*runden)
		}
	}
}
