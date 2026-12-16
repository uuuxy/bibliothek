package bestellung

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
)

// Die zwei Sätze Nachlass am Lieferanten über die echten Türen: Ohne Angabe gilt die Vorgabe
// 12 und 10, genannte Sätze kommen gespeichert zurück, eine Änderung eines Satzes lässt den
// anderen stehen, und ein Satz außerhalb von 0 bis 100 wird abgelehnt, bevor etwas gespeichert ist.
func TestLieferantNachlass_HinUndZurueckUeberDieEchtenTueren(t *testing.T) {
	pool := pgtest.Pool(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	raeumeAuf := func(id string) {
		t.Cleanup(func() {
			pgtest.RaeumeAuf(t, pool, `DELETE FROM lieferanten WHERE id = $1`, id)
		})
	}

	vorgabe := lieferantAnlegenUeberTuer(t, srv, `{"name":"Nachlass-Vorgabe","email":"vorgabe@example.invalid",
		"customerNumber":"K-V"}`)
	raeumeAuf(vorgabe.ID)
	if vorgabe.NachlassLand != 12 || vorgabe.NachlassSchultraeger != 10 {
		t.Errorf("Ohne Angabe: %d und %d, erwartet die Vorgabe 12 und 10", vorgabe.NachlassLand, vorgabe.NachlassSchultraeger)
	}

	genannt := lieferantAnlegenUeberTuer(t, srv, `{"name":"Nachlass-Genannt","email":"genannt@example.invalid",
		"customerNumber":"K-G","nachlass_land":15,"nachlass_schultraeger":5}`)
	raeumeAuf(genannt.ID)
	if genannt.NachlassLand != 15 || genannt.NachlassSchultraeger != 5 {
		t.Errorf("Angelegt mit 15 und 5: Antwort %d und %d", genannt.NachlassLand, genannt.NachlassSchultraeger)
	}

	geaendert := lieferantAendernUeberTuer(t, srv, genannt.ID, `{"nachlass_schultraeger":8}`)
	if geaendert.NachlassLand != 15 || geaendert.NachlassSchultraeger != 8 {
		t.Errorf("Nur den Satz der Schülerbücherei geändert: %d und %d, erwartet 15 und 8",
			geaendert.NachlassLand, geaendert.NachlassSchultraeger)
	}
	var land, schultraeger int
	if err := pool.QueryRow(context.Background(), `
		SELECT nachlass_land, nachlass_schultraeger FROM lieferanten WHERE id = $1`, genannt.ID).
		Scan(&land, &schultraeger); err != nil {
		t.Fatal(err)
	}
	if land != 15 || schultraeger != 8 {
		t.Errorf("Gespeichert: %d und %d, erwartet 15 und 8", land, schultraeger)
	}

	// Der Warenkorb liest den Satz je Topf aus der Liste, statt die Teilung nachzubauen; eine
	// Spende rechnet wie die Schülerbücherei.
	rec := httptest.NewRecorder()
	srv.Lieferanten()(rec, httptest.NewRequest(http.MethodGet, "/api/lieferanten", nil))
	var liste []lieferantAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &liste); err != nil {
		t.Fatalf("Liste lesen: Status %d, %v", rec.Code, err)
	}
	gefunden := false
	for _, l := range liste {
		if l.ID != genannt.ID {
			continue
		}
		gefunden = true
		if want := map[string]int{"land": 15, "schultraeger": 8, "spende": 8}; !maps.Equal(l.NachlassJeTopf, want) {
			t.Errorf("Liste: nachlass_je_topf %v, erwartet %v", l.NachlassJeTopf, want)
		}
	}
	if !gefunden {
		t.Errorf("Lieferant %s fehlt in der Liste", genannt.ID)
	}

	for _, fall := range []struct {
		name, methode, pfad, rumpf string
		tuer                       http.HandlerFunc
	}{
		{"Anlegen mit 101", http.MethodPost, "/api/lieferanten",
			`{"name":"Nachlass-Falsch","email":"falsch@example.invalid","customerNumber":"K-F","nachlass_land":101}`,
			srv.LieferantAnlegen()},
		{"Ändern mit -1", http.MethodPut, "/api/lieferanten/" + genannt.ID, `{"nachlass_land":-1}`, srv.LieferantAendern()},
	} {
		req := httptest.NewRequest(fall.methode, fall.pfad, strings.NewReader(fall.rumpf))
		req.SetPathValue("id", genannt.ID)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		fall.tuer(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: Status %d, erwartet 400: %s", fall.name, rec.Code, rec.Body.String())
		}
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM lieferanten WHERE name = 'Nachlass-Falsch'`); n != 0 {
		t.Errorf("%d Lieferanten mit ungültigem Satz angelegt, erwartet 0", n)
	}
	if err := pool.QueryRow(context.Background(), `
		SELECT nachlass_land FROM lieferanten WHERE id = $1`, genannt.ID).Scan(&land); err != nil {
		t.Fatal(err)
	}
	if land != 15 {
		t.Errorf("Nach abgelehnter Änderung: Satz %d, erwartet unverändert 15", land)
	}
}
