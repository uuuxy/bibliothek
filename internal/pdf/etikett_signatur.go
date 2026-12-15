package pdf

import (
	"math"
	"strconv"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// Die Schriftgröße der Signatur in Punkt. Die Vorgabe passt auf jeden Bogen: Ein Kürzel aus drei
// Buchstaben ist bei 14 pt knapp 9 mm breit. Wer druckt, stellt sie zwischen der kleinsten und der
// größten ein, wie in Altsoftware je Bogen.
const (
	SignaturSchriftVorgabe  = 14.0
	SignaturSchriftKleinste = 8.0
	SignaturSchriftGroesste = 48.0
)

const (
	signaturRand         = 2.0 // mm links und rechts im Etikett
	signaturKante        = 1.0 // mm, die eine Zeile von der Ober- und Unterkante ihres Teils bleibt
	signaturZeilenfaktor = 1.2 // Zeilenhöhe im Verhältnis zur Schriftgröße
	mmJePunkt            = 25.4 / 72
	// farbRand ist der Abstand der Farbfläche vom Rand des Etiketts in mm: Ein leicht versetzt
	// eingezogener Bogen färbt so nicht das Nachbaretikett.
	farbRand = 1.0
)

// zerlegeFarbwert liest einen Farbwert wie „#4a86e8“ in seine drei Anteile; ok ist false, wenn er
// leer ist oder keiner ist.
func zerlegeFarbwert(farbe string) (rot, gruen, blau int, ok bool) {
	if len(farbe) != 7 || farbe[0] != '#' {
		return 0, 0, 0, false
	}
	wert, err := strconv.ParseUint(farbe[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return int(wert >> 16), int(wert >> 8 & 0xff), int(wert & 0xff), true
}

// schriftAufFarbe ist der Grauwert der Schrift auf einer Fläche dieser Farbe: Schwarz oder Weiß,
// was darauf mehr Kontrast hat. Nach WCAG 2.2 (relative Leuchtdichte, Kontrastverhältnis) hat
// Schwarz ab einer Leuchtdichte von 0,179 den größeren.
func schriftAufFarbe(rot, gruen, blau int) int {
	linear := func(anteil int) float64 {
		s := float64(anteil) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	if 0.2126*linear(rot)+0.7152*linear(gruen)+0.0722*linear(blau) > 0.179 {
		return 0
	}
	return 255
}

// SignaturEtikett ist, was auf dem Signaturetikett eines Exemplars steht.
type SignaturEtikett struct {
	// Zeilen sind die Zeilen der Signatur (repository.SignaturZeilen): oben die Regaladresse,
	// darunter das Kürzel.
	Zeilen []string
	// Farbe ist die Etikettfarbe des Fachs, etwa „#4a86e8“. Das Etikett steht dann auf einer Fläche
	// in dieser Farbe, wie in Altsoftware die Buchrückenfarbe; leer bleibt es weiß.
	Farbe string
}

// ErzeugeSignaturEtiketten erzeugt Bögen mit einem Signaturetikett je Exemplar auf einem der
// Bögen der Buch-Etiketten, gesetzt in schrift Punkt. startPosition zählt ab 1 und überspringt wie
// bei den Buch-Etiketten die abgezogenen Felder.
func ErzeugeSignaturEtiketten(formatID string, startPosition int, schrift float64, etiketten []SignaturEtikett) *gofpdf.Fpdf {
	format, _ := FindeEtikettFormat(formatID)
	pdf := beginneBogen(format)
	tr := pdfzeichen.Ersetze
	zeichneRaster(pdf, format, startPosition, len(etiketten), func(i int, pos etikettPosition) {
		zeichneSignaturEtikett(pdf, tr, format, schrift, etiketten[i], pos)
	})
	return pdf
}

// ErzeugeBuchEtikettenMitSignatur setzt je Exemplar sein Etikett mit dem Code und gleich dahinter
// sein Signaturetikett auf denselben Bogen, wie Altsoftware im kombinierten Druck. signaturen gehört
// Stelle für Stelle zu etiketten.
func ErzeugeBuchEtikettenMitSignatur(formatID string, startPosition int, mitQR bool, schrift float64, etiketten []BuchEtikett, signaturen []SignaturEtikett) *gofpdf.Fpdf {
	format, _ := FindeEtikettFormat(formatID)
	pdf := beginneBogen(format)
	tr := pdfzeichen.Ersetze
	zeichneRaster(pdf, format, startPosition, 2*len(etiketten), func(i int, pos etikettPosition) {
		if i%2 == 0 {
			zeichneEtikett(pdf, tr, format, etiketten[i/2], mitQR, pos)
			return
		}
		zeichneSignaturEtikett(pdf, tr, format, schrift, signaturen[i/2], pos)
	})
	return pdf
}

// zeichneSignaturEtikett setzt jede Zeile der Signatur in normaler Schrift mittig in ihren Teil
// des Etiketts, die Regaladresse in die obere und das Kürzel in die untere Hälfte. So steht die
// Aufschrift auf dem Buchrücken, wenn das Etikett um ihn geklebt wird. Passt eine Zeile nicht in
// die Breite oder in ihren Teil der Höhe, stehen alle Zeilen kleiner.
func zeichneSignaturEtikett(pdf *gofpdf.Fpdf, tr func(string) string, format EtikettFormat, schrift float64, etikett SignaturEtikett, pos etikettPosition) {
	zeilen := etikett.Zeilen
	if len(zeilen) == 0 {
		return
	}
	if rot, gruen, blau, ok := zerlegeFarbwert(etikett.Farbe); ok {
		pdf.SetFillColor(rot, gruen, blau)
		pdf.Rect(pos.X+farbRand, pos.Y+farbRand, format.Breite-2*farbRand, format.Hoehe-2*farbRand, "F")
		grau := schriftAufFarbe(rot, gruen, blau)
		pdf.SetTextColor(grau, grau, grau)
		// Das nächste Etikett des Bogens, etwa der Code im gemeinsamen Druck, steht wieder schwarz
		// auf weiß.
		defer pdf.SetTextColor(0, 0, 0)
		defer pdf.SetFillColor(0, 0, 0)
	}
	breite := format.Breite - 2*signaturRand
	teil := format.Hoehe / float64(len(zeilen))

	// Abgerundet auf ein Zehntel Punkt, weil gofpdf die Größe gerundet ins PDF schreibt. Ein leicht
	// versetzt eingezogener Bogen schneidet so nichts ab.
	start := math.Min(schrift, math.Floor((teil-2*signaturKante)/(mmJePunkt*signaturZeilenfaktor)*10)/10)
	pdf.SetFont(pdfzeichen.Schrift, "", start)
	groesse := start
	for _, zeile := range zeilen {
		if gemessen := pdf.GetStringWidth(tr(zeile)); gemessen > breite {
			groesse = math.Min(groesse, math.Floor(start*breite/gemessen*10)/10)
		}
	}
	groesse = math.Max(groesse, SignaturSchriftKleinste)
	pdf.SetFontSize(groesse)

	hoehe := groesse * mmJePunkt * signaturZeilenfaktor
	for i, zeile := range zeilen {
		y := pos.Y + float64(i)*teil + (teil-hoehe)/2
		zeichneZeile(pdf, tr, zeile, len([]rune(zeile)), rechteck{pos.X + signaturRand, y, breite, hoehe})
	}
}
