package tuer

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/repository"
)

// Spalte und Richtung kommen so an, wie die Oberfläche sie schickt; leer ist die Vorgabe der Liste.
func TestLeseSortierung(t *testing.T) {
	erlaubt := []string{"titel", "autor"}
	for _, f := range []struct {
		anfrage string
		want    repository.Sortierung
	}{
		{"", repository.Sortierung{}},
		{"?richtung=ab", repository.Sortierung{Absteigend: true}},
		{"?sortierung=titel", repository.Sortierung{Spalte: "titel"}},
		{"?sortierung=titel&richtung=auf", repository.Sortierung{Spalte: "titel"}},
		{"?sortierung=autor&richtung=ab", repository.Sortierung{Spalte: "autor", Absteigend: true}},
		{"?sortierung=+autor+&richtung=+ab", repository.Sortierung{Spalte: "autor", Absteigend: true}},
	} {
		got, fehler := LeseSortierung(httptest.NewRequest(http.MethodGet, "/liste"+f.anfrage, nil), erlaubt, "die Vorgabe")
		if fehler != nil {
			t.Errorf("LeseSortierung(%q): %v, erwartet %+v", f.anfrage, fehler, f.want)
			continue
		}
		if got != f.want {
			t.Errorf("LeseSortierung(%q) = %+v, erwartet %+v", f.anfrage, got, f.want)
		}
	}
}

// Eine Spalte, die die Liste nicht kennt, und eine dritte Richtung sind ein 400, keine stille
// Vorgabe; die Meldung nennt, was geht. Der Wert landet in einem ORDER BY, darum auch die Fälle mit
// SQL im Namen.
func TestLeseSortierung_UnbekanntIstEin400(t *testing.T) {
	erlaubt := []string{"titel", "autor"}
	for _, f := range []struct {
		anfrage, imText string
	}{
		{"?sortierung=verlag", "Die Sortierung „verlag“ gibt es nicht. Möglich sind titel, autor oder leer für die Vorgabe."},
		{"?sortierung=titel+DESC+--", "Die Sortierung „titel DESC --“ gibt es nicht"},
		{"?sortierung=%28SELECT+1%29", "Die Sortierung „(SELECT 1)“ gibt es nicht"},
		{"?sortierung=Titel", "Die Sortierung „Titel“ gibt es nicht"},
		{"?sortierung=titel&richtung=aufwaerts", "Die Richtung „aufwaerts“ gibt es nicht. Möglich sind auf und ab."},
	} {
		_, fehler := LeseSortierung(httptest.NewRequest(http.MethodGet, "/liste"+f.anfrage, nil), erlaubt, "die Vorgabe")
		if fehler == nil {
			t.Errorf("LeseSortierung(%q): kein Fehler, erwartet 400", f.anfrage)
			continue
		}
		if fehler.Status != http.StatusBadRequest || !strings.Contains(fehler.Meldung, f.imText) {
			t.Errorf("LeseSortierung(%q) = %d „%s“, erwartet 400 mit „%s“", f.anfrage, fehler.Status, fehler.Meldung, f.imText)
		}
	}
}
