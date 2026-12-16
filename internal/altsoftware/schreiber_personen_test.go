package altsoftware

import (
	"os"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/uebernahme"
)

func TestKleinOhneRand(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"   ", ""},
		{"TEST@EXAMPLE.COM", "test@example.com"},
		{"  Test@Example.com  ", "test@example.com"},
		{"test@example.com", "test@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := kleinOhneRand(tt.input); got != tt.expected {
				t.Errorf("kleinOhneRand(%q) = %q, erwartet %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestPersonenlaufAusweis(t *testing.T) {
	prot, err := uebernahme.NewProtokoll(t.TempDir()+"/prot.log", "id")
	if err != nil {
		t.Fatalf("NewProtokoll: %v", err)
	}
	t.Cleanup(func() { prot.Schliesse() })

	p := &personenlauf{
		s:                   &schreiber{prot: prot},
		belegteAusweise:     make(map[string]bool),
		verbrauchteAusweise: make(map[string]bool),
	}

	// 1. Regular case: Lesernummer exists and is not used
	l1 := Leser{ID: "1", Lesernummer: "101"}
	if got := p.ausweis(l1); got != "101" {
		t.Errorf("p.ausweis(l1) = %q, erwartet 101", got)
	}
	if !p.belegteAusweise["101"] {
		t.Errorf("101 should be marked as used")
	}

	// 2. Collision case: Lesernummer already used
	l2 := Leser{ID: "2", Lesernummer: "101"}
	if got := p.ausweis(l2); got != "A-2" {
		t.Errorf("p.ausweis(l2) = %q, erwartet A-2 wegen der Kollision", got)
	}
	if !p.belegteAusweise["A-2"] {
		t.Errorf("A-2 should be marked as used")
	}

	// 3. Empty Lesernummer
	l3 := Leser{ID: "3", Lesernummer: ""}
	if got := p.ausweis(l3); got != "A-3" {
		t.Errorf("p.ausweis(l3) = %q, erwartet A-3 bei leerer Lesernummer", got)
	}
	if !p.belegteAusweise["A-3"] {
		t.Errorf("A-3 should be marked as used")
	}
}

func TestPersonenlaufMailadresse(t *testing.T) {
	prot, err := uebernahme.NewProtokoll(t.TempDir()+"/prot.log", "id")
	if err != nil {
		t.Fatalf("NewProtokoll: %v", err)
	}
	t.Cleanup(func() { prot.Schliesse() })

	p := &personenlauf{
		s:            &schreiber{prot: prot},
		belegteMails: make(map[string]bool),
	}

	// 1. Regular case: Email exists and is not used
	l1 := Leser{ID: "1", EMail: "Test@Example.com"}
	if got := p.mailadresse(l1); got != "test@example.com" {
		t.Errorf("p.mailadresse(l1) = %q, erwartet test@example.com", got)
	}
	if !p.belegteMails["test@example.com"] {
		t.Errorf("test@example.com should be marked as used")
	}

	// 2. Collision case: Email already used
	l2 := Leser{ID: "2", EMail: "test@example.com"}
	expected2 := "altsoftware-2@altsoftware.invalid"
	if got := p.mailadresse(l2); got != expected2 {
		t.Errorf("p.mailadresse(l2) = %q, erwartet %q", got, expected2)
	}
	if !p.belegteMails[expected2] {
		t.Errorf("%q should be marked as used", expected2)
	}

	// 3. Empty Email
	l3 := Leser{ID: "3", EMail: ""}
	expected3 := "altsoftware-3@altsoftware.invalid"
	if got := p.mailadresse(l3); got != expected3 {
		t.Errorf("p.mailadresse(l3) = %q, erwartet %q", got, expected3)
	}
	if !p.belegteMails[expected3] {
		t.Errorf("%q should be marked as used", expected3)
	}
}

func TestPersonenlaufAbgangsjahr(t *testing.T) {
	p := &personenlauf{
		s: &schreiber{
			opt: Optionen{Jetzt: time.Date(2026, time.September, 7, 12, 0, 0, 0, time.UTC)},
		},
	}

	// 1. Valid class with calculable year
	l1 := Leser{Klasse: "10R1"}
	jahr, rueckfall := p.abgangsjahr(l1)
	if rueckfall || jahr != 2027 {
		t.Errorf("p.abgangsjahr(l1) = %d, %v, erwartet 2027, false", jahr, rueckfall)
	}

	// 2. Uncalculable class, but ArtAbgegangen: the year of the takeover, no placeholder
	l2 := Leser{Klasse: "Ab", Art: ArtAbgegangen}
	jahr, rueckfall = p.abgangsjahr(l2)
	if rueckfall || jahr != 2026 {
		t.Errorf("p.abgangsjahr(l2) = %d, %v, erwartet 2026, false", jahr, rueckfall)
	}

	// 3. Uncalculable class („Im Ausland“, aus): the application's fallback, marked for the warning
	l3 := Leser{Klasse: "AUS", Art: ArtSchueler}
	jahr, rueckfall = p.abgangsjahr(l3)
	if !rueckfall || jahr != 2031 {
		t.Errorf("p.abgangsjahr(l3) = %d, %v, erwartet 2031, true", jahr, rueckfall)
	}

	// 4. ArtAbgegangen counts the school's calendar day: 23:30 UTC on 31 December is already January in Berlin
	p.s.opt.Jetzt = time.Date(2026, time.December, 31, 23, 30, 0, 0, time.UTC)
	if jahr, _ = p.abgangsjahr(l2); jahr != 2027 {
		t.Errorf("p.abgangsjahr(l2) at New Year = %d, erwartet 2027", jahr)
	}
}

func TestPersonenlaufKuerze(t *testing.T) {
	prot, err := uebernahme.NewProtokoll(t.TempDir()+"/prot.log", "id")
	if err != nil {
		t.Fatalf("NewProtokoll: %v", err)
	}
	t.Cleanup(func() { prot.Schliesse() })

	p := &personenlauf{
		s: &schreiber{prot: prot},
	}

	l := Leser{ID: "1", Lesernummer: "101"}

	// Value within limits
	val1 := "Short"
	if got := p.kuerze(l, "feld", val1, 10); got != val1 {
		t.Errorf("p.kuerze(…) = %q, erwartet %q", got, val1)
	}

	// Value exceeding limits
	val2 := "VeryLongString"
	expected2 := "VeryLongSt"
	if got := p.kuerze(l, "feld", val2, 10); got != expected2 {
		t.Errorf("p.kuerze(…) = %q, erwartet %q", got, expected2)
	}
}

// TestPersonenlaufMailadresse_ProtokollOhneEchteAdresse ist das Gegenstück zum
// Datenschutz-Gate in internal/uebernahme: Dort geht es um den Wert, den Postgres
// meldet, hier um den, den der Lauf selbst hineinschreibt. `altsoftware_import.log` ist
// unverschlüsselt und ohne Frist; die Lesernummer reicht, um die Zeile in der Quelldatei
// wiederzufinden.
func TestPersonenlaufMailadresse_ProtokollOhneEchteAdresse(t *testing.T) {
	pfad := t.TempDir() + "/prot.log"
	prot, err := uebernahme.NewProtokoll(pfad, "altsoftware_id")
	if err != nil {
		t.Fatalf("NewProtokoll: %v", err)
	}

	p := &personenlauf{s: &schreiber{prot: prot}, belegteMails: make(map[string]bool)}

	adresse := "erika.mustermann@musterschule.example"
	// Erste Person belegt die Adresse, die zweite kollidiert damit.
	p.mailadresse(Leser{ID: "1", Lesernummer: "A-4711", EMail: adresse})
	p.mailadresse(Leser{ID: "2", Lesernummer: "A-4712", EMail: adresse})
	prot.Schliesse()

	roh, err := os.ReadFile(pfad)
	if err != nil {
		t.Fatalf("Protokoll lesen: %v", err)
	}
	inhalt := string(roh)

	if strings.Contains(inhalt, adresse) {
		t.Errorf("die echte Adresse steht im Protokoll:\n%s", inhalt)
	}
	if strings.Contains(inhalt, "mustermann") {
		t.Errorf("ein Bestandteil der Adresse steht im Protokoll:\n%s", inhalt)
	}
	// Die Zeile muss reparierbar bleiben: Quell-ID und Lesernummer gehören hinein.
	for _, erwartet := range []string{"altsoftware_id=2", "A-4712", "bereits vergeben"} {
		if !strings.Contains(inhalt, erwartet) {
			t.Errorf("Protokollzeile nennt %q nicht: %s", erwartet, inhalt)
		}
	}
}
