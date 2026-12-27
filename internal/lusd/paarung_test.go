package lusd

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"bibliothek/internal/repository"
	"bibliothek/internal/xlsxtest"
)

// Die Paarungsregeln ohne Datenbank: Welche Signale ein Paar tragen, welche nicht, und
// wie Konkurrenz aufgelöst wird. Die Datenbankseite (Vorschau → Bestätigung → derselbe
// Datensatz) steht in internal/api/leser/lusd_umbenennung_pg_test.go.

func tag(j int, m time.Month, t int) *time.Time {
	d := time.Date(j, m, t, 0, 0, 0, 0, time.UTC)
	return &d
}

func bestandsZeile(id, vorname, nachname, klasse string, geb, eintritt *time.Time) bestandsSchueler {
	return bestandsSchueler{ID: id, Vorname: vorname, Nachname: nachname, Klasse: klasse, Geburtsdatum: geb, EintrittAm: eintritt}
}

func TestIstKlassenNachbar(t *testing.T) {
	faelle := []struct {
		a, b string
		soll bool
	}{
		{"05F1", "05F1", true}, {"5f1", "05F1", true}, {"05F1", "06F1", true}, {"06F1", "05F1", true},
		{"05F1", "07F1", false}, {"05F1", "06F2", false}, {"E1", "Q1", false}, {"E1", "E1", true},
		// Eine Null im Jahrgang („10“) und eine Klasse nur aus Ziffern: Die Zahl wird bis zu
		// ihrer letzten Ziffer gelesen.
		{"9F1", "10F1", true}, {"10F1", "11F1", true}, {"11", "12", true},
	}
	for _, f := range faelle {
		if got := istKlassenNachbar(f.a, f.b); got != f.soll {
			t.Errorf("istKlassenNachbar(%q,%q)=%v, erwartet %v", f.a, f.b, got, f.soll)
		}
	}
}

func TestIstNamensteilGleich(t *testing.T) {
	faelle := []struct {
		a, b string
		soll bool
	}{
		{"Müller", "Mueller", true}, {"Al-Sayed", "Al Sayed", true}, {"Testkind Zweitname", "Testkind", true},
		{"Anna", "anna ", true}, {"Anna", "Hanna", false}, {"", "Anna", false},
	}
	for _, f := range faelle {
		if got := istNamensteilGleich(f.a, f.b); got != f.soll {
			t.Errorf("istNamensteilGleich(%q,%q)=%v, erwartet %v", f.a, f.b, got, f.soll)
		}
	}
}

// Die Paarung füllt die Lücken des Schlüssels und darf nirgends enger sein als er: Was der
// Import für denselben Namensteil hält, muss auch hier gleich sein. Sonst fällt gerade das Paar
// weg, das nach einer zweiten Änderung (Datum korrigiert, Vorname gekürzt) ein Mensch bestätigen
// sollte.
func TestIstNamensteilGleich_WeiterAlsDerSchluessel(t *testing.T) {
	paare := [][2]string{
		{"García", "Garcia"}, {"José", "Jose"}, {"Müller", "Muller"}, {"Müller", "Mueller"},
		{"Yılmaz", "Yilmaz"}, {"İlknur", "Ilknur"}, {"Şahin", "Sahin"}, {"Łukasz", "Lukasz"},
		{"Kovačević", "Kovacevic"}, {"Nguyễn", "Nguyen"}, {"Strauß", "Strauss"}, {"Ånström", "Anstrom"},
	}
	for _, p := range paare {
		a, b := repository.NamensteilNorm(p[0]), repository.NamensteilNorm(p[1])
		if a != b {
			t.Fatalf("Vorbedingung: NamensteilNorm(%q) = %q, NamensteilNorm(%q) = %q", p[0], a, p[1], b)
		}
		if !istNamensteilGleich(p[0], p[1]) {
			t.Errorf("istNamensteilGleich(%q, %q) = false, der Schlüssel des Imports hält beide für gleich", p[0], p[1])
		}
	}
}

