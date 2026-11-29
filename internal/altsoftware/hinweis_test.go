package altsoftware

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Die drei Spalten kommen in dieser Reihenfolge, ohne Leerraum am Rand und in Folge; die Notiz der
// Buchakte ist eine Zeile.
func TestLeseExemplareLiestHinweiseUndErwerbungsart(t *testing.T) {
	const csv = `Buchungsnummer,Titel,Bemerkung,Rückgabehinweis,AusleihText,Erwerbungsart
1,2," neu
 2001 ","1  CD hinten im Buch ","1 CD",901
2,2,"","","",
3,2,,,"1 Poster", 902
`
	ex, err := leseExemplare(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("leseExemplare: %v", err)
	}
	if len(ex) != 3 {
		t.Fatalf("leseExemplare = %d Exemplare, erwartet 3", len(ex))
	}
	want := [][]string{{"1 CD hinten im Buch", "1 CD", "neu 2001"}, nil, {"1 Poster"}}
	for i, e := range ex {
		if diff := cmp.Diff(want[i], e.Hinweise); diff != "" {
			t.Errorf("Hinweise des Exemplars %s (-erwartet +ist):\n%s", e.ID, diff)
		}
	}
	if ex[0].Erwerbungsart != "901" || ex[1].Erwerbungsart != "" || ex[2].Erwerbungsart != "902" {
		t.Errorf("Erwerbungsarten = %q, %q, %q, erwartet 901, leer, 902",
			ex[0].Erwerbungsart, ex[1].Erwerbungsart, ex[2].Erwerbungsart)
	}
}

// Ein älterer Stand ohne diese Spalten bringt keinen Hinweis und keine Erwerbungsart mit.
func TestLeseExemplareOhneHinweisspalten(t *testing.T) {
	ex, err := leseExemplare(strings.NewReader("Buchungsnummer,Titel\n1,2\n"))
	if err != nil || len(ex) != 1 {
		t.Fatalf("leseExemplare = %d Exemplare, %v, erwartet 1", len(ex), err)
	}
	if ex[0].Hinweise != nil || ex[0].Erwerbungsart != "" {
		t.Errorf("leseExemplare = %v und %q, erwartet keinen Hinweis und keine Erwerbungsart", ex[0].Hinweise, ex[0].Erwerbungsart)
	}
}

func TestHinweisVon(t *testing.T) {
	mit := hinweisregel{Mitnehmen: true, Ausgenommen: []string{"verliehen an", "Frau "}}
	faelle := []struct {
		name        string
		regel       hinweisregel
		hinweise    []string
		text        string
		ausgenommen bool
	}{
		{"ohne Hinweis", mit, nil, "", false},
		{"einer", mit, []string{"1 CD"}, "1 CD", false},
		{"zweimal derselbe steht einmal da", mit, []string{"1 CD", "1 CD"}, "1 CD", false},
		{"auch in anderer Schreibweise, es gilt die erste", mit, []string{"1 Cd", "1 CD"}, "1 Cd", false},
		{"der kürzere steht im längeren", mit, []string{"1 CD hinten im Buch", "1 CD"}, "1 CD hinten im Buch", false},
		{"der kürzere steht vorn", mit, []string{"1 CD", "mit 1 cd im Heft"}, "mit 1 cd im Heft", false},
		{"verschiedene stehen beide da", mit, []string{"1 CD", "neu 2001"}, "1 CD; neu 2001", false},
		{"drei, der zweite steht im ersten", mit, []string{"1 CD + 1 Heft", "1 CD", "neu 2001"}, "1 CD + 1 Heft; neu 2001", false},
		{"ausgenommen, der Rest bleibt", mit, []string{"1 CD", "verliehen an Erika Muster"}, "1 CD", true},
		{"ausgenommen in anderer Schreibweise", mit, []string{"Verliehen An 12"}, "", true},
		{"ausgenommen mitten im Text", mit, []string{"liegt bei frau Muster"}, "", true},
		// Das Leerzeichen gehört zur Textstelle: „Frauenliteratur“ ist keine Person.
		{"kein Treffer ohne das Leerzeichen", mit, []string{"Frauenliteratur"}, "Frauenliteratur", false},
		// Was ausgenommen ist, zählt nicht als der längere Text, in dem der kürzere schon steht.
		{"der ausgenommene verdeckt keinen anderen", mit, []string{"1 CD", "1 CD, verliehen an Erika Muster"}, "1 CD", true},
		{"ohne Entscheidung kommt keiner mit", hinweisregel{}, []string{"1 CD"}, "", false},
	}
	for _, f := range faelle {
		text, ausgenommen := f.regel.hinweisVon(Exemplar{Hinweise: f.hinweise})
		if text != f.text || ausgenommen != f.ausgenommen {
			t.Errorf("%s: hinweisVon(%q) = %q, %v, erwartet %q, %v", f.name, f.hinweise, text, ausgenommen, f.text, f.ausgenommen)
		}
	}
}

