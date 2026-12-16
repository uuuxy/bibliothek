package pdf

import (
	"bytes"
	"strconv"

	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"
)

// BestelllistenZeile ist eine Zeile der Bestellliste: ein Titel mit Bedarf, Bestand und der
// Menge, die fehlt.
type BestelllistenZeile struct {
	Titel   string
	Autor   string
	ISBN    string
	Bedarf  int
	Bestand int
	Menge   int
}

// Die Spalten der Bestellliste über die Breite des Satzes.
var bestelllistenSpalten = []tabellenSpalte{
	{Breite: 56, Kopf: "Buchtitel"}, {Breite: 33, Kopf: "Autor"}, {Breite: 31, Kopf: "ISBN"},
	{Breite: 16, Kopf: "Bedarf", Rechts: true}, {Breite: 16, Kopf: "Bestand", Rechts: true},
	{Breite: 18, Kopf: "Menge", Rechts: true},
}

// ErzeugeBestellliste setzt den Bestellbedarf als Liste, in der Folge der Eingabe. Jede Seite mit
// Zeilen trägt die Spaltenköpfe; zu lange Texte stehen gekürzt da, weil gofpdf Überlanges über
// die Nachbarzelle druckt.
func ErzeugeBestellliste(zeilen []BestelllistenZeile) ([]byte, error) {
	p := pdfzeichen.NewDokument()
	p.SetMargins(20, 18, 20)
	p.SetAutoPageBreak(true, 20)
	p.SetCellMargin(berichtZellRand)
	tr := pdfzeichen.Ersetze
	erstellt := schulzeit.Jetzt()
	setzeBlattFuss(p, tr, "Bestellliste · "+erstellt.Format(datumsformat))
	p.AddPage()
	zeichneBlattTitel(p, tr, "Bestellliste", "Erstellt am: "+erstellt.Format("02.01.2006, 15:04 Uhr"))

	zeichneTabellenKopf(p, tr, bestelllistenSpalten)
	for _, z := range zeilen {
		if p.GetY() > berichtUmbruchAbY {
			p.AddPage()
			zeichneTabellenKopf(p, tr, bestelllistenSpalten)
		}
		p.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
		zeichneTabellenZeile(p, tr, bestelllistenSpalten, []string{
			pdfzeichen.KuerzeAufZelle(p, tr, z.Titel, bestelllistenSpalten[0].Breite),
			pdfzeichen.KuerzeAufZelle(p, tr, z.Autor, bestelllistenSpalten[1].Breite),
			pdfzeichen.KuerzeAufZelle(p, tr, z.ISBN, bestelllistenSpalten[2].Breite),
			strconv.Itoa(z.Bedarf), strconv.Itoa(z.Bestand), strconv.Itoa(z.Menge),
		})
	}

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
