package pdf

import (
	"bytes"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// AuskunftBlatt ist das Blatt der Auskunft nach Art. 15 DSGVO. Was darauf steht, weiß
// internal/auskunft; hier steht, wie es aussieht.
type AuskunftBlatt struct {
	p    *gofpdf.Fpdf
	tr   func(string) string
	fuss string
}

// auskunftSpalten setzt Bezeichnung und Wert nebeneinander, ohne Spaltenköpfe.
var auskunftSpalten = []tabellenSpalte{
	{Breite: 57, Umbrechen: true, Nebentext: true}, {Breite: 112, Umbrechen: true},
}

// NewAuskunftBlatt beginnt das Blatt mit dem Kopf der Schule, dem Titel und der Person, zu der es
// Auskunft gibt.
func NewAuskunftBlatt(schule SchuleInfo, titel, nebenzeile, name, klasse string) *AuskunftBlatt {
	b := &AuskunftBlatt{p: newBlatt(), tr: pdfzeichen.Ersetze, fuss: fussMitTag(titel)}
	beginneBlattFuer(b.p, b.tr, nameMitKlasse(name, klasse))
	zeichneBlattKopf(b.p, b.tr, schule, titel, nebenzeile)
	zeichneLeserKacheln(b.p, b.tr, name, "Klasse", klasse)
	return b
}

// auskunftEintrag ist der Platz unter einer Überschrift, in den ein Eintrag mit drei Nebenzeilen passt.
const auskunftEintrag = 3 * tabellenZeile

// ZeichneAbschnitt setzt die Überschrift eines Abschnitts.
func (b *AuskunftBlatt) ZeichneAbschnitt(titel string) {
	b.p.Ln(6)
	zeichneAbschnittKopf(b.p, b.tr, titel, auskunftEintrag)
}

// ZeichneUnterabschnitt setzt eine Zwischenüberschrift innerhalb eines Abschnitts.
func (b *AuskunftBlatt) ZeichneUnterabschnitt(titel string) {
	p, tr := b.p, b.tr
	if p.GetY()+10+auskunftEintrag > tabellenEnde {
		p.AddPage()
	}
	p.Ln(4)
	p.SetFont(pdfzeichen.Schrift, "B", 9)
	p.MultiCell(blattBreite, 5, tr(titel), "", "L", false)
	p.Ln(1)
}

// ZeichneHinweis setzt einen Satz klein in der Farbe für Nebentext.
func (b *AuskunftBlatt) ZeichneHinweis(satz string) {
	zeichneNebentext(b.p, b.tr, satz)
	b.p.Ln(1.5)
}

// ZeichneAngabe setzt eine Bezeichnung und ihren Wert nebeneinander. Beide laufen in ihrer Spalte
// um.
func (b *AuskunftBlatt) ZeichneAngabe(bezeichnung, wert string) {
	tabelle{spalten: auskunftSpalten}.zeichneZeile(b.p, b.tr, textZellen(bezeichnung, wert)...)
}

// ZeichneEintrag setzt einen Eintrag einer Liste und darunter kleiner, was dazu gehört.
func (b *AuskunftBlatt) ZeichneEintrag(titel string, zeilen ...string) {
	const zeile, klein, luft = 4.4, 3.8, 1.0
	p, tr := b.p, b.tr
	platz := blattBreite - 2*p.GetCellMargin()
	p.SetFont(pdfzeichen.Schrift, "", 7.5)
	var neben []string
	for _, z := range zeilen {
		neben = append(neben, brichUm(p, tr, z, platz)...)
	}
	p.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	oben := brichUm(p, tr, titel, platz)
	hoehe := 2*luft + float64(len(oben))*zeile + float64(len(neben))*klein
	_, rand, _, _ := p.GetMargins()
	// Was höher ist als eine Seite, bricht gofpdf am Seitenfuß um.
	if p.GetY()+hoehe > tabellenEnde && hoehe <= tabellenEnde-rand {
		p.AddPage()
	}
	p.Ln(luft)
	for _, z := range oben {
		p.CellFormat(blattBreite, zeile, tr(z), "", 1, "L", false, 0, "")
	}
	p.SetFont(pdfzeichen.Schrift, "", 7.5)
	setzeTinte(p, farbeOnSurfaceVariant)
	for _, z := range neben {
		p.CellFormat(blattBreite, klein, tr(z), "", 1, "L", false, 0, "")
	}
	setzeTinte(p, farbeOnSurface)
	p.Ln(luft)
	zeichneTrennlinie(p, farbeOutlineVariant, 0.15, p.GetY())
}

// Bytes schließt das Blatt mit der Fußzeile ab und liefert das PDF.
func (b *AuskunftBlatt) Bytes() ([]byte, error) {
	zeichneBlattFuss(b.p, b.tr, 1, b.fuss)
	var buf bytes.Buffer
	if err := b.p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