// Die Signal-Matrix: sicher nur mit Schuleintritt; vermutlich mit Geburtsdatum + einem
// weiteren Signal oder Name + Klasse; ohne tragendes Signal kein Paar. Den Grund liest, wer
// ankreuzt: Er nennt jede Übereinstimmung und nur sie.
func TestBewertePaar_Signale(t *testing.T) {
	geb, eintritt := tag(2013, 5, 4), tag(2024, 8, 19)
	s := bestandsZeile("s1", "Anna", "Müller", "05F1", geb, eintritt)
	faelle := []struct {
		name         string
		rec          Zeile
		paar, sicher bool
		grund        string
	}{
		{"Umbenennung mit Eintritt", Zeile{Vorname: "Anna", Nachname: "Mueller-Schmidt", Klasse: "06F1", Geburtsdatum: geb, EintrittAm: eintritt}, true, true,
			"gleicher Schuleintritt, gleiches Geburtsdatum, gleicher Name, gleiche oder benachbarte Klasse"},
		{"ganz neuer Nachname mit Eintritt", Zeile{Vorname: "Anna", Nachname: "Schulz", Klasse: "06F1", Geburtsdatum: geb, EintrittAm: eintritt}, true, true,
			"gleicher Schuleintritt, gleiches Geburtsdatum, gleicher Vorname, gleiche oder benachbarte Klasse"},
		{"Datumskorrektur mit Eintritt", Zeile{Vorname: "Anna", Nachname: "Müller", Klasse: "09A", Geburtsdatum: tag(2013, 5, 14), EintrittAm: eintritt}, true, true,
			"gleicher Schuleintritt, gleicher Name"},
		{"Umlaut ohne Punkte, Datumskorrektur mit Eintritt", Zeile{Vorname: "Anna", Nachname: "Muller", Klasse: "09A", Geburtsdatum: tag(2013, 5, 14), EintrittAm: eintritt}, true, true,
			"gleicher Schuleintritt, gleicher Name"},
		{"Nachname neu, gleiche Klasse", Zeile{Vorname: "Anna", Nachname: "Schulz", Klasse: "05F1", Geburtsdatum: geb}, true, false,
			"gleiches Geburtsdatum, gleicher Vorname, gleiche oder benachbarte Klasse"},
		{"Datumskorrektur ohne Eintritt", Zeile{Vorname: "Anna", Nachname: "Müller", Klasse: "06F1", Geburtsdatum: tag(2013, 5, 14)}, true, false,
			"gleicher Name, gleiche oder benachbarte Klasse, Geburtsdatum abweichend, vielleicht eine Korrektur"},
		{"Geburtsdatum + Vorname", Zeile{Vorname: "Anna", Nachname: "Schulz", Klasse: "09A", Geburtsdatum: geb}, true, false,
			"gleiches Geburtsdatum, gleicher Vorname"},
		{"Geburtsdatum + Nachname", Zeile{Vorname: "Ben", Nachname: "Müller", Klasse: "09A", Geburtsdatum: geb}, true, false,
			"gleiches Geburtsdatum, gleicher Nachname, Vorname abweichend, vielleicht ein Zwilling"},
		{"Geburtsdatum + Klasse", Zeile{Vorname: "Ben", Nachname: "Schulz", Klasse: "05F1", Geburtsdatum: geb}, true, false,
			"gleiches Geburtsdatum, gleiche oder benachbarte Klasse, Vorname abweichend, vielleicht ein Zwilling"},
		// Ein ganzer Jahrgang tritt am selben Tag ein: Mit dem Vornamen allein ist es ein anderes Kind.
		{"Vorname und Eintritt, anderes Geburtsdatum", Zeile{Vorname: "Anna", Nachname: "Schulz", Klasse: "05F1", Geburtsdatum: tag(2013, 9, 9), EintrittAm: eintritt}, false, false, ""},
		{"nur Geburtsdatum", Zeile{Vorname: "Ben", Nachname: "Schulz", Klasse: "09A", Geburtsdatum: geb}, false, false, ""},
		{"nur Name, andere Klasse, anderes Datum", Zeile{Vorname: "Anna", Nachname: "Müller", Klasse: "09A", Geburtsdatum: tag(2013, 5, 14)}, false, false, ""},
		{"Anschrift + Geburtsdatum", Zeile{Vorname: "Lea", Nachname: "Klein", Klasse: "09A", Geburtsdatum: geb, Strasse: "Weg 1", PLZ: "12345"}, false, false, ""},
	}
	for _, f := range faelle {
		k, ok := bewertePaar(0, f.rec, &s)
		if ok != f.paar || k.sicher != f.sicher || k.grund != f.grund {
			t.Errorf("%s: paar=%v sicher=%v grund %q, erwartet paar=%v sicher=%v grund %q", f.name, ok, k.sicher, k.grund, f.paar, f.sicher, f.grund)
		}
	}
	// Anschrift zählt, wenn der Bestand sie hat; eine Postleitzahl allein teilt der halbe Ort.
	s.Strasse, s.PLZ = "Weg 1", "12345"
	if _, ok := bewertePaar(0, Zeile{Vorname: "Lea", Nachname: "Klein", Klasse: "09A", Geburtsdatum: geb, Strasse: "Weg 1", PLZ: "12345"}, &s); !ok {
		t.Error("Geburtsdatum + Anschrift muss ein Paar ergeben")
	}
	// Manche Berichte führen die Hausnummer in einer eigenen Spalte.
	for nummer, gleich := range map[string]bool{"1": true, "2": false} {
		if _, ok := bewertePaar(0, Zeile{Vorname: "Lea", Nachname: "Klein", Klasse: "09A", Geburtsdatum: geb, Strasse: "Weg", Hausnummer: nummer, PLZ: "12345"}, &s); ok != gleich {
			t.Errorf("Geburtsdatum + Straße mit Hausnummer %s in eigener Spalte: Paar %v, erwartet %v", nummer, ok, gleich)
		}
	}
	s.Strasse = ""
	if _, ok := bewertePaar(0, Zeile{Vorname: "Lea", Nachname: "Klein", Klasse: "09A", Geburtsdatum: geb, PLZ: "12345"}, &s); ok {
		t.Error("Geburtsdatum + Postleitzahl ohne Straße darf kein Paar ergeben")
	}
}

