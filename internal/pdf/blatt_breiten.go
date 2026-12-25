package pdf

import (
	"slices"
	"strings"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// spaltenMass ist, was eine Spalte für ihren Inhalt braucht, je mit dem Rand der Zelle.
type spaltenMass struct {
	// kopf ist die Breite des Spaltenkopfs.
	kopf float64
	// mindestens fasst jeden Wert, ohne dass etwas gekürzt oder ein Wort geteilt wird.
	mindestens float64
	// wunsch fasst jeden Wert in einer Zeile.
	wunsch float64
	// werte sind die Breiten der einzelnen Werte.
	werte []float64
}

// passeSpaltenAn verteilt breite nach dem Inhalt auf die Spalten: Jede bekommt Platz für ihren Kopf
// und ihr längstes Wort, eine einzeilige für ihren längsten Wert, und der Rest geht dorthin, wo er
// die meisten Umbrüche spart. Zurück kommt false, wenn breite dafür nicht reicht; dann werden Wörter
// geteilt und Werte gekürzt.
func (t tabelle) passeSpaltenAn(p *gofpdf.Fpdf, tr func(string) string, zeilen [][]tabellenZelle, breite float64) (tabelle, bool) {
	t.spalten = slices.Clone(t.spalten)
	masse := make([]spaltenMass, len(t.spalten))
	rest, wuensche := breite, 0.0
	for i, s := range t.spalten {
		masse[i] = s.messe(p, tr, i, zeilen)
		t.spalten[i].Breite = masse[i].mindestens
		rest -= masse[i].mindestens
		if s.Umbrechen {
			wuensche += masse[i].wunsch
		}
	}
	if rest < 0 {
		t.schrumpfeSpalten(masse, breite)
		return t, false
	}
	rest = t.verteileRest(masse, rest)
	for i, s := range t.spalten {
		switch {
		case wuensche == 0:
			t.spalten[i].Breite += rest / float64(len(t.spalten))
		case s.Umbrechen:
			t.spalten[i].Breite += rest * masse[i].wunsch / wuensche
		}
	}
	return t, true
}

// verteileRest gibt den Rest in Schritten von höchstens einem Millimeter der Spalte, in der er am
// meisten Umbrüche spart, und liefert, was übrig bleibt, wenn jeder Wert in einer Zeile steht.
func (t tabelle) verteileRest(masse []spaltenMass, rest float64) float64 {
	const schritt = 1.0
	// spart zählt die Zeilen, die eine um einen Schritt breitere Spalte weniger braucht. Bruchteile
	// zählen mit: Erst mehrere Schritte zusammen sparen eine ganze.
	spart := func(i int) (zeilen float64) {
		b := t.spalten[i].Breite
		if !t.spalten[i].Umbrechen || b >= masse[i].wunsch {
			return 0
		}
		for _, wert := range masse[i].werte {
			zeilen += max(1, wert/b) - max(1, wert/(b+schritt))
		}
		return zeilen
	}
	gewinn := make([]float64, len(t.spalten))
	for i := range t.spalten {
		gewinn[i] = spart(i)
	}
	for rest > 0 {
		beste := slices.Index(gewinn, slices.Max(gewinn))
		if gewinn[beste] <= 0 {
			return rest
		}
		zugabe := min(schritt, rest, masse[beste].wunsch-t.spalten[beste].Breite)
		t.spalten[beste].Breite += zugabe
		rest -= zugabe
		gewinn[beste] = spart(beste)
	}
	return 0
}

// schrumpfeSpalten verteilt eine Breite, die nicht für jedes Wort reicht. Jeder Kopf behält seinen
// Platz, danach kommen die einzeiligen Werte; geteilt werden zuerst Wörter in den Spalten, die
// umlaufen.
func (t tabelle) schrumpfeSpalten(masse []spaltenMass, breite float64) {
	const umlaufMindestens = 20.0
	einzeilig, umlaufend := 0.0, 0.0
	for i := range t.spalten {
		s := &t.spalten[i]
		s.Breite = masse[i].kopf
		if s.Umbrechen {
			s.Breite = min(max(masse[i].kopf, umlaufMindestens), masse[i].mindestens)
			umlaufend += masse[i].mindestens - s.Breite
		} else {
			einzeilig += masse[i].mindestens - s.Breite
		}
		breite -= s.Breite
	}
	anteilEinzeilig := min(1, max(0, breite)/max(einzeilig, 1e-6))
	anteilUmlaufend := max(0, breite-anteilEinzeilig*einzeilig) / max(umlaufend, 1e-6)
	for i := range t.spalten {
		s := &t.spalten[i]
		anteil := anteilEinzeilig
		if s.Umbrechen {
			anteil = min(1, anteilUmlaufend)
		}
		s.Breite += anteil * (masse[i].mindestens - s.Breite)
	}
}

// messe misst Kopf und Werte der Spalte i.
func (s tabellenSpalte) messe(p *gofpdf.Fpdf, tr func(string) string, i int, zeilen [][]tabellenZelle) spaltenMass {
	// Ohne den Hauch Luft kürzte die Rundung einen Wert, der genau passt.
	rand := 2*p.GetCellMargin() + 0.1
	p.SetFont(pdfzeichen.Schrift, "B", tabellenKopfSchrift)
	m := spaltenMass{kopf: p.GetStringWidth(tr(s.Kopf)) + rand, mindestens: 0, wunsch: 0, werte: make([]float64, 0, len(zeilen))}
	wort := 0.0
	for _, zeile := range zeilen {
		s.setzeSchrift(p, zeile[i])
		absaetze := []string{strings.ReplaceAll(zeile[i].Text, "\n", " ")}
		if s.Umbrechen {
			absaetze = strings.Split(zeile[i].Text, "\n")
		}
		for _, absatz := range absaetze {
			wert := p.GetStringWidth(tr(absatz)) + rand
			m.werte = append(m.werte, wert)
			m.wunsch = max(m.wunsch, wert)
			for _, w := range strings.Split(absatz, " ") {
				wort = max(wort, p.GetStringWidth(tr(w))+rand)
			}
		}
	}
	m.wunsch = max(m.wunsch, m.kopf)
	m.mindestens = m.wunsch
	if s.Umbrechen {
		m.mindestens = max(m.kopf, wort)
	}
	return m
}
