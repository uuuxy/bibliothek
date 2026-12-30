package katalogdienste

import (
	"unicode/utf8"

	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/repository"
)

// spaltenbreite ist die Breite der Spalten titel, untertitel, autor, verlag, reihe und sprache in
// Zeichen (schema.sql).
const spaltenbreite = 255

// passeInDieSpaltenEin bringt die Angaben in die Form, in der die Datenbank sie speichert, und auf
// die Breite ihrer Spalten; sonst scheiterte das Anlegen des Titels an einer von ihnen. Eine zu
// lange Angabe bleibt draußen. Der Titel wird gekürzt: Die DNB führt bei manchem Buch den Werbetext
// des Verlags als Zusatz zum Titel, und ohne Titel gäbe es das Buch nicht.
func (e *MetadatenErgebnis) passeInDieSpaltenEin() {
	e.Titel = pdfzeichen.KuerzeAufZeichen(repository.TiteltextNormalform(e.Titel), spaltenbreite)
	for _, angabe := range []*string{&e.Untertitel, &e.Autor, &e.Verlag, &e.Reihe, &e.Sprache} {
		*angabe = repository.TiteltextNormalform(*angabe)
		if utf8.RuneCountInString(*angabe) > spaltenbreite {
			*angabe = ""
		}
	}
}
