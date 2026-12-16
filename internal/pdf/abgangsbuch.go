package pdf

import (
	"bytes"
	"fmt"
	"time"

	"github.com/phpdave11/gofpdf"

	"bibliothek/internal/pkg/pdfzeichen"
)

// Der Ausdruck des Abgangsbuchs — das Blatt, das die Schule zum Stichtag abheftet.
//
// Zwei Abschnitte, einer je Topf, jeder mit eigener Stückzahl: Die Finanzen von Land und
// Schulträger werden getrennt geführt (docs/mittel_konzept.md 1.1/1.2), und wer die Summen
// aus einer gemischten Liste von Hand zieht, zieht sie jedes Halbjahr neu und anders.
// Dieselbe Regel und dieselben Überschriften wie im Bestellbericht.

// Eine Zeile fasst die Exemplare eines Titels zusammen, die am selben Tag aus demselben Grund
// gingen, mit Anzahl und allen Barcodes (internal/bestandsbuch).
const (
	abgangSpalteDatum    = 20.0
	abgangSpalteTitel    = 50.0
	abgangSpalteSignatur = 20.0
	abgangSpalteGrund    = 26.0
	abgangSpalteAnzahl   = 14.0
	abgangSpalteBarcodes = 40.0
	abgangZeilenHoehe    = 6.0
	abgangUmbruchAbY     = 250.0
)

// AbgangsZeile ist eine Zeile des Blatts: die Exemplare eines Titels, die an einem Tag aus
// einem Grund gingen.
type AbgangsZeile struct {
	Datum     time.Time
	Titel     string
	Signatur  string
	GrundText string
	Anzahl    int
	// Barcodes ist der fertige Text der Tür, fortlaufende als Bereich.
	Barcodes string
}

// AbgangsAbschnitt ist ein Topf des Blatts mit seiner Überschrift und der Zahl seiner
// Exemplare.
type AbgangsAbschnitt struct {
	Titel     string
	Exemplare int
	Zeilen    []AbgangsZeile
}

// Abgangsbuch ist die Eingabe des Blatts. Gliederung, Überschriften und Zahlen kommen von der
// Tür; sie sind dieselben wie in der Liste auf dem Bildschirm.
type Abgangsbuch struct {
	Von        time.Time
	Bis        time.Time
	Abschnitte []AbgangsAbschnitt
	// Gesamt ist die Zahl der Abgänge im Zeitraum.
	Gesamt int
	// OhneZeitpunkt und AusKatalogGeloescht zählen, was in keinem Abschnitt steht; das Blatt
	// nennt beide Zahlen unter der Liste.
	OhneZeitpunkt       int
	AusKatalogGeloescht int
}

