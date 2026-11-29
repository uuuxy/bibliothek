package auskunft

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Je Zeile der Altsoftware eine Zeile auf dem Blatt, nach Tabelle und Spalte geordnet. Ohne Altdaten steht
// nichts da, und was eine andere Form hat, steht im Wortlaut da.
func TestAltdatenZeilen(t *testing.T) {
	for name, f := range map[string]struct {
		roh  string
		want []altdatenZeile
	}{
		"ohne":          {"", nil},
		"leere Liste":   {"[]", nil},
		"andere Form":   {`{"Geschlecht": 1}`, []altdatenZeile{{"Angaben", `{"Geschlecht": 1}`}}},
		"zwei Zeilen":   {`[{"Verrechnung": [{"Text": "Atlas"}], "Leser": [{"Ort": "B", "Adresse": "A"}]}]`, []altdatenZeile{{"Leser", "Adresse: A · Ort: B"}, {"Verrechnung", "Text: Atlas"}}},
		"zwei Personen": {`[{"Leser": [{"Nr": "1"}]}, {"Leser": [{"Nr": "2"}]}]`, []altdatenZeile{{"Leser", "Nr: 1"}, {"Leser", "Nr: 2"}}},
	} {
		if diff := cmp.Diff(f.want, altdatenZeilen(json.RawMessage(f.roh))); diff != "" {
			t.Errorf("%s (-erwartet +ist):\n%s", name, diff)
		}
	}
}
