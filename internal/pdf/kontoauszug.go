package pdf

import (
	"fmt"
	"strings"
	"time"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/page"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/props"

	"bibliothek/internal/pkg/schulzeit"
)

// KontoauszugSchueler ist der Schüler, dessen Konto der Auszug zeigt.
type KontoauszugSchueler struct {
	Vorname  string
	Nachname string
	Klasse   string
}

// KontoauszugBuch ist ein ausgeliehenes Buch auf dem Auszug.
type KontoauszugBuch struct {
	Titel          string
	Barcode        string
	Ausleihdatum   time.Time
	Rueckgabedatum time.Time
	// Dauerleihe hat keine Frist und wird nie überfällig.
	Dauerleihe bool
	// IstGeraet heißt: Die Zeile ist ein verliehenes Gerät; Titel trägt den Modellnamen.
	IstGeraet bool
	// GesuchtSeit ist gesetzt, solange die Bibliothek das Buch sucht: Der Leser hat es nach eigener
	// Angabe zurückgegeben, gemahnt wird es nicht (FACHKONZEPT §3).
	GesuchtSeit *time.Time
}

// KontoauszugEintrag bündelt einen Schüler mit seinen Büchern für den Druck vieler Auszüge,
// etwa den Laufzettel der Abgänger mit Unterschriftszeile.
type KontoauszugEintrag struct {
	Schueler KontoauszugSchueler
	Buecher  []KontoauszugBuch
}

// Raster des Auszugs: A4 mit 20 mm Rand, die Tabelle in vier Spalten aus 24 Teilen. Rückgabe
// braucht für ein Datum mit „überfällig" fett 34,5 mm, Barcode für eine 13-stellige Nummer aus
// der bisherigen Bibliothekssoftware 25,5 mm und Luft zum Datum daneben (kontoauszug_test.go).
const (
	kontoauszugRand              = 20
	kontoauszugRaster            = 24
	kontoauszugSpalteTitel       = 10
	kontoauszugSpalteBarcode     = 5
	kontoauszugSpalteAusgeliehen = 4
	kontoauszugSpalteRueckgabe   = 5

	// kontoauszugZeileMindestens ist die Höhe einer Buchzeile in mm. Ein langer Titel bricht in
	// der Titelspalte um; die Zeile wächst dann mit ihm, statt in die nächste zu ragen.
	kontoauszugZeileMindestens = 8.0
	// kontoauszugTextHoehe ist die Höhe einer Zeile Text in 10 pt, wie maroto sie rechnet
	// (Punkt durch Punkte je mm).
	kontoauszugTextHoehe = 10 * 25.4 / 72
)

// ErzeugeKontoauszug erzeugt einen Kontoauszug ohne Unterschriftszeile, den Auszug zum Lesen
// aus der Leserakte.
func ErzeugeKontoauszug(schueler KontoauszugSchueler, buecher []KontoauszugBuch, schule SchuleInfo) ([]byte, error) {
	return ErzeugeKontoauszuege([]KontoauszugEintrag{{Schueler: schueler, Buecher: buecher}}, schule, false)
}

// ErzeugeKontoauszuege erzeugt je Schüler eine Seite. mitUnterschrift hängt eine Zeile für
// Freigabe und Unterschrift an; so dient derselbe Auszug beim Schulabgang als Laufzettel, und
// wer die Unterschrift nicht braucht, lässt die Zeile leer.
func ErzeugeKontoauszuege(eintraege []KontoauszugEintrag, schule SchuleInfo, mitUnterschrift bool) ([]byte, error) {
	bauer, err := marotoKonfig()
	if err != nil {
		return nil, err
	}
	konfig := bauer.
		WithPageSize("A4").
		WithLeftMargin(kontoauszugRand).
		WithTopMargin(kontoauszugRand).
		WithRightMargin(kontoauszugRand).
		WithMaxGridSize(kontoauszugRaster).
		Build()

	m := maroto.New(konfig)

	// Ein Zeitpunkt für das ganze Dokument: Der Stand oben und das „überfällig" in der Liste
	// sagen dasselbe.
	jetzt := schulzeit.Jetzt()
	for _, e := range eintraege {
		p := page.New()
		p.Add(kontoauszugSeite(e.Schueler, e.Buecher, schule, jetzt, mitUnterschrift)...)
		m.AddPages(p)
	}

	dokument, err := m.Generate()
	if err != nil {
		return nil, err
	}
	return dokument.GetBytes(), nil
}