// Konkurrenz: Ein Abgänger, zwei mögliche Zeilen — das stärkere Paar gewinnt, jede Seite
// steht nur einmal. Im Modus Nur Name ist kein Paar vorangekreuzt.
func TestFindeUmbenennungen_KonkurrenzUndModus(t *testing.T) {
	geb, eintritt := tag(2013, 5, 4), tag(2024, 8, 19)
	bestand := []bestandsSchueler{
		bestandsZeile("alt", "Anna", "Müller", "05F1", geb, eintritt),
		bestandsZeile("weg", "Tim", "Weg", "10A", tag(2009, 1, 1), nil),
	}
	datei := Datei{Modus: ModusName, Zeilen: []Zeile{
		{Nr: 2, Vorname: "Anna", Nachname: "Schulz", Klasse: "06F1", Geburtsdatum: geb},                        // vermutlich
		{Nr: 3, Vorname: "Anna", Nachname: "Mueller", Klasse: "06F1", Geburtsdatum: geb, EintrittAm: eintritt}, // sicher
	}}
	z := Zuordnung{neuZeilen: []int{0, 1}, abgaengerIDs: []string{"alt", "weg"}}

	paare := findeUmbenennungen(datei, bestand, z)
	if len(paare) != 1 || paare[0].Zeile != 3 || paare[0].SchuelerID != "alt" || !paare[0].Sicher {
		t.Fatalf("findeUmbenennungen(…) = %+v, erwartet genau das sichere Paar Zeile 3 ↔ alt", paare)
	}
	if paare[0].AltNachname != "Müller" || paare[0].NeuNachname != "Mueller" || paare[0].NeuGeburtsdatum != "2013-05-04" {
		t.Errorf("Paar trägt falsche Angaben: %+v", paare[0])
	}

	datei.Modus = ModusNurName
	if p := findeUmbenennungen(datei, bestand, z); len(p) != 1 || p[0].Zeile != 3 || p[0].Sicher {
		t.Errorf("Nur-Name-Modus: %+v, erwartet dasselbe Paar, nie vorangekreuzt", p)
	}
}

