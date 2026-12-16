package altsoftware

import (
	"strings"
	"testing"
)

// Jede Nummer aus der Tabelle Stati der bisherigen Bibliothekssoftware hat ihren Zustand. Vertauscht, stünde ein bestelltes
// Buch als verfügbar im Katalog oder ein Buch aus dem Regal im Wareneingang.
func TestZustandAus(t *testing.T) {
	faelle := []struct {
		status    string
		verliehen bool
		erwartet  exemplarzustand
	}{
		{"1", false, exemplarzustand{}},
		{"2", false, exemplarzustand{}},
		{"", false, exemplarzustand{}},
		{"3", false, exemplarzustand{Bestellt: true, Notiz: "In der bisherigen Bibliothekssoftware bestellt"}},
		{"7", false, exemplarzustand{Bestellt: true, Notiz: "In der bisherigen Bibliothekssoftware bestellt"}},
		{"4", false, exemplarzustand{Gesperrt: true, Notiz: "In der bisherigen Bibliothekssoftware: Präsenzbestand"}},
		{"5", false, exemplarzustand{Gesperrt: true, Notiz: "In der bisherigen Bibliothekssoftware: Reparatur"}},
		{"6", false, exemplarzustand{Gesperrt: true, Notiz: "In der bisherigen Bibliothekssoftware: in Bearbeitung"}},
		{"8", false, exemplarzustand{Gesperrt: true, Notiz: "In der bisherigen Bibliothekssoftware: nicht auffindbar"}},
		{"9", false, exemplarzustand{Gesperrt: true, Notiz: "In der bisherigen Bibliothekssoftware: bedingter Präsenzbestand"}},
		{"0", false, exemplarzustand{Gesperrt: true, Unbekannt: true, Notiz: "In der bisherigen Bibliothekssoftware: Status 0"}},
		// Das Buch liegt beim Leser, was immer der Status sagt.
		{"8", true, exemplarzustand{}},
		{"3", true, exemplarzustand{}},
		{"0", true, exemplarzustand{}},
	}
	for _, f := range faelle {
		if got := zustandAus(f.status, f.verliehen); got != f.erwartet {
			t.Errorf("zustandAus(%q, %v) = %+v, erwartet %+v", f.status, f.verliehen, got, f.erwartet)
		}
	}
}

// Ein Exemplar, das die bisherige Bibliothekssoftware nur als Bedarf führt, ist kein Buch und kommt nicht mit; ein
// verliehenes bleibt, sonst fehlte seine Ausleihe.
func TestTrenneBedarf(t *testing.T) {
	exemplare := []Exemplar{
		{ID: "1", Status: "1"}, {ID: "2", Status: "10"}, {ID: "3", Status: "10"}, {ID: "4", Status: "3"},
	}
	behalten, bedarf := trenneBedarf(exemplare, map[string]bool{"3": true})
	if bedarf != 1 || len(behalten) != 3 {
		t.Fatalf("trenneBedarf(…) = %d behalten, %d Bedarf, erwartet 3 und 1", len(behalten), bedarf)
	}
	for _, e := range behalten {
		if e.ID == "2" {
			t.Error("trenneBedarf(…) behält Exemplar 2, erwartet nur den Bedarf ohne Ausleihe entfernt")
		}
	}
}

// Nur eine offene Ausleihe hält ein Exemplar beim Leser; eine zurückgegebene nicht.
func TestVerlieheneExemplare(t *testing.T) {
	verliehen := verlieheneExemplare([]Ausleihe{
		{ExemplarID: "1"}, {ExemplarID: "2", Zurueckgegeben: true},
	})
	if !verliehen["1"] || verliehen["2"] {
		t.Errorf("verlieheneExemplare(…) = %v, erwartet nur Exemplar 1", verliehen)
	}
}

// Die Spalte heißt in der bisherigen Bibliothekssoftware Status; ein falscher Name ließe jedes Exemplar still als verfügbar
// ankommen.
func TestLeseExemplareLiestDenStatus(t *testing.T) {
	exemplare, err := leseExemplare(strings.NewReader(
		"Buchungsnummer,Exemplarnummer,Titel,Status\n1,11,100,3\n2,12,100,8\n"))
	if err != nil {
		t.Fatalf("leseExemplare: %v", err)
	}
	if len(exemplare) != 2 || exemplare[0].Status != "3" || exemplare[1].Status != "8" {
		t.Errorf("leseExemplare(…) = %+v, erwartet Status 3 und 8", exemplare)
	}
}
