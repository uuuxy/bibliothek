package auskunft

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/pdfzeichen"
)

// Eine Bezeichnung, die breiter ist als ihre Spalte, bricht dort um, statt in den Wert daneben
// zu laufen: Jedes gedruckte Stück passt in die Spalte ohne die Ränder der Zelle, und die Stücke
// ergeben in ihrer Folge die ganze Bezeichnung. Beide Bezeichnungen stehen in jeder Auskunft über
// einen Leser aus der bisherigen Software.
func TestDSGVOZeile_LangeBezeichnungBrichtInIhrerSpalteUm(t *testing.T) {
	a := Antwort{Stammdaten: Stammdaten{Altdaten: json.RawMessage(`{"Angabe":"Wert"}`)}}
	roh, err := ErzeugeBlatt(a, pdf.SchuleInfo{Name: "Testschule"})
	if err != nil {
		t.Fatal(err)
	}
	texte := pdftest.TexteInReihenfolge(t, roh)
	platz := bezeichnungsSpalte - 2*pdfzeichen.NewDokument().GetCellMargin()
	for _, bezeichnung := range []string{"Aus der bisherigen Bibliothekssoftware: Angaben", "Von einem ähnlichen Leser unterschieden am"} {
		erstes := strings.Fields(bezeichnung)[0] + " "
		gefunden := false
		for i, text := range texte {
			if !strings.HasPrefix(bezeichnung, text) || !strings.HasPrefix(text, erstes) {
				continue
			}
			stuecke := []string{text}
			for j := i + 1; j < len(texte) && strings.Join(stuecke, " ") != bezeichnung; j++ {
				stuecke = append(stuecke, texte[j])
			}
			if strings.Join(stuecke, " ") != bezeichnung {
				continue
			}
			gefunden = true
			for _, stueck := range stuecke {
				if breite := pdftest.Breite(stueck, pdfzeichen.Schrift, "B", zeilenSchrift); breite > platz {
					t.Errorf("%q steht %.1f mm breit, die Spalte lässt %.1f mm", stueck, breite, platz)
				}
			}
		}
		if !gefunden {
			t.Errorf("%q steht nicht in Stücken hintereinander auf dem Blatt: %q", bezeichnung, texte)
		}
	}
}

// Ein Wert, der über das Ende der Seite reicht, läuft auf der nächsten weiter, und die Zeile
// danach steht auf der Seite, auf der er endet, statt erst auf einer neuen.
func TestDSGVOZeile_LangerWertLaeuftAufDerNaechstenSeiteWeiter(t *testing.T) {
	a := Antwort{Stammdaten: Stammdaten{Bemerkung: strings.Repeat("Lange Bemerkung zur Probe ", 300) + "ENDE"}}
	roh, err := ErzeugeBlatt(a, pdf.SchuleInfo{Name: "Testschule"})
	if err != nil {
		t.Fatalf("ErzeugeBlatt: %v", err)
	}
	for i, texte := range pdftest.TexteJeSeite(t, roh) {
		if !slices.ContainsFunc(texte, func(s string) bool { return strings.HasSuffix(s, "ENDE") }) {
			continue
		}
		if !slices.Contains(texte, "Gesperrt") {
			t.Errorf("Seite %d: Die Bemerkung endet hier, die Zeile „Gesperrt“ steht nicht auf dieser Seite", i+1)
		}
		return
	}
	t.Fatal("das Ende der Bemerkung steht auf keiner Seite")
}
