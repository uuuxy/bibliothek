package pdf

import (
	"bytes"
	"time"

	"github.com/phpdave11/gofpdf"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/pdfzeichen"
)

// Der Ausdruck des Zugangsbuchs. Aufbau wie beim Abgangsbuch (abgangsbuch.go): ein
// Abschnitt je Topf, jeder mit eigener Stückzahl, leere werden übersprungen.

// zugangSpalten: Die Spalten sind die der Arbeitshilfe: Eingangsdatum, Titel, Anzahl, Lieferant
// und Inventarnummer (docs/mittel_konzept.md 7.1), die Nummer auf dem Etikett, im Programm der
// Barcode. Eine Zeile fasst die Exemplare eines Titels zusammen, die am selben Tag vom selben
// Lieferanten kamen; jeder Barcode steht darin, denn genau die braucht die Bestandskartei.
var zugangSpalten = []tabellenSpalte{
	{Breite: 20, Kopf: "Zugang"}, {Breite: 57, Kopf: "Titel", Umbrechen: true}, {Breite: 14, Kopf: "Anzahl", Rechts: true},
	{Breite: 36, Kopf: "Barcodes", Umbrechen: true}, {Breite: 42, Kopf: "Lieferant", Umbrechen: true},
}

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
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	p.AddPage()
	zeichneBestandsbuchKopf(p, tr, "Zugangsbuch", buch.Von, buch.Bis, schule)

	gezeigt := 0
	for _, abschnitt := range buch.Abschnitte {
		gezeigt += zugangsbuchAbschnitt(p, tr, abschnitt)
	}
	if gezeigt == 0 {
		zeichneLeerSatz(p, tr, "In diesem Zeitraum ist kein Exemplar in den Bestand gekommen.")
	}

	zugangsbuchFuss(p, tr, buch.Gesamt, buch.OhneZuordnung)
	zeichneBestandsbuchFuss(p, tr, "Zugangsbuch", buch.Von, buch.Bis)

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
	zeichneAbschnittKopf(p, tr, abschnitt.Titel, 4*tabellenZeile)

	t := tabelle{spalten: zugangSpalten}
	t.beginne(p, tr)
	for _, z := range zeilen {
		t.zeichneZeile(p, tr, textZellen(
			z.Datum.Format(datumsformat), z.Titel, betrag.Ganzzahl(z.Anzahl), z.Barcodes, z.Lieferant)...)
	}

	p.Ln(2)
	zeichneSummenband(p, tr, "Summe "+abschnitt.Titel, "", exemplarText(abschnitt.Exemplare))
	return len(zeilen)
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
