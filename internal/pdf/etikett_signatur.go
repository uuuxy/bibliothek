package pdf

import (
	"math"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// Die Schriftgröße der Signatur in Punkt. Die Vorgabe passt auf jeden Bogen: Ein Kürzel aus drei
// Buchstaben ist bei 14 pt knapp 9 mm breit. Wer druckt, stellt sie zwischen der kleinsten und der
// größten ein, wie in der bisherigen Bibliothekssoftware je Bogen.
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
)

// SignaturEtikett ist, was auf dem Signaturetikett eines Exemplars steht.
type SignaturEtikett struct {
	// Zeilen sind die Zeilen der Signatur (repository.SignaturZeilen): oben die Regaladresse,
	// darunter das Kürzel.
	Zeilen []string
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
// sein Signaturetikett auf denselben Bogen, wie die bisherige Bibliothekssoftware im kombinierten Druck. signaturen gehört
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
