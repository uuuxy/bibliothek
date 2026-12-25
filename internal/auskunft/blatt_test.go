package auskunft

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pdftest"
)

// Das Blatt schreibt jede Art eines Lesers aus. Die Arten stehen in den Prüffällen, die Server
// und Browser beide lesen; eine Art, die dsgvoLeserart nicht kennt, stünde mit ihrem Wert aus
// der Datenbank auf dem Blatt.
func TestDSGVOLeserart_SchreibtJedeArtAus(t *testing.T) {
	const faelleDatei = "../../frontend/src/lib/components/leser/leserArt.faelle.json"
	roh, err := os.ReadFile(faelleDatei)
	if err != nil {
		t.Fatalf("Prüffälle lesen: %v", err)
	}
	var pruefung struct {
		Arten []struct {
			Art string `json:"art"`
		} `json:"arten"`
	}
	if err := json.Unmarshal(roh, &pruefung); err != nil {
		t.Fatalf("Prüffälle: %v", err)
	}
	if len(pruefung.Arten) < 7 {
		t.Fatalf("%d Arten — erwartet mindestens 7: liest der Test noch auf leserArt.faelle.json?",
			len(pruefung.Arten))
	}
	for _, a := range pruefung.Arten {
		if dsgvoLeserart(a.Art) == a.Art {
			t.Errorf("%s: Die Auskunft schreibt die Art nicht aus", a.Art)
		}
	}
}

// Geburtsdatum und Schuleintritt kommen als Text aus der Datenbank; auf dem Blatt stehen sie wie
// jeder andere Tag.
func TestBlatt_TageAusDerDatenbankStehenDeutsch(t *testing.T) {
	geboren, eintritt := "2013-03-14", "2023-09-04"
	roh, err := ErzeugeBlatt(Antwort{Stammdaten: Stammdaten{Geburtsdatum: &geboren, SchulEintrittAm: &eintritt}}, pdf.SchuleInfo{})
	if err != nil {
		t.Fatal(err)
	}
	texte := pdftest.TexteInReihenfolge(t, roh)
	for feld, tag := range map[string]string{"Geburtsdatum": "14.03.2013", "Schuleintritt": "04.09.2023"} {
		stelle := slices.Index(texte, feld)
		if stelle < 0 || texte[stelle+1] != tag {
			t.Errorf("%s steht nicht als %s auf dem Blatt: %q", feld, tag, texte)
		}
	}
}
