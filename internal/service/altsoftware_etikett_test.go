package service

import "testing"

// Aufbau und Prüfziffer des Etiketts aus der bisherigen Bibliothekssoftware; die Nummern sind erfunden.
func TestDekodiereAltsoftwareEtikett(t *testing.T) {
	faelle := []struct {
		scan   string
		nummer string
		ok     bool
		grund  string
	}{
		{"7688700012351", "76887", true, "5-stellige Mediennummer"},
		{"2345670012365", "234567", true, "6-stellige Mediennummer"},
		{"7688700012352", "", false, "falsche EAN-Prüfziffer"},
		{"9783464034408", "", false, "Verlags-ISBN (echt, gültige EAN): Stellenzahl 0 → kein Etikett"},
		{"768870001235", "", false, "nur 12 Stellen"},
		{"76887000123518", "", false, "14 Stellen"},
		{"B12345678901", "", false, "Schülerausweis-Herstellernummer, keine reine Zahl"},
		{"7688710012358", "", false, "Polsterung verletzt: Ziffer im Null-Bereich (EAN selbst gültig)"},
		{"7688700012306", "", false, "Stellenzahl 0 ist unzulässig (EAN selbst gültig)"},
		{"0688700012358", "", false, "Mediennummer mit führender Null (EAN selbst gültig)"},
		{"", "", false, "leer"},
	}
	for _, f := range faelle {
		nummer, ok := dekodiereAltsoftwareEtikett(f.scan)
		if ok != f.ok || nummer != f.nummer {
			t.Errorf("%s (%q) = (%q, %v), erwartet (%q, %v)", f.grund, f.scan, nummer, ok, f.nummer, f.ok)
		}
	}
}
