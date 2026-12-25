package pdf

import (
	"bytes"

	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"
)

// Zettel liegt auf einem zurückgelegten Stapel: oben groß, für wen er ist, darunter das Buch und die
// Angaben dazu.
type Zettel struct {
	Fuer   string
	Titel  string
	Zeilen []string
}

// ErzeugeZettel druckt je Zettel ein Blatt. Leere Angaben fallen weg.
func ErzeugeZettel(zettel []Zettel, schule SchuleInfo) ([]byte, error) {
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	p.SetTitle(tr("Zettel"), true)
	setze := func(schnitt string, groesse, zeile, abstand float64, texte ...string) {
		p.SetFont(pdfzeichen.Schrift, schnitt, groesse)
		for _, text := range texte {
			if text != "" {
				p.MultiCell(blattBreite, zeile, tr(text), "", "L", false)
			}
		}
		p.Ln(abstand)
	}
	for _, z := range zettel {
		erste := beginneBlattFuer(p, tr, z.Fuer)
		zeichneSchulkopf(p, tr, schule, schule.ortDatum(schulzeit.Jetzt().Format(datumsformat)))
		p.Ln(20)
		setze("B", 44, 18.5, 10, z.Fuer)
		setze("B", 20, 9, 6, z.Titel)
		setze("", 13, 7, 0, z.Zeilen...)
		zeichneBriefFuss(p, tr, erste)
	}

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
