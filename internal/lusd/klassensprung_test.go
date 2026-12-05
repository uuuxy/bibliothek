package lusd

import (
	"strings"
	"testing"
	"time"
)

func TestIstKlassenSprung(t *testing.T) {
	faelle := []struct {
		alt, neu string
		soll     bool
	}{
		{"10a", "5a", true}, {"5a", "10a", true}, {"7a", "9a", true}, {"9a", "E1", true},
		// Versetzung, Wiederholung nach der Versetzung im Programm, gleiche Stufe.
		{"7a", "8a", false}, {"8a", "7a", false}, {"05A", "5b", false}, {"10a", "E1", false},
		// Ohne Jahrgang auf einer Seite bleibt es bei der Zuordnung.
		{"Q1", "5a", false}, {"", "5a", false}, {"ABG", "10a", false},
	}
	for _, f := range faelle {
		if got := istKlassenSprung(f.alt, f.neu); got != f.soll {
			t.Errorf("istKlassenSprung(%q, %q) = %v, erwartet %v", f.alt, f.neu, got, f.soll)
		}
	}
}

func sprungBestand(id, vorname, nachname, klasse string, geb *time.Time, bestaetigt bool) bestandsSchueler {
	s := bestandsZeile(id, vorname, nachname, klasse, geb, nil)
	s.Namensschluessel = namensSchluessel(vorname, nachname)
	if geb != nil {
		s.Schluessel = waisenSchluessel(vorname, nachname, geb)
	}
	s.LUSDBestaetigt = bestaetigt
	return s
}

func leereVorschau() *Vorschau {
	return &Vorschau{Neuzugaenge: []VorschauSchueler{}, Abgaenger: []VorschauSchueler{}, NichtImExport: []VorschauSchueler{}}
}

// Nur Name: Ein Namenstreffer mit Klassensprung wird Neuzugang und Paar zur Entscheidung, der
// Bestandsschüler gilt als nicht im Export; ein Treffer im Nachbarjahrgang wird zugeordnet wie
// bisher. Bestätigt der Admin das Paar, verlässt der Datensatz die Abgänger.
func TestKlassifiziere_KlassenSprungGehtZurEntscheidung(t *testing.T) {
	bestand := []bestandsSchueler{
		sprungBestand("max", "Max", "Muster", "10a", nil, true),
		sprungBestand("erika", "Erika", "Beispiel", "7a", nil, true),
	}
	datei := Datei{Modus: ModusNurName, Zeilen: []Zeile{
		{Nr: 2, Vorname: "Max", Nachname: "Muster", Klasse: "5a"},
		{Nr: 3, Vorname: "Erika", Nachname: "Beispiel", Klasse: "8a"},
	}}
	vorschau := leereVorschau()
	z := klassifiziere(datei, baueIndex(bestand, datei.Modus), vorschau)

	if _, ok := z.zielID[0]; ok || z.zielID[1] != "erika" {
		t.Fatalf("zielID = %v, erwartet nur Erika (Nachbarjahrgang)", z.zielID)
	}
	if len(vorschau.Neuzugaenge) != 1 || vorschau.Neuzugaenge[0].ID != "zeile-2" {
		t.Errorf("Neuzugänge = %+v, erwartet die Zeile von Max", vorschau.Neuzugaenge)
	}
	if len(vorschau.Abgaenger) != 1 || vorschau.Abgaenger[0].ID != "max" {
		t.Errorf("Abgänger = %+v, erwartet Max (bestätigt, nicht gesehen)", vorschau.Abgaenger)
	}
	paare := klassenSprungPaare(datei, z, nil)
	if len(paare) != 1 || paare[0].Zeile != 2 || paare[0].SchuelerID != "max" || paare[0].Sicher ||
		!strings.Contains(paare[0].Grund, "Jahrgang") {
		t.Fatalf("klassenSprungPaare(…) = %+v, erwartet ein nicht vorangekreuztes Paar Zeile 2 ↔ max", paare)
	}

	if err := uebernimmUmbenennungen(datei, []UmbenennungWahl{{Zeile: 2, SchuelerID: "max"}}, paare, &z, vorschau); err != nil {
		t.Fatal(err)
	}
	if z.zielID[0] != "max" || len(z.abgaengerIDs) != 0 || len(vorschau.Abgaenger) != 0 || len(vorschau.Neuzugaenge) != 0 {
		t.Errorf("nach der Bestätigung: zielID %v, Abgänger %v / %+v, Neuzugänge %+v",
			z.zielID, z.abgaengerIDs, vorschau.Abgaenger, vorschau.Neuzugaenge)
	}
}

// Name + Geburtsdatum: Der volle Schlüssel trägt auch über einen Klassensprung, nur die
// Rückfallstufe über den Namen (Bestand ohne Datum) geht zur Entscheidung.
func TestKlassifiziere_KlassenSprungNurOhneGeburtsdatum(t *testing.T) {
	geb := tag(2014, 3, 2)
	bestand := []bestandsSchueler{
		sprungBestand("lena", "Lena", "Probe", "10a", geb, true),
		sprungBestand("max", "Max", "Muster", "10a", nil, false),
	}
	datei := Datei{Modus: ModusName, Zeilen: []Zeile{
		{Nr: 2, Vorname: "Lena", Nachname: "Probe", Klasse: "5a", Geburtsdatum: geb},
		{Nr: 3, Vorname: "Max", Nachname: "Muster", Klasse: "5a", Geburtsdatum: tag(2015, 6, 7)},
	}}
	vorschau := leereVorschau()
	z := klassifiziere(datei, baueIndex(bestand, datei.Modus), vorschau)

	if z.zielID[0] != "lena" || len(vorschau.Klassenwechsel) != 1 {
		t.Errorf("Lena: zielID %v, Klassenwechsel %+v, erwartet die Zuordnung über Name und Datum", z.zielID, vorschau.Klassenwechsel)
	}
	if _, ok := z.zielID[1]; ok || z.datumNachgetragen["max"] {
		t.Errorf("Max: zielID %v, Datum nachgetragen %v, erwartet keine Zuordnung", z.zielID, z.datumNachgetragen)
	}
	if len(vorschau.NichtAbgleichbar) != 1 || vorschau.NichtAbgleichbar[0].ID != "max" {
		t.Errorf("Nicht abgleichbar = %+v, erwartet Max", vorschau.NichtAbgleichbar)
	}
	if paare := klassenSprungPaare(datei, z, nil); len(paare) != 1 || paare[0].SchuelerID != "max" || paare[0].Zeile != 3 {
		t.Errorf("klassenSprungPaare(…) = %+v, erwartet das Paar Zeile 3 ↔ max", paare)
	}
}

// Eine Zeile, die schon ein Paar aus der Umbenennung trägt, bekommt kein zweites.
func TestKlassenSprungPaare_ZeileNurEinmal(t *testing.T) {
	s := sprungBestand("max", "Max", "Muster", "10a", nil, false)
	datei := Datei{Zeilen: []Zeile{{Nr: 2, Vorname: "Max", Nachname: "Muster", Klasse: "5a"}}}
	z := Zuordnung{klassenSprung: []paarKandidat{{zeile: 0, s: &s}}}
	vorhanden := []VorschauUmbenennung{{Zeile: 2, SchuelerID: "anderer"}}
	if paare := klassenSprungPaare(datei, z, vorhanden); len(paare) != 1 || paare[0].SchuelerID != "anderer" {
		t.Errorf("klassenSprungPaare(…) = %+v, erwartet nur das vorhandene Paar", paare)
	}
}
