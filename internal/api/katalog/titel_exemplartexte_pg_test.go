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
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
)

// exemplartextFeld ist ein Feld der Titelmaske, das für alle Exemplare des Titels gilt: sein Name in der
// Anfrage und als Spalte, die Liste im Einzelabruf, der Satz im Protokoll und der einer Ablehnung.
type exemplartextFeld struct{ name, liste, protokoll, meldung string }

// Die Felder „Standort" und „Hinweis beim Scannen" der Titelmaske geben beim Speichern allen Exemplaren
// des Titels, die nicht ausgesondert sind, denselben Wert: auch bestellten und denen, die dasselbe
// Speichern mit dem Bestand anlegt. Jede Änderung steht mit der Person im Protokoll. Ohne Exemplar lehnt
// die Tür ab, statt den Wert still zu verwerfen. Der Einzelabruf nennt die Werte, aus denen die Maske das
// Feld vorbelegt.
func TestTitelmaske_StandortUndHinweisGeltenFuerAlleExemplare(t *testing.T) {
	for _, feld := range []exemplartextFeld{
		{"standort", "standorte", "Standort geändert", "Standort nicht gespeichert"},
		{"hinweis", "hinweise", "Hinweis beim Scannen geändert", "Hinweis nicht gespeichert"},
	} {
		t.Run(feld.name, func(t *testing.T) { pruefeExemplartextDerMaske(t, feld) })
	}
}

