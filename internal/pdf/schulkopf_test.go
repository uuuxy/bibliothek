package pdf

import (
	"testing"
	"time"
)

// Der Betreff der Rechnung nennt, wofür sie Ersatz fordert: Bei einem beschädigten Buch hieße
// „für verlorene Medien“, das Kind hätte es nicht zurückgegeben.
func TestRechnung_BetreffNenntWofuer(t *testing.T) {
	for _, fall := range []struct {
		name       string
		positionen []RechnungsPosition
		betreff    string
	}{
		{"verloren", []RechnungsPosition{{Titel: "Atlas", Verloren: true}}, "Ersatzforderung für verlorene Medien"},
		{"beschädigt", []RechnungsPosition{{Titel: "Atlas"}}, "Ersatzforderung für beschädigte Medien"},
		{"beides", []RechnungsPosition{{Titel: "Atlas", Verloren: true}, {Titel: "Globus"}}, "Ersatzforderung für verlorene und beschädigte Medien"},
	} {
		t.Run(fall.name, func(t *testing.T) {
			for i := range fall.positionen {
				fall.positionen[i].Barcode = "B-1"
				fall.positionen[i].Ausleihdatum = time.Now()
				fall.positionen[i].Ersatzpreis = 850
			}
			roh, err := ErzeugeRechnung(Schueler{Vorname: "Ada", Nachname: "Q"}, fall.positionen, testSchule(), testZahlung())
			if err != nil {
				t.Fatal(err)
			}
			if _, da := seitenMitOrten(t, roh)[0].texte[fall.betreff]; !da {
				t.Errorf("der Betreff %q steht nicht auf dem Blatt", fall.betreff)
			}
		})
	}
}
