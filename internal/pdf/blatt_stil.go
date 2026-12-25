package pdf

import (
	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// Das gemeinsame Aussehen der Blätter: Farben aus den Rollen der Oberfläche, Tabellen ohne Gitter
// (blatt_tabelle.go), Zahlen rechtsbündig. Material 3 (Divider): „Dividers are one
// way to visually group components and create hierarchy“; Material Design (Data tables): „Align
// numbers to the right for improved scannability“, „Column header text uses a medium weight font
// to differentiate from row text“.

// farbe ist eine Farbrolle aus frontend/src/styles/rollen.css in derselben Schreibweise (#1a1c1e
// als 0x1a1c1e): Papier und Bildschirm tragen dieselben Töne.
type farbe uint32

const (
	farbeOnSurface           farbe = 0x1a1c1e
	farbeOnSurfaceVariant    farbe = 0x42474e
	farbeOutline             farbe = 0x72777f
	farbeOutlineVariant      farbe = 0xc2c7cf
	farbeSurfaceContainerLow farbe = 0xf4f3f7
	farbeSurfaceContainer    farbe = 0xeeedf1
	farbePrimary             farbe = 0x0061a4
	farbePrimaryContainer    farbe = 0xd0e4ff
	farbeOnPrimaryContainer  farbe = 0x004880
	farbeFehler              farbe = 0xba1a1a
)

// rgb liefert Rot, Grün und Blau, wie gofpdf sie nimmt.
func (f farbe) rgb() (r, g, b int) { return int(f >> 16 & 0xff), int(f >> 8 & 0xff), int(f & 0xff) }

// berichtZellRand ist der Innenabstand einer Zelle: Zwischen zwei Spalten stehen 4 mm frei
// (Material Design, Data tables: „There is 32dp or more of padding between columns“, auf Papier
// verkleinert).
const berichtZellRand = 2.0

// berichtUmbruchAbY ist die Höhe, ab der ein Block auf die nächste Seite geht; darunter steht
// die Fußzeile.
const berichtUmbruchAbY = 262.0

func setzeTinte(p *gofpdf.Fpdf, f farbe)    { p.SetTextColor(f.rgb()) }
func setzeFuellung(p *gofpdf.Fpdf, f farbe) { p.SetFillColor(f.rgb()) }

// fuelleFlaeche füllt ein Rechteck mit runden Ecken. gofpdf öffnet dabei einen Grafikzustand und
// schließt ihn nicht; offen verschöbe er alles, was nach einer Verkleinerung kommt.
func fuelleFlaeche(p *gofpdf.Fpdf, x, y, breite, hoehe, radius float64) {
	p.RoundedRect(x, y, breite, hoehe, radius, "1234", "F")
	p.RawWriteStr("Q")
}

// kaestchenSeite ist die Seitenlänge eines Kästchens zum Ankreuzen.
const kaestchenSeite = 3.6

// zeichneKaestchen zeichnet ein leeres Kästchen; in den Schriften der Blätter gibt es keins.
func zeichneKaestchen(p *gofpdf.Fpdf, x, y float64) {
	p.SetDrawColor(farbeOnSurface.rgb())
	p.SetLineWidth(0.25)
	p.Rect(x, y, kaestchenSeite, kaestchenSeite, "D")
}

// satzspiegel liefert linken Rand und Breite des Satzes: Linien und Flächen reichen so weit wie
// der Text.
func satzspiegel(p *gofpdf.Fpdf) (links, breite float64) {
	l, _, r, _ := p.GetMargins()
	w, _ := p.GetPageSize()
	return l, w - l - r
}

// zeichneTrennlinie zieht eine Linie über die Breite des Satzes auf Höhe y.
func zeichneTrennlinie(p *gofpdf.Fpdf, f farbe, dicke, y float64) {
	links, breite := satzspiegel(p)
	p.SetDrawColor(f.rgb())
	p.SetLineWidth(dicke)
	p.Line(links, y, links+breite, y)
}

// zeichneAbschnittKopf setzt die Überschrift eines Abschnitts, etwa eines Topfs. Sie steht nie
// allein am Fuß einer Seite: platz ist die Höhe dessen, was mit ihr auf der Seite stehen soll.
func zeichneAbschnittKopf(p *gofpdf.Fpdf, tr func(string) string, text string, platz float64) {
	if p.GetY()+abschnittKopfHoehe+platz > tabellenEnde {
		p.AddPage()
	}
	setzeAbschnittKopf(p, tr, text)
}

const abschnittKopfHoehe = 10.0

// setzeAbschnittKopf setzt die Überschrift an die Schreibstelle, links davon einen senkrechten Strich
// in der Hauptfarbe.
func setzeAbschnittKopf(p *gofpdf.Fpdf, tr func(string) string, text string) {
	links, breite := satzspiegel(p)
	y := p.GetY()
	setzeFuellung(p, farbePrimary)
	fuelleFlaeche(p, links+2, y+1.4, 1.3, 5.2, 0.65)
	p.SetX(links + 3.5)
	p.SetFont(pdfzeichen.Schrift, "B", 11)
	setzeTinte(p, farbeOnSurface)
	p.CellFormat(breite-3.5, 8, tr(pdfzeichen.KuerzeAufZelle(p, tr, text, breite-3.5)), "", 1, "L", false, 0, "")
	p.Ln(abschnittKopfHoehe - 8)
}

// zeichneSummenband setzt die Abschlusszeile eines Abschnitts auf einer grauen Fläche: links
// Beschriftung und Nebenangabe, rechts der Wert.
func zeichneSummenband(p *gofpdf.Fpdf, tr func(string) string, beschriftung, neben, wert string) {
	if p.GetY() > berichtUmbruchAbY-4 {
		p.AddPage()
	}
	links, breite := satzspiegel(p)
	y := p.GetY()
	setzeFuellung(p, farbeSurfaceContainer)
	fuelleFlaeche(p, links, y, breite, 10, 2)
	p.SetFont(pdfzeichen.Schrift, "B", 9)
	setzeTinte(p, farbeOnSurface)
	p.CellFormat(p.GetStringWidth(tr(beschriftung))+2*p.GetCellMargin(), 10, tr(beschriftung), "", 0, "L", false, 0, "")
	p.SetFont(pdfzeichen.Schrift, "", 8.5)
	setzeTinte(p, farbeOnSurfaceVariant)
	p.CellFormat(80, 10, tr(neben), "", 0, "L", false, 0, "")
	p.SetX(links)
	p.SetFont(pdfzeichen.Schrift, "B", 10)
	setzeTinte(p, farbeOnSurface)
	p.CellFormat(breite, 10, tr(wert), "", 1, "R", false, 0, "")
	p.Ln(7)
}

// zeichneGesamtband setzt die Zahl, auf die das Blatt hinausläuft, auf der Fläche der
// Hauptfarbe.
func zeichneGesamtband(p *gofpdf.Fpdf, tr func(string) string, beschriftung, wert string) {
	if p.GetY() > berichtUmbruchAbY-8 {
		p.AddPage()
	}
	p.Ln(2)
	links, breite := satzspiegel(p)
	y := p.GetY()
	setzeFuellung(p, farbePrimaryContainer)
	fuelleFlaeche(p, links, y, breite, 13, 2.5)
	setzeTinte(p, farbeOnPrimaryContainer)
	p.SetXY(links, y)
	p.SetFont(pdfzeichen.Schrift, "B", 10)
	p.CellFormat(110, 13, tr(beschriftung), "", 0, "L", false, 0, "")
	p.SetFont(pdfzeichen.Schrift, "B", 14)
	p.CellFormat(breite-110, 13, tr(wert), "", 1, "R", false, 0, "")
	setzeTinte(p, farbeOnSurface)
}

// zeichneLeerSatz sagt an der Stelle einer Liste, dass es nichts zu zeigen gibt.
func zeichneLeerSatz(p *gofpdf.Fpdf, tr func(string) string, text string) {
	_, breite := satzspiegel(p)
	p.SetFont(pdfzeichen.Schrift, "", 10)
	setzeTinte(p, farbeOnSurfaceVariant)
	p.MultiCell(breite, 6, tr(text), "", "L", false)
	setzeTinte(p, farbeOnSurface)
	p.Ln(4)
}

// zeichneHinweis setzt einen Satz unter die Tabelle.
func zeichneHinweis(p *gofpdf.Fpdf, tr func(string) string, text string) {
	p.Ln(4)
	zeichneNebentext(p, tr, text)
}

// nebentextLinie ist der Zeilenabstand in Nebentext.
const nebentextLinie = 4.8

// zeichneNebentext setzt einen Satz klein in der Farbe für Nebentext.
func zeichneNebentext(p *gofpdf.Fpdf, tr func(string) string, text string) {
	_, breite := satzspiegel(p)
	setzeTinte(p, farbeOnSurfaceVariant)
	for _, linie := range nebentextLinien(p, tr, text, breite) {
		p.CellFormat(breite, nebentextLinie, tr(linie), "", 1, "L", false, 0, "")
	}
	setzeTinte(p, farbeOnSurface)
}

// nebentextLinien teilt den Satz so, wie zeichneNebentext ihn in dieser Breite setzt.
func nebentextLinien(p *gofpdf.Fpdf, tr func(string) string, text string, breite float64) []string {
	p.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	return brichUm(p, tr, text, breite-2*p.GetCellMargin())
}
