package service

import (
	"context"
	"errors"
	"testing"

	"bibliothek/internal/repository"

	"github.com/google/go-cmp/cmp"
)

// TestErkenneExemplar: Die Suche im Medienkatalog fragt „welches Exemplar ist das?" in der
// Reihenfolge der Theke: erst der Barcode, dann das Etikett von der bisherigen Bibliothekssoftware (EAN-13 →
// Mediennummer), zuletzt die Nummer, die darauf gedruckt ist. Ein Fehler der Datenbank kommt als Fehler an; verschluckt sähe er aus wie eine
// unbekannte Nummer.
func TestErkenneExemplar(t *testing.T) {
	dbFehler := errors.New("verbindung weg")
	exemplar := &repository.Exemplar{ID: "ex-1", TitelID: "titel-1", BarcodeID: "B-12345"}
	altesEtikett := &repository.Exemplar{ID: "ex-2", TitelID: "titel-2", BarcodeID: "76887"}
	ausgesondert := &repository.Exemplar{ID: "ex-3", TitelID: "titel-3", BarcodeID: "B-99", IstAusgesondert: true}
	uebernommen := &repository.Exemplar{ID: "ex-5", TitelID: "titel-5", BarcodeID: "7688700012351"}
	mitAngaben := &repository.Exemplar{ID: "ex-4", TitelID: "titel-4", BarcodeID: "B-7", Titel: "Der Wald im Winter",
		Autor: "Beispiel, Anna", ISBN: "9783060158423", CoverURL: "/cover/wald.jpg", Signatur: "KS 11 / Bei",
		TitelSignatur: "Nat / Bei", Standort: "Magazin"}

	// nurUnter liefert das Exemplar genau für diesen Barcode.
	nurUnter := func(barcode string, ex *repository.Exemplar) func(context.Context, string) (*repository.Exemplar, error) {
		return func(_ context.Context, gefragt string) (*repository.Exemplar, error) {
			if gefragt == barcode {
				return ex, nil
			}
			return nil, nil
		}
	}

	faelle := []struct {
		name       string
		wert       string
		exemplare  func(context.Context, string) (*repository.Exemplar, error)
		aufdrucke  map[string][]string
		soll       *ExemplarTreffer
		sollFehler error
	}{
		{
			name: "Barcode eines Exemplars", wert: "B-12345", exemplare: nurUnter("B-12345", exemplar),
			soll: &ExemplarTreffer{ID: "ex-1", TitelID: "titel-1", Barcode: "B-12345"},
		},
		{
			name: "Etikett aus der bisherigen Bibliothekssoftware: die EAN-13 führt zur Mediennummer", wert: "7688700012351",
			exemplare: nurUnter("76887", altesEtikett),
			soll:      &ExemplarTreffer{ID: "ex-2", TitelID: "titel-2", Barcode: "76887"},
		},
		{
			name: "Code-39-Etikett: das mitgelieferte Prüfzeichen fällt weg", wert: "B-12345J",
			exemplare: nurUnter("B-12345", exemplar),
			soll:      &ExemplarTreffer{ID: "ex-1", TitelID: "titel-1", Barcode: "B-12345"},
		},
		{
			name: "ausgesondertes Exemplar", wert: "B-99", exemplare: nurUnter("B-99", ausgesondert),
			soll: &ExemplarTreffer{ID: "ex-3", TitelID: "titel-3", Barcode: "B-99", Ausgesondert: true},
		},
		{
			name: "mit den Angaben für die Zeile im Bücherstapel", wert: "B-7", exemplare: nurUnter("B-7", mitAngaben),
			soll: &ExemplarTreffer{ID: "ex-4", TitelID: "titel-4", Barcode: "B-7", Titel: "Der Wald im Winter",
				Autor: "Beispiel, Anna", ISBN: "9783060158423", CoverURL: "/cover/wald.jpg", Signatur: "KS 11 / Bei",
				TitelSignatur: "Nat / Bei", Standort: "Magazin"},
		},
		{
			name: "die gedruckte Nummer eines alten Etiketts, getippt", wert: "76887",
			exemplare: nurUnter("7688700012351", uebernommen), aufdrucke: map[string][]string{"76887": {"7688700012351"}},
			soll: &ExemplarTreffer{ID: "ex-5", TitelID: "titel-5", Barcode: "7688700012351"},
		},
		{
			name: "trägt ein Exemplar die Nummer selbst, gilt dieses", wert: "76887",
			exemplare: nurUnter("76887", altesEtikett), aufdrucke: map[string][]string{"76887": {"7688700012351"}},
			soll: &ExemplarTreffer{ID: "ex-2", TitelID: "titel-2", Barcode: "76887"},
		},
		{
			name: "dieselbe Nummer auf zwei Etiketten: keines gilt", wert: "76887",
			exemplare: nurUnter("7688700012351", uebernommen),
			aufdrucke: map[string][]string{"76887": {"7688700012351", "7688700045656"}},
		},
		{name: "kein Exemplar", wert: "unbekannt", exemplare: nurUnter("B-12345", exemplar)},
		{
			name: "Fehler der Datenbank", wert: "B-12345",
			exemplare:  func(context.Context, string) (*repository.Exemplar, error) { return nil, dbFehler },
			sollFehler: dbFehler,
		},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			treffer, err := ErkenneExemplar(context.Background(), &katalogAttrappe{findeExemplar: f.exemplare, aufdrucke: f.aufdrucke}, f.wert)
			if !errors.Is(err, f.sollFehler) {
				t.Fatalf("Fehler %v, erwartet %v", err, f.sollFehler)
			}
			if !cmp.Equal(treffer, f.soll) {
				t.Errorf("Treffer %+v, erwartet %+v", treffer, f.soll)
			}
		})
	}
}
