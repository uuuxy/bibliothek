package katalog

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
)

// Die Bücher einer Signatur und die Schlagwort-Pflege prüfen die Sortierung, bevor sie die Datenbank fragen: Ohne
// Datenbank stürzte der Test sonst ab, und das ist der Nachweis der Reihenfolge. Die Meldung nennt
// die Spalten der jeweiligen Liste.
func TestListen_UnbekannteSortierungIstEin400(t *testing.T) {
	tueren := &Tueren{Basis: &tuer.Basis{}}
	for _, f := range []struct {
		name    string
		tuer    http.HandlerFunc
		anfrage string
		imText  string
	}{
		{"Signatur", tueren.TitelUnterSignatur(), "/api/signaturen/buecher?signatur=Eng+3&sortierung=exemplare",
			"Möglich sind signatur, titel, autor oder leer für die Reihenfolge im Regal."},
		{"Signatur, Richtung", tueren.TitelUnterSignatur(), "/api/signaturen/buecher?signatur=Eng+3&sortierung=titel&richtung=runter",
			"Die Richtung „runter“ gibt es nicht"},
		{"Schlagworte", tueren.SchlagworteZurPflege(), "/api/schlagworte/pflege?sortierung=verlag",
			"Möglich sind wort, titel, filter oder leer für das Alphabet."},
	} {
		t.Run(f.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			f.tuer.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, f.anfrage, nil))
			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), f.imText) {
				t.Errorf("GET %s = %d %s, erwartet 400 mit „%s“", f.anfrage, rec.Code, rec.Body.String(), f.imText)
			}
		})
	}
}
