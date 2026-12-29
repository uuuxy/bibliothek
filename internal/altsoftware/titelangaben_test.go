package altsoftware

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
)

// Was die bisherige Bibliothekssoftware am Titel führt und wofür das Programm kein Feld hat, kommt in die Angaben zur Herkunft.
func TestTitelangabenAus(t *testing.T) {
	got := titelangabenAus(map[string]string{
		"Annotation": "Erster Absatz.\nZweiter Absatz.", "Umfang": " 96 S. ", "Altersbeschraenkung": "0",
		"Beigaben": "1 CD", "Reihenvermerk": "3", "Ort": "", "Bemerkung": "¬Die¬ Ausgabe", "Haupttitel": "Ein Buch",
	})
	want := map[string]string{
		"altsoftware_annotation": "Erster Absatz.\nZweiter Absatz.", "altsoftware_umfang": "96 S.", "altsoftware_beigaben": "1 CD",
		"altsoftware_reihenvermerk": "3", "altsoftware_bemerkung": "Die Ausgabe",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("titelangabenAus (-erwartet +ist):\n%s", diff)
	}
}

// Reihe und Sprache stehen am Titel als Nummer; mit ihren Tabellen kommt das Wort mit, ohne sie nichts.
func TestErgaenzeNachschlagewerte(t *testing.T) {
	neu := func() []Titel {
		titel, err := leseTitel(strings.NewReader("Buchungsnummer,Haupttitel,Reihe,Sprache\n1,Ein Buch,7,2\n2,Noch eins,0,1\n"))
		if err != nil {
			t.Fatal(err)
		}
		return titel
	}
	titel := neu()
	if err := ergaenzeNachschlagewerte(fstest.MapFS{}, titel); err != nil {
		t.Fatal(err)
	}
	if len(titel[0].Angaben) != 0 {
		t.Errorf("ohne die Tabellen: Angaben = %v, erwartet keine", titel[0].Angaben)
	}
	titel = neu()
	if err := ergaenzeNachschlagewerte(fstest.MapFS{
		"reihe.csv":   {Data: []byte("Buchungsnummer,Reihe\n7,Musterreihe\n")},
		"sprache.csv": {Data: []byte("Buchungsnummer,Sprache\n1,deutsch\n2,englisch\n")},
	}, titel); err != nil {
		t.Fatal(err)
	}
	want := []map[string]string{{"altsoftware_reihe": "Musterreihe", "altsoftware_sprache": "englisch"}, {"altsoftware_sprache": "deutsch"}}
	for i := range want {
		if diff := cmp.Diff(want[i], titel[i].Angaben); diff != "" {
			t.Errorf("Titel %d (-erwartet +ist):\n%s", i+1, diff)
		}
	}
}

// Der Rückgabehinweis am Titel gilt für jedes Exemplar und steht hinter dessen eigenem Hinweis.
func TestVerteileTitelhinweise(t *testing.T) {
	exemplare := []Exemplar{
		{ID: "1", TitelID: "A"}, {ID: "2", TitelID: "A", Hinweise: []string{"beschädigt"}}, {ID: "3", TitelID: "B"},
	}
	verteileTitelhinweise([]Titel{{ID: "A", Hinweis: "1 CD"}, {ID: "B"}}, exemplare)
	want := [][]string{{"1 CD"}, {"beschädigt", "1 CD"}, nil}
	for i, e := range exemplare {
		if diff := cmp.Diff(want[i], e.Hinweise); diff != "" {
			t.Errorf("Exemplar %s (-erwartet +ist):\n%s", e.ID, diff)
		}
	}
}

