// Package altetikett rechnet zwischen dem Strichcode und dem Aufdruck eines Etiketts aus der bisherigen
// Bibliothekssoftware um.
//
// Gedruckt steht darauf die kurze Mediennummer, der Strichcode darunter codiert eine EAN-13, hier an
// zwei erfundenen Nummern (Aufdruck 76887, Scan 7688700012351; Aufdruck 234567, Scan 2345670012365):
//
//	[Mediennummer, rechts mit Nullen auf 8 Stellen aufgefüllt]
//	[Bibliotheksnummer aus der bisherigen Bibliothekssoftware, 3 Stellen (hier 123)]
//	[Stellenzahl der Mediennummer, 1 Stelle]
//	[EAN-13-Prüfziffer]
//
// Die Stellenzahl am Ende macht die Rückrechnung eindeutig: 76887 und 768870 füllen beide zu
// "76887000" auf, tragen aber 5 und 6 als vorletzte Ziffer.
//
// Gespeichert, gescannt und in Balken gedruckt wird der Strichcode. Bildschirm und Papier nennen den
// Aufdruck: Er steht auf dem Buch.
package altetikett

import "strings"

// nummerMaxStellen ist die Zahl der Stellen, auf die das Etikett die Mediennummer auffüllt.
const nummerMaxStellen = 8

// aufdruckMaxStellen ist die längste Nummer, die Bildschirm und Papier statt des Strichcodes nennen. Auf
// sieben oder acht Stellen rechnet sich etwa jede neunte EAN vom Hersteller zurück (ISBN, DVD, Spiel); sie
// steht ganz auf der Packung, und eine Million Medien zählt keine Schule.
const aufdruckMaxStellen = 6

// Aufdruck liefert die Nummer, die ein Mensch auf dem Etikett liest: bei einem Etikett aus der bisherigen
// Bibliothekssoftware die Mediennummer, sonst den Barcode selbst.
func Aufdruck(barcode string) string {
	nummer, ok := Dekodiere(barcode)
	if !ok || len(nummer) > aufdruckMaxStellen {
		return barcode
	}
	return nummer
}

// GescannteNummer ist Aufdruck für einen Scan, zu dem es vielleicht kein Buch gibt: Eine ISBN vom Verlag
// bleibt immer ganz. Im Bestand kann auch eine kurze Nummer mit 978 beginnen.
func GescannteNummer(scan string) string {
	if strings.HasPrefix(scan, "978") || strings.HasPrefix(scan, "979") {
		return scan
	}
	return Aufdruck(scan)
}

// Bereich liefert den kleinsten und den größten Strichcode, auf dessen Etikett die Nummer gedruckt sein
// kann, denn die Bibliotheksnummer kennt nur der Bestand. Dazwischen liegt auch 768870 zu 76887; wer
// sucht, vergleicht den Aufdruck der Treffer. ok ist false, wenn kein Etikett eine solche Nummer trägt.
func Bereich(nummer string) (von, bis string, ok bool) {
	if nummer == "" || len(nummer) > aufdruckMaxStellen || nummer[0] == '0' || strings.Trim(nummer, "0123456789") != "" {
		return "", "", false
	}
	aufgefuellt := nummer + strings.Repeat("0", nummerMaxStellen-len(nummer))
	return aufgefuellt + "00000", aufgefuellt + "99999", true
}

// Dekodiere rechnet aus dem Strichcode eines Etiketts die Mediennummer zurück. ok ist false, wenn der
// Scan kein solches Etikett ist.
//
// Die Bibliotheksnummer wird nicht geprüft, weil sie je Schule anders ist. Gegen Fehldeutungen
// (etwa eine gescannte ISBN des Verlags) schützen Polsterung, Stellenzahl und Prüfziffer und
// dazu der Nachschlag in der Datenbank, der nur bei einem vorhandenen Exemplar etwas auslöst.
func Dekodiere(scan string) (nummer string, ok bool) {
	if len(scan) != 13 {
		return "", false
	}
	for _, c := range scan {
		if c < '0' || c > '9' {
			return "", false
		}
	}
	if !istPruefzifferRichtig(scan) {
		return "", false
	}

	daten := scan[:12]
	laenge := int(daten[11] - '0')
	if laenge < 1 || laenge > nummerMaxStellen {
		return "", false
	}
	nummer = daten[:laenge]
	if nummer[0] == '0' {
		return "", false
	}
	// Zwischen Mediennummer und Bibliotheksnummer steht ausschließlich Polsterung.
	for i := laenge; i < nummerMaxStellen; i++ {
		if daten[i] != '0' {
			return "", false
		}
	}
	return nummer, true
}

// istPruefzifferRichtig prüft die Prüfziffer einer EAN-13 (Gewichte 1 und 3).
func istPruefzifferRichtig(scan string) bool {
	summe := 0
	for i := 0; i < 12; i++ {
		ziffer := int(scan[i] - '0')
		if i%2 == 1 {
			ziffer *= 3
		}
		summe += ziffer
	}
	erwartet := (10 - summe%10) % 10
	return int(scan[12]-'0') == erwartet
}
