package theke

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/google/uuid"
)

// Ein Buch aus der bisherigen Bibliothekssoftware trägt den Strichcode 1984000012340, gedruckt steht
// darauf 1984 (erfundene Nummern). Gescannt bucht es sofort. Getippt bucht „1984“ nichts, denn so kann auch
// ein Titel heißen: Die Theke zeigt die Treffer, und das Exemplar steht darunter.
func TestAltesEtikett_GescanntBuchtGetipptZeigt(t *testing.T) {
	const strichcode, aufdruck = "1984000012340", "1984"
	w := baueNachbuchWelt(t)
	if _, err := w.pool.Exec(context.Background(), `UPDATE buecher_exemplare SET barcode_id = $1 WHERE id = $2`, strichcode, w.exemplarID); err != nil {
		t.Fatalf("Strichcode setzen: %v", err)
	}
	roman := testdaten.LegeTitelAn(t, w.pool, "1984")
	testdaten.LegeExemplarAn(t, w.pool, roman, "B-ROMAN-1", true, "")
	suche := func(text string) (treffer suchErgebnis) {
		t.Helper()
		w.lies(t, w.srv.Suche(repository.NewLeserAbfragen(w.pool), repository.NewKatalogAbfragen(w.pool)),
			"/api/search?q="+url.QueryEscape(text), &treffer)
		return treffer
	}

	for _, leser := range []string{"", w.anna} {
		code, r, rumpf := w.scanne(t, aufdruck, uuid.NewString(), leser)
		if code != http.StatusOK || r.Art != "search_results" {
			t.Errorf("getippt, Leser %q: %d %s, erwartet die Suche", leser, code, rumpf)
		}
		if n, _ := w.offen(t); n != 0 {
			t.Fatalf("getippt, Leser %q: %d offene Ausleihen, erwartet keine", leser, n)
		}
	}
	treffer := suche(aufdruck)
	if len(treffer.Exemplare) != 1 || treffer.Exemplare[0].ID != w.exemplarID || treffer.Exemplare[0].Barcode != strichcode ||
		treffer.Exemplare[0].Titel != "Nachbuch-Tür-Band" {
		t.Errorf("Suche nach %q: Exemplare %+v, erwartet das Buch mit dem Strichcode %s", aufdruck, treffer.Exemplare, strichcode)
	}
	if len(treffer.Titel) != 1 || treffer.Titel[0].ID != roman {
		t.Errorf("Suche nach %q: Titel %+v, erwartet den Roman", aufdruck, treffer.Titel)
	}
	for _, text := range []string{"Anna", "198", strichcode} {
		if treffer := suche(text); treffer.Exemplare == nil || len(treffer.Exemplare) != 0 {
			t.Errorf("Suche nach %q: Exemplare %#v, erwartet eine leere Liste, kein null", text, treffer.Exemplare)
		}
	}

	if code, r, rumpf := w.scanne(t, strichcode, uuid.NewString(), w.anna); code != http.StatusOK || r.Art != "ausleihe" {
		t.Fatalf("gescannt mit Anna: %d %s, erwartet die Ausleihe", code, rumpf)
	}
	if n, bei := w.offen(t); n != 1 || bei != w.anna {
		t.Errorf("gescannt: %d offene Ausleihen bei %q, erwartet eine bei Anna", n, bei)
	}
	if code, r, rumpf := w.scanne(t, strichcode, uuid.NewString(), ""); code != http.StatusOK || r.Art != "rueckgabe" {
		t.Errorf("gescannt ohne Leser: %d %s, erwartet die Rückgabe", code, rumpf)
	}
}
