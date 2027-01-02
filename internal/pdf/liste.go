package pdf

import (
	"bytes"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// Liste ist eine Liste, wie die Oberfläche sie gerade zeigt, für das Papier: die Mahnliste, der
// Fehlbestand einer Inventur, die Bücherliste. Auswahl, Reihenfolge und Wortlaut kommen von dort;
// hier steht, wie sie aussieht.
type Liste struct {
	Titel string
	// Nebenzeile nennt den Ausschnitt, etwa die Klasse und die Zahl der Einträge: Ohne sie sähe ein
	// Teil der Liste aus wie die ganze.
	Nebenzeile string
	// Kennzahlen stehen als Kacheln über der Tabelle.
	Kennzahlen []Kennzahl
	Spalten    []ListenSpalte
	Zeilen     []ListenZeile
}

// ListenArt sagt, wie eine Spalte ihre Werte setzt.
type ListenArt string

const (
	// ListenText läuft in seiner Spalte um.
	ListenText ListenArt = ""
	// ListenEinzeilig gibt der Spalte die Breite ihres längsten Werts.
	ListenEinzeilig ListenArt = "einzeilig"
	// ListenZahl steht einzeilig am rechten Rand.
	ListenZahl ListenArt = "zahl"
	// ListenFrist steht einzeilig, in einer überfälligen Zeile fett und rot.
	ListenFrist ListenArt = "frist"
	// ListenKaestchen druckt ein leeres Kästchen zum Abhaken mit dem Stift.
	ListenKaestchen ListenArt = "kaestchen"
)

// ListenSpalte ist eine Spalte mit ihrem Kopf.
type ListenSpalte struct {
	Kopf string
	Art  ListenArt
}

// ListenZeile trägt einen Wert je Spalte oder, mit Gruppe, eine Zwischenüberschrift über die ganze
// Breite.
type ListenZeile struct {
	Gruppe       string
	Zellen       []string
	Ueberfaellig bool
	// Summe setzt die Zeile fett.
	Summe bool
}

// ErzeugeListe setzt die Liste mit dem Kopf der Schule. Die Spalten teilen sich die Breite nach ihrem
// Inhalt.
func ErzeugeListe(l Liste, schule SchuleInfo) ([]byte, error) {
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	p.AddPage()
	zeichneBlattKopf(p, tr, schule, l.Titel, l.Nebenzeile)
	if len(l.Kennzahlen) > 0 {
		zeichneKennzahlen(p, tr, l.Kennzahlen)
	}
	zeichneListe(p, tr, l)
	zeichneBlattFuss(p, tr, 1, fussMitTag(l.Titel))

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func zeichneListe(p *gofpdf.Fpdf, tr func(string) string, l Liste) {
	t := tabelle{}
	for _, s := range l.Spalten {
		t.spalten = append(t.spalten, tabellenSpalte{Kopf: s.Kopf, Rechts: s.Art == ListenZahl,
			Kaestchen: s.Art == ListenKaestchen, Umbrechen: s.Art == ListenText})
	}
	zeilen := make([][]tabellenZelle, 0, len(l.Zeilen))
	for _, z := range l.Zeilen {
		if z.Gruppe == "" {
			zeilen = append(zeilen, l.zellen(z))
		}
	}
	if len(zeilen) == 0 {
		zeichneLeerSatz(p, tr, "Keine Einträge.")
		return
	}
	t, _ = t.passeSpaltenAn(p, tr, zeilen, blattBreite)
	t.beginne(p, tr)
	for _, z := range l.Zeilen {
		if z.Gruppe != "" {
			var danach []tabellenZelle
			if len(zeilen) > 0 {
				danach = zeilen[0]
			}
			t.zeichneGruppe(p, tr, z.Gruppe, danach)
			continue
		}
		t.zeichneZeile(p, tr, zeilen[0]...)
		zeilen = zeilen[1:]
	}
}

// zellen sind die Werte einer Zeile; fehlt einer am Ende, bleibt seine Spalte leer.
func (l Liste) zellen(z ListenZeile) []tabellenZelle {
	zellen := make([]tabellenZelle, len(l.Spalten))
	for i, s := range l.Spalten {
		if i < len(z.Zellen) {
			zellen[i] = tabellenZelle{Text: z.Zellen[i], Fett: z.Summe, Warnung: z.Ueberfaellig && s.Art == ListenFrist}
		}
	}
	return zellen
}
