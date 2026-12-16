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
	faelle := []struct {
		name     string
		hinweise []string
		text     string
	}{
		{"ohne Hinweis", nil, ""},
		{"einer", []string{"1 CD"}, "1 CD"},
		{"zweimal derselbe steht einmal da", []string{"1 CD", "1 CD"}, "1 CD"},
		{"auch in anderer Schreibweise, es gilt die erste", []string{"1 Cd", "1 CD"}, "1 Cd"},
		{"der kürzere steht im längeren", []string{"1 CD hinten im Buch", "1 CD"}, "1 CD hinten im Buch"},
		{"der kürzere steht vorn", []string{"1 CD", "mit 1 cd im Heft"}, "mit 1 cd im Heft"},
		{"verschiedene stehen beide da", []string{"1 CD", "neu 2001"}, "1 CD; neu 2001"},
		{"drei, der zweite steht im ersten", []string{"1 CD + 1 Heft", "1 CD", "neu 2001"}, "1 CD + 1 Heft; neu 2001"},
	}
	for _, f := range faelle {
		if text := hinweisVon(Exemplar{Hinweise: f.hinweise}); text != f.text {
			t.Errorf("%s: hinweisVon(%q) = %q, erwartet %q", f.name, f.hinweise, text, f.text)
		}
	}
}

func TestNotizAus(t *testing.T) {
	for _, f := range []struct{ zustand, hinweis, want string }{
		{"", "", ""},
		{"", "1 CD", "1 CD"},
		{"In der bisherigen Bibliothekssoftware: nicht auffindbar", "", "In der bisherigen Bibliothekssoftware: nicht auffindbar"},
		{"In der bisherigen Bibliothekssoftware: nicht auffindbar", "1 CD", "In der bisherigen Bibliothekssoftware: nicht auffindbar; 1 CD"},
	} {
		if got := notizAus(f.zustand, f.hinweis); got != f.want {
			t.Errorf("notizAus(%q, %q) = %q, erwartet %q", f.zustand, f.hinweis, got, f.want)
		}
	}
}

func TestZaehleHinweise(t *testing.T) {
	ab := &Altbestand{Exemplare: []Exemplar{
		{Hinweise: []string{"1 CD", "1 CD"}}, {Hinweise: []string{"1 CD"}}, {Hinweise: []string{"1 Poster"}}, {},
	}}
	want := HinweisBilanz{Exemplare: 3, Texte: []Wertzahl{{"1 CD", 2}, {"1 Poster", 1}}}
	if diff := cmp.Diff(want, ZaehleHinweise(ab)); diff != "" {
		t.Errorf("ZaehleHinweise (-erwartet +ist):\n%s", diff)
	}
}

// Eine Erwerbungsart ist eine Nummer. Mit einer anderen Angabe entsteht das Paket nicht.
func TestPaketAngabenPruefe(t *testing.T) {
	for name, f := range map[string]struct {
		angaben PaketAngaben
		gut     bool
	}{
		"nichts entschieden": {PaketAngaben{}, true},
		"Spenden":            {PaketAngaben{Spenden: []string{"901", "902"}}, true},
		"Spende ohne Nummer": {PaketAngaben{Spenden: []string{""}}, false},
		"Spende mit Namen":   {PaketAngaben{Spenden: []string{"901", "Spende"}}, false},
	} {
		if err := f.angaben.Pruefe(); (err == nil) != f.gut {
			t.Errorf("%s: Pruefe() = %v, erwartet Fehler: %v", name, err, !f.gut)
		}
	}
	inhalt := probePaket(t)
	inhalt.Angaben.Spenden = []string{""}
	if _, err := BauePaket(inhalt, probePasswort); err == nil {
		t.Error("BauePaket verpackt Angaben, die Pruefe ablehnt")
	}
}
