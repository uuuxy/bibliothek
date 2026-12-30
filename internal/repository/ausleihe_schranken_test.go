package repository

import "testing"

func TestNameMitKlasse(t *testing.T) {
	for _, fall := range []struct{ klasse, erwartet string }{
		{"06B", "Mia Muster, 06B"},
		{"", "Mia Muster"},
	} {
		if got := NameMitKlasse("Mia", "Muster", fall.klasse); got != fall.erwartet {
			t.Errorf("NameMitKlasse mit Klasse %q = %q, erwartet %q", fall.klasse, got, fall.erwartet)
		}
	}
}
