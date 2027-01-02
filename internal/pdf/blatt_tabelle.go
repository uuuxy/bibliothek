package pdf

import (
	"bytes"
	"math"
	"slices"

	"bibliothek/internal/pkg/altetikett"
	"bibliothek/internal/pkg/coverdatei"
	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/strichcode"

	"github.com/phpdave11/gofpdf"
)

const (
	// tabellenSchrift ist die Schriftgröße der Zeilen einer Tabelle.
	tabellenSchrift = 8.5
	// tabellenZeile ist die Höhe einer Zeile mit einer Linie Text, tabellenLinie der Abstand zu
	// jeder weiteren.
	tabellenZeile = 6.2
	tabellenLinie = 4.0
	// tabellenKopf ist die Höhe der Spaltenköpfe, tabellenKopfSchrift ihre Schriftgröße.
	tabellenKopf        = 6.5
	tabellenKopfSchrift = 7.5
	// tabellenEnde ist die Höhe, über der die letzte Zeile einer Seite endet; darunter steht die
	// Fußzeile.
	tabellenEnde = 270.0
	// strichcodeZeile hält die Strichcodes zweier Zeilen so weit auseinander, dass der Scanner
	// einen trifft. Text läuft darin auf höchstens strichcodeLinien Linien um.
	strichcodeZeile  = 17.0
	strichcodeLinien = 3
	strichcodeBreite = 40.0
)

// tabellenSpalte ist eine Spalte einer Tabelle.
type tabellenSpalte struct {
	Breite float64
	Kopf   string
	// Rechts setzt Zahlen an den rechten Rand ihrer Spalte, den Kopf ebenso.
	Rechts bool
	// Umbrechen lässt langen Text in der Spalte umlaufen: Auf Papier klappt niemand einen
	// gekürzten Titel auf, und Band und Ausgabe stehen an seinem Ende. Die übrigen Spalten sind
	// einzeilig.
	Umbrechen bool
	// Strichcode druckt die Nummer als Bild und darunter als Ziffern, zum Scannen vom Blatt.
	Strichcode bool
	// Cover zeigt das gespeicherte Bild des Titels; der Wert der Zelle ist seine Adresse.
	Cover bool
	// Kaestchen druckt ein leeres Kästchen zum Abhaken mit dem Stift.
	Kaestchen bool
	// Nebentext setzt die Spalte in der Farbe für Nebentext, etwa Bezeichnungen neben ihrem Wert,
	// Fett die Spalte, nach der man auf dem Blatt sucht.
	Nebentext bool
	Fett      bool
}

func (s tabellenSpalte) ausrichtung() string {
	if s.Rechts {
		return "R"
	}
	return "L"
}

// tabellenZelle ist der Wert einer Spalte in einer Zeile.
type tabellenZelle struct {
	Text string
	Fett bool
	// Warnung setzt den Wert fett und rot, etwa eine Frist, die vorbei ist.
	Warnung bool
}

// setzeSchrift wählt die Schrift, in der die Spalte eine Zelle misst und druckt.
func (s tabellenSpalte) setzeSchrift(p *gofpdf.Fpdf, z tabellenZelle) {
	stil := ""
	if s.Fett || z.Fett || z.Warnung {
		stil = "B"
	}
	p.SetFont(pdfzeichen.Schrift, stil, tabellenSchrift)
}

// textZellen sind die Werte einer Zeile ohne Warnung.
func textZellen(werte ...string) []tabellenZelle {
	zellen := make([]tabellenZelle, len(werte))
	for i, wert := range werte {
		zellen[i] = tabellenZelle{Text: wert}
	}
	return zellen
}

// tabelle ist die Tabelle eines Blatts: ohne Gitter, feine Linien zwischen den Zeilen wie in der
// Tabelle am Bildschirm (ui/Tabelle), die Spaltenköpfe auf jeder Seite.
type tabelle struct {
	spalten []tabellenSpalte
	// darunter ist der Platz, den ein Satz unter der letzten Zeile braucht; er stünde sonst allein
	// auf einer Folgeseite.
	darunter float64
	// zeile ist die Höhe einer Zeile mit einer Linie Text; ohne Angabe gilt tabellenZeile.
	zeile float64
}

