package lusd

import (
	"testing"

	"bibliothek/internal/adressabgleich"

	"github.com/google/go-cmp/cmp"
)

// Der Bericht schreibt die Lehrkraft in jede Zeile ihrer Klasse, „Nachname, Vorname“ mit einem
// Leerzeichen dahinter. Gelesen wird sie je Klasse einmal, auch wenn die Klasse verschieden
// geschrieben ist oder die erste Zeile keinen Namen trägt.
func TestLeseKlassenleitungen(t *testing.T) {
	datei, err := LeseDatei([]byte("Schueler_Vorname;Schueler_Nachname;Schueler_Geburtsdatum;Klassen_Klassenbezeichnung;Klassen_Klassenleitung\n" +
		"Kind;Eins;01.01.2012;10G1;Beispiel, Max \n" +
		"Kind;Zwei;02.01.2012;05F1;\n" +
		"Kind;Drei;03.01.2012;05F1;Muster-Beispiel, Erika Maria \n" +
		"Kind;Vier;04.01.2012;5f1;Anders, Anna \n" +
		"Kind;Fünf;05.01.2012;07G1;N.N.\n" +
		"Kind;Sechs;06.01.2012;08G1;\n"))
	if err != nil {
		t.Fatal(err)
	}

	type zeile struct{ Klasse, Vorname, Nachname string }
	var ist []zeile
	for _, k := range leseKlassenleitungen(datei, nil, "schule.example") {
		ist = append(ist, zeile{k.klasse, k.name.Vorname, k.name.Nachname})
		if k.konto != nil {
			t.Errorf("leseKlassenleitungen ohne Konten: %s bekommt das Konto %v, erwartet keins", k.klasse, *k.konto)
		}
	}
	soll := []zeile{{"05F1", "Erika Maria", "Muster-Beispiel"}, {"07G1", "", "N.N."}, {"10G1", "Max", "Beispiel"}}
	if diff := cmp.Diff(soll, ist); diff != "" {
		t.Errorf("leseKlassenleitungen (-erwartet +ist):\n%s", diff)
	}
}

// Eine Spalte, in der nirgends ein Name steht, zählt wie eine fehlende: Die Vorschau zeigt sonst
// zwei leere Rubriken zu etwas, das die Datei nicht enthält.
func TestLeseKlassenleitungen_LeereSpalteNenntNiemanden(t *testing.T) {
	datei := Datei{Zeilen: []Zeile{{Klasse: "05F1"}, {Klasse: "06F1"}}}
	if g := leseKlassenleitungen(datei, nil, "schule.example"); len(g) != 0 {
		t.Errorf("leseKlassenleitungen ohne Namen = %+v, erwartet keine", g)
	}
}

// Die Schule kann „5f1“ führen, wo die Datei „05F1“ schreibt, und die Adresse steht von Hand
// eingetragen oft anders geschrieben da. Beides ist keine Änderung.
func TestVergleicheKlassenleitungen_AndereSchreibungIstKeineAenderung(t *testing.T) {
	konto := adressabgleich.Konto{Vorname: "Erika", Nachname: "Muster", Email: "Erika.Muster@schule.example"}
	genannt := []genannteKlassenleitung{{klasse: "05F1", konto: &konto}}
	v := vergleicheKlassenleitungen(genannt, map[string]string{KlassenSchluessel("5f1"): "erika.muster@schule.example"})
	if len(v.Geaendert) != 0 {
		t.Errorf("vergleicheKlassenleitungen meldet %v, erwartet keine Änderung", v.Geaendert)
	}
}
