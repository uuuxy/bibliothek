package theke

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bibliothek/api/tuer"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/repository"
)

// GET /api/search erkennt Scans exakt (Treffer), ohne zu buchen: Exemplar-Barcode,
// Altsoftware-Etikett (EAN-13 → Mediennummer) und Schülerausweis — dieselbe Reihenfolge wie
// die Theke (resolveOhnePraefix), nur als Auskunft. Grundlage der globalen Suchleiste
// (03.09.2026): Buch → Buchakte, Ausweis → Schülerakte.
func TestSearch_ErkenntScansOhneZuBuchen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.ResetBestandsdaten(t, pool)
	ctx := context.Background()
	titelID := testdaten.TitelMitMeldebestand(t, pool, "Sprungbuch", 1)
	exID := testdaten.Exemplar(t, pool, titelID, "B-SPRUNG-1", true, "")
	var schuelerID string
	if err := pool.QueryRow(ctx, `INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
		VALUES ('S-SPRUNG-1', 'Greta', 'Sprung', '07A', 2031) RETURNING id`).Scan(&schuelerID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM leser WHERE barcode_id = 'A-KOLL-77'`); err != nil {
		t.Fatal(err)
	}
	var kollegeID string
	if err := pool.QueryRow(ctx, `INSERT INTO leser (barcode_id, vorname, nachname, art)
		VALUES ('A-KOLL-77', 'Kim', 'Kollegin', 'lehrkraft') RETURNING id`).Scan(&kollegeID); err != nil {
		t.Fatal(err)
	}
	s := &Tueren{Basis: &tuer.Basis{}}
	h := s.SearchHandler(repository.NewStudentRepository(pool), repository.NewKatalogAbfragen(pool))
	suche := func(q string) UnifiedSearchResult {
		t.Helper()
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest(http.MethodGet, "/api/search?q="+q, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: HTTP %d %s", q, w.Code, w.Body.String())
		}
		var res UnifiedSearchResult
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		return res
	}

	if r := suche("B-SPRUNG-1"); r.Treffer == nil || r.Treffer.Typ != "exemplar" || r.Treffer.ID != exID || r.Treffer.TitelID != titelID {
		t.Errorf("Exemplar-Barcode: %+v", r.Treffer)
	}
	if r := suche("S-SPRUNG-1"); r.Treffer == nil || r.Treffer.Typ != "schueler" || r.Treffer.ID != schuelerID {
		t.Errorf("Ausweis: %+v", r.Treffer)
	}
	// Der Ausweis eines Kollegen ist derselbe Sprung: Die Akte ist eine Maske für jeden, und
	// die Theke löst ihn längst über GetLeserByBarcode auf. Bis zum 21.09.2026 fragte die
	// Scan-Erkennung als einzige Stelle noch die Sicht `schueler` — Treffer nil, und die
	// Suchleiste fiel auf die unscharfe Namenssuche zurück (OFFEN.md 5.19).
	if r := suche("A-KOLL-77"); r.Treffer == nil || r.Treffer.Typ != "schueler" || r.Treffer.ID != kollegeID {
		t.Errorf("Ausweis eines Kollegen: %+v — want Treffer auf %s", r.Treffer, kollegeID)
	}
	if r := suche("Sprung"); r.Treffer != nil || len(r.Students) != 1 || len(r.Books) != 1 {
		t.Errorf("Freitext: treffer=%+v schueler=%d buecher=%d", r.Treffer, len(r.Students), len(r.Books))
	}
	// Nichts gebucht: das Exemplar hat keine offene Ausleihe.
	var offen int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ausleihen WHERE exemplar_id = $1 AND rueckgabe_am IS NULL`, exID).Scan(&offen); err != nil {
		t.Fatal(err)
	}
	if offen != 0 {
		t.Error("die Suche darf nicht buchen")
	}
}