// beginne setzt die Spaltenköpfe. Sie stehen nicht allein am Fuß einer Seite.
func (t tabelle) beginne(p *gofpdf.Fpdf, tr func(string) string) {
	if p.GetY()+tabellenKopf+t.mindesthoehe() > tabellenEnde-t.darunter {
		p.AddPage()
	}
	t.zeichneKoepfe(p, tr)
}

// zeichneKoepfe setzt die Kopfzeile: fett, weil die Schrift kein mittleres Gewicht hat, in der
// Farbe für Nebentext, darunter eine Linie.
func (t tabelle) zeichneKoepfe(p *gofpdf.Fpdf, tr func(string) string) {
	p.SetFont(pdfzeichen.Schrift, "B", tabellenKopfSchrift)
	setzeTinte(p, farbeOnSurfaceVariant)
	for i, s := range t.spalten {
		ln := 0
		if i == len(t.spalten)-1 {
			ln = 1
		}
		p.CellFormat(s.Breite, tabellenKopf, tr(s.Kopf), "", ln, s.ausrichtung(), false, 0, "")
	}
	zeichneTrennlinie(p, farbeOutline, 0.25, p.GetY())
	setzeTinte(p, farbeOnSurface)
}

// mindesthoehe ist die Höhe einer Zeile, in der kein Text umläuft.
func (t tabelle) mindesthoehe() float64 {
	if t.hatStrichcode() {
		return strichcodeZeile
	}
	return t.zeilenhoehe(1)
}

func (t tabelle) hatStrichcode() bool {
	return slices.ContainsFunc(t.spalten, func(s tabellenSpalte) bool { return s.Strichcode })
}

// zeilenhoehe ist die Höhe einer Zeile mit so vielen Linien Text.
func (t tabelle) zeilenhoehe(linien int) float64 {
	hoehe := t.zeile
	if hoehe == 0 {
		hoehe = tabellenZeile
	}
	return hoehe + float64(linien-1)*tabellenLinie
}

// zeichneZeile setzt eine Zeile. Passt sie nicht mehr auf die Seite, beginnt sie auf der nächsten
// unter den Spaltenköpfen. Ist sie höher als eine Seite unter einer Überschrift (hoechstensUngeteilt), etwa
// im Zugangsbuch mit hunderten Barcodes, wird sie geteilt, und jedes Stück trägt die übrigen Zellen noch einmal.
func (t tabelle) zeichneZeile(p *gofpdf.Fpdf, tr func(string) string, zellen ...tabellenZelle) {
	linien := t.linien(p, tr, zellen)
	if t.hatStrichcode() {
		if p.GetY()+strichcodeZeile > tabellenEnde-t.darunter {
			t.beginneSeite(p, tr)
		}
		t.zeichneStueck(p, tr, zellen, linien, strichcodeZeile)
		return
	}
	_, oben, _, _ := p.GetMargins()
	aufNeuerSeite := t.passendeLinien(oben + tabellenKopf)
	rest := zeilenRest{alle: linien, offen: slices.Clone(linien), gedruckt: make([]bool, len(linien))}
	for slices.Contains(rest.gedruckt, false) {
		hoechste := rest.fuelleAuf()
		frei := t.passendeLinien(p.GetY())
		if frei < 1 || (frei < hoechste && hoechste <= t.hoechstensUngeteilt(p)) {
			t.beginneSeite(p, tr)
			frei = aufNeuerSeite
		}
		n := min(frei, hoechste)
		t.zeichneStueck(p, tr, zellen, rest.nimm(n), t.zeilenhoehe(n))
	}
}

// zeilenRest ist, was von einer Zeile noch zu drucken ist, je Zelle ihre Linien.
type zeilenRest struct {
	alle, offen [][]string
	gedruckt    []bool
}

// fuelleAuf lässt eine fertige Zelle von vorn beginnen, damit jedes Stück der Zeile sie trägt, und
// liefert die Linien der höchsten Zelle.
func (r *zeilenRest) fuelleAuf() (hoechste int) {
	for i := range r.offen {
		if len(r.offen[i]) == 0 {
			r.offen[i] = r.alle[i]
		}
		hoechste = max(hoechste, len(r.offen[i]))
	}
	return max(hoechste, 1)
}

