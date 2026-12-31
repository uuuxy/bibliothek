package altetikett

import "testing"

// Aufbau und Prüfziffer des Etiketts aus der bisherigen Bibliothekssoftware; die Nummern sind erfunden.
func TestDekodiere(t *testing.T) {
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
		nummer, ok := Dekodiere(f.scan)
		if ok != f.ok || nummer != f.nummer {
			t.Errorf("%s (%q) = (%q, %v), erwartet (%q, %v)", f.grund, f.scan, nummer, ok, f.nummer, f.ok)
		}
	}
}

// Der Aufdruck ist die kurze Nummer eines alten Etiketts; jede andere Nummer bleibt, wie sie ist: neue
// Buchnummern, LMF-Etiketten, Geräte, Ausweise und eine ISBN.
func TestAufdruck(t *testing.T) {
	for barcode, want := range map[string]string{
		"7688700012351":         "76887",
		"7688700012368":         "768870",
		"76887":                 "76887",
		"B-00123":               "B-00123",
		"LMF-9783060158423-001": "LMF-9783060158423-001",
		"G-IPAD-01":             "G-IPAD-01",
		"A-10003":               "A-10003",
		"B12345678901":          "B12345678901",
		"9783464034408":         "9783464034408",
		"AUTO-17":               "AUTO-17",
		"":                      "",
	} {
		if got := Aufdruck(barcode); got != want {
			t.Errorf("Aufdruck(%q) = %q, erwartet %q", barcode, got, want)
		}
	}
}

// Ein Scan ohne Buch: Die ISBN bleibt ganz, auch wenn sie sich zurückrechnet; sonst gilt der Aufdruck.
func TestGescannteNummer(t *testing.T) {
	for scan, want := range map[string]string{
		"9783100012357": "9783100012357",
		"9791000012353": "9791000012353",
		"7688700012351": "76887",
		"97831":         "97831",
		"B-00100":       "B-00100",
	} {
		if got := GescannteNummer(scan); got != want {
			t.Errorf("GescannteNummer(%q) = %q, erwartet %q", scan, got, want)
		}
	}
	if got := Aufdruck("9791000012353"); got != "97910" {
		t.Errorf("Aufdruck = %q: Der Fall mit 979 prüft nichts, wenn sich die Nummer nicht zurückrechnet", got)
	}
}

// Jeder Strichcode liegt im Bereich seines Aufdrucks, und was kein Etikett tragen kann, hat keinen.
func TestBereich(t *testing.T) {
	for _, strichcode := range []string{"7688700012351", "7688700012368", "2345670012365", "7000000012310", "7688700045656"} {
		von, bis, ok := Bereich(Aufdruck(strichcode))
		if !ok || strichcode < von || strichcode > bis {
			t.Errorf("Bereich(%q) = %q bis %q (%v), %q liegt nicht darin", Aufdruck(strichcode), von, bis, ok, strichcode)
		}
	}
	for _, nummer := range []string{"", "0", "0808", "1234567", "7688700012351", "76887a", "B-76887", "76 887", "-1", "７"} {
		if von, bis, ok := Bereich(nummer); ok {
			t.Errorf("Bereich(%q) = %q bis %q, erwartet keinen", nummer, von, bis)
		}
	}
}
