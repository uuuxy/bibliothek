package main

import (
	"testing"
	"time"

	"bibliothek/internal/altsoftware"

	"github.com/google/go-cmp/cmp"
)

// Was der Aufruf entscheidet, steht im Paket: Wer es einspielt, trifft keine Entscheidung mehr.
func TestAngabenTragenDieEntscheidungenDesAufrufs(t *testing.T) {
	erstellt := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	s := schalter{
		keinStandort: werteliste{"Hörbuch"}, gruppen: werteliste{"Probegruppe=Schüler"},
		vermerke: werteliste{"Musterkreis=schultraeger"}, spenden: werteliste{"901", "902"},
		hinweise: true, keinHinweis: werteliste{"verliehen an", "Frau "},
	}
	want := altsoftware.PaketAngaben{
		Erstellt: erstellt, KeinStandort: []string{"Hörbuch"},
		Gruppen:  altsoftware.Gruppenzuordnung{"Probegruppe": "Schüler"},
		Vermerke: altsoftware.Vermerkzuordnung{"Musterkreis": "schultraeger"},
		Spenden:  []string{"901", "902"}, Hinweise: true, KeinHinweis: []string{"verliehen an", "Frau "},
	}
	got, err := s.angaben(erstellt)
	if err != nil {
		t.Fatalf("angaben: %v", err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Angaben (-erwartet +ist):\n%s", diff)
	}
}

// Ein falscher Schalter hält an, bevor der Etikettendruck Minuten kostet.
func TestAngabenLehnenFalscheSchalterAb(t *testing.T) {
	for name, s := range map[string]schalter{
		"Gruppe ohne Art":              {gruppen: werteliste{"Probegruppe"}},
		"Vermerk mit fremdem Topf":     {vermerke: werteliste{"Musterkreis=kreis"}},
		"Spende ohne Nummer":           {spenden: werteliste{"Spende"}},
		"Ausnahme ohne -hinweise":      {keinHinweis: werteliste{"verliehen an"}},
		"Ausnahme ohne Textstelle":     {hinweise: true, keinHinweis: werteliste{""}},
		"Ausnahme nur aus Leerzeichen": {hinweise: true, keinHinweis: werteliste{" "}},
	} {
		if _, err := s.angaben(time.Now()); err == nil {
			t.Errorf("%s: angaben() ohne Fehler", name)
		}
	}
}
