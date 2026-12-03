package katalog

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/repository"

	"github.com/pashagolub/pgxmock/v6"
)

// Eine Zeile der Exemplarliste, die sich nicht lesen lässt, ist ein Fehler (500), kein
// Exemplar, das still von der Buchakte verschwindet. Überspränge die Abfrage die Zeile, käme
// die Liste mit 200 und ohne dieses Exemplar, und niemand erführe davon. Dieselbe Regel wie
// bei der Rechnung (internal/api/schaden/rechnung.go): lieber gar keine Liste als eine, der still eine
// Zeile fehlt.
func TestTitelExemplare_UnlesbareZeileIstEinFehler(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}

	// NULL in einer Spalte, die in string gelesen wird (NULL-Scan-Bugklasse): Der Scan scheitert.
	zeilen := pgxmock.NewRows([]string{"id", "barcode_id", "zustand_notiz", "ist_ausleihbar", "ist_ausgesondert",
		"zustand_abwertung_prozent", "ist_verfuegbar", "eigentum", "eigentum_herkunft", "altsoftware_eigentumsvermerk"}).
		AddRow("e1", "B-1", "", true, false, 0, true, "land", "vorgabe", "").
		AddRow("e2", nil, "", true, false, 0, true, "land", "vorgabe", "")
	mock.ExpectQuery("SELECT e.id, e.barcode_id").WithArgs("t1").WillReturnRows(zeilen)

	req := httptest.NewRequest(http.MethodGet, "/api/buecher/titel/t1/exemplare", nil)
	req.SetPathValue("id", "t1")
	rec := httptest.NewRecorder()
	srv.TitelExemplare(repository.NewBescheidAbfragen(mock))(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Status %d, erwartet 500 — eine unlesbare Zeile fiel still weg: %s", rec.Code, rec.Body.String())
	}
}
