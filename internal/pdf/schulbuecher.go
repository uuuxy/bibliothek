package pdf

import (
	"bytes"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"bibliothek/internal/pkg/coverdatei"
	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"

	"github.com/phpdave11/gofpdf"
)

// Der Export der Schulbücher ist ein PDF, kein Excel („es rechnet niemand"). Entscheidend ist
// das Coverbild: In einer .xlsx schwebt ein Bild über der Zelle statt darin, verrutscht beim
// Sortieren und bläht die Datei. Im PDF steht es fest an seiner Zeile, druckt sauber und öffnet
// sich ohne Excel.
//
// Gezeigt wird, was der Reiter zeigt: Bild, Titel, Autor, ISBN, Jahrgang, Schulzweig, Gesamt,
// Verliehen, Verfügbar; unter dem Titel, was bestellt ist, und bei einem Buch in mehreren Auflagen,
// woraus die Zahlen bestehen.

// Spaltenbreiten in mm, zusammen 178 = A4-Breite (210) minus zweimal 16 mm Rand; der Titel
// nimmt den Rest. Mit 2 mm Innenabstand wie auf den übrigen Blättern (berichtZellRand) braucht
// die ISBN (13 Ziffern, 21,7 mm) 26 mm, „10–13“ 12,5 mm, eine Zahl mit Kopf 10 mm und der Tag
// der Zählung 19,5 mm, der Schulzweig „Hauptschule“ 21 mm. Autor und Bild (selbst 10 mm breit)
// geben Platz ab: Mit „Gezählt“ bleiben dem Titel 40,5 mm, so viel, wie die Aufschlüsselung
// zweier Auflagen in drei Zeilen braucht, auch als „1. Auflage“ ausgeschrieben
// (TestAuflagenText_HoechstensDreiZeilen). Der Autor behält 14 mm Text: ein Verlagsname mit
// neun Buchstaben passt, ein längerer wird gekürzt.
const (
	spCover    = 10.5
	spAutor    = 18.0
	spISBN     = 26.0
	spJg       = 12.5
	spZweig    = 21.0
	spGezaehlt = 19.5
	spZahl     = 10.0
	nutzBreite = 178.0
	randLinks  = 16.0
	// randUnten ist die Schwelle, ab der eine weitere Zeile nicht mehr aufs Blatt passt
	// (A4-Höhe 297 minus 16 mm Fußsteg). Der Umbruch wird vor dem Cover selbst geprüft,
	// siehe zeichneSchulbuchZeile.
	randUnten = 281.0
	zeilenH   = 17.0
	coverH    = 15.0
	// coverBrt und coverH sind der Platz des Covers in seiner Spalte (Cover sind meist 2:3).
	coverBrt = 10.0
	// titelzeileH, zusatzH und zusatzSchrift gelten, wenn unter dem Titel etwas steht. Mit höchstens
	// vier Zeilen darunter (zusatzzeilen) sind es 16 mm von zeilenH.
	titelzeileH   = 4.0
	zusatzH       = 3.0
	zusatzSchrift = 6.5
)

// Schulbuch ist eine Zeile der Bestandsliste der Schulbücher: was der Reiter „Schulbücher" im
// Portal zu einem Buch zeigt. Die Tür füllt sie aus der Abfrage; das Blatt kennt die Datenbank
// nicht.
type Schulbuch struct {
	Titel    string
	Autor    string
	Fach     string
	CoverURL string
	ISBN     string
	// JahrgangVon und JahrgangBis: 0 und 0 heißt „unbekannt".
	JahrgangVon int
	JahrgangBis int
	// Zweig ist der Schulzweig; leer heißt „gilt für alle Zweige".
	Zweig string
	// Gezaehlt ist der Tag der letzten Zählung als „TT.MM.JJJJ"; leer heißt „noch nie gezählt".
	Gezaehlt   string
	Gesamt     int
	Verliehen  int
	Verfuegbar int
	// ImZulauf zählt die bestellten, noch nicht eingetroffenen Exemplare; Gesamt enthält sie nicht.
	ImZulauf int
	// Auflagen: Steht die Zeile für ein Buch in mehreren Auflagen, sind die Zahlen oben die
	// Summe, und hier steht, woraus sie besteht, die neueste Auflage zuerst.
	Auflagen []SchulbuchAuflage
}

// SchulbuchAuflage ist eine Auflage eines Schulbuchs mit ihrem Bestand.
type SchulbuchAuflage struct {
	Auflage          string
	Erscheinungsjahr int
	Gesamt           int
}

// titelBreite füllt den Rest der Zeile.
func titelBreite(mitGezaehlt bool) float64 {
	belegt := spCover + spAutor + spISBN + spJg + spZweig + 3*spZahl
	if mitGezaehlt {
		belegt += spGezaehlt
	}
	return nutzBreite - belegt
}

