package pdf

import (
	"fmt"
	"strings"
	"time"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/code"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/props"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/schulzeit"
)

// Schueler ist der Empfänger der Rechnung mit seiner Anschrift für das Fensterkuvert.
// Volljaehrig wählt die Anrede: Einen volljährigen Schüler spricht der Brief selbst an, wie der
// Bescheid (bescheidSnapshotAus).
type Schueler struct {
	Vorname     string
	Nachname    string
	Strasse     string
	Hausnummer  string
	PLZ         string
	Ort         string
	Volljaehrig bool
}

// RechnungsPosition ist eine Zeile der Rechnung: eine offene Forderung.
type RechnungsPosition struct {
	Titel        string
	Barcode      string
	Ausleihdatum time.Time
	Ersatzpreis  betrag.Cent
	// Land sagt, dass die Position ein Buch des Landes betrifft (Eigentum nach
	// repository.ExemplarTopfSQL). Das entscheidet den Zahlungsweg: Bücher des Landes an das
	// Land, alles andere (Bücherei, Geräte) an den Schulträger (zahlungsweg.go). Eine Rechnung
	// kann beides tragen; sie listet alle offenen Forderungen eines Schülers und sucht sie sich
	// nicht aus.
	Land bool
}

// ErzeugeRechnung erzeugt die Rechnung als PDF nach DIN 5008. zahlung nennt das Konto des Landes
// (Zahlstelle und Bankverbindung aus den Einstellungen); bar in der Bibliothek ist für ein
// Lernmittel der Weg, den die Arbeitshilfe ausdrücklich untersagt.
func ErzeugeRechnung(schueler Schueler, positionen []RechnungsPosition, schule SchuleInfo, zahlung Zahlungsangaben) ([]byte, error) {
	bauer, err := marotoKonfig()
	if err != nil {
		return nil, err
	}
	konfig := bauer.
		WithPageSize("A4").
		WithLeftMargin(25). // linker Rand 25 mm nach DIN 5008
		WithTopMargin(rechnungRandOben).
		WithRightMargin(20).
		Build()

	m := maroto.New(konfig)

	baueAnschrift(m, schule, schueler)
	baueKopf(m)
	baueEinleitung(m, schueler.Volljaehrig)
	bauePositionen(m, positionen)
	baueFuss(m, positionen, zahlung)

	dokument, err := m.Generate()
	if err != nil {
		return nil, err
	}

	return dokument.GetBytes(), nil
}

// rechnungRandOben ist der obere Rand des Blatts in mm; das Fensterfeld rechnet von ihm aus.
const rechnungRandOben = 20.0

func baueAnschrift(m core.Maroto, schule SchuleInfo, schueler Schueler) {
	// Fensterfeld nach DIN 5008 Form A wie beim Bescheid (bescheid.go): die Absenderzeile in den
	// 5 mm über der Anschrift, die Anschrift ab 45 mm, damit beide im Fenster des Kuverts stehen.
	m.AddRow(bescheidYAnschrift-5-rechnungRandOben, col.New(12))
	m.AddRow(5,
		col.New(12).Add(
			marotoText(schule.Absenderzeile(), props.Text{
				Size:  8,
				Style: fontstyle.Bold,
				Align: align.Left,
			}),
		),
	)

	// Die Anschrift nach der Regel aller Briefe an Leser (briefAnschrift). Einen minderjährigen
	// Schüler vertreten die Erziehungsberechtigten: Die Zeile über dem Namen ist die des Bescheids,
	// passend zur Anrede „Sehr geehrte Erziehungsberechtigte“ (baueEinleitung).
	kopf := make([]string, 0, 2)
	if !schueler.Volljaehrig {
		kopf = append(kopf, BescheidAnAnErzieher)
	}
	kopf = append(kopf, strings.TrimSpace(schueler.Vorname+" "+schueler.Nachname))
	anschriftZeilen := briefAnschrift(kopf, StrasseMitNummer(schueler.Strasse, schueler.Hausnummer), schueler.PLZ, schueler.Ort)

	for _, zeile := range anschriftZeilen {
		m.AddRow(5,
			col.New(12).Add(
				marotoText(zeile, props.Text{
					Size:  10,
					Align: align.Left,
				}),
			),
		)
	}

	// Abstand vor dem Betreff nach DIN 5008
	m.AddRow(20, col.New(12))
}