// kontoauszugSeite baut die Zeilen einer Seite des Auszugs.
func kontoauszugSeite(schueler KontoauszugSchueler, buecher []KontoauszugBuch, schule SchuleInfo, jetzt time.Time, mitUnterschrift bool) []core.Row {
	// Der Kopf der Schule wie bei Bestandsbuch und Bestellbericht (zeichneBlattKopf): Name fett,
	// darunter die Anschrift klein und grau.
	zeilen := []core.Row{
		row.New(6).Add(
			col.New().Add(marotoText(schule.Kopfname(), props.Text{Size: 12, Style: fontstyle.Bold})),
		),
		row.New(10).Add(
			col.New().Add(marotoText(schule.Anschriftzeile(), props.Text{
				Size:  8,
				Color: &props.Color{Red: 100, Green: 100, Blue: 100},
			})),
		),
		row.New(15).Add(
			col.New().Add(marotoText(
				kontoauszugUeberschrift(schueler),
				props.Text{Size: 14, Style: fontstyle.Bold, Align: align.Center},
			)),
		),
		row.New(10).Add(
			col.New().Add(marotoText(
				fmt.Sprintf("Stand: %s", jetzt.In(schulzeit.Zone()).Format(datumsformat)),
				props.Text{Size: 10, Align: align.Right},
			)),
		),
		row.New(10).Add(col.New()), // Abstand
		row.New(10).Add(
			col.New(kontoauszugSpalteTitel).Add(marotoText("Titel", props.Text{Size: 10, Style: fontstyle.Bold})),
			col.New(kontoauszugSpalteBarcode).Add(marotoText("Barcode", props.Text{Size: 10, Style: fontstyle.Bold, Align: align.Center})),
			col.New(kontoauszugSpalteAusgeliehen).Add(marotoText("Ausgeliehen", props.Text{Size: 10, Style: fontstyle.Bold})),
			col.New(kontoauszugSpalteRueckgabe).Add(marotoText("Rückgabe", props.Text{Size: 10, Style: fontstyle.Bold})),
		),
	}

	if len(buecher) == 0 {
		zeilen = append(zeilen, row.New(10).Add(
			col.New().Add(marotoText("-- Keine offenen Ausleihen --", props.Text{Size: 10, Style: fontstyle.Italic, Align: align.Center})),
		))
	}

	// Nur die lesbare Nummer, kein Strichcode: Der Auszug ist zum Lesen da, nicht zum Scannen
	// an der Theke, und ein Bild je Zeile füllte das Blatt ohne Nutzen.
	ueberfaelligeBuecher, ueberfaelligeGeraete, mitFrist := 0, 0, 0
	for _, buch := range buecher {
		// Die Höhe der Zeile richtet sich nach der höchsten Spalte (row.New ohne Höhe). Der Abstand
		// unter dem Barcode, der immer in eine Zeile passt, hält die übliche Höhe von 8 mm; der unter
		// Titel und Rückgabe lässt zwei Zeilen bei 8 mm und gibt einem längeren Titel denselben Rand.
		barcodeText := props.Text{Size: 10, Align: align.Center, Bottom: kontoauszugZeileMindestens - kontoauszugTextHoehe}
		titelText := props.Text{Size: 10, Bottom: kontoauszugZeileMindestens - 2*kontoauszugTextHoehe}
		rueckgabeText := titelText

		// Wort und fette Schrift statt Farbe, weil die Schule schwarz-weiß druckt.
		rueckgabe, ueberfaellig := kontoauszugRueckgabe(buch, jetzt)
		if ueberfaellig {
			rueckgabeText.Style = fontstyle.Bold
			if buch.IstGeraet {
				ueberfaelligeGeraete++
			} else {
				ueberfaelligeBuecher++
			}
		}
		if !buch.Dauerleihe && buch.GesuchtSeit == nil {
			mitFrist++
		}
		zeilen = append(zeilen,
			row.New().Add(
				col.New(kontoauszugSpalteTitel).Add(marotoText(buch.Titel, titelText)),
				col.New(kontoauszugSpalteBarcode).Add(marotoText(buch.Barcode, barcodeText)),
				col.New(kontoauszugSpalteAusgeliehen).Add(marotoText(buch.Ausleihdatum.In(schulzeit.Zone()).Format(datumsformat), props.Text{Size: 10})),
				col.New(kontoauszugSpalteRueckgabe).Add(marotoText(rueckgabe, rueckgabeText)),
			),
		)
	}

	zeilen = append(zeilen, row.New(15).Add(col.New())) // Abstand

	if mitUnterschrift {
		zeilen = append(zeilen,
			row.New(15).Add(col.New()),
			row.New(8).Add(col.New().Add(
				marotoText("_________________________________________________________", props.Text{Size: 10}),
			)),
			row.New(8).Add(col.New().Add(
				marotoText("Freigabe zum Schulabgang: Datum und Unterschrift des Bibliotheksteams", props.Text{Size: 9, Style: fontstyle.Italic}),
			)),
		)
	} else if mitFrist > 0 {
		// Der Satz spricht von Fristen und Mahnungen; eine Dauerleihe hat keine Frist, und ein
		// gesuchtes Buch wird nicht gemahnt.
		zeilen = append(zeilen, row.New(10).Add(col.New().Add(
			marotoText(kontoauszugHinweis(ueberfaelligeBuecher, ueberfaelligeGeraete), props.Text{Size: 10, Style: fontstyle.Italic, Align: align.Center}),
		)))
	}

	return zeilen
}

