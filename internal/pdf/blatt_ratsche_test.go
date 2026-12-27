package pdf

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/pdfzeichen"
)

// Alle Blätter sehen aus wie eines: derselbe Kopf an derselben Stelle, dieselben Schriften und
// Farben, dieselbe Fußzeile. Wer einen Erzeuger anlegt, trägt ihn in blattErzeuger ein; Aufkleber
// stehen mit ihrem Grund in ohneBlatt.

// ohneBlatt sind Erzeuger, die kein Blatt drucken: Lage und Maß gibt der Bogen des Herstellers vor.
var ohneBlatt = map[string]bool{
	"ErzeugeBuchEtiketten": true, "ErzeugeBuchEtikettenMitSignatur": true, "ErzeugeLernmittelEtiketten": true,
	"ErzeugeSchuelerEtiketten": true, "ErzeugeSignaturEtiketten": true,
}

func TestBlaetter_JederErzeugerStehtInDerPruefung(t *testing.T) {
	dateien, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	gefunden := map[string]bool{}
	for _, datei := range dateien {
		if strings.HasSuffix(datei, "_test.go") {
			continue
		}
		baum, err := parser.ParseFile(token.NewFileSet(), datei, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range baum.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok || f.Recv != nil || !f.Name.IsExported() {
				continue
			}
			if name := f.Name.Name; strings.HasPrefix(name, "Erzeuge") || strings.HasPrefix(name, "New") {
				gefunden[name] = true
				if blattErzeuger[name] == nil && !ohneBlatt[name] {
					t.Errorf("%s: %s druckt ein Blatt, das keine Prüfung kennt; es fehlt in blattErzeuger", datei, name)
				}
			}
		}
		// Ein eigenes Dokument brächte eigene Ränder mit.
		if datei == "blatt.go" || strings.HasPrefix(datei, "etikett_") {
			continue
		}
		ast.Inspect(baum, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok && s.Sel.Name == "NewDokument" {
				t.Errorf("%s beginnt ein eigenes Dokument statt newBlatt", datei)
			}
			return true
		})
	}
	for name := range blattErzeuger {
		if !gefunden[name] {
			t.Errorf("blattErzeuger nennt %s, das Paket hat keinen solchen Erzeuger", name)
		}
	}
	for name := range ohneBlatt {
		if !gefunden[name] {
			t.Errorf("ohneBlatt nennt %s, das Paket hat keinen solchen Erzeuger", name)
		}
	}
}

// zahlenOhnePunkt sind die Stellen je Datei, an denen eine Zahl keine Anzahl ist und keinen Punkt trägt.
var zahlenOhnePunkt = map[string]int{
	"../auskunft/blatt.go":                    1, // Abgangsjahr
	"../auskunft/blatt_protokoll.go":          1, // Rückfall für einen Wert, der sich nicht als JSON schreiben lässt
	"../auskunft/pflichtangaben.go":           6, // Fristen in Tagen und Wochen
	"../auskunft/pflichtangaben_kollegium.go": 2, // Fristen in Tagen und Monaten
	"blatt.go":          2, // Seite x von y
	"bestellbericht.go": 1, // Nachlass in Prozent
	"lmfplan.go":        1, // Schulstunde
	"schulbuecher.go":   4, // Jahrgang, allein und als von und bis, Erscheinungsjahr
}

// Eine Anzahl steht auf dem Papier wie am Bildschirm, mit Punkt ab tausend: betrag.Ganzzahl. Die
// Auskunft setzt ihre Blätter in einem eigenen Paket.
func TestBlaetter_AnzahlMitPunkt(t *testing.T) {
	dateien, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	auskunft, err := filepath.Glob("../auskunft/*.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(auskunft) < 5 {
		t.Fatalf("nur %d Dateien der Auskunft gefunden", len(auskunft))
	}
	dateien = append(dateien, auskunft...)
	roheZahl := regexp.MustCompile(`%d|strconv\.Itoa\(|fmt\.Sprint\(`)
	gelesen := 0
	for _, datei := range dateien {
		if strings.HasSuffix(datei, "_test.go") {
			continue
		}
		quelltext, err := os.ReadFile(datei)
		if err != nil {
			t.Fatal(err)
		}
		gelesen++
		if n := len(roheZahl.FindAll(quelltext, -1)); n != zahlenOhnePunkt[datei] {
			t.Errorf("%s schreibt %d Zahlen ohne Punkt, vermerkt sind %d; eine Anzahl schreibt betrag.Ganzzahl", datei, n, zahlenOhnePunkt[datei])
		}
	}
	if gelesen < 20 {
		t.Fatalf("nur %d Dateien gelesen", gelesen)
	}
}