// Eine Übernahme aus der bisherigen Bibliothekssoftware, die noch kein Export bestätigt hat, führt die LUSD mit einem Vornamen
// weniger: Die Zeile wird Neuzugang, der Datensatz bleibt stehen, und beide stehen als Paar zur
// Entscheidung, nie vorangekreuzt. Fehlt auf einer Seite das Datum, nennt der Grund keine
// Datumskorrektur. Bestätigt verlässt der Datensatz die Liste, in der er stand.
func TestFindeUmbenennungen_UnbestaetigterBestand(t *testing.T) {
	geb := tag(2012, 3, 4)
	for _, f := range []struct {
		name                 string
		modus                Modus
		bestandGeb, zeileGeb *time.Time
	}{
		{"Name und Geburtsdatum", ModusName, geb, geb},
		{"Name und Geburtsdatum, Bestand ohne Datum", ModusName, nil, geb},
		{"nur Name", ModusNurName, geb, nil},
	} {
		t.Run(f.name, func(t *testing.T) {
			bestand := []bestandsSchueler{sprungBestand("anna", "Anna Maria", "Beispiel", "7b", f.bestandGeb, false)}
			datei := Datei{Modus: f.modus, Zeilen: []Zeile{
				{Nr: 2, Vorname: "Anna", Nachname: "Beispiel", Klasse: "8b", Geburtsdatum: f.zeileGeb},
			}}
			vorschau := leereVorschau()
			z := klassifiziere(datei, baueIndex(bestand, datei.Modus), vorschau)
			stehen := len(vorschau.NichtImExport) + len(vorschau.NichtAbgleichbar)
			if len(vorschau.Neuzugaenge) != 1 || stehen != 1 || len(z.unveraendertIDs) != 1 {
				t.Fatalf("Neuzugänge %+v, stehen gelassen %d, unveraendertIDs %v; erwartet je einen",
					vorschau.Neuzugaenge, stehen, z.unveraendertIDs)
			}
			paare := findeUmbenennungen(datei, bestand, z)
			if len(paare) != 1 || paare[0].SchuelerID != "anna" || paare[0].Sicher || strings.Contains(paare[0].Grund, "Korrektur") {
				t.Fatalf("findeUmbenennungen(…) = %+v, erwartet Zeile 2 ↔ anna, nicht vorangekreuzt, ohne Datumskorrektur", paare)
			}
			if err := uebernimmUmbenennungen(datei, []UmbenennungWahl{{Zeile: 2, SchuelerID: "anna"}}, paare, &z, vorschau); err != nil {
				t.Fatal(err)
			}
			if z.zielID[0] != "anna" || len(vorschau.Neuzugaenge)+len(vorschau.NichtImExport)+len(vorschau.NichtAbgleichbar) != 0 {
				t.Errorf("nach der Bestätigung: zielID %v, Vorschau %+v", z.zielID, vorschau)
			}
		})
	}
}

// Abgänger aus früheren Läufen sind Kandidaten, anonymisierte nicht.
func TestFindeUmbenennungen_FruehereAbgaenger(t *testing.T) {
	geb := tag(2013, 5, 4)
	alt := bestandsZeile("alt", "Anna", "Müller", "05F1", geb, nil)
	alt.IstAbgaenger = true
	anon := bestandsZeile("anon", "Abgänger", "Anonymisiert-x", "ABG", nil, nil)
	anon.IstAbgaenger, anon.Anonymisiert = true, true
	datei := Datei{Modus: ModusName, Zeilen: []Zeile{
		{Nr: 2, Vorname: "Anna", Nachname: "Müller-Klein", Klasse: "06F1", Geburtsdatum: geb},
	}}
	paare := findeUmbenennungen(datei, []bestandsSchueler{alt, anon}, Zuordnung{neuZeilen: []int{0}})
	if len(paare) != 1 || paare[0].SchuelerID != "alt" || !paare[0].WarAbgaenger {
		t.Fatalf("findeUmbenennungen(…) = %+v, erwartet das Paar mit dem früheren Abgänger (war_abgaenger)", paare)
	}
}

