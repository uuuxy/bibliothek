package lernmittel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Das Live-Signal des LMF-Plans folgt dem Schreiben: Es kommt nach jedem Speichern,
// Veröffentlichen und Verwerfen und bleibt aus, wo nichts geschrieben wurde (Vorschau,
// Ablehnung, ein zweites Veröffentlichen). Geprüft am Strom: Nach jedem Schritt geht eine
// Marke über die Leitung; was vor ihr ankommt, hat der Schritt gesendet.
func TestLMFPlan_SignalNurNachDemSchreiben(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	raeumePlaene := func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM lmf_plaene`); err != nil {
			t.Logf("Pläne aufräumen: %v", err)
		}
	}
	raeumePlaene()
	t.Cleanup(raeumePlaene)
	broker, signale := tuertest.BeobachteLeitung(t)

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}
	testdaten.LegeSchuelerAn(t, pool, "SIG-1", "Anna", "9H1")
	rahmen := `"letzte_stunde":4,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1"]}]`
	plan := `{"letzter_tag":"2027-06-28",` + rahmen + `}`
	korrektur := `{"letzter_tag":"2027-06-30",` + rahmen + `}`
	vorschau := `{"letzter_tag":"2027-06-28",` + rahmen + `,"vorschau":true}`

	for _, s := range []struct {
		name, methode, art, body string
		status, signale          int
	}{
		{"unbekannte Art", http.MethodPut, "quatsch", plan, http.StatusBadRequest, 0},
		{"Vorschau", http.MethodPut, "rueckgabe", vorschau, http.StatusOK, 0},
		{"Verwerfen ohne Plan", http.MethodDelete, "rueckgabe", "", http.StatusNotFound, 0},
		{"Veröffentlichen ohne Plan", http.MethodPost, "rueckgabe", "", http.StatusNotFound, 0},
		{"Entwurf speichern", http.MethodPut, "rueckgabe", plan, http.StatusOK, 1},
		{"Veröffentlichen", http.MethodPost, "rueckgabe", "", http.StatusOK, 1},
		{"schon veröffentlicht", http.MethodPost, "rueckgabe", "", http.StatusOK, 0},
		{"veröffentlichten Plan korrigieren", http.MethodPut, "rueckgabe", korrektur, http.StatusOK, 1},
		{"Verwerfen", http.MethodDelete, "rueckgabe", "", http.StatusOK, 1},
	} {
		rec := lmfPlanAufruf(t, srv, s.methode, s.art, s.body)
		if rec.Code != s.status {
			t.Fatalf("%s: Status %d, erwartet %d: %s", s.name, rec.Code, s.status, rec.Body.String())
		}
		if n := signale("lmf-plan"); n != s.signale {
			t.Errorf("%s: %d Signale, erwartet %d", s.name, n, s.signale)
		}
	}
}

// Bewegt der Plan Fristen, erfahren es alle Arbeitsplätze: einmal je Vorgang, gleich wie viele Bücher, und
// ohne Leser, denn es sind mehrere. Wo keine Frist wandert, kommt nichts.
func TestLMFPlan_BewegteFristenGehenAnAlleArbeitsplaetze(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	raeumePlaene := func() { pgtest.RaeumeAuf(t, pool, `DELETE FROM lmf_plaene`) }
	raeumePlaene()
	t.Cleanup(raeumePlaene)
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}

	stichtag := schulzeit.TagesEnde(time.Date(2027, time.June, 24, 0, 0, 0, 0, schulzeit.Zone()))
	for _, kind := range []string{"Anna", "Ben"} {
		leser := testdaten.LegeSchuelerAn(t, pool, "RUF-"+kind, kind, "9H1")
		testdaten.LegeAusleiheAmTagAn(t, pool, leser, "LMF Mathe 9 "+kind, ausleihtagImSchuljahr(), stichtag)
	}
	testdaten.LegeSchuelerAn(t, pool, "RUF-Cem", "Cem", "8G1")

	plan := func(klasse, ende, dazu string) string {
		return `{"letzter_tag":"` + ende + `","letzte_stunde":4,"stunden_je_tag":6,"zeilen":[{"klassen":["` + klasse + `"]}]` + dazu + `}`
	}
	ausgabe := `{"erster_tag":"2027-08-10","startstunde":2,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1"]}]}`
	for _, s := range []struct {
		name, methode, art, body string
		status, rundrufe         int
	}{
		{"Vorschau", http.MethodPut, "rueckgabe", plan("9H1", "2027-06-28", `,"vorschau":true`), http.StatusOK, 0},
		{"Entwurf speichern", http.MethodPut, "rueckgabe", plan("9H1", "2027-06-28", ""), http.StatusOK, 0},
		{"Entwurf verwerfen", http.MethodDelete, "rueckgabe", "", http.StatusOK, 0},
		{"Entwurf einer Klasse ohne Bücher", http.MethodPut, "rueckgabe", plan("8G1", "2027-06-28", ""), http.StatusOK, 0},
		{"ihn veröffentlichen", http.MethodPost, "rueckgabe", "", http.StatusOK, 0},
		{"ihn veröffentlicht speichern", http.MethodPut, "rueckgabe", plan("8G1", "2027-06-30", ""), http.StatusOK, 0},
		{"ihn verwerfen", http.MethodDelete, "rueckgabe", "", http.StatusOK, 0},
		{"Entwurf noch einmal", http.MethodPut, "rueckgabe", plan("9H1", "2027-06-28", ""), http.StatusOK, 0},
		{"Veröffentlichen", http.MethodPost, "rueckgabe", "", http.StatusOK, 1},
		{"schon veröffentlicht", http.MethodPost, "rueckgabe", "", http.StatusOK, 0},
		{"Speichern auf überholtem Stand", http.MethodPut, "rueckgabe", plan("9H1", "2027-06-30", `,"aktualisiert_am":"x"`), http.StatusConflict, 0},
		{"veröffentlichten Plan verschieben", http.MethodPut, "rueckgabe", plan("9H1", "2027-06-30", ""), http.StatusOK, 1},
		{"Verwerfen", http.MethodDelete, "rueckgabe", "", http.StatusOK, 1},
		{"Verwerfen ohne Plan", http.MethodDelete, "rueckgabe", "", http.StatusNotFound, 0},
		{"Ausgabe-Plan", http.MethodPut, "ausgabe", ausgabe, http.StatusOK, 0},
		{"Ausgabe-Plan veröffentlichen", http.MethodPost, "ausgabe", "", http.StatusOK, 0},
		{"Ausgabe-Plan verwerfen", http.MethodDelete, "ausgabe", "", http.StatusOK, 0},
	} {
		var rec *httptest.ResponseRecorder
		rundrufe := rundrufeNach(func() { rec = lmfPlanAufruf(t, srv, s.methode, s.art, s.body) })
		if rec.Code != s.status {
			t.Fatalf("%s: Status %d, erwartet %d: %s", s.name, rec.Code, s.status, rec.Body.String())
		}
		if len(rundrufe) != s.rundrufe {
			t.Errorf("%s: Rundrufe %q, erwartet %d", s.name, rundrufe, s.rundrufe)
		}
		for _, r := range rundrufe {
			if !strings.Contains(r, `"event":"aenderung"`) || strings.Contains(r, "student_id") {
				t.Errorf("%s: Rundruf %s, erwartet „aenderung“ ohne Leser", s.name, r)
			}
		}
	}
}
