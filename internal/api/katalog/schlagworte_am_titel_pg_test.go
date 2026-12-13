package katalog

import (
	"bytes"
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
)

// Die Schlagworte gehen im Buchformular mit dem ganzen Titel hin und her:
// GET /api/books/{id} lädt sie, PUT /api/books/{id} schickt sie zurück. Drei Eingaben
// müssen sich dabei unterscheiden — und genau das sieht nur ein Test über JSON:
//
//   - Feld fehlt oder ist null: Der Aufrufer kennt es nicht (Scanner, ältere Clients) —
//     die vorhandenen Schlagworte bleiben. Sonst löschte jeder Aufrufer ohne das Feld sie.
//   - `[]`: Der Mensch hat alle entfernt — sie fallen.
//   - Liste: genau diese, in der vorhandenen Schreibweise.
//
// Dazu die andere Richtung: Ein Titel ohne Schlagworte kommt im Einzel-Read als [] an,
// nicht als null. Die Maske schickt zurück, was sie gelesen hat.
func TestSchlagworte_BuchformularUnterscheidetFehlendLeerUndListe(t *testing.T) {
	pool := pgtest.Pool(t)
	const isbn = "9780306406157"
	loesche := func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM buecher_titel WHERE isbn = $1`, isbn); err != nil {
			t.Logf("Aufräumen: %v", err)
		}
	}
	loesche()
	t.Cleanup(loesche)

	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}, Katalogdienste: offlineMetadatenClient()}

	sende := func(methode string, id string, koerper map[string]any) *httptest.ResponseRecorder {
		t.Helper()
		daten, err := json.Marshal(koerper)
		if err != nil {
			t.Fatal(err)
		}
		pfad := "/api/books"
		if id != "" {
			pfad += "/" + id
		}
		anfrage := httptest.NewRequest(methode, pfad, bytes.NewReader(daten))
		anfrage.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		if methode == http.MethodPost {
			tueren.TitelAnlegen()(rec, anfrage)
		} else {
			tueren.TitelAendern()(rec, anfrage)
		}
		return rec
	}
	// lies holt die Schlagworte so, wie die Maske sie bekommt: als JSON des Einzel-Reads.
	lies := func(id string) []string {
		t.Helper()
		anfrage := httptest.NewRequest(http.MethodGet, "/api/books/"+id, nil)
		anfrage.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		tueren.Titel()(rec, anfrage)
		if rec.Code != http.StatusOK {
			t.Fatalf("Einzel-Read: %d %s", rec.Code, rec.Body.String())
		}
		var buch struct {
			Schlagworte *[]string `json:"schlagworte"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &buch); err != nil {
			t.Fatal(err)
		}
		if buch.Schlagworte == nil {
			t.Fatalf("Einzel-Read liefert schlagworte = null — die Maske schickte „nichts gesagt“ zurück: %s", rec.Body.String())
		}
		return *buch.Schlagworte
	}
	titel := func(extra map[string]any) map[string]any {
		koerper := map[string]any{"isbn": isbn, "title": "Drachenreiter", "author": "Cornelia Funke"}
		for k, v := range extra {
			koerper[k] = v
		}
		return koerper
	}

	// Beim Anlegen gilt dieselbe Grenze: Die Maske nennt sie, und es entsteht kein Titel.
	zuViele := sende(http.MethodPost, "", titel(map[string]any{"schlagworte": zuVieleSchlagworte()}))
	if zuViele.Code != http.StatusBadRequest || !strings.Contains(zuViele.Body.String(), "Schlagworte nicht gespeichert: höchstens") {
		t.Errorf("Anlegen mit zu vielen: %d %s, erwartet 400 mit der Grenze im Text", zuViele.Code, zuViele.Body.String())
	}

	angelegt := sende(http.MethodPost, "", titel(map[string]any{"schlagworte": []string{"Fantasy", "fantasy", "  Drachen "}}))
	if angelegt.Code != http.StatusCreated {
		t.Fatalf("Anlegen: %d %s", angelegt.Code, angelegt.Body.String())
	}
	var antwort struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(angelegt.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	id := antwort.ID

	schritte := []struct {
		name    string
		extra   map[string]any
		code    int
		erwarte []string
	}{
		{"nach dem Anlegen", nil, 0, []string{"Drachen", "Fantasy"}},
		{"Feld fehlt", map[string]any{}, http.StatusOK, []string{"Drachen", "Fantasy"}},
		{"Feld ist null", map[string]any{"schlagworte": nil}, http.StatusOK, []string{"Drachen", "Fantasy"}},
		{"neue Liste", map[string]any{"schlagworte": []string{"Drachen", "Freundschaft"}}, http.StatusOK, []string{"Drachen", "Freundschaft"}},
		{"zu viele", map[string]any{"schlagworte": zuVieleSchlagworte()}, http.StatusBadRequest, []string{"Drachen", "Freundschaft"}},
		{"leere Liste", map[string]any{"schlagworte": []string{}}, http.StatusOK, []string{}},
	}
	for _, s := range schritte {
		if s.extra != nil {
			rec := sende(http.MethodPut, id, titel(s.extra))
			if rec.Code != s.code {
				t.Fatalf("%s: Status %d, erwartet %d: %s", s.name, rec.Code, s.code, rec.Body.String())
			}
		}
		if got := lies(id); !slices.Equal(got, s.erwarte) {
			t.Errorf("%s: Schlagworte %q, erwartet %q", s.name, got, s.erwarte)
		}
	}
}

