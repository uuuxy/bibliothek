package theke

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/tuertest"
)

type festeOmnibox struct{ ergebnis *service.OmniboxErgebnis }

func (o *festeOmnibox) VerarbeiteEingabe(context.Context, service.OmniboxEingabe) (*service.OmniboxErgebnis, error) {
	return o.ergebnis, nil
}

// Nach einer Ausleihe und nach einer Rückgabe an der Theke, eines Buchs wie eines Geräts, geht
// ein Rundruf an die Arbeitsplätze; ein gescannter Ausweis, ein Hinweis ohne Buchung und die
// Auskunft zu einem Gerät lösen keinen aus.
func TestEingabeVerarbeiten_RundrufBeiAusleiheUndRueckgabe(t *testing.T) {
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	scan := func(ergebnis *service.OmniboxErgebnis) func() {
		return func() {
			req := httptest.NewRequest(http.MethodPost, "/api/action", strings.NewReader(`{"query":"B-1"}`))
			req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
				&auth.Claims{Rolle: auth.RolleAdmin, KontoID: "u1"}))
			w := httptest.NewRecorder()
			(&Tueren{Basis: &tuer.Basis{Broker: broker}}).EingabeVerarbeiten(&festeOmnibox{ergebnis})(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("Scan mit Ergebnis %q: Status %d: %s", ergebnis.Art, w.Code, w.Body.String())
			}
		}
	}

	buch := &repository.Exemplar{ID: "c1", BarcodeID: "B-1", Titel: "Rundruf-Band"}
	geraet := &repository.Geraet{ID: "g1", BarcodeID: "G-1", Modellname: "Rundruf-Tablet"}
	leser := &repository.Leser{ID: "l1"}
	for _, f := range []struct {
		name     string
		ergebnis *service.OmniboxErgebnis
		ereignis string
	}{
		{"Ausleihe", &service.OmniboxErgebnis{Art: "ausleihe", Exemplar: buch, Leser: leser}, "ausleihe"},
		{"Rückgabe", &service.OmniboxErgebnis{Art: "rueckgabe", Exemplar: buch, Leser: leser}, "rueckgabe"},
		{"fremder Rückgabe", &service.OmniboxErgebnis{Art: "rueckgabe", Exemplar: buch, Leser: leser, Fremdrueckgabe: true}, "fremdrueckgabe"},
		{"Ausleihe eines Geräts", &service.OmniboxErgebnis{Art: "ausleihe", Geraet: geraet, Leser: leser}, "ausleihe"},
		{"Rückgabe eines Geräts", &service.OmniboxErgebnis{Art: "rueckgabe", Geraet: geraet, Leser: leser}, "rueckgabe"},
	} {
		rundrufe := rundrufeNach(scan(f.ergebnis))
		if len(rundrufe) != 1 || !strings.Contains(rundrufe[0], `"event":"`+f.ereignis+`"`) || !strings.Contains(rundrufe[0], `"student_id":"l1"`) {
			t.Errorf("nach %s: Rundrufe %q — erwartet genau einen mit event %q und der Kennung des Lesers", f.name, rundrufe, f.ereignis)
			continue
		}
		// Den Rundruf bekommt jede Sitzung, auch das Kollegium. Was ausgeliehen wurde, steht nicht
		// darin: Mit der Kennung des Lesers ergäbe es eine Lesehistorie neben der befristeten.
		for _, angabe := range []string{"Rundruf-Band", "B-1", `"c1"`, "Rundruf-Tablet", "G-1", `"g1"`} {
			if strings.Contains(rundrufe[0], angabe) {
				t.Errorf("nach %s: Rundruf %s nennt, was ausgeliehen wurde (%s)", f.name, rundrufe[0], angabe)
			}
		}
	}
	for _, f := range []struct {
		name     string
		ergebnis *service.OmniboxErgebnis
	}{
		{"einem gescannten Ausweis", &service.OmniboxErgebnis{Art: "student"}},
		{"einem Hinweis ohne Buchung", &service.OmniboxErgebnis{Art: "info", Exemplar: buch}},
		{"der Auskunft zu einem Gerät", &service.OmniboxErgebnis{Art: "geraet_check", Geraet: geraet}},
		{"dem zweiten Scan eines Buchs, das schon im Abholfach liegt",
			&service.OmniboxErgebnis{Art: "abholfach", Exemplar: buch, HatVormerkung: true, LagSchonImAbholfach: true}},
	} {
		if rundrufe := rundrufeNach(scan(f.ergebnis)); len(rundrufe) != 0 {
			t.Errorf("nach %s: Rundrufe %q — erwartet keinen", f.name, rundrufe)
		}
	}
	// Hat die Rückkehr eines Verlusts eine Forderung storniert, laden alle offenen Akten nach: Wessen
	// Forderung es war, weiß die Tür nicht.
	verlust := &service.OmniboxErgebnis{Art: "info", Exemplar: buch, ForderungGeaendert: true}
	if rundrufe := rundrufeNach(scan(verlust)); len(rundrufe) != 1 ||
		!strings.Contains(rundrufe[0], `"event":"aenderung"`) || strings.Contains(rundrufe[0], "student_id") {
		t.Errorf("nach der Rückkehr eines Verlusts: Rundrufe %q — erwartet genau einen „aenderung“ ohne Leser", rundrufe)
	}
	// Legt der Scan einem Wartenden ein Buch ins Abholfach, ändert sich auch dessen Akte: Eine Meldung
	// ohne Leser lädt jede offene Akte einmal, die des Lesers eingeschlossen.
	for _, f := range []struct {
		name     string
		ergebnis *service.OmniboxErgebnis
	}{
		{"einer Rückgabe für einen Wartenden",
			&service.OmniboxErgebnis{Art: "rueckgabe", Exemplar: buch, Leser: leser, HatVormerkung: true}},
		{"einer Ausleihe, die das Abholfach weitergibt",
			&service.OmniboxErgebnis{Art: "ausleihe", Exemplar: buch, Leser: leser, AbholfachJetztFuer: "Ben, 8G2"}},
		{"der Rückkehr eines gesperrten Buchs für einen Wartenden",
			&service.OmniboxErgebnis{Art: "info", Exemplar: buch, HatVormerkung: true}},
		{"dem Zurücklegen eines Buchs aus dem Regal",
			&service.OmniboxErgebnis{Art: "abholfach", Exemplar: buch, HatVormerkung: true}},
	} {
		if rundrufe := rundrufeNach(scan(f.ergebnis)); len(rundrufe) != 1 ||
			!strings.Contains(rundrufe[0], `"event":"aenderung"`) || strings.Contains(rundrufe[0], "student_id") {
			t.Errorf("nach %s: Rundrufe %q — erwartet genau einen „aenderung“ ohne Leser", f.name, rundrufe)
		}
	}
}
