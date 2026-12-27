package katalog

import (
	"context"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"bibliothek/internal/repository"
)

func TestLeseCSVZeilen(t *testing.T) {
	faelle := []struct {
		name      string
		csvData   string
		expect    [][]string
		expectErr bool
	}{
		{
			name:    "Comma separated",
			csvData: "isbn,titel,autor\n9781234567890,Buch1,Autor1\n9780987654321,Buch2,Autor2",
			expect: [][]string{
				{"isbn", "titel", "autor"},
				{"9781234567890", "Buch1", "Autor1"},
				{"9780987654321", "Buch2", "Autor2"},
			},
			expectErr: false,
		},
		{
			name:    "Semicolon separated",
			csvData: "isbn;titel;autor\n9781234567890;Buch1;Autor1\n9780987654321;Buch2;Autor2",
			expect: [][]string{
				{"isbn", "titel", "autor"},
				{"9781234567890", "Buch1", "Autor1"},
				{"9780987654321", "Buch2", "Autor2"},
			},
			expectErr: false,
		},
		{
			name:      "Empty data",
			csvData:   "",
			expect:    nil,
			expectErr: true,
		},
		{
			name:      "Malformed CSV",
			csvData:   "isbn,titel\n\"abc\n", // wrong number of fields
			expect:    nil,
			expectErr: true,
		},
	}

	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			r := strings.NewReader(f.csvData)
			ergebnis, err := leseCSVZeilen(r)
			if f.expectErr {
				if err == nil {
					t.Errorf("leseCSVZeilen(…) = nil, erwartet einen Fehler")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if !cmp.Equal(ergebnis, f.expect) {
					t.Errorf("leseCSVZeilen(r) = %v, erwartet %v", ergebnis, f.expect)
				}
			}
		})
	}
}

func TestDetermineColumnIndices(t *testing.T) {
	faelle := []struct {
		name            string
		header          []string
		expectedIdx     map[string]int
		expectedHasHead bool
	}{
		{
			name:   "Valid Header",
			header: []string{"ISBN", "Titel", "Autor", "Fach", "Klasse", "Bestand"},
			expectedIdx: map[string]int{
				"isbn":    0,
				"titel":   1,
				"autor":   2,
				"fach":    3,
				"klasse":  4,
				"bestand": 5,
			},
			expectedHasHead: true,
		},
		{
			name:   "Missing some optional headers",
			header: []string{"ISBN", "Title", "Author"},
			expectedIdx: map[string]int{
				"isbn":    0,
				"titel":   1,
				"autor":   2,
				"fach":    -1,
				"klasse":  -1,
				"bestand": -1,
			},
			expectedHasHead: true,
		},
		{
			name:   "No header, guess from data",
			header: []string{"9781234567890", "Der Hobbit", "3"},
			expectedIdx: map[string]int{
				"isbn":    0,
				"titel":   1,
				"autor":   -1,
				"fach":    -1,
				"klasse":  -1,
				"bestand": 2,
			},
			expectedHasHead: false,
		},
	}

	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			idx, mitKopf := bestimmeSpalten(f.header)
			if mitKopf != f.expectedHasHead {
				t.Errorf("bestimmeSpalten(f.header) = %v, erwartet hasHeader=%v", mitKopf, f.expectedHasHead)
			}
			if !cmp.Equal(idx, f.expectedIdx) {
				t.Errorf("bestimmeSpalten(f.header) = %v, erwartet %v", idx, f.expectedIdx)
			}
		})
	}
}

func TestErrateSpaltenAusInhalt(t *testing.T) {
	faelle := []struct {
		name     string
		header   []string
		initIdx  map[string]int
		expected map[string]int
	}{
		{
			name:   "Guess ISBN, Titel, and Bestand",
			header: []string{"978-3-16-148410-0", "Ein sehr langes Buch", "15"},
			initIdx: map[string]int{
				"isbn":    -1,
				"titel":   -1,
				"autor":   -1,
				"fach":    -1,
				"klasse":  -1,
				"bestand": -1,
			},
			expected: map[string]int{
				"isbn":    0,
				"titel":   1,
				"autor":   -1,
				"fach":    -1,
				"klasse":  -1,
				"bestand": 2,
			},
		},
		{
			name:   "Guess ISBN 979 and partial missing",
			header: []string{"9791234567890", "Test"},
			initIdx: map[string]int{
				"isbn":    -1,
				"titel":   -1,
				"autor":   -1,
				"fach":    -1,
				"klasse":  -1,
				"bestand": -1,
			},
			expected: map[string]int{
				"isbn":    0,
				"titel":   1,
				"autor":   -1,
				"fach":    -1,
				"klasse":  -1,
				"bestand": -1,
			},
		},
	}

	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			errateSpaltenAusInhalt(f.header, f.initIdx)
			if !cmp.Equal(f.initIdx, f.expected) {
				t.Errorf("f.initIdx = %v, erwartet %v", f.initIdx, f.expected)
			}
		})
	}
}

// Excel lässt leere Zellen am Ende einer Zeile weg. Endet die Zeile vor der Spalte der ISBN, ist
// die ISBN leer und die Zeile wird übersprungen; der Import läuft weiter.
func TestVerarbeiteImportZeile_ZeileEndetVorDerISBN(t *testing.T) {
	konfig := importZeile{
		Zeile:   []string{"Mathematik 7"},
		Spalten: map[string]int{"titel": 0, "isbn": 1, "autor": -1, "fach": -1, "klasse": -1, "bestand": -1},
	}
	eintrag, err := verarbeiteImportZeile(context.Background(), konfig)
	if err != nil || eintrag != nil {
		t.Errorf("verarbeiteImportZeile = %v, %v; erwartet eine übersprungene Zeile", eintrag, err)
	}
}

// Anzahlen ab tausend stehen in den Meldungen wie auf der Seite: „1.234“.
func TestListenimport_MeldungenMitPunkt(t *testing.T) {
	if _, antwort := importAntwort(1234, 1005, nil); antwort["message"] != "1.234 Titel importiert, 1.005 fehlgeschlagen" {
		t.Errorf("importAntwort(1234, 1005) = %v", antwort["message"])
	}
	_, antwort := pruefeImportMenge([]repository.KatalogTitel{{Bestand: repository.HoechstensNummernJeVergabe + 1}})
	const erwartet = "Nichts importiert: Die Liste nennt zusammen 200.001 Exemplare, auf einmal gehen höchstens 200.000. " +
		"Steht in der Spalte des Bestands wirklich die Stückzahl?"
	if antwort["error"] != erwartet {
		t.Errorf("pruefeImportMenge(200001) = %v, erwartet %q", antwort["error"], erwartet)
	}
}
