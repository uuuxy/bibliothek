package pdf

import (
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/schulzeit"
)

// BestelllistenZeile ist eine Zeile der Bestellliste: ein Titel mit Bedarf, Bestand und der
// Menge, die fehlt.
type BestelllistenZeile struct {
	Titel   string
	Autor   string
	ISBN    string
	Bedarf  int
	Bestand int
	Menge   int
}

// ErzeugeBestellliste setzt den Bestellbedarf als Liste, in der Folge der Eingabe.
func ErzeugeBestellliste(zeilen []BestelllistenZeile, schule SchuleInfo) ([]byte, error) {
	l := Liste{
		Titel: "Bestellliste", Nebenzeile: "Stand: " + schulzeit.Jetzt().Format("15:04 Uhr"),
		Spalten: []ListenSpalte{
			{Kopf: "Titel"}, {Kopf: "Autor"}, {Kopf: "ISBN", Art: ListenEinzeilig},
			{Kopf: "Bedarf", Art: ListenZahl}, {Kopf: "Bestand", Art: ListenZahl}, {Kopf: "Menge", Art: ListenZahl},
		},
		Zeilen: make([]ListenZeile, 0, len(zeilen)),
	}
	for _, z := range zeilen {
		l.Zeilen = append(l.Zeilen, ListenZeile{Zellen: []string{
			z.Titel, z.Autor, z.ISBN, betrag.Ganzzahl(z.Bedarf), betrag.Ganzzahl(z.Bestand), betrag.Ganzzahl(z.Menge)}})
	}
	return ErzeugeListe(l, schule)
}
