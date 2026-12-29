package katalog

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/katalogdienste"
)

// baueISBNAnfrage baut den GET für eine ISBN. Den Platzhalter {isbn} füllt im Betrieb der
// Mux (api_routen.go); die Route selbst prüft er auch.
func baueISBNAnfrage(isbn string) *http.Request {
	anfrage := httptest.NewRequest(http.MethodGet, "/api/lookup/x", nil)
	anfrage.SetPathValue("isbn", isbn)
	return anfrage
}

func TestISBNSuche_LehntUngueltigeISBNAb(t *testing.T) {
	tueren := &Tueren{}
	anfrage := baueISBNAnfrage("123&foo=bar")
	rr := httptest.NewRecorder()

	tueren.ISBNSuche()(rr, anfrage)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("rr.Code = %d, erwartet %d", rr.Code, http.StatusBadRequest)
	}
}

type mockTransportForLookup struct {
	RoundTripFunc func(anfrage *http.Request) (*http.Response, error)
}

func (m *mockTransportForLookup) RoundTrip(anfrage *http.Request) (*http.Response, error) {
	return m.RoundTripFunc(anfrage)
}

func TestISBNSuche_SucheScheitert(t *testing.T) {
	mockClient := &http.Client{
		Transport: &mockTransportForLookup{
			RoundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
				return nil, errors.New("simulated network error")
			},
		},
	}

	metadaten := katalogdienste.NewMetadatenClient()
	metadaten.SetzeHTTPClientFuerTest(mockClient)

	tueren := &Tueren{Katalogdienste: metadaten}

	// 9783161484100 ist eine gültige ISBN.
	anfrage := baueISBNAnfrage("9783161484100")
	rr := httptest.NewRecorder()

	tueren.ISBNSuche()(rr, anfrage)

	// Ein Ausfall des Netzes ist kein fehlender Treffer: keine Quelle erreichbar → 502
	// (lookup_ausfall_test.go), nur „erreichbar ohne Treffer" → 404.
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("ISBNSuche: Status %d, erwartet %d: %s", rr.Code, http.StatusBadGateway, rr.Body.String())
	}
}

// findeISBNMitDNB fragt die Tür nach einer ISBN, zu der die DNB die genannten Datenfelder meldet;
// die übrigen Katalogdienste kennen sie nicht.
func findeISBNMitDNB(t *testing.T, datenfelder string) *httptest.ResponseRecorder {
	t.Helper()
	dnbXML := `<?xml version="1.0" encoding="UTF-8"?>
<searchRetrieveResponse xmlns="http://www.loc.gov/zing/srw/">
  <records>
    <record>
      <recordData>
        <record xmlns="http://www.loc.gov/MARC21/slim">` + datenfelder + `</record>
      </recordData>
    </record>
  </records>
</searchRetrieveResponse>`
	mockTr := &mockTransportForLookup{
		RoundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
			status, koerper := http.StatusNotFound, ""
			if strings.Contains(anfrage.URL.String(), "services.dnb.de") {
				status, koerper = http.StatusOK, dnbXML
			}
			return &http.Response{
				StatusCode: status,
				Body:       io.NopCloser(strings.NewReader(koerper)),
				Header:     make(http.Header),
			}, nil
		},
	}
	metadaten := katalogdienste.NewMetadatenClient()
	metadaten.SetzeHTTPClientFuerTest(&http.Client{Transport: mockTr})
	tueren := &Tueren{Katalogdienste: metadaten}

	rr := httptest.NewRecorder()
	tueren.ISBNSuche()(rr, baueISBNAnfrage("9783161484100"))

	if rr.Code != http.StatusOK {
		t.Fatalf("ISBNSuche: Status %d, erwartet %d: %s", rr.Code, http.StatusOK, rr.Body.String())
	}
	return rr
}

func TestISBNSuche_Erfolg(t *testing.T) {
	rr := findeISBNMitDNB(t, `
          <datafield tag="245" ind1="1" ind2="0">
            <subfield code="a">Mocked Title</subfield>
          </datafield>
          <datafield tag="100" ind1="1" ind2=" ">
            <subfield code="a">Mocked Author</subfield>
          </datafield>`)

	erwartetesJSON := `"title":"Mocked Title"`
	if !strings.Contains(rr.Body.String(), erwartetesJSON) {
		t.Fatalf("ISBNSuche: Antwort %s, erwartet darin %s", rr.Body.String(), erwartetesJSON)
	}
}

