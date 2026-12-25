package pdf

import (
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/betrag"
)

// Die Spalten folgen dem Inhalt: Neben einem kurzen Autor steht ein Titel in einer Zeile, der in einer
// festen Spalte umliefe.
func TestBestellliste_SpaltenFolgenDemInhalt(t *testing.T) {
	const titel = "Fundamente der Mathematik 8 Gymnasium Hessen"
	roh := mussDrucken(t)(ErzeugeBestellliste([]BestelllistenZeile{
		{Titel: titel, Autor: "A. Utor", ISBN: "978-3-06-040322-6", Bedarf: 31, Bestand: 22, Menge: 9},
	}, testSchule()))
	texte := pdftest.TexteInReihenfolge(t, roh)

	zeile := []string{titel, "A. Utor", "978-3-06-040322-6", "31", "22", "9"}
	if i := slices.Index(texte, titel); i < 0 || !slices.Equal(texte[i:i+len(zeile)], zeile) {
		t.Errorf("die Zeile %q steht nicht so auf dem Blatt: %q", zeile, texte)
	}
}

// Auch über mehrere Seiten steht jede Zahl unter ihrem Spaltenkopf.
func TestBestellliste_KoepfeAufJederSeite(t *testing.T) {
	var bedarf []BestelllistenZeile
	for i := range 80 {
		bedarf = append(bedarf, BestelllistenZeile{Titel: strings.Repeat("Füllzeile ", 1+i%9), Autor: "Müller-Lüdenscheidt", ISBN: "9783060403226",
			Bedarf: 1000 + i, Bestand: 2000 + i, Menge: 3000 + i})
	}
	seiten := leseBlatt(t, mussDrucken(t)(ErzeugeBestellliste(bedarf, testSchule())))
	if len(seiten) < 2 {
		t.Fatalf("%d Seiten, erwartet mindestens zwei", len(seiten))
	}
	gefunden := 0
	for nr, seite := range seiten {
		for spalte, anfang := range map[string]int{"Bedarf": 1000, "Bestand": 2000, "Menge": 3000} {
			kopf := seite.mussStehen(t, spalte)
			for i := range bedarf {
				if g, da := seite.finde(betrag.Ganzzahl(anfang + i)); da {
					gefunden++
					if !fast(g.rechts(), kopf.rechts()) || g.y <= kopf.y {
						t.Errorf("Seite %d: %s endet bei %.1f mm, der Kopf %q bei %.1f", nr+1, g.text, g.rechts(), spalte, kopf.rechts())
					}
				}
			}
		}
	}
	if gefunden != 3*len(bedarf) {
		t.Errorf("%d Zahlen auf dem Blatt, erwartet %d", gefunden, 3*len(bedarf))
	}
}