func baueKopf(m core.Maroto) {
	// Datum rechtsbündig
	m.AddRow(10,
		col.New(12).Add(
			marotoText(fmt.Sprintf("Datum: %s", schulzeit.Jetzt().Format("02.01.2006")), props.Text{
				Size:  10,
				Align: align.Right,
			}),
		),
	)

	// Betreff
	m.AddRow(15,
		col.New(12).Add(
			marotoText("Ersatzforderung für verlorene Medien", props.Text{
				Size:  12,
				Style: fontstyle.Bold,
				Align: align.Left,
			}),
		),
	)
}

func baueEinleitung(m core.Maroto, volljaehrig bool) {
	anrede := "Sehr geehrte Erziehungsberechtigte,"
	if volljaehrig {
		anrede = "Sehr geehrte Damen und Herren,"
	}
	m.AddRow(10,
		col.New(12).Add(
			marotoText(anrede, props.Text{Size: 10}),
		),
	)
	m.AddRow(15,
		col.New(12).Add(
			marotoText("bitte überweisen Sie die Ersatzforderung für folgende Medien:", props.Text{Size: 10}),
		),
	)
}

func bauePositionen(m core.Maroto, positionen []RechnungsPosition) {
	// Kopf der Tabelle
	m.AddRow(10,
		col.New(5).Add(marotoText("Titel", props.Text{Size: 10, Style: fontstyle.Bold})),
		col.New(3).Add(marotoText("Barcode", props.Text{Size: 10, Style: fontstyle.Bold, Align: align.Center})),
		col.New(2).Add(marotoText("Ausgeliehen", props.Text{Size: 10, Style: fontstyle.Bold})),
		col.New(2).Add(marotoText("Preis", props.Text{Size: 10, Style: fontstyle.Bold, Align: align.Right})),
	)

	// Zeilen der Tabelle
	var summe betrag.Cent
	for _, position := range positionen {
		m.AddRows(positionsZeilen(position)...)
		summe += position.Ersatzpreis
	}

	// Summenzeile
	m.AddRow(15,
		col.New(10).Add(marotoText("Summe:", props.Text{Size: 10, Style: fontstyle.Bold, Align: align.Right})),
		col.New(2).Add(marotoText(summe.Text()+" EUR", props.Text{Size: 10, Style: fontstyle.Bold, Align: align.Right})),
	)
}

// baueFuss zeichnet den Zahlungsweg, je Topf einen, damit Geld des Landes und
// Geld des Schulträgers nicht in einer Summe auf einem Konto landen (zahlungsweg.go).
func baueFuss(m core.Maroto, positionen []RechnungsPosition, zahlung Zahlungsangaben) {
	var land, traeger betrag.Cent
	for _, position := range positionen {
		if position.Land {
			land += position.Ersatzpreis
			continue
		}
		traeger += position.Ersatzpreis
	}

	m.AddRow(20, col.New(12))
	for _, block := range zahlungswegBloecke(land, traeger, zahlung) {
		if block.Ueberschrift != "" {
			m.AddRow(6, col.New(12).Add(
				marotoText(block.Ueberschrift, props.Text{Size: 9, Style: fontstyle.Bold}),
			))
		}
		for _, zeile := range block.Zeilen {
			m.AddRow(5, col.New(12).Add(marotoText(zeile, props.Text{Size: 9})))
		}
		m.AddRow(6, col.New(12))
	}
}

// positionsZeilen liefert zwei Zeilen: den Rechnungsposten mit Barcode-Bild und darunter
// die lesbare Barcode-Nummer.
func positionsZeilen(position RechnungsPosition) []core.Row {
	return []core.Row{
		row.New(12).Add(
			col.New(5).Add(marotoText(position.Titel, props.Text{Size: 10})),
			code.NewBarCol(3, position.Barcode, props.Barcode{Center: true, Percent: 90}),
			col.New(2).Add(marotoText(position.Ausleihdatum.In(schulzeit.Zone()).Format("02.01.2006"), props.Text{Size: 10})),
			col.New(2).Add(marotoText(position.Ersatzpreis.Text()+" EUR", props.Text{Size: 10, Align: align.Right})),
		),
		row.New(5).Add(
			col.New(5),
			col.New(3).Add(marotoText(position.Barcode, props.Text{Size: 8, Align: align.Center})),
			col.New(4),
		),
	}
}
