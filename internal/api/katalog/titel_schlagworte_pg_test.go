package katalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Tür des Bestellkorbs für Schlagworte (Migration 138): GET liest die vorhandenen,
// PUT ersetzt die Menge. Die Regeln selbst prüft internal/repository/schlagworte_pg_test.go; hier
// geht es um das, was nur an der Tür entstehen kann — ein fehlendes Feld, eine falsche
// Kennung, die Übersetzung der fachlichen Fehler in 400 und 404.
func TestTitelSchlagworte_TuerDesBestellkorbs(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE schlagworte CASCADE`); err != nil {
		t.Fatal(err)
	}
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	id := testdaten.LegeTitelAn(t, pool, "Woodwalkers")

	aufruf := func(methode, titelID, koerper string) (int, titelSchlagworteAntwort, string) {
		t.Helper()
		req := httptest.NewRequest(methode, "/api/buecher/titel/"+titelID+"/schlagworte", strings.NewReader(koerper))
		req.SetPathValue("id", titelID)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		if methode == http.MethodGet {
			srv.TitelSchlagworte()(rec, req)
		} else {
			srv.TitelSchlagworteSetzen()(rec, req)
		}
		var antwort titelSchlagworteAntwort
		if rec.Code == http.StatusOK {
			if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
				t.Fatalf("Antwort unlesbar: %v — %s", err, rec.Body.String())
			}
		}
		return rec.Code, antwort, rec.Body.String()
	}
	gelesen := func() []string {
		t.Helper()
		code, antwort, text := aufruf(http.MethodGet, id, "")
		if code != http.StatusOK {
			t.Fatalf("GET: %d %s", code, text)
		}
		return antwort.Schlagworte
	}

	if got := gelesen(); got == nil || len(got) != 0 {
		t.Errorf("ohne Schlagworte: %q, erwartet [] (nicht null)", got)
	}

	code, antwort, text := aufruf(http.MethodPut, id, `{"schlagworte":["Tierfantasy"," Magische  Schule "]}`)
	if code != http.StatusOK {
		t.Fatalf("PUT: %d %s", code, text)
	}
	if want := []string{"Magische Schule", "Tierfantasy"}; !slices.Equal(antwort.Schlagworte, want) || !slices.Equal(gelesen(), want) {
		t.Errorf("nach PUT: Antwort %q, gelesen %q, erwartet %q", antwort.Schlagworte, gelesen(), want)
	}

	// Ein Körper ohne das Feld ist ein Fehler — er darf nicht still alle entfernen.
	for _, koerper := range []string{`{}`, `{"schlagworte":null}`} {
		if code, _, text := aufruf(http.MethodPut, id, koerper); code != http.StatusBadRequest {
			t.Errorf("PUT %s: %d, erwartet 400: %s", koerper, code, text)
		}
	}
	if got := gelesen(); len(got) != 2 {
		t.Errorf("nach dem abgewiesenen PUT: %q — die Schlagworte müssen stehen bleiben", got)
	}

	zuViele := make([]string, repository.SchlagworteJeTitelMax+1)
	for i := range zuViele {
		zuViele[i] = fmt.Sprintf("%q", fmt.Sprintf("Wort %d", i))
	}
	code, _, text = aufruf(http.MethodPut, id, `{"schlagworte":[`+strings.Join(zuViele, ",")+`]}`)
	if code != http.StatusBadRequest || !strings.Contains(text, "höchstens") {
		t.Errorf("zu viele: %d %s, erwartet 400 mit der Grenze im Text", code, text)
	}

	// Dieselbe Liste an einem Titel, der nach dem Zusammenführen noch eins mehr trägt, kürzt ihn.
	code, antwort, text = aufruf(http.MethodPut, legeUebervollenTitelAn(t, pool), `{"schlagworte":[`+strings.Join(zuViele, ",")+`]}`)
	if code != http.StatusOK || len(antwort.Schlagworte) != len(zuViele) {
		t.Errorf("eins weniger am übervollen Titel: %d mit %d Wörtern, erwartet 200 mit %d: %s",
			code, len(antwort.Schlagworte), len(zuViele), text)
	}

	if code, antwort, text := aufruf(http.MethodPut, id, `{"schlagworte":[]}`); code != http.StatusOK || len(antwort.Schlagworte) != 0 {
		t.Errorf("leere Liste: %d %q %s, erwartet 200 und []", code, antwort.Schlagworte, text)
	}

	const unbekannt = "00000000-0000-0000-0000-000000000138"
	for _, methode := range []string{http.MethodGet, http.MethodPut} {
		if code, _, text := aufruf(methode, unbekannt, `{"schlagworte":["Fantasy"]}`); code != http.StatusNotFound {
			t.Errorf("%s unbekannter Titel: %d, erwartet 404: %s", methode, code, text)
		}
		if code, _, text := aufruf(methode, "keine-uuid", `{"schlagworte":["Fantasy"]}`); code != http.StatusBadRequest {
			t.Errorf("%s ohne UUID: %d, erwartet 400: %s", methode, code, text)
		}
	}
}

// legeUebervollenTitelAn legt einen Titel mit zwei Schlagworten über der Grenze an („Wort 0“, „Wort 1“ …), wie
// ihn das Zusammenführen zweier Titel hinterlässt.
func legeUebervollenTitelAn(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	id := testdaten.LegeTitelAn(t, pool, "Pflanzen und Tiere")
	if _, err := pool.Exec(context.Background(), `
		WITH neu AS (
			INSERT INTO schlagworte (wort) SELECT 'Wort ' || g FROM generate_series(0, $2::int - 1) g
			ON CONFLICT (lower(wort)) DO UPDATE SET wort = excluded.wort RETURNING id)
		INSERT INTO titel_schlagworte (titel_id, schlagwort_id) SELECT $1, id FROM neu`,
		id, repository.SchlagworteJeTitelMax+2); err != nil {
		t.Fatalf("Titel mit zu vielen Schlagworten: %v", err)
	}
	return id
}

func TestSchlagwortVorschlaege_AusDemBestand(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE schlagworte CASCADE`); err != nil {
		t.Fatal(err)
	}
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	// Eine Liste, keine Map: Die zuerst angelegte Schreibweise gewinnt, die Reihenfolge
	// muss also feststehen — über eine Map war sie zufällig und der Test mal rot.
	for _, titel := range []struct {
		name    string
		woerter []string
	}{
		{"Tintenherz", []string{"Fantasy", "Bücher"}},
		{"Woodwalkers", []string{"fantasy", "Tiere"}},
	} {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO buecher_titel (titel) VALUES ($1) RETURNING id`, titel.name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.SetzeSchlagworte(ctx, pool, id, titel.woerter); err != nil {
			t.Fatal(err)
		}
	}

	rec := httptest.NewRecorder()
	srv.SchlagwortVorschlaege()(rec, httptest.NewRequest(http.MethodGet, "/api/schlagworte", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("Status %d: %s", rec.Code, rec.Body.String())
	}
	var vorschlaege []repository.SchlagwortZahl
	if err := json.Unmarshal(rec.Body.Bytes(), &vorschlaege); err != nil {
		t.Fatal(err)
	}
	want := []repository.SchlagwortZahl{{Wort: "Fantasy", Titel: 2}, {Wort: "Bücher", Titel: 1}, {Wort: "Tiere", Titel: 1}}
	if !slices.Equal(vorschlaege, want) {
		t.Errorf("Vorschläge %+v, erwartet %+v", vorschlaege, want)
	}

	// Beim Tippen fragt das Feld mit ?suche=: Die Tür reicht
	// den Text an die Abfrage weiter, die über alle Wörter sucht (repository-Test dazu).
	rec = httptest.NewRecorder()
	srv.SchlagwortVorschlaege()(rec, httptest.NewRequest(http.MethodGet, "/api/schlagworte?suche=TI", nil))
	vorschlaege = nil
	if err := json.Unmarshal(rec.Body.Bytes(), &vorschlaege); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("?suche=TI: Status %d, %v: %s", rec.Code, err, rec.Body.String())
	}
	if want := []repository.SchlagwortZahl{{Wort: "Tiere", Titel: 1}}; !slices.Equal(vorschlaege, want) {
		t.Errorf("?suche=TI: %+v, erwartet %+v", vorschlaege, want)
	}
}

// Die Tür der Auswahl in „Suche & Filter“: Die Antwort nennt die geänderten Titel, damit „Rückgängig“
// das Wort genau ihnen nimmt. Die Regeln prüft internal/repository/schlagworte_an_titeln_pg_test.go.
func TestSchlagwortAnTiteln_TuerDerAuswahl(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	if _, err := pool.Exec(context.Background(), `TRUNCATE schlagworte CASCADE`); err != nil {
		t.Fatal(err)
	}
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	hoehle, mammut := testdaten.LegeTitelAn(t, pool, "Die Höhle"), testdaten.LegeTitelAn(t, pool, "Mammut")
	if _, err := repository.SetzeSchlagworte(context.Background(), pool, hoehle, []string{"Steinzeit"}); err != nil {
		t.Fatal(err)
	}
	const unbekannt = "00000000-0000-4000-8000-000000000001"

	for _, fall := range []struct {
		was, koerper string
		status       int
		antwort      string
	}{
		{"hinzufügen", `{"wort":"steinzeit","titel_ids":["` + hoehle + `","` + mammut + `"]}`, http.StatusOK, `{"wort":"Steinzeit","titel_ids":["` + mammut + `"]}`},
		{"noch einmal", `{"wort":"Steinzeit","titel_ids":["` + mammut + `"]}`, http.StatusOK, `{"wort":"Steinzeit","titel_ids":[]}`},
		{"rückgängig", `{"wort":"Steinzeit","titel_ids":["` + mammut + `"],"entfernen":true}`, http.StatusOK, `{"wort":"Steinzeit","titel_ids":["` + mammut + `"]}`},
		{"gelöschtes Buch", `{"wort":"Steinzeit","titel_ids":["` + mammut + `","` + unbekannt + `"]}`, http.StatusNotFound, "geändert wurde nichts"},
		{"ohne Wort", `{"titel_ids":["` + mammut + `"]}`, http.StatusBadRequest, "Schlagworte nicht gespeichert: das Wort ist leer"},
		{"ohne Titel", `{"wort":"Steinzeit"}`, http.StatusBadRequest, ""},
		{"keine Kennung", `{"wort":"Steinzeit","titel_ids":["7"]}`, http.StatusBadRequest, ""},
	} {
		req := httptest.NewRequest(http.MethodPut, "/api/buecher/titel/schlagwort", strings.NewReader(fall.koerper))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.SchlagwortAnTitelnSetzen()(rec, req)
		if rec.Code != fall.status || !strings.Contains(rec.Body.String(), fall.antwort) {
			t.Errorf("%s: %d %s, erwartet %d %s", fall.was, rec.Code, rec.Body, fall.status, fall.antwort)
		}
	}
	if woerter, err := repository.LadeSchlagworteDesTitels(context.Background(), pool, mammut); err != nil || len(woerter) != 0 {
		t.Errorf("am Ende trägt „Mammut“ %q (%v), erwartet keins", woerter, err)
	}
}
