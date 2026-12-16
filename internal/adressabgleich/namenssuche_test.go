package adressabgleich

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

// An den gefundenen Konten hängt, wer die Mahnliste einer Klasse bekommt, mit Namen und Büchern der
// Schüler. Im Zweifel gehört sie niemandem.
func TestFindeKonten(t *testing.T) {
	aktiv := func(id, vorname, nachname string) Konto {
		return Konto{ID: id, Vorname: vorname, Nachname: nachname, Email: id + "@schule.example", Aktiv: true}
	}
	inaktiv := func(id, vorname, nachname string) Konto {
		k := aktiv(id, vorname, nachname)
		k.Aktiv = false
		return k
	}
	mitAdresse := func(id, vorname, nachname, email string) Konto {
		return Konto{ID: id, Vorname: vorname, Nachname: nachname, Email: email, Aktiv: true}
	}
	faelle := []struct {
		name    string
		konten  []Konto
		gesucht []Name
		soll    map[Name]string
	}{
		{"gleicher Name", []Konto{aktiv("erika", "Erika", "Muster"), aktiv("max", "Max", "Beispiel")},
			[]Name{{"Muster", "Erika"}, {"Beispiel", "Max"}},
			map[Name]string{{"Muster", "Erika"}: "erika", {"Beispiel", "Max"}: "max"}},
		{"zweiter Vorname, Umlaut, Bindestrich und Titel", []Konto{
			aktiv("erika", "Erika", "Muster"), aktiv("joerg", "Jörg", "Mueller"), aktiv("ada", "Ada", "Muster Beispiel"), aktiv("ben", "Ben", "Lang")},
			[]Name{{"Muster", "Erika Maria"}, {"Müller", "Jörg"}, {"Muster-Beispiel", "Ada"}, {"Dr. Lang", "Ben"}},
			map[Name]string{{"Muster", "Erika Maria"}: "erika", {"Müller", "Jörg"}: "joerg", {"Muster-Beispiel", "Ada"}: "ada", {"Dr. Lang", "Ben"}: "ben"}},
		{"Doppelname nur auf einer Seite", []Konto{aktiv("ada", "Ada", "Muster")},
			[]Name{{"Muster-Beispiel", "Ada"}}, map[Name]string{{"Muster-Beispiel", "Ada"}: "ada"}},
		{"eine Lehrkraft leitet zwei Klassen", []Konto{aktiv("erika", "Erika", "Muster")},
			[]Name{{"Muster", "Erika"}, {"Muster", "Erika"}}, map[Name]string{{"Muster", "Erika"}: "erika"}},
		{"niemand passt", []Konto{aktiv("erika", "Erika", "Muster")},
			[]Name{{"Muster", "Max"}, {"Beispiel", "Erika"}}, map[Name]string{}},
		{"nur der Nachname", []Konto{aktiv("erika", "Erika", "Muster"), aktiv("leer", "", "Muster")},
			[]Name{{"Muster", ""}}, map[Name]string{}},
		{"zwei Konten mit demselben Namen", []Konto{aktiv("eins", "Erika", "Muster"), aktiv("zwei", "Erika", "Muster")},
			[]Name{{"Muster", "Erika"}}, map[Name]string{}},
		{"das zweite Konto mit demselben Namen ist stillgelegt", []Konto{inaktiv("eins", "Erika", "Muster"), aktiv("zwei", "Erika", "Muster")},
			[]Name{{"Muster", "Erika"}}, map[Name]string{{"Muster", "Erika"}: "zwei"}},
		{"nicht freigeschaltet", []Konto{inaktiv("erika", "Erika", "Muster")},
			[]Name{{"Muster", "Erika"}}, map[Name]string{}},
		{"nicht freigeschaltet, und jemand heißt ähnlich", []Konto{inaktiv("erika", "Erika", "Muster"), aktiv("andere", "Erika", "Muster-Beispiel")},
			[]Name{{"Muster", "Erika"}}, map[Name]string{}},
		{"ein Teil des Nachnamens passt auf zwei Personen, eine davon stillgelegt", []Konto{
			inaktiv("erste", "Erika", "Muster-Beispiel"), aktiv("zweite", "Erika", "Muster-Lang")},
			[]Name{{"Muster", "Erika"}}, map[Name]string{}},
		{"ein Teil des Nachnamens passt auf zwei Personen, eine davon ohne Adresse der Schule", []Konto{
			mitAdresse("erste", "Erika", "Muster-Beispiel", "altsoftware-1@altsoftware.invalid"), aktiv("zweite", "Erika", "Muster-Lang")},
			[]Name{{"Muster", "Erika"}}, map[Name]string{}},
		{"ein Teil des Nachnamens passt auf zwei Konten einer Person, eins davon stillgelegt", []Konto{
			inaktiv("eins", "Erika", "Muster-Beispiel"), aktiv("zwei", "Erika", "Muster Beispiel")},
			[]Name{{"Muster", "Erika"}}, map[Name]string{{"Muster", "Erika"}: "zwei"}},
		{"keine Adresse der Schule", []Konto{
			mitAdresse("land", "Erika", "Muster", "erika.muster@land.example"),
			mitAdresse("unter", "Max", "Beispiel", "max@mail.schule.example"),
			mitAdresse("ersatz", "Ben", "Lang", "altsoftware-1@altsoftware.invalid")},
			[]Name{{"Muster", "Erika"}, {"Beispiel", "Max"}, {"Lang", "Ben"}}, map[Name]string{}},
		{"zwei Namen auf ein Konto, der genauere gewinnt", []Konto{aktiv("erika", "Erika", "Muster")},
			[]Name{{"Muster-Beispiel", "Erika"}, {"Muster", "Erika"}}, map[Name]string{{"Muster", "Erika"}: "erika"}},
		{"zwei Namen auf ein Konto, beide gleich genau", []Konto{aktiv("erika", "Erika", "Muster")},
			[]Name{{"Muster", "Erika Maria"}, {"Muster", "Erika Sophie"}}, map[Name]string{}},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			ist := map[Name]string{}
			for name, konto := range FindeKonten(f.gesucht, f.konten, "Schule.example") {
				ist[name] = konto.ID
			}
			if diff := cmp.Diff(f.soll, ist); diff != "" {
				t.Errorf("FindeKonten (-erwartet +ist):\n%s", diff)
			}
		})
	}
}

