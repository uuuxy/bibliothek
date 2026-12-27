package lusd

import (
	"sort"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// altsoftwareBestand ist ein Bestandsschüler aus der Übernahme, den kein Export bestätigt hat.
func altsoftwareBestand(id, vorname, nachname, klasse string, geb *time.Time) bestandsSchueler {
	s := sprungBestand(id, vorname, nachname, klasse, geb, false)
	s.AusAltsoftware = true
	return s
}

// listenIDs nennt die Kennungen einer Liste der Vorschau, sortiert: Der Lauf füllt sie aus einer Karte.
func listenIDs(liste []VorschauSchueler) []string {
	ids := make([]string, 0, len(liste))
	for _, s := range liste {
		ids = append(ids, s.ID)
	}
	sort.Strings(ids)
	return ids
}

// Wer in der Datei fehlt: Aus der bisherigen Bibliothekssoftware Übernommene und Bestätigte werden Ehemalige, von Hand
// Angelegte bleiben stehen. Ohne Geburtsdatum zählt der Name; trägt ihn eine Zeile in einem
// passenden Jahrgang, ist offen, wer gemeint ist, und der Schüler bleibt stehen.
func TestKlassifiziere_WerInDerDateiFehlt(t *testing.T) {
	geb, anderes := tag(2012, 3, 4), tag(2011, 8, 9)
	vonHand := func(s bestandsSchueler) bestandsSchueler { s.AusAltsoftware = false; return s }
	bestaetigt := func(s bestandsSchueler) bestandsSchueler { s.AusAltsoftware, s.LUSDBestaetigt = false, true; return s }
	fremd := Zeile{Nr: 9, Vorname: "Erika", Nachname: "Anders", Klasse: "5a", Geburtsdatum: tag(2015, 1, 1)}

	for _, f := range []struct {
		name    string
		modi    []Modus
		bestand []bestandsSchueler
		zeilen  []Zeile
		ab      []string // Ehemalige
		stehen  []string // nicht im Export
		offen   []string // nicht abgleichbar
		doppelt int      // mehrdeutig: Bestand und Zeilen
	}{
		{name: "aus der bisherigen Bibliothekssoftware", modi: []Modus{ModusName, ModusNurName},
			bestand: []bestandsSchueler{altsoftwareBestand("alt", "Max", "Muster", "7a", geb)}, ab: []string{"alt"}},
		{name: "von Hand", modi: []Modus{ModusName, ModusNurName},
			bestand: []bestandsSchueler{vonHand(altsoftwareBestand("gast", "Max", "Muster", "7a", geb))}, stehen: []string{"gast"}},
		{name: "ohne Datum, Name in keiner Zeile", modi: []Modus{ModusName},
			bestand: []bestandsSchueler{altsoftwareBestand("alt", "Max", "Muster", "7a", nil),
				bestaetigt(altsoftwareBestand("lanis", "Lea", "Muster", "8a", nil)),
				vonHand(altsoftwareBestand("gast", "Tom", "Muster", "7a", nil))},
			ab: []string{"alt", "lanis"}, offen: []string{"gast"}},
		{name: "ohne Datum, die Zeile gehört einem anderen gleichen Namens", modi: []Modus{ModusName},
			bestand: []bestandsSchueler{altsoftwareBestand("offen", "Max", "Muster", "7a", nil),
				altsoftwareBestand("treffer", "Max", "Muster", "7b", geb)},
			zeilen: []Zeile{{Nr: 2, Vorname: "Max", Nachname: "Muster", Klasse: "8b", Geburtsdatum: geb}},
			offen:  []string{"offen"}},
		{name: "ohne Datum, nur ein Namensvetter in einem fernen Jahrgang", modi: []Modus{ModusName},
			bestand: []bestandsSchueler{altsoftwareBestand("alt", "Max", "Muster", "10a", nil)},
			zeilen:  []Zeile{{Nr: 2, Vorname: "Max", Nachname: "Muster", Klasse: "5a", Geburtsdatum: geb}},
			ab:      []string{"alt"}},
		{name: "doppelt im Bestand, keine Zeile", modi: []Modus{ModusName, ModusNurName},
			bestand: []bestandsSchueler{altsoftwareBestand("a", "Tom", "Bauer", "7a", geb),
				bestaetigt(altsoftwareBestand("b", "Tom", "Baur", "7b", geb)), vonHand(altsoftwareBestand("c", "Tom", "Bauer", "7c", geb))},
			ab: []string{"a", "b"}, stehen: []string{"c"}},
		{name: "doppelt im Bestand, eine Zeile", modi: []Modus{ModusName, ModusNurName},
			bestand: []bestandsSchueler{altsoftwareBestand("a", "Tom", "Bauer", "7a", geb), altsoftwareBestand("b", "Tom", "Baur", "7b", geb)},
			zeilen:  []Zeile{{Nr: 2, Vorname: "Tom", Nachname: "Bauer", Klasse: "8a", Geburtsdatum: geb}},
			doppelt: 3},
		{name: "gleicher Name, anderes Datum", modi: []Modus{ModusName},
			bestand: []bestandsSchueler{altsoftwareBestand("alt", "Max", "Muster", "7a", anderes)},
			zeilen:  []Zeile{{Nr: 2, Vorname: "Max", Nachname: "Muster", Klasse: "8a", Geburtsdatum: geb}},
			ab:      []string{"alt"}},
	} {
		for _, modus := range f.modi {
			t.Run(f.name+", "+modus.String(), func(t *testing.T) {
				datei := Datei{Modus: modus, Zeilen: append([]Zeile{fremd}, f.zeilen...)}
				vorschau := leereVorschau()
				z := klassifiziere(datei, baueIndex(f.bestand, modus), vorschau)

				if d := cmp.Diff(f.ab, listenIDs(vorschau.Abgaenger), cmpopts.EquateEmpty()); d != "" {
					t.Errorf("Ehemalige (-erwartet +ist):\n%s", d)
				}
				sort.Strings(z.abgaengerIDs)
				if d := cmp.Diff(f.ab, z.abgaengerIDs, cmpopts.EquateEmpty()); d != "" {
					t.Errorf("abgaengerIDs (-erwartet +ist):\n%s", d)
				}
				if d := cmp.Diff(f.stehen, listenIDs(vorschau.NichtImExport), cmpopts.EquateEmpty()); d != "" {
					t.Errorf("nicht im Export (-erwartet +ist):\n%s", d)
				}
				if d := cmp.Diff(f.offen, listenIDs(vorschau.NichtAbgleichbar), cmpopts.EquateEmpty()); d != "" {
					t.Errorf("nicht abgleichbar (-erwartet +ist):\n%s", d)
				}
				if len(vorschau.Mehrdeutig) != f.doppelt {
					t.Errorf("mehrdeutig %+v, erwartet %d", vorschau.Mehrdeutig, f.doppelt)
				}
			})
		}
	}
}

// Trifft eine Zeile zwei Ehemalige, oder im Modus Nur Name einen, sagt die Datei nicht, wer
// zurückkommt: Die Zeile wird gemeldet und legt niemanden an, sonst bekäme ein Kind die Bücher eines
// anderen oder eine zweite Akte.
func TestKlassifiziere_RueckkehrNurEindeutig(t *testing.T) {
	geb := tag(2012, 3, 4)
	ehemalig := func(id, klasse string) bestandsSchueler {
		s := sprungBestand(id, "Max", "Muster", klasse, geb, true)
		s.IstAbgaenger = true
		return s
	}
	for _, f := range []struct {
		name       string
		modus      Modus
		bestand    []bestandsSchueler
		rueckkehr  string
		alteKlasse string // der mehrdeutigen Zeile
	}{
		{"ein Ehemaliger", ModusName, []bestandsSchueler{ehemalig("a", "7a")}, "a", ""},
		{"zwei Ehemalige", ModusName, []bestandsSchueler{ehemalig("a", "7a"), ehemalig("b", "7b")}, "", ""},
		{"ein Ehemaliger, nur der Name", ModusNurName, []bestandsSchueler{ehemalig("a", "7a")}, "", "7a"},
	} {
		t.Run(f.name, func(t *testing.T) {
			datei := Datei{Modus: f.modus, Zeilen: []Zeile{{Nr: 2, Vorname: "Max", Nachname: "Muster", Klasse: "8a", Geburtsdatum: geb}}}
			vorschau := leereVorschau()
			z := klassifiziere(datei, baueIndex(f.bestand, f.modus), vorschau)

			if f.rueckkehr != "" {
				if len(vorschau.Rueckkehrer) != 1 || z.zielID[0] != f.rueckkehr || z.ueberspringen[0] {
					t.Errorf("Rückkehrer %+v, zielID %v, erwartet %s", vorschau.Rueckkehrer, z.zielID, f.rueckkehr)
				}
				return
			}
			if len(vorschau.Mehrdeutig) != 1 || vorschau.Mehrdeutig[0].AlteKlasse != f.alteKlasse || !z.ueberspringen[0] ||
				len(z.zielID)+len(vorschau.Rueckkehrer)+len(vorschau.Neuzugaenge) != 0 {
				t.Errorf("mehrdeutig %+v, übersprungen %v, zielID %v, Rückkehrer %+v, neu %+v; erwartet nur die Meldung, alte Klasse %q",
					vorschau.Mehrdeutig, z.ueberspringen, z.zielID, vorschau.Rueckkehrer, vorschau.Neuzugaenge, f.alteKlasse)
			}
		})
	}
}

// Die Vorschau nennt die Ehemaligen nach Klasse und Name: Aus einer zufälligen Reihenfolge von
// tausend Namen liest niemand, dass eine ganze Klasse in der Datei fehlt.
func TestKlassifiziere_OrdnetDieListenNachKlasseUndName(t *testing.T) {
	var bestand []bestandsSchueler
	for i, s := range [][3]string{
		{"Zoe", "Ölmann", "7b"}, {"Mia", "Adler", "10a"}, {"Ben", "Oelmann", "7b"}, {"Tom", "Paul", "7b"},
		{"Lea", "Adler", "5a"}, {"Ida", "Zander", "5a"}, {"Max", "Maurer", "7b"}, {"Eva", "Bach", "ABG"},
	} {
		bestand = append(bestand, altsoftwareBestand(s[0], s[0], s[1], s[2], tag(2012, 1, 1+i)))
	}
	vorschau := leereVorschau()
	klassifiziere(Datei{Modus: ModusName}, baueIndex(bestand, ModusName), vorschau)
	var ids []string
	for _, s := range vorschau.Abgaenger {
		ids = append(ids, s.ID)
	}
	if d := cmp.Diff([]string{"Lea", "Ida", "Max", "Ben", "Zoe", "Tom", "Mia", "Eva"}, ids); d != "" {
		t.Errorf("Ehemalige der Vorschau (-erwartet +ist):\n%s", d)
	}
}

// Die Bezugsgröße der Abgänger-Quote zählt jeden, der Ehemaliger werden kann: auch den ohne
// Geburtsdatum und jeden von zweien gleichen Namens. Fehlten sie, stünden in der Quote mehr
// Abgänger als Aktive, und bei einem kleinen Rest griffe der Mindestbestand.
func TestZaehleAktive(t *testing.T) {
	geb := tag(2012, 3, 4)
	gegangen := altsoftwareBestand("weg", "Lea", "Alt", "ABG", geb)
	gegangen.IstAbgaenger = true
	bestand := []bestandsSchueler{
		altsoftwareBestand("a", "Tom", "Bauer", "7a", geb), altsoftwareBestand("b", "Tom", "Baur", "7b", geb),
		altsoftwareBestand("c", "Max", "Muster", "7a", nil), altsoftwareBestand("d", "Max", "Muster", "8a", nil),
		altsoftwareBestand("e", "Erika", "Anders", "8a", geb), gegangen,
	}
	for _, modus := range []Modus{ModusName, ModusNurName} {
		if n := baueIndex(bestand, modus).zaehleAktive(); n != 5 {
			t.Errorf("zaehleAktive() = %d im Modus %s, erwartet 5", n, modus)
		}
	}
}

// Ein Ehemaliger ohne Geburtsdatum steht wieder im Export. Allein über den Namen ordnet der Lauf
// ihn nicht zu, es kann ein anderes Kind sein; ohne Paar legte er den Schüler still ein zweites
// Mal an, und Ausweis und Bücher blieben am alten Datensatz.
func TestFindeUmbenennungen_EhemaligerOhneDatumStehtZurEntscheidung(t *testing.T) {
	alt := altsoftwareBestand("alt", "Max", "Muster", "7a", nil)
	alt.IstAbgaenger = true
	getilgt := altsoftwareBestand("getilgt", "Max", "Muster", "7a", nil)
	getilgt.IstAbgaenger, getilgt.Anonymisiert = true, true
	bestand := []bestandsSchueler{alt, getilgt}
	datei := Datei{Modus: ModusName, Zeilen: []Zeile{
		{Nr: 2, Vorname: "Max", Nachname: "Muster", Klasse: "8a", Geburtsdatum: tag(2013, 5, 4)},
	}}
	z := klassifiziere(datei, baueIndex(bestand, datei.Modus), leereVorschau())
	paare := findeUmbenennungen(datei, bestand, z)
	if len(paare) != 1 || paare[0].SchuelerID != "alt" || paare[0].Sicher || !paare[0].WarAbgaenger {
		t.Fatalf("findeUmbenennungen(…) = %+v, erwartet das nicht vorangekreuzte Paar mit dem Ehemaligen", paare)
	}
}
