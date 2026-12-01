package katalog

import (
	"fmt"
	"net/http"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Ein bestelltes Exemplar steht im Wareneingang, bis es eingebucht ist. Wer es in der Buchakte freigibt,
// aussondert oder mit seinem Titel löscht, nimmt es auch dort heraus: Ein offener Wareneingang an einem
// anderen Platz zeigte es sonst bis zum Neuladen. Eine abgelehnte Änderung meldet nichts.
func TestZulauf_WasEinBestelltesExemplarHerausnimmtMeldetEs(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}
	katalogAbfragen := repository.NewKatalogAbfragen(pool)
	status := srv.ExemplarStatusAendern(katalogAbfragen, repository.NewBescheidAbfragen(pool))
	aussondern := srv.ExemplarAussondern(katalogAbfragen)
	bearbeiter := testdaten.LegeBearbeiterAn(t, pool)
	titel := testdaten.LegeTitelAn(t, pool, "Atlas 7")
	testdaten.LegeBestellungOhneTopfAn(t, pool, "Signal-Haendler", []string{titel})
	var exemplare []string
	for i := range 3 {
		var id string
		if err := pool.QueryRow(t.Context(), `INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, bestellstatus)
			VALUES ($1, $2, false, 'bestellt') RETURNING id`, titel, fmt.Sprintf("ZULAUF-%d", i)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		exemplare = append(exemplare, id)
	}
	imZulauf := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM buecher_exemplare WHERE bestellstatus IS NOT NULL`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	const fremd = "00000000-0000-4000-8000-000000000001"
	for _, s := range []struct {
		name             string
		tuer             http.HandlerFunc
		methode, id      string
		rumpf            string
		status, imZulauf int
		signale          int
	}{
		{"unbekanntes Exemplar freigeben", status, http.MethodPut, fremd, `{"ist_ausleihbar":true}`, http.StatusNotFound, 3, 0},
		{"freigeben", status, http.MethodPut, exemplare[0], `{"ist_ausleihbar":true}`, http.StatusOK, 2, 1},
		{"unbekanntes Exemplar aussondern", aussondern, http.MethodDelete, fremd, `{"grund":"AUSSORTIERT"}`, http.StatusNotFound, 2, 0},
		{"aussondern", aussondern, http.MethodDelete, exemplare[1], `{"grund":"AUSSORTIERT"}`, http.StatusOK, 1, 1},
		{"unbekannten Titel löschen", srv.MarkierteTitelLoeschen(), http.MethodDelete, fremd, `{"ids":["` + fremd + `"],"grund":"AUSSORTIERT"}`, http.StatusNotFound, 1, 0},
		{"Titel löschen", srv.MarkierteTitelLoeschen(), http.MethodDelete, titel, `{"ids":["` + titel + `"],"grund":"AUSSORTIERT"}`, http.StatusOK, 0, 1},
	} {
		rec := tuertest.RufeAlsAdmin(t, bearbeiter, s.tuer, s.methode, "/api/probe", s.rumpf, map[string]string{"id": s.id})
		if rec.Code != s.status {
			t.Fatalf("%s: Status %d, erwartet %d: %s", s.name, rec.Code, s.status, rec.Body.String())
		}
		if n := signale("bestellstand"); n != s.signale {
			t.Errorf("%s: %d Signale, erwartet %d", s.name, n, s.signale)
		}
		if n := imZulauf(); n != s.imZulauf {
			t.Errorf("%s: %d Exemplare im Zulauf, erwartet %d", s.name, n, s.imZulauf)
		}
	}
}
