package bereitschaft

import (
	"fmt"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/schulzeit"
)

// altsoftwareBefundDauer ist die Zeit, in der die Selbstprüfung das Ergebnis der letzten
// Übernahme aus der bisherigen Bibliothekssoftware als Befund nennt und die Alarm-Mail es meldet. Danach steht es als erledigt
// da: Eine Übernahme, die die Schule mit einigen fehlenden Datensätzen hingenommen hat, soll
// nicht jeden Tag für immer kritisch melden. Das Protokoll am Server bleibt.
const altsoftwareBefundDauer = 7 * 24 * time.Hour

// pruefeAltsoftwareUebernahme beurteilt das Ergebnis, das die Übernahme nach dem schreibenden Lauf
// ablegt (altsoftware.Ergebnis). Ohne diesen Befund erführe die Alarm-Mail nichts von einer
// abgebrochenen oder unvollständigen Übernahme.
func pruefeAltsoftwareUebernahme(l Lage) Befund {
	b := Befund{Bereich: "Übernahme aus der bisherigen Bibliothekssoftware"}
	if l.AltsoftwareUnlesbar {
		b.Stufe = StufeWarnung
		b.Befund = "Das Ergebnis der letzten Übernahme ist nicht lesbar, nicht geprüft"
		b.Folge = "Unklar, ob bei der Übernahme etwas gefehlt hat"
		b.Abhilfe = abhilfeDBNeuLaden
		return b
	}
	e := l.AltsoftwareUebernahme
	if e == nil {
		b.Stufe = StufeOK
		b.Befund = "Keine Übernahme aus der bisherigen Bibliothekssoftware verzeichnet"
		return b
	}
	am := e.Zeitpunkt.In(schulzeit.Zone()).Format("02.01.2006 15:04")
	// Der Lauf im Programm hält sein Protokoll nur im Speicher.
	protokoll := "Das Protokoll zeigt die Seite der Übernahme bis zum nächsten Neustart des Programms."
	if e.Protokoll != "" {
		protokoll = fmt.Sprintf("Das Protokoll %s liegt im Verzeichnis, in dem der Befehl lief.", e.Protokoll)
	}
	if l.Jetzt.Sub(e.Zeitpunkt) > altsoftwareBefundDauer {
		b.Stufe = StufeOK
		b.Befund = fmt.Sprintf("Letzte Übernahme am %s: %s", am, altsoftwareZusammenfassung(e.Abgebrochen, e.Vollstaendig, e.Fehler, e.Warnungen))
		return b
	}
	switch {
	case e.Abgebrochen:
		b.Stufe = StufeKritisch
		b.Befund = fmt.Sprintf("Die Übernahme am %s ist abgebrochen; das Protokoll nennt %s Fehler und %s", am, betrag.Ganzzahl(e.Fehler), warnungenText(e.Warnungen))
		b.Folge = "Aus der bisherigen Bibliothekssoftware ist nichts angekommen: Ein abgebrochener Lauf schreibt nichts"
		b.Abhilfe = protokoll + " Die Ursache steht in der Ausgabe des Laufs und im Protokoll; danach die Übernahme neu starten"
	case !e.Vollstaendig:
		b.Stufe = StufeKritisch
		b.Befund = fmt.Sprintf("Die Übernahme am %s ist unvollständig; das Protokoll nennt %s Fehler und %s", am, betrag.Ganzzahl(e.Fehler), warnungenText(e.Warnungen))
		b.Folge = "Nicht jeder Datensatz aus der bisherigen Bibliothekssoftware ist angekommen"
		b.Abhilfe = protokoll + " Es nennt jeden fehlenden Datensatz mit seiner Kennung aus der bisherigen Bibliothekssoftware"
	case e.Warnungen > 0:
		b.Stufe = StufeWarnung
		b.Befund = fmt.Sprintf("Die Übernahme am %s ist vollständig, mit %s Warnungen im Protokoll", am, betrag.Ganzzahl(e.Warnungen))
		b.Folge = "Jeder Datensatz ist angekommen; die Warnungen nennen, was dabei angepasst wurde, etwa eine ungültige ISBN"
		b.Abhilfe = protokoll
	default:
		b.Stufe = StufeOK
		b.Befund = fmt.Sprintf("Die Übernahme am %s ist vollständig, ohne Warnung", am)
	}
	return b
}

// altsoftwareZusammenfassung nennt das Ergebnis in wenigen Worten, für die Zeit nach dem Befund.
func altsoftwareZusammenfassung(abgebrochen, vollstaendig bool, fehler, warnungen int) string {
	switch {
	case abgebrochen:
		return fmt.Sprintf("abgebrochen, %s Fehler und %s", betrag.Ganzzahl(fehler), warnungenText(warnungen))
	case !vollstaendig:
		return fmt.Sprintf("unvollständig, %s Fehler und %s", betrag.Ganzzahl(fehler), warnungenText(warnungen))
	}
	return "vollständig, " + warnungenText(warnungen)
}

// warnungenText nennt die Zahl mit der Einzahl bei eins: „1 Warnung“, sonst „2 Warnungen“.
func warnungenText(n int) string {
	if n == 1 {
		return "1 Warnung"
	}
	return betrag.Ganzzahl(n) + " Warnungen"
}
