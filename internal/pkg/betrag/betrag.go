// Package betrag führt Geldbeträge in ganzen Cent und schreibt sie in der deutschen Form: zwei
// Nachkommastellen mit Komma, Tausender mit Punkt wie die Oberfläche (formatEuro).
//
// Eine Stelle für Papier und Bildschirm: Briefe, Berichte und die Meldungen der Theke schreiben
// einen Betrag gleich.
package betrag

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// Cent ist ein Geldbetrag in ganzen Cent. Gerechnet wird in Cent, weil float64 einen Betrag wie
// 0,10 nicht genau kennt: Eine Summe oder ein Anteil, der auf einen halben Cent fällt, kippt sonst
// beim Runden. Die Datenbank führt Beträge als NUMERIC(10,2), die Oberfläche als Zahl in Euro;
// Cent liest und schreibt beide Formen genau, ohne Umweg über float64.
type Cent int64

// Text ist der Betrag ohne Währung: „12,50", „1.250,00".
func (c Cent) Text() string {
	return c.mitTrennern(",", ".")
}

// Euro ist der Betrag mit Euro-Zeichen: „12,50 €".
func (c Cent) Euro() string {
	return c.Text() + " €"
}

// Mal ist der Betrag n-mal, etwa der Preis einer Position mit ihrer Menge.
func (c Cent) Mal(n int) Cent {
	return c * Cent(n)
}

// NachNachlass ist ein Betrag ab null nach prozent Prozent Nachlass, auf den Cent gerundet; ein
// halber Cent rundet auf. Der Einkaufspreis eines Exemplars ist der Ladenpreis nach dem Nachlass
// seiner Bestellung; die Summe der Bestellung rechnet je Zeile (ZeileNachNachlass).
func (c Cent) NachNachlass(prozent int) Cent {
	return (c*Cent(100-prozent) + 50) / 100
}

// ZeileNachNachlass ist der Betrag einer Bestellzeile: menge Stück zum Ladenpreis ab null nach
// prozent Prozent Nachlass, einmal für die ganze Zeile auf den Cent gerundet; ein halber Cent rundet
// auf. So rechnet eine Rechnung ihre Zeilen (EN 16931: der Zeilenbetrag mit höchstens zwei
// Nachkommastellen, die Summe gleich der der Zeilen) und so rechnete die bisherige
// Bibliothekssoftware ihre Bestellsumme. Je Exemplar gerundet wichen bis zu einem halben Cent je
// Buch ab.
func (c Cent) ZeileNachNachlass(menge, prozent int) Cent {
	return (c*Cent(menge)*Cent(100-prozent) + 50) / 100
}

// mitTrennern schreibt den Betrag in Euro mit zwei Nachkommastellen, dem Dezimaltrenner und
// zwischen je drei Stellen der Euro dem Tausendertrenner; ohne Tausendertrenner („") für
// Maschinen, die die Zahl lesen (JSON, Datenbank).
func (c Cent) mitTrennern(dezimal, tausender string) string {
	vorzeichen, wert := "", int64(c)
	if wert < 0 {
		vorzeichen, wert = "-", -wert
	}
	euro := gliedere(strconv.FormatInt(wert/100, 10), tausender)
	return fmt.Sprintf("%s%s%s%02d", vorzeichen, euro, dezimal, wert%100)
}

// Ganzzahl schreibt eine Anzahl wie die Oberfläche (formatZahl): „1.234“.
func Ganzzahl(n int) string {
	return gliedere(strconv.Itoa(n), ".")
}

// gliedere setzt den Trenner zwischen je drei Ziffern.
func gliedere(ziffern, trenner string) string {
	for i := len(ziffern) - 3; i > 0; i -= 3 {
		ziffern = ziffern[:i] + trenner + ziffern[i:]
	}
	return ziffern
}

// LeseEuro liest einen Betrag in Euro aus Text („12.5", „12,50", „12"). Mehr als zwei
// Nachkommastellen rundet es kaufmännisch auf den Cent, wie Postgres beim Schreiben in
// NUMERIC(10,2): Ein Betrag, den die Datenbank bisher gerundet übernahm, geht nicht verloren.
func LeseEuro(text string) (Cent, error) {
	zahl, ok := new(big.Rat).SetString(strings.Replace(strings.TrimSpace(text), ",", ".", 1))
	if !ok {
		return 0, fmt.Errorf("betrag: %q ist keine Zahl", text)
	}
	negativ := zahl.Sign() < 0
	// In Cent und um einen halben Cent vom Nullpunkt weg, damit das Abschneiden rundet.
	zahl.Abs(zahl).Mul(zahl, big.NewRat(100, 1)).Add(zahl, big.NewRat(1, 2))
	cent := new(big.Int).Quo(zahl.Num(), zahl.Denom())
	if !cent.IsInt64() {
		return 0, fmt.Errorf("betrag: %q ist zu groß", text)
	}
	if negativ {
		return Cent(-cent.Int64()), nil
	}
	return Cent(cent.Int64()), nil
}

// MarshalJSON schreibt den Betrag als Zahl in Euro mit zwei Nachkommastellen: 1250 → 12.50.
func (c Cent) MarshalJSON() ([]byte, error) {
	return []byte(c.mitTrennern(".", "")), nil
}

// UnmarshalJSON liest eine Zahl in Euro wie LeseEuro. null lässt den Wert stehen, wie
// encoding/json es für einen Unmarshaler vorsieht.
func (c *Cent) UnmarshalJSON(roh []byte) error {
	if string(roh) == "null" {
		return nil
	}
	wert, err := LeseEuro(string(roh))
	if err != nil {
		return err
	}
	*c = wert
	return nil
}

// Scan liest eine Spalte NUMERIC, die pgx als Text hereinreicht. Eine Zahl als float64 lehnt es
// ab: Sie hieße, dass die Abfrage den Betrag mit ::float8 umwandelt.
func (c *Cent) Scan(quelle any) error {
	var text string
	switch q := quelle.(type) {
	case string:
		text = q
	case []byte:
		text = string(q)
	case int64:
		*c = Cent(q * 100)
		return nil
	case nil:
		return errors.New("betrag: NULL statt eines Betrags")
	default:
		return fmt.Errorf("betrag: %T lässt sich nicht als Betrag lesen", quelle)
	}
	wert, err := LeseEuro(text)
	if err != nil {
		return err
	}
	*c = wert
	return nil
}

// Value schreibt den Betrag als Text in Euro, den Postgres in NUMERIC genau übernimmt.
func (c Cent) Value() (driver.Value, error) {
	return c.mitTrennern(".", ""), nil
}
