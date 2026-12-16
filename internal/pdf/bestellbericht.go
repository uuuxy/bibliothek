package pdf

import (
	"bytes"
	"fmt"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"

	"github.com/phpdave11/gofpdf"
)

// Bestellbericht ist die Eingabe des Berichts über die Bestellungen eines Zeitraums. Der
// Erzeuger druckt die Blöcke seiner Eingabe in ihrer Folge; welche Töpfe es gibt, wie sie
// heißen und welche Bestellung in welchen gehört, weiß die Tür.
type Bestellbericht struct {
	Titel string
	Von   time.Time
	Bis   time.Time
	// Jahresansicht stellt den Bestellungen die Übersichten nach Monat und nach Lieferant voran.
	Jahresansicht bool
	// MitPreisen entscheidet, ob das Blatt Beträge ausweist oder Mengen. Ohne gepflegte Preise
	// summierte ein Betragsbericht Nullen und läse sich wie ein Nachweis über Ausgaben von null.
	MitPreisen bool
	// Toepfe sind die Blöcke der Bestellungen, je Topf einer mit eigener Summe. Für die
	// Abrechnung zählt der Anteil eines Topfs, nicht die Summe einer gemischten Liste.
	Toepfe []BestellberichtTopf
}

// BestellberichtTopf ist ein Block des Berichts: die Bestellungen eines Topfs unter seiner
// Beschriftung.
type BestellberichtTopf struct {
	Beschriftung string
	Bestellungen []BestellberichtBestellung
}

// BestellberichtBestellung ist eine Bestellung mit ihren Positionen.
type BestellberichtBestellung struct {
	LieferantName   string
	Kundennummer    string
	Bestelldatum    time.Time
	Gesamtbetrag    betrag.Cent
	AnzahlExemplare int
	// Nachlass ist der Satz der Bestellung in Prozent, nil bei einer Bestellung von vor dem
	// Nachlass. Mit ihm rechnet jede Zeile ihren Betrag, wie die Summe der Bestellung entstand.
	Nachlass   *int
	Positionen []BestellberichtPosition
}

// BestellberichtPosition ist ein bestellter Titel mit Menge und Einzelpreis.
type BestellberichtPosition struct {
	TitelName   string
	ISBN        string
	Menge       int
	Einzelpreis betrag.Cent
}

func (b Bestellbericht) bestellungen() []BestellberichtBestellung {
	var alle []BestellberichtBestellung
	for _, topf := range b.Toepfe {
		alle = append(alle, topf.Bestellungen...)
	}
	return alle
}

// Satzspiegel des Berichts: 20 mm Rand links und rechts.
const (
	berichtLinks  = 20.0
	berichtBreite = 170.0
)

// zeichneBerichtAbschnitt setzt die Überschrift eines Abschnitts.
func zeichneBerichtAbschnitt(p *gofpdf.Fpdf, tr func(string) string, text string) {
	p.SetFont(pdfzeichen.Schrift, "B", 12.5)
	setzeTinte(p, farbeOnSurface)
	p.CellFormat(berichtBreite, 8, tr(text), "", 1, "L", false, 0, "")
	p.Ln(2)
}

// berichtSpalten sind die Spaltenbreiten der Positionstabelle. Mit Preisen folgen Einzelpreis,
// Nachlass und Betrag; ohne verteilen sich Titel, ISBN und Menge auf dieselben 170 mm.
type berichtSpalten struct {
	Titel, ISBN, Menge float64
}

func spaltenFuerBericht(mitPreisen bool) berichtSpalten {
	if mitPreisen {
		return berichtSpalten{Titel: 66, ISBN: 32, Menge: 14}
	}
	// Breitere Titelspalte trägt mehr Text.
	return berichtSpalten{Titel: 103, ISBN: 43, Menge: 24}
}

func (s berichtSpalten) tabelle(mitPreisen bool) []tabellenSpalte {
	spalten := []tabellenSpalte{{Breite: s.Titel, Kopf: "Titel"}, {Breite: s.ISBN, Kopf: "ISBN"}, {Breite: s.Menge, Kopf: "Menge", Rechts: true}}
	if mitPreisen {
		spalten = append(spalten,
			tabellenSpalte{Breite: 20, Kopf: "Einzelpreis", Rechts: true},
			tabellenSpalte{Breite: 16, Kopf: "Nachlass", Rechts: true},
			tabellenSpalte{Breite: 22, Kopf: "Betrag", Rechts: true})
	}
	return spalten
}

