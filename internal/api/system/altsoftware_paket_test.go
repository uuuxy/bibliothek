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
