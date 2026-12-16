package altsoftware

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"bibliothek/internal/uebernahme"
)

// In diesen Tests testen wir die barcodeWunsch-Logik und reine Go-Methoden ohne Datenbank.
func TestSchreiber_barcodeWunsch(t *testing.T) {
	prot, err := uebernahme.NewProtokoll(filepath.Join(t.TempDir(), "prot.log"), "altsoftware_id")
	if err != nil {
		t.Fatalf("NewProtokoll: %v", err)
	}
	s := newSchreiber(nil, prot, OptionenVorgabe(time.Now()))

	t.Run("Fremdbarcode gewinnt", func(t *testing.T) {
		e := Exemplar{ID: "E1", Exemplarnummer: "101", Bibliotheksnummer: "1"}
		fremd := "FREMD123"

		got := s.barcodeWunsch(e, fremd)
		if got != fremd {
			t.Errorf("s.barcodeWunsch(e, fremd) = %q, erwartet %q", got, fremd)
		}
	})

	// Das Ersatzetikett klebt am Buch, auch wenn die Exemplarnummer aus der bisherigen Bibliothekssoftware fehlt oder unlesbar
	// ist. Vorher brach barcodeWunsch dann ab und vergab eine neue B-Nummer, die am Buch nirgends
	// steht: An der Theke fand der Scan des Ersatzetiketts nichts.
	t.Run("Fremdbarcode gewinnt auch ohne bildbares Etikett aus der bisherigen Bibliothekssoftware", func(t *testing.T) {
		for _, nummer := range []string{"", "ungültig"} {
			e := Exemplar{ID: "E6", Exemplarnummer: nummer, Bibliotheksnummer: "13"}
			if got := s.barcodeWunsch(e, "FREMD456"); got != "FREMD456" {
				t.Errorf("Exemplarnummer %q: s.barcodeWunsch(e, \"FREMD456\") = %q, erwartet das Ersatzetikett", nummer, got)
			}
		}
	})

	t.Run("Opt BarcodeNeu liefert leeren Wunsch", func(t *testing.T) {
		opt := OptionenVorgabe(time.Now())
		opt.Barcodes = BarcodeNeu
		sNeu := newSchreiber(nil, prot, opt)

		e := Exemplar{ID: "E2", Exemplarnummer: "102", Bibliotheksnummer: "2"}
		got := sNeu.barcodeWunsch(e, "")
		if got != "" {
			t.Errorf("sNeu.barcodeWunsch(…) = %q, erwartet leeren String für BarcodeNeu", got)
		}
	})

	t.Run("Barcode aus der bisherigen Bibliothekssoftware normal", func(t *testing.T) {
		e := Exemplar{ID: "E3", Exemplarnummer: "20798", Bibliotheksnummer: "13"}
		got := s.barcodeWunsch(e, "")

		if got == "" {
			t.Errorf("s.barcodeWunsch(e, \"\") = \"\", erwartet einen Barcode aus der bisherigen Bibliothekssoftware")
		}
	})

	t.Run("das Etikett gewinnt vor der Rechnung, mit Vermerk", func(t *testing.T) {
		// So steht es in der bisherigen Bibliothekssoftware: Spalte Bibliotheksnummer 0, Etikett 0123.
		e := Exemplar{ID: "E6", Exemplarnummer: "65432", Bibliotheksnummer: "0", Barcode: "6 *tfdspp#-yxcb.*"}
		vorher := prot.Warnungen()
		if got := s.barcodeWunsch(e, ""); got != "6543200012359" {
			t.Errorf("s.barcodeWunsch(…) = %q, erwartet den EAN vom Etikett 6543200012359", got)
		}
		if prot.Warnungen() != vorher+1 {
			t.Errorf("die Abweichung zwischen Etikett und Spalte braucht einen Vermerk im Protokoll")
		}
	})

	t.Run("Etikett und Rechnung gleich: kein Vermerk", func(t *testing.T) {
		e := Exemplar{ID: "E7", Exemplarnummer: "717", Bibliotheksnummer: "123", Barcode: "7 *qjpöpö#-yxccv*"}
		vorher := prot.Warnungen()
		if got := s.barcodeWunsch(e, ""); got != "7170000012334" {
			t.Errorf("s.barcodeWunsch(…) = %q, erwartet 7170000012334", got)
		}
		if prot.Warnungen() != vorher {
			t.Errorf("ohne Abweichung kein Vermerk")
		}
	})

	t.Run("ohne Druckzeichenkette wird gerechnet", func(t *testing.T) {
		e := Exemplar{ID: "E8", Exemplarnummer: "76887", Bibliotheksnummer: "123"}
		if got := s.barcodeWunsch(e, ""); got != "7688700012351" {
			t.Errorf("s.barcodeWunsch(…) = %q, erwartet den Wert 7688700012351", got)
		}
	})

	t.Run("Ungültiger Barcode aus der bisherigen Bibliothekssoftware", func(t *testing.T) {
		e := Exemplar{ID: "E4", Exemplarnummer: "ungültig", Bibliotheksnummer: "13"}
		got := s.barcodeWunsch(e, "")
		if got != "" {
			t.Errorf("s.barcodeWunsch(…) = %q, erwartet leeren String für ungültigen Barcode", got)
		}
	})

	t.Run("Fremdbarcode zu lang", func(t *testing.T) {
		e := Exemplar{ID: "E5", Exemplarnummer: "20798", Bibliotheksnummer: "13"}

		fremd := ""
		for i := 0; i < uebernahme.MaxBarcode+1; i++ {
			fremd += "A"
		}

		got := s.barcodeWunsch(e, fremd)
		if got != "" {
			t.Errorf("s.barcodeWunsch(e, fremd) = %q, erwartet leeren String für zu langen Barcode", got)
		}
	})
}

func TestSchreiber_zieheNaechstenFreien(t *testing.T) {
	s := &schreiber{}

	t.Run("nimmt ersten freien Barcode", func(t *testing.T) {
		vorrat := []string{"B-1", "B-2", "B-3"}
		belegt := map[string]bool{"B-1": true}

		got, rest, err := s.zieheNaechstenFreien(context.Background(), vorrat, belegt)
		if err != nil {
			t.Fatalf("unerwarteter Fehler: %v", err)
		}
		if got != "B-2" {
			t.Errorf("s.zieheNaechstenFreien(…) = %q, erwartet B-2", got)
		}
		if len(rest) != 1 || rest[0] != "B-3" {
			t.Errorf("s.zieheNaechstenFreien(…) = %v, erwartet Rest [B-3]", rest)
		}
	})
}
