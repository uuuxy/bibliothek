package katalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Der Dialog „Status ändern" setzt den Hinweis beim Scannen an seinem Exemplar, und nur dort. Ohne das
// Feld bleibt er stehen, leer nimmt ihn weg, und jede Änderung steht mit der Person im Protokoll. Er
// gehört nicht zum Status: Sperren, Aussondern und die Rückkehr lassen ihn stehen, anders als die Notiz.
func TestExemplarHinweis_StatusDialogSetztUndLaesstStehen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	bearbeiter := testdaten.LegeBearbeiterAn(t, pool)
	titelID := testdaten.LegeTitelMitSignaturAn(t, pool, "Englisch 8", "LMF Eng 8")
	exID := testdaten.LegeExemplarAn(t, pool, titelID, "B-HIN-1", true, "")
	testdaten.LegeExemplarAn(t, pool, titelID, "B-HIN-2", true, "")

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	katalogAbfragen, bescheidAbfragen := repository.NewKatalogAbfragen(pool), repository.NewBescheidAbfragen(pool)
	setze := func(koerper string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPut, "/api/buecher/exemplare/"+exID+"/status", strings.NewReader(koerper))
		req.SetPathValue("id", exID)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ExemplarStatusAendern(katalogAbfragen, bescheidAbfragen)(rec, tuertest.AlsKonto(req, bearbeiter))
		return rec
	}
	// hinweise liest über die Tür der Buchakte, was an den beiden Exemplaren steht.
	hinweise := func() map[string]string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/buecher/titel/"+titelID+"/exemplare", nil)
		req.SetPathValue("id", titelID)
		rec := httptest.NewRecorder()
		srv.TitelExemplare(bescheidAbfragen)(rec, req)
		var liste []struct {
			Nummer  string `json:"barcode_id"`
			Hinweis string `json:"hinweis"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &liste); err != nil {
			t.Fatalf("Exemplare lesen: %d %s (%v)", rec.Code, rec.Body.String(), err)
		}
		je := map[string]string{}
		for _, e := range liste {
			je[e.Nummer] = e.Hinweis
		}
		return je
	}
	// protokoll liest, was die Person an diesem Exemplar geändert hat, je Änderung „vorher>nachher“.
	protokoll := func() string {
		t.Helper()
		var liste string
		if err := pool.QueryRow(ctx, `
			SELECT coalesce(string_agg((details->>'hinweis_alt') || '>' || (details->>'hinweis_neu'), ' ' ORDER BY timestamp), '')
			FROM audit_log WHERE tabelle = 'buecher_exemplare' AND kontext = 'Hinweis beim Scannen geändert'
			AND bearbeiter_id = $1 AND datensatz_id = $2`, bearbeiter, exID).Scan(&liste); err != nil {
			t.Fatalf("Protokoll lesen: %v", err)
		}
		return liste
	}

	schritte := []struct {
		name, koerper string
		want          string
		wantProtokoll string
	}{
		{"setzen", `{"ist_ausleihbar":true,"hinweis":"  1 CD "}`, "1 CD", ">1 CD"},
		{"derselbe noch einmal", `{"ist_ausleihbar":true,"hinweis":"1 CD"}`, "1 CD", ">1 CD"},
		{"sperren ohne das Feld", `{"ist_ausleihbar":false,"zustand_notiz":"Einband lose"}`, "1 CD", ">1 CD"},
		{"verloren ohne das Feld", `{"ist_ausgesondert":true}`, "1 CD", ">1 CD"},
		{"zurück im Bestand", `{"ist_ausleihbar":true}`, "1 CD", ">1 CD"},
		{"leeren", `{"ist_ausleihbar":true,"hinweis":""}`, "", ">1 CD 1 CD>"},
	}
	for _, s := range schritte {
		if rec := setze(s.koerper); rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", s.name, rec.Code, rec.Body.String())
		}
		je := hinweise()
		if je["B-HIN-1"] != s.want || je["B-HIN-2"] != "" {
			t.Errorf("%s: Hinweise %q, erwartet %q nur an B-HIN-1", s.name, je, s.want)
		}
		if ist := protokoll(); ist != s.wantProtokoll {
			t.Errorf("%s: Protokoll %q, erwartet %q", s.name, ist, s.wantProtokoll)
		}
	}

	// Zu lang: abgelehnt mit dem Grund, und auch der Statuswechsel bleibt ungeschehen.
	rec := setze(`{"ist_ausleihbar":false,"hinweis":"` + strings.Repeat("ä", repository.ExemplarFreitextMaxZeichen+1) + `"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Hinweis nicht gespeichert: höchstens 255 Zeichen") {
		t.Errorf("zu langer Hinweis: %d %s, erwartet 400 mit dem Grund", rec.Code, rec.Body.String())
	}
	var ausleihbar bool
	if err := pool.QueryRow(ctx, `SELECT ist_ausleihbar FROM buecher_exemplare WHERE id = $1`, exID).Scan(&ausleihbar); err != nil {
		t.Fatalf("Status lesen: %v", err)
	}
	if !ausleihbar {
		t.Error("zu langer Hinweis: Der Status hat sich trotz der Ablehnung geändert")
	}
}
