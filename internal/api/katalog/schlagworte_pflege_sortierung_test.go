package katalog

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
)

// Die Schlagwort-Pflege prüft die Sortierung, bevor sie die Datenbank fragt: Ohne Datenbank stürzte
// der Test sonst ab, und das ist der Nachweis der Reihenfolge. Die Meldung nennt die Spalten der Liste.
func TestSchlagwortPflege_UnbekannteSortierungIstEin400(t *testing.T) {
	tueren := &Tueren{Basis: &tuer.Basis{}}
	for _, f := range []struct {
		name    string
		anfrage string
		imText  string
	}{
		{"Spalte", "/api/schlagworte/pflege?sortierung=verlag",
			"Möglich sind wort, titel, filter oder leer für das Alphabet."},
		{"Richtung", "/api/schlagworte/pflege?sortierung=titel&richtung=runter",
			"Die Richtung „runter“ gibt es nicht"},
	} {
		t.Run(f.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tueren.SchlagworteZurPflege().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, f.anfrage, nil))
			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), f.imText) {
				t.Errorf("GET %s = %d %s, erwartet 400 mit „%s“", f.anfrage, rec.Code, rec.Body.String(), f.imText)
			}
		})
	}
}