// berichtRahmen bündelt, was für den ganzen Bericht gilt; als einzelne Argumente reichte
// jeder Helfer dieselbe Liste weiter.
type berichtRahmen struct {
	Von, Bis        time.Time
	Bestellungen    int
	GesamtBetrag    betrag.Cent
	GesamtExemplare int
	MitPreisen      bool
}

// zeichneBerichtBestellKopf setzt den Kopf einer Bestellung auf einem hellen Band: Lieferant,
// Kundennummer, rechts der Kalendertag der Schule, an dem bestellt wurde.
func zeichneBerichtBestellKopf(p *gofpdf.Fpdf, tr func(string) string, o BestellberichtBestellung) {
	y := p.GetY()
	setzeFuellung(p, farbeSurfaceContainerLow)
	p.RoundedRect(berichtLinks, y, berichtBreite, 8, 1.6, "1234", "F")
	p.SetFont(pdfzeichen.Schrift, "B", 9)
	setzeTinte(p, farbeOnSurface)
	name := pdfzeichen.KuerzeAufZelle(p, tr, o.LieferantName, 100)
	breite := p.GetStringWidth(tr(name)) + 2*p.GetCellMargin()
	p.CellFormat(breite, 8, tr(name), "", 0, "L", false, 0, "")
	p.SetFont(pdfzeichen.Schrift, "", 8.5)
	setzeTinte(p, farbeOnSurfaceVariant)
	// Ohne Kundennummer endet die Zeile beim Lieferanten, wie die Bestellung auf dem Bildschirm.
	if o.Kundennummer != "" {
		p.CellFormat(60, 8, tr("Kd.-Nr. "+o.Kundennummer), "", 0, "L", false, 0, "")
	}
	p.SetX(berichtLinks)
	p.CellFormat(berichtBreite, 8, tr("bestellt am "+o.Bestelldatum.In(schulzeit.Zone()).Format(datumsformat)), "", 1, "R", false, 0, "")
	setzeTinte(p, farbeOnSurface)
	p.Ln(0.5)
}

// zeichneBerichtPositionen setzt die Titelzeilen einer Bestellung; bricht die Seite, steht der
// Kopf der Tabelle oben noch einmal. Der Betrag einer Zeile ist der nach dem Nachlass der
// Bestellung, je Zeile gerundet wie ihre Summe: Die Spalte geht in der Summe auf.
func zeichneBerichtPositionen(p *gofpdf.Fpdf, tr func(string) string, o BestellberichtBestellung, s berichtSpalten, mitPreisen bool) {
	satz, nachlass := 0, "–"
	if o.Nachlass != nil {
		satz, nachlass = *o.Nachlass, fmt.Sprintf("%d %%", *o.Nachlass)
	}
	spalten := s.tabelle(mitPreisen)
	zeichneTabellenKopf(p, tr, spalten)
	for _, pos := range o.Positionen {
		if p.GetY() > berichtUmbruchAbY {
			p.AddPage()
			zeichneTabellenKopf(p, tr, spalten)
		}
		isbn := pos.ISBN
		if isbn == "" {
			isbn = "–"
		}
		p.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
		// Gekürzt wird auf die gedruckte Breite der Zelle; gofpdf druckt Überlanges über die ISBN.
		werte := []string{pdfzeichen.KuerzeAufZelle(p, tr, pos.TitelName, s.Titel), isbn, fmt.Sprintf("%d", pos.Menge)}
		if mitPreisen {
			werte = append(werte, pos.Einzelpreis.Euro(), nachlass, pos.Einzelpreis.ZeileNachNachlass(pos.Menge, satz).Euro())
		}
		zeichneTabellenZeile(p, tr, spalten, werte)
	}
}

// zeichneBerichtBestellSumme setzt die Abschlusszeile einer Bestellung: rechts die Summe, fett.
func zeichneBerichtBestellSumme(p *gofpdf.Fpdf, tr func(string) string, o BestellberichtBestellung, mitPreisen bool) {
	p.SetFont(pdfzeichen.Schrift, "", 8)
	setzeTinte(p, farbeOnSurfaceVariant)
	text := "Summe: " + exemplarText(o.AnzahlExemplare)
	if mitPreisen {
		p.CellFormat(berichtBreite-22, 7, tr(text), "", 0, "R", false, 0, "")
		p.SetFont(pdfzeichen.Schrift, "B", 9)
		setzeTinte(p, farbeOnSurface)
		p.CellFormat(22, 7, tr(o.Gesamtbetrag.Euro()), "", 1, "R", false, 0, "")
	} else {
		p.CellFormat(berichtBreite, 7, tr(text), "", 1, "R", false, 0, "")
	}
	setzeTinte(p, farbeOnSurface)
	p.Ln(5)
}

