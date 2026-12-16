package pdf

import (
	"fmt"

	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"

	"github.com/phpdave11/gofpdf"
)

// Das gemeinsame Aussehen der Berichte und der Tabellen in Briefen: Farben aus den Rollen der
// Oberfläche, Tabellen ohne Gitter, Zahlen rechtsbündig. Material 3 (Divider): „Dividers are one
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

// tabellenSchrift ist die Schriftgröße der Zeilen einer Tabelle.
const tabellenSchrift = 8.5

// berichtUmbruchAbY ist die Höhe, ab der ein Block auf die nächste Seite geht; darunter steht
// die Fußzeile.
const berichtUmbruchAbY = 262.0

func setzeTinte(p *gofpdf.Fpdf, f farbe)    { p.SetTextColor(f.rgb()) }
func setzeFuellung(p *gofpdf.Fpdf, f farbe) { p.SetFillColor(f.rgb()) }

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

// zeichneBlattKopf setzt den Kopf eines Berichts: Schule links, Ort und Datum rechts, eine feine
// Linie, darunter Titel und Nebenzeile.
func zeichneBlattKopf(p *gofpdf.Fpdf, tr func(string) string, schule SchuleInfo, titel, nebenzeile string) {
	links, breite := satzspiegel(p)
	y := p.GetY()
	datum := schule.ortDatum(schulzeit.Jetzt().Format(datumsformat))
	p.SetFont(pdfzeichen.Schrift, "", 9)
	datumBreite := p.GetStringWidth(tr(datum)) + 2*p.GetCellMargin()
	// Ein langer Name bricht in seiner Spalte um, statt über Ort und Datum zu laufen.
	p.SetFont(pdfzeichen.Schrift, "B", 11)
	setzeTinte(p, farbeOnSurface)
	p.MultiCell(breite-datumBreite-4, 6, tr(schule.Kopfname()), "", "L", false)
	unterDemNamen := p.GetY()
	p.SetXY(links+breite-datumBreite, y)
	p.SetFont(pdfzeichen.Schrift, "", 9)
	setzeTinte(p, farbeOnSurfaceVariant)
	p.CellFormat(datumBreite, 6, tr(datum), "", 0, "R", false, 0, "")
	p.SetXY(links, unterDemNamen)
	p.SetFont(pdfzeichen.Schrift, "", 8)
	setzeTinte(p, farbeOnSurfaceVariant)
	p.CellFormat(breite, 4.5, tr(schule.Anschriftzeile()), "", 1, "L", false, 0, "")
	p.Ln(3)
	zeichneTrennlinie(p, farbeOutlineVariant, 0.2, p.GetY())
	p.Ln(12)
	zeichneBlattTitel(p, tr, titel, nebenzeile)
}

// zeichneBlattTitel setzt den Titel mit einem kurzen Strich in der Hauptfarbe darüber und eine
// Nebenzeile darunter, etwa den Zeitraum. Ohne Nebenzeile folgt der Inhalt gleich.
func zeichneBlattTitel(p *gofpdf.Fpdf, tr func(string) string, titel, nebenzeile string) {
	links, breite := satzspiegel(p)
	setzeFuellung(p, farbePrimary)
	p.RoundedRect(links+p.GetCellMargin(), p.GetY(), 12, 1.3, 0.65, "1234", "F")
	p.Ln(4)
	p.SetFont(pdfzeichen.Schrift, "B", 19)
	setzeTinte(p, farbeOnSurface)
	p.CellFormat(breite, 10, tr(titel), "", 1, "L", false, 0, "")
	if nebenzeile != "" {
		p.SetFont(pdfzeichen.Schrift, "", 10)
		setzeTinte(p, farbeOnSurfaceVariant)
		p.CellFormat(breite, 6, tr(nebenzeile), "", 1, "L", false, 0, "")
	}
	setzeTinte(p, farbeOnSurface)
	p.Ln(7)
}

// setzeBlattFuss schreibt auf jede Seite links, was das Blatt ist, und rechts die Seitenzahl.
func setzeBlattFuss(p *gofpdf.Fpdf, tr func(string) string, text string) {
	p.AliasNbPages("")
	p.SetFooterFunc(func() {
		_, breite := satzspiegel(p)
		p.SetY(-14)
		p.SetFont(pdfzeichen.Schrift, "", 7.5)
		setzeTinte(p, farbeOnSurfaceVariant)
		p.CellFormat(breite-40, 5, tr(text), "", 0, "L", false, 0, "")
		p.CellFormat(40, 5, fmt.Sprintf("Seite %d von {nb}", p.PageNo()), "", 0, "R", false, 0, "")
		setzeTinte(p, farbeOnSurface)
	})
}