// ErzeugeSchulbuecher baut die Bestandsliste. fachName ist die Überschrift („Englisch"
// oder "" für alle Fächer), zusatz die aktive Einschränkung als Klartext.
func ErzeugeSchulbuecher(titel []Schulbuch, fachName, zusatz string) ([]byte, error) {
	// Die Zählspalte erscheint nur, wenn in dieser Auswahl überhaupt etwas gezählt wurde.
	// Eine Spalte, die auf jedem Blatt leer bliebe, nähme der Titelspalte 19,5 mm weg und
	// behauptete zugleich eine Angabe, die es nicht gibt.
	mitGezaehlt := hatZaehlung(titel)
	breiteTitel := titelBreite(mitGezaehlt)
	fehlendeCover := 0

	pdf := pdfzeichen.NewDokument()
	pdf.SetMargins(randLinks, 16, randLinks)
	pdf.SetAutoPageBreak(true, 16)
	tr := pdfzeichen.Ersetze
	pdf.SetCellMargin(berichtZellRand)

	ueberschrift := "Schulbücher"
	if fachName != "" {
		ueberschrift += " · " + fachName
	}
	// Die Kopfzeile wiederholt sich auf jeder Seite — eine Bestandsliste wird ausgedruckt
	// und weitergereicht, und Blatt 3 ohne Spaltennamen ist wertlos.
	// Der Titel steht auf der ersten Seite, die Spaltenköpfe auf jeder.
	pdf.SetHeaderFunc(func() {
		if pdf.PageNo() == 1 {
			zeichneBlattTitel(pdf, tr, ueberschrift, schulbuchStandzeile(len(titel), zusatz))
		}
		zeichneKopfzeile(pdf, tr, breiteTitel, mitGezaehlt)
	})
	setzeBlattFuss(pdf, tr, ueberschrift)

	pdf.AddPage()
	// Beim Export über alle Fächer trennt eine Zwischenüberschrift die Fächer, statt das
	// Fach in jede Zeile zu schreiben: Das spart der Titelspalte 21 mm, und auf Papier
	// findet man das eigene Fach so schneller. Die Abfrage liefert nach Fach sortiert.
	letztesFach := "\x00"
	for _, t := range titel {
		if fachName == "" && t.Fach != letztesFach {
			letztesFach = t.Fach
			// Der Trenner selbst darf nicht als letzte Zeile eines Blattes stehen: eine
			// Fach-Überschrift ohne ein einziges Buch darunter ist keine Auskunft.
			if pdf.GetY()+10+zeilenH > randUnten {
				pdf.AddPage()
			}
			zeichneFachTrenner(pdf, tr, FachAnzeige(t.Fach))
		}
		zeichneSchulbuchZeile(pdf, tr, t, breiteTitel, mitGezaehlt, &fehlendeCover)
	}
	// Ein einzelnes unlesbares Cover darf die Liste nie kosten und bleibt deshalb still.
	// Der Totalausfall aber — falsch gemountetes uploads/, falsches Arbeitsverzeichnis —
	// sähe genauso aus: ein PDF ohne ein einziges Bild, ohne Hinweis, ohne Log. Eine Zeile
	// macht den Unterschied auffindbar.
	if fehlendeCover > 0 {
		slog.Warn("Schulbuch-PDF: Cover nicht lesbar", "fehlend", fehlendeCover, "gesamt", len(titel))
	}
	if len(titel) == 0 {
		pdf.SetFont(pdfzeichen.Schrift, "", 10)
		setzeTinte(pdf, farbeOnSurfaceVariant)
		pdf.Ln(4)
		pdf.Cell(0, 6, tr("Keine Schulbücher in dieser Auswahl."))
		setzeTinte(pdf, farbeOnSurface)
	}

	var ausgabe bytes.Buffer
	if err := pdf.Output(&ausgabe); err != nil {
		return nil, fmt.Errorf("schulbuecher-pdf: %w", err)
	}
	return ausgabe.Bytes(), nil
}

// hatZaehlung sagt, ob in der Auswahl mindestens ein Titel gezählt wurde.
func hatZaehlung(titel []Schulbuch) bool {
	for _, t := range titel {
		if t.Gezaehlt != "" {
			return true
		}
	}
	return false
}

// schulbuchStandzeile ist die Zeile unter der Überschrift: die Einschränkung, wenn es eine
// gibt, dann Zahl der Titel und Tag des Ausdrucks.
func schulbuchStandzeile(anzahl int, zusatz string) string {
	hinweis := fmt.Sprintf("%d Titel · Stand: %s", anzahl, schulzeit.Jetzt().Format("02.01.2006"))
	if zusatz != "" {
		hinweis = zusatz + " · " + hinweis
	}
	return hinweis
}

