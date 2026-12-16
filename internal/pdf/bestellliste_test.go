package pdf

import (
	"fmt"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
)

// Titel, Autor und ISBN stehen gekürzt da, sobald sie gedruckt breiter wären als ihre Spalte:
// gofpdf druckt Überlanges über die Nachbarzelle. „Fundamente der Mathematik 8 Gymnasium Hessen"
// ist gedruckt breiter als die Spalte des Titels. Jede Seite mit Zeilen trägt die Spaltenköpfe.
func TestBestellliste_TextBleibtInSeinerSpalteUndKoepfeAufJederSeite(t *testing.T) {
	bedarf := []BestelllistenZeile{
		{Titel: "Fundamente der Mathematik 8 Gymnasium Hessen", Autor: "Annegret Müller-Lüdenscheidt, Bernd Kollege",
			ISBN: "978-3-06-040322-6", Bedarf: 1, Bestand: 2, Menge: 1001},
		{Titel: strings.Repeat("W", 60), Autor: strings.Repeat("M", 30), ISBN: strings.Repeat("9", 40), Bedarf: 1, Bestand: 2, Menge: 1002},
		{Titel: "Kurz", Autor: "A. Utor", ISBN: "978", Bedarf: 1, Bestand: 2, Menge: 1003},
	}
	for i := 0; i < 60; i++ {
		bedarf = append(bedarf, BestelllistenZeile{Titel: fmt.Sprintf("Füllzeile %d", i), Menge: 2000 + i})
	}
	roh, err := ErzeugeBestellliste(bedarf)
	if err != nil {
		t.Fatal(err)
	}

	texte := pdftest.TexteInReihenfolge(t, roh)
	gekuerzt := map[string]bool{}
	for stelle, text := range texte {
		for _, b := range bedarf[:3] {
			if text != fmt.Sprint(b.Menge) {
				continue
			}
			// Vor der Menge stehen Titel, Autor, ISBN, Bedarf und Bestand der Zeile.
			titel, autor, isbn := texte[stelle-5], texte[stelle-4], texte[stelle-3]
			pdftest.InSpalte(t, titel, b.Titel, tabellenSchrift, bestelllistenSpalten[0].Breite-2*berichtZellRand)
			pdftest.InSpalte(t, autor, b.Autor, tabellenSchrift, bestelllistenSpalten[1].Breite-2*berichtZellRand)
			pdftest.InSpalte(t, isbn, b.ISBN, tabellenSchrift, bestelllistenSpalten[2].Breite-2*berichtZellRand)
			gekuerzt[text] = titel != b.Titel || autor != b.Autor || isbn != b.ISBN
		}
	}
	if erwartet := map[string]bool{"1001": true, "1002": true, "1003": false}; fmt.Sprint(gekuerzt) != fmt.Sprint(erwartet) {
		t.Errorf("gekürzt: %v\nerwartet: %v", gekuerzt, erwartet)
	}

	seiten := pdftest.TexteJeSeite(t, roh)
	if len(seiten) < 2 {
		t.Fatalf("%d Seiten, erwartet mindestens zwei", len(seiten))
	}
	for i, seite := range seiten {
		koepfe := false
		for _, text := range seite {
			koepfe = koepfe || text == "Buchtitel"
		}
		if !koepfe {
			t.Errorf("Seite %d trägt keine Spaltenköpfe", i+1)
		}
	}
}