// nimm löst von jeder Zelle die nächsten n Linien ab.
func (r *zeilenRest) nimm(n int) [][]string {
	stueck := make([][]string, len(r.offen))
	for i, linien := range r.offen {
		ende := min(n, len(linien))
		stueck[i], r.offen[i] = linien[:ende], linien[ende:]
		r.gedruckt[i] = r.gedruckt[i] || len(r.offen[i]) == 0
	}
	return stueck
}

// beginneSeite beginnt eine Folgeseite mit den Spaltenköpfen; eine Tabelle aus Bezeichnung und Wert
// hat keine.
func (t tabelle) beginneSeite(p *gofpdf.Fpdf, tr func(string) string) {
	p.AddPage()
	if slices.ContainsFunc(t.spalten, func(s tabellenSpalte) bool { return s.Kopf != "" }) {
		t.zeichneKoepfe(p, tr)
	}
}

// passendeLinien zählt die Linien einer Zeile, die ab der Höhe y noch auf die Seite passen.
func (t tabelle) passendeLinien(y float64) int {
	return 1 + int(math.Floor((tabellenEnde-t.darunter-y-t.zeilenhoehe(1))/tabellenLinie+1e-6))
}

// linien teilt jede Zelle in die Linien, die sie druckt. Was in einer einzeiligen Spalte keinen
// Platz hat, wird gekürzt: gofpdf druckte es über die Nachbarzelle.
func (t tabelle) linien(p *gofpdf.Fpdf, tr func(string) string, zellen []tabellenZelle) [][]string {
	linien := make([][]string, len(zellen))
	for i, z := range zellen {
		t.spalten[i].setzeSchrift(p, z)
		platz := t.spalten[i].Breite - 2*p.GetCellMargin()
		if !t.spalten[i].Umbrechen {
			linien[i] = []string{pdfzeichen.KuerzeAufBreite(p, tr, z.Text, platz)}
			continue
		}
		linien[i] = brichUm(p, tr, z.Text, platz)
		if t.hatStrichcode() {
			linien[i] = kuerzeAufLinien(p, tr, linien[i], platz, strichcodeLinien)
		}
	}
	return linien
}

// zeichneStueck setzt die Linien einer Zeile, in einer Zeile mit Strichcode mittig, sonst oben,
// und zieht die feine Linie darunter.
func (t tabelle) zeichneStueck(p *gofpdf.Fpdf, tr func(string) string, zellen []tabellenZelle, linien [][]string, hoehe float64) {
	x, y := p.GetX(), p.GetY()
	links := x
	for i, s := range t.spalten {
		if s.Strichcode || s.Cover || s.Kaestchen {
			switch {
			case s.Strichcode:
				zeichneStrichcode(p, tr, zellen[i].Text, links, y, s.Breite)
			case s.Cover:
				coverdatei.BindeEin(p, zellen[i].Text, coverdatei.Flaeche{X: links, Y: y + 0.5, Breite: s.Breite - 1, Hoehe: hoehe - 1})
			default:
				zeichneKaestchen(p, links+p.GetCellMargin(), y+(t.zeilenhoehe(1)-kaestchenSeite)/2)
			}
			links += s.Breite
			continue
		}
		oben := y
		if t.hatStrichcode() {
			oben += (strichcodeZeile - t.zeilenhoehe(len(linien[i]))) / 2
		}
		setzeTinte(p, farbeOnSurface)
		switch {
		case zellen[i].Warnung:
			setzeTinte(p, farbeFehler)
		case s.Nebentext:
			setzeTinte(p, farbeOnSurfaceVariant)
		}
		s.setzeSchrift(p, zellen[i])
		for k, linie := range linien[i] {
			p.SetXY(links, oben+float64(k)*tabellenLinie)
			p.CellFormat(s.Breite, t.zeilenhoehe(1), tr(linie), "", 0, s.ausrichtung(), false, 0, "")
		}
		links += s.Breite
	}
	setzeTinte(p, farbeOnSurface)
	zeichneTrennlinie(p, farbeOutlineVariant, 0.15, y+hoehe)
	p.SetXY(x, y+hoehe)
}

