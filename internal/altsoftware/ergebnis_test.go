package altsoftware

import (
	"errors"
	"testing"
	"time"
)

// Das abgelegte Ergebnis folgt derselben Regel wie der Rückgabewert des Befehls: abgebrochen
// mit Abbruch, vollständig nur ohne Fehler und mit jedem Abgleich.
func TestErgebnisAus(t *testing.T) {
	zeit := time.Date(2027, 1, 18, 12, 0, 0, 0, time.UTC)
	gut := Bericht{Warnungen: 2}
	gut.Bestand.AbgleichOK, gut.Schlagworte.AbgleichOK, gut.Personen.AbgleichOK = true, true, true
	gut.Signaturen.AbgleichOK = true
	gut.Ausleihen.AbgleichOK, gut.Fotos.AbgleichOK = true, true
	gut.Ausgesondert.AbgleichOK, gut.Bestellungen.AbgleichOK, gut.Altdaten.AbgleichOK = true, true, true

	abgebrochen := gut
	abgebrochen.Abbruch = errors.New("beim Bestand: verbindung weg")
	mitFehler := gut
	mitFehler.Fehler = 1
	ohneAbgleich := gut
	ohneAbgleich.Personen.AbgleichOK = false
	ohneFotos := gut
	ohneFotos.Fotos.AbgleichOK = false
	ohneAbgaenge, ohneBestellungen, ohneAltdaten := gut, gut, gut
	ohneAbgaenge.Ausgesondert.AbgleichOK = false
	ohneBestellungen.Bestellungen.AbgleichOK = false
	ohneAltdaten.Altdaten.AbgleichOK = false
	ohneSignaturen := gut
	ohneSignaturen.Signaturen.AbgleichOK = false

	faelle := []struct {
		name string
		b    Bericht
		will Ergebnis
	}{
		{"vollständig", gut, Ergebnis{Zeitpunkt: zeit, Vollstaendig: true, Warnungen: 2, Protokoll: "p.log"}},
		{"abgebrochen", abgebrochen, Ergebnis{Zeitpunkt: zeit, Abgebrochen: true, Warnungen: 2, Protokoll: "p.log"}},
		{"mit Fehler", mitFehler, Ergebnis{Zeitpunkt: zeit, Fehler: 1, Warnungen: 2, Protokoll: "p.log"}},
		{"Abgleich fehlgeschlagen", ohneAbgleich, Ergebnis{Zeitpunkt: zeit, Warnungen: 2, Protokoll: "p.log"}},
		{"Fotos fehlen", ohneFotos, Ergebnis{Zeitpunkt: zeit, Warnungen: 2, Protokoll: "p.log"}},
		{"ausgesonderte Bücher fehlen", ohneAbgaenge, Ergebnis{Zeitpunkt: zeit, Warnungen: 2, Protokoll: "p.log"}},
		{"Bestellungen fehlen", ohneBestellungen, Ergebnis{Zeitpunkt: zeit, Warnungen: 2, Protokoll: "p.log"}},
		{"Altdaten fehlen", ohneAltdaten, Ergebnis{Zeitpunkt: zeit, Warnungen: 2, Protokoll: "p.log"}},
		{"Namen der Signaturen fehlen", ohneSignaturen, Ergebnis{Zeitpunkt: zeit, Warnungen: 2, Protokoll: "p.log"}},
	}
	for _, fall := range faelle {
		if got := ErgebnisAus(fall.b, zeit, "p.log"); got != fall.will {
			t.Errorf("%s: %+v, erwartet %+v", fall.name, got, fall.will)
		}
	}
}
