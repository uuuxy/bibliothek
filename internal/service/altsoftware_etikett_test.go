package service

import "testing"

// Die beiden Referenzfälle sind ECHTE Scans aus der Schulbibliothek (18.08.2026),
// keine konstruierten Werte — die Regel muss genau diese Messungen erklären.
func TestDekodiereAltsoftwareEtikett(t *testing.T) {
	faelle := []struct {
		scan   string
		nummer string
		ok     bool
		grund  string
	}{
		{"7688700012351", "76887", true, "echter Scan, 5-stellige Mediennummer"},
		{"2567890012363", "256789", true, "echter Scan, 6-stellige Mediennummer"},
		{"7688700012352", "", false, "falsche EAN-Prüfziffer"},
		{"9783464034408", "", false, "Verlags-ISBN (echt, gültige EAN): Stellenzahl 0 → kein Etikett"},
		{"768870001235", "", false, "nur 12 Stellen"},
		{"76887000123568", "", false, "14 Stellen"},
		{"B12345678901", "", false, "Schülerausweis-Herstellernummer, keine reine Zahl"},
		{"7688710012358", "", false, "Polsterung verletzt: Ziffer im Null-Bereich (EAN selbst gültig)"},
		{"7688700012306", "", false, "Stellenzahl 0 ist unzulässig (EAN selbst gültig)"},
		{"0896800012356", "", false, "Mediennummer mit führender Null (EAN selbst gültig)"},
		{"", "", false, "leer"},
	}
	for _, f := range faelle {
		nummer, ok := dekodiereAltsoftwareEtikett(f.scan)
		if ok != f.ok || nummer != f.nummer {
			t.Errorf("%s (%q): got (%q, %v), erwartet (%q, %v)", f.grund, f.scan, nummer, ok, f.nummer, f.ok)
		}
	}
}