// zeichneKopfzeile schreibt die Spaltennamen.
func zeichneKopfzeile(pdf *gofpdf.Fpdf, tr func(string) string, breiteTitel float64, mitGezaehlt bool) {
	spalten := []tabellenSpalte{
		{Breite: spCover}, {Breite: breiteTitel, Kopf: "Titel"}, {Breite: spAutor, Kopf: "Autor"},
		{Breite: spISBN, Kopf: "ISBN"}, {Breite: spJg, Kopf: "Jahrg.", Rechts: true}, {Breite: spZweig, Kopf: "Schulzweig"},
	}
	if mitGezaehlt {
		spalten = append(spalten, tabellenSpalte{Breite: spGezaehlt, Kopf: "Gezählt"})
	}
	spalten = append(spalten, tabellenSpalte{Breite: spZahl, Kopf: "Ges.", Rechts: true},
		tabellenSpalte{Breite: spZahl, Kopf: "Verl.", Rechts: true}, tabellenSpalte{Breite: spZahl, Kopf: "Verf.", Rechts: true})
	zeichneTabellenKopf(pdf, tr, spalten)
}

// zeichneFachTrenner setzt eine Zwischenüberschrift über die Bücher eines Fachs.
func zeichneFachTrenner(pdf *gofpdf.Fpdf, tr func(string) string, fach string) {
	zeichneAbschnittKopf(pdf, tr, fach)
}

// zeichneSchulbuchZeile rendert eine Zeile samt Cover. Fehlt das Bild, bleibt die
// Rahmenzelle leer — die Zeile darf deshalb nicht ausfallen.
func zeichneSchulbuchZeile(pdf *gofpdf.Fpdf, tr func(string) string, t Schulbuch, breiteTitel float64, mitGezaehlt bool, fehlend *int) {
	// Den Seitenumbruch selbst auslösen, bevor das Cover gezeichnet wird. gofpdf prüft
	// ihn erst in der ersten CellFormat; das Bild geht aber mit fester Position an die
	// aktuelle Seite und wäre dann schon unten im Fußsteg gelandet, während die Zeile
	// dazu auf der nächsten Seite steht (nachgestellt: ab Zeile 14 auf jeder Seite ein
	// herrenloses Cover und darüber eine Zeile mit leerem Bildkästchen).
	if pdf.GetY()+zeilenH > randUnten {
		pdf.AddPage()
	}
	oben := pdf.GetY()
	platz := coverdatei.Flaeche{X: randLinks + (spCover-coverBrt)/2, Y: oben + (zeilenH-coverH)/2, Breite: coverBrt, Hoehe: coverH}
	if !coverdatei.BindeEin(pdf, t.CoverURL, platz) && t.CoverURL != "" {
		*fehlend++
	}

	pdf.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	pdf.SetXY(randLinks, oben)
	pdf.CellFormat(spCover, zeilenH, "", "", 0, "", false, 0, "")
	zeichneTitelZelle(pdf, tr, t, breiteTitel)
	pdf.CellFormat(spAutor, zeilenH, tr(pdfzeichen.KuerzeAufZelle(pdf, tr, strings.TrimSpace(t.Autor), spAutor)), "", 0, "L", false, 0, "")
	pdf.CellFormat(spISBN, zeilenH, tr(t.ISBN), "", 0, "L", false, 0, "")
	pdf.CellFormat(spJg, zeilenH, tr(jahrgangText(t)), "", 0, "R", false, 0, "")
	pdf.CellFormat(spZweig, zeilenH, tr(pdfzeichen.KuerzeAufZelle(pdf, tr, strings.TrimSpace(t.Zweig), spZweig)), "", 0, "L", false, 0, "")
	if mitGezaehlt {
		pdf.CellFormat(spGezaehlt, zeilenH, tr(t.Gezaehlt), "", 0, "L", false, 0, "")
	}
	pdf.CellFormat(spZahl, zeilenH, strconv.Itoa(t.Gesamt), "", 0, "R", false, 0, "")
	pdf.CellFormat(spZahl, zeilenH, strconv.Itoa(t.Verliehen), "", 0, "R", false, 0, "")
	pdf.CellFormat(spZahl, zeilenH, strconv.Itoa(t.Verfuegbar), "", 1, "R", false, 0, "")
	zeichneTrennlinie(pdf, farbeOutlineVariant, 0.15, pdf.GetY())
}

// jahrgangText: „7", „12–13"; ohne Angabe (0) leer.
func jahrgangText(t Schulbuch) string {
	if t.JahrgangVon == 0 {
		return ""
	}
	if t.JahrgangVon == t.JahrgangBis {
		return fmt.Sprint(t.JahrgangVon)
	}
	return fmt.Sprintf("%d–%d", t.JahrgangVon, t.JahrgangBis)
}

