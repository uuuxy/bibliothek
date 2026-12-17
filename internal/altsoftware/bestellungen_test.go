package altsoftware

import (
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pkg/betrag"

	"github.com/google/go-cmp/cmp"
)

// probeDokument ist ein Bestelldokument, wie die bisherige Bibliothekssoftware es führt.
const probeDokument = `<Bestellung id=""7"" lieferantname=""Aus dem Dokument"" bestellwert=""1.025,50"" rabatt_betrag=""0"">` +
	`<Position isbn=""978-3-16"" haupttitel=""¬Das¬ Buch"" preis=""9.75"" rabatt=""12"" menge=""2""><Exemplare><Ex en=""101""/><Ex en=""""/><Ex en=""102""/></Exemplare></Position>` +
	`<Position isbn="""" haupttitel="""" preis=""6"" menge=""x""><Exemplare><Ex en=""103""/></Exemplare></Position></Bestellung>`

// Positionen und Exemplare kommen aus dem Dokument, der Lieferant aus seiner Tabelle und nur ohne sie aus
// dem Dokument. Ein abgeschnittenes Dokument gilt bis zur Schnittstelle, und was nie bestellt wurde oder
// keine Nummer hat, ist keine Bestellung. Der Preis ist der nach Rabatt.
func TestLeseBestellungen(t *testing.T) {
	bestellungen, err := leseBestellungen(strings.NewReader("Buchungsnummer,BestellDatum,LieferantenId,DirekterwerbOrderDocument\n"+
		"7,\"03/04/20 10:11:12\",39,\""+probeDokument+"\"\n"+
		"8,\"03/05/20 00:00:00\",0,\""+probeDokument[:297]+"\"\n"+
		"9,\"03/06/20 00:00:00\",0,\n"+
		"10,,39,\""+probeDokument+"\"\n"+
		",\"03/07/20 00:00:00\",39,\""+probeDokument+"\"\n"), map[string]string{"39": "Buchhandlung Muster"})
	if err != nil {
		t.Fatalf("leseBestellungen: %v", err)
	}
	buch := Bestellposition{Titel: "Das Buch", ISBN: "978-3-16", Menge: 2, Preis: 858, Ladenpreis: 975, Rabatt: 1200,
		Exemplare: []string{"101", "102"}}
	want := []Bestellung{
		{ID: "7", Lieferant: "Buchhandlung Muster", Bestellt: time.Date(2020, 3, 4, 10, 11, 12, 0, time.UTC), Wert: 102550,
			Positionen: []Bestellposition{buch, {Preis: 600, Ladenpreis: 600, Exemplare: []string{"103"}}}},
		{ID: "8", Lieferant: "Aus dem Dokument", Bestellt: time.Date(2020, 3, 5, 0, 0, 0, 0, time.UTC), Wert: 102550,
			Positionen: []Bestellposition{buch}},
		{ID: "9", Lieferant: "[ohne Lieferant, die bisherige Bibliothekssoftware 9]", Bestellt: time.Date(2020, 3, 6, 0, 0, 0, 0, time.UTC)},
	}
	if diff := cmp.Diff(want, bestellungen); diff != "" {
		t.Errorf("leseBestellungen (-erwartet +ist):\n%s", diff)
	}
}

// Der Rabatt steht in Prozent da, mit Punkt oder Komma, und fehlt bei mancher Position; gerundet wird auf
// den Cent.
func TestNachRabatt(t *testing.T) {
	for _, f := range []struct {
		preis, rabatt string
		want          betrag.Cent
	}{
		{"10", "12", 880}, {"9,75", "12,0", 858}, {"9.95", "10", 896}, {"9.99", "12.5", 874}, {"5", "", 500}, {"5", "0", 500}, {"0", "12", 0},
	} {
		if got := nachRabatt(preisAus(f.preis), preisAus(f.rabatt)); got != f.want {
			t.Errorf("nachRabatt(%s, %s) = %d, erwartet %d", f.preis, f.rabatt, got, f.want)
		}
	}
}

// Was das Dokument nennt, gilt nur für die Exemplare der Bestellung: Die Nummer eines ausgesonderten Buchs
// trägt heute ein anderes. Ist das Dokument abgeschnitten, füllt der Rest zuerst die Zeile seines Titels.
func TestPositionen(t *testing.T) {
	lauf := bestelllauf{titel: []Titel{{ID: "T1", Haupttitel: "Eins"}, {ID: "T2", Haupttitel: "Zwei"}}, jeBestellung: map[string][]Exemplar{
		"7": {{Exemplarnummer: "101", TitelID: "T1", Preis: 880}, {Exemplarnummer: "102", TitelID: "T1", Preis: 880},
			{Exemplarnummer: "103", TitelID: "T1", Preis: 880}, {Exemplarnummer: "104", TitelID: "T1", Preis: 880},
			{Exemplarnummer: "201", TitelID: "T2", Preis: 500}, {Exemplarnummer: "202", TitelID: "T2", Preis: 500},
			{Exemplarnummer: "301", Preis: 100}},
		"8": {{Exemplarnummer: "55", TitelID: "T2"}},
	}}
	got := lauf.positionen(Bestellung{ID: "7", Positionen: []Bestellposition{
		{Titel: "Weg", Menge: 1, Preis: 400, Exemplare: []string{"55"}},
		{Titel: "Ohne Nummern", Menge: 2, Preis: 300},
		{Titel: "Eins", Menge: 3, Preis: 880, Exemplare: []string{"101", "99"}},
		{Menge: 0, Exemplare: nil},
	}})
	want := []bestellzeile{
		{Bestellposition: Bestellposition{Titel: "Weg", Menge: 1, Preis: 400, Exemplare: []string{"55"}}},
		{Bestellposition: Bestellposition{Titel: "Ohne Nummern", Menge: 2, Preis: 300}},
		{Bestellposition: Bestellposition{Titel: "Eins", Menge: 3, Preis: 880, Exemplare: []string{"101", "99", "102"}}, titelID: "T1"},
		{Bestellposition: Bestellposition{Titel: "Eins", Menge: 2, Preis: 880, Exemplare: []string{"103", "104"}}, titelID: "T1", ergaenzt: true},
		{Bestellposition: Bestellposition{Titel: "Zwei", Menge: 2, Preis: 500, Exemplare: []string{"201", "202"}}, titelID: "T2", ergaenzt: true},
		{Bestellposition: Bestellposition{Titel: "[ohne Titel, die bisherige Bibliothekssoftware ]", Menge: 1, Preis: 100, Exemplare: []string{"301"}}, ergaenzt: true},
	}
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(bestellzeile{})); diff != "" {
		t.Errorf("positionen (-erwartet +ist):\n%s", diff)
	}
}