// Nach dem Zusammenführen kann ein Titel mehr Schlagworte tragen, als die Grenze erlaubt. In der Maske
// lässt sich trotzdem ein einzelnes entfernen; eins dazu lehnt das Speichern ab und nennt die Grenze.
func TestSchlagworte_BuchformularKuerztUebervolleListe(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	if _, err := pool.Exec(context.Background(), `TRUNCATE schlagworte CASCADE`); err != nil {
		t.Fatal(err)
	}
	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}, Katalogdienste: offlineMetadatenClient()}
	id := legeUebervollenTitelAn(t, pool)
	vorhanden, err := repository.LadeSchlagworteDesTitels(context.Background(), pool, id)
	if err != nil {
		t.Fatal(err)
	}

	for _, schritt := range []struct {
		name    string
		eingabe []string
		code    int
		danach  int
	}{
		{"eins dazu", append(slices.Clone(vorhanden), "Pilz"), http.StatusBadRequest, len(vorhanden)},
		{"eins weg", vorhanden[1:], http.StatusOK, len(vorhanden) - 1},
	} {
		rumpf, err := json.Marshal(map[string]any{"schlagworte": schritt.eingabe})
		if err != nil {
			t.Fatal(err)
		}
		anfrage := httptest.NewRequest(http.MethodPut, "/api/books/"+id, bytes.NewReader(rumpf))
		anfrage.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		tueren.TitelAendern()(rec, anfrage)
		if rec.Code != schritt.code {
			t.Errorf("%s: Status %d, erwartet %d: %s", schritt.name, rec.Code, schritt.code, rec.Body.String())
		}
		if schritt.code == http.StatusBadRequest && !strings.Contains(rec.Body.String(), "Schlagworte nicht gespeichert: höchstens") {
			t.Errorf("%s: Die Meldung nennt die Grenze nicht: %s", schritt.name, rec.Body.String())
		}
		if da, err := repository.LadeSchlagworteDesTitels(context.Background(), pool, id); err != nil || len(da) != schritt.danach {
			t.Errorf("%s: danach %d Schlagworte (%v), erwartet %d", schritt.name, len(da), err, schritt.danach)
		}
	}
}

// zuVieleSchlagworte liegt eins über der Grenze des Schreibwegs. Die Zahl steht nur dort: Eine
// eigene Zahl hier würde bei einer Anhebung der Grenze zu einem Fall, der gar nicht mehr zu viele
// ist.
func zuVieleSchlagworte() []string {
	woerter := make([]string, repository.SchlagworteJeTitelMax+1)
	for i := range woerter {
		woerter[i] = fmt.Sprintf("Wort %d", i)
	}
	return woerter
}

// Der Text eines 400 muss sagen, was falsch ist — die Maske zeigt ihn als Meldung.
func TestSchlagworte_ZuLangesWortNenntDieGrenze(t *testing.T) {
	woerter, err := schlagworteAusAnfrage(&[]string{strings.Repeat("x", 81)})
	if err == nil {
		t.Fatalf("81 Zeichen angenommen: %q", woerter)
	}
	if !strings.Contains(err.Error(), "80 Zeichen") {
		t.Errorf("Meldung %q nennt die Grenze nicht", err.Error())
	}
}
