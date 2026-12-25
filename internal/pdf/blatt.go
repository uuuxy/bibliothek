package pdf

import (
	"fmt"

	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"

	"github.com/phpdave11/gofpdf"
)

// Der gemeinsame Aufbau aller Blätter außer den Etiketten: dieselben Ränder, derselbe Kopf an
// derselben Stelle, dieselbe Fußzeile. Material 3 regelt kein Papier; die Maße folgen DIN 5008,
// Form A: Text ab 25 mm von links, 20 mm frei am rechten Rand, der Briefkopf in den oberen 27 mm.
// Darunter liegt auf einem Brief das Feld für das Fenster des Umschlags.
const (
	// Der Text einer Zelle steht um berichtZellRand hinter ihrem Rand: Er beginnt bei 25 mm und
	// endet bei 190.
	blattRandLinks  = 25.0 - berichtZellRand
	blattRandRechts = 20.0 - berichtZellRand
	blattBreite     = 210.0 - blattRandLinks - blattRandRechts
	// blattRandOben gilt für die Folgeseiten; die erste beginnt mit dem Kopf.
	blattRandOben  = 20.0
	blattRandUnten = 20.0
	blattKopfOben  = 10.0
	blattKopfEnde  = 27.0
)

// newBlatt beginnt ein Dokument mit den Rändern der Blätter. Briefe, Listen und Berichte beginnen
// hier (blatt_ratsche_test.go).
func newBlatt() *gofpdf.Fpdf {
	p := pdfzeichen.NewDokument()
	p.SetMargins(blattRandLinks, blattRandOben, blattRandRechts)
	p.SetAutoPageBreak(true, blattRandUnten)
	p.SetCellMargin(berichtZellRand)
	return p
}

// beginneBlattFuer beginnt in einem Druck für viele Empfänger das Blatt des nächsten und liefert
// seine erste Seite. Verteilt und eingetütet wird einzeln: Jede Folgeseite nennt oben, zu wem sie
// gehört.
func beginneBlattFuer(p *gofpdf.Fpdf, tr func(string) string, empfaenger string) (erste int) {
	p.SetHeaderFunc(nil)
	p.AddPage()
	p.SetHeaderFunc(func() {
		p.SetXY(blattRandLinks, blattKopfOben)
		p.SetFont(pdfzeichen.Schrift, "B", 9)
		setzeTinte(p, farbeOnSurface)
		p.Cell(0, 5, tr("Fortsetzung: "+empfaenger))
		p.SetXY(blattRandLinks, blattRandOben)
	})
	return p.PageNo()
}

// nameMitKlasse nennt einen Leser und, wenn er eine hat, seine Klasse.
func nameMitKlasse(name, klasse string) string {
	if klasse == "" {
		return name
	}
	return name + ", " + klasse
}

// zeichneSchulkopf setzt oben auf die Seite Name und Anschrift der Schule, rechts daneben Ort und
// Tag, darunter eine feine Linie. Ohne datum bleibt der Platz rechts dem Namen.
func zeichneSchulkopf(p *gofpdf.Fpdf, tr func(string) string, schule SchuleInfo, datum string) {
	links, breite := satzspiegel(p)
	p.SetFont(pdfzeichen.Schrift, "", 9)
	datumBreite := 0.0
	if datum != "" {
		datumBreite = p.GetStringWidth(tr(datum)) + 2*p.GetCellMargin() + 4
	}
	// Ein langer Name bricht in seiner Spalte um, statt über Ort und Datum zu laufen.
	p.SetXY(links, blattKopfOben)
	p.SetFont(pdfzeichen.Schrift, "B", 11)
	setzeTinte(p, farbeOnSurface)
	p.MultiCell(breite-datumBreite, 6, tr(schule.kopfname()), "", "L", false)
	p.SetX(links)
	p.SetFont(pdfzeichen.Schrift, "", 8)
	setzeTinte(p, farbeOnSurfaceVariant)
	p.CellFormat(breite, 4.5, tr(schule.anschriftzeile()), "", 1, "L", false, 0, "")
	// Auch unter einem Namen in zwei Zeilen endet der Kopf über dem Fenster des Umschlags.
	ende := max(p.GetY(), min(p.GetY()+3, blattKopfEnde))
	if datum != "" {
		p.SetXY(links+breite-datumBreite, blattKopfOben)
		p.SetFont(pdfzeichen.Schrift, "", 9)
		p.CellFormat(datumBreite, 6, tr(datum), "", 0, "R", false, 0, "")
	}
	setzeTinte(p, farbeOnSurface)
	zeichneTrennlinie(p, farbeOutlineVariant, 0.2, ende)
	p.SetXY(links, ende)
}

