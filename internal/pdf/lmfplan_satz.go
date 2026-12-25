package pdf

import (
	"github.com/phpdave11/gofpdf"
)

// Der Plan hängt im Lehrerzimmer und geht an die Schulleitung; alles steht auf einem Blatt, denn ein
// zweites kostet Termine, weil niemand es sucht. Reicht der Platz nicht, rücken erst die Zeilen
// zusammen, dann wird die Schrift kleiner, dann stehen zwei Tabellen nebeneinander: Der erste Satz,
// der passt, gewinnt.

// lmfSatz ist eine Art, den Plan auf das Blatt zu setzen.
type lmfSatz struct {
	spalten int     // Tabellen nebeneinander
	zeile   float64 // Höhe einer Zeile
	faktor  float64 // Verkleinerung
}

const (
	// lmfSchritt ist die Stufe, in der der Plan kleiner wird.
	lmfSchritt = 0.02
	// lmfSteg steht zwischen zwei Tabellen nebeneinander, lmfAbstand zwischen zweien untereinander.
	lmfSteg    = 6.0
	lmfAbstand = 6.0
)

// lmfSaetze sind alle Sätze in der Reihenfolge, in der sie probiert werden. Eine Tabelle schrumpft
// höchstens auf drei Viertel, darunter liest sie niemand mehr; zwei in größerer Schrift sind besser.
func lmfSaetze() []lmfSatz {
	var saetze []lmfSatz
	for _, art := range []struct {
		spalten   int
		minFaktor float64
	}{{1, 0.75}, {2, 0.15}} {
		for zeile := tabellenZeile; zeile > tabellenLinie; zeile -= 0.2 {
			saetze = append(saetze, lmfSatz{art.spalten, zeile, 1})
		}
		for faktor := 1.0; faktor > art.minFaktor; faktor -= lmfSchritt {
			saetze = append(saetze, lmfSatz{art.spalten, tabellenLinie, faktor})
		}
	}
	return saetze
}

// lmfBau setzt den Plan in einem Satz. Gerechnet und gezeichnet wird in voller Größe auf einer
// Fläche, die um die Verkleinerung größer ist als der Platz auf dem Blatt.
type lmfBau struct {
	p          *gofpdf.Fpdf
	tr         func(string) string
	satz       lmfSatz
	abschnitte []LMFPlanAbschnitt
	termine    [][]lmfBlock // je Abschnitt
	tabelle    tabelle
	breite     float64 // einer Tabelle
	hinweis    float64 // Höhe des Satzes unter der Überschrift
}

// lmfBlock ist ein Stück des Plans, das ungeteilt bleibt: ein Termin oder, ohne Zellen, der Kopf
// seines Abschnitts.
type lmfBlock struct {
	abschnitt   int
	zellen      []tabellenZelle
	linien      [][]string
	fortsetzung bool
	abstand     float64
	hoehe       float64
}

// waehleLMFSatz sucht den ersten Satz, mit dem der Plan von der Schreibstelle bis zur Fußzeile passt.
func waehleLMFSatz(p *gofpdf.Fpdf, tr func(string) string, abschnitte []LMFPlanAbschnitt) (lmfBau, [][]lmfBlock, bool) {
	for _, satz := range lmfSaetze() {
		bau, ok := newLMFBau(p, tr, abschnitte, satz)
		if !ok {
			continue
		}
		platz := (tabellenEnde - p.GetY()) / satz.faktor
		// Die kleinste Höhe, die reicht: So sind zwei Tabellen gleich lang statt eine voll und eine
		// halb leer.
		hoehe := platz
		if satz.spalten > 1 {
			hoehe = bau.hoehe() / float64(satz.spalten)
		}
		for ; hoehe <= platz; hoehe += satz.zeile {
			if spalten, passt := bau.verteile(hoehe); passt {
				return bau, spalten, true
			}
		}
	}
	return lmfBau{}, nil, false
}

// newLMFBau misst den Plan für einen Satz. Zurück kommt false, wenn ein Wort breiter ist als seine
// Spalte.
func newLMFBau(p *gofpdf.Fpdf, tr func(string) string, abschnitte []LMFPlanAbschnitt, satz lmfSatz) (lmfBau, bool) {
	// Verkleinert schließt der Text links und rechts mit dem des Kopfs ab; der Rand der Zellen steht
	// außerhalb.
	rand := 2 * p.GetCellMargin()
	breite := (blattBreite-rand)/satz.faktor + rand
	bau := lmfBau{p: p, tr: tr, satz: satz, abschnitte: abschnitte, termine: make([][]lmfBlock, len(abschnitte)),
		breite: (breite - float64(satz.spalten-1)*lmfSteg) / float64(satz.spalten)}
	var zellen [][]tabellenZelle
	for i, a := range abschnitte {
		for _, z := range a.Zeilen {
			termin := lmfBlock{abschnitt: i, zellen: lmfZellen(z, satz.spalten > 1)}
			bau.termine[i] = append(bau.termine[i], termin)
			zellen = append(zellen, termin.zellen)
		}
		// Eine Höhe für alle Abschnitte: Sonst begänne nebeneinander die eine Tabelle höher, nur weil
		// ihr Satz kürzer ist.
		linien := len(nebentextLinien(p, tr, a.Untertitel, bau.breite))
		bau.hinweis = max(bau.hinweis, float64(linien)*nebentextLinie+1.5)
	}
	t := lmfTabelle(satz.spalten > 1)
	t.zeile = satz.zeile
	var ok bool
	if bau.tabelle, ok = t.passeSpaltenAn(p, tr, zellen, bau.breite); !ok {
		return lmfBau{}, false
	}
	for _, termine := range bau.termine {
		for j := range termine {
			termin, hoechste := &termine[j], 1
			termin.linien = bau.tabelle.linien(p, tr, termin.zellen)
			for _, linien := range termin.linien {
				hoechste = max(hoechste, len(linien))
			}
			termin.hoehe = bau.tabelle.zeilenhoehe(hoechste)
		}
	}
	return bau, true
}

