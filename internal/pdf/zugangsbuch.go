package pdf

import (
	"bytes"
	"fmt"
	"time"

	"github.com/phpdave11/gofpdf"

	"bibliothek/internal/pkg/pdfzeichen"
)

// Der Ausdruck des Zugangsbuchs. Aufbau wie beim Abgangsbuch (abgangsbuch.go): ein
// Abschnitt je Topf, jeder mit eigener Stückzahl, leere werden übersprungen.
//
// Die Spalten sind die der Arbeitshilfe: Eingangsdatum, Titel, Anzahl, Lieferant und
// Inventarnummer (docs/mittel_konzept.md 7.1), die Nummer auf dem Etikett, im Programm der
// Barcode. Eine Zeile fasst die Exemplare eines Titels zusammen, die am selben Tag vom selben
// Lieferanten kamen; jeder Barcode steht darin, denn genau die braucht die Bestandskartei.

const (
	zugangSpalteDatum     = 20.0
	zugangSpalteTitel     = 58.0
	zugangSpalteAnzahl    = 14.0
	zugangSpalteBarcodes  = 36.0
	zugangSpalteLieferant = 42.0
)

// ZugangsZeile ist eine Zeile des Blatts: die Exemplare eines Titels von einem Tag.
type ZugangsZeile struct {
	Datum  time.Time
	Titel  string
	Anzahl int
	// Barcodes ist der fertige Text der Tür, fortlaufende als Bereich.
	Barcodes  string
	Lieferant string
}

// ZugangsAbschnitt ist ein Topf des Blatts mit seiner Überschrift und der Zahl seiner
// Exemplare.
type ZugangsAbschnitt struct {
	Titel     string
	Exemplare int
	Zeilen    []ZugangsZeile
}

// Zugangsbuch ist die Eingabe des Blatts. Gliederung, Überschriften und Zahlen kommen von der
// Tür; sie sind dieselben wie in der Liste auf dem Bildschirm.
type Zugangsbuch struct {
	Von        time.Time
	Bis        time.Time
	Abschnitte []ZugangsAbschnitt
	// Gesamt ist die Zahl der Zugänge im Zeitraum.
	Gesamt int
	// OhneZuordnung sagt, dass es Zugänge ohne hinterlegte Bestellung gibt. Das Blatt erklärt
	// dann unter der Liste, was ihr Abschnitt bedeutet.
	OhneZuordnung bool
}

// ErzeugeZugangsbuch setzt das Zugangsbuch eines Zeitraums als Blatt zum Abheften.
func ErzeugeZugangsbuch(buch Zugangsbuch, schule SchuleInfo) ([]byte, error) {
	p := pdfzeichen.NewDokument()
	p.SetMargins(20, 20, 20)
	p.SetAutoPageBreak(true, 20)
	tr := pdfzeichen.Ersetze
	p.SetCellMargin(berichtZellRand)
	bestandsbuchSeitenzahlen(p, tr, "Zugangsbuch", buch.Von, buch.Bis)
	p.AddPage()

	bestandsbuchKopf(p, tr, "Zugangsbuch", buch.Von, buch.Bis, schule)

	gezeigt := 0
	for _, abschnitt := range buch.Abschnitte {
		gezeigt += zugangsbuchAbschnitt(p, tr, abschnitt)
	}
	if gezeigt == 0 {
		p.SetFont(pdfzeichen.Schrift, "", 10)
		setzeTinte(p, farbeOnSurfaceVariant)
		p.Cell(0, 8, tr("In diesem Zeitraum ist kein Exemplar in den Bestand gekommen."))
		setzeTinte(p, farbeOnSurface)
		p.Ln(10)
	}

	zugangsbuchFuss(p, tr, buch.Gesamt, buch.OhneZuordnung)

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func zugangsbuchAbschnitt(p *gofpdf.Fpdf, tr func(string) string, abschnitt ZugangsAbschnitt) int {
	zeilen := abschnitt.Zeilen
	if len(zeilen) == 0 {
		return 0
	}
	zeichneAbschnittKopf(p, tr, abschnitt.Titel)

	koepfe := func() { zugangsbuchSpaltenkoepfe(p, tr) }
	koepfe()
	for _, z := range zeilen {
		p.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
		zeichneBuchzeile(p, tr, []buchzelle{
			{breite: zugangSpalteDatum, text: z.Datum.Format(datumsformat)},
			{breite: zugangSpalteTitel, text: pdfzeichen.KuerzeAufZelle(p, tr, z.Titel, zugangSpalteTitel)},
			{breite: zugangSpalteAnzahl, text: fmt.Sprint(z.Anzahl), rechts: true},
			{breite: zugangSpalteBarcodes, text: z.Barcodes, umbrechen: true},
			{breite: zugangSpalteLieferant, text: pdfzeichen.KuerzeAufZelle(p, tr, z.Lieferant, zugangSpalteLieferant)},
		}, koepfe)
	}

	p.Ln(2)
	zeichneSummenband(p, tr, "Summe "+abschnitt.Titel, "", exemplarText(abschnitt.Exemplare))
	return len(zeilen)
}

func zugangsbuchSpaltenkoepfe(p *gofpdf.Fpdf, tr func(string) string) {
	zeichneTabellenKopf(p, tr, []tabellenSpalte{
		{Breite: zugangSpalteDatum, Kopf: "Zugang"},
		{Breite: zugangSpalteTitel, Kopf: "Titel"},
		{Breite: zugangSpalteAnzahl, Kopf: "Anzahl", Rechts: true},
		{Breite: zugangSpalteBarcodes, Kopf: "Barcodes"},
		{Breite: zugangSpalteLieferant, Kopf: "Lieferant"},
	})
}

// zugangsbuchFuss nennt die Gesamtzahl und erklärt den Abschnitt „ohne Zuordnung", wenn es
// ihn gibt.
//
// Diese Erklärung gehört auf das Blatt, weil sie eine Einschränkung des Nachweises ist: Ein
// Exemplar ohne hinterlegte Bestellung trägt als Zugangsdatum den Tag, an dem es im Programm
// entstanden ist; bei einer Korrektur des Bestands ist das nicht zwingend der Tag, an dem das
// Buch in die Schule kam.
func zugangsbuchFuss(p *gofpdf.Fpdf, tr func(string) string, gesamt int, ohneBestellung bool) {
	zeichneGesamtband(p, tr, "Zugänge im Zeitraum", exemplarText(gesamt))
	if ohneBestellung {
		zeichneHinweis(p, tr, "Hinweis: Zu den Exemplaren im Abschnitt „ohne Zuordnung“ ist keine Bestellung "+
			"hinterlegt, weil sie aus dem Altbestand, einer Handanlage oder einer Bestandskorrektur stammen. "+
			"Aus welchen Mitteln sie bezahlt "+
			"wurden, ist deshalb nicht belegt, und ihr Zugangsdatum ist der Tag, an dem sie im Programm "+
			"angelegt wurden.")
	}
}
