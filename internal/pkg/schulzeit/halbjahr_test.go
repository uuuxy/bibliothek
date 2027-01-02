package schulzeit

import (
	"testing"
	"time"
)

// Die Stichtage sind der 15.3. und der 15.9., die der Bestandskartei. Geprüft wird an den
// Rändern: Dort entscheidet sich, ob ein Abgang vom 15.9. noch in den Nachweis gehört, den die
// Schule an diesem Tag ausdruckt.
func TestHalbjahr_Raender(t *testing.T) {
	faelle := []struct {
		tag      string
		von, bis string
	}{
		{"2026-09-17", "2026-09-16", "2027-03-15"}, // im Winterhalbjahr
		{"2026-09-16", "2026-09-16", "2027-03-15"}, // erster Tag
		{"2026-09-15", "2026-03-16", "2026-09-15"}, // Stichtag gehört noch zum Sommerhalbjahr
		{"2026-03-16", "2026-03-16", "2026-09-15"},
		{"2026-03-15", "2025-09-16", "2026-03-15"}, // Jahreswechsel rückwärts
		{"2026-01-07", "2025-09-16", "2026-03-15"},
		{"2026-12-31", "2026-09-16", "2027-03-15"},
	}
	for _, f := range faelle {
		tag, err := time.ParseInLocation("2006-01-02", f.tag, Zone())
		if err != nil {
			t.Fatalf("Testdatum %s: %v", f.tag, err)
		}
		von, bis := Halbjahr(tag)
		if von.Format("2006-01-02") != f.von || bis.Format("2006-01-02") != f.bis {
			t.Errorf("Halbjahr(%s) = %s bis %s, erwartet %s bis %s",
				f.tag, von.Format("2006-01-02"), bis.Format("2006-01-02"), f.von, f.bis)
		}
	}
}

// Das vorige Halbjahr endet am Tag vor dem Beginn des laufenden, auch über den Jahreswechsel und
// am ersten Tag eines Halbjahres.
func TestVorigesHalbjahr_Raender(t *testing.T) {
	faelle := []struct {
		tag      string
		von, bis string
	}{
		{"2026-10-29", "2026-03-16", "2026-09-15"},
		{"2026-09-16", "2026-03-16", "2026-09-15"}, // erster Tag des Winterhalbjahres
		{"2026-09-15", "2025-09-16", "2026-03-15"}, // letzter Tag des Sommerhalbjahres
		{"2027-01-10", "2026-03-16", "2026-09-15"}, // nach dem Jahreswechsel
		{"2027-03-15", "2026-03-16", "2026-09-15"},
		{"2027-03-16", "2026-09-16", "2027-03-15"},
	}
	for _, f := range faelle {
		tag, err := time.ParseInLocation("2006-01-02", f.tag, Zone())
		if err != nil {
			t.Fatalf("Testdatum %s: %v", f.tag, err)
		}
		von, bis := VorigesHalbjahr(tag)
		if von.Format("2006-01-02") != f.von || bis.Format("2006-01-02") != f.bis {
			t.Errorf("VorigesHalbjahr(%s) = %s bis %s, erwartet %s bis %s",
				f.tag, von.Format("2006-01-02"), bis.Format("2006-01-02"), f.von, f.bis)
		}
	}
}

// Der Nachweis gehört zu dem Stichtag, der am nächsten liegt: Der Ausdruck am Tag danach deckt noch das
// Halbjahr ab, das am Stichtag endete.
func TestNachweisBeginn_GehoertZumNaechstenStichtag(t *testing.T) {
	faelle := []struct{ tag, beginn string }{
		{"2027-03-15", "2026-09-16"}, // am Stichtag
		{"2027-03-16", "2026-09-16"}, // am Tag danach
		{"2027-06-10", "2026-09-16"}, // der 15.3. liegt näher als der 15.9.
		{"2027-06-20", "2027-03-16"},
		{"2027-09-15", "2027-03-16"},
		{"2027-09-16", "2027-03-16"},
		{"2026-12-10", "2026-03-16"}, // der 15.9. liegt näher als der 15.3.
		{"2026-12-20", "2026-09-16"},
		{"2027-01-02", "2026-09-16"}, // über den Jahreswechsel
	}
	for _, f := range faelle {
		tag, err := time.ParseInLocation("2006-01-02", f.tag, Zone())
		if err != nil {
			t.Fatalf("Testdatum %s: %v", f.tag, err)
		}
		if beginn := NachweisBeginn(tag.Add(10 * time.Hour)).Format("2006-01-02"); beginn != f.beginn {
			t.Errorf("NachweisBeginn(%s) = %s, erwartet %s", f.tag, beginn, f.beginn)
		}
	}
}

// Am selben Tag beginnt der Nachweis immer gleich: Sonst zeigten Seite und Blatt in der Mitte zwischen
// zwei Stichtagen verschiedene Halbjahre, je nach Uhrzeit.
func TestNachweisBeginn_HaengtNichtAnDerUhrzeit(t *testing.T) {
	for tag := time.Date(2026, time.January, 1, 0, 0, 0, 0, Zone()); tag.Year() < 2029; tag = tag.AddDate(0, 0, 1) {
		morgens, abends := NachweisBeginn(tag), NachweisBeginn(TagesEnde(tag))
		if !morgens.Equal(abends) {
			t.Errorf("am %s beginnt er morgens am %s, abends am %s", tag.Format("2006-01-02"),
				morgens.Format("2006-01-02"), abends.Format("2006-01-02"))
		}
	}
}