// gesetzterText ist ein Text, wie er auf dem Papier steht: Millimeter von links und von oben, an
// seiner Grundlinie gemessen.
type gesetzterText struct {
	text, schrift, schnitt string
	groesse, x, y, breite  float64
}

func (g gesetzterText) rechts() float64 { return g.x + g.breite }

// gesetzteSeite ist eine Seite mit allem, was die Prüfungen messen.
type gesetzteSeite struct {
	texte  []gesetzterText
	farben map[string]bool
	// offen zählt Grafikzustände, die geöffnet und nicht geschlossen wurden.
	offen int
}

func (s gesetzteSeite) finde(anfang string) (gesetzterText, bool) {
	for _, g := range s.texte {
		if strings.HasPrefix(g.text, anfang) {
			return g, true
		}
	}
	return gesetzterText{}, false
}

// linksVon liefert den ersten Text auf der Höhe von g.
func (s gesetzteSeite) linksVon(g gesetzterText) gesetzterText {
	for _, h := range s.texte {
		if fast(h.y, g.y) && h.x < g.x {
			return h
		}
	}
	return gesetzterText{}
}

var (
	blattBefehl = regexp.MustCompile(`BT /F([0-9a-f]+) ([0-9.]+) Tf ET` +
		`|BT (-?[0-9.]+) (-?[0-9.]+) Td \(((?:\\.|[^()\\])*)\) ?Tj ET` +
		`|((?:-?[0-9.]+ ){6})cm|((?:[0-9.]+ ){3})(?:rg|RG)\b|([0-9.]+) [gG]\b|\b([qQ])\b`)
	schriftVerweis = regexp.MustCompile(`/F([0-9a-f]{40}) (\d+) 0 R`)
	schriftObjekt  = regexp.MustCompile(`(?m)^(\d+) 0 obj\n<</Type /Font\n/Subtype /Type0\n/BaseFont /utf8([a-z]+)(B?)\n`)
)

// leseBlatt liest das Dokument so, wie ein Drucker es zeichnet.
func leseBlatt(t *testing.T, roh []byte) []gesetzteSeite {
	t.Helper()
	jeObjekt := map[string][2]string{}
	for _, m := range schriftObjekt.FindAllSubmatch(roh, -1) {
		jeObjekt[string(m[1])] = [2]string{string(m[2]), string(m[3])}
	}
	schriften := map[string][2]string{}
	for _, m := range schriftVerweis.FindAllSubmatch(roh, -1) {
		schriften[string(m[1])] = jeObjekt[string(m[2])]
	}
	var seiten []gesetzteSeite
	for _, strom := range pdftest.InhaltJeSeite(t, roh) {
		seiten = append(seiten, leseBlattSeite(t, strom, schriften))
	}
	return seiten
}

// lage ist die Verkleinerung und Verschiebung, die an einer Stelle des Stroms gilt.
type lage struct{ faktor, x, y float64 }