// Die Wahl des Admins: Nur vorgeschlagene Paare zählen; ein bestätigtes Paar verlässt
// Neuzugänge und Abgänger und landet in der Zuordnung mit Datumsübernahme.
func TestUebernimmUmbenennungen(t *testing.T) {
	datei := Datei{Zeilen: []Zeile{{Nr: 2}, {Nr: 3}}}
	paare := []VorschauUmbenennung{{Zeile: 3, SchuelerID: "alt"}}
	z := Zuordnung{zielID: map[int]string{}, geburtsdatumSetzen: map[int]bool{}, abgaengerIDs: []string{"alt", "weg"}}
	res := &Vorschau{
		Neuzugaenge: []VorschauSchueler{{ID: "zeile-2"}, {ID: "zeile-3"}},
		Abgaenger:   []VorschauSchueler{{ID: "alt"}, {ID: "weg"}},
	}
	if err := uebernimmUmbenennungen(datei, []UmbenennungWahl{{Zeile: 3, SchuelerID: "alt"}}, paare, &z, res); err != nil {
		t.Fatal(err)
	}
	if z.zielID[1] != "alt" || !z.geburtsdatumSetzen[1] || len(z.abgaengerIDs) != 1 || z.abgaengerIDs[0] != "weg" {
		t.Errorf("Zuordnung falsch: %+v", z)
	}
	if len(res.Neuzugaenge) != 1 || res.Neuzugaenge[0].ID != "zeile-2" || len(res.Abgaenger) != 1 || res.Abgaenger[0].ID != "weg" {
		t.Errorf("Vorschau nicht bereinigt: neu=%+v abg=%+v", res.Neuzugaenge, res.Abgaenger)
	}
	if !paare[0].Bestaetigt {
		t.Error("Paar muss als bestätigt markiert sein")
	}

	// Fremde Kombination → Fehler, nichts geraten: unbekannte Zeile und bekannte Zeile mit
	// fremder ID.
	for _, w := range []UmbenennungWahl{{Zeile: 2, SchuelerID: "weg"}, {Zeile: 3, SchuelerID: "weg"}} {
		err := uebernimmUmbenennungen(datei, []UmbenennungWahl{w}, paare, &z, res)
		if _, ok := err.(*UmbenennungUngueltigFehler); !ok {
			t.Errorf("Wahl %+v = %v, erwartet UmbenennungUngueltigFehler", w, err)
		}
	}
}

// Kopfzeilen-Alias des Schuleintritts im Stil des Individuellen Berichts.
func TestOrdneSpaltenZu_SchreibweisenDesSchuleintritts(t *testing.T) {
	m, err := ordneSpaltenZu([]string{"Schueler_Vorname", "Schueler_Nachname", "Klassen_Klassenbezeichnung", "Schueler_Geburtsdatum", "Schueler_Eintritt_AktuelleSchule"})
	if err != nil {
		t.Fatal(err)
	}
	if idx, ok := m[spalteEintritt]; !ok || idx != 4 {
		t.Errorf("Schueler_Eintritt_AktuelleSchule nicht als Schuleintritt erkannt: %+v", m)
	}
	row, err := leseZeile(tabellenZeile{nr: 2, zellen: []string{"Anna", "Müller", "05F1", "04.05.2013", "19.08.2024"}}, m)
	if err != nil {
		t.Fatal(err)
	}
	if row.EintrittAm == nil || row.EintrittAm.Format("2006-01-02") != "2024-08-19" {
		t.Errorf("Schuleintritt nicht geparst: %v", row.EintrittAm)
	}
}

