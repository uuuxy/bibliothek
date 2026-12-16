package altsoftware

import (
	"io"
	"io/fs"
	"strings"
)

// Die Angaben zum Titel, für die das Programm kein Feld hat. Sie stehen bei den Angaben zur Herkunft
// (buecher_titel.erweiterte_eigenschaften): Die Übernahme läuft einmal, und was dabei wegfiele, stünde
// danach nur noch in der bisherigen Bibliothekssoftware.

// titelangaben nennt die Spalten der Tabelle Titel und den Schlüssel, unter dem ihr Wert steht.
var titelangaben = []struct{ spalte, schluessel string }{
	{"Annotation", "altsoftware_annotation"},
	{"Umfang", "altsoftware_umfang"},
	{"Beigaben", "altsoftware_beigaben"},
	{"Illustrationsangaben", "altsoftware_illustrationen"},
	{"Altersbeschraenkung", "altsoftware_altersfreigabe"},
	{"Reihenvermerk", "altsoftware_reihenvermerk"},
	{"Ort", "altsoftware_erscheinungsort"},
	{"Fussnote", "altsoftware_fussnote"},
	{"Bemerkung", "altsoftware_bemerkung"},
	{"Rueckgabehinweis", "altsoftware_hinweis"},
	{"DontWopac", "altsoftware_nicht_im_webkatalog"},
}

// titelangabenAus liest die gefüllten Spalten; Absätze der Annotation bleiben Absätze. Eine 0 ist in
// diesen Spalten der leere Wert der bisherigen Bibliothekssoftware.
func titelangabenAus(z map[string]string) map[string]string {
	angaben := map[string]string{}
	for _, a := range titelangaben {
		if wert := freitext(z[a.spalte]); wert != "" && wert != "0" {
			angaben[a.schluessel] = wert
		}
	}
	return angaben
}

// nachschlagewerte sind die Tabellen, auf deren Zeilen der Titel mit einer Nummer zeigt.
var nachschlagewerte = []struct{ spalte, datei, name, schluessel string }{
	{"Reihe", dateiReihe, "Reihe", "altsoftware_reihe"},
	{"Sprache", dateiSprache, "Sprache", "altsoftware_sprache"},
}

// ergaenzeNachschlagewerte setzt Reihe und Sprache als Wort an die Titel. Die Tabellen sind
// freiwillig; ohne sie sagte die Nummer nichts und bleibt weg.
func ergaenzeNachschlagewerte(dateien fs.FS, titel []Titel) error {
	for _, n := range nachschlagewerte {
		if !istVorhanden(dateien, n.datei) {
			continue
		}
		namen, err := mitDatei(dateien, n.datei, func(r io.Reader) (map[string]string, error) {
			return leseNamen(r, n.name)
		})
		if err != nil {
			return err
		}
		for i := range titel {
			if name := namen[titel[i].Nummern[n.spalte]]; name != "" {
				titel[i].Angaben[n.schluessel] = name
			}
		}
	}
	return nil
}

// leseNamen liest eine Nachschlagetabelle als Schlüssel → Wert der Spalte.
func leseNamen(r io.Reader, spalte string) (map[string]string, error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, err
	}
	namen := make(map[string]string, len(zeilen))
	for _, z := range zeilen {
		if id := strings.TrimSpace(z["Buchungsnummer"]); id != "" {
			namen[id] = freitext(z[spalte])
		}
	}
	return namen, nil
}
