package pdf

import (
	"bytes"
	"fmt"
	"time"

	"github.com/phpdave11/gofpdf"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/pdfzeichen"
)

// Der Ausdruck des Abgangsbuchs — das Blatt, das die Schule zum Stichtag abheftet.
//
// Zwei Abschnitte, einer je Topf, jeder mit eigener Stückzahl: Die Finanzen von Land und
// Schulträger werden getrennt geführt (docs/mittel_konzept.md 1.1/1.2), und wer die Summen
// aus einer gemischten Liste von Hand zieht, zieht sie jedes Halbjahr neu und anders.
// Dieselbe Regel und dieselben Überschriften wie im Bestellbericht.

// abgangSpalten: Eine Zeile fasst die Exemplare eines Titels zusammen, die am selben Tag aus
// demselben Grund gingen, mit Anzahl und allen Barcodes (internal/bestandsbuch). Der Nachweis
// kürzt weder Titel noch Barcodes.
var abgangSpalten = []tabellenSpalte{
	{Breite: 20, Kopf: "Abgang"}, {Breite: 49, Kopf: "Titel", Umbrechen: true}, {Breite: 20, Kopf: "Signatur"},
	{Breite: 26, Kopf: "Grund"}, {Breite: 14, Kopf: "Anzahl", Rechts: true}, {Breite: 40, Kopf: "Barcodes", Umbrechen: true},
}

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
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	p.AddPage()
	zeichneBestandsbuchKopf(p, tr, "Abgangsbuch", buch.Von, buch.Bis, schule)

	gezeigt := 0
	for _, abschnitt := range buch.Abschnitte {
		gezeigt += abgangsbuchAbschnitt(p, tr, abschnitt)
	}
	if gezeigt == 0 {
		zeichneLeerSatz(p, tr, "In diesem Zeitraum ist kein Exemplar aus dem Bestand gegangen.")
	}

	abgangsbuchFuss(p, tr, buch)
	zeichneBestandsbuchFuss(p, tr, "Abgangsbuch", buch.Von, buch.Bis)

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

	zeichneAbschnittKopf(p, tr, abschnitt.Titel, 4*tabellenZeile)

	t := tabelle{spalten: abgangSpalten}
	t.beginne(p, tr)
	for _, z := range zeilen {
		t.zeichneZeile(p, tr, textZellen(
			z.Datum.Format(datumsformat), z.Titel, z.Signatur, z.GrundText, betrag.Ganzzahl(z.Anzahl), z.Barcodes)...)
	}

	p.Ln(2)
	zeichneSummenband(p, tr, "Summe "+abschnitt.Titel, "", exemplarText(abschnitt.Exemplare))
	return len(zeilen)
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
		"Hinweis: %s weitere Exemplare sind ausgesondert, ohne dass ein Abgangsdatum bekannt ist. "+
			"Sie wurden vor der Einführung des Abgangsbuchs ausgebucht und können keinem Zeitraum "+
			"zugeordnet werden; sie stehen deshalb in keiner Halbjahresliste.", betrag.Ganzzahl(n))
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
		"Hinweis: %s Exemplare wurden in diesem Zeitraum mit ihrem Titel oder als endgültig entfernter "+
			"Verlust aus dem Katalog gelöscht, statt ausgesondert zu werden. "+
			"Titel, Signatur und Abgangsgrund sind mit ihnen gelöscht worden; sie stehen "+
			"deshalb in keiner Liste oben. Ihre Nummern sind im Protokoll nachschlagbar.", betrag.Ganzzahl(n))
}
