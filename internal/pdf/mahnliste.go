package pdf

import (
	"bytes"
	"fmt"

	"bibliothek/internal/pkg/coverdatei"
	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/pkg/strichcode"

	"github.com/phpdave11/gofpdf"
)

// MahnlisteMedium ist eine Zeile der Mahnliste: ein Buch über der Frist.
type MahnlisteMedium struct {
	Titel string
	Autor string
	// Barcode steht als Bild und als Nummer in der Zeile, damit das Buch bei der Rückgabe vom
	// Blatt gescannt werden kann.
	Barcode string
	// CoverURL ist die Adresse des Covers am Titel; gedruckt wird nur ein lokal gespeichertes Bild.
	CoverURL string
	// FaelligAm ist der Tag der Frist als fertiger Text.
	FaelligAm        string
	TageUeberfaellig int
}

// MahnlisteSchueler ist eine Seite der Mahnliste: ein Schüler mit seinen Büchern über der Frist.
type MahnlisteSchueler struct {
	Name   string
	Klasse string
	Medien []MahnlisteMedium
}

// Maße der Mahnliste in Millimetern. Unter mahnlisteSeitenende bricht gofpdf von sich aus um;
// mahnlisteFussHoehe ist der Platz der Fußzeile samt Abstand unter der letzten Zeile.
const (
	mahnlisteRandUnten   = 20.0
	mahnlisteSeitenende  = 297.0 - mahnlisteRandUnten
	mahnlisteZeilenHoehe = 18.0
	mahnlisteFussHoehe   = 15.0
	mahnlisteSpalteTitel = 52.0
	mahnlisteSpalteAutor = 26.0
)

// zeichneMahnMedienZeile setzt die Zeile eines Buchs: Cover, Titel, Autor, Barcode, Frist und
// die Tage über der Frist, ab 15 Tagen in Rot.
func zeichneMahnMedienZeile(pdf *gofpdf.Fpdf, tr func(string) string, med MahnlisteMedium, zeilenHoehe float64) {
	obenY := pdf.GetY()

	coverdatei.BindeEin(pdf, med.CoverURL, coverdatei.Flaeche{X: 18, Y: obenY + 0.5, Breite: 7, Hoehe: zeilenHoehe - 1})

	// Den Rahmen der Cover-Zelle gibt es auch ohne Bild.
	pdf.SetXY(18, obenY)
	pdf.CellFormat(8, zeilenHoehe, "", "", 0, "", false, 0, "")

	titelZelle := pdfzeichen.KuerzeAufZelle(pdf, tr, med.Titel, mahnlisteSpalteTitel)
	pdf.CellFormat(mahnlisteSpalteTitel, zeilenHoehe, tr(titelZelle), "", 0, "L", false, 0, "")

	autorZelle := pdfzeichen.KuerzeAufZelle(pdf, tr, med.Autor, mahnlisteSpalteAutor)
	pdf.CellFormat(mahnlisteSpalteAutor, zeilenHoehe, tr(autorZelle), "", 0, "L", false, 0, "")

	strichX := pdf.GetX()
	pdf.CellFormat(40, zeilenHoehe, "", "", 0, "", false, 0, "")
	if med.Barcode != "" {
		if png, err := strichcode.PNGFuerBlatt(med.Barcode, 300, 80); err == nil {
			bildName := "bc_" + med.Barcode
			optionen := gofpdf.ImageOptions{ImageType: "PNG"}
			pdf.RegisterImageOptionsReader(bildName, optionen, bytes.NewReader(png))
			pdf.ImageOptions(bildName, strichX+3, obenY+2.5, 34, 8, false, optionen, 0, "")
		}
		pdf.SetFont(pdfzeichen.SchriftFest, "", 7)
		pdf.SetXY(strichX, obenY+11.5)
		pdf.CellFormat(40, 4, tr(med.Barcode), "", 0, "C", false, 0, "")
		pdf.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	}

	// Die Nummer unter dem Strichcode hat die Position verschoben.
	pdf.SetXY(144, obenY)
	pdf.CellFormat(22, zeilenHoehe, tr(med.FaelligAm), "", 0, "L", false, 0, "")

	// Rot und fett ab der Grenze, an der das Mahnwesen ein Kind unter „Eskaliert“ führt
	// (berechneMahnstufe in frontend/src/lib/components/mahnwesen/mahnungen.js).
	if med.TageUeberfaellig > 14 {
		setzeTinte(pdf, farbeFehler)
		pdf.SetFont(pdfzeichen.Schrift, "B", tabellenSchrift)
	}
	pdf.CellFormat(26, zeilenHoehe, tr(anzahlText(med.TageUeberfaellig, "Tag", "Tage")), "", 1, "R", false, 0, "")
	setzeTinte(pdf, farbeOnSurface)
	pdf.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	zeichneTrennlinie(pdf, farbeOutlineVariant, 0.15, pdf.GetY())
}

