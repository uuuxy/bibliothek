package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"

	"github.com/phpdave11/gofpdf"
)

// MahnbriefVorlage ist, was auf allen Briefen eines Drucks gleich steht. Betreff und Text
// gehen an die Eltern, BetreffVolljaehrig und TextVolljaehrig an einen volljährigen Schüler
// selbst. Betreff und Text kennen die Platzhalter {{.Vorname}}, {{.Nachname}} und {{.Frist}},
// der Text dazu {{.BuchListe}}.
type MahnbriefVorlage struct {
	Betreff            string
	Text               string
	BetreffVolljaehrig string
	TextVolljaehrig    string
}

// texteFuer liefert Betreff und Text für den Brief an e.
func (v MahnbriefVorlage) texteFuer(e MahnbriefEmpfaenger) (betreff, text string) {
	if e.Volljaehrig {
		return v.BetreffVolljaehrig, v.TextVolljaehrig
	}
	return v.Betreff, v.Text
}

// MahnbriefBuch ist ein Buch auf dem Mahnbrief.
type MahnbriefBuch struct {
	Titel            string
	Barcode          string
	AusgeliehenAm    time.Time
	Frist            time.Time
	TageUeberfaellig int
}

// MahnbriefEmpfaenger ist ein Schüler mit seinen Büchern über der Frist und der Anschrift für
// das Fensterkuvert. Einen volljährigen Schüler schreibt der Brief selbst an, sonst seine Eltern.
type MahnbriefEmpfaenger struct {
	Vorname     string
	Nachname    string
	Strasse     string
	Hausnummer  string
	PLZ         string
	Ort         string
	Volljaehrig bool
	Buecher     []MahnbriefBuch
}

// mahnbriefSpalten zeigt den Barcode als Bild und als Nummer, damit das Buch bei der Rückgabe vom
// Brief gescannt werden kann.
var mahnbriefSpalten = []tabellenSpalte{
	{Breite: 81, Kopf: "Titel", Umbrechen: true}, {Breite: strichcodeBreite, Kopf: "Barcode", Strichcode: true},
	{Breite: 24, Kopf: "Ausgeliehen"}, {Breite: 24, Kopf: "Tage überfällig", Rechts: true},
}

// mahnbriefAnschrift baut das Fensterfeld. Fehlt die Anschrift, steht das im Feld: Eine leere
// Zeile sähe aus wie ein Druckfehler, so ist zu sehen, welcher Brief über das Kind oder die
// Klassenleitung geht.
func mahnbriefAnschrift(e MahnbriefEmpfaenger) []string {
	name := fmt.Sprintf("Eltern von %s %s", e.Vorname, e.Nachname)
	if e.Volljaehrig {
		name = strings.TrimSpace(e.Vorname + " " + e.Nachname)
	}
	return briefAnschrift([]string{name}, StrasseMitNummer(e.Strasse, e.Hausnummer), e.PLZ, e.Ort)
}

// platzhalterBuchListe steht in der Vorlage für die Tabelle der gemahnten Bücher.
const platzhalterBuchListe = "{{.BuchListe}}"

// zeichneMahnbrief setzt den Brief eines Schülers auf die eben begonnene Seite: Anschrift, Betreff,
// Text und die Tabelle seiner Bücher über der Frist.
func zeichneMahnbrief(pdf *gofpdf.Fpdf, tr func(string) string, e MahnbriefEmpfaenger, v MahnbriefVorlage, schule SchuleInfo) {
	// {{.Frist}} ist die älteste Rückgabefrist der gemahnten Bücher; je Buch steht die
	// eigene Überschreitung in der Tabelle.
	aeltesteFrist := schulzeit.Jetzt()
	for _, b := range e.Buecher {
		if b.Frist.Before(aeltesteFrist) {
			aeltesteFrist = b.Frist
		}
	}
	ersetzer := strings.NewReplacer(
		"{{.Vorname}}", e.Vorname,
		"{{.Nachname}}", e.Nachname,
		"{{.Frist}}", aeltesteFrist.In(schulzeit.Zone()).Format(datumsformat),
	)

	// In der Betreffzeile hat die Tabelle keinen Platz; ein dort eingetragenes
	// {{.BuchListe}} fällt weg, statt wörtlich im Brief zu stehen.
	betreff, text := v.texteFuer(e)
	betreff = strings.TrimSpace(strings.ReplaceAll(ersetzer.Replace(betreff), platzhalterBuchListe, ""))
	zeichneBriefkopf(pdf, tr, briefKopf{
		Schule: schule, Datum: schulzeit.Jetzt(), Anschrift: mahnbriefAnschrift(e), Betreff: betreff,
	})

	// Die Tabelle ersetzt das erste {{.BuchListe}}; der Text danach wird gedruckt, weitere
	// Vorkommen fallen weg.
	teile := strings.SplitN(ersetzer.Replace(text), platzhalterBuchListe, 2)
	zeichneBriefText(pdf, tr, teile[0])
	pdf.Ln(4)
	t := tabelle{spalten: mahnbriefSpalten}
	t.beginne(pdf, tr)
	for _, b := range e.Buecher {
		t.zeichneZeile(pdf, tr, textZellen(b.Titel, b.Barcode,
			b.AusgeliehenAm.In(schulzeit.Zone()).Format(datumsformat), anzahlText(b.TageUeberfaellig, "Tag", "Tage"))...)
	}
	if len(teile) > 1 {
		pdf.Ln(6)
		zeichneBriefText(pdf, tr, strings.ReplaceAll(teile[1], platzhalterBuchListe, ""))
	}
}

// ErzeugeMahnbriefe setzt je Schüler einen Brief in ein PDF. Ein Brief, der nicht auf eine
// Seite passt, läuft auf Folgeseiten weiter.
func ErzeugeMahnbriefe(briefe []MahnbriefEmpfaenger, v MahnbriefVorlage, schule SchuleInfo) ([]byte, error) {
	pdf := newBlatt()
	tr := pdfzeichen.Ersetze
	for _, e := range briefe {
		erste := beginneBlattFuer(pdf, tr, strings.TrimSpace(e.Vorname+" "+e.Nachname))
		zeichneMahnbrief(pdf, tr, e, v, schule)
		zeichneBriefFuss(pdf, tr, erste)
	}
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
