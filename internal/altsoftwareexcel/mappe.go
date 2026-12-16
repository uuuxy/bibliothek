// Package altsoftwareexcel liest die Tabellen aus der bisherigen Bibliothekssoftware, die Excel im Datenmodell einer Mappe ablegt.
//
// Die Schule führt die bisherige Bibliothekssoftware mit SQL Server. Excel lädt die Tabellen der Datenbank über „Daten
// abrufen“ ins Datenmodell (Power Pivot); die Blätter bleiben leer. Das Datenmodell ist eine
// Sicherung der Analysis Services in der Mappe (xl/model/item.data), für die es außerhalb von
// Excel keinen freien Leser gibt, der sich ohne fremde Programme ausführen ließe. Dieses Paket
// liest das Format selbst: Behälter (sicherung.go), Kompression (xpress.go), Beschreibung der
// Tabellen (modell.go) und Spalten (spalten.go, woerterbuch.go).
//
// Die Ausgabe hat die Form von mdb-export, die internal/altsoftware liest.
package altsoftwareexcel

import (
	"archive/zip"
	"bibliothek/internal/pkg/closeutil"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
)

// modellPfad ist der Ort des Datenmodells in der Mappe.
const modellPfad = "xl/model/item.data"

// modellHoechstens begrenzt das entpackte Datenmodell.
const modellHoechstens = 1 << 30

// errOhneDatenmodell heißt: Die Datei ist keine Excel-Mappe mit Datenmodell.
var errOhneDatenmodell = errors.New("die datei ist keine Excel-Mappe mit datenmodell")

// Mappe ist eine geöffnete Excel-Mappe mit Datenmodell.
type Mappe struct {
	sicherung *sicherung
	orte      map[string]tabellenort
}

// Oeffne öffnet eine Excel-Mappe und liest das Verzeichnis ihres Datenmodells.
func Oeffne(datei io.ReaderAt, groesse int64) (*Mappe, error) {
	archiv, err := zip.NewReader(datei, groesse)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errOhneDatenmodell, err)
	}
	eintrag, err := archiv.Open(modellPfad)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errOhneDatenmodell, err)
	}
	defer closeutil.Schliesse(eintrag, "datenmodell")
	daten, err := io.ReadAll(io.LimitReader(eintrag, modellHoechstens+1))
	if err != nil {
		return nil, fmt.Errorf("datenmodell lesen: %w", err)
	}
	if len(daten) > modellHoechstens {
		return nil, fmt.Errorf("datenmodell ist größer als %d MB", modellHoechstens>>20)
	}
	return oeffneModell(daten)
}

func oeffneModell(daten []byte) (*Mappe, error) {
	s, err := oeffneSicherung(daten)
	if err != nil {
		return nil, fmt.Errorf("datenmodell: %w", err)
	}
	return &Mappe{sicherung: s, orte: findeTabellen(s)}, nil
}

// HatTabelle sagt, ob die Mappe die Tabelle führt.
func (m *Mappe) HatTabelle(name string) bool {
	_, ok := m.orte[name]
	return ok
}

// Tabellen nennt die Tabellen der Mappe, geordnet nach ihrem Namen.
func (m *Mappe) Tabellen() []string {
	return slices.Sorted(maps.Keys(m.orte))
}

// Lese liest eine Tabelle mit allen Spalten, die Zeilen in der Reihenfolge der Datenbank.
func (m *Mappe) Lese(name string) (Tabelle, error) {
	ort, ok := m.orte[name]
	if !ok {
		return Tabelle{}, fmt.Errorf("tabelle %s fehlt in der mappe", name)
	}
	t, err := m.leseTabelle(ort)
	if err != nil {
		return Tabelle{}, fmt.Errorf("tabelle %s: %w", name, err)
	}
	return t, nil
}