// zeichneGruppe setzt eine Zwischenüberschrift zwischen zwei Zeilen. Sie steht nie allein am Fuß einer
// Seite: Die Zeile danach passt mit darauf.
func (t tabelle) zeichneGruppe(p *gofpdf.Fpdf, tr func(string) string, text string, danach []tabellenZelle) {
	const luft, hoehe = 3.0, abschnittKopfHoehe - 3.0
	if p.GetY()+luft+hoehe+t.platzFuer(p, tr, danach) > tabellenEnde-t.darunter {
		t.beginneSeite(p, tr)
	}
	_, breite := satzspiegel(p)
	p.Ln(luft)
	p.SetFont(pdfzeichen.Schrift, "B", 10)
	p.CellFormat(breite, hoehe, tr(pdfzeichen.KuerzeAufZelle(p, tr, text, breite)), "", 1, "L", false, 0, "")
	zeichneTrennlinie(p, farbeOutlineVariant, 0.15, p.GetY())
}

// zeichneAbschnitt setzt eine Überschrift und darunter die Tabelle mit ihren Zeilen. Überschrift und
// Spaltenköpfe stehen nie allein am Fuß einer Seite: Die erste Zeile passt mit darauf.
func (t tabelle) zeichneAbschnitt(p *gofpdf.Fpdf, tr func(string) string, titel string, zeilen [][]tabellenZelle) {
	platz := tabellenKopf + t.platzFuer(p, tr, zeilen[0])
	zeichneAbschnittKopf(p, tr, titel, max(4*tabellenZeile, platz))
	t.beginne(p, tr)
	for _, z := range zeilen {
		t.zeichneZeile(p, tr, z...)
	}
}

// hoechstensUngeteilt zählt die Linien einer Zeile, die mit einer Überschrift darüber noch auf eine Seite
// passt. Eine höhere teilt zeichneZeile; auf die nächste Seite geschoben, ließe sie die Überschrift allein.
func (t tabelle) hoechstensUngeteilt(p *gofpdf.Fpdf) int {
	_, oben, _, _ := p.GetMargins()
	return t.passendeLinien(oben + abschnittKopfHoehe + tabellenKopf)
}

// platzFuer ist die Höhe, die unter einer Überschrift frei sein muss, damit die Zeile danach auf
// derselben Seite steht. Für eine Zeile, die zeichneZeile teilt, genügt ihr Anfang.
func (t tabelle) platzFuer(p *gofpdf.Fpdf, tr func(string) string, zeile []tabellenZelle) float64 {
	platz := 2 * t.mindesthoehe()
	for _, linien := range t.linien(p, tr, zeile) {
		if len(linien) <= t.hoechstensUngeteilt(p) {
			platz = max(platz, t.zeilenhoehe(len(linien)))
		}
	}
	return platz
}

// zeichneStrichcode setzt eine Nummer als Bild und darunter die Ziffern, die auf dem Buch gedruckt sind
// (altetikett.Aufdruck), in die Mitte ihrer Spalte.
func zeichneStrichcode(p *gofpdf.Fpdf, tr func(string) string, nummer string, x, y, breite float64) {
	if nummer == "" {
		return
	}
	const bildBreite = 34.0
	if png, err := strichcode.PNGFuerBlatt(nummer, 300, 80); err == nil {
		bild, optionen := "strichcode_"+nummer, gofpdf.ImageOptions{ImageType: "PNG"}
		p.RegisterImageOptionsReader(bild, optionen, bytes.NewReader(png))
		p.ImageOptions(bild, x+(breite-bildBreite)/2, y+2.5, bildBreite, 8, false, optionen, 0, "")
	}
	p.SetFont(pdfzeichen.SchriftFest, "", 7)
	p.SetXY(x, y+11.5)
	p.CellFormat(breite, 4, tr(altetikett.Aufdruck(nummer)), "", 0, "C", false, 0, "")
}
