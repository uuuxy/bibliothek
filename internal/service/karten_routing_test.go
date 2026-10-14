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
	svc := &omniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{}},
		leserAbfragen: &weicheLeserAttrappe{leser: map[string]*repository.Leser{
			karte: {ID: "s1", Vorname: "Nina", Nachname: "Berger"},
		}},
	}
	resp, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: karte})
	if err != nil {
		t.Fatalf("die echte Kartennummer muss aufloesen: %v", err)
	}
	if resp.Art != "student" || resp.Leser == nil {
		t.Fatalf("Schueler erwartet, geliefert: Type=%q Student=%v", resp.Art, resp.Leser)
	}
}

// TestLehrerausweisOhnePraefix ist die Luecke, die lange offen war.
//
// Lehrkraefte standen in `benutzer`, Schueler in `schueler`. Die praefixlose Aufloesung
// fragte nur Buecher und Schueler ab — ein gescannter Lehrerausweis lief deshalb bis in
// die Volltextsuche und meldete „keine Treffer". Nicht weil die Karte falsch waere:
// Altsoftware kennt gar keinen Unterschied zwischen Schueler- und Lehrerausweis, es steht nur
// ein anderes Wort auf dem Aufdruck. Seit Migration 125 stehen beide in EINER Tabelle; die
// Antwort heisst darum fuer beide „student" und traegt die Art.
func TestLehrerausweisOhnePraefix(t *testing.T) {
	const karte = "B97601826458"
	svc := &omniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{}},
		leserAbfragen: &weicheLeserAttrappe{leser: map[string]*repository.Leser{
			karte: {ID: "l1", Vorname: "Anna", Nachname: "Berg", Art: "lehrkraft"},
		}},
	}
	resp, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: karte})
	if err != nil {
		t.Fatalf("der Lehrerausweis muss ohne Praefix aufloesen: %v", err)
	}
	if resp.Art != "student" || resp.Leser == nil {
		t.Fatalf("Leser erwartet, geliefert: Type=%q Student=%v", resp.Art, resp.Leser)
	}
	if resp.Leser.Nachname != "Berg" || resp.Leser.Art != "lehrkraft" {
		t.Errorf("falsche Person geladen: %+v", resp.Leser)
	}
}

// TestUnbekannteKarteLandetInDerSuche: die Ausweis-Stufe darf den Rueckfall nicht
// schlucken. Ein getippter Titel ist genau dieser Fall — er ist weder Buchbarcode noch
// Ausweis und muss in der Volltextsuche landen (Frage vom 16.09.2026).
func TestUnbekannteKarteLandetInDerSuche(t *testing.T) {
	svc := &omniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{}},
		leserAbfragen:   &weicheLeserAttrappe{leser: map[string]*repository.Leser{}},
	}
	for _, eingabe := range []string{"Goethe", "Die Leiden des jungen Werther"} {
		resp, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: eingabe})
		if err != nil {
			t.Fatalf("%q muss zur Volltextsuche werden: %v", eingabe, err)
		}
		if resp.Art != "search_results" {
			t.Errorf("%q: Volltextsuche erwartet, geliefert Type=%q", eingabe, resp.Art)
		}
		if resp.Leser != nil {
			t.Errorf("%q: ohne Treffer darf keine Person gemeldet werden", eingabe)
		}
	}
}

// TestAltsoftwareErsatznummerFindetDenSchueler: Die Altsoftware-Übernahme gibt einem Schüler ohne
// eindeutige Ausweisnummer „L-<Altsoftware-Nummer>" (internal/altsoftware, ausweis). Bis zum
// 15.09.2026 schickte die Theke jedes „L-" in den Lehrkraft-Zweig — der Schüler war weder
// über den neu gedruckten Ausweis noch über die Namenssuche ladbar (OFFEN.md 5.15).
func TestAltsoftwareErsatznummerFindetDenSchueler(t *testing.T) {
	svc := &omniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{}},
		leserAbfragen: &weicheLeserAttrappe{leser: map[string]*repository.Leser{
			"L-4711": {ID: "s1", BarcodeID: "L-4711", Vorname: "Ersatz", Nachname: "Nummer"},
		}},
	}
	resp, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: "L-4711"})
	if err != nil {
		t.Fatalf("der Schüler mit der Ersatznummer muss laden: %v", err)
	}
	if resp.Art != "student" || resp.Leser == nil || resp.Leser.ID != "s1" {
		t.Fatalf("Schüler erwartet, geliefert: Type=%q Student=%v", resp.Art, resp.Leser)
	}
}

// TestVorsilbeEntscheidetNichtDieTabelle: „S-" und „L-" sagen nur „Ausweis". Altsoftware kennt
// die Vorsilben nicht, und auf dem Ausweis stehen sie auch nicht — eine Lehrkraft mit
// S-Nummer muss laden.
func TestVorsilbeEntscheidetNichtDieTabelle(t *testing.T) {
	svc := &omniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{}},
		leserAbfragen: &weicheLeserAttrappe{leser: map[string]*repository.Leser{
			"S-0815": {ID: "l1", Vorname: "Anna", Nachname: "Berg", Art: "lehrkraft"},
		}},
	}
	resp, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: "S-0815"})
	if err != nil {
		t.Fatalf("die Lehrkraft mit S-Nummer muss laden: %v", err)
	}
	if resp.Art != "student" || resp.Leser == nil || resp.Leser.ID != "l1" {
		t.Fatalf("Leser erwartet, geliefert: Type=%q Student=%v", resp.Art, resp.Leser)
	}
}

// TestUnbekannterAusweisMeldetSichLaut: Eine S-/L-Nummer ohne Person bleibt ein Fehler —
// sie verschwindet nicht leise in der Volltextsuche.
func TestUnbekannterAusweisMeldetSichLaut(t *testing.T) {
	svc := &omniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{}},
		leserAbfragen:   &weicheLeserAttrappe{leser: map[string]*repository.Leser{}},
	}
	for _, code := range []string{"S-404", "L-404"} {
		resp, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: code})
		if !errors.Is(err, ErrNichtGefunden) {
			t.Errorf("%s: ErrNichtGefunden erwartet, geliefert %v (Type %q)", code, err, resp.Art)
		}
	}
}
