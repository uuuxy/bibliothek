package auskunft

import (
	"strings"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// Die Bausteine des Blatts: Überschrift eines Abschnitts, Zeile aus Bezeichnung und Wert, Absatz
// und die Einträge der Listen.

// dsgvoAbschnitt schreibt eine Abschnittsüberschrift mit Trennlinie.
func dsgvoAbschnitt(p *gofpdf.Fpdf, tr func(string) string, titel string) {
	p.Ln(5)
	p.SetFont(pdfzeichen.Schrift, "B", 12)
	p.SetTextColor(30, 30, 30)
	p.Cell(0, 8, tr(titel))
	p.Ln(9)
	y := p.GetY()
	p.SetDrawColor(200, 200, 200)
	p.Line(20, y, 190, y)
	p.Ln(3)
	p.SetTextColor(0, 0, 0)
}

// Breite der Spalte für die Bezeichnung in mm und Schriftgröße einer Zeile in pt; der Test misst die
// gedruckten Stücke daran.
const (
	bezeichnungsSpalte = 55.0
	zeilenSchrift      = 9.0
)

// dsgvoZeile schreibt eine Bezeichnung und ihren Wert nebeneinander. Beide brechen in ihrer
// Spalte um: Eine lange Bezeichnung lief sonst in den Wert hinein. Die Zeile beginnt auf der
// nächsten Seite, wenn sie nicht mehr ganz auf diese passt.
func dsgvoZeile(p *gofpdf.Fpdf, tr func(string) string, bezeichnung, wert string) {
	const spalte, abstand, luft = bezeichnungsSpalte, 4.5, 1.5
	links, _, rechts, _ := p.GetMargins()
	seitenBreite, seitenHoehe := p.GetPageSize()
	_, unten := p.GetAutoPageBreak()
	text := dsgvoWertOderStrich(wert)
	p.SetFont(pdfzeichen.Schrift, "B", zeilenSchrift)
	zeilen := len(p.SplitText(tr(bezeichnung), spalte))
	p.SetFont(pdfzeichen.Schrift, "", zeilenSchrift)
	zeilen = max(zeilen, len(p.SplitText(tr(text), seitenBreite-links-rechts-spalte)))
	hoehe := float64(zeilen)*abstand + luft
	if p.GetY()+hoehe > seitenHoehe-unten {
		p.AddPage()
	}
	y, seite := p.GetY(), p.PageNo()
	p.SetXY(links, y+luft/2)
	p.SetFont(pdfzeichen.Schrift, "B", zeilenSchrift)
	p.MultiCell(spalte, abstand, tr(bezeichnung), "", "L", false)
	untenBezeichnung := p.GetY()
	p.SetXY(links+spalte, y+luft/2)
	p.SetFont(pdfzeichen.Schrift, "", zeilenSchrift)
	p.MultiCell(0, abstand, tr(text), "", "L", false)
	// Ein Wert länger als eine Seite läuft auf der nächsten weiter; die Zeile danach folgt ihm dort.
	ende := p.GetY()
	if p.PageNo() == seite {
		ende = max(ende, untenBezeichnung)
	}
	p.SetXY(links, ende+luft/2)
}

// dsgvoAbsatz schreibt einen fetten Titel über einem umbrechenden Fließtext.
func dsgvoAbsatz(p *gofpdf.Fpdf, tr func(string) string, bezeichnung, text string) {
	p.SetFont(pdfzeichen.Schrift, "B", 9)
	p.MultiCell(0, 5, tr(bezeichnung), "", "L", false)
	p.SetFont(pdfzeichen.Schrift, "", 9)
	p.MultiCell(0, 5, tr(text), "", "L", false)
	p.Ln(2)
}

// dsgvoEintragTitel/-Zeile rendern einen Listeneintrag (fetter Titel + graue Detailzeile).
func dsgvoEintragTitel(p *gofpdf.Fpdf, tr func(string) string, titel string) {
	p.SetFont(pdfzeichen.Schrift, "B", 9)
	p.MultiCell(0, 5, tr(dsgvoWertOderStrich(titel)), "", "L", false)
}

func dsgvoEintragZeile(p *gofpdf.Fpdf, tr func(string) string, text string) {
	p.SetFont(pdfzeichen.Schrift, "", 8)
	p.SetTextColor(90, 90, 90)
	p.MultiCell(0, 5, tr(text), "", "L", false)
	p.SetTextColor(0, 0, 0)
	p.Ln(1)
}

func dsgvoLeer(p *gofpdf.Fpdf, tr func(string) string) {
	p.SetFont(pdfzeichen.Schrift, "I", 9)
	p.SetTextColor(120, 120, 120)
	p.MultiCell(0, 5, tr("Keine Einträge vorhanden."), "", "L", false)
	p.SetTextColor(0, 0, 0)
}

func dsgvoTextOderStrich(s *string) string {
	if s == nil {
		return "–"
	}
	return dsgvoWertOderStrich(*s)
}

func dsgvoWertOderStrich(s string) string {
	if strings.TrimSpace(s) == "" {
		return "–"
	}
	return s
}
