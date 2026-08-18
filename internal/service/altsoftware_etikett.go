package service

// Altsoftware druckt auf die Buchetiketten die Mediennummer als Klartext, codiert im
// Strichcode darunter aber eine EAN-13. Gemessen am 18.08.2026 an zwei Büchern
// der Erika-Muster-Schule (Aufdruck 76887 → Scan 7688700012351, Aufdruck 256789
// → Scan 2567890012363) ist der Aufbau:
//
//	[Mediennummer, rechts mit Nullen auf 8 Stellen aufgefüllt]
//	[Altsoftware-Bibliotheksnummer, 3 Stellen (hier 395)]
//	[Stellenzahl der Mediennummer, 1 Stelle]
//	[EAN-13-Prüfziffer]
//
// Die Stellenzahl am Ende macht die Rückrechnung eindeutig: 76887 und 768870
// füllen beide zu "76887000" auf, tragen aber 5 bzw. 6 als vorletzte Ziffer.
// Ohne diese Übersetzung liefe jeder Scan eines Altsoftware-Etiketts ins Leere,
// obwohl das Buch unter seiner Mediennummer längst im System steht.
//
// Die Bibliotheksnummer wird bewusst NICHT geprüft: Sie ist je Schule anders,
// und der eigentliche Wächter gegen Fehldeutungen (z. B. eine gescannte
// Verlags-ISBN) ist die Kombination aus Null-Polsterung, Stellenzahl und
// Prüfziffer — plus der Nachschlag in der Datenbank, der nur bei einem
// tatsächlich existierenden Exemplar eine Aktion auslöst.
func dekodiereAltsoftwareEtikett(scan string) (nummer string, ok bool) {
	if len(scan) != 13 {
		return "", false
	}
	for _, c := range scan {
		if c < '0' || c > '9' {
			return "", false
		}
	}
	if !ean13PruefzifferStimmt(scan) {
		return "", false
	}

	payload := scan[:12]
	laenge := int(payload[11] - '0')
	if laenge < 1 || laenge > 8 {
		return "", false
	}
	nummer = payload[:laenge]
	if nummer[0] == '0' {
		return "", false
	}
	// Zwischen Mediennummer und Bibliotheksnummer steht ausschließlich Polsterung.
	for i := laenge; i < 8; i++ {
		if payload[i] != '0' {
			return "", false
		}
	}
	return nummer, true
}

// ean13PruefzifferStimmt prüft die Standard-EAN-13-Prüfziffer (Gewichte 1/3).
func ean13PruefzifferStimmt(scan string) bool {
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