func TestNotizAus(t *testing.T) {
	for _, f := range []struct{ zustand, hinweis, want string }{
		{"", "", ""},
		{"", "1 CD", "1 CD"},
		{"In Altsoftware: nicht auffindbar", "", "In Altsoftware: nicht auffindbar"},
		{"In Altsoftware: nicht auffindbar", "1 CD", "In Altsoftware: nicht auffindbar; 1 CD"},
	} {
		if got := notizAus(f.zustand, f.hinweis); got != f.want {
			t.Errorf("notizAus(%q, %q) = %q, erwartet %q", f.zustand, f.hinweis, got, f.want)
		}
	}
}

func TestZaehleHinweise(t *testing.T) {
	ab := &Altbestand{Exemplare: []Exemplar{
		{Hinweise: []string{"1 CD", "1 CD"}}, {Hinweise: []string{"1 CD"}}, {Hinweise: []string{"1 Poster"}},
		{Hinweise: []string{"verliehen an Erika Muster"}}, {Hinweise: []string{"1 CD", "verliehen an 12"}}, {},
	}}
	if diff := cmp.Diff(HinweisBilanz{InAltsoftware: 5, Texte: []Wertzahl{}}, ZaehleHinweise(ab)); diff != "" {
		t.Errorf("ZaehleHinweise ohne Entscheidung (-erwartet +ist):\n%s", diff)
	}
	ab.hinweise = hinweisregel{Mitnehmen: true, Ausgenommen: []string{"verliehen an"}}
	want := HinweisBilanz{InAltsoftware: 5, Exemplare: 4, Ausgenommen: 2, Texte: []Wertzahl{{"1 CD", 3}, {"1 Poster", 1}}}
	if diff := cmp.Diff(want, ZaehleHinweise(ab)); diff != "" {
		t.Errorf("ZaehleHinweise (-erwartet +ist):\n%s", diff)
	}
}

// Eine leere Textstelle nähme jeden Hinweis aus, eine Ausnahme ohne -hinweise liefe ins Leere, und
// eine Erwerbungsart ist eine Nummer. Das Paket entsteht dann nicht.
func TestPaketAngabenPruefe(t *testing.T) {
	for name, f := range map[string]struct {
		angaben PaketAngaben
		gut     bool
	}{
		"nichts entschieden":             {PaketAngaben{}, true},
		"Spenden und Hinweise":           {PaketAngaben{Spenden: []string{"901", "902"}, Hinweise: true, KeinHinweis: []string{"Frau "}}, true},
		"Spende ohne Nummer":             {PaketAngaben{Spenden: []string{""}}, false},
		"Spende mit Namen":               {PaketAngaben{Spenden: []string{"901", "Spende"}}, false},
		"Ausnahme ohne Hinweise":         {PaketAngaben{KeinHinweis: []string{"Frau "}}, false},
		"leere Textstelle":               {PaketAngaben{Hinweise: true, KeinHinweis: []string{"Frau ", ""}}, false},
		"Textstelle nur aus Leerzeichen": {PaketAngaben{Hinweise: true, KeinHinweis: []string{"  "}}, false},
	} {
		if err := f.angaben.Pruefe(); (err == nil) != f.gut {
			t.Errorf("%s: Pruefe() = %v, erwartet Fehler: %v", name, err, !f.gut)
		}
	}
	inhalt := probePaket(t)
	inhalt.Angaben.KeinHinweis = []string{""}
	if _, err := BauePaket(inhalt, probePasswort); err == nil {
		t.Error("BauePaket verpackt Angaben, die Pruefe ablehnt")
	}
}
