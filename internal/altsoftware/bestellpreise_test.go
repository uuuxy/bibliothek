package altsoftware

import (
	"testing"

	"bibliothek/internal/pkg/betrag"
)

// Ein Satz gilt nur, wenn alle Zeilen denselben Rabatt in ganzen Prozent tragen und die Zeilen, je Zeile
// gerundet, die Summe ergeben. Die Summen der Fälle ohne Satz sind die, die ein Satz ohne die jeweilige
// Regel ergäbe.
func TestSatzJeZeile(t *testing.T) {
	klassensatz := func(rabatt betrag.Cent) bestellzeile {
		return bestellzeile{Bestellposition: Bestellposition{Menge: 30, Ladenpreis: 995, Rabatt: rabatt}}
	}
	for _, f := range []struct {
		name   string
		zeilen []bestellzeile
		summe  betrag.Cent
		satz   int
		ok     bool
	}{
		{"je Zeile gerundet", []bestellzeile{klassensatz(1200)}, 26268, 12, true},
		{"je Buch gerundet", []bestellzeile{klassensatz(1200)}, 26280, 0, false},
		{"verschiedene Rabatte", []bestellzeile{klassensatz(1200), klassensatz(1000)}, 52536, 0, false},
		{"halbes Prozent", []bestellzeile{klassensatz(1250)}, 26268, 0, false},
		{"über hundert Prozent", []bestellzeile{klassensatz(10100)}, -298, 0, false},
		{"keine Zeile", nil, 0, 0, false},
		{"ohne Rabatt", []bestellzeile{{Bestellposition: Bestellposition{Menge: 3, Ladenpreis: 400}}}, 1200, 0, true},
	} {
		if satz, ok := satzJeZeile(f.zeilen, f.summe); satz != f.satz || ok != f.ok {
			t.Errorf("%s: satzJeZeile = %d, %t; erwartet %d, %t", f.name, satz, ok, f.satz, f.ok)
		}
	}
}

// Den Preis je Buch, den das Programm aus Ladenpreis und Nachlass rechnet, schrieb die Übernahme schon
// aus Ladenpreis und Rabatt in ganzen Prozent.
func TestNachRabattWieNachNachlass(t *testing.T) {
	for satz := 0; satz <= 100; satz++ {
		for _, preis := range []betrag.Cent{0, 1, 5, 499, 995, 1999, 12345} {
			if rabatt, nachlass := nachRabatt(preis, betrag.Cent(satz*100)), preis.NachNachlass(satz); rabatt != nachlass {
				t.Errorf("%d Cent bei %d %%: nach Rabatt %d, nach Nachlass %d", preis, satz, rabatt, nachlass)
			}
		}
	}
}
