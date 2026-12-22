package katalogdienste

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Aus der Sachgruppe S der DNB und der Warengruppe des Buchhandels folgt, ob ein Buch ein Schulbuch
// ist, über die ISBN wie über die Freitextsuche. Die Felder sind echten Sätzen nachgebaut; die
// Sachgruppe S trugen dort auch Abiturhilfen (1844), Lektüreschlüssel (2851) und Lehrerbände (1824).
func TestIstSchulbuch_SachgruppeUndWarengruppe(t *testing.T) {
	const sachgruppeS = `<datafield tag="082" ind1="7" ind2="4"><subfield code="8">2\p</subfield><subfield code="a">S</subfield><subfield code="q">DE-101</subfield><subfield code="2">23sdnb</subfield></datafield>`
	warengruppe := func(angabe string) string {
		return `<datafield tag="653" ind1=" " ind2=" "><subfield code="a">(VLB-WN)` + angabe + `</subfield></datafield>`
	}
	const schulbuch = "1810: Hardcover, Softcover / Schule, Lernen/Schulbücher Allgemeinbildende Schulen"
	faelle := []struct {
		name, felder string
		want         bool
	}{
		{"Sachgruppe S und Warengruppe Schulbuch", sachgruppeS + warengruppe(schulbuch), true},
		{"Sachgruppe S, keine Warengruppe", sachgruppeS, true},
		{"Schulbuch, das der Handel auch als Lektüre führt", sachgruppeS + warengruppe("2851") + warengruppe(schulbuch), true},
		{"Abiturhilfe", sachgruppeS + warengruppe("1844: Hardcover, Softcover / Schule, Lernen/Lernhilfen, Abiturwissen/Sekundarstufe II"), false},
		{"Lektüreschlüssel, nur die Nummer", sachgruppeS + warengruppe("2851"), false},
		{"Lehrerband", sachgruppeS + warengruppe("1824: Hardcover, Softcover / Schule, Lernen/Unterrichtsvorbereitung/Sekundarstufe I"), false},
		{"Warengruppe Schulbuch ohne Sachgruppe S", warengruppe(schulbuch), false},
		{"Roman", `<datafield tag="082" ind1="7" ind2="4"><subfield code="a">830</subfield><subfield code="2">23sdnb</subfield></datafield>` +
			warengruppe("2260: Taschenbuch / Kinder- und Jugendbücher/Jugendbücher ab 12 Jahre"), false},
	}
	for _, fall := range faelle {
		t.Run(fall.name, func(t *testing.T) {
			satz := `<searchRetrieveResponse xmlns="http://www.loc.gov/zing/srw/"><records><record><recordData>
				<record xmlns="http://www.loc.gov/MARC21/slim">
				<datafield tag="245" ind1="1" ind2="0"><subfield code="a">Probeband</subfield></datafield>` + fall.felder +
				`</record></recordData></record></records></searchRetrieveResponse>`
			client := &MetadatenClient{httpClient: &http.Client{Transport: &mockTransport{
				roundTripFunc: func(*http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(satz))}, nil
				},
			}}}

			ueberISBN, err := client.sucheDNB(context.Background(), "9780306406157")
			if err != nil {
				t.Fatal(err)
			}
			if ueberISBN.IstSchulbuch != fall.want {
				t.Errorf("über die ISBN: IstSchulbuch = %v, erwartet %v", ueberISBN.IstSchulbuch, fall.want)
			}
			ueberText, err := client.SucheTextDNB(context.Background(), "Probeband")
			if err != nil {
				t.Fatal(err)
			}
			if len(ueberText) != 1 || ueberText[0].IstSchulbuch != fall.want {
				t.Errorf("über die Freitextsuche: %+v, erwartet einen Treffer mit IstSchulbuch = %v", ueberText, fall.want)
			}
		})
	}
}