// zeichneBerichtGesamtsumme setzt die Schlusszeile über alle Bestellungen des Zeitraums, auf
// der Fläche der Hauptfarbe wie die Kachel mit dem Gesamtbetrag oben.
func zeichneBerichtGesamtsumme(p *gofpdf.Fpdf, tr func(string) string, r berichtRahmen) {
	zeitraum := fmt.Sprintf("%s–%s", r.Von.Format(datumsformat), r.Bis.Format(datumsformat))
	if r.MitPreisen {
		zeichneGesamtband(p, tr, "Gesamtbetrag "+zeitraum, r.GesamtBetrag.Euro())
		return
	}
	zeichneGesamtband(p, tr, "Gesamt "+zeitraum, exemplarText(r.GesamtExemplare))
}

// zeichneBerichtDetailliste setzt je Topf einen Block mit seinen Bestellungen und seiner Summe,
// darunter die Summe über alle. Die vier Abschnitte einer Bestellung sind eigene Funktionen
// und keine Closures: Eine Closure zählt bei der Komplexität als weitere Ebene.
func zeichneBerichtDetailliste(p *gofpdf.Fpdf, tr func(string) string, toepfe []BestellberichtTopf, r berichtRahmen) {
	if r.Bestellungen == 0 {
		p.SetFont(pdfzeichen.Schrift, "", 10)
		setzeTinte(p, farbeOnSurfaceVariant)
		p.CellFormat(berichtBreite, 8, tr("Keine Bestellungen im gewählten Zeitraum."), "", 1, "L", false, 0, "")
		setzeTinte(p, farbeOnSurface)
		return
	}
	// Die Überschrift bleibt mit dem ersten Topf und seiner ersten Bestellung zusammen.
	if p.GetY() > berichtUmbruchAbY-50 {
		p.AddPage()
	}
	zeichneBerichtAbschnitt(p, tr, "Bestellungen im Detail")

	spalten := spaltenFuerBericht(r.MitPreisen)
	for _, topf := range toepfe {
		// Ein Topf ohne Bestellung bekommt weder Überschrift noch Summe.
		if len(topf.Bestellungen) == 0 {
			continue
		}
		zeichneAbschnittKopf(p, tr, topf.Beschriftung)
		for _, o := range topf.Bestellungen {
			// Kopf, Spaltenköpfe und zwei Zeilen einer Bestellung stehen auf derselben Seite.
			if p.GetY() > berichtUmbruchAbY-32 {
				p.AddPage()
			}
			zeichneBerichtBestellKopf(p, tr, o)
			zeichneBerichtPositionen(p, tr, o, spalten, r.MitPreisen)
			zeichneBerichtBestellSumme(p, tr, o, r.MitPreisen)
		}
		zeichneBerichtTopfSumme(p, tr, topf, r.MitPreisen)
	}

	zeichneBerichtGesamtsumme(p, tr, r)
}

// berichtSumme liefert Betrag und Exemplarzahl einer Gruppe.
func berichtSumme(bestellungen []BestellberichtBestellung) (summe betrag.Cent, exemplare int) {
	for _, o := range bestellungen {
		summe += o.Gesamtbetrag
		exemplare += o.AnzahlExemplare
	}
	return summe, exemplare
}

// zeichneBerichtTopfSumme setzt die Abschlusszeile eines Topf-Blocks, die Zahl, die in die
// Abrechnung dieses Topfs geht: links Topf und Mengen, rechts der Betrag.
func zeichneBerichtTopfSumme(p *gofpdf.Fpdf, tr func(string) string, topf BestellberichtTopf, mitPreisen bool) {
	summe, exemplare := berichtSumme(topf.Bestellungen)
	mengen := anzahlText(len(topf.Bestellungen), "Bestellung", "Bestellungen") + ", " + exemplarText(exemplare)
	wert := ""
	if mitPreisen {
		wert = summe.Euro()
	}
	zeichneSummenband(p, tr, "Summe "+topf.Beschriftung, mengen, wert)
}

