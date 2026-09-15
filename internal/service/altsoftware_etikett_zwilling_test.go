package service

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Zwei Rückrechnungen eines Altsoftware-Etiketts, eine Wahrheit.
//
// Online rechnet der Server ein 13-stelliges Altsoftware-Etikett auf die Exemplarnummer zurück
// (dekodiereAltsoftwareEtikett). Ohne Netz muss der Theken-Rechner dasselbe tun
// (frontend/src/lib/altsoftwareEtikett.js) und die Nummer dann in der Barcode-Liste nachschlagen:
// Die Liste führt nur die Nummern, und auf dem Server tragen 30.658 von 34.777 Exemplaren die
// nackte Nummer (Rasterdurchgang 15.09.2026, OFFEN.md 5.15). Rechneten die beiden Seiten
// verschieden, gälte ein Buch offline als unklar, das online gebucht wird — oder umgekehrt.
//
// Beide Seiten lesen dieselben Fälle. Dieser Test prüft die Go-Seite und dass der Vitest die
// Datei wirklich einliest; der Vitest prüft die JavaScript-Seite.
func TestAltsoftwareEtikett_GoUndJavaScriptTeilenDiePrueffaelle(t *testing.T) {
	const faelleDatei = "../../frontend/src/lib/altsoftwareEtikett.faelle.json"
	roh, err := os.ReadFile(faelleDatei)
	if err != nil {
		t.Fatalf("Prüffälle lesen: %v", err)
	}
	var pruefung struct {
		Faelle []struct {
			Scan   string  `json:"scan"`
			Nummer *string `json:"nummer"`
			Fall   string  `json:"fall"`
		} `json:"faelle"`
	}
	if err := json.Unmarshal(roh, &pruefung); err != nil {
		t.Fatalf("Prüffälle: %v", err)
	}
	gueltig, ungueltig := 0, 0
	for _, f := range pruefung.Faelle {
		nummer, ok := dekodiereAltsoftwareEtikett(f.Scan)
		if f.Nummer == nil {
			ungueltig++
			if ok {
				t.Errorf("%s: %q ergibt %q, erwartet kein Etikett", f.Fall, f.Scan, nummer)
			}
			continue
		}
		gueltig++
		if !ok || nummer != *f.Nummer {
			t.Errorf("%s: %q ergibt %q (%v), erwartet %q", f.Fall, f.Scan, nummer, ok, *f.Nummer)
		}
	}
	if gueltig < 5 || ungueltig < 5 {
		t.Fatalf("%d gültige und %d ungültige Fälle — zu wenige, um beide Seiten zu binden", gueltig, ungueltig)
	}

	vitest, err := os.ReadFile("../../frontend/src/lib/altsoftwareEtikett.test.js")
	if err != nil {
		t.Fatalf("Vitest lesen: %v", err)
	}
	if !strings.Contains(string(vitest), "./altsoftwareEtikett.faelle.json") {
		t.Error("altsoftwareEtikett.test.js liest die gemeinsamen Prüffälle nicht mehr ein — dann prüft nur noch die Go-Seite")
	}
}
