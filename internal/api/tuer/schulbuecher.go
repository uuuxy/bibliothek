package tuer

import (
	"bibliothek/internal/pdf"
	"bibliothek/internal/repository"
)

// SchulbuecherAus füllt die Zeilen eines Blatts aus den Zeilen der Abfrage: dieselben Bücher und
// Zahlen wie auf dem Bildschirm.
func SchulbuecherAus(titel []repository.LernmittelTitel) []pdf.Schulbuch {
	zeilen := make([]pdf.Schulbuch, 0, len(titel))
	for _, buch := range titel {
		var auflagen []pdf.SchulbuchAuflage
		for _, auflage := range buch.AuflagenBestand {
			auflagen = append(auflagen, pdf.SchulbuchAuflage{
				Auflage: auflage.Auflage, Erscheinungsjahr: auflage.Erscheinungsjahr, Gesamt: auflage.Gesamt,
			})
		}
		zeilen = append(zeilen, pdf.Schulbuch{
			Titel: buch.Titel, Autor: buch.Autor, Fach: buch.Fach, CoverURL: buch.CoverURL, ISBN: buch.ISBN,
			JahrgangVon: buch.JahrgangVon, JahrgangBis: buch.JahrgangBis, Zweig: buch.Zweig,
			Gezaehlt: buch.Gezaehlt, Gesamt: buch.Gesamt, Verliehen: buch.Verliehen,
			Verfuegbar: buch.Verfuegbar, ImZulauf: buch.ImZulauf, Auflagen: auflagen,
		})
	}
	return zeilen
}