// zeichneMahnSeite setzt die Seiten eines Schülers: Kopf, Name und Klasse, die Tabelle seiner
// Bücher und die Fußzeile.
func zeichneMahnSeite(pdf *gofpdf.Fpdf, tr func(string) string, sch MahnlisteSchueler) {
	zeichneBlattTitel(pdf, tr, "Mahnung der Schulbibliothek", fmt.Sprintf("Erstellt am: %s", schulzeit.Jetzt().Format(datumsformat)))

	// Name und Klasse stehen in zwei Kacheln wie die Kennzahlen des Bestellberichts. Der Kopf
	// bleibt so niedrig, dass zehn Bücher auf die erste Seite passen.
	links, breite := satzspiegel(pdf)
	y := pdf.GetY()
	const abstand, hoehe = 4.0, 16.0
	kachelName := (breite - abstand) * 2 / 3
	for _, feld := range []struct {
		beschriftung, wert string
		x, breite          float64
	}{{"Name", sch.Name, links, kachelName}, {"Klasse", sch.Klasse, links + kachelName + abstand, breite - kachelName - abstand}} {
		setzeFuellung(pdf, farbeSurfaceContainerLow)
		pdf.RoundedRect(feld.x, y, feld.breite, hoehe, 2.5, "1234", "F")
		pdf.SetXY(feld.x+2, y+2.5)
		pdf.SetFont(pdfzeichen.Schrift, "", 8.5)
		setzeTinte(pdf, farbeOnSurfaceVariant)
		pdf.CellFormat(feld.breite-4, 4.5, tr(feld.beschriftung), "", 0, "L", false, 0, "")
		pdf.SetXY(feld.x+2, y+7.5)
		pdf.SetFont(pdfzeichen.Schrift, "B", 12)
		setzeTinte(pdf, farbeOnSurface)
		pdf.CellFormat(feld.breite-4, 6.5, tr(pdfzeichen.KuerzeAufZelle(pdf, tr, feld.wert, feld.breite-4)), "", 0, "L", false, 0, "")
	}
	pdf.SetXY(links, y+hoehe)

	pdf.Ln(5)
	pdf.SetFont(pdfzeichen.Schrift, "", 10)
	pdf.Cell(0, 5, tr(aufforderungZurAbgabe(len(sch.Medien))))
	pdf.Ln(6)

	zeichneMahnSpaltenkoepfe(pdf, tr)
	for _, med := range sch.Medien {
		if pdf.GetY()+mahnlisteZeilenHoehe+mahnlisteFussHoehe > mahnlisteSeitenende {
			pdf.AddPage()
			zeichneMahnFortsetzung(pdf, tr, sch)
		}
		zeichneMahnMedienZeile(pdf, tr, med, mahnlisteZeilenHoehe)
	}

	pdf.Ln(10)
	pdf.SetFont(pdfzeichen.Schrift, "", 8.5)
	setzeTinte(pdf, farbeOnSurfaceVariant)
	pdf.Cell(0, 5, tr("Bei Fragen wende dich bitte an das Bibliotheksteam."))
	setzeTinte(pdf, farbeOnSurface)
}

// zeichneMahnSpaltenkoepfe setzt die Köpfe der Tabelle und stellt die Schrift der Zeilen ein.
func zeichneMahnSpaltenkoepfe(pdf *gofpdf.Fpdf, tr func(string) string) {
	zeichneTabellenKopf(pdf, tr, []tabellenSpalte{
		{Breite: 8}, {Breite: mahnlisteSpalteTitel, Kopf: "Buchtitel"}, {Breite: mahnlisteSpalteAutor, Kopf: "Autor"},
		{Breite: 40, Kopf: "Barcode"}, {Breite: 22, Kopf: "Fällig"}, {Breite: 26, Kopf: "Tage überfällig", Rechts: true},
	})
	pdf.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
}

// zeichneMahnFortsetzung beginnt eine Folgeseite: Die Seiten eines Schülers werden einzeln
// ausgeteilt, deshalb nennt jede, wem sie gehört.
func zeichneMahnFortsetzung(pdf *gofpdf.Fpdf, tr func(string) string, sch MahnlisteSchueler) {
	zeile := "Fortsetzung: " + sch.Name
	if sch.Klasse != "" {
		zeile += ", " + sch.Klasse
	}
	pdf.SetFont(pdfzeichen.Schrift, "B", 9)
	pdf.Cell(0, 5, tr(zeile))
	pdf.Ln(8)
	zeichneMahnSpaltenkoepfe(pdf, tr)
}

// ErzeugeMahnliste setzt die Mahnliste auf A4, je Schüler eine Seite und bei mehr als zehn
// Büchern Folgeseiten. Ohne Schüler trägt das Blatt einen Satz, der das sagt.
func ErzeugeMahnliste(schueler []MahnlisteSchueler) ([]byte, error) {
	pdf := pdfzeichen.NewDokument()
	pdf.SetMargins(18, 18, 18)
	pdf.SetAutoPageBreak(true, mahnlisteRandUnten)
	pdf.SetCellMargin(berichtZellRand)
	tr := pdfzeichen.Ersetze

	for _, sch := range schueler {
		pdf.AddPage()
		zeichneMahnSeite(pdf, tr, sch)
	}

	if len(schueler) == 0 {
		pdf.AddPage()
		pdf.SetFont(pdfzeichen.Schrift, "", 12)
		setzeTinte(pdf, farbeOnSurfaceVariant)
		pdf.Cell(0, 10, tr("Keine überfälligen Ausleihen vorhanden."))
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// aufforderungZurAbgabe ist der Satz auf dem Blatt des Kindes. Bei einem einzigen Buch hat er
// eine eigene Form: Mit der Zahl im Satz für mehrere stünde dort „die folgenden 1 Medium".
func aufforderungZurAbgabe(n int) string {
	if n == 1 {
		return "Bitte gib das folgende Medium umgehend in der Schulbibliothek ab."
	}
	return fmt.Sprintf("Bitte gib die folgenden %d Medien umgehend in der Schulbibliothek ab.", n)
}
