package katalog

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Das Feld „Standort" der Titelmaske gibt beim Speichern allen Exemplaren des Titels, die nicht
// ausgesondert sind, denselben Standort: auch bestellten und denen, die dasselbe Speichern mit dem
// Bestand anlegt. Jede Änderung steht mit der Person im Protokoll. Ohne Exemplar lehnt die Tür ab,
// statt den Wert still zu verwerfen. Der Einzelabruf nennt die Standorte, aus denen die Maske das
// Feld vorbelegt.
func TestTitelmaske_StandortGiltFuerAlleExemplare(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}, Katalogdienste: offlineMetadatenClient()}
	bearbeiter := testdaten.LegeBearbeiterAn(t, pool)
	sitzung := &auth.Claims{KontoID: bearbeiter, Rolle: auth.RolleAdmin}

	sende := func(methode, id string, koerper map[string]any) *httptest.ResponseRecorder {
		t.Helper()
		daten, err := json.Marshal(koerper)
		if err != nil {
			t.Fatal(err)
		}
		anfrage := httptest.NewRequest(methode, "/api/books/"+id, bytes.NewReader(daten))
		anfrage = anfrage.WithContext(context.WithValue(anfrage.Context(), auth.ClaimsSchluessel, sitzung))
		anfrage.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		if methode == http.MethodPost {
			tueren.TitelAnlegen()(rec, anfrage)
		} else {
			tueren.TitelAendern()(rec, anfrage)
		}
		return rec
	}
	// standorte nennt je Exemplar des Titels den Standort, „(NULL)" heißt keiner.
	standorte := func(titelID string) map[string]string {
		t.Helper()
		rows, err := pool.Query(ctx, `SELECT barcode_id, coalesce(standort, '(NULL)')
			FROM buecher_exemplare WHERE titel_id = $1`, titelID)
		if err != nil {
			t.Fatalf("Standorte lesen: %v", err)
		}
		defer rows.Close()
		je := map[string]string{}
		for rows.Next() {
			var nummer, standort string
			if err := rows.Scan(&nummer, &standort); err != nil {
				t.Fatalf("Standorte lesen: %v", err)
			}
			je[nummer] = standort
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("Standorte lesen: %v", err)
		}
		return je
	}
	protokoll := func(titelID string) int {
		return pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM audit_log
			WHERE tabelle = 'buecher_exemplare' AND kontext = 'Standort geändert' AND bearbeiter_id = $2
			  AND datensatz_id IN (SELECT id FROM buecher_exemplare WHERE titel_id = $1)`, titelID, bearbeiter)
	}
	setze := func(id, zuweisung string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET `+zuweisung+` WHERE id = $1`, id); err != nil {
			t.Fatalf("Ausgangslage: %v", err)
		}
	}

	// Ausgangslage: drei im Bestand an verschiedenen Orten, eins ausgesondert, eins bestellt.
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "Standortprobe", "Ju Sta")
	setze(testdaten.LegeExemplarAn(t, pool, titel, "STM-REGAL", true, ""), `standort = 'Regal 11'`)
	testdaten.LegeExemplarAn(t, pool, titel, "STM-OHNE", true, "")
	setze(testdaten.LegeExemplarAn(t, pool, titel, "STM-SCHRANK", true, ""), `standort = 'Lehrerschrank'`)
	setze(testdaten.LegeExemplarAn(t, pool, titel, "STM-WEG", true, ""),
		`standort = 'Keller', ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'AUSSORTIERT'`)
	setze(testdaten.LegeExemplarAn(t, pool, titel, "STM-BESTELLT", false, ""), `bestellstatus = 'bestellt'`)

	// 1. Der Einzelabruf zählt die Standorte im Bestand, wie die Titel-Verwaltung.
	anfrage := httptest.NewRequest(http.MethodGet, "/api/books/"+titel, nil)
	anfrage.SetPathValue("id", titel)
	rec := httptest.NewRecorder()
	tueren.Titel()(rec, anfrage)
	var gelesen struct {
		Bestand   int                       `json:"stock"`
		Standorte []repository.StandortZahl `json:"standorte"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &gelesen); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("Einzelabruf: %d %s (%v)", rec.Code, rec.Body.String(), err)
	}
	if gelesen.Bestand != 3 || len(gelesen.Standorte) != 2 {
		t.Fatalf("Einzelabruf: Bestand %d, Standorte %+v; erwartet 3 und zwei Standorte", gelesen.Bestand, gelesen.Standorte)
	}

	// 2. Ein Wert gilt für alle, die nicht ausgesondert sind, auch für das bestellte.
	if rec := sende(http.MethodPut, titel, map[string]any{"standort": "  Magazin "}); rec.Code != http.StatusOK {
		t.Fatalf("Standort setzen: %d %s", rec.Code, rec.Body.String())
	}
	soll := map[string]string{"STM-REGAL": "Magazin", "STM-OHNE": "Magazin", "STM-SCHRANK": "Magazin",
		"STM-WEG": "Keller", "STM-BESTELLT": "Magazin"}
	for nummer, standort := range standorte(titel) {
		if standort != soll[nummer] {
			t.Errorf("nach dem Setzen: %s steht in %q, erwartet %q", nummer, standort, soll[nummer])
		}
	}
	if n := protokoll(titel); n != 4 {
		t.Errorf("Protokoll nach dem Setzen: %d Einträge, erwartet 4", n)
	}

	// 3. Derselbe Wert noch einmal ändert nichts; ohne das Feld bleibt der Standort.
	if rec := sende(http.MethodPut, titel, map[string]any{"standort": "Magazin"}); rec.Code != http.StatusOK {
		t.Fatalf("derselbe Standort: %d %s", rec.Code, rec.Body.String())
	}
	if rec := sende(http.MethodPut, titel, map[string]any{"title": "Standortprobe, neu"}); rec.Code != http.StatusOK {
		t.Fatalf("ohne Standort: %d %s", rec.Code, rec.Body.String())
	}
	if n := protokoll(titel); n != 4 {
		t.Errorf("Protokoll ohne Änderung: %d Einträge, erwartet 4", n)
	}
	if s := standorte(titel)["STM-OHNE"]; s != "Magazin" {
		t.Errorf("ohne das Feld: STM-OHNE steht in %q, erwartet Magazin", s)
	}

	// 4. Mehr Bestand und ein neuer Standort in einem Speichern: Die neuen bekommen ihn auch.
	rec = sende(http.MethodPut, titel, map[string]any{"stock": 5, "stockGesehen": 3, "standort": "Regal 5"})
	if rec.Code != http.StatusOK {
		t.Fatalf("Bestand und Standort: %d %s", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_exemplare
		WHERE titel_id = $1 AND NOT ist_ausgesondert AND standort IS DISTINCT FROM 'Regal 5'`, titel); n != 0 {
		t.Errorf("Bestand und Standort: %d Exemplare stehen nicht in Regal 5", n)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_exemplare
		WHERE titel_id = $1 AND NOT ist_ausgesondert`, titel); n != 6 {
		t.Errorf("Bestand und Standort: %d Exemplare, erwartet 5 im Bestand und 1 bestelltes", n)
	}

	// 5. Leer nimmt ihn allen, die nicht ausgesondert sind.
	if rec := sende(http.MethodPut, titel, map[string]any{"standort": ""}); rec.Code != http.StatusOK {
		t.Fatalf("Standort leeren: %d %s", rec.Code, rec.Body.String())
	}
	for nummer, standort := range standorte(titel) {
		erwartet := "(NULL)"
		if nummer == "STM-WEG" {
			erwartet = "Keller"
		}
		if standort != erwartet {
			t.Errorf("nach dem Leeren: %s steht in %q, erwartet %q", nummer, standort, erwartet)
		}
	}

	// 6. Ohne Exemplar: abgelehnt, und auch der Rest des Speicherns bleibt ungeschehen.
	leer := testdaten.LegeTitelMitSignaturAn(t, pool, "Standortprobe ohne Bestand", "Ju Leer")
	rec = sende(http.MethodPut, leer, map[string]any{"title": "Umbenannt", "standort": "Regal 5"})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "kein Exemplar") {
		t.Fatalf("ohne Exemplar: %d %s, erwartet 400 mit „kein Exemplar“", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_titel WHERE id = $1 AND titel = 'Umbenannt'`, leer); n != 0 {
		t.Error("ohne Exemplar: Der Titel wurde trotz Ablehnung umbenannt")
	}
	if rec := sende(http.MethodPut, leer, map[string]any{"standort": ""}); rec.Code != http.StatusOK {
		t.Errorf("leerer Standort ohne Exemplar: %d %s, erwartet 200", rec.Code, rec.Body.String())
	}

	// 7. Beim Anlegen bekommen die Exemplare des Bestands den Standort; ohne Bestand kein Titel.
	rec = sende(http.MethodPost, "", map[string]any{"title": "Standortprobe neu", "author": "Probe",
		"signatur": "Ju Neu", "stock": 2, "standort": " Lehrerschrank "})
	if rec.Code != http.StatusCreated {
		t.Fatalf("Anlegen mit Standort: %d %s", rec.Code, rec.Body.String())
	}
	var neu struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &neu); err != nil {
		t.Fatal(err)
	}
	if je := standorte(neu.ID); len(je) != 2 {
		t.Errorf("Anlegen mit Standort: %d Exemplare, erwartet 2", len(je))
	} else {
		for nummer, standort := range je {
			if standort != "Lehrerschrank" {
				t.Errorf("Anlegen mit Standort: %s steht in %q", nummer, standort)
			}
		}
	}
	rec = sende(http.MethodPost, "", map[string]any{"title": "Standortprobe ohne", "author": "Probe",
		"signatur": "Ju Ohne", "standort": "Lehrerschrank"})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "kein Exemplar") {
		t.Fatalf("Anlegen ohne Bestand: %d %s, erwartet 400 mit „kein Exemplar“", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_titel WHERE titel = 'Standortprobe ohne'`); n != 0 {
		t.Error("Anlegen ohne Bestand: Der Titel entstand trotz Ablehnung")
	}
}
