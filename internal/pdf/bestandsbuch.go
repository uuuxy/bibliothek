package pdf

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/phpdave11/gofpdf"

	"bibliothek/internal/pkg/pdfzeichen"
)

// bestandsbuchSeitenzahlen setzt unter jede Seite beider Bücher Titel und Zeitraum und
// „Seite x von y", gezählt je
// Ausdruck: Am abgehefteten Blatt sieht man, ob eine Seite fehlt. Der Leitfaden
// Lernmittelfreiheit (11.5) verlangt den Ausdruck „fortlaufend paginiert"; über alle Ausdrucke
// hinweg wird nicht gezählt (FACHKONZEPT §20). Vor der ersten Seite aufzurufen.
func bestandsbuchSeitenzahlen(p *gofpdf.Fpdf, tr func(string) string, titel string, von, bis time.Time) {
	setzeBlattFuss(p, tr, fmt.Sprintf("%s · %s–%s", titel, von.Format(datumsformat), bis.Format(datumsformat)))
}

// bestandsbuchKopf zeichnet den Briefkopf beider Bücher: Schule, Datum, Titel, Zeitraum.
func bestandsbuchKopf(p *gofpdf.Fpdf, tr func(string) string, titel string, von, bis time.Time, schule SchuleInfo) {
	zeichneBlattKopf(p, tr, schule, titel, fmt.Sprintf("Zeitraum: %s bis %s", von.Format(datumsformat), bis.Format(datumsformat)))
}

// buchzelle ist eine Zelle einer Zeile von Zugangs- oder Abgangsbuch.
type buchzelle struct {
	breite float64
	text   string
	// umbrechen lässt den Text in seiner Spalte umlaufen; die übrigen Zellen sind einzeilig.
	umbrechen bool
	// rechts setzt eine Zahl an den rechten Rand ihrer Spalte.
	rechts bool
}

// buchzeileAbstand ist der Abstand der Linien in einer umbrechenden Zelle.
const buchzeileAbstand = 4.5

// zeichneBuchzeile zeichnet eine Zeile von Zugangs- oder Abgangsbuch. Die Barcodes laufen in
// ihrer Spalte um, statt gekürzt zu werden: Der Nachweis nennt jede Nummer. Passt die Zeile nicht
// mehr auf die Seite, beginnt sie auf der nächsten unter den Spaltenköpfen; ist sie höher als eine
// ganze Seite, wird sie geteilt, und jedes Stück trägt die übrigen Zellen noch einmal.
func zeichneBuchzeile(p *gofpdf.Fpdf, tr func(string) string, zellen []buchzelle, koepfe func()) {
	linien, hoechste := buchzeileLinien(p, tr, zellen)
	_, oben, _, _ := p.GetMargins()
	aufNeuerSeite := passendeLinien(oben + abgangZeilenHoehe)
	for erste := 0; erste < hoechste; {
		rest := hoechste - erste
		frei := passendeLinien(p.GetY())
		if frei < 1 || (erste == 0 && frei < rest && rest <= aufNeuerSeite) {
			p.AddPage()
			koepfe()
			continue
		}
		n := min(frei, rest)
		zeichneBuchzeilenStueck(p, tr, zellen, linien, erste, n)
		erste += n
		if erste < hoechste {
			p.AddPage()
			koepfe()
		}
	}
}

// passendeLinien zählt die Linien einer Zeile, die ab der Höhe y noch über der Grenze für den
// Seitenumbruch Platz haben.
func passendeLinien(y float64) int {
	return 1 + int(math.Floor((abgangUmbruchAbY-y)/buchzeileAbstand))
}

// buchzeileLinien teilt jede Zelle in die Linien, die sie druckt: die umbrechende in so viele,
// wie ihre Spalte verlangt, jede andere in eine. hoechste ist die Zahl der Linien der Zeile.
func buchzeileLinien(p *gofpdf.Fpdf, tr func(string) string, zellen []buchzelle) (linien [][]string, hoechste int) {
	linien = make([][]string, len(zellen))
	hoechste = 1
	for i, z := range zellen {
		if !z.umbrechen {
			linien[i] = []string{z.text}
			continue
		}
		linien[i] = brichUm(p, tr, z.text, z.breite-2*p.GetCellMargin())
		hoechste = max(hoechste, len(linien[i]))
	}
	return linien, hoechste
}

// brichUm teilt einen Text an seinen Leerzeichen in Linien, die gedruckt höchstens breite
// Millimeter breit sind. Geschützte Leerzeichen halten einen Bereich zusammen.
func brichUm(p *gofpdf.Fpdf, tr func(string) string, text string, breite float64) []string {
	passt := func(s string) bool { return p.GetStringWidth(tr(s)) <= breite }
	var linien []string
	zeile := ""
	for _, wort := range woerter(text, passt) {
		switch {
		case zeile == "":
			zeile = wort
		case passt(zeile + " " + wort):
			zeile += " " + wort
		default:
			linien = append(linien, zeile)
			zeile = wort
		}
	}
	return append(linien, zeile)
}

// woerter teilt einen Text an seinen Leerzeichen. Ein Wort, das allein nicht in die Spalte passt,
// etwa ein Bereich aus zwei langen Barcodes, wird an seinen geschützten Leerzeichen geteilt, statt
// in die Nachbarspalte zu laufen.
func woerter(text string, passt func(string) bool) []string {
	var aus []string
	for _, wort := range strings.Split(text, " ") {
		if passt(wort) {
			aus = append(aus, wort)
			continue
		}
		aus = append(aus, strings.Split(wort, "\u00a0")...)
	}
	return aus
}

// zeichneBuchzeilenStueck zeichnet n Linien einer Zeile ab der Linie erste, umrandet links,
// rechts und unten wie die einzeiligen Zeilen. Die einzeiligen Zellen stehen in jedem Stück oben.
func zeichneBuchzeilenStueck(p *gofpdf.Fpdf, tr func(string) string, zellen []buchzelle, linien [][]string, erste, n int) {
	// Die Spaltenköpfe einer neuen Seite hinterlassen ihre kleinere fette Schrift.
	p.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	x, y := p.GetX(), p.GetY()
	links := x
	for i, z := range zellen {
		stueck := linien[i][:1]
		if z.umbrechen {
			stueck = linien[i][min(erste, len(linien[i])):min(erste+n, len(linien[i]))]
		}
		for k, linie := range stueck {
			p.SetXY(links, y+float64(k)*buchzeileAbstand)
			ausrichtung := "L"
			if z.rechts {
				ausrichtung = "R"
			}
			p.CellFormat(z.breite, abgangZeilenHoehe, tr(linie), "", 0, ausrichtung, false, 0, "")
		}
		links += z.breite
	}
	hoehe := float64(n-1)*buchzeileAbstand + abgangZeilenHoehe
	zeichneTrennlinie(p, farbeOutlineVariant, 0.15, y+hoehe)
	p.SetXY(x, y+hoehe)
}
