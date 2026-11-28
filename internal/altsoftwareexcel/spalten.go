package altsoftwareexcel

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// Nummern der Werte: 2 heißt leer, die Werte des Wörterbuchs zählen ab 3.
const (
	nummerLeer  = 2
	nummerErste = 3
)

// ausGepacktem steht in einer Wiederholung statt eines Werts: Die Werte folgen im gepackten Teil,
// ab der Stelle, bis zu der schon gelesen ist.
const ausGepacktem = 0xFFFFFFFF

var errSpalte = errors.New("die werte der spalte sind beschädigt")

// leseNummern liest je Zeile die Nummer des Werts. Je Abschnitt stehen erst die Wiederholungen
// (Wert, Anzahl), dann die gepackten Werte in Wörtern zu 64 Bit.
func leseNummern(daten []byte, segmente []segment) ([]uint32, error) {
	var nummern []uint32
	for _, sg := range segmente {
		anzahl, rest, err := leseZaehler(daten, 8)
		if err != nil {
			return nil, err
		}
		wiederholungen := rest[:8*anzahl]
		woerter, rest, err := leseZaehler(rest[8*anzahl:], 8)
		if err != nil {
			return nil, err
		}
		gepackt := rest[:8*woerter]
		daten = rest[8*woerter:]
		if nummern, err = sg.fuegeAn(nummern, wiederholungen, gepackt); err != nil {
			return nil, err
		}
	}
	if len(daten) != 0 {
		return nil, fmt.Errorf("%w: %d Byte zu viel", errSpalte, len(daten))
	}
	return nummern, nil
}

// leseZaehler liest eine Zahl, die sagt, wie viele Stücke von je breite Byte folgen.
func leseZaehler(daten []byte, breite int) (int, []byte, error) {
	if len(daten) < 8 {
		return 0, nil, errSpalte
	}
	n := binary.LittleEndian.Uint64(daten)
	daten = daten[8:]
	if n > uint64(len(daten)/breite) {
		return 0, nil, errSpalte
	}
	return int(n), daten, nil
}

func (sg segment) fuegeAn(nummern []uint32, wiederholungen, gepackt []byte) ([]uint32, error) {
	ende := len(nummern) + sg.zeilen
	stelle := 0 // im gepackten Teil
	for ; len(wiederholungen) > 0 && len(nummern) < ende; wiederholungen = wiederholungen[8:] {
		wert := binary.LittleEndian.Uint32(wiederholungen)
		anzahl := int(binary.LittleEndian.Uint32(wiederholungen[4:]))
		if anzahl > ende-len(nummern) {
			anzahl = ende - len(nummern) // die letzte füllt den Abschnitt auf
		}
		// Im gepackten Teil steht an der Stelle des Werts, wie weit schon gelesen ist.
		if uint64(wert)+uint64(stelle) != ausGepacktem {
			for range anzahl {
				nummern = append(nummern, wert)
			}
			continue
		}
		for k := range anzahl {
			n, err := sg.gepackterWert(gepackt, stelle+k)
			if err != nil {
				return nil, err
			}
			nummern = append(nummern, n)
		}
		stelle += anzahl
	}
	if len(nummern) < ende {
		return nil, fmt.Errorf("%w: der abschnitt ist zu kurz", errSpalte)
	}
	return nummern, nil
}

func (sg segment) gepackterWert(gepackt []byte, stelle int) (uint32, error) {
	if sg.fortlaufen {
		return sg.minimum + uint32(stelle), nil
	}
	jeWort := 64 / int(sg.bits)
	wort := stelle / jeWort * 8
	if wort+8 > len(gepackt) {
		return 0, fmt.Errorf("%w: gepackter wert %d fehlt", errSpalte, stelle)
	}
	w := binary.LittleEndian.Uint64(gepackt[wort:])
	versatz := sg.bits * uint(stelle%jeWort)
	return sg.minimum + uint32(w>>versatz&(1<<sg.bits-1)), nil
}

// wert ist ein Feld der Tabelle: Text, Zahl oder leer.
type wert struct {
	leer    bool
	istText bool
	text    string
	zahl    float64
}

// leseWerte liest die Werte einer Spalte in der Reihenfolge, in der das Modell sie führt.
func (m *Mappe) leseWerte(ordner string, s spalte) ([]wert, error) {
	roh, err := m.sicherung.lese(ordner + s.werte)
	if err != nil {
		return nil, err
	}
	nummern, err := leseNummern(roh, s.segmente)
	if err != nil {
		return nil, err
	}
	if s.gehasht {
		return m.ausWoerterbuch(ordner, s, nummern)
	}
	werte := make([]wert, len(nummern))
	for i, n := range nummern {
		if n == nummerLeer {
			werte[i] = wert{leer: true}
			continue
		}
		z := float64(int64(n) + s.basis)
		if !s.ganzzahlig {
			z /= s.teiler
		}
		werte[i] = wert{zahl: z}
	}
	return werte, nil
}

func (m *Mappe) ausWoerterbuch(ordner string, s spalte, nummern []uint32) ([]wert, error) {
	var buch []wert
	if s.woerterbuch != "" {
		roh, err := m.sicherung.lese(ordner + s.woerterbuch)
		if err != nil {
			return nil, err
		}
		if buch, err = leseWoerterbuch(roh); err != nil {
			return nil, err
		}
	}
	werte := make([]wert, len(nummern))
	for i, n := range nummern {
		if n == nummerLeer {
			werte[i] = wert{leer: true}
			continue
		}
		if n < nummerErste || int(n-nummerErste) >= len(buch) {
			return nil, fmt.Errorf("%w: wert %d steht nicht im wörterbuch", errSpalte, n)
		}
		werte[i] = buch[n-nummerErste]
	}
	return werte, nil
}

// istGanz sagt, ob sich die Zahl ohne Verlust als ganze Zahl schreiben lässt.
func istGanz(z float64) bool {
	return z == math.Trunc(z) && math.Abs(z) < 1<<53
}
