package pdf

import (
	"bytes"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/coverdatei"
	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// Der Export der Schulbücher ist ein PDF, kein Excel („es rechnet niemand"). Entscheidend ist
// das Coverbild: In einer .xlsx schwebt ein Bild über der Zelle statt darin, verrutscht beim
// Sortieren und bläht die Datei. Im PDF steht es fest an seiner Zeile, druckt sauber und öffnet
// sich ohne Excel.
//
// Gezeigt wird, was der Reiter zeigt: Bild, Titel, Autor, ISBN, Jahrgang, Schulzweig, Gesamt,
// Verliehen, Verfügbar; unter dem Titel der Autor und was bestellt ist, und bei einem Buch in
// mehreren Auflagen, woraus die Zahlen bestehen.

// Spaltenbreiten in mm; der Titel nimmt den Rest der Blattbreite. Mit 2 mm Innenabstand
// (berichtZellRand) braucht die ISBN (13 Ziffern, 21,7 mm) 26 mm, „10–13“ 12,5 mm, eine Zahl mit
// Kopf 10 mm, der Tag der Zählung 19,5 mm und der Schulzweig „Hauptschule“ 21 mm. Der Autor steht
// unter dem Titel wie in den Listen am Bildschirm (ui/BuchZeile): Eine eigene Spalte kürzte schon
// Namen mit zehn Buchstaben.
const (
	spCover    = 10.5
	spISBN     = 26.0
	spJg       = 12.5
	spZweig    = 21.0
	spGezaehlt = 19.5
	spZahl     = 10.0
	// randUnten ist die Schwelle, ab der eine weitere Zeile nicht mehr aufs Blatt passt. Der
	// Umbruch wird vor dem Cover selbst geprüft, siehe zeichneSchulbuchZeile.
	randUnten = 297.0 - blattRandUnten
	zeilenH   = 18.0
	coverH    = 15.0
	// coverBrt und coverH sind der Platz des Covers in seiner Spalte (Cover sind meist 2:3).
	coverBrt = 10.0
	// titelzeileH, zusatzH und zusatzSchrift gelten für den Titel und was unter ihm steht. Mit
	// höchstens vier Zeilen darunter (zusatzzeilen) sind es 16,8 mm von zeilenH.
	titelzeileH   = 4.0
	zusatzH       = 3.2
	zusatzSchrift = 7.0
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
	belegt := spCover + spISBN + spJg + spZweig + 3*spZahl
	if mitGezaehlt {
		belegt += spGezaehlt
	}
	return blattBreite - belegt
}

// ErzeugeSchulbuecher baut die Bestandsliste. fachName ist die Überschrift („Englisch"
// oder "" für alle Fächer), zusatz die aktive Einschränkung als Klartext.
func ErzeugeSchulbuecher(titel []Schulbuch, fachName, zusatz string, schule SchuleInfo) ([]byte, error) {
	// Die Zählspalte erscheint nur, wenn in dieser Auswahl überhaupt etwas gezählt wurde.
	// Eine Spalte, die auf jedem Blatt leer bliebe, nähme der Titelspalte 19,5 mm weg und
	// behauptete zugleich eine Angabe, die es nicht gibt.
	mitGezaehlt := hatZaehlung(titel)
	breiteTitel := titelBreite(mitGezaehlt)
	fehlendeCover := 0

	pdf := newBlatt()
	tr := pdfzeichen.Ersetze

	ueberschrift := "Schulbücher"
	if fachName != "" {
		ueberschrift += " · " + fachName
	}
	// Der Titel steht auf der ersten Seite, die Spaltenköpfe auf jeder.
	pdf.SetHeaderFunc(func() {
		if pdf.PageNo() == 1 {
			zeichneBlattKopf(pdf, tr, schule, ueberschrift, schulbuchNebenzeile(len(titel), zusatz))
		}
		zeichneKopfzeile(pdf, tr, breiteTitel, mitGezaehlt)
	})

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
		pdf.Ln(4)
		zeichneLeerSatz(pdf, tr, "Keine Schulbücher in dieser Auswahl.")
	}
	zeichneBlattFuss(pdf, tr, 1, fussMitTag(ueberschrift))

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

// schulbuchNebenzeile ist die Zeile unter der Überschrift: die Einschränkung, wenn es eine
// gibt, dann die Zahl der Titel. Den Tag des Ausdrucks nennt der Kopf.
func schulbuchNebenzeile(anzahl int, zusatz string) string {
	hinweis := betrag.Ganzzahl(anzahl) + " Titel"
	if zusatz != "" {
		hinweis = zusatz + " · " + hinweis
	}
	return hinweis
}

// zeichneKopfzeile schreibt die Spaltennamen.
func zeichneKopfzeile(pdf *gofpdf.Fpdf, tr func(string) string, breiteTitel float64, mitGezaehlt bool) {
	spalten := []tabellenSpalte{
		{Breite: spCover}, {Breite: breiteTitel, Kopf: "Titel"},
		{Breite: spISBN, Kopf: "ISBN"}, {Breite: spJg, Kopf: "Jahrg.", Rechts: true}, {Breite: spZweig, Kopf: "Schulzweig"},
	}
	if mitGezaehlt {
		spalten = append(spalten, tabellenSpalte{Breite: spGezaehlt, Kopf: "Gezählt"})
	}
	spalten = append(spalten, tabellenSpalte{Breite: spZahl, Kopf: "Ges.", Rechts: true},
		tabellenSpalte{Breite: spZahl, Kopf: "Verl.", Rechts: true}, tabellenSpalte{Breite: spZahl, Kopf: "Verf.", Rechts: true})
	tabelle{spalten: spalten}.zeichneKoepfe(pdf, tr)
}

// zeichneFachTrenner setzt eine Zwischenüberschrift über die Bücher eines Fachs.
func zeichneFachTrenner(pdf *gofpdf.Fpdf, tr func(string) string, fach string) {
	zeichneAbschnittKopf(pdf, tr, fach, zeilenH)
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
	platz := coverdatei.Flaeche{X: blattRandLinks + (spCover-coverBrt)/2, Y: oben + (zeilenH-coverH)/2, Breite: coverBrt, Hoehe: coverH}
	if !coverdatei.BindeEin(pdf, t.CoverURL, platz) && t.CoverURL != "" {
		*fehlend++
	}

	pdf.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	pdf.SetXY(blattRandLinks, oben)
	pdf.CellFormat(spCover, zeilenH, "", "", 0, "", false, 0, "")
	zeichneTitelZelle(pdf, tr, t, breiteTitel)
	pdf.CellFormat(spISBN, zeilenH, tr(t.ISBN), "", 0, "L", false, 0, "")
	pdf.CellFormat(spJg, zeilenH, tr(jahrgangText(t)), "", 0, "R", false, 0, "")
	pdf.CellFormat(spZweig, zeilenH, tr(pdfzeichen.KuerzeAufZelle(pdf, tr, strings.TrimSpace(t.Zweig), spZweig)), "", 0, "L", false, 0, "")
	if mitGezaehlt {
		pdf.CellFormat(spGezaehlt, zeilenH, tr(t.Gezaehlt), "", 0, "L", false, 0, "")
	}
	pdf.CellFormat(spZahl, zeilenH, tr(betrag.Ganzzahl(t.Gesamt)), "", 0, "R", false, 0, "")
	pdf.CellFormat(spZahl, zeilenH, tr(betrag.Ganzzahl(t.Verliehen)), "", 0, "R", false, 0, "")
	pdf.CellFormat(spZahl, zeilenH, tr(betrag.Ganzzahl(t.Verfuegbar)), "", 1, "R", false, 0, "")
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
// Block in der Mitte, auf einer Höhe mit den übrigen Spalten. Der Titel läuft um, soweit die
// zusatzzeilen Platz lassen. Die Zelle behält ihre Höhe: Wüchse die Zeile, stimmte der Umbruch vor
// dem Cover nicht mehr (zeichneSchulbuchZeile).
func zeichneTitelZelle(pdf *gofpdf.Fpdf, tr func(string) string, t Schulbuch, breite float64) {
	pdf.SetFont(pdfzeichen.Schrift, "", zusatzSchrift)
	zusatz := zusatzzeilen(pdf, tr, t, breite)
	hoeheZusatz := float64(len(zusatz)) * zusatzH
	pdf.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	platz := breite - 2*pdf.GetCellMargin()
	titel := kuerzeAufLinien(pdf, tr, brichUm(pdf, tr, strings.TrimSpace(t.Titel), platz), platz, int((zeilenH-hoeheZusatz)/titelzeileH))

	x, y := pdf.GetXY()
	pdf.SetXY(x, y+(zeilenH-float64(len(titel))*titelzeileH-hoeheZusatz)/2)
	for _, zeile := range titel {
		pdf.CellFormat(breite, titelzeileH, tr(zeile), "", 2, "L", false, 0, "")
	}
	pdf.SetFont(pdfzeichen.Schrift, "", zusatzSchrift)
	setzeTinte(pdf, farbeOnSurfaceVariant)
	for _, zeile := range zusatz {
		pdf.CellFormat(breite, zusatzH, tr(zeile), "", 2, "L", false, 0, "")
	}
	setzeTinte(pdf, farbeOnSurface)
	pdf.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	pdf.SetXY(x+breite, y)
}

// zusatzzeilen sind die kleinen Zeilen unter dem Titel, umbrochen in der gesetzten Schrift: der
// Autor und was bestellt ist, in den Worten von zulaufSatz (frontend/src/lib/utils/format.js),
// dann die Aufschlüsselung eines Buchs in mehreren Auflagen, wie auf dem Bildschirm.
func zusatzzeilen(pdf *gofpdf.Fpdf, tr func(string) string, t Schulbuch, breite float64) []string {
	bestellt := ""
	if t.ImZulauf > 0 {
		bestellt = betrag.Ganzzahl(t.ImZulauf) + " bestellt"
	}
	zeile := strings.TrimSpace(t.Autor)
	if zeile != "" && bestellt != "" {
		bestellt = " · " + bestellt
	}
	// Ein langer Autor weicht der Zahl: Wer sie nicht liest, bestellt ein zweites Mal.
	zeile = pdfzeichen.KuerzeAufZelle(pdf, tr, zeile, breite-pdf.GetStringWidth(tr(bestellt))) + bestellt
	var zeilen []string
	if zeile != "" {
		zeilen = append(zeilen, zeile)
	}
	if len(t.Auflagen) > 1 {
		zeilen = append(zeilen, pdf.SplitText(tr(auflagenText(pdf, tr, t.Auflagen, breite)), breite)...)
	}
	return zeilen
}

// auflagenText ist die Aufschlüsselung unter dem Titel, gekürzt auf höchstens drei Zeilen: Mehr
// trägt die Tabellenzeile unter Titel und Autor nicht (titelzeileH).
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
	return "Bestand aus " + betrag.Ganzzahl(len(auflagen)) + " Auflagen: " + strings.Join(teile, ", ")
}
