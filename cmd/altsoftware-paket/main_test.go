package main

import (
	"errors"
	"slices"
	"testing"
	"time"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/altsoftwareexcel"

	"github.com/google/go-cmp/cmp"
)

// Was der Aufruf entscheidet, steht im Paket: Wer es einspielt, trifft keine Entscheidung mehr.
func TestAngabenTragenDieEntscheidungenDesAufrufs(t *testing.T) {
	erstellt := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	s := schalter{
		keinStandort: werteliste{"Hörbuch"}, gruppen: werteliste{"Probegruppe=Schüler"},
		vermerke: werteliste{"Musterkreis=schultraeger"}, spenden: werteliste{"901", "902"},
		hinweise: true, keinHinweis: werteliste{"verliehen an", "Frau "}, kuerzel: true, schuelerMail: true, telefon: true,
	}
	want := altsoftware.PaketAngaben{
		Erstellt: erstellt, KeinStandort: []string{"Hörbuch"},
		Gruppen:  altsoftware.Gruppenzuordnung{"Probegruppe": "Schüler"},
		Vermerke: altsoftware.Vermerkzuordnung{"Musterkreis": "schultraeger"},
		Spenden:  []string{"901", "902"}, Hinweise: true, KeinHinweis: []string{"verliehen an", "Frau "},
		Kuerzel: true, SchuelerMail: true, Telefon: true,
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

// probemappe trägt nur die genannten Tabellen.
type probemappe struct {
	name     string
	tabellen []string
}

func (p probemappe) HatTabelle(name string) bool { return slices.Contains(p.tabellen, name) }

func (p probemappe) Lese(name string) (altsoftwareexcel.Tabelle, error) {
	return altsoftwareexcel.Tabelle{}, errors.New(p.name + ": " + name)
}

// Die Schule lieferte ihre Tabellen auf zwei Mappen verteilt. Steht eine in beiden, gilt die zuerst
// genannte; fehlt sie in allen, meldet es die erste.
func TestMappenLesenAusDerErstenMitDerTabelle(t *testing.T) {
	m := mappen{probemappe{"eins", []string{"Titel", "Verleih"}}, probemappe{"zwei", []string{"Reihe", "Verleih"}}}
	for tabelle, want := range map[string]string{
		"Titel": "eins: Titel", "Reihe": "zwei: Reihe", "Verleih": "eins: Verleih", "Sprache": "eins: Sprache",
	} {
		if _, err := m.Lese(tabelle); err == nil || err.Error() != want {
			t.Errorf("Lese(%s) = %v, erwartet %s", tabelle, err, want)
		}
	}
	for tabelle, want := range map[string]bool{"Titel": true, "Reihe": true, "Sprache": false} {
		if got := m.HatTabelle(tabelle); got != want {
			t.Errorf("HatTabelle(%s) = %t, erwartet %t", tabelle, got, want)
		}
	}
}