// Zwillinge: gleiches Geburtsdatum, gleicher Schuleintritt, gleicher Nachname — nur
// der Vorname unterscheidet sie. Ein abweichender Vorname bei gleichem Geburtsdatum ist
// ein Gegen-Signal: höchstens „vermutlich", nie vorangekreuzt.
func TestBewertePaar_ZwillingNieSicher(t *testing.T) {
	geb, eintritt := tag(2013, 5, 4), tag(2024, 8, 19)
	anna := bestandsZeile("anna", "Anna", "Müller", "05F1", geb, eintritt)
	lena := Zeile{Vorname: "Lena", Nachname: "Müller", Klasse: "06F1", Geburtsdatum: geb, EintrittAm: eintritt}
	k, ok := bewertePaar(0, lena, &anna)
	if !ok {
		t.Fatal("Zwilling darf als vermutliches Paar angeboten werden")
	}
	if k.sicher {
		t.Fatalf("Zwilling darf nie sicher sein: %+v", k)
	}
	if !strings.Contains(k.grund, "Vorname abweichend") {
		t.Errorf("Grund muss das Gegen-Signal nennen: %q", k.grund)
	}
	// Vorname-Tippfehler ohne Präfix-Beziehung ebenso: nur vermutlich.
	karyn := bestandsZeile("s", "Karyn", "Testmann", "05F1", geb, eintritt)
	k, _ = bewertePaar(0, Zeile{Vorname: "Karin", Nachname: "Testmann", Klasse: "06F1", Geburtsdatum: geb, EintrittAm: eintritt}, &karyn)
	if k.sicher {
		t.Errorf("abweichender Vorname bei gleichem Datum: nicht sicher, bekam %+v", k)
	}
}

// Gleichstand: Zwei Bestandsschüler tragen für dieselbe Zeile exakt gleich starke
// Signale. Dann wird nicht gewürfelt, sondern kein Paar gebildet — der Admin führt
// von Hand zusammen. Das Ergebnis darf nicht von der Reihenfolge des Bestands abhängen.
func TestWaehlePaare_GleichstandKeinPaarUndReihenfolgeEgal(t *testing.T) {
	geb, eintritt := tag(2013, 5, 4), tag(2024, 8, 19)
	anna := bestandsZeile("anna", "Anna", "Müller", "05F1", geb, eintritt)
	lena := bestandsZeile("lena", "Lena", "Müller", "05F1", geb, eintritt)
	datei := Datei{Modus: ModusName, Zeilen: []Zeile{
		{Nr: 2, Vorname: "Mia", Nachname: "Müller", Klasse: "06F1", Geburtsdatum: geb, EintrittAm: eintritt},
	}}
	for _, reihenfolge := range [][]bestandsSchueler{{anna, lena}, {lena, anna}} {
		z := Zuordnung{neuZeilen: []int{0}, abgaengerIDs: []string{reihenfolge[0].ID, reihenfolge[1].ID}}
		if p := findeUmbenennungen(datei, reihenfolge, z); len(p) != 0 {
			t.Errorf("Gleichstand darf kein Paar ergeben, Reihenfolge %s/%s: %+v", reihenfolge[0].ID, reihenfolge[1].ID, p)
		}
	}
	// Bricht ein Signal den Gleichstand (Vorname passt zu einem), wird genau der
	// gewählt — unabhängig von der Reihenfolge.
	datei.Zeilen[0].Vorname = "Lena-Marie"
	for _, reihenfolge := range [][]bestandsSchueler{{anna, lena}, {lena, anna}} {
		z := Zuordnung{neuZeilen: []int{0}, abgaengerIDs: []string{reihenfolge[0].ID, reihenfolge[1].ID}}
		p := findeUmbenennungen(datei, reihenfolge, z)
		if len(p) != 1 || p[0].SchuelerID != "lena" {
			t.Errorf("Reihenfolge %s/%s = %+v, erwartet genau Lena", reihenfolge[0].ID, reihenfolge[1].ID, p)
		}
	}
}

