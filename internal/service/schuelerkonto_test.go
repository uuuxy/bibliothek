package service

import (
	"testing"

	"bibliothek/internal/repository"
)

func TestWaehleSchueler(t *testing.T) {
	kind := func(id, vorname, klasse string) repository.AktiverSchueler {
		return repository.AktiverSchueler{ID: id, Vorname: vorname, Nachname: "Muster", Klasse: klasse}
	}
	faelle := []struct {
		name, vorname, klasse string
		kandidaten            []repository.AktiverSchueler
		want                  string
	}{
		{"gleiche Klasse", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia", "7a")}, "1"},
		{"andere Schreibweise des Vornamens", "Zoë-Marie", "07A", []repository.AktiverSchueler{kind("1", "Zoe Marie", "07A")}, "1"},
		{"zweiter Vorname nur im Verzeichnis", "Mia Sophie", "07A", []repository.AktiverSchueler{kind("1", "Mia", "07A")}, "1"},
		{"zweiter Vorname nur in der Leserdatei", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia Sophie", "07A")}, "1"},
		{"noch die Klasse vom Vorjahr", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia", "06A")}, "1"},
		{"Namensvetter in anderer Klasse", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia", "07A"), kind("2", "Mia", "07B")}, "1"},
		{"Geschwister in derselben Klasse", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Ben", "07A"), kind("2", "Mia", "07A")}, "2"},
		{"zweiter Vorname nach einem mit Bindestrich", "Anna-Lena Marie", "07A", []repository.AktiverSchueler{kind("1", "Anna Lena", "07A")}, "1"},

		{"niemand", "Mia", "07A", nil, ""},
		{"Name nur ähnlich", "Anna", "07A", []repository.AktiverSchueler{kind("1", "Annalena", "07A")}, ""},
		{"zweiter Vorname verschieden", "Mia Sophie", "07A", []repository.AktiverSchueler{kind("1", "Mia Luise", "07A")}, ""},
		{"Vorname mit Bindestrich nur in der Leserdatei", "Anna", "07A", []repository.AktiverSchueler{kind("1", "Anna-Lena", "07A")}, ""},
		{"Vorname mit Bindestrich nur im Verzeichnis", "Anna-Lena", "07A", []repository.AktiverSchueler{kind("1", "Anna", "07A")}, ""},
		{"andere Klasse", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia", "07B")}, ""},
		{"zwei Jahrgänge entfernt", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia", "05A")}, ""},
		{"zwei gleiche Namen in der Klasse", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia", "07A"), kind("2", "Mia", "07A")}, ""},
		// Nach den Sommerferien wäre das Kind mit der alten Klasse gemeint, sonst das andere.
		{"zwei gleiche Namen in Nachbarjahrgängen", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia", "06A"), kind("2", "Mia", "07A")}, ""},
		// Welche Seite den zweiten Vornamen weglässt, ist nicht bekannt.
		{"zweiter Vorname in derselben Klasse", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia Sophie", "07A"), kind("2", "Mia", "07A")}, ""},
		{"zweiter Vorname im Nachbarjahrgang", "Mia", "07A", []repository.AktiverSchueler{kind("1", "Mia Sophie", "07A"), kind("2", "Mia", "06A")}, ""},
		// Eine Lehrkraft hat keine Klasse, ein Schüler ohne Klasse passt nicht zu ihr.
		{"ohne Klasse im Verzeichnis", "Mia", "", []repository.AktiverSchueler{kind("1", "Mia", "")}, ""},
		{"ohne Vornamen im Verzeichnis", "", "07A", []repository.AktiverSchueler{kind("1", "Mia", "07A")}, ""},
		{"ohne Vornamen in der Leserdatei", "Mia", "07A", []repository.AktiverSchueler{kind("1", "", "07A")}, ""},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			got, gefunden := waehleSchueler(f.vorname, f.klasse, f.kandidaten)
			if got.ID != f.want || gefunden != (f.want != "") {
				t.Errorf("waehleSchueler(%q, %q) = %q, %v, erwartet %q", f.vorname, f.klasse, got.ID, gefunden, f.want)
			}
		})
	}
}
