package pdf

import (
	"strings"
	"time"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// Der gemeinsame Aufbau der Briefe nach DIN 5008, Form A: Absenderzeile und Anschrift stehen bei
// jedem Brief an derselben Stelle im Fenster des Umschlags, Betreff und Text darunter auf
// derselben Höhe.
const (
	briefYAnschrift = 45.0
	// briefYBetreff: Form A setzt ihn auf 98,46 mm.
	briefYBetreff = 98.0
	briefYText    = 111.0
	// briefFenster ist die Breite der Zeilen im Anschriftfeld: Es endet bei 105 mm, und weiter rechts
	// deckt der Umschlag sie ab.
	briefFenster = 105.0 + berichtZellRand - blattRandLinks
	// Die Anschrift steht kleiner als der Text: So passt „An die Erziehungsberechtigten des/der
	// Schülers/in“ in eine Zeile, und sechs Zeilen passen ins Feld.
	briefAnschriftSchrift = 10.0
	briefAnschriftZeile   = 4.5
	// briefXInfoblock ist der linke Rand der Angaben neben der Anschrift.
	briefXInfoblock = 125.0 - berichtZellRand
	briefSchrift    = 11.0
	briefZeile      = 5.5
)

// briefKopf ist, was über dem Text eines Briefs steht.
type briefKopf struct {
	Schule    SchuleInfo
	Datum     time.Time
	Anschrift []string
	// Angaben stehen rechts neben der Anschrift, etwa die Kundennummer.
	Angaben []briefAngabe
	Betreff string
}

// briefAngabe ist eine Zeile neben der Anschrift; ohne Wert fällt sie weg.
type briefAngabe struct {
	Name string
	Wert string
}

// zeichneBriefkopf setzt auf die eben begonnene Seite, was jeder Brief trägt: den Kopf der Schule
// mit Ort und Tag, Absenderzeile, Anschrift und Betreff. Danach steht die Schreibstelle am Anfang
// des Texts.
func zeichneBriefkopf(p *gofpdf.Fpdf, tr func(string) string, k briefKopf) {
	p.SetTitle(tr(k.Betreff), true)
	zeichneSchulkopf(p, tr, k.Schule, k.Schule.ortDatum(k.Datum.Format(datumsformat)))
	zeichneBriefFenster(p, tr, k.Schule, k.Anschrift)
	zeichneBriefInfoblock(p, tr, k.Angaben)
	p.SetXY(blattRandLinks, briefYBetreff)
	p.SetFont(pdfzeichen.Schrift, "B", briefSchrift)
	p.MultiCell(blattBreite, briefZeile, tr(haltePaare.Replace(k.Betreff)), "", "L", false)
	p.SetXY(blattRandLinks, max(briefYText, p.GetY()+2*briefZeile))
	p.SetFont(pdfzeichen.Schrift, "", briefSchrift)
}

// zeichneBriefFenster setzt Absenderzeile und Anschrift ins Fenster des Umschlags und an den
// linken Rand die Marken zum Falzen (87 und 192 mm) und Lochen.
func zeichneBriefFenster(p *gofpdf.Fpdf, tr func(string) string, schule SchuleInfo, anschrift []string) {
	p.SetDrawColor(farbeOutline.rgb())
	p.SetLineWidth(0.2)
	// Die äußeren 4 mm bedrucken viele Drucker nicht.
	p.Line(5, 87, 8, 87)
	p.Line(5, 148.5, 10, 148.5)
	p.Line(5, 192, 8, 192)

	platz := briefFenster - 2*p.GetCellMargin()
	// Eine lange Absenderzeile bricht nach oben um, eine lange Anschrift nach unten.
	p.SetFont(pdfzeichen.Schrift, "", 7)
	setzeTinte(p, farbeOnSurfaceVariant)
	absender := brichUm(p, tr, schule.absenderzeile(), platz)
	p.SetXY(blattRandLinks, briefYAnschrift-1.5-3*float64(len(absender)))
	for _, zeile := range absender {
		p.CellFormat(briefFenster, 3, tr(zeile), "", 1, "L", false, 0, "")
	}
	setzeTinte(p, farbeOnSurface)
	p.SetXY(blattRandLinks, briefYAnschrift)
	p.SetFont(pdfzeichen.Schrift, "", briefAnschriftSchrift)
	for _, angabe := range anschrift {
		for _, zeile := range brichUm(p, tr, angabe, platz) {
			p.CellFormat(briefFenster, briefAnschriftZeile, tr(zeile), "", 1, "L", false, 0, "")
		}
	}
}

// zeichneBriefInfoblock setzt Angaben rechts neben die Anschrift; ein langer Wert läuft um.
func zeichneBriefInfoblock(p *gofpdf.Fpdf, tr func(string) string, angaben []briefAngabe) {
	const breiteName, breiteWert = 30.0, 37.0
	p.SetFont(pdfzeichen.Schrift, "", 9)
	y := briefYAnschrift
	for _, angabe := range angaben {
		if angabe.Wert == "" {
			continue
		}
		p.SetXY(briefXInfoblock, y)
		setzeTinte(p, farbeOnSurfaceVariant)
		p.CellFormat(breiteName, briefAnschriftZeile, tr(angabe.Name), "", 0, "L", false, 0, "")
		setzeTinte(p, farbeOnSurface)
		for _, zeile := range brichUm(p, tr, angabe.Wert, breiteWert-2*p.GetCellMargin()) {
			p.SetXY(briefXInfoblock+breiteName, y)
			p.CellFormat(breiteWert, briefAnschriftZeile, tr(zeile), "", 0, "L", false, 0, "")
			y += briefAnschriftZeile
		}
	}
}

// haltePaare lässt „§ 153 Abs. 2“ nicht am Zeilenende auseinanderfallen: Dort stehen geschützte
// Leerzeichen.
var haltePaare = strings.NewReplacer("§ ", "§\u00a0", " Abs. ", "\u00a0Abs.\u00a0", " Abs.", "\u00a0Abs.")

// zeichneBriefText setzt Fließtext; bricht die Seite, geht er auf der nächsten weiter.
func zeichneBriefText(p *gofpdf.Fpdf, tr func(string) string, text string) {
	p.SetFont(pdfzeichen.Schrift, "", briefSchrift)
	p.MultiCell(blattBreite, briefZeile, tr(haltePaare.Replace(strings.TrimSpace(text))), "", "L", false)
}

// Gruss ist die Grußformel unter jedem Brief und jeder Mail.
const Gruss = "Mit freundlichen Grüßen"

// briefTeam ist der Name unter Briefen und Mails, die niemand von Hand unterschreibt.
const briefTeam = "Das Bibliotheksteam"

// Der Vorschub vom Gruß zum Namen: ohne Unterschrift eine Leerzeile, für eine Unterschrift von Hand
// drei.
const (
	briefOhneUnterschrift = 2 * briefZeile
	briefMitUnterschrift  = 4 * briefZeile
)

// zeichneBriefGruss setzt Gruß und Namen unter den Brief, zusammen auf einer Seite. platz ist der
// Vorschub dazwischen.
func zeichneBriefGruss(p *gofpdf.Fpdf, tr func(string) string, name string, platz float64) {
	const abstand = 8.0
	if p.GetY()+abstand+platz+briefZeile > tabellenEnde {
		p.AddPage()
	} else {
		p.Ln(abstand)
	}
	p.SetFont(pdfzeichen.Schrift, "", briefSchrift)
	p.CellFormat(blattBreite, briefZeile, tr(Gruss), "", 0, "L", false, 0, "")
	p.Ln(platz)
	p.CellFormat(blattBreite, briefZeile, tr(name), "", 1, "L", false, 0, "")
}

// zeichneBriefFuss setzt „Seite x von y“ unter einen Brief, der mehr als eine Seite hat.
func zeichneBriefFuss(p *gofpdf.Fpdf, tr func(string) string, erste int) {
	if p.PageNo() > erste {
		zeichneBlattFuss(p, tr, erste, "")
	}
}