// FachAnzeige nennt ein Fach so, wie es über seinen Büchern steht; ein Buch ohne Fach steht unter
// „ohne Fach“.
func FachAnzeige(fach string) string {
	if fach == "" {
		return "ohne Fach"
	}
	return fach
}

// zeichneTitelZelle schreibt den Titel in seine Zelle und darunter kleiner die zusatzzeilen, als
// Block in der Mitte, auf einer Höhe mit den übrigen Spalten. Die Zelle behält ihre Höhe: Wüchse die
// Zeile, stimmte der Umbruch vor dem Cover nicht mehr (zeichneSchulbuchZeile).
func zeichneTitelZelle(pdf *gofpdf.Fpdf, tr func(string) string, t Schulbuch, breite float64) {
	titel := pdfzeichen.KuerzeAufZelle(pdf, tr, strings.TrimSpace(t.Titel), breite)
	pdf.SetFont(pdfzeichen.Schrift, "", zusatzSchrift)
	zusatz := zusatzzeilen(pdf, tr, t, breite)
	pdf.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	if len(zusatz) == 0 {
		pdf.CellFormat(breite, zeilenH, tr(titel), "", 0, "L", false, 0, "")
		return
	}
	x, y := pdf.GetXY()
	pdf.SetXY(x, y+(zeilenH-titelzeileH-float64(len(zusatz))*zusatzH)/2)
	pdf.CellFormat(breite, titelzeileH, tr(titel), "", 2, "L", false, 0, "")
	pdf.SetFont(pdfzeichen.Schrift, "", zusatzSchrift)
	for _, zeile := range zusatz {
		pdf.CellFormat(breite, zusatzH, tr(zeile), "", 2, "L", false, 0, "")
	}
	pdf.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	pdf.SetXY(x+breite, y)
}

// zusatzzeilen sind die kleinen Zeilen unter dem Titel, umbrochen in der gesetzten Schrift: was
// bestellt ist, in den Worten von zulaufSatz (frontend/src/lib/utils/format.js), dann die
// Aufschlüsselung eines Buchs in mehreren Auflagen, wie auf dem Bildschirm.
func zusatzzeilen(pdf pdfzeichen.Zeilenteiler, tr func(string) string, t Schulbuch, breite float64) []string {
	var zeilen []string
	if t.ImZulauf > 0 {
		zeilen = append(zeilen, fmt.Sprintf("%d bestellt", t.ImZulauf))
	}
	if len(t.Auflagen) > 1 {
		zeilen = append(zeilen, pdf.SplitText(tr(auflagenText(pdf, tr, t.Auflagen, breite)), breite)...)
	}
	return zeilen
}

// auflagenText ist die Aufschlüsselung unter dem Titel, gekürzt auf höchstens drei Zeilen: Mehr
// trägt die Tabellenzeile nicht, wenn darüber noch steht, was bestellt ist (titelzeileH).
func auflagenText(pdf pdfzeichen.Zeilenteiler, tr func(string) string, auflagen []SchulbuchAuflage, breite float64) string {
	return pdfzeichen.KuerzeAufZeilen(pdf, tr, auflagenAufschluesselung(auflagen), breite, 3)
}

// auflagenBeschriftung ist der Zwilling von auflagenBeschriftung in
// frontend/src/lib/utils/auflagenText.js: Der Ausdruck nennt eine Auflage mit denselben Worten
// wie der Bildschirm. Beide Seiten lesen dieselben Prüffälle (auflagenText.faelle.json,
// TestAuflagenBeschriftung_WieImBrowser und auflagenText.test.js) — rechnen sie verschieden,
// wird der Go- oder der Vitest rot.
func auflagenBeschriftung(auflage string, jahr int) string {
	auflage = strings.TrimSpace(auflage)
	jahrText := strconv.Itoa(jahr)
	switch {
	case auflage != "" && jahr != 0 && !strings.Contains(auflage, jahrText):
		return auflage + " · " + jahrText
	case auflage != "":
		return auflage
	case jahr != 0:
		return "Ausgabe " + jahrText
	}
	return "Auflage ohne Angabe"
}

// auflagenAufschluesselung ist der Zwilling der gleichnamigen Funktion in auflagenText.js.
func auflagenAufschluesselung(auflagen []SchulbuchAuflage) string {
	teile := make([]string, 0, len(auflagen))
	for _, a := range auflagen {
		teile = append(teile, exemplarText(a.Gesamt)+" der "+auflagenBeschriftung(a.Auflage, a.Erscheinungsjahr))
	}
	return fmt.Sprintf("Bestand aus %d Auflagen: %s", len(auflagen), strings.Join(teile, ", "))
}