// Ohne eingetragene Domain der Schule gibt es keine Adresse, die sicher eine der Schule ist.
func TestFindeKonten_OhneSchulDomainKeinKonto(t *testing.T) {
	konten := []Konto{{ID: "erika", Vorname: "Erika", Nachname: "Muster", Email: "erika@schule.example", Aktiv: true}}
	if ist := FindeKonten([]Name{{"Muster", "Erika"}}, konten, ""); len(ist) != 0 {
		t.Errorf("FindeKonten ohne Domain = %v, erwartet kein Konto", ist)
	}
}

// Mit „sicher jemand anderes“ nimmt der LUSD-Import eine Klassenleitung heraus; ein Rufname oder ein
// neuer Nachname derselben Person darf das nicht auslösen.
func TestIstAnderePerson(t *testing.T) {
	faelle := []struct {
		name    string
		gesucht Name
		konto   Konto
		soll    bool
	}{
		{"beide Namen verschieden", Name{"Muster", "Erika"}, Konto{Vorname: "Max", Nachname: "Beispiel"}, true},
		{"gleicher Name", Name{"Muster", "Erika"}, Konto{Vorname: "Erika", Nachname: "Muster"}, false},
		{"Rufname", Name{"Muster", "Katharina"}, Konto{Vorname: "Kathi", Nachname: "Muster"}, false},
		{"neuer Nachname", Name{"Beispiel", "Erika"}, Konto{Vorname: "Erika", Nachname: "Muster"}, false},
		{"Teil eines Doppelnamens", Name{"Muster-Beispiel", "Katharina"}, Konto{Vorname: "Kathi", Nachname: "Beispiel"}, false},
		{"gleich ist nur das „von“", Name{"von Muster", "Erika"}, Konto{Vorname: "Max", Nachname: "von Beispiel"}, true},
		{"Konto ohne Vornamen", Name{"Muster", "Erika"}, Konto{Nachname: "beispielm"}, false},
		{"Datei ohne Vornamen", Name{"N.N.", ""}, Konto{Vorname: "Max", Nachname: "Beispiel"}, false},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			if ist := IstAnderePerson(f.gesucht, f.konto); ist != f.soll {
				t.Errorf("IstAnderePerson(%v, %s %s) = %v, erwartet %v", f.gesucht, f.konto.Vorname, f.konto.Nachname, ist, f.soll)
			}
		})
	}
}
