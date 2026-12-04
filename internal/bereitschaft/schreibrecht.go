package bereitschaft

import "strings"

// Schreibprobe ist das Ergebnis einer Probe in einem Ordner des Servers: Er legt dort eine Datei
// an und löscht sie wieder. Ordner ist der absolute Pfad im Container, Grund leer heißt
// beschreibbar.
type Schreibprobe struct {
	Ordner string
	Grund  string
}

// pruefeSchreibrecht beurteilt, ob der Server in seine Ordner schreiben darf. Gehört ein Ordner
// root, während das Programm als appuser läuft, scheitert sonst jedes Cover still im
// Hintergrund, und die Sicherung fiele erst einen Tag später als zu alt auf.
func pruefeSchreibrecht(l Lage) Befund {
	b := Befund{Bereich: "Schreibrecht in den Ordnern"}
	if l.SchreibprobeCover == nil || l.SchreibprobeBackups == nil {
		b.Stufe = StufeWarnung
		b.Befund = "Nicht erhoben"
		b.Folge = "Unklar, ob sich Cover und Backups ablegen lassen"
		b.Abhilfe = "Die Seite neu laden; die Probe läuft bei jedem Aufruf"
		return b
	}
	var gesperrt, ordner, folgen []string
	if p := l.SchreibprobeCover; p.Grund != "" {
		gesperrt = append(gesperrt, p.Ordner+" ("+p.Grund+")")
		ordner = append(ordner, p.Ordner)
		folgen = append(folgen, "Kein Cover lässt sich holen oder hochladen.")
	}
	// Bei abgeschalteter Sicherung bleibt der Ordner leer; ein Mangel dort wäre kein Befund.
	if p := l.SchreibprobeBackups; p.Grund != "" && !l.SicherungAus {
		gesperrt = append(gesperrt, p.Ordner+" ("+p.Grund+")")
		ordner = append(ordner, p.Ordner)
		folgen = append(folgen, "Die nächtliche Sicherung scheitert.")
	}
	if len(gesperrt) == 0 {
		b.Stufe = StufeOK
		b.Befund = "Der Server darf in seine Ordner schreiben"
		return b
	}
	b.Stufe = StufeKritisch
	b.Befund = "Der Server darf nicht schreiben in " + strings.Join(gesperrt, " und ")
	b.Folge = strings.Join(folgen, " ")
	b.Abhilfe = "Die Ordner dem Benutzer übertragen, unter dem das Programm läuft, etwa mit " +
		"docker exec -u 0 bibliothek-backend chown -R appuser:appuser " + strings.Join(ordner, " ") +
		". Ein Neustart ist nicht nötig."
	return b
}
