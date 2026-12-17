package altsoftware

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/repository"
)

// Die Bestellungen stehen in der Tabelle BestellungenMetaData der bisherigen Bibliothekssoftware, je Bestellung mit dem Dokument, das an
// den Lieferanten ging. Es nennt die Positionen und zu jeder die Nummern der Exemplare.

// Bestellung ist eine Bestellung aus der bisherigen Bibliothekssoftware.
type Bestellung struct {
	ID         string // Buchungsnummer; darauf zeigt Exemplar.BestellungenMetaDataId
	Lieferant  string
	Bestellt   time.Time
	Wert       betrag.Cent
	Positionen []Bestellposition
}

// Bestellposition ist eine Zeile der Bestellung.
type Bestellposition struct {
	Titel, ISBN string
	Menge       int
	// Preis ist der Preis eines Buchs nach Rabatt (nachRabatt).
	Preis betrag.Cent
	// Ladenpreis und Rabatt stehen so im Dokument, der Rabatt in Hundertsteln eines Prozents. Eine
	// Zeile, die das Dokument nicht nennt (ergaenze), hat keinen von beiden.
	Ladenpreis, Rabatt betrag.Cent
	// Exemplare sind die Exemplarnummern, die zu der Zeile gehören.
	Exemplare []string
}

// leseBestellungen liest die Tabelle BestellungenMetaData. Was kein Bestelldatum trägt, ist nie an den
// Lieferanten gegangen und keine Bestellung; es steht in den Altdaten.
func leseBestellungen(r io.Reader, lieferanten map[string]string) ([]Bestellung, error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, err
	}
	if err := spaltenDa(zeilen, "Buchungsnummer", "BestellDatum", "LieferantenId", "DirekterwerbOrderDocument"); err != nil {
		return nil, err
	}
	var bestellungen []Bestellung
	for _, z := range zeilen {
		bestellt, ok := datumAus(z["BestellDatum"])
		id := strings.TrimSpace(z["Buchungsnummer"])
		if !ok || id == "" {
			continue
		}
		b := Bestellung{ID: id, Bestellt: bestellt,
			Lieferant: lieferanten[strings.TrimSpace(z["LieferantenId"])]}
		b.leseDokument(z["DirekterwerbOrderDocument"])
		if b.Lieferant == "" {
			b.Lieferant = "[ohne Lieferant, die bisherige Bibliothekssoftware " + b.ID + "]"
		}
		bestellungen = append(bestellungen, b)
	}
	return bestellungen, nil
}

// leseDokument liest die Positionen aus dem Dokument der Bestellung. Bei einer großen Bestellung bricht
// es ab, weil die Mappe ein Feld nach 32.767 Zeichen kürzt; was davor steht, gilt. Die Exemplare, die
// dadurch fehlen, ergänzt der Schreiber aus dem Bestand.
func (b *Bestellung) leseDokument(dokument string) {
	leser := xml.NewDecoder(strings.NewReader(dokument))
	for {
		zeichen, err := leser.Token()
		if err != nil {
			return
		}
		if element, ok := zeichen.(xml.StartElement); ok {
			b.nimmElement(element)
		}
	}
}

func (b *Bestellung) nimmElement(e xml.StartElement) {
	werte := make(map[string]string, len(e.Attr))
	for _, a := range e.Attr {
		werte[a.Name.Local] = strings.TrimSpace(a.Value)
	}
	switch e.Name.Local {
	case "Bestellung":
		b.Wert = preisAus(werte["bestellwert"])
		if b.Lieferant == "" {
			b.Lieferant = werte["lieferantname"]
		}
	case "Position":
		menge, _ := strconv.Atoi(werte["menge"]) //nolint:errcheck // unlesbar ist 0, der Schreiber zählt dann die Exemplare
		ladenpreis, rabatt := preisAus(werte["preis"]), preisAus(werte["rabatt"])
		b.Positionen = append(b.Positionen, Bestellposition{
			Titel: repository.TiteltextNormalform(freitext(werte["haupttitel"])), ISBN: werte["isbn"],
			Menge: menge, Preis: nachRabatt(ladenpreis, rabatt), Ladenpreis: ladenpreis, Rabatt: rabatt,
		})
	case "Ex":
		if n := len(b.Positionen); n > 0 && werte["en"] != "" {
			p := &b.Positionen[n-1]
			p.Exemplare = append(p.Exemplare, werte["en"])
		}
	}
}

// nachRabatt ist der Preis, den die Schule zahlt. Das Dokument nennt je Position den Ladenpreis und den
// Rabatt in Prozent; seine Summe und der Preis am Exemplar sind schon gemindert. Der Rabatt ist gelesen wie
// ein Betrag, also in Hundertsteln.
func nachRabatt(preis, rabatt betrag.Cent) betrag.Cent {
	const ganz = 100_00
	return (preis*(ganz-rabatt) + ganz/2) / ganz
}
