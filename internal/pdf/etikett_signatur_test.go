package pdf

import (
	"bytes"
	"math"
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/pkg/pdfzeichen"
)

func signaturBogen1(t *testing.T, formatID string, zeilen []string) []etikettStueck {
	t.Helper()
	var puffer bytes.Buffer
	if err := ErzeugeSignaturEtiketten(formatID, 1, [][]string{zeilen}).Output(&puffer); err != nil {
		t.Fatalf("PDF erzeugen: %v", err)
	}
	return etikettStuecke(t, puffer.Bytes())
}

// Das Signaturetikett trägt die Aufschrift vom Buchrücken: Regaladresse über Kürzel, ohne
// Strichcode und ohne Nummer, auf jedem Bogen der Buch-Etiketten. Jede Zeile steht waagerecht in
// der Mitte und in ihrer Hälfte des Etiketts, damit sie auf dem Buchrücken liegt, wenn das Etikett
// um ihn geklebt wird. Kein Text reicht näher als einen Millimeter an die Ober- oder Unterkante.
func TestSignaturEtikett_ZeilenAufDemEtikett(t *testing.T) {
	for _, id := range etikettFormatReihenfolge {
		for _, zeilen := range [][]string{
			{"Sk", "Bie"},
			{"LMF Deu 7", "Bär"},
			{"PoWi", "Ich / Du"},
			{"Sk"},
			{"LMF Geschichte Oberstufe 13", "Wic"},
		} {
			t.Run(id+"/"+strings.Join(zeilen, "|"), func(t *testing.T) {
				pruefeSignaturEtikett(t, id, zeilen)
			})
		}
	}
}

func pruefeSignaturEtikett(t *testing.T, id string, zeilen []string) {
	t.Helper()
	f := etikettFormate[id]
	oben, unten, mitte := f.RandOben, f.RandOben+f.Hoehe, f.RandLinks+f.Breite/2
	teil := f.Hoehe / float64(len(zeilen))
	messung := pdfzeichen.NewDokument()
	messung.AddPage()

	stuecke := signaturBogen1(t, id, zeilen)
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
		if soll, ist := oben+(float64(i)+0.5)*teil, (s.oben+s.unten)/2; math.Abs(ist-soll) > 0.5 {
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
		zeichneSignaturEtikett(pdf, pdfzeichen.Ersetze, f, fall.zeilen, etikettPosition{f.RandLinks, f.RandOben})
		groesse, _ := pdf.GetFontSize()
		if (groesse < signaturSchrift) != fall.verkleinert {
			t.Errorf("%q: Schrift %.1f pt, verkleinert erwartet: %v", fall.zeilen, groesse, fall.verkleinert)
		}
		if breite := pdf.GetStringWidth(pdfzeichen.Ersetze(fall.laengste)); breite > f.Breite-2*signaturRand {
			t.Errorf("%q: %.1f mm breit, das Etikett hat %.1f mm ohne Rand", fall.laengste, breite, f.Breite-2*signaturRand)
		}
	}
}
