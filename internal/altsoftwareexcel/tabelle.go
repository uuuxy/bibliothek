package altsoftwareexcel

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// zeilenspalte zählt die Zeilen der Tabelle in der Reihenfolge der Datenbank; das Modell selbst
// ordnet sie um, damit sie sich besser packen lassen.
const zeilenspalte = "__XL_RowNumber"

// Datentypen nach OLE DB, wie das Modell sie nennt.
const (
	typText   = "130"
	typDatum  = "7"
	typWahr   = "11"
	typGanz   = "20"
	typInt    = "3"
	typKurz   = "2"
	typKomma  = "5"
	typBetrag = "6"
)

// Tabelle ist eine Tabelle aus der bisherigen Bibliothekssoftware: Spaltennamen und Felder, wie mdb-export sie schreibt.
type Tabelle struct {
	Spalten []string
	zeilen  [][]wert
	typen   []string
}

// Zeilen zählt die Zeilen der Tabelle.
func (t Tabelle) Zeilen() int { return len(t.zeilen) }

func (m *Mappe) leseTabelle(ort tabellenort) (Tabelle, error) {
	spalten, err := m.leseSpalten(ort)
	if err != nil {
		return Tabelle{}, err
	}
	var t Tabelle
	var reihenfolge []wert
	var werte [][]wert
	for _, s := range spalten {
		w, err := m.leseWerte(ort.ordner, s)
		if err != nil {
			return Tabelle{}, fmt.Errorf("spalte %s: %w", s.name, err)
		}
		if s.name == zeilenspalte {
			reihenfolge = w
			continue
		}
		t.Spalten, t.typen, werte = append(t.Spalten, s.name), append(t.typen, s.typ), append(werte, w)
	}
	if reihenfolge == nil {
		return Tabelle{}, fmt.Errorf("spalte %s fehlt", zeilenspalte)
	}
	folge := make([]int, len(reihenfolge))
	for i := range folge {
		folge[i] = i
	}
	sort.SliceStable(folge, func(a, b int) bool { return reihenfolge[folge[a]].zahl < reihenfolge[folge[b]].zahl })
	t.zeilen = make([][]wert, len(folge))
	for z, i := range folge {
		t.zeilen[z] = make([]wert, len(werte))
		for s, w := range werte {
			if len(w) != len(folge) {
				return Tabelle{}, fmt.Errorf("spalte %s hat %d von %d Zeilen", t.Spalten[s], len(w), len(folge))
			}
			t.zeilen[z][s] = w[i]
		}
	}
	return t, nil
}

// SchreibeCSV schreibt die Tabelle in der Form von mdb-export, die internal/altsoftware liest: Texte in
// Anführungszeichen, leere Felder ohne, Datum als Monat/Tag/Jahr mit zweistelligem Jahr. Die Spalten in
// ohne fehlen in der Ausgabe.
func (t Tabelle) SchreibeCSV(ziel io.Writer, ohne ...string) error {
	var spalten []int
	var kopf []string
	for s, name := range t.Spalten {
		if !slices.Contains(ohne, name) {
			spalten, kopf = append(spalten, s), append(kopf, name)
		}
	}
	w := bufio.NewWriter(ziel)
	if _, err := w.WriteString(strings.Join(kopf, ",") + "\n"); err != nil {
		return err
	}
	for _, zeile := range t.zeilen {
		satz, err := t.satz(zeile, spalten)
		if err != nil {
			return err
		}
		if _, err := w.WriteString(satz + "\n"); err != nil {
			return err
		}
	}
	return w.Flush()
}

// satz ist eine Zeile der CSV mit den genannten Spalten.
func (t Tabelle) satz(zeile []wert, spalten []int) (string, error) {
	felder := make([]string, len(spalten))
	for i, s := range spalten {
		text, err := zeile[s].csv(t.typen[s])
		if err != nil {
			return "", fmt.Errorf("spalte %s: %w", t.Spalten[s], err)
		}
		felder[i] = text
	}
	return strings.Join(felder, ","), nil
}

// Text liest ein Feld als Text, leer bei einem leeren Feld oder einer Spalte, die es nicht gibt.
func (t Tabelle) Text(zeile int, spalte string) string {
	for s, name := range t.Spalten {
		if name != spalte {
			continue
		}
		if feld := t.zeilen[zeile][s]; feld.istText {
			return feld.text
		} else if !feld.leer {
			return zahlText(feld.zahl)
		}
	}
	return ""
}

func (w wert) csv(typ string) (string, error) {
	if w.leer {
		return "", nil
	}
	if w.istText != (typ == typText) {
		return "", fmt.Errorf("ein wert passt nicht zum datentyp %s", typ)
	}
	switch typ {
	case typText:
		return `"` + strings.ReplaceAll(w.text, `"`, `""`) + `"`, nil
	case typDatum:
		return datumText(w.zahl), nil
	case typWahr:
		if w.zahl != 0 {
			return "1", nil
		}
		return "0", nil
	case typGanz, typInt, typKurz, typKomma, typBetrag:
		return zahlText(w.zahl), nil
	}
	return "", fmt.Errorf("unbekannter datentyp %s", typ)
}

func zahlText(z float64) string {
	if istGanz(z) {
		return strconv.FormatInt(int64(z), 10)
	}
	return strconv.FormatFloat(z, 'f', -1, 64)
}

// datumText rechnet ein OLE-Datum um: Tage seit dem 30.12.1899, die Uhrzeit als Bruchteil. Die bisherige Bibliothekssoftware
// speichert ohne Zeitzone.
func datumText(tage float64) string {
	sekunden := math.Floor(tage*24*60*60 + 0.5)
	return time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).
		Add(time.Duration(sekunden) * time.Second).Format("01/02/06 15:04:05")
}