func leseBlattSeite(t *testing.T, strom []byte, schriften map[string][2]string) gesetzteSeite {
	t.Helper()
	const punkt = 25.4 / 72
	seite := gesetzteSeite{texte: nil, farben: map[string]bool{}, offen: 0}
	gilt, stapel := lage{faktor: 1, x: 0, y: 0}, []lage{}
	var schrift [2]string
	groesse := 0.0
	for _, m := range blattBefehl.FindAllSubmatch(strom, -1) {
		switch {
		case m[1] != nil:
			schrift, groesse = schriften[string(m[1])], zahl(t, string(m[2]))
		case m[3] != nil:
			text := pdftest.Klartext(m[5])
			seite.texte = append(seite.texte, gesetzterText{text: text, schrift: schrift[0], schnitt: schrift[1], groesse: groesse * gilt.faktor,
				x: (zahl(t, string(m[3]))*gilt.faktor + gilt.x) * punkt, y: 297 - (zahl(t, string(m[4]))*gilt.faktor+gilt.y)*punkt,
				breite: pdftest.Breite(text, schrift[0], schrift[1], groesse) * gilt.faktor})
		case m[6] != nil:
			w := strings.Fields(string(m[6]))
			// Ein Bild streckt in Höhe und Breite verschieden; in ihm steht kein Text.
			faktor := zahl(t, w[0])
			gilt = lage{faktor: gilt.faktor * faktor, x: gilt.x + gilt.faktor*zahl(t, w[4]), y: gilt.y + gilt.faktor*zahl(t, w[5])}
		case m[7] != nil:
			seite.farben[strings.TrimSpace(string(m[7]))] = true
		case m[8] != nil:
			seite.farben[strings.TrimSpace(string(m[8]))] = true
		case string(m[9]) == "q":
			stapel = append(stapel, gilt)
		case len(stapel) > 0:
			gilt, stapel = stapel[len(stapel)-1], stapel[:len(stapel)-1]
		default:
			t.Fatal("die Seite schließt einen Grafikzustand, den sie nicht geöffnet hat")
		}
	}
	seite.offen = len(stapel)
	return seite
}

func fast(a, b float64) bool { return math.Abs(a-b) < 0.15 }

func TestBlaetter_SehenAusWieEines(t *testing.T) {
	proben := blattProben(t)
	t.Run("Kopf", func(t *testing.T) { pruefeBlattKoepfe(t, proben) })
	t.Run("Rand, Schrift und Farbe", func(t *testing.T) { pruefeBlattSatz(t, proben) })
	t.Run("Seitenzahl", func(t *testing.T) { pruefeBlattZahlen(t, proben) })
	t.Run("Fenster", func(t *testing.T) { pruefeBriefFenster(t, proben) })
}

// pruefeBriefFenster verlangt Absender und Anschrift jedes Briefs im Anschriftfeld nach DIN 5008,
// Form A (bis 105 mm von links, 72 mm von oben): Was darüber hinausragt, deckt der Umschlag ab.
func pruefeBriefFenster(t *testing.T, proben []blattProbe) {
	t.Helper()
	zeilen, umgelaufen := 0, false
	for _, probe := range proben {
		if probe.art != "Brief" {
			continue
		}
		t.Run(probe.name, func(t *testing.T) {
			for nr, seite := range probe.seiten {
				if _, folgeseite := seite.finde("Fortsetzung: "); folgeseite || (nr > 0 && !probe.jePerson) {
					continue
				}
				imFeld := 0
				for _, g := range seite.texte {
					if g.y < blattKopfEnde || g.y > briefYBetreff-5 || g.x > briefXInfoblock {
						continue
					}
					imFeld++
					if !fast(g.x, 25) || g.rechts() > 105.1 || g.y > 72 {
						t.Errorf("Seite %d: %q steht von %.1f bis %.1f mm, %.1f mm von oben; das Fenster zeigt es nicht ganz", nr+1, g.text, g.x, g.rechts(), g.y)
					}
					if g.text != BescheidAnAnErzieher && strings.HasPrefix(BescheidAnAnErzieher, g.text) {
						t.Errorf("Seite %d bricht die Zeile an die Eltern hinter %q um", nr+1, g.text)
					}
				}
				if imFeld < 2 {
					t.Errorf("Seite %d trägt %d Zeilen im Anschriftfeld", nr+1, imFeld)
				}
				zeilen, umgelaufen = zeilen+imFeld, umgelaufen || imFeld > 5
			}
		})
	}
	if zeilen < 30 || !umgelaufen {
		t.Errorf("%d Zeilen im Anschriftfeld, eine lange Anschrift dabei: %v; die Prüfung greift ins Leere", zeilen, umgelaufen)
	}
}

