package pdf

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/pdfzeichen"
)

func signaturBogen1(t *testing.T, formatID string, schrift float64, zeilen []string) []etikettStueck {
	t.Helper()
	var puffer bytes.Buffer
	if err := ErzeugeSignaturEtiketten(formatID, 1, schrift, []SignaturEtikett{{Zeilen: zeilen}}).Output(&puffer); err != nil {
		t.Fatalf("PDF erzeugen: %v", err)
	}
	return etikettStuecke(t, puffer.Bytes())
}

// Das Signaturetikett trägt die Aufschrift vom Buchrücken: Regaladresse über Kürzel, ohne
// Strichcode und ohne Nummer, auf jedem Bogen der Buch-Etiketten. Jede Zeile steht waagerecht in
// der Mitte und in ihrer Hälfte des Etiketts, damit sie auf dem Buchrücken liegt, wenn das Etikett
// um ihn geklebt wird. Kein Text reicht näher als einen Millimeter an die Ober- oder Unterkante,
// in keiner Schriftgröße, die sich einstellen lässt.
func TestSignaturEtikett_ZeilenAufDemEtikett(t *testing.T) {
	for _, id := range etikettFormatReihenfolge {
		for _, schrift := range []float64{SignaturSchriftKleinste, SignaturSchriftVorgabe, SignaturSchriftGroesste} {
			for _, zeilen := range [][]string{
				{"Sk", "Bie"},
				{"LMF Deu 7", "Bär"},
				{"PoWi", "Ich / Du"},
				{"Sk"},
				{"LMF Geschichte Oberstufe 13", "Wic"},
			} {
				t.Run(fmt.Sprintf("%s/%g pt/%s", id, schrift, strings.Join(zeilen, "|")), func(t *testing.T) {
					pruefeSignaturEtikett(t, id, schrift, zeilen)
				})
			}
		}
	}
}

func pruefeSignaturEtikett(t *testing.T, id string, schrift float64, zeilen []string) {
	t.Helper()
	f := etikettFormate[id]
	oben, unten, mitte := f.RandOben, f.RandOben+f.Hoehe, f.RandLinks+f.Breite/2
	teil := f.Hoehe / float64(len(zeilen))
	messung := pdfzeichen.NewDokument()
	messung.AddPage()

	stuecke := signaturBogen1(t, id, schrift, zeilen)
	var texte []string
	for _, s := range stuecke {
		if s.bild {
			t.Fatalf("ein Bild auf dem Signaturetikett: %s", beschreibe(s))
		}
		texte = append(texte, s.text)
	}
	if !slices.Equal(texte, zeilen) {
		t.Fatalf("Zeilen %q, erwartet %q", texte, zeilen)
	}
	for i, s := range stuecke {
		if s.oben < oben+1 || s.unten > unten-1 || s.links < f.RandLinks {
			t.Errorf("%s reicht über die Kante: %.1f–%.1f mm, das Etikett reicht von %.1f bis %.1f",
				beschreibe(s), s.oben, s.unten, oben, unten)
		}
		// Die Mitte des Kastens aus Ober- und Unterlänge liegt bei gofpdf 0,035 der Schriftgröße unter
		// der Mitte der Zelle, bei 48 pt 0,6 mm: verlangt sind 5 % der Größe, mindestens 0,5 mm.
		toleranz := math.Max(0.5, 0.05*s.groesse)
		if soll, ist := oben+(float64(i)+0.5)*teil, (s.oben+s.unten)/2; math.Abs(ist-soll) > toleranz {
			t.Errorf("%s steht nicht mittig in seinem Teil des Etiketts: Mitte bei %.1f mm, die des Teils bei %.1f",
				beschreibe(s), ist, soll)
		}
		messung.SetFont(pdfzeichen.Schrift, "", s.groesse*ptJeMM)
		if m := s.links + messung.GetStringWidth(pdfzeichen.Ersetze(s.text))/2; math.Abs(m-mitte) > 0.2 {
			t.Errorf("%s steht nicht in der Mitte: Mitte bei %.1f mm, die des Etiketts bei %.1f", beschreibe(s), m, mitte)
		}
	}
}

