package pdfzeichen

import (
	"embed"
	"fmt"

	"github.com/phpdave11/gofpdf"
)

// Die Familien der Ausdrucke: eine für Text, eine für die Nummern unter dem Strichcode. Google hat
// Arimo und Cousine als Ersatz für Arial und Courier gezeichnet. Anders als die Standardschriften
// des PDF kennen sie jeden lateinischen Buchstaben (ş, ł, ǧ, ễ), dazu Griechisch und Kyrillisch.
const (
	Schrift     = "Arimo"
	SchriftFest = "Cousine"
)

// schriftDateien hält die Schriftdateien im Programm; ihre Lizenz (SIL Open Font License 1.1)
// liegt in schriften/ daneben.
//
//go:embed schriften/*.ttf
var schriftDateien embed.FS

// NewDokument legt ein A4-Dokument im Hochformat an, das die Schriften der Ausdrucke kennt, normal
// und fett. Jedes Dokument mit gofpdf beginnt hier; pruefung/pdfzeichen_ratsche_test.go hält das.
// Fehlt eine Schrift, meldet das Dokument den Fehler bei der Ausgabe, wie jeden anderen.
func NewDokument() *gofpdf.Fpdf {
	p := gofpdf.New("P", "mm", "A4", "")
	for _, s := range []struct{ familie, stil, datei string }{
		{Schrift, "", "Arimo-Regular.ttf"}, {Schrift, "B", "Arimo-Bold.ttf"},
		{SchriftFest, "", "Cousine-Regular.ttf"}, {SchriftFest, "B", "Cousine-Bold.ttf"},
	} {
		daten, err := schriftDateien.ReadFile("schriften/" + s.datei)
		if err != nil {
			p.SetError(fmt.Errorf("schrift %s: %w", s.datei, err))
			return p
		}
		p.AddUTF8FontFromBytes(s.familie, s.stil, daten)
	}
	return p
}
