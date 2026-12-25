package pdf

import (
	"bytes"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/pdfzeichen"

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

// mahnlisteTitel steht über und unter jedem Blatt der Mahnliste.
const mahnlisteTitel = "Mahnung der Schulbibliothek"

// mahnlisteSpalten lässt unter der letzten Zeile Platz für den Satz, an wen man sich wendet.
var mahnlisteSpalten = []tabellenSpalte{
	{Breite: 8, Cover: true}, {Breite: 52, Kopf: "Titel", Umbrechen: true}, {Breite: 25, Kopf: "Autor", Umbrechen: true},
	{Breite: strichcodeBreite, Kopf: "Barcode", Strichcode: true}, {Breite: 20, Kopf: "Fällig"},
	{Breite: 24, Kopf: "Tage überfällig", Rechts: true},
}

// zeichneMahnSeite setzt die Seiten eines Schülers: Kopf, Name und Klasse, die Tabelle seiner
// Bücher und der Satz darunter.
func zeichneMahnSeite(pdf *gofpdf.Fpdf, tr func(string) string, schule SchuleInfo, sch MahnlisteSchueler) {
	zeichneBlattKopf(pdf, tr, schule, mahnlisteTitel, "")
	zeichneLeserKacheln(pdf, tr, sch.Name, "Klasse", sch.Klasse)
	pdf.SetFont(pdfzeichen.Schrift, "", 10)
	pdf.Cell(0, 5, tr(aufforderungZurAbgabe(len(sch.Medien))))
	pdf.Ln(6)

	t := tabelle{spalten: mahnlisteSpalten, darunter: 8}
	t.beginne(pdf, tr)
	for _, med := range sch.Medien {
		zellen := textZellen(med.CoverURL, med.Titel, med.Autor, med.Barcode, med.FaelligAm, anzahlText(med.TageUeberfaellig, "Tag", "Tage"))
		// Rot und fett ab der Grenze, an der das Mahnwesen ein Kind unter „Eskaliert“ führt
		// (berechneMahnstufe in frontend/src/lib/components/mahnwesen/mahnungen.js).
		zellen[len(zellen)-1].Warnung = med.TageUeberfaellig > 14
		t.zeichneZeile(pdf, tr, zellen...)
	}
	zeichneHinweis(pdf, tr, "Bei Fragen wende dich bitte an das Bibliotheksteam.")
}

// ErzeugeMahnliste setzt die Mahnliste auf A4, je Schüler ein Blatt. Ohne Schüler trägt das Blatt
// einen Satz, der das sagt.
func ErzeugeMahnliste(schueler []MahnlisteSchueler, schule SchuleInfo) ([]byte, error) {
	pdf := newBlatt()
	tr := pdfzeichen.Ersetze

	for _, sch := range schueler {
		erste := beginneBlattFuer(pdf, tr, nameMitKlasse(sch.Name, sch.Klasse))
		zeichneMahnSeite(pdf, tr, schule, sch)
		zeichneBlattFuss(pdf, tr, erste, fussMitTag(mahnlisteTitel))
	}

	if len(schueler) == 0 {
		pdf.AddPage()
		zeichneBlattKopf(pdf, tr, schule, mahnlisteTitel, "")
		zeichneLeerSatz(pdf, tr, "Keine überfälligen Ausleihen vorhanden.")
		zeichneBlattFuss(pdf, tr, 1, fussMitTag(mahnlisteTitel))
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
	return "Bitte gib die folgenden " + betrag.Ganzzahl(n) + " Medien umgehend in der Schulbibliothek ab."
}