// Eine lange Regaladresse wird kleiner gesetzt, bis sie in die Breite passt, statt auf das
// Nachbaretikett zu laufen; eine kurze steht in der vollen Größe. Gemessen am schmalsten Bogen,
// Avery Zweckform 3650.
func TestSignaturEtikett_SchriftPasstSichDerBreiteAn(t *testing.T) {
	f := etikettFormate["standard_52"]
	for _, fall := range []struct {
		zeilen      []string
		laengste    string
		verkleinert bool
	}{
		{[]string{"Sk", "Bie"}, "Bie", false},
		{[]string{"LMF Geschichte Oberstufe 13", "Wic"}, "LMF Geschichte Oberstufe 13", true},
	} {
		pdf := pdfzeichen.NewDokument()
		pdf.AddPage()
		zeichneSignaturEtikett(pdf, pdfzeichen.Ersetze, f, SignaturSchriftVorgabe, SignaturEtikett{Zeilen: fall.zeilen},
			etikettPosition{f.RandLinks, f.RandOben})
		groesse, _ := pdf.GetFontSize()
		if (groesse < SignaturSchriftVorgabe) != fall.verkleinert {
			t.Errorf("%q: Schrift %.1f pt, verkleinert erwartet: %v", fall.zeilen, groesse, fall.verkleinert)
		}
		if breite := pdf.GetStringWidth(pdfzeichen.Ersetze(fall.laengste)); breite > f.Breite-2*signaturRand {
			t.Errorf("%q: %.1f mm breit, das Etikett hat %.1f mm ohne Rand", fall.laengste, breite, f.Breite-2*signaturRand)
		}
	}
}

// Die Schriftgröße des Auftrags gilt, solange die Zeile in ihre Hälfte passt; sonst steht sie so
// groß, wie die Hälfte erlaubt. Avery 3650 ist 21 mm hoch, eine Hälfte trägt mit einem Millimeter
// Abstand zu den Kanten 20 pt.
func TestSignaturEtikett_SchriftgroesseAusDemAuftrag(t *testing.T) {
	for _, fall := range []struct {
		format        string
		schrift, soll float64
	}{
		{"zweckform_l4760", 20, 20},
		{"zweckform_l4760", SignaturSchriftKleinste, SignaturSchriftKleinste},
		{"standard_52", SignaturSchriftGroesste, 20},
	} {
		for _, s := range signaturBogen1(t, fall.format, fall.schrift, []string{"Sk", "Bie"}) {
			if ist := s.groesse * ptJeMM; math.Abs(ist-fall.soll) > 0.05 {
				t.Errorf("%s mit %g pt: %s steht in %.2f pt, erwartet %g", fall.format, fall.schrift, beschreibe(s), ist, fall.soll)
			}
		}
	}
}

// Im kombinierten Druck folgt auf das Etikett mit dem Code das Signaturetikett desselben
// Exemplars im nächsten Feld, auch über das Ende einer Reihe hinweg.
func TestBuchEtikettenMitSignatur_SignaturImFeldDahinter(t *testing.T) {
	f := etikettFormate["herma_4610"]
	buch := []BuchEtikett{{BarcodeID: "B-00001", Titel: "Tintenherz"}, {BarcodeID: "B-00002", Titel: "Momo"}}
	signaturen := []SignaturEtikett{{Zeilen: []string{"Fun", "Sk"}}, {Zeilen: []string{"End", "Mo"}}}
	var puffer bytes.Buffer
	// Ab Feld 4: das erste Paar liegt am Ende der ersten Reihe und am Anfang der zweiten.
	if err := ErzeugeBuchEtikettenMitSignatur("herma_4610", 4, false, SignaturSchriftVorgabe, buch, signaturen).Output(&puffer); err != nil {
		t.Fatalf("PDF erzeugen: %v", err)
	}
	feld := func(s etikettStueck) int {
		spalte := int((s.links - f.RandLinks) / (f.Breite + f.AbstandX))
		reihe := int((s.oben - f.RandOben) / (f.Hoehe + f.AbstandY))
		return reihe*f.Spalten + spalte + 1
	}
	soll := map[string]int{"B-00001": 4, "Fun": 5, "Sk": 5, "B-00002": 6, "End": 7, "Mo": 7}
	gefunden := map[string]bool{}
	for _, s := range etikettStuecke(t, puffer.Bytes()) {
		for text, nummer := range soll {
			if !s.bild && (s.text == text || strings.Contains(s.text, text) && strings.HasPrefix(text, "B-")) {
				gefunden[text] = true
				if ist := feld(s); ist != nummer {
					t.Errorf("%s steht in Feld %d, erwartet %d", beschreibe(s), ist, nummer)
				}
			}
		}
	}
	for text := range soll {
		if !gefunden[text] {
			t.Errorf("%q fehlt auf dem Bogen", text)
		}
	}
}