func pruefeExemplartextDerMaske(t *testing.T, feld exemplartextFeld) {
	t.Helper()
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
	// werte nennt je Exemplar des Titels den Wert, „(NULL)" heißt keiner.
	werte := func(titelID string) map[string]string {
		t.Helper()
		rows, err := pool.Query(ctx, `SELECT barcode_id, coalesce(`+feld.name+`, '(NULL)')
			FROM buecher_exemplare WHERE titel_id = $1`, titelID)
		if err != nil {
			t.Fatalf("Werte lesen: %v", err)
		}
		defer rows.Close()
		je := map[string]string{}
		for rows.Next() {
			var nummer, wert string
			if err := rows.Scan(&nummer, &wert); err != nil {
				t.Fatalf("Werte lesen: %v", err)
			}
			je[nummer] = wert
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("Werte lesen: %v", err)
		}
		return je
	}
	protokoll := func(titelID string) int {
		return pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM audit_log
			WHERE tabelle = 'buecher_exemplare' AND kontext = $3 AND bearbeiter_id = $2
			  AND datensatz_id IN (SELECT id FROM buecher_exemplare WHERE titel_id = $1)`, titelID, bearbeiter, feld.protokoll)
	}
	setze := func(id, zuweisung string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET `+zuweisung+` WHERE id = $1`, id); err != nil {
			t.Fatalf("Ausgangslage: %v", err)
		}
	}

	// Ausgangslage: drei im Bestand mit verschiedenen Werten, eins ausgesondert, eins bestellt.
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "Standortprobe", "Ju Sta")
	setze(testdaten.LegeExemplarAn(t, pool, titel, "STM-REGAL", true, ""), feld.name+` = 'Regal 11'`)
	testdaten.LegeExemplarAn(t, pool, titel, "STM-OHNE", true, "")
	setze(testdaten.LegeExemplarAn(t, pool, titel, "STM-SCHRANK", true, ""), feld.name+` = 'Lehrerschrank'`)
	setze(testdaten.LegeExemplarAn(t, pool, titel, "STM-WEG", true, ""),
		feld.name+` = 'Keller', ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'AUSSORTIERT'`)
	setze(testdaten.LegeExemplarAn(t, pool, titel, "STM-BESTELLT", false, ""), `bestellstatus = 'bestellt'`)

	// 1. Der Einzelabruf zählt die Werte im Bestand.
	anfrage := httptest.NewRequest(http.MethodGet, "/api/books/"+titel, nil)
	anfrage.SetPathValue("id", titel)
	rec := httptest.NewRecorder()
	tueren.Titel()(rec, anfrage)
	var gelesen map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &gelesen); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("Einzelabruf: %d %s (%v)", rec.Code, rec.Body.String(), err)
	}
	wantListe := []any{map[string]any{feld.name: "Lehrerschrank", "anzahl": 1.0}, map[string]any{feld.name: "Regal 11", "anzahl": 1.0}}
	if diff := cmp.Diff(wantListe, gelesen[feld.liste]); diff != "" || gelesen["stock"] != 3.0 {
		t.Fatalf("Einzelabruf: Bestand %v, erwartet 3; %s (-erwartet +ist):\n%s", gelesen["stock"], feld.liste, diff)
	}

	// 2. Ein Wert gilt für alle, die nicht ausgesondert sind, auch für das bestellte.
	if rec := sende(http.MethodPut, titel, map[string]any{feld.name: "  Magazin "}); rec.Code != http.StatusOK {
		t.Fatalf("Wert setzen: %d %s", rec.Code, rec.Body.String())
	}
	soll := map[string]string{"STM-REGAL": "Magazin", "STM-OHNE": "Magazin", "STM-SCHRANK": "Magazin",
		"STM-WEG": "Keller", "STM-BESTELLT": "Magazin"}
	for nummer, wert := range werte(titel) {
		if wert != soll[nummer] {
			t.Errorf("nach dem Setzen: %s trägt %q, erwartet %q", nummer, wert, soll[nummer])
		}
	}
	if n := protokoll(titel); n != 4 {
		t.Errorf("Protokoll nach dem Setzen: %d Einträge, erwartet 4", n)
	}

	// 3. Derselbe Wert noch einmal ändert nichts; ohne das Feld bleibt der Wert.
	if rec := sende(http.MethodPut, titel, map[string]any{feld.name: "Magazin"}); rec.Code != http.StatusOK {
		t.Fatalf("derselbe Wert: %d %s", rec.Code, rec.Body.String())
	}
	if rec := sende(http.MethodPut, titel, map[string]any{"title": "Standortprobe, neu"}); rec.Code != http.StatusOK {
		t.Fatalf("ohne das Feld: %d %s", rec.Code, rec.Body.String())
	}
	if n := protokoll(titel); n != 4 {
		t.Errorf("Protokoll ohne Änderung: %d Einträge, erwartet 4", n)
	}
	if s := werte(titel)["STM-OHNE"]; s != "Magazin" {
		t.Errorf("ohne das Feld: STM-OHNE trägt %q, erwartet Magazin", s)
	}

	// 4. Mehr Bestand und ein neuer Wert in einem Speichern: Die neuen bekommen ihn auch.
	rec = sende(http.MethodPut, titel, map[string]any{"stock": 5, "stockGesehen": 3, feld.name: "Regal 5"})
	if rec.Code != http.StatusOK {
		t.Fatalf("Bestand und Wert: %d %s", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_exemplare
		WHERE titel_id = $1 AND NOT ist_ausgesondert AND `+feld.name+` IS DISTINCT FROM 'Regal 5'`, titel); n != 0 {
		t.Errorf("Bestand und Wert: %d Exemplare tragen nicht „Regal 5“", n)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_exemplare
		WHERE titel_id = $1 AND NOT ist_ausgesondert`, titel); n != 6 {
		t.Errorf("Bestand und Wert: %d Exemplare, erwartet 5 im Bestand und 1 bestelltes", n)
	}

	// 5. Leer nimmt ihn allen, die nicht ausgesondert sind.
	if rec := sende(http.MethodPut, titel, map[string]any{feld.name: ""}); rec.Code != http.StatusOK {
		t.Fatalf("Wert leeren: %d %s", rec.Code, rec.Body.String())
	}
	for nummer, wert := range werte(titel) {
		erwartet := "(NULL)"
		if nummer == "STM-WEG" {
			erwartet = "Keller"
		}
		if wert != erwartet {
			t.Errorf("nach dem Leeren: %s trägt %q, erwartet %q", nummer, wert, erwartet)
		}
	}

	// 6. Ohne Exemplar: abgelehnt, und auch der Rest des Speicherns bleibt ungeschehen.
	leer := testdaten.LegeTitelMitSignaturAn(t, pool, "Standortprobe ohne Bestand", "Ju Leer")
	rec = sende(http.MethodPut, leer, map[string]any{"title": "Umbenannt", feld.name: "Regal 5"})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), feld.meldung+": der Titel hat kein Exemplar") {
		t.Fatalf("ohne Exemplar: %d %s, erwartet 400 mit „kein Exemplar“", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_titel WHERE id = $1 AND titel = 'Umbenannt'`, leer); n != 0 {
		t.Error("ohne Exemplar: Der Titel wurde trotz Ablehnung umbenannt")
	}
	if rec := sende(http.MethodPut, leer, map[string]any{feld.name: ""}); rec.Code != http.StatusOK {
		t.Errorf("leerer Wert ohne Exemplar: %d %s, erwartet 200", rec.Code, rec.Body.String())
	}

	// 7. Beim Anlegen bekommen die Exemplare des Bestands den Wert; ohne Bestand kein Titel.
	rec = sende(http.MethodPost, "", map[string]any{"title": "Standortprobe neu", "author": "Probe",
		"signatur": "Ju Neu", "stock": 2, feld.name: " Lehrerschrank "})
	if rec.Code != http.StatusCreated {
		t.Fatalf("Anlegen mit Wert: %d %s", rec.Code, rec.Body.String())
	}
	var neu struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &neu); err != nil {
		t.Fatal(err)
	}
	if je := werte(neu.ID); len(je) != 2 {
		t.Errorf("Anlegen mit Wert: %d Exemplare, erwartet 2", len(je))
	} else {
		for nummer, wert := range je {
			if wert != "Lehrerschrank" {
				t.Errorf("Anlegen mit Wert: %s trägt %q", nummer, wert)
			}
		}
	}
	rec = sende(http.MethodPost, "", map[string]any{"title": "Standortprobe ohne", "author": "Probe",
		"signatur": "Ju Ohne", feld.name: "Lehrerschrank"})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), feld.meldung+": der Titel hat kein Exemplar") {
		t.Fatalf("Anlegen ohne Bestand: %d %s, erwartet 400 mit „kein Exemplar“", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_titel WHERE titel = 'Standortprobe ohne'`); n != 0 {
		t.Error("Anlegen ohne Bestand: Der Titel entstand trotz Ablehnung")
	}
}
