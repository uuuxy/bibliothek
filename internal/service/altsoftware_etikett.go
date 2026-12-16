package service

// dekodiereAltsoftwareEtikett rechnet aus dem Strichcode eines Etiketts von der bisherigen Bibliothekssoftware die
// Mediennummer zurück. Die bisherige Bibliothekssoftware druckt sie als Klartext, codiert im Strichcode darunter aber
// eine EAN-13, hier an zwei erfundenen Nummern (Aufdruck 76887, Scan 7688700012351; Aufdruck
// 234567, Scan 2345670012365):
//
//	[Mediennummer, rechts mit Nullen auf 8 Stellen aufgefüllt]
//	[Bibliotheksnummer aus der bisherigen Bibliothekssoftware, 3 Stellen (hier 123)]
//	[Stellenzahl der Mediennummer, 1 Stelle]
//	[EAN-13-Prüfziffer]
//
// Die Stellenzahl am Ende macht die Rückrechnung eindeutig: 76887 und 768870 füllen beide zu
// "76887000" auf, tragen aber 5 und 6 als vorletzte Ziffer.
//
// Die Bibliotheksnummer wird nicht geprüft, weil sie je Schule anders ist. Gegen Fehldeutungen
// (etwa eine gescannte ISBN des Verlags) schützen Polsterung, Stellenzahl und Prüfziffer und
// dazu der Nachschlag in der Datenbank, der nur bei einem vorhandenen Exemplar etwas auslöst.
func dekodiereAltsoftwareEtikett(scan string) (nummer string, ok bool) {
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
	if laenge < 1 || laenge > 8 {
		return "", false
	}
	nummer = daten[:laenge]
	if nummer[0] == '0' {
		return "", false
	}
	// Zwischen Mediennummer und Bibliotheksnummer steht ausschließlich Polsterung.
	for i := laenge; i < 8; i++ {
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