// Ein Signaturetikett mit der Farbe seines Fachs steht auf einer Fläche in dieser Farbe, einen
// Millimeter innerhalb des Etiketts: Ein versetzt eingezogener Bogen färbt so nicht das
// Nachbaretikett. Die Schrift steht schwarz auf hellem Grund und weiß auf dunklem; das nächste
// Etikett, etwa der Code im gemeinsamen Druck, steht wieder schwarz auf weiß.
func TestSignaturEtikett_FarbeDesFachs(t *testing.T) {
	f := etikettFormate["herma_4610"]
	flaeche := regexp.MustCompile(`[0-9.]+ [0-9.]+ ([0-9.]+) -([0-9.]+) re f`)
	inhalt := func(buch []BuchEtikett, signaturen []SignaturEtikett) string {
		t.Helper()
		var puffer bytes.Buffer
		if err := ErzeugeBuchEtikettenMitSignatur("herma_4610", 1, false, SignaturSchriftVorgabe, buch, signaturen).Output(&puffer); err != nil {
			t.Fatalf("PDF erzeugen: %v", err)
		}
		return string(pdftest.Inhalt(t, puffer.Bytes()))
	}
	zwei := []BuchEtikett{{BarcodeID: "B-00001", Titel: "Die Biene"}, {BarcodeID: "B-00002", Titel: "Momo"}}

	blau := inhalt(zwei, []SignaturEtikett{{Zeilen: []string{"Na", "Bie"}, Farbe: "#4a86e8"}, {Zeilen: []string{"End", "Mo"}}})
	if !strings.Contains(blau, "0.290 0.525 0.910 rg") {
		t.Error("die Fläche steht nicht in der Farbe des Fachs (#4a86e8)")
	}
	treffer := flaeche.FindAllStringSubmatch(blau, -1)
	if len(treffer) != 1 {
		t.Fatalf("%d Farbflächen auf dem Bogen, erwartet eine für das eine Etikett mit Farbe", len(treffer))
	}
	breite, errBreite := strconv.ParseFloat(treffer[0][1], 64)
	hoehe, errHoehe := strconv.ParseFloat(treffer[0][2], 64)
	if errBreite != nil || errHoehe != nil {
		t.Fatalf("Maße der Fläche unlesbar: %v, %v", errBreite, errHoehe)
	}
	if math.Abs(breite/ptJeMM-(f.Breite-2)) > 0.01 || math.Abs(hoehe/ptJeMM-(f.Hoehe-2)) > 0.01 {
		t.Errorf("Fläche %.2f × %.2f mm, erwartet %.2f × %.2f mm: das Etikett ohne einen Millimeter Rand",
			breite/ptJeMM, hoehe/ptJeMM, f.Breite-2, f.Hoehe-2)
	}
	// Auf Blau hat Schwarz mehr Kontrast: keine weiße Schrift.
	if strings.Contains(blau, "1.000 g BT") {
		t.Error("auf hellem Grund steht weiße Schrift")
	}

	dunkel := inhalt(zwei, []SignaturEtikett{{Zeilen: []string{"Na", "Bie"}, Farbe: "#000080"}, {Zeilen: []string{"End", "Mo"}}})
	if weiss := strings.Count(dunkel, "1.000 g BT"); weiss != 2 {
		t.Errorf("%d Zeilen in weißer Schrift, erwartet die zwei des dunklen Etiketts und keine danach", weiss)
	}

	if ohne := inhalt(zwei[:1], []SignaturEtikett{{Zeilen: []string{"Sk", "Fun"}}}); flaeche.MatchString(ohne) {
		t.Error("ein Etikett ohne Farbe hat eine Farbfläche")
	}
}
