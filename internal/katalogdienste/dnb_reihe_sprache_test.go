package katalogdienste

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
)

// Reihe und Sprache aus einem Satz der DNB. Die Felder sind gekürzte Antworten der DNB.
func TestSucheDNB_ReiheUndSprache(t *testing.T) {
	const verlag = `<datafield tag="264" ind1=" " ind2="1"><subfield code="b">Carlsen</subfield></datafield>`
	faelle := []struct {
		name, felder, reihe, sprache string
	}{
		{
			name: "Reihe mit Bandzählung, Sprache des Textes",
			felder: `<datafield tag="041" ind1=" " ind2=" "><subfield code="a">ger</subfield></datafield>
				<datafield tag="490" ind1="0" ind2=" "><subfield code="a">EinFach Deutsch</subfield><subfield code="v">Bd. 3</subfield></datafield>`,
			reihe: "EinFach Deutsch", sprache: "Deutsch",
		},
		{
			name:    "zweisprachig, die Sprache der Vorlage zählt nicht",
			felder:  `<datafield tag="041" ind1="1" ind2=" "><subfield code="a">ger</subfield><subfield code="a">tur</subfield><subfield code="h">eng</subfield></datafield>`,
			sprache: "Deutsch, Türkisch",
		},
		{
			name: "zwei Reihen: die erste, ohne Klammern und Satzzeichen",
			felder: `<datafield tag="490" ind1="0" ind2=" "><subfield code="a">[Fischer-Taschenbücher] ;</subfield></datafield>
				<datafield tag="490" ind1="0" ind2=" "><subfield code="a">Zweite Reihe</subfield></datafield>`,
			reihe: "Fischer-Taschenbücher",
		},
		{
			name:   "die Klammer um einen Teil bleibt ganz: vorn",
			felder: `<datafield tag="490" ind1="0" ind2=" "><subfield code="a">[Ullstein-Bücher] Ullstein-Buch ;</subfield></datafield>`,
			reihe:  "[Ullstein-Bücher] Ullstein-Buch",
		},
		{
			name:   "die Klammer um einen Teil bleibt ganz: hinten",
			felder: `<datafield tag="490" ind1="0" ind2=" "><subfield code="a">Lesehefte Politik für die Sekundarstufe I [eins]</subfield></datafield>`,
			reihe:  "Lesehefte Politik für die Sekundarstufe I [eins]",
		},
		{
			name:   "zwei Klammern sind keine um alles",
			felder: `<datafield tag="490" ind1="0" ind2=" "><subfield code="a">[Die Reihe] im [Verlag]</subfield></datafield>`,
			reihe:  "[Die Reihe] im [Verlag]",
		},
		{
			name:   "die Reihe nennt nur den Verlag",
			felder: verlag + `<datafield tag="490" ind1="0" ind2=" "><subfield code="a">CARLSEN</subfield><subfield code="v">1234</subfield></datafield>`,
		},
		{
			name:   "die Reihe nennt mehr als den Verlag",
			felder: verlag + `<datafield tag="490" ind1="0" ind2=" "><subfield code="a">Carlsen Comics</subfield></datafield>`,
			reihe:  "Carlsen Comics",
		},
		{
			name:   "ein Code ohne deutschen Namen bleibt weg",
			felder: `<datafield tag="041" ind1=" " ind2=" "><subfield code="a">und</subfield></datafield>`,
		},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			client := NewMetadatenClient()
			client.SetzeHTTPClientFuerTest(&http.Client{Transport: &mockTransport{
				roundTripFunc: func(*http.Request) (*http.Response, error) {
					koerper := `<searchRetrieveResponse xmlns="http://www.loc.gov/zing/srw/"><records><record><recordData>
						<record xmlns="http://www.loc.gov/MARC21/slim">
						<datafield tag="245" ind1="1" ind2="0"><subfield code="a">Reihen-Probe</subfield></datafield>` + f.felder + `</record>
						</recordData></record></records></searchRetrieveResponse>`
					return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewBufferString(koerper))}, nil
				},
			}})
			ergebnis, err := client.SucheDNBNachISBN(context.Background(), "9783161484100")
			if err != nil {
				t.Fatalf("SucheDNBNachISBN: %v", err)
			}
			if ergebnis.Reihe != f.reihe || ergebnis.Sprache != f.sprache {
				t.Errorf("Reihe %q, Sprache %q; erwartet %q und %q", ergebnis.Reihe, ergebnis.Sprache, f.reihe, f.sprache)
			}
		})
	}
}

// Die Namen stehen in der Reihenfolge der Quelle, jeder einmal; Google hängt das Land an.
func TestSpracheAusCodes(t *testing.T) {
	faelle := []struct {
		codes []string
		soll  string
	}{
		{nil, ""},
		{[]string{""}, ""},
		{[]string{"en"}, "Englisch"},
		{[]string{"pt-BR"}, "Portugiesisch"},
		{[]string{" GER ", "de", "fre"}, "Deutsch, Französisch"},
		{[]string{"mul", "lat"}, "Lateinisch"},
	}
	for _, f := range faelle {
		if got := spracheAusCodes(f.codes); got != f.soll {
			t.Errorf("spracheAusCodes(%q) = %q, erwartet %q", f.codes, got, f.soll)
		}
	}
}
