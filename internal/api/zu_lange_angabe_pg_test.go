package api_test

import (
	"net/http"
	"strings"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/routertest"
	"bibliothek/internal/tuertest"
)

// Ein Text, der nicht in seine Spalte passt, ist eine Eingabe, die sich kürzen lässt: Die Antwort
// nennt die Grenze. Geprüft an Türen, die ihren Fehler auf verschiedenen Wegen beantworten; die
// Übersetzung steht einmal in internal/apierrors (meldungZuLang).
func TestZuLangeAngabe_NenntDieGrenze(t *testing.T) {
	pool := pgtest.Pool(t)
	_, rufe := routertest.MitAufruf(t, pool)
	lang := strings.Repeat("x", 300)

	for _, f := range []struct{ name, pfad, rumpf, meldung string }{
		{"Untertitel eines neuen Titels", "/api/books", `{"title":"Zu lang","author":"A","stock":0,"untertitel":"` + lang + `"}`,
			"Eine Angabe ist zu lang, höchstens 255 Zeichen"},
		{"Vorname eines neuen Schülers", "/api/schueler", `{"vorname":"` + lang + `","nachname":"N","klasse":"05A","geburtsdatum":"2014-01-01"}`,
			"Eine Angabe ist zu lang, höchstens 100 Zeichen"},
		{"Name eines Lieferanten", "/api/lieferanten", `{"name":"` + lang + `","email":"a@example.org","customerNumber":"1"}`,
			"Eine Angabe ist zu lang, höchstens 255 Zeichen"},
	} {
		t.Run(f.name, func(t *testing.T) {
			rec := rufe(t, http.MethodPost, f.pfad, f.rumpf)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("POST %s: Status %d, erwartet 400: %s", f.pfad, rec.Code, rec.Body.String())
			}
			if got := tuertest.Fehlermeldung(t, rec); got != f.meldung {
				t.Errorf("POST %s: Meldung %q, erwartet %q", f.pfad, got, f.meldung)
			}
		})
	}
}