// kontoauszugRueckgabe ist der Text der Spalte „Rückgabe“ und ob die Ausleihe überfällig ist. Eine
// Dauerleihe hat keine Frist; ein gesuchtes Buch heißt nicht überfällig, weil der Leser es nach
// eigener Angabe zurückgegeben hat.
func kontoauszugRueckgabe(buch KontoauszugBuch, jetzt time.Time) (text string, ueberfaellig bool) {
	frist := buch.Rueckgabedatum.In(schulzeit.Zone()).Format(datumsformat)
	if buch.Dauerleihe {
		frist = "ohne Frist"
	}
	switch {
	case buch.GesuchtSeit != nil:
		return frist + ", gesucht seit " + buch.GesuchtSeit.In(schulzeit.Zone()).Format(datumsformat), false
	case !buch.Dauerleihe && buch.Rueckgabedatum.Before(jetzt):
		return frist + " überfällig", true
	}
	return frist, false
}

// kontoauszugUeberschrift nennt den Leser und, wenn er eine hat, die Klasse.
func kontoauszugUeberschrift(leser KontoauszugSchueler) string {
	if leser.Klasse == "" {
		return fmt.Sprintf("Bibliotheks-Kontoauszug für %s %s", leser.Vorname, leser.Nachname)
	}
	return fmt.Sprintf("Bibliotheks-Kontoauszug für %s %s, Klasse %s", leser.Vorname, leser.Nachname, leser.Klasse)
}

// kontoauszugHinweis ist der Satz unter der Liste. Ist etwas überfällig, bittet er um die
// Rückgabe, statt vor Mahnungen zu warnen, die schon fällig sind. Bücher und Geräte nennt er
// getrennt: Ein Tablet ist kein Buch, und wer nur Bücher hat, liest denselben Satz wie bisher.
func kontoauszugHinweis(buecher, geraete int) string {
	switch {
	case buecher == 0 && geraete == 0:
		return "Bitte beachte die Rückgabefristen, um Mahnungen zu vermeiden."
	case buecher == 1 && geraete == 0:
		return "Ein Buch ist überfällig. Bitte gib es so bald wie möglich zurück."
	case buecher == 0 && geraete == 1:
		return "Ein Gerät ist überfällig. Bitte gib es so bald wie möglich zurück."
	}
	var teile []string
	if buecher > 0 {
		teile = append(teile, anzahlText(buecher, "Buch", "Bücher"))
	}
	if geraete > 0 {
		teile = append(teile, anzahlText(geraete, "Gerät", "Geräte"))
	}
	return strings.Join(teile, " und ") + " sind überfällig. Bitte gib sie so bald wie möglich zurück."
}
