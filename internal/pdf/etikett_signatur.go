package pdf

import (
	"math"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

const (
	signaturSchrift      = 14.0 // pt; ein Kürzel aus drei Buchstaben ist knapp 9 mm breit
	signaturSchriftKlein = 8.0  // pt; kleiner wird nicht gesetzt, darunter wird gekürzt
	signaturRand         = 2.0  // mm links und rechts im Etikett
	signaturZeilenfaktor = 1.2  // Zeilenhöhe im Verhältnis zur Schriftgröße
	mmJePunkt            = 25.4 / 72
)

// ErzeugeSignaturEtiketten erzeugt Bögen mit einem Signaturetikett je Exemplar auf einem der
// Bögen der Buch-Etiketten; aufschriften nennt je Etikett seine Zeilen (repository.SignaturZeilen).
// startPosition zählt ab 1 und überspringt wie bei den Buch-Etiketten die abgezogenen Felder.
func ErzeugeSignaturEtiketten(formatID string, startPosition int, aufschriften [][]string) *gofpdf.Fpdf {
	format, _ := FindeEtikettFormat(formatID)

	pdf := pdfzeichen.NewDokument()
	pdf.SetMargins(format.RandLinks, format.RandOben, format.RandLinks)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()

	tr := pdfzeichen.Ersetze
	zeichneRaster(pdf, format, startPosition, len(aufschriften), func(i int, pos etikettPosition) {
		zeichneSignaturEtikett(pdf, tr, format, aufschriften[i], pos)
	})
	return pdf
}

// zeichneSignaturEtikett setzt jede Zeile der Signatur in normaler Schrift mittig in ihren Teil
// des Etiketts, die Regaladresse in die obere und das Kürzel in die untere Hälfte. So steht die
// Aufschrift auf dem Buchrücken, wenn das Etikett um ihn geklebt wird. Passt eine Zeile nicht in
// die Breite, stehen alle Zeilen kleiner.
func zeichneSignaturEtikett(pdf *gofpdf.Fpdf, tr func(string) string, format EtikettFormat, zeilen []string, pos etikettPosition) {
	breite := format.Breite - 2*signaturRand

	pdf.SetFont(pdfzeichen.Schrift, "", signaturSchrift)
	groesse := signaturSchrift
	for _, zeile := range zeilen {
		if gemessen := pdf.GetStringWidth(tr(zeile)); gemessen > breite {
			// Abgerundet auf ein Zehntel Punkt, weil gofpdf die Größe gerundet ins PDF schreibt.
			groesse = math.Min(groesse, math.Floor(signaturSchrift*breite/gemessen*10)/10)
		}
	}
	groesse = math.Max(groesse, signaturSchriftKlein)
	pdf.SetFontSize(groesse)

	teil := format.Hoehe / float64(len(zeilen))
	hoehe := groesse * mmJePunkt * signaturZeilenfaktor
	for i, zeile := range zeilen {
		y := pos.Y + float64(i)*teil + (teil-hoehe)/2
		zeichneZeile(pdf, tr, zeile, len([]rune(zeile)), rechteck{pos.X + signaturRand, y, breite, hoehe})
	}
}