// Die Angaben stehen am Titel in der Datenbank, neben der Kennung aus der bisherigen Bibliothekssoftware.
func TestTitelangabenKommenAn(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	buch := titel("1", "Ein Buch", "")
	buch.Angaben = map[string]string{"altsoftware_reihe": "Musterreihe", "altsoftware_umfang": "96 S."}
	if _, err := s.schreibeBestand(context.Background(), bestand(buch)); err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	var got string
	if err := pool.QueryRow(context.Background(), `SELECT concat_ws('|', erweiterte_eigenschaften->>'altsoftware_id',
		erweiterte_eigenschaften->>'altsoftware_reihe', erweiterte_eigenschaften->>'altsoftware_umfang') FROM buecher_titel`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "1|Musterreihe|96 S."; got != want {
		t.Errorf("Angaben am Titel = %q, erwartet %q", got, want)
	}
}

// Reihe und Sprache stehen dazu in den Feldern des Titels: die Sprache in der Schreibweise des Katalogs,
// Überlanges gekürzt.
func TestReiheUndSpracheKommenInDieFelder(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	mit, lang, ohne := titel("1", "Ein Buch", ""), titel("2", "Noch eins", ""), titel("3", "Ein drittes", "")
	mit.Angaben = map[string]string{"altsoftware_reihe": "Musterreihe", "altsoftware_sprache": "deutsch-französisch"}
	lang.Angaben = map[string]string{"altsoftware_reihe": strings.Repeat("ü", 300), "altsoftware_sprache": strings.Repeat("ä", 300)}
	if _, err := s.schreibeBestand(context.Background(), bestand(mit, lang, ohne)); err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	var got string
	if err := pool.QueryRow(context.Background(), `
		SELECT string_agg(titel || '|' || coalesce(reihe, 'NULL') || '|' || coalesce(sprache, 'NULL'), chr(10) ORDER BY titel)
		FROM buecher_titel`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	want := "Ein Buch|Musterreihe|Deutsch, Französisch\nEin drittes|NULL|NULL\nNoch eins|" + strings.Repeat("ü", 255) +
		"|Ä" + strings.Repeat("ä", maxSprache-1)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Reihe und Sprache am Titel (-erwartet +ist):\n%s", diff)
	}
}

// Telefon, Bemerkung und Kürzel, wie die bisherige Bibliothekssoftware sie am Leser führt.
func TestLeserfelderAus(t *testing.T) {
	z := map[string]string{"Telefon": " 06000 / 1234 ", "Mobiltelefon": "0170 999", "Bemerkung": "Laptop\r\nausgeliehen",
		"Info": "", "Info2": "0", "Info3": "Erreichbar ab 14 Uhr", "Titel": "MUS", "Titel2": "ALT"}
	if got, want := telefonAus(z), "06000 / 1234; 0170 999"; got != want {
		t.Errorf("telefonAus = %q, erwartet %q", got, want)
	}
	// Eine Nummer, die in der anderen steckt, ist trotzdem eine eigene; zweimal dieselbe steht einmal da.
	for _, f := range [][3]string{{"06000 1", "06000 12", "06000 1; 06000 12"}, {"06000 1", "06000 1", "06000 1"}, {"", "0170 999", "0170 999"}} {
		if got := telefonAus(map[string]string{"Telefon": f[0], "Mobiltelefon": f[1]}); got != f[2] {
			t.Errorf("telefonAus(%q, %q) = %q, erwartet %q", f[0], f[1], got, f[2])
		}
	}
	if got, want := bemerkungAus(z), "Laptop ausgeliehen; Erreichbar ab 14 Uhr"; got != want {
		t.Errorf("bemerkungAus = %q, erwartet %q", got, want)
	}
	for _, f := range []struct{ titel, titel2, want string }{
		{"MUS", "ALT", "MUS"}, {"", "MUS", "MUS"}, {"Dr.", "MUS", ""}, {"", "", ""}, {"M", "", ""}, {"MÜLLE", "", ""}, {" Mü ", "", "Mü"},
	} {
		if got := kuerzelAus(map[string]string{"Titel": f.titel, "Titel2": f.titel2}); got != f.want {
			t.Errorf("kuerzelAus(%q, %q) = %q, erwartet %q", f.titel, f.titel2, got, f.want)
		}
	}
}