// Der Gleichstand gilt auch für einen Schüler und zwei Zeilen. Wer schon in einem stärkeren Paar
// steht, zählt dabei nicht mit, sonst fiele das Paar des anderen grundlos weg.
func TestWaehlePaare_WerFuerDenGleichstandZaehlt(t *testing.T) {
	bestand := map[string]*bestandsSchueler{"a": {ID: "a"}, "b": {ID: "b"}}
	datei := Datei{Zeilen: []Zeile{{Nr: 2}, {Nr: 3}}}
	paar := func(zeile int, id string, signale int) paarKandidat {
		return paarKandidat{zeile: zeile, s: bestand[id], signale: signale}
	}
	for _, f := range []struct {
		name       string
		kandidaten []paarKandidat
		soll       map[int]string // Nr der Zeile zum Schüler
	}{
		{"ein Schüler, zwei gleich starke Zeilen", []paarKandidat{paar(0, "a", 3), paar(1, "a", 3)}, map[int]string{}},
		{"der zweite Schüler steht schon in einem stärkeren Paar", []paarKandidat{paar(0, "b", 4), paar(1, "a", 3), paar(1, "b", 3)}, map[int]string{2: "b", 3: "a"}},
		{"die zweite Zeile steht schon in einem stärkeren Paar", []paarKandidat{paar(1, "a", 4), paar(0, "b", 3), paar(1, "b", 3)}, map[int]string{2: "b", 3: "a"}},
		{"zwei gleich starke Paare ohne Überschneidung", []paarKandidat{paar(0, "a", 3), paar(1, "b", 3)}, map[int]string{2: "a", 3: "b"}},
		{"ein schwächeres Paar daneben", []paarKandidat{paar(0, "a", 3), paar(0, "b", 2), paar(1, "a", 2)}, map[int]string{2: "a"}},
	} {
		ist := map[int]string{}
		for _, p := range waehlePaare(datei, f.kandidaten) {
			ist[p.Zeile] = p.SchuelerID
		}
		if diff := cmp.Diff(f.soll, ist); diff != "" {
			t.Errorf("%s: Paare (-erwartet +ist):\n%s", f.name, diff)
		}
	}
}

// Paare nur im Modus Name + Geburtsdatum: Im ID-Modus löst die LUSD-ID die Umbenennung
// selbst; ein Paar hätte dort die alte lusd_id behalten und wäre beim nächsten Lauf
// erneut Abgänger + Neuzugang gewesen.
func TestFindeUmbenennungen_NurImNamensmodus(t *testing.T) {
	geb, eintritt := tag(2013, 5, 4), tag(2024, 8, 19)
	bestand := []bestandsSchueler{bestandsZeile("alt", "Anna", "Müller", "05F1", geb, eintritt)}
	datei := Datei{Modus: ModusID, Zeilen: []Zeile{
		{Nr: 2, LUSDID: "L-NEU", Vorname: "Anna", Nachname: "Mueller", Klasse: "06F1", Geburtsdatum: geb, EintrittAm: eintritt},
	}}
	z := Zuordnung{neuZeilen: []int{0}, abgaengerIDs: []string{"alt"}}
	if p := findeUmbenennungen(datei, bestand, z); len(p) != 0 {
		t.Errorf("ID-Modus darf keine Paare bilden: %+v", p)
	}
}

// Ein früherer Abgänger, den dieser Lauf schon per Schlüssel als Rückkehrer zuordnet,
// ist kein Paar-Kandidat mehr — sonst zeigten zwei Zeilen auf dieselbe ID und der
// Batch schriebe beide (letzter gewinnt).
func TestFindeUmbenennungen_RueckkehrerIstKeinKandidat(t *testing.T) {
	geb := tag(2013, 5, 4)
	alt := bestandsZeile("alt", "Anna", "Müller", "05F1", geb, nil)
	alt.IstAbgaenger = true
	datei := Datei{Modus: ModusName, Zeilen: []Zeile{
		{Nr: 2, Vorname: "Anna", Nachname: "Müller", Klasse: "06F1", Geburtsdatum: geb},       // Rückkehrer per Schlüssel
		{Nr: 3, Vorname: "Anna", Nachname: "Müller-Klein", Klasse: "06F1", Geburtsdatum: geb}, // sähe wie ein Paar aus
	}}
	z := Zuordnung{neuZeilen: []int{1}, zielID: map[int]string{0: "alt"}}
	if p := findeUmbenennungen(datei, []bestandsSchueler{alt}, z); len(p) != 0 {
		t.Errorf("schon zugeordneter Rückkehrer darf kein Paar-Kandidat sein: %+v", p)
	}
}

