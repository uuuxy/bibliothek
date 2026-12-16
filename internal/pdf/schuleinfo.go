package pdf

// SchuleInfo sind Name und Anschrift der Schule für den Kopf der Briefe; die Tür liest sie bei
// jeder Anfrage aus den Einstellungen.
type SchuleInfo struct {
	Name    string
	Strasse string
	PLZ     string
	Ort     string
}

// Absenderzeile liefert den Absender in einer Zeile, wie er über dem Fensterfeld steht.
func (s SchuleInfo) Absenderzeile() string {
	if s.Name == "" {
		return "Schulbibliothek"
	}
	if anschrift := s.Anschriftzeile(); anschrift != "" {
		return s.Name + " · " + anschrift
	}
	return s.Name
}

// Kopfname liefert den Namen im Kopf eines Blatts; ohne eingetragenen Namen steht dort, was auch
// die Absenderzeile nennt.
func (s SchuleInfo) Kopfname() string {
	if s.Name == "" {
		return "Schulbibliothek"
	}
	return s.Name
}

// Anschriftzeile liefert Straße, Postleitzahl und Ort für die Zeile unter dem Namen im Kopf,
// damit der Name dort nicht zweimal steht; ohne Straße oder Ort bleibt sie leer.
func (s SchuleInfo) Anschriftzeile() string {
	if s.Strasse == "" || s.Ort == "" {
		return ""
	}
	return s.Strasse + " · " + s.PLZ + " " + s.Ort
}

// ortDatum liefert "Ort, den TT.MM.JJJJ" für die Datumszeile; ohne Ort nur das Datum.
func (s SchuleInfo) ortDatum(datum string) string {
	if s.Ort == "" {
		return datum
	}
	return s.Ort + ", den " + datum
}
