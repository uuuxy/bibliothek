package lusd

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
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

// Ein Namensvetter in einem fernen Jahrgang verdeckt das richtige Paar nicht: Die Zeile sucht weiter
// unter allen, die in der Datei fehlen. Die Paare stehen in der Reihenfolge der Datei.
func TestKlassifiziere_KlassenSprungVerdecktDasStaerkerePaarNicht(t *testing.T) {
	geb := tag(2015, 6, 7)
	bestand := []bestandsSchueler{
		sprungBestand("vetter", "Max", "Muster", "10a", nil, true),
		sprungBestand("max", "Max", "Beispiel", "5a", geb, true),
		sprungBestand("tom", "Tom", "Probe", "10b", nil, true),
	}
	datei := Datei{Modus: ModusName, Zeilen: []Zeile{
		{Nr: 2, Vorname: "Tom", Nachname: "Probe", Klasse: "5b", Geburtsdatum: tag(2015, 1, 2)},
		{Nr: 3, Vorname: "Max", Nachname: "Muster", Klasse: "5a", Geburtsdatum: geb},
	}}
	vorschau := leereVorschau()
	z := klassifiziere(datei, baueIndex(bestand, datei.Modus), vorschau)
	paare := klassenSprungPaare(datei, z, findeUmbenennungen(datei, bestand, z))
	if len(paare) != 2 || paare[0].Zeile != 2 || paare[0].SchuelerID != "tom" || paare[1].Zeile != 3 || paare[1].SchuelerID != "max" {
		t.Errorf("Paare %+v, erwartet Zeile 2 ↔ tom und Zeile 3 ↔ max", paare)
	}
}

// Zwei Schüler gleichen Namens stehen in der Datei, einer im Bestand ohne Geburtsdatum: Die Zeile, die
// in der Datei zuerst kommt, darf ihn nicht übernehmen, sonst trägt ein Kind Ausweis und Bücher des
// anderen. Zugeordnet wird nur, wenn eine einzige offene Zeile zu seiner Klasse passt.
func TestKlassifiziere_ZweiZeilenGleichenNamensUndEinSchuelerOhneDatum(t *testing.T) {
	zeile := func(nr int, klasse string, geb *time.Time) Zeile {
		return Zeile{Nr: nr, Vorname: "Max", Nachname: "Muster", Klasse: klasse, Geburtsdatum: geb}
	}
	januar, september := tag(2013, 1, 10), tag(2013, 9, 20)
	faelle := []struct {
		name          string
		zeilen        []Zeile
		namensvetter  bool // im Bestand steht außerdem ein Max Muster mit dem Datum vom Januar
		zugeordnet    map[int]string
		neu, mehrfach int
	}{
		{name: "beide passen zu seiner Klasse", zeilen: []Zeile{zeile(2, "07G1", januar), zeile(3, "07G2", september)},
			zugeordnet: map[int]string{}, mehrfach: 2},
		{name: "nur die zweite passt", zeilen: []Zeile{zeile(2, "05F1", januar), zeile(3, "08G2", september)},
			zugeordnet: map[int]string{1: "max"}, neu: 1},
		{name: "nur die erste passt", zeilen: []Zeile{zeile(2, "08G2", september), zeile(3, "05F1", januar)},
			zugeordnet: map[int]string{0: "max"}, neu: 1},
		{name: "die andere Zeile gehört dem Namensvetter", namensvetter: true,
			zeilen:     []Zeile{zeile(2, "08G1", januar), zeile(3, "08G2", september)},
			zugeordnet: map[int]string{0: "vetter", 1: "max"}},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			bestand := []bestandsSchueler{sprungBestand("max", "Max", "Muster", "07G2", nil, true)}
			if f.namensvetter {
				bestand = append(bestand, sprungBestand("vetter", "Max", "Muster", "07G1", januar, true))
			}
			datei, vorschau := Datei{Modus: ModusName, Zeilen: f.zeilen}, leereVorschau()
			z := klassifiziere(datei, baueIndex(bestand, datei.Modus), vorschau)

			if diff := cmp.Diff(f.zugeordnet, z.zielID); diff != "" {
				t.Errorf("Zuordnung (-erwartet +ist):\n%s", diff)
			}
			if len(vorschau.Neuzugaenge) != f.neu || len(vorschau.Mehrdeutig) != f.mehrfach || len(z.ueberspringen) != f.mehrfach {
				t.Errorf("Neuzugänge %+v, mehrdeutig %+v, übersprungen %v; erwartet %d neue und %d mehrdeutige",
					vorschau.Neuzugaenge, vorschau.Mehrdeutig, z.ueberspringen, f.neu, f.mehrfach)
			}
			bleibtStehen := len(vorschau.NichtAbgleichbar) == 1 && len(vorschau.Abgaenger) == 0
			if f.mehrfach > 0 && !bleibtStehen {
				t.Errorf("nicht abgleichbar %+v, Abgänger %+v; erwartet, dass Max stehen bleibt", vorschau.NichtAbgleichbar, vorschau.Abgaenger)
			}
		})
	}
}