// pruefeBlattKoepfe verlangt Name und Anschrift der Schule, Ort und Tag auf jedem Blatt an derselben
// Stelle in derselben Schrift, den Titel eines Berichts und den Betreff eines Briefs ebenso.
func pruefeBlattKoepfe(t *testing.T, proben []blattProbe) {
	t.Helper()
	schule := testSchule()
	muster := map[string]gesetzterText{}
	for _, probe := range proben {
		t.Run(probe.name, func(t *testing.T) {
			if !bytes.Contains(probe.roh, []byte("/Title (")) {
				t.Error("das PDF nennt keinen Titel; am Tab des Browsers stünde eine Zufallsadresse")
			}
			for nr, seite := range probe.seiten {
				if _, folgeseite := seite.finde("Fortsetzung: "); folgeseite || (nr > 0 && !probe.jePerson) {
					continue
				}
				vergleiche := func(was, anfang string, links bool) {
					ist, da := seite.finde(anfang)
					if !da {
						t.Errorf("Seite %d trägt %s nicht", nr+1, was)
						return
					}
					soll, bekannt := muster[was]
					if !bekannt {
						muster[was], soll = ist, ist
					}
					ort, sollOrt := ist.x, soll.x
					if !links {
						ort, sollOrt = ist.rechts(), soll.rechts()
					}
					if !fast(ort, sollOrt) || !fast(ist.y, soll.y) || ist.schrift != soll.schrift || ist.schnitt != soll.schnitt || !fast(ist.groesse, soll.groesse) {
						t.Errorf("Seite %d, %s: bei %.1f/%.1f mm in %s%s %.1f; auf den übrigen Blättern bei %.1f/%.1f mm in %s%s %.1f",
							nr+1, was, ort, ist.y, ist.schrift, ist.schnitt, ist.groesse, sollOrt, soll.y, soll.schrift, soll.schnitt, soll.groesse)
					}
				}
				vergleiche("den Namen der Schule", schule.Name, true)
				vergleiche("die Anschrift der Schule", schule.anschriftzeile(), true)
				vergleiche("Ort und Tag", schule.Ort+", den ", false)
				vergleiche("die Überschrift "+probe.art, groessterText(seite).text, true)
			}
		})
	}
	name, anschrift := muster["den Namen der Schule"], muster["die Anschrift der Schule"]
	if !fast(name.x, 25) || anschrift.y-name.y < 4 {
		t.Errorf("der Kopf beginnt bei %.1f mm, erwartet 25; die Anschrift steht %.1f mm unter dem Namen, erwartet mindestens 4",
			name.x, anschrift.y-name.y)
	}
	if tag := muster["Ort und Tag"]; !fast(tag.rechts(), 190) {
		t.Errorf("Ort und Tag enden bei %.1f mm, erwartet 190", tag.rechts())
	}
}

// groessterText ist die Überschrift: der größte Text unter dem Kopf, im Brief der erste fette.
func groessterText(seite gesetzteSeite) gesetzterText {
	var groesster gesetzterText
	for _, g := range seite.texte {
		if g.y > blattKopfEnde && g.schnitt == "B" && g.groesse > groesster.groesse+0.1 {
			groesster = g
		}
	}
	return groesster
}

// pruefeBlattSatz verlangt jeden Text zwischen 25 und 190 mm und über dem Fuß, in den zwei Schriften
// und in den Farbrollen der Oberfläche; keine zwei Texte liegen übereinander.
func pruefeBlattSatz(t *testing.T, proben []blattProbe) {
	t.Helper()
	erlaubt := map[string]bool{"0.000": true}
	for _, f := range []farbe{farbeOnSurface, farbeOnSurfaceVariant, farbeOutline, farbeOutlineVariant, farbeSurfaceContainerLow,
		farbeSurfaceContainer, farbePrimary, farbePrimaryContainer, farbeOnPrimaryContainer, farbeFehler} {
		r, g, b := f.rgb()
		erlaubt[farbzahl(r)+" "+farbzahl(g)+" "+farbzahl(b)] = true
	}
	schriften := map[string]bool{strings.ToLower(pdfzeichen.Schrift): true, strings.ToLower(pdfzeichen.SchriftFest): true}
	texte := 0
	for _, probe := range proben {
		t.Run(probe.name, func(t *testing.T) {
			for nr, seite := range probe.seiten {
				if seite.offen != 0 {
					t.Errorf("Seite %d lässt %d Grafikzustände offen", nr+1, seite.offen)
				}
				for f := range seite.farben {
					if !erlaubt[f] {
						t.Errorf("Seite %d druckt die Farbe %q, die keine Rolle ist", nr+1, f)
					}
				}
				for i, g := range seite.texte {
					texte++
					if !schriften[g.schrift] {
						t.Errorf("Seite %d setzt %q in der Schrift %q", nr+1, g.text, g.schrift)
					}
					if g.x < 24.9 || g.rechts() > 190.1 || g.y < blattKopfOben || g.y > 288 {
						t.Errorf("Seite %d: %q steht von %.1f bis %.1f mm, %.1f mm von oben; erlaubt sind 25 bis 190", nr+1, g.text, g.x, g.rechts(), g.y)
					}
					for _, h := range seite.texte[:i] {
						if g.text == "" || h.text == "" {
							continue
						}
						if math.Abs(g.y-h.y) < 0.6*max(g.groesse, h.groesse)*25.4/72 && g.x < h.rechts()-0.1 && h.x < g.rechts()-0.1 {
							t.Errorf("Seite %d: %q und %q liegen übereinander (%.1f/%.1f und %.1f/%.1f mm)", nr+1, h.text, g.text, h.x, h.y, g.x, g.y)
						}
					}
				}
			}
		})
	}
	if texte < 5000 {
		t.Fatalf("nur %d Texte gelesen: Die Prüfung greift ins Leere", texte)
	}
}

