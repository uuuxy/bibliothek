package pdf

// Die zwei Übersichten der Jahresansicht eines Bestellberichts: nach Monat und nach Lieferant.

import (
	"fmt"
	"slices"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/ordnung"
	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"

	"github.com/phpdave11/gofpdf"
)

var berichtMonatsnamen = [...]string{"Januar", "Februar", "März", "April", "Mai", "Juni",
	"Juli", "August", "September", "Oktober", "November", "Dezember"}

type berichtMonthStat struct {
	count, exemplare int
	betrag           betrag.Cent
}

type lieferantenSumme struct {
	count     int
	exemplare int
	betrag    betrag.Cent
}

// zeichneBerichtSummenzeile setzt die Gesamtzeile einer Übersicht: fett, über ihr eine kräftigere
// Linie als zwischen den Zeilen.
func zeichneBerichtSummenzeile(p *gofpdf.Fpdf, tr func(string) string, spalten []tabellenSpalte, werte []string) {
	zeichneTrennlinie(p, farbeOutline, 0.3, p.GetY())
	p.SetFont(pdfzeichen.Schrift, "B", 8.5)
	setzeTinte(p, farbeOnSurface)
	for i, s := range spalten {
		ln := 0
		if i == len(spalten)-1 {
			ln = 1
		}
		p.CellFormat(s.Breite, 7, tr(werte[i]), "", ln, s.ausrichtung(), false, 0, "")
	}
}

// zeichneBerichtMonate setzt die Tabelle „Übersicht nach Monat". Ohne Preise entfällt die
// Betragsspalte, und die übrigen Spalten füllen dieselbe Breite.
func zeichneBerichtMonate(p *gofpdf.Fpdf, tr func(string) string, bestellungen []BestellberichtBestellung, gesamtExemplare int, gesamtBetrag betrag.Cent, mitPreisen bool) {
	jeMonat := map[time.Month]*berichtMonthStat{}
	for _, o := range bestellungen {
		// Der Monat der Schule: Eine Bestellung aus der ersten Stunde eines Monats zählt zu ihm.
		m := o.Bestelldatum.In(schulzeit.Zone()).Month()
		if jeMonat[m] == nil {
			jeMonat[m] = &berichtMonthStat{}
		}
		jeMonat[m].count++
		jeMonat[m].exemplare += o.AnzahlExemplare
		jeMonat[m].betrag += o.Gesamtbetrag
	}
	zeichneBerichtAbschnitt(p, tr, "Übersicht nach Monat")
	spalten := []tabellenSpalte{{Breite: 69, Kopf: "Monat"}, {Breite: 30, Kopf: "Bestellungen", Rechts: true}, {Breite: 30, Kopf: "Exemplare", Rechts: true}, {Breite: 40, Kopf: "Betrag", Rechts: true}}
	if !mitPreisen {
		spalten = []tabellenSpalte{{Breite: 89, Kopf: "Monat"}, {Breite: 40, Kopf: "Bestellungen", Rechts: true}, {Breite: 40, Kopf: "Exemplare", Rechts: true}}
	}
	t := tabelle{spalten: spalten}
	t.beginne(p, tr)
	for m := time.January; m <= time.December; m++ {
		if werte, ok := jeMonat[m]; ok {
			zeile := []string{berichtMonatsnamen[m-1], fmt.Sprintf("%d", werte.count), fmt.Sprintf("%d", werte.exemplare)}
			if mitPreisen {
				zeile = append(zeile, werte.betrag.Euro())
			}
			t.zeichneZeile(p, tr, textZellen(zeile...)...)
		}
	}
	gesamt := []string{"Gesamt", fmt.Sprintf("%d", len(bestellungen)), fmt.Sprintf("%d", gesamtExemplare)}
	if mitPreisen {
		gesamt = append(gesamt, gesamtBetrag.Euro())
	}
	zeichneBerichtSummenzeile(p, tr, spalten, gesamt)
	p.Ln(10)
}

// zeichneBerichtLieferanten setzt die Aufteilung nach Lieferant. Ohne Preise heißt sie
// nicht „Ausgaben", und statt des Betrags stehen die Exemplare: Wie viel die Schule wo
// bezogen hat, bleibt auch ohne Geld eine Auskunft.
func zeichneBerichtLieferanten(p *gofpdf.Fpdf, tr func(string) string, bestellungen []BestellberichtBestellung, mitPreisen bool) {
	jeLieferant := map[string]*lieferantenSumme{}
	for _, o := range bestellungen {
		if jeLieferant[o.LieferantName] == nil {
			jeLieferant[o.LieferantName] = &lieferantenSumme{}
		}
		jeLieferant[o.LieferantName].count++
		jeLieferant[o.LieferantName].exemplare += o.AnzahlExemplare
		jeLieferant[o.LieferantName].betrag += o.Gesamtbetrag
	}
	ueberschrift, letzte := "Ausgaben nach Lieferant", "Betrag"
	if !mitPreisen {
		ueberschrift, letzte = "Bestellungen nach Lieferant", "Exemplare"
	}
	zeichneBerichtAbschnitt(p, tr, ueberschrift)
	t := tabelle{spalten: []tabellenSpalte{{Breite: 99, Kopf: "Lieferant", Umbrechen: true}, {Breite: 30, Kopf: "Bestellungen", Rechts: true}, {Breite: 40, Kopf: letzte, Rechts: true}}}
	t.beginne(p, tr)
	// Eine Map hat keine Reihenfolge: Ohne die sortierten Namen stünden die Lieferanten bei
	// jedem Druck anders untereinander. Geordnet wie ein deutsches Register (ordnung.Sortiere);
	// slices.Sort legt vorher fest, wie zwei Namen mit demselben Schlüssel stehen.
	namen := make([]string, 0, len(jeLieferant))
	for name := range jeLieferant {
		namen = append(namen, name)
	}
	slices.Sort(namen)
	ordnung.Sortiere(namen, func(name string) string { return name })
	for _, name := range namen {
		werte := jeLieferant[name]
		wert := werte.betrag.Euro()
		if !mitPreisen {
			wert = fmt.Sprintf("%d", werte.exemplare)
		}
		t.zeichneZeile(p, tr, textZellen(name, fmt.Sprintf("%d", werte.count), wert)...)
	}
	p.Ln(10)
}