// zeichneBerichtKennzahlen setzt die Kacheln unter dem Titel: Bestellungen, Exemplare und, mit
// Preisen, der Gesamtbetrag als größte Zahl auf der Fläche der Hauptfarbe.
func zeichneBerichtKennzahlen(p *gofpdf.Fpdf, tr func(string) string, bestellungen, exemplare int, summe betrag.Cent, mitPreisen bool) {
	type kachel struct {
		beschriftung, wert string
		haupt              bool
	}
	kacheln := []kachel{{"Bestellungen", fmt.Sprintf("%d", bestellungen), false}, {"Exemplare", fmt.Sprintf("%d", exemplare), false}}
	if mitPreisen {
		kacheln = append(kacheln, kachel{"Gesamtbetrag", summe.Euro(), true})
	}
	const abstand, hoehe = 4.0, 21.0
	breite := (berichtBreite - abstand*float64(len(kacheln)-1)) / float64(len(kacheln))
	y := p.GetY()
	for i, k := range kacheln {
		x := berichtLinks + float64(i)*(breite+abstand)
		beschriftung, wert, groesse := farbeOnSurfaceVariant, farbeOnSurface, 16.0
		setzeFuellung(p, farbeSurfaceContainerLow)
		if k.haupt {
			setzeFuellung(p, farbePrimaryContainer)
			beschriftung, wert, groesse = farbeOnPrimaryContainer, farbeOnPrimaryContainer, 18.0
		}
		p.RoundedRect(x, y, breite, hoehe, 2.5, "1234", "F")
		p.SetXY(x+2, y+3)
		p.SetFont(pdfzeichen.Schrift, "", 8.5)
		setzeTinte(p, beschriftung)
		p.CellFormat(breite-4, 5, tr(k.beschriftung), "", 0, "L", false, 0, "")
		p.SetXY(x+2, y+9.5)
		p.SetFont(pdfzeichen.Schrift, "B", groesse)
		setzeTinte(p, wert)
		p.CellFormat(breite-4, 8, tr(k.wert), "", 0, "L", false, 0, "")
	}
	setzeTinte(p, farbeOnSurface)
	p.SetXY(berichtLinks, y+hoehe)
	p.Ln(10)
}

// ErzeugeBestellbericht setzt den Bericht: Kopf der Schule, Zeitraum, Kennzahlen, in der
// Jahresansicht die zwei Übersichten, dann die Bestellungen je Topf. Jede Seite trägt unten
// Titel, Zeitraum und Seitenzahl.
func ErzeugeBestellbericht(b Bestellbericht, schule SchuleInfo) ([]byte, error) {
	p := pdfzeichen.NewDokument()
	p.SetMargins(berichtLinks, 18, berichtLinks)
	p.SetAutoPageBreak(true, 20)
	p.SetCellMargin(berichtZellRand)
	tr := pdfzeichen.Ersetze
	zeitraum := fmt.Sprintf("%s–%s", b.Von.Format(datumsformat), b.Bis.Format(datumsformat))
	setzeBlattFuss(p, tr, b.Titel+" · "+zeitraum)
	p.AddPage()
	zeichneBlattKopf(p, tr, schule, b.Titel, fmt.Sprintf("Zeitraum: %s bis %s", b.Von.Format(datumsformat), b.Bis.Format(datumsformat)))

	bestellungen := b.bestellungen()
	var gesamtBetrag betrag.Cent
	var gesamtExemplare int
	for _, o := range bestellungen {
		gesamtBetrag += o.Gesamtbetrag
		gesamtExemplare += o.AnzahlExemplare
	}
	zeichneBerichtKennzahlen(p, tr, len(bestellungen), gesamtExemplare, gesamtBetrag, b.MitPreisen)

	// Im Jahresbericht steht die Übersicht allein auf der ersten Seite, die Bestellungen folgen.
	if b.Jahresansicht {
		zeichneBerichtMonate(p, tr, bestellungen, gesamtExemplare, gesamtBetrag, b.MitPreisen)
		zeichneBerichtLieferanten(p, tr, bestellungen, b.MitPreisen)
		if len(bestellungen) > 0 {
			p.AddPage()
		}
	}

	zeichneBerichtDetailliste(p, tr, b.Toepfe, berichtRahmen{
		Von: b.Von, Bis: b.Bis, Bestellungen: len(bestellungen),
		GesamtBetrag: gesamtBetrag, GesamtExemplare: gesamtExemplare,
		MitPreisen: b.MitPreisen,
	})

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
