package repository_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Zwei Arbeitsplätze ändern zugleich verschiedene Felder desselben Werts, etwa zwei Punkte der
// Betriebsbereitschaft. Läse und schriebe jeder den ganzen Wert, verlöre der erste seine Änderung.
func TestSetzeEinstellungsfeld_GleichzeitigGehtKeinFeldVerloren(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := t.Context()
	zustand := repository.NewBetriebszustandAbfragen(pool)
	const schluessel, anzahl = "probe_felder", 20

	var gruppe sync.WaitGroup
	fehler := make([]error, anzahl)
	for i := range anzahl {
		gruppe.Go(func() {
			fehler[i] = zustand.SetzeEinstellungsfeld(ctx, schluessel, fmt.Sprintf("Feld %d", i), fmt.Sprintf(`{"nr":%d}`, i))
		})
	}
	gruppe.Wait()
	if err := errors.Join(fehler...); err != nil {
		t.Fatalf("SetzeEinstellungsfeld: %v", err)
	}

	lade := func() map[string]struct{ Nr int } {
		t.Helper()
		roh, err := zustand.LadeEinstellungswert(ctx, schluessel)
		if err != nil {
			t.Fatalf("LadeEinstellungswert: %v", err)
		}
		var felder map[string]struct{ Nr int }
		if err := json.Unmarshal([]byte(roh), &felder); err != nil {
			t.Fatalf("Wert ist kein JSON-Objekt: %v: %s", err, roh)
		}
		return felder
	}
	felder := lade()
	if len(felder) != anzahl {
		t.Fatalf("%d Felder nach %d gleichzeitigen Änderungen, erwartet alle", len(felder), anzahl)
	}
	if got := felder["Feld 7"].Nr; got != 7 {
		t.Errorf("Feld 7 trägt %d, erwartet 7", got)
	}

	if err := zustand.LoescheEinstellungsfeld(ctx, schluessel, "Feld 7"); err != nil {
		t.Fatalf("LoescheEinstellungsfeld: %v", err)
	}
	if err := zustand.LoescheEinstellungsfeld(ctx, schluessel, "gibt es nicht"); err != nil {
		t.Errorf("LoescheEinstellungsfeld ohne das Feld: %v, erwartet keinen Fehler", err)
	}
	felder = lade()
	if _, ok := felder["Feld 7"]; ok || len(felder) != anzahl-1 {
		t.Errorf("nach dem Löschen eines Felds stehen %d Felder da, Feld 7 vorhanden: %v", len(felder), ok)
	}
}

// Ein Feld aus einem Wert zu nehmen, den es nicht gibt, legt keinen an.
func TestLoescheEinstellungsfeld_OhneWertBleibtEsLeer(t *testing.T) {
	zustand := repository.NewBetriebszustandAbfragen(pgtest.Pool(t))
	if err := zustand.LoescheEinstellungsfeld(t.Context(), "probe_felder", "Feld"); err != nil {
		t.Fatalf("LoescheEinstellungsfeld: %v", err)
	}
	if roh, err := zustand.LadeEinstellungswert(t.Context(), "probe_felder"); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("LadeEinstellungswert = %q, %v, erwartet pgx.ErrNoRows", roh, err)
	}
}
