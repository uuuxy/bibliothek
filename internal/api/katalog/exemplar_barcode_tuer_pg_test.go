package katalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Den Barcode eines Exemplars ändern, über die Tür: Ein leerer oder schon vergebener Barcode,
// eine LMF-Nummer in jeder Schreibweise und ein unbekanntes Exemplar werden abgelehnt und ändern
// nichts; danach ersetzt die Nummer vom Etikett den Platzhalter. Vergeben ist auch die Nummer, die auf
// dem Etikett eines Buchs aus der bisherigen Bibliothekssoftware gedruckt ist; für das Buch selbst
// getippt, lässt sie seinen Strichcode, wie er ist.
func TestExemplarBarcodeSetzen_UeberDieTuer(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	titel := testdaten.LegeTitelAn(t, pool, "Barcode-Tuer")
	platzhalter := testdaten.LegeExemplarAn(t, pool, titel, "AUTO-TUER-1", true, "")
	testdaten.LegeExemplarAn(t, pool, titel, "TUER-BELEGT", true, "")
	mitEtikett := testdaten.LegeExemplarAn(t, pool, titel, "7688700012351", true, "")
	mitNummer := testdaten.LegeExemplarAn(t, pool, titel, "45210", true, "")
	barcodeVon := func(id string) string {
		t.Helper()
		var barcode string
		if err := pool.QueryRow(context.Background(),
			`SELECT barcode_id FROM buecher_exemplare WHERE id = $1`, id).Scan(&barcode); err != nil {
			t.Fatalf("Barcode lesen: %v", err)
		}
		return barcode
	}
	setze := func(id, rumpf string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPut, "/api/buecher/exemplare/"+id+"/barcode", strings.NewReader(rumpf))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		srv.ExemplarBarcodeSetzen(repository.NewKatalogAbfragen(pool))(rec, req)
		return rec
	}

	for _, f := range []struct {
		name, id, rumpf string
		status          int
		stueck          string
	}{
		{"leerer Barcode", platzhalter, `{"barcode":""}`, http.StatusBadRequest, "Der Barcode darf nicht leer sein"},
		{"vergebener Barcode", platzhalter, `{"barcode":"TUER-BELEGT"}`, http.StatusConflict, "Diesen Barcode trägt bereits ein anderes Exemplar"},
		{"Nummer auf einem alten Etikett", platzhalter, `{"barcode":"76887"}`, http.StatusConflict, "Diesen Barcode trägt bereits ein anderes Exemplar"},
		{"sie an einem unbekannten Exemplar", "00000000-0000-0000-0000-00000000dead", `{"barcode":"76887"}`, http.StatusNotFound, "error"},
		{"sie an ihrem eigenen Buch", mitEtikett, `{"barcode":"76887"}`, http.StatusOK, ""},
		{"Strichcode zur Nummer eines anderen Buchs", platzhalter, `{"barcode":"4521000012351"}`, http.StatusConflict, "Diesen Barcode trägt bereits ein anderes Exemplar"},
		{"er an seinem eigenen Buch", mitNummer, `{"barcode":"4521000012351"}`, http.StatusOK, ""},
		{"LMF-Nummer", platzhalter, `{"barcode":"LMF-9783060158423-001"}`, http.StatusBadRequest, "Eine LMF-Nummer kann kein Barcode eines Buchs mehr sein"},
		{"LMF-Nummer klein", platzhalter, `{"barcode":"lmf-9783060158423-001"}`, http.StatusBadRequest, "Interne ID generieren"},
		{"unbekanntes Exemplar", "00000000-0000-0000-0000-00000000dead", `{"barcode":"TUER-NEU"}`, http.StatusNotFound, "error"},
	} {
		rec := setze(f.id, f.rumpf)
		if rec.Code != f.status {
			t.Errorf("%s: Status %d, erwartet %d: %s", f.name, rec.Code, f.status, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), f.stueck) {
			t.Errorf("%s: die Antwort nennt %q nicht: %s", f.name, f.stueck, rec.Body.String())
		}
	}
	if got := barcodeVon(platzhalter); got != "AUTO-TUER-1" {
		t.Fatalf("eine Ablehnung hat den Barcode geändert: %q", got)
	}
	if got := barcodeVon(mitEtikett); got != "7688700012351" {
		t.Errorf("die getippte Nummer hat den Strichcode des Etiketts ersetzt: %q", got)
	}

	if rec := setze(platzhalter, `{"barcode":"TUER-NEU"}`); rec.Code != http.StatusOK {
		t.Fatalf("ein freier Barcode: Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	if got := barcodeVon(platzhalter); got != "TUER-NEU" {
		t.Errorf("Barcode nach dem Ändern %q, erwartet TUER-NEU", got)
	}
}