// zeichneBlattKopf setzt den Kopf eines Berichts oder einer Liste: die Schule mit Ort und Tag des
// Drucks, darunter Titel und Nebenzeile.
func zeichneBlattKopf(p *gofpdf.Fpdf, tr func(string) string, schule SchuleInfo, titel, nebenzeile string) {
	zeichneSchulkopf(p, tr, schule, schule.ortDatum(schulzeit.Jetzt().Format(datumsformat)))
	p.Ln(12)
	zeichneBlattTitel(p, tr, titel, nebenzeile)
}

// zeichneBlattTitel setzt den Titel mit einem kurzen Strich in der Hauptfarbe darüber und eine
// Nebenzeile darunter, etwa den Zeitraum; was zu lang ist, läuft um. Ohne Nebenzeile folgt der Inhalt
// gleich. Der Titel steht auch am Tab des Browsers, in dem das PDF aufgeht.
func zeichneBlattTitel(p *gofpdf.Fpdf, tr func(string) string, titel, nebenzeile string) {
	p.SetTitle(tr(titel), true)
	links, breite := satzspiegel(p)
	setzeFuellung(p, farbePrimary)
	fuelleFlaeche(p, links+p.GetCellMargin(), p.GetY(), 12, 1.3, 0.65)
	p.Ln(4.75)
	p.SetFont(pdfzeichen.Schrift, "B", 19)
	setzeTinte(p, farbeOnSurface)
	p.MultiCell(breite, 8.5, tr(titel), "", "L", false)
	p.Ln(0.75)
	if nebenzeile != "" {
		p.Ln(0.5)
		p.SetFont(pdfzeichen.Schrift, "", 10)
		setzeTinte(p, farbeOnSurfaceVariant)
		p.MultiCell(breite, 5, tr(nebenzeile), "", "L", false)
		p.Ln(0.5)
	}
	setzeTinte(p, farbeOnSurface)
	p.Ln(7)
}

// zeichneLeserKacheln setzt unter den Titel, wem das Blatt gehört: links der Name, rechts eine
// zweite Angabe, etwa die Klasse. Ohne sie nimmt der Name die ganze Breite.
func zeichneLeserKacheln(p *gofpdf.Fpdf, tr func(string) string, name, beschriftung, wert string) {
	const abstand, hoehe = 4.0, 16.0
	links, breite := satzspiegel(p)
	y := p.GetY()
	kachel := func(x, breite float64, beschriftung, wert string) {
		setzeFuellung(p, farbeSurfaceContainerLow)
		fuelleFlaeche(p, x, y, breite, hoehe, 2.5)
		p.SetXY(x+2, y+2.5)
		p.SetFont(pdfzeichen.Schrift, "", 8.5)
		setzeTinte(p, farbeOnSurfaceVariant)
		p.CellFormat(breite-4, 4.5, tr(beschriftung), "", 0, "L", false, 0, "")
		p.SetXY(x+2, y+7.5)
		p.SetFont(pdfzeichen.Schrift, "B", 12)
		setzeTinte(p, farbeOnSurface)
		p.CellFormat(breite-4, 6.5, tr(pdfzeichen.KuerzeAufZelle(p, tr, wert, breite-4)), "", 0, "L", false, 0, "")
	}
	if wert == "" {
		kachel(links, breite, "Name", name)
	} else {
		breiteName := (breite - abstand) * 2 / 3
		kachel(links, breiteName, "Name", name)
		kachel(links+breiteName+abstand, breite-breiteName-abstand, beschriftung, wert)
	}
	p.SetXY(links, y+hoehe)
	p.Ln(5)
}

