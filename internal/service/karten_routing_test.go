package service

import (
	"context"
	"errors"
	"testing"

	"bibliothek/repository"
)

// TestEchteKartennummerFindetDenSchueler prueft die GEMESSENE Nummer eines echten
// Schuelerausweises: aufgedruckt "[1234] 56", gescannt "B12345678901".
//
// Die faengt mit "B" an — und "B-" ist bei uns das Buch-Praefix. Der Abstand zwischen
// "funktioniert" und "jeder Ausweis landet im Buch-Handler" ist genau ein Bindestrich.
func TestEchteKartennummerFindetDenSchueler(t *testing.T) {
	const karte = "B12345678901"
	svc := &defaultOmniboxService{
		bookRepo: &routingBookRepo{copies: map[string]*repository.BookCopy{}},
		userRepo: &routingUserRepo{lehrer: map[string]*repository.User{}},
		studentRepo: &routingStudentRepo{students: map[string]*repository.Student{
			karte: {ID: "s1", Vorname: "Peter", Nachname: "Flasch"},
		}},
	}
	resp, err := svc.ProcessQuery(context.Background(), OmniboxQuery{Query: karte})
	if err != nil {
		t.Fatalf("die echte Kartennummer muss aufloesen: %v", err)
	}
	if resp.Type != "student" || resp.Student == nil {
		t.Fatalf("Schueler erwartet, geliefert: Type=%q Student=%v", resp.Type, resp.Student)
	}
}

// TestLehrerausweisOhnePraefix ist die Luecke, die lange offen war.
//
// Lehrkraefte stehen in `benutzer`, Schueler in `schueler`. Die praefixlose Aufloesung
// fragte nur Buecher und Schueler ab — ein gescannter Lehrerausweis lief deshalb bis in
// die Volltextsuche und meldete „keine Treffer". Nicht weil die Karte falsch waere:
// Altsoftware kennt gar keinen Unterschied zwischen Schueler- und Lehrerausweis, es steht nur
// ein anderes Wort auf dem Aufdruck.
func TestLehrerausweisOhnePraefix(t *testing.T) {
	const karte = "B97601826458"
	svc := &defaultOmniboxService{
		bookRepo:    &routingBookRepo{copies: map[string]*repository.BookCopy{}},
		studentRepo: &routingStudentRepo{students: map[string]*repository.Student{}},
		userRepo: &routingUserRepo{lehrer: map[string]*repository.User{
			karte: {ID: "l1", Vorname: "Anna", Nachname: "Berg"},
		}},
	}
	resp, err := svc.ProcessQuery(context.Background(), OmniboxQuery{Query: karte})
	if err != nil {
		t.Fatalf("der Lehrerausweis muss ohne Praefix aufloesen: %v", err)
	}
	if resp.Type != "teacher" || resp.Teacher == nil {
		t.Fatalf("Lehrkraft erwartet, geliefert: Type=%q Teacher=%v", resp.Type, resp.Teacher)
	}
	if resp.Teacher.Nachname != "Berg" {
		t.Errorf("falsche Lehrkraft geladen: %+v", resp.Teacher)
	}
}

// TestUnbekannteKarteLandetInDerSuche: die neue Stufe darf den Rueckfall nicht schlucken.
// ErrNotFound aus handleTeacherAction ist hier kein Fehler, sondern der Uebergang.
func TestUnbekannteKarteLandetInDerSuche(t *testing.T) {
	svc := &defaultOmniboxService{
		bookRepo:    &routingBookRepo{copies: map[string]*repository.BookCopy{}},
		studentRepo: &routingStudentRepo{students: map[string]*repository.Student{}},
		userRepo:    &routingUserRepo{lehrer: map[string]*repository.User{}},
	}
	resp, err := svc.ProcessQuery(context.Background(), OmniboxQuery{Query: "Goethe"})
	if err != nil {
		t.Fatalf("unbekannte Eingabe muss zur Volltextsuche werden: %v", err)
	}
	if resp.Type == "teacher" {
		t.Fatal("ohne Treffer darf keine Lehrkraft gemeldet werden")
	}
}

// TestAltsoftwareErsatznummerFindetDenSchueler: Die Altsoftware-Übernahme gibt einem Schüler ohne
// eindeutige Ausweisnummer „L-<Altsoftware-Nummer>" (internal/altsoftware, ausweis). Bis zum
// 15.09.2026 schickte die Theke jedes „L-" in den Lehrkraft-Zweig — der Schüler war weder
// über den neu gedruckten Ausweis noch über die Namenssuche ladbar (OFFEN.md 5.15).
func TestAltsoftwareErsatznummerFindetDenSchueler(t *testing.T) {
	svc := &defaultOmniboxService{
		bookRepo: &routingBookRepo{copies: map[string]*repository.BookCopy{}},
		userRepo: &routingUserRepo{lehrer: map[string]*repository.User{}},
		studentRepo: &routingStudentRepo{students: map[string]*repository.Student{
			"L-4711": {ID: "s1", BarcodeID: "L-4711", Vorname: "Ersatz", Nachname: "Nummer"},
		}},
	}
	resp, err := svc.ProcessQuery(context.Background(), OmniboxQuery{Query: "L-4711"})
	if err != nil {
		t.Fatalf("der Schüler mit der Ersatznummer muss laden: %v", err)
	}
	if resp.Type != "student" || resp.Student == nil || resp.Student.ID != "s1" {
		t.Fatalf("Schüler erwartet, geliefert: Type=%q Student=%v", resp.Type, resp.Student)
	}
}

// TestVorsilbeEntscheidetNichtDieTabelle: „S-" und „L-" sagen nur „Ausweis" — gesucht wird
// in beiden Tabellen, erst Schüler, dann Lehrkraft. Altsoftware kennt die Vorsilben nicht, und
// auf dem Ausweis stehen sie auch nicht.
func TestVorsilbeEntscheidetNichtDieTabelle(t *testing.T) {
	svc := &defaultOmniboxService{
		bookRepo:    &routingBookRepo{copies: map[string]*repository.BookCopy{}},
		studentRepo: &routingStudentRepo{students: map[string]*repository.Student{}},
		userRepo: &routingUserRepo{lehrer: map[string]*repository.User{
			"S-0815": {ID: "l1", Vorname: "Anna", Nachname: "Berg"},
		}},
	}
	resp, err := svc.ProcessQuery(context.Background(), OmniboxQuery{Query: "S-0815"})
	if err != nil {
		t.Fatalf("die Lehrkraft mit S-Nummer muss laden: %v", err)
	}
	if resp.Type != "teacher" || resp.Teacher == nil || resp.Teacher.ID != "l1" {
		t.Fatalf("Lehrkraft erwartet, geliefert: Type=%q Teacher=%v", resp.Type, resp.Teacher)
	}
}

// TestUnbekannterAusweisMeldetSichLaut: Eine S-/L-Nummer ohne Person bleibt ein Fehler —
// sie verschwindet nicht leise in der Volltextsuche.
func TestUnbekannterAusweisMeldetSichLaut(t *testing.T) {
	svc := &defaultOmniboxService{
		bookRepo:    &routingBookRepo{copies: map[string]*repository.BookCopy{}},
		studentRepo: &routingStudentRepo{students: map[string]*repository.Student{}},
		userRepo:    &routingUserRepo{lehrer: map[string]*repository.User{}},
	}
	for _, code := range []string{"S-404", "L-404"} {
		resp, err := svc.ProcessQuery(context.Background(), OmniboxQuery{Query: code})
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: ErrNotFound erwartet, geliefert %v (Type %q)", code, err, resp.Type)
		}
	}
}
