package system

import (
	"testing"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/service"
)

// Was fehlt, zählt die Seite als fehlend, auch eine frühere Ausleihe: Sonst stünde da „unvollständig“, und
// keine Zeile sagte, woran es liegt.
func TestPaketErgebnisZaehltFehlendeAusleihen(t *testing.T) {
	var b altsoftware.Bericht
	b.Ausleihen.QuellAusleihen, b.Ausleihen.Geschrieben = 10, 8
	b.Ausleihen.QuellFrueher, b.Ausleihen.Frueher = 20, 17
	form := paketErgebnis(&service.UebernahmeErgebnis{Bericht: b})
	if form.Ausleihen != 8 || form.AusleihenFrueher != 17 || form.AusleihenFehlen != 5 {
		t.Errorf("Ausleihen %d, frühere %d, fehlend %d; erwartet 8, 17, 5", form.Ausleihen, form.AusleihenFrueher, form.AusleihenFehlen)
	}
}

func TestMeldungBelegteDatenbank_AnzahlenMitPunkt(t *testing.T) {
	const erwartet = "Im Programm stehen schon 4.200 Titel, 15.700 Exemplare, 1.250 Schüler und 3.100 Ausleihen. " +
		"Die Übernahme braucht ein leeres Programm."
	f := &altsoftware.BelegteDatenbankFehler{Titel: 4200, Exemplare: 15700, Schueler: 1250, Ausleihen: 3100}
	if got := meldungBelegteDatenbank(f); got != erwartet {
		t.Errorf("meldungBelegteDatenbank() = %q, erwartet %q", got, erwartet)
	}
}