// Kennzahl ist eine Kachel unter dem Titel: eine Zahl und was sie zählt. Haupt hebt die wichtigste
// hervor.
type Kennzahl struct {
	Beschriftung string
	Wert         string
	Haupt        bool
}

// zeichneKennzahlen setzt die Kacheln nebeneinander; die hervorgehobene steht größer auf der Fläche der
// Hauptfarbe.
func zeichneKennzahlen(p *gofpdf.Fpdf, tr func(string) string, kennzahlen []Kennzahl) {
	const abstand, hoehe = 4.0, 21.0
	links, platz := satzspiegel(p)
	breite := (platz - abstand*float64(len(kennzahlen)-1)) / float64(len(kennzahlen))
	y := p.GetY()
	for i, k := range kennzahlen {
		x := links + float64(i)*(breite+abstand)
		beschriftung, wert, groesse := farbeOnSurfaceVariant, farbeOnSurface, 16.0
		setzeFuellung(p, farbeSurfaceContainerLow)
		if k.Haupt {
			setzeFuellung(p, farbePrimaryContainer)
			beschriftung, wert, groesse = farbeOnPrimaryContainer, farbeOnPrimaryContainer, 18.0
		}
		fuelleFlaeche(p, x, y, breite, hoehe, 2.5)
		p.SetXY(x+2, y+3)
		p.SetFont(pdfzeichen.Schrift, "", 8.5)
		setzeTinte(p, beschriftung)
		p.CellFormat(breite-4, 5, tr(k.Beschriftung), "", 0, "L", false, 0, "")
		p.SetXY(x+2, y+9.5)
		p.SetFont(pdfzeichen.Schrift, "B", groesse)
		setzeTinte(p, wert)
		p.CellFormat(breite-4, 8, tr(k.Wert), "", 0, "L", false, 0, "")
	}
	setzeTinte(p, farbeOnSurface)
	p.SetXY(links, y+hoehe)
	p.Ln(10)
}

// fussMitTag nennt für die Fußzeile das Blatt und den Tag des Drucks: Auf einer Folgeseite steht er
// sonst nirgends.
func fussMitTag(titel string) string {
	return titel + " · " + schulzeit.Jetzt().Format(datumsformat)
}

// zeichneBlattFuss setzt unter jede Seite eines fertigen Blatts links, was es ist, und rechts
// „Seite x von y“. Das Blatt beginnt auf der Seite erste: In einem Druck für viele Empfänger zählt
// jedes für sich, denn sie werden einzeln verteilt.
func zeichneBlattFuss(p *gofpdf.Fpdf, tr func(string) string, erste int, text string) {
	letzte := p.PageNo()
	umbruch, rand := p.GetAutoPageBreak()
	p.SetAutoPageBreak(false, 0)
	_, breite := satzspiegel(p)
	for seite := erste; seite <= letzte; seite++ {
		p.SetPage(seite)
		p.SetFont(pdfzeichen.Schrift, "", 7.5)
		setzeTinte(p, farbeOnSurfaceVariant)
		p.SetY(-14)
		p.CellFormat(breite-40, 5, tr(text), "", 0, "L", false, 0, "")
		p.CellFormat(40, 5, tr(fmt.Sprintf("Seite %d von %d", seite-erste+1, letzte-erste+1)), "", 0, "R", false, 0, "")
	}
	setzeTinte(p, farbeOnSurface)
	p.SetAutoPageBreak(umbruch, rand)
}
