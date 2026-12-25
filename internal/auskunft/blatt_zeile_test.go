package auskunft

import (
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pdftest"
)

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
