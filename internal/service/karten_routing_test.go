package service

import (
	"context"
	"errors"
	"testing"

	"bibliothek/internal/repository"
)

// TestEchteKartennummerFindetDenSchueler prüft eine Nummer in der Form eines echten
// Schülerausweises (ein Buchstabe und elf Ziffern; die Nummer selbst ist erfunden): aufgedruckt
// "[1234] 56", gescannt "B12345678901".
//
// Sie fängt mit "B" an, und "B-" ist bei uns die Vorsilbe eines Buchs. Zwischen „funktioniert"
// und „jeder Ausweis landet beim Buch" liegt genau ein Bindestrich.
func TestEchteKartennummerFindetDenSchueler(t *testing.T) {
	const karte = "B12345678901"
	svc := &OmniboxDienst{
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
		t.Fatalf("VerarbeiteEingabe(Karte) = Art %q, Leser %v, erwartet einen Schüler", resp.Art, resp.Leser)
	}
}

// TestLehrerausweisOhnePraefix: Ein Lehrerausweis ohne Vorsilbe lädt die Lehrkraft. Die bisherige Bibliothekssoftware
// kennt keinen Unterschied zwischen Schüler- und Lehrerausweis, auf dem Aufdruck steht nur ein
// anderes Wort; fragte die Auflösung ohne Vorsilbe nur Bücher und Schüler ab, liefe der Ausweis
// bis in die Volltextsuche und meldete „keine Treffer". Beide stehen in der Tabelle leser; die
// Antwort heißt darum für beide „student" und trägt die Art.
func TestLehrerausweisOhnePraefix(t *testing.T) {
	const karte = "B12345678902"
	svc := &OmniboxDienst{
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
		t.Fatalf("VerarbeiteEingabe(Lehrerausweis) = Art %q, Leser %v, erwartet einen Leser", resp.Art, resp.Leser)
	}
	if resp.Leser.Nachname != "Berg" || resp.Leser.Art != "lehrkraft" {
		t.Errorf("falsche Person geladen: %+v", resp.Leser)
	}
}

// TestUnbekannteKarteLandetInDerSuche: Die Ausweis-Stufe darf den Rückfall nicht schlucken. Ein
// getippter Titel ist genau dieser Fall — er ist weder Buchbarcode noch Ausweis und muss in der
// Volltextsuche landen.
func TestUnbekannteKarteLandetInDerSuche(t *testing.T) {
	svc := &OmniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{}},
		leserAbfragen:   &weicheLeserAttrappe{leser: map[string]*repository.Leser{}},
	}
	for _, eingabe := range []string{"Goethe", "Die Leiden des jungen Werther"} {
		resp, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: eingabe})
		if err != nil {
			t.Fatalf("%q muss zur Volltextsuche werden: %v", eingabe, err)
		}
		if resp.Art != "search_results" {
			t.Errorf("VerarbeiteEingabe(%q) = Art %q, erwartet die Volltextsuche", eingabe, resp.Art)
		}
		if resp.Leser != nil {
			t.Errorf("%q: ohne Treffer darf keine Person gemeldet werden", eingabe)
		}
	}
}

// TestAltsoftwareErsatznummerFindetDenSchueler: Die Übernahme aus der bisherigen Bibliothekssoftware gibt einem Schüler ohne
// eindeutige Ausweisnummer „L-<Nummer aus der bisherigen Bibliothekssoftware>" (internal/altsoftware, ausweis). „L-" sagt nur
// „Ausweis", nicht „Lehrkraft": Der Schüler muss über den neu gedruckten Ausweis zu laden sein.
func TestAltsoftwareErsatznummerFindetDenSchueler(t *testing.T) {
	svc := &OmniboxDienst{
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
		t.Fatalf("VerarbeiteEingabe(L-4711) = Art %q, Leser %v, erwartet den Schüler s1", resp.Art, resp.Leser)
	}
}

// TestVorsilbeEntscheidetNichtDieTabelle: „S-" und „L-" sagen nur „Ausweis". Die bisherige Bibliothekssoftware kennt
// die Vorsilben nicht, und auf dem Ausweis stehen sie auch nicht — eine Lehrkraft mit
// S-Nummer muss laden.
func TestVorsilbeEntscheidetNichtDieTabelle(t *testing.T) {
	svc := &OmniboxDienst{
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
		t.Fatalf("VerarbeiteEingabe(S-0815) = Art %q, Leser %v, erwartet die Lehrkraft l1", resp.Art, resp.Leser)
	}
}

// TestUnbekannterAusweisMeldetSichLaut: Eine S-/L-Nummer ohne Person bleibt ein Fehler —
// sie verschwindet nicht leise in der Volltextsuche.
func TestUnbekannterAusweisMeldetSichLaut(t *testing.T) {
	svc := &OmniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{}},
		leserAbfragen:   &weicheLeserAttrappe{leser: map[string]*repository.Leser{}},
	}
	for _, code := range []string{"S-404", "L-404"} {
		resp, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: code})
		if !errors.Is(err, ErrNichtGefunden) {
			t.Errorf("VerarbeiteEingabe(%s) = %v (Art %q), erwartet ErrNichtGefunden", code, err, resp.Art)
		}
	}
}