// Reihe und Sprache füllen die Titelmaske unter den Namen ihrer Felder.
func TestISBNSuche_ReiheUndSprache(t *testing.T) {
	rr := findeISBNMitDNB(t, `
          <datafield tag="041" ind1=" " ind2=" "><subfield code="a">ger</subfield></datafield>
          <datafield tag="245" ind1="1" ind2="0"><subfield code="a">Woyzeck</subfield></datafield>
          <datafield tag="490" ind1="0" ind2=" "><subfield code="a">EinFach Deutsch</subfield></datafield>`)

	for _, erwartet := range []string{`"reihe":"EinFach Deutsch"`, `"sprache":"Deutsch"`} {
		if !strings.Contains(rr.Body.String(), erwartet) {
			t.Errorf("ISBNSuche: Antwort %s, erwartet darin %s", rr.Body.String(), erwartet)
		}
	}
}

// Nennt der Titel zwei Jahrgänge, trägt die Antwort die Spanne in „jahrgangVon" und
// „jahrgangBis". Das Titelfeld ist das der DNB zur ISBN 9783141096835.
func TestISBNSuche_SpanneAusDemTitel(t *testing.T) {
	rr := findeISBNMitDNB(t, `
          <datafield tag="245" ind1="1" ind2="0">
            <subfield code="a">EinFach Deutsch Unterrichtsmodelle</subfield>
            <subfield code="b">John Green: Eine wie Alaska Klassen 8 - 10</subfield>
          </datafield>`)

	var antwort struct {
		JahrgangVon int `json:"jahrgangVon"`
		JahrgangBis int `json:"jahrgangBis"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort nicht lesbar: %v — %s", err, rr.Body.String())
	}
	if antwort.JahrgangVon != 8 || antwort.JahrgangBis != 10 {
		t.Fatalf("jahrgangVon = %d, jahrgangBis = %d, erwartet 8 und 10 — %s", antwort.JahrgangVon, antwort.JahrgangBis, rr.Body.String())
	}
}

// Führt die DNB das Buch als Schulbuch, steht das in der Antwort, eine Lernhilfe nicht. Welcher Satz
// ein Schulbuch beschreibt, prüft TestIstSchulbuch_SachgruppeUndWarengruppe.
func TestISBNSuche_SchlaegtLernmittelVor(t *testing.T) {
	for _, fall := range []struct {
		name, warengruppe string
		erwartet          bool
	}{
		{"Schulbuch", "(VLB-WN)1810: Schulbücher Allgemeinbildende Schulen", true},
		{"Lernhilfe", "(VLB-WN)1844: Lernhilfen", false},
	} {
		t.Run(fall.name, func(t *testing.T) {
			rr := findeISBNMitDNB(t, `
          <datafield tag="082" ind1="7" ind2="4"><subfield code="a">S</subfield></datafield>
          <datafield tag="245" ind1="1" ind2="0"><subfield code="a">Mathematik 7</subfield></datafield>
          <datafield tag="653" ind1=" " ind2=" "><subfield code="a">`+fall.warengruppe+`</subfield></datafield>`)

			var antwort struct {
				LernmittelVorschlag *bool `json:"lernmittelVorschlag"`
			}
			if err := json.Unmarshal(rr.Body.Bytes(), &antwort); err != nil {
				t.Fatalf("Antwort nicht lesbar: %v — %s", err, rr.Body.String())
			}
			if antwort.LernmittelVorschlag == nil || *antwort.LernmittelVorschlag != fall.erwartet {
				t.Fatalf("lernmittelVorschlag ist nicht %t — %s", fall.erwartet, rr.Body.String())
			}
		})
	}
}

func TestISBNSuche_LehntFehlendeISBNAb(t *testing.T) {
	tueren := &Tueren{}
	// Nur Leerzeichen im Platzhalter: nach dem Trimmen ist die ISBN leer
	anfrage := baueISBNAnfrage("   ")
	rr := httptest.NewRecorder()

	tueren.ISBNSuche()(rr, anfrage)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("rr.Code = %d, erwartet %d", rr.Code, http.StatusBadRequest)
	}
	if !strings.Contains(rr.Body.String(), "Die ISBN fehlt") {
		t.Fatalf("ISBNSuche: Antwort %s, erwartet „Die ISBN fehlt“", rr.Body.String())
	}
}