func farbzahl(wert int) string { return strconv.FormatFloat(float64(wert)/255, 'f', 3, 64) }

// pruefeBlattZahlen verlangt unter jeder Seite an derselben Stelle „Seite x von y“, gezählt je
// Person; ein Brief oder ein Zettel mit einer Seite trägt keine Zahl. Ein Bericht und eine Liste
// nennen links daneben ihren Titel und den Tag oder den Zeitraum.
func pruefeBlattZahlen(t *testing.T, proben []blattProbe) {
	t.Helper()
	zaehler := regexp.MustCompile(`^Seite (\d+) von (\d+)$`)
	mitTag := regexp.MustCompile(`^(.+) · \d{2}\.\d{2}\.\d{4}(–\d{2}\.\d{2}\.\d{4})?$`)
	var muster gesetzterText
	for _, probe := range proben {
		t.Run(probe.name, func(t *testing.T) {
			erwartet, von := 1, 0
			titel := groessterText(probe.seiten[0]).text
			for nr, seite := range probe.seiten {
				fuss, da := seite.finde("Seite ")
				if !da {
					_, folge := seite.finde("Fortsetzung: ")
					if probe.art == "" || folge || von >= erwartet {
						t.Errorf("Seite %d trägt keine Seitenzahl", nr+1)
					}
					continue
				}
				if muster.text == "" {
					muster = fuss
				}
				if !fast(fuss.rechts(), 190) || !fast(fuss.y, muster.y) || !fast(fuss.groesse, muster.groesse) || fuss.schnitt != "" {
					t.Errorf("Seite %d: %q endet bei %.1f/%.1f mm in %s%s %.1f, auf den übrigen Blättern bei 190/%.1f mm in %.1f",
						nr+1, fuss.text, fuss.rechts(), fuss.y, fuss.schrift, fuss.schnitt, fuss.groesse, muster.y, muster.groesse)
				}
				if probe.art == "" {
					links := seite.linksVon(fuss)
					if m := mitTag.FindStringSubmatch(links.text); m == nil || !strings.HasPrefix(m[1], titel) || !fast(links.x, 25) {
						t.Errorf("Seite %d: links im Fuß steht %q, erwartet der Titel %q mit Tag oder Zeitraum", nr+1, links.text, titel)
					}
				}
				m := zaehler.FindStringSubmatch(fuss.text)
				if m == nil {
					t.Fatalf("Seite %d: %q ist keine Seitenzahl", nr+1, fuss.text)
				}
				if x, y := int(zahl(t, m[1])), int(zahl(t, m[2])); x != erwartet || (x > 1 && y != von) {
					t.Errorf("Seite %d zählt %q, erwartet ist Seite %d", nr+1, fuss.text, erwartet)
				} else if von = y; x < y {
					erwartet++
				} else {
					erwartet, von = 1, 0
				}
			}
			if erwartet != 1 {
				t.Errorf("die Zählung endet vor Seite %d von %d", erwartet, von)
			}
		})
	}
}