// Bestätigt der Admin ein Paar im ersten Blatt einer Mappe mit mehreren Blättern, bekommt der
// Bestandsschüler die Zeile dieses Blatts, nicht die Zeile gleicher Nummer im letzten Blatt. Aus
// den Neuzugängen fällt nur das Kind des Paars.
func TestUebernimmUmbenennungen_TrifftDieZeileSeinesBlatts(t *testing.T) {
	kopf := []any{"Nachname", "Vorname", "Klasse", "Geburtsdatum"}
	datei, err := LeseDatei(xlsxtest.BaueInReihenfolge(t,
		xlsxtest.Blatt{Name: "6a", Zeilen: [][]any{kopf, {"Mueller-Schmidt", "Anna", "06A", "04.05.2013"}}},
		xlsxtest.Blatt{Name: "6b", Zeilen: [][]any{kopf, {"Cato", "Cem", "06B", "03.03.2013"}}},
	))
	if err != nil {
		t.Fatalf("LeseDatei: %v", err)
	}
	anna, cem := datei.Zeilen[0], datei.Zeilen[1]
	if anna.Vorname != "Anna" || cem.Vorname != "Cem" {
		t.Fatalf("Reihenfolge der Zeilen: %s, %s; erwartet Anna, Cem", anna.Vorname, cem.Vorname)
	}
	paare := []VorschauUmbenennung{{Zeile: anna.Nr, SchuelerID: "alt"}}
	z := Zuordnung{zielID: map[int]string{}, geburtsdatumSetzen: map[int]bool{}, abgaengerIDs: []string{"alt"}}
	vorschau := &Vorschau{Neuzugaenge: []VorschauSchueler{{ID: anna.zeilenKennung()}, {ID: cem.zeilenKennung()}}}
	if err := uebernimmUmbenennungen(datei, []UmbenennungWahl{{Zeile: anna.Nr, SchuelerID: "alt"}}, paare, &z, vorschau); err != nil {
		t.Fatal(err)
	}
	if len(z.zielID) != 1 || z.zielID[0] != "alt" || !z.geburtsdatumSetzen[0] {
		t.Errorf("Zuordnung %v (Geburtsdatum setzen: %v), erwartet die Zeile von Anna (0) für „alt“", z.zielID, z.geburtsdatumSetzen)
	}
	if len(vorschau.Neuzugaenge) != 1 || vorschau.Neuzugaenge[0].ID != cem.zeilenKennung() {
		t.Errorf("Neuzugänge %+v, erwartet nur noch Cem (%s)", vorschau.Neuzugaenge, cem.zeilenKennung())
	}

	// Ein Paar zu einer Nr, die die Datei nicht kennt, wird abgewiesen statt auf Index 0 gelegt.
	fremd := Zuordnung{zielID: map[int]string{}, geburtsdatumSetzen: map[int]bool{}}
	err = uebernimmUmbenennungen(datei, []UmbenennungWahl{{Zeile: 99, SchuelerID: "alt"}},
		[]VorschauUmbenennung{{Zeile: 99, SchuelerID: "alt"}}, &fremd, &Vorschau{})
	if _, ok := err.(*UmbenennungUngueltigFehler); !ok || len(fremd.zielID) != 0 {
		t.Errorf("Paar zu Nr 99: Fehler %v, Zuordnung %v; erwartet UmbenennungUngueltigFehler und keine Zuordnung", err, fremd.zielID)
	}
}