func (b lmfBau) kopf(abschnitt int, fortsetzung bool) lmfBlock {
	hoehe := abschnittKopfHoehe + tabellenKopf
	if !fortsetzung {
		hoehe += b.hinweis
	}
	return lmfBlock{abschnitt: abschnitt, fortsetzung: fortsetzung, hoehe: hoehe}
}

// hoehe ist die Höhe des ganzen Plans untereinander.
func (b lmfBau) hoehe() float64 {
	hoehe := 0.0
	for i, termine := range b.termine {
		if len(termine) > 0 {
			hoehe += b.kopf(i, false).hoehe
		}
		for _, termin := range termine {
			hoehe += termin.hoehe
		}
	}
	return hoehe
}

// lmfFuellung ist der Stand beim Verteilen auf die Tabellen, die alle bis platz reichen.
type lmfFuellung struct {
	spalten     [][]lmfBlock
	platz, frei float64
}

func (f *lmfFuellung) beginneSpalte() {
	f.spalten, f.frei = append(f.spalten, nil), f.platz
}

func (f *lmfFuellung) setze(bloecke ...lmfBlock) {
	letzte := len(f.spalten) - 1
	f.spalten[letzte] = append(f.spalten[letzte], bloecke...)
	for _, block := range bloecke {
		f.frei -= block.abstand + block.hoehe
	}
}

// verteile füllt die Tabellen der Reihe nach bis zur angegebenen Höhe. Ein Abschnitt, der mitten in
// seinen Terminen umbricht, geht nebenan mit seinem Kopf weiter. Zurück kommt false, wenn nicht alles
// Platz hat.
func (b lmfBau) verteile(platz float64) ([][]lmfBlock, bool) {
	f := lmfFuellung{platz: platz}
	f.beginneSpalte()
	for i, termine := range b.termine {
		if len(termine) == 0 {
			continue
		}
		kopf := b.kopf(i, false)
		if f.frei < f.platz {
			kopf.abstand = lmfAbstand
		}
		// Der Kopf steht nie ohne seinen ersten Termin.
		if kopf.abstand+kopf.hoehe+termine[0].hoehe > f.frei {
			f.beginneSpalte()
			kopf.abstand = 0
		}
		f.setze(kopf, termine[0])
		for _, termin := range termine[1:] {
			if termin.hoehe > f.frei {
				f.beginneSpalte()
				f.setze(b.kopf(i, true))
			}
			f.setze(termin)
		}
	}
	return f.spalten, len(f.spalten) <= b.satz.spalten && f.frei >= 0
}

// zeichne setzt die Tabellen nebeneinander ab der Schreibstelle.
func (b lmfBau) zeichne(spalten [][]lmfBlock) {
	oben := b.p.GetY()
	seite, _ := b.p.GetPageSize()
	b.p.SetAutoPageBreak(false, 0)
	b.p.TransformBegin()
	b.p.TransformScaleXY(b.satz.faktor*100, blattRandLinks+b.p.GetCellMargin(), oben)
	for i, bloecke := range spalten {
		x := blattRandLinks + float64(i)*(b.breite+lmfSteg)
		b.p.SetLeftMargin(x)
		// Auf der größeren Fläche liegt der rechte Rand jenseits des Blatts; SetMargins nähme keinen
		// negativen.
		b.p.SetRightMargin(seite - x - b.breite)
		b.p.SetXY(x, oben)
		for _, block := range bloecke {
			b.p.Ln(block.abstand)
			b.zeichneBlock(block)
		}
	}
	b.p.TransformEnd()
	b.p.SetMargins(blattRandLinks, blattRandOben, blattRandRechts)
	b.p.SetAutoPageBreak(true, blattRandUnten)
}

func (b lmfBau) zeichneBlock(block lmfBlock) {
	if block.zellen != nil {
		b.tabelle.zeichneStueck(b.p, b.tr, block.zellen, block.linien, block.hoehe)
		return
	}
	a := b.abschnitte[block.abschnitt]
	if block.fortsetzung {
		setzeAbschnittKopf(b.p, b.tr, a.Titel+", Fortsetzung")
	} else {
		setzeAbschnittKopf(b.p, b.tr, a.Titel)
		y := b.p.GetY()
		zeichneNebentext(b.p, b.tr, a.Untertitel)
		b.p.SetY(y + b.hinweis)
	}
	b.tabelle.zeichneKoepfe(b.p, b.tr)
}