// tabellenSpalte ist eine Spalte einer Tabelle. Zahlen stehen rechtsbündig, ihr Kopf ebenso.
type tabellenSpalte struct {
	Breite float64
	Kopf   string
	Rechts bool
}

func (s tabellenSpalte) ausrichtung() string {
	if s.Rechts {
		return "R"
	}
	return "L"
}

// zeichneTabellenKopf setzt die Kopfzeile einer Tabelle: fett, weil die Schrift kein mittleres
// Gewicht hat, in der Farbe für Nebentext, darunter eine Linie. Kein Gitter: Zeilen trennen feine
// Linien wie in der Tabelle am Bildschirm (ui/Tabelle).
func zeichneTabellenKopf(p *gofpdf.Fpdf, tr func(string) string, spalten []tabellenSpalte) {
	p.SetFont(pdfzeichen.Schrift, "B", 7.5)
	setzeTinte(p, farbeOnSurfaceVariant)
	for i, s := range spalten {
		ln := 0
		if i == len(spalten)-1 {
			ln = 1
		}
		p.CellFormat(s.Breite, 6.5, tr(s.Kopf), "", ln, s.ausrichtung(), false, 0, "")
	}
	zeichneTrennlinie(p, farbeOutline, 0.25, p.GetY())
	setzeTinte(p, farbeOnSurface)
}

// zeichneTabellenZeile setzt eine einzeilige Zeile mit einer feinen Linie darunter.
func zeichneTabellenZeile(p *gofpdf.Fpdf, tr func(string) string, spalten []tabellenSpalte, werte []string) {
	p.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	setzeTinte(p, farbeOnSurface)
	for i, s := range spalten {
		ln := 0
		if i == len(spalten)-1 {
			ln = 1
		}
		p.CellFormat(s.Breite, 6.2, tr(werte[i]), "", ln, s.ausrichtung(), false, 0, "")
	}
	zeichneTrennlinie(p, farbeOutlineVariant, 0.15, p.GetY())
}

// zeichneAbschnittKopf setzt die Überschrift eines Abschnitts, etwa eines Topfs, mit einem
// senkrechten Strich in der Hauptfarbe. Sie steht nie allein am Fuß einer Seite.
func zeichneAbschnittKopf(p *gofpdf.Fpdf, tr func(string) string, text string) {
	if p.GetY() > berichtUmbruchAbY-42 {
		p.AddPage()
	}
	links, breite := satzspiegel(p)
	y := p.GetY()
	setzeFuellung(p, farbePrimary)
	p.RoundedRect(links+2, y+1.4, 1.3, 5.2, 0.65, "1234", "F")
	p.SetX(links + 3.5)
	p.SetFont(pdfzeichen.Schrift, "B", 11)
	setzeTinte(p, farbeOnSurface)
	p.CellFormat(breite-3.5, 8, tr(text), "", 1, "L", false, 0, "")
	p.Ln(2)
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
	p.RoundedRect(links, y, breite, 10, 2, "1234", "F")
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
	p.RoundedRect(links, y, breite, 13, 2.5, "1234", "F")
	setzeTinte(p, farbeOnPrimaryContainer)
	p.SetXY(links+2, y)
	p.SetFont(pdfzeichen.Schrift, "B", 10)
	p.CellFormat(110, 13, tr(beschriftung), "", 0, "L", false, 0, "")
	p.SetFont(pdfzeichen.Schrift, "B", 14)
	p.CellFormat(breite-114, 13, tr(wert), "", 1, "R", false, 0, "")
	setzeTinte(p, farbeOnSurface)
}

// zeichneHinweis setzt einen Satz unter der Tabelle in der Farbe für Nebentext.
func zeichneHinweis(p *gofpdf.Fpdf, tr func(string) string, text string) {
	_, breite := satzspiegel(p)
	p.Ln(4)
	p.SetFont(pdfzeichen.Schrift, "", 8.5)
	setzeTinte(p, farbeOnSurfaceVariant)
	p.MultiCell(breite, 4.8, tr(text), "", "L", false)
	setzeTinte(p, farbeOnSurface)
}
