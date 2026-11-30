package repository

import "testing"

// Eine Adresse, die es nicht gibt, ist keine: weder für eine Mail noch für die Anmeldung am Mailserver. Am
// Verzeichnisdienst zählt die Kennung.
func TestIstZustellbarUndIstZugangskonto(t *testing.T) {
	for _, f := range []struct {
		email, kennung     string
		zustellbar, zugang bool
	}{
		{"nora@schule.example", "", true, true},
		{"", "", false, false},
		{"  ", " ", false, false},
		{"altsoftware-42@altsoftware.invalid", "", false, false},
		{" Altsoftware-42@Altsoftware.INVALID ", "", false, false},
		{"altsoftware-42@altsoftware.invalid", "NOR", false, true},
		{"", "NOR", false, true},
		{"nora@altsoftware.invalid.example", "", true, true},
	} {
		if got := IstZustellbar(f.email); got != f.zustellbar {
			t.Errorf("IstZustellbar(%q) = %t, erwartet %t", f.email, got, f.zustellbar)
		}
		if got := IstZugangskonto(f.email, f.kennung); got != f.zugang {
			t.Errorf("IstZugangskonto(%q, %q) = %t, erwartet %t", f.email, f.kennung, got, f.zugang)
		}
	}
}
