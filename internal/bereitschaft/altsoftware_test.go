package bereitschaft

import (
	"strings"
	"testing"
	"time"

	"bibliothek/internal/altsoftware"
)

// Das Ergebnis der Übernahme aus der bisherigen Bibliothekssoftware ist eine Woche lang ein Befund: abgebrochen und
// unvollständig kritisch, mit Warnungen eine Warnung. Danach steht es als erledigt da, mit dem
// Ergebnis in Worten; nie gelaufen ist in Ordnung.
func TestPruefeAltsoftwareUebernahme(t *testing.T) {
	jetzt := time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC)
	vorZweiTagen := jetzt.Add(-48 * time.Hour)
	const protokoll = "altsoftware_import.log"
	faelle := []struct {
		name  string
		e     *altsoftware.Ergebnis
		stufe string
		muss  []string
	}{
		{"nie gelaufen", nil, StufeOK, []string{"Keine Übernahme aus der bisherigen Bibliothekssoftware verzeichnet"}},
		{"abgebrochen", &altsoftware.Ergebnis{Zeitpunkt: vorZweiTagen, Abgebrochen: true, Fehler: 1200, Protokoll: protokoll},
			StufeKritisch, []string{"am 18.01.2027 13:00 ist abgebrochen; das Protokoll nennt 1.200 Fehler und 0 Warnungen", protokoll}},
		{"unvollständig", &altsoftware.Ergebnis{Zeitpunkt: vorZweiTagen, Fehler: 1003, Warnungen: 5, Protokoll: protokoll},
			StufeKritisch, []string{"ist unvollständig; das Protokoll nennt 1.003 Fehler und 5 Warnungen", protokoll}},
		{"vollständig mit Warnungen", &altsoftware.Ergebnis{Zeitpunkt: vorZweiTagen, Vollstaendig: true, Warnungen: 3812, Protokoll: protokoll},
			StufeWarnung, []string{"ist vollständig, mit 3.812 Warnungen", protokoll}},
		{"vollständig ohne Warnung", &altsoftware.Ergebnis{Zeitpunkt: vorZweiTagen, Vollstaendig: true, Protokoll: protokoll},
			StufeOK, []string{"ist vollständig, ohne Warnung"}},
		{"genau eine Woche her: noch ein Befund", &altsoftware.Ergebnis{Zeitpunkt: jetzt.Add(-altsoftwareBefundDauer), Fehler: 1, Protokoll: protokoll},
			StufeKritisch, []string{"unvollständig"}},
		{"länger als eine Woche her: erledigt", &altsoftware.Ergebnis{Zeitpunkt: jetzt.Add(-8 * 24 * time.Hour), Fehler: 1003, Warnungen: 2004, Protokoll: protokoll},
			StufeOK, []string{"Letzte Übernahme am 12.01.2027 13:00: unvollständig, 1.003 Fehler und 2.004 Warnungen"}},
	}
	for _, fall := range faelle {
		t.Run(fall.name, func(t *testing.T) {
			b := pruefeAltsoftwareUebernahme(Lage{Jetzt: jetzt, AltsoftwareUebernahme: fall.e})
			if b.Bereich != "Übernahme aus der bisherigen Bibliothekssoftware" || b.Stufe != fall.stufe {
				t.Errorf("Befund %+v, erwartet Bereich Übernahme aus der bisherigen Bibliothekssoftware mit Stufe %q", b, fall.stufe)
			}
			text := b.Befund + " " + b.Abhilfe
			for _, muss := range fall.muss {
				if !strings.Contains(text, muss) {
					t.Errorf("Befund ohne %q: %+v", muss, b)
				}
			}
			if b.Stufe != StufeOK && (b.Folge == "" || b.Abhilfe == "") {
				t.Errorf("Befund ohne Folge oder Abhilfe: %+v", b)
			}
		})
	}
}
