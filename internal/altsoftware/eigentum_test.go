package altsoftware

import (
	"errors"
	"strings"
	"testing"

	"bibliothek/internal/pkg/mitteltopf"

	"github.com/google/go-cmp/cmp"
)

func TestZuordnungAusVermerk(t *testing.T) {
	eigene := Vermerkzuordnung{"Musterkreis": mitteltopf.Schultraeger, "Erika-Muster-Schule": ""}
	faelle := []struct {
		vermerk            string
		bekannt            bool
		wortlaut, eigentum string
	}{
		{"Land Hessen", true, "Land Hessen", mitteltopf.Land},
		// Klein geschrieben: derselbe Vermerk, aufgehoben in der üblichen Form.
		{"land hessen", true, "Land Hessen", mitteltopf.Land},
		{"  Land   Hessen ", true, "Land Hessen", mitteltopf.Land},
		// Bekannt, aber ohne Zuordnung, bis die Schule sie bestätigt.
		{"Bibliothek", true, "Bibliothek", ""},
		// Der Förderverein ist der Topf Spende, die eigene Liste in Zugangs- und Abgangsbuch.
		{"Förderverein", true, "Förderverein", mitteltopf.Spende},
		{"Dauerleihgabe", true, "Dauerleihgabe", ""},
		{"", true, "", ""},
		// Was der Aufrufer nennt, in jeder Schreibweise und im Wortlaut seiner Angabe.
		{"Musterkreis", true, "Musterkreis", mitteltopf.Schultraeger},
		{" MUSTERKREIS ", true, "Musterkreis", mitteltopf.Schultraeger},
		{"erika-muster-schule", true, "Erika-Muster-Schule", ""},
		// Freitext, den niemand genannt hat, kommt nicht mit — auch kein Teilwort.
		{"Erika Mustermann", false, "", ""},
		{"Land", false, "", ""},
		{"Eigentum Land Hessen", false, "", ""},
		{"Muster", false, "", ""},
	}
	for _, f := range faelle {
		z, bekannt := eigene.zuordnung(f.vermerk)
		if bekannt != f.bekannt || z.Wortlaut != f.wortlaut || z.Eigentum != f.eigentum {
			t.Errorf("zuordnung(%q) = (%+v, %v), erwartet (%q, %q, %v)",
				f.vermerk, z, bekannt, f.wortlaut, f.eigentum, f.bekannt)
		}
	}
	if _, bekannt := Vermerkzuordnung(nil).zuordnung("Musterkreis"); bekannt {
		t.Error("ohne die Angabe des Aufrufers ist der Schulträger unbekannt")
	}
}

// Die Angabe des Aufrufers geht der festen Liste vor: Sie ist die jüngere Entscheidung.
func TestVermerkzuordnungGehtDerListeVor(t *testing.T) {
	z, bekannt := Vermerkzuordnung{"Bibliothek": mitteltopf.Schultraeger}.zuordnung("bibliothek")
	if want := (vermerkZuordnung{"Bibliothek", mitteltopf.Schultraeger}); !bekannt || z != want {
		t.Errorf("zuordnung = %+v, %v, erwartet %+v", z, bekannt, want)
	}
}

func TestLeseVermerkzuordnung(t *testing.T) {
	got, err := LeseVermerkzuordnung([]string{" Muster  Kreis = schultraeger ", "Schule am Park="})
	if err != nil {
		t.Fatalf("LeseVermerkzuordnung: %v", err)
	}
	if diff := cmp.Diff(Vermerkzuordnung{"Muster Kreis": mitteltopf.Schultraeger, "Schule am Park": ""}, got); diff != "" {
		t.Errorf("Zuordnung (-erwartet +ist):\n%s", diff)
	}
	for _, eintrag := range []string{"Musterkreis", "=land", " =land"} {
		if _, err := LeseVermerkzuordnung([]string{eintrag}); err == nil {
			t.Errorf("LeseVermerkzuordnung(%q) ohne Fehler", eintrag)
		}
	}
	// Ein Topf, den die Datenbank nicht kennt, bräche den Titel samt Exemplaren erst im Lauf ab.
	if _, err := LeseVermerkzuordnung([]string{"Musterkreis=kreis"}); !errors.Is(err, mitteltopf.ErrUngueltig) {
		t.Errorf("LeseVermerkzuordnung(Topf kreis) = %v, erwartet ErrUngueltig", err)
	}
}

// Jede Zuordnung der Liste muss die Bedingung chk_exemplar_eigentum bestehen — sonst bräche
// der Titel samt Exemplaren an der Datenbank ab, und das erst beim einen echten Lauf.
func TestVermerkeAltsoftware_NurGueltigesEigentum(t *testing.T) {
	for schluessel, z := range vermerkeAltsoftware {
		if z.Eigentum != "" && !mitteltopf.IstGueltig(z.Eigentum) {
			t.Errorf("%q ordnet %q zu — nicht im Vokabular von chk_exemplar_eigentum", schluessel, z.Eigentum)
		}
		if got, _ := Vermerkzuordnung(nil).zuordnung(z.Wortlaut); got != z {
			t.Errorf("der aufgehobene Wortlaut %q findet seine eigene Zuordnung nicht", z.Wortlaut)
		}
	}
}

func TestZaehleUnbekannteVermerke(t *testing.T) {
	ab := &Altbestand{Vermerke: Vermerkzuordnung{"Musterkreis": mitteltopf.Schultraeger}, Exemplare: []Exemplar{
		{Eigentumsvermerk: "Musterkreis"}, {Eigentumsvermerk: "Land Hessen"}, {Eigentumsvermerk: ""},
		{Eigentumsvermerk: "Erika Mustermann"}, {Eigentumsvermerk: "Beispielkreis"},
	}}
	if got := ZaehleUnbekannteVermerke(ab); got != 2 {
		t.Errorf("ZaehleUnbekannteVermerke = %d, erwartet 2", got)
	}
}

func TestLeseExemplare_Eigentumsvermerk(t *testing.T) {
	const csv = `Buchungsnummer,Titel,Barcode,Sig1,Sig2,Eigentumsvermerk
1,2,"B-1","Ga","Bos"," Land Hessen "
2,2,"B-2","Ga","Bos",""
`
	ex, err := leseExemplare(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("Exemplare lesen: %v", err)
	}
	if len(ex) != 2 || ex[0].Eigentumsvermerk != "Land Hessen" || ex[1].Eigentumsvermerk != "" {
		t.Errorf("Eigentumsvermerk nicht gelesen: %+v", ex)
	}
}
