package altsoftware

import (
	"io"
	"strings"
)

// Fremdnummern sind Barcodes, die die bisherige Bibliothekssoftware nicht in seinen Stammdaten führt.
//
// Der Schülerausweis trägt den verschlüsselten Leserbarcode der bisherigen Bibliothekssoftware: B und elf Ziffern (hier das
// erfundene Beispiel `B12345678901`), darunter die Nummer der Bibliothek und die des Lesers
// (`[1234] 56`). Die bisherige Bibliothekssoftware speichert ihn nicht, sondern rechnet ihn beim Druck; die Liste kommt aus
// dem Etikettendruck „Barcode – Leser“ (docs/SCRIPTS.md, Abschnitt 1). Gemessen ist die Form, die
// Nummern echter Karten stehen nicht im Repository. Die Übernahme liest beide Zuordnungen in der
// Form der Tabellen aus der bisherigen Bibliothekssoftware:
//
//	FremdLeserNummer (FremdNummer Text(255), Leser Long)          → Ausweis → Leser
//	FremdBarcode     (Buchungsnummer Long, Exemplarnummer Text(50)) → Exemplar → Barcode
//
// Ohne sie wäre der Import blind für die Etiketten, die tatsächlich gescannt werden. In der bisherigen Bibliothekssoftware
// selbst sind beide Tabellen an der Schule leer, wie im Backup von 2010.
//
// Deshalb sind die beiden Dateien beim Einlesen optional — aber wenn sie da sind, gewinnen
// sie gegen die eigenen Nummern der bisherigen Bibliothekssoftware.

// leseAusweisnummern liest `FremdLeserNummer` als Leser-Buchungsnummer → Ausweisnummer.
//
// Die Tabelle ist von Haus aus in der anderen Richtung geführt (eine Person kann mehrere
// Karten haben, etwa nach einem Verlust). Für den Import zählt die umgekehrte Richtung:
// Welche Nummer schreiben wir dieser Person auf den Ausweis? Bei mehreren gewinnt die
// zuletzt gelesene Zeile — die bisherige Bibliothekssoftware hängt neue Karten hinten an — und alle Kandidaten
// stehen in `mehrfach`, damit der Bericht sie nennen kann.
func leseAusweisnummern(r io.Reader) (nummern map[string]string, mehrfach []string, err error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, nil, err
	}
	nummern = make(map[string]string, len(zeilen))
	for _, z := range zeilen {
		leser := strings.TrimSpace(z["Leser"])
		nummer := strings.TrimSpace(z["FremdNummer"])
		if leser == "" || nummer == "" {
			continue
		}
		if _, schonDa := nummern[leser]; schonDa {
			mehrfach = append(mehrfach, leser)
		}
		nummern[leser] = nummer
	}
	return nummern, mehrfach, nil
}

// leseFremdbarcodes liest `FremdBarcode` als Exemplar-Buchungsnummer → Barcode.
//
// Betrifft Exemplare, die ein Ersatzetikett aus fremder Quelle bekommen haben (etwa
// verlagseigene Aufkleber). Steht hier etwas, klebt genau das am Buch — und nicht die
// Exemplarnummer aus der bisherigen Bibliothekssoftware.
func leseFremdbarcodes(r io.Reader) (map[string]string, error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, err
	}
	barcodes := make(map[string]string, len(zeilen))
	for _, z := range zeilen {
		exemplar := strings.TrimSpace(z["Buchungsnummer"])
		barcode := strings.TrimSpace(z["Exemplarnummer"])
		if exemplar == "" || barcode == "" {
			continue
		}
		barcodes[exemplar] = barcode
	}
	return barcodes, nil
}
