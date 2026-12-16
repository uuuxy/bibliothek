package altsoftware

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// Die Begründung ist Freitext; sie entscheidet, ob ein Buch als Verlust zählt.
func TestAbgangsgrund(t *testing.T) {
	for begruendung, want := range map[string]string{
		"":              grundAussortiert,
		"alter Bestand": grundAussortiert,
		"veraltet":      grundAussortiert,
		" Verlust":      grundVerlust,
		"Löschen Exemplare der Fehlbestandsliste: 01.02.2019": grundVerlust,
		"nicht auffindbar":                          grundVerlust,
		"beschädigt (Seiten fehlen, Schimmel usw.)": grundBeschaedigung,
		"Wasserschaden":                             grundBeschaedigung,
		"fällt auseinander":                         grundBeschaedigung,
		"falsch angelegt":                           grundBestandskorrektur,
		"Fehlexemplar":                              grundBestandskorrektur,
		"doppelte Eingabe":                          grundBestandskorrektur,
		"nicht lieferbar":                           grundBestandskorrektur,
		"Umzug in den Fachbereich Muster":           grundBestandskorrektur,
	} {
		if got := abgangsgrund(begruendung); got != want {
			t.Errorf("abgangsgrund(%q) = %s, erwartet %s", begruendung, got, want)
		}
	}
}

func TestLeseAusgesondert(t *testing.T) {
	liste, err := leseAusgesondert(strings.NewReader(
		"Buchungsnummer,Exemplarnummer,Abgangsdatum,Loeschbegruendung,Systematik,Haupttitel,Eigentumsvermerk,Status,Zugangsdatum\n" +
			"1,42,\"02/03/15 00:00:00\",\"Verlust\",\"LMF Deu 7\",\"¬Das¬  Buch\",\" Land Hessen\",1,\"05/06/10 00:00:00\"\n" +
			"2,43,\"02/04/15 00:00:00\",,0,,,0,\n" +
			"3,44,\"02/05/15 00:00:00\",\"falsch angelegt\",\"Ea\",\"Bestellt\",,3,\n" +
			"4,45,\"02/06/15 00:00:00\",\"falsch angelegt\",\"Ea\",\"Bedarf\",,10,\n"))
	if err != nil {
		t.Fatalf("leseAusgesondert: %v", err)
	}
	am := func(jahr, monat, tag int) time.Time {
		return time.Date(jahr, time.Month(monat), tag, 0, 0, 0, 0, time.UTC)
	}
	want := []Ausgesondert{
		{ID: "1", Exemplarnummer: "42", Titel: "Das Buch", Signatur: "LMF Deu 7", Vermerk: "Land Hessen", Grund: grundVerlust,
			Zugang: am(2010, 5, 6), Abgang: am(2015, 2, 3), IstLernmittel: true},
		{ID: "2", Exemplarnummer: "43", Titel: "[ohne Titel, die bisherige Bibliothekssoftware 2]", Grund: grundAussortiert, Abgang: am(2015, 2, 4)},
		{ID: "3", Exemplarnummer: "44", Titel: "Bestellt", Signatur: "Ea", Grund: grundBestandskorrektur, Abgang: am(2015, 2, 5), NieEingetroffen: true},
		{ID: "4", Exemplarnummer: "45", Titel: "Bedarf", Signatur: "Ea", Grund: grundBestandskorrektur, Abgang: am(2015, 2, 6), NieEingetroffen: true},
	}
	if diff := cmp.Diff(want, liste); diff != "" {
		t.Errorf("leseAusgesondert (-erwartet +ist):\n%s", diff)
	}
}