// ErzeugeAbgangsbuch setzt das Abgangsbuch eines Zeitraums als Blatt zum Abheften.
func ErzeugeAbgangsbuch(buch Abgangsbuch, schule SchuleInfo) ([]byte, error) {
	p := pdfzeichen.NewDokument()
	p.SetMargins(20, 20, 20)
	p.SetAutoPageBreak(true, 20)
	tr := pdfzeichen.Ersetze
	p.SetCellMargin(berichtZellRand)
	bestandsbuchSeitenzahlen(p, tr, "Abgangsbuch", buch.Von, buch.Bis)
	p.AddPage()

	bestandsbuchKopf(p, tr, "Abgangsbuch", buch.Von, buch.Bis, schule)

	gezeigt := 0
	for _, abschnitt := range buch.Abschnitte {
		gezeigt += abgangsbuchAbschnitt(p, tr, abschnitt)
	}
	if gezeigt == 0 {
		p.SetFont(pdfzeichen.Schrift, "", 10)
		setzeTinte(p, farbeOnSurfaceVariant)
		p.Cell(0, 8, tr("In diesem Zeitraum ist kein Exemplar aus dem Bestand gegangen."))
		setzeTinte(p, farbeOnSurface)
		p.Ln(10)
	}

	abgangsbuchFuss(p, tr, buch)

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// abgangsbuchAbschnitt zeichnet einen Topf und liefert die Zahl seiner Zeilen.
//
// Leere Abschnitte überspringt das Blatt: Eine Überschrift ohne Inhalt hilft niemandem, der
// den Nachweis abheftet. Auf dem Bildschirm steht der leere Topf als Feld mit einer Null,
// siehe abschnitteAus in internal/api/katalog/bestandsbuch.go.
func abgangsbuchAbschnitt(p *gofpdf.Fpdf, tr func(string) string, abschnitt AbgangsAbschnitt) int {
	zeilen := abschnitt.Zeilen
	if len(zeilen) == 0 {
		return 0
	}

	zeichneAbschnittKopf(p, tr, abschnitt.Titel)

	koepfe := func() { abgangsbuchSpaltenkoepfe(p, tr) }
	koepfe()
	for _, z := range zeilen {
		// Ein überlanger Titel schöbe die Spalten der Zeile nach rechts. Gekürzt wird mit
		// Auslassungszeichen: Auf einem Nachweis, den jemand unterschreibt, muss ein gekürzter
		// Titel als gekürzt erkennbar sein. Die Barcodes laufen um, keiner fehlt.
		p.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
		zeichneBuchzeile(p, tr, []buchzelle{
			{breite: abgangSpalteDatum, text: z.Datum.Format(datumsformat)},
			{breite: abgangSpalteTitel, text: pdfzeichen.KuerzeAufZelle(p, tr, z.Titel, abgangSpalteTitel)},
			{breite: abgangSpalteSignatur, text: pdfzeichen.KuerzeAufZelle(p, tr, z.Signatur, abgangSpalteSignatur)},
			{breite: abgangSpalteGrund, text: z.GrundText},
			{breite: abgangSpalteAnzahl, text: fmt.Sprint(z.Anzahl), rechts: true},
			{breite: abgangSpalteBarcodes, text: z.Barcodes, umbrechen: true},
		}, koepfe)
	}

	p.Ln(2)
	zeichneSummenband(p, tr, "Summe "+abschnitt.Titel, "", exemplarText(abschnitt.Exemplare))
	return len(zeilen)
}

func abgangsbuchSpaltenkoepfe(p *gofpdf.Fpdf, tr func(string) string) {
	zeichneTabellenKopf(p, tr, []tabellenSpalte{
		{Breite: abgangSpalteDatum, Kopf: "Abgang"},
		{Breite: abgangSpalteTitel, Kopf: "Titel"},
		{Breite: abgangSpalteSignatur, Kopf: "Signatur"},
		{Breite: abgangSpalteGrund, Kopf: "Grund"},
		{Breite: abgangSpalteAnzahl, Kopf: "Anzahl", Rechts: true},
		{Breite: abgangSpalteBarcodes, Kopf: "Barcodes"},
	})
}

// abgangsbuchFuss nennt die Gesamtzahl und darunter, was nicht in der Liste steht.
//
// Die beiden Hinweise sind die wichtigeren Zeilen: Was vor Migration 128 ausgesondert wurde,
// trägt kein Datum und steht in keiner Halbjahresliste; was körperlich gelöscht wurde, steht in
// gar keiner Abfrage mehr. Ein Nachweis, der das verschweigt, behauptet eine Vollständigkeit, die
// er nicht hat, und erfundene Zeilen wären schlimmer.
func abgangsbuchFuss(p *gofpdf.Fpdf, tr func(string) string, buch Abgangsbuch) {
	zeichneGesamtband(p, tr, "Abgänge im Zeitraum", exemplarText(buch.Gesamt))
	if buch.OhneZeitpunkt > 0 {
		zeichneHinweis(p, tr, hinweisOhneZeitpunkt(buch.OhneZeitpunkt))
	}
	if buch.AusKatalogGeloescht > 0 {
		zeichneHinweis(p, tr, hinweisAusKatalogGeloescht(buch.AusKatalogGeloescht))
	}
}

// hinweisOhneZeitpunkt nennt die Exemplare, die ohne Abgangsdatum ausgesondert sind. Der Satz
// hat für ein einzelnes Exemplar eine eigene Form.
func hinweisOhneZeitpunkt(n int) string {
	if n == 1 {
		return "Hinweis: 1 weiteres Exemplar ist ausgesondert, ohne dass ein Abgangsdatum bekannt ist. " +
			"Es wurde vor der Einführung des Abgangsbuchs ausgebucht und kann keinem Zeitraum " +
			"zugeordnet werden; es steht deshalb in keiner Halbjahresliste."
	}
	return fmt.Sprintf(
		"Hinweis: %d weitere Exemplare sind ausgesondert, ohne dass ein Abgangsdatum bekannt ist. "+
			"Sie wurden vor der Einführung des Abgangsbuchs ausgebucht und können keinem Zeitraum "+
			"zugeordnet werden; sie stehen deshalb in keiner Halbjahresliste.", n)
}

// hinweisAusKatalogGeloescht nennt die Exemplare, die im Zeitraum aus dem Katalog gelöscht statt
// ausgesondert wurden, in der Form für eines oder für mehrere.
func hinweisAusKatalogGeloescht(n int) string {
	if n == 1 {
		return "Hinweis: 1 Exemplar wurde in diesem Zeitraum mit seinem Titel oder als endgültig entfernter " +
			"Verlust aus dem Katalog gelöscht, statt ausgesondert zu werden. " +
			"Titel, Signatur und Abgangsgrund sind mit ihm gelöscht worden; es steht " +
			"deshalb in keiner Liste oben. Seine Nummer ist im Protokoll nachschlagbar."
	}
	return fmt.Sprintf(
		"Hinweis: %d Exemplare wurden in diesem Zeitraum mit ihrem Titel oder als endgültig entfernter "+
			"Verlust aus dem Katalog gelöscht, statt ausgesondert zu werden. "+
			"Titel, Signatur und Abgangsgrund sind mit ihnen gelöscht worden; sie stehen "+
			"deshalb in keiner Liste oben. Ihre Nummern sind im Protokoll nachschlagbar.", n)
}
