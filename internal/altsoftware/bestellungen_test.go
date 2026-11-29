package altsoftware

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// probeDokument ist ein Bestelldokument, wie Altsoftware es führt.
const probeDokument = `<Bestellung id=""7"" lieferantname=""Aus dem Dokument"" bestellwert=""1.025,50"" rabatt_betrag=""0"">` +
	`<Position isbn=""978-3-16"" haupttitel=""¬Das¬ Buch"" preis=""9.75"" menge=""2""><Exemplare><Ex en=""101""/><Ex en=""102""/></Exemplare></Position>` +
	`<Position isbn="""" haupttitel="""" preis=""6"" menge=""x""><Exemplare><Ex en=""103""/></Exemplare></Position></Bestellung>`

// Positionen und Exemplare kommen aus dem Dokument, der Lieferant aus seiner Tabelle und nur ohne sie aus
// dem Dokument. Ein abgeschnittenes Dokument gilt bis zur Schnittstelle, und was nie bestellt wurde, ist
// keine Bestellung.
func TestLeseBestellungen(t *testing.T) {
	bestellungen, err := leseBestellungen(strings.NewReader("Buchungsnummer,BestellDatum,LieferantenId,DirekterwerbOrderDocument\n"+
		"7,\"03/04/20 10:11:12\",39,\""+probeDokument+"\"\n"+
		"8,\"03/05/20 00:00:00\",0,\""+probeDokument[:283]+"\"\n"+
		"9,\"03/06/20 00:00:00\",0,\n"+
		"10,,39,\""+probeDokument+"\"\n"), map[string]string{"39": "Buchhandlung Muster"})
	if err != nil {
		t.Fatalf("leseBestellungen: %v", err)
	}
	buch := Bestellposition{Titel: "Das Buch", ISBN: "978-3-16", Menge: 2, Preis: 975, Exemplare: []string{"101", "102"}}
	want := []Bestellung{
		{ID: "7", Lieferant: "Buchhandlung Muster", Bestellt: time.Date(2020, 3, 4, 10, 11, 12, 0, time.UTC), Wert: 102550,
			Positionen: []Bestellposition{buch, {Preis: 600, Exemplare: []string{"103"}}}},
		{ID: "8", Lieferant: "Aus dem Dokument", Bestellt: time.Date(2020, 3, 5, 0, 0, 0, 0, time.UTC), Wert: 102550,
			Positionen: []Bestellposition{buch}},
		{ID: "9", Lieferant: "[ohne Lieferant, Altsoftware 9]", Bestellt: time.Date(2020, 3, 6, 0, 0, 0, 0, time.UTC)},
	}
	if diff := cmp.Diff(want, bestellungen); diff != "" {
		t.Errorf("leseBestellungen (-erwartet +ist):\n%s", diff)
	}
}
