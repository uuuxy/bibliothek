package bestellung

import (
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
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Der Rückweg für den Topf einer Bestellung, am Live-Pfad über die Tür, mit Protokoll.
//
// Drei Dinge müssen zusammen wahr sein: Die Spalte trägt den neuen Topf, das
// Protokoll der Verwaltung kennt von/nach/Grund, und ohne Grund oder mit unbekanntem Topf passiert
// nichts — weder Zeile noch Protokoll. Mit dem Topf wechseln Kundennummer und Nachlass des
// Lieferanten für den neuen Topf; das Neurechnen der Beträge prüft
// internal/service/bestellung_nachlass_pg_test.go.

// korrigiereTopfUeberTuer ruft PUT /api/bestellungen/{id}/mittel als angemeldeter
// Bearbeiter (echter Benutzer in den Claims — audit_logs.admin_id zeigt auf benutzer,
// ein erfundener Akteur ließe den Protokolleintrag still scheitern).
func korrigiereTopfUeberTuer(t *testing.T, srv *Tueren, pool *pgxpool.Pool, bestellungID, rumpf string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/bestellungen/"+bestellungID+"/mittel", strings.NewReader(rumpf))
	req.SetPathValue("id", bestellungID)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
		&auth.Claims{KontoID: testdaten.LegeBearbeiterAn(t, pool), Rolle: auth.RolleAdmin}))
	rec := httptest.NewRecorder()
	srv.BestellungMittelKorrigieren()(rec, req)
	return rec
}

func topfInDB(t *testing.T, pool *pgxpool.Pool, id string) *string {
	t.Helper()
	var mittel *string
	if err := pool.QueryRow(context.Background(), `SELECT mittel FROM bestellungen_verlauf WHERE id = $1`, id).Scan(&mittel); err != nil {
		t.Fatalf("Topf lesen: %v", err)
	}
	return mittel
}

func TestBestellungTopfKorrektur_SchreibtTopfUndProtokoll(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	if _, err := pool.Exec(ctx, `TRUNCATE audit_logs`); err != nil {
		t.Fatal(err)
	}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Korrektur-Haendler", false)
	if _, err := pool.Exec(ctx, `UPDATE lieferanten SET kundennummer_schultraeger = 'BIB-Korrektur' WHERE id = $1`, lieferant); err != nil {
		t.Fatal(err)
	}
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Korrektur")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)
	rec := bestelleMitTopf(t, srv, lieferant, titel, mitteltopf.Land)
	if rec.Code != http.StatusOK {
		t.Fatalf("Bestellung anlegen: %d %s", rec.Code, rec.Body.String())
	}
	var id string
	if err := pool.QueryRow(ctx, `SELECT id FROM bestellungen_verlauf WHERE lieferant_id = $1`, lieferant).Scan(&id); err != nil {
		t.Fatal(err)
	}

	// 1. Korrektur Land → Schulträger mit Grund.
	rec = korrigiereTopfUeberTuer(t, srv, pool, id, `{"mittel":"schultraeger","grund":"Titel war falsch als Lernmittel gekennzeichnet"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("Korrektur: %d %s", rec.Code, rec.Body.String())
	}
	var antwort struct {
		Mittel    string `json:"mittel"`
		Von       string `json:"von"`
		Geaendert bool   `json:"geaendert"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	if antwort.Mittel != "schultraeger" || antwort.Von != "land" || !antwort.Geaendert {
		t.Errorf("Antwort: %+v — muss neuen Topf, alten Topf und geaendert=true nennen", antwort)
	}
	if got := topfInDB(t, pool, id); got == nil || *got != "schultraeger" {
		t.Errorf("Topf in der Datenbank: %v, erwartet schultraeger", got)
	}

	// Kundennummer und Nachlass sind die des Lieferanten für die Schülerbücherei.
	var kundennummerNachher string
	var nachlassNachher int
	if err := pool.QueryRow(ctx, `SELECT kundennummer, nachlass FROM bestellungen_verlauf WHERE id = $1`, id).
		Scan(&kundennummerNachher, &nachlassNachher); err != nil {
		t.Fatal(err)
	}
	if kundennummerNachher != "BIB-Korrektur" || nachlassNachher != 10 {
		t.Errorf("Kundennummer %q und Nachlass %d, erwartet BIB-Korrektur und 10", kundennummerNachher, nachlassNachher)
	}

	// 2. Das Protokoll kennt von, nach, Grund, Kundennummer und Nachlass — als JSON gelesen,
	//    nicht als Text verglichen (jsonb rendert mit eigenen Leerzeichen).
	var detailsRoh []byte
	err := pool.QueryRow(ctx, `SELECT details FROM audit_logs WHERE aktion = $1`, aktionBestellungMittelKorrigiert).Scan(&detailsRoh)
	if err != nil {
		t.Fatalf("Audit-Eintrag fehlt: %v", err)
	}
	var details map[string]any
	if err := json.Unmarshal(detailsRoh, &details); err != nil {
		t.Fatalf("Audit-Details lesen: %v", err)
	}
	erwartet := map[string]any{"von": "land", "nach": "schultraeger", "grund": "Titel war falsch als Lernmittel gekennzeichnet", "bestellung_id": id,
		"kundennummer_von": "K-Korrektur-Haendler", "kundennummer_nach": "BIB-Korrektur", "nachlass_von": float64(12), "nachlass_nach": float64(10)}
	for schluessel, wert := range erwartet {
		if details[schluessel] != wert {
			t.Errorf("Audit-Details[%s] = %v, erwartet %v (gesamt: %s)", schluessel, details[schluessel], wert, string(detailsRoh))
		}
	}

	// 3. Dieselbe Korrektur noch einmal: kein zweiter Eintrag im Protokoll, geaendert=false.
	rec = korrigiereTopfUeberTuer(t, srv, pool, id, `{"mittel":"schultraeger","grund":"nochmal"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"geaendert":false`) {
		t.Errorf("Wiederholung: %d %s — muss 200 mit geaendert=false sein", rec.Code, rec.Body.String())
	}
	var anzahl int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE aktion = $1`, aktionBestellungMittelKorrigiert).Scan(&anzahl); err != nil {
		t.Fatal(err)
	}
	if anzahl != 1 {
		t.Errorf("%d Audit-Einträge, erwartet 1 — eine Wiederholung ohne Änderung darf nichts protokollieren", anzahl)
	}
}

func TestBestellungTopfKorrektur_OhneGrundOderMitUnbekanntemTopfPassiertNichts(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	if _, err := pool.Exec(ctx, `TRUNCATE audit_logs`); err != nil {
		t.Fatal(err)
	}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Korrektur-Haendler-2", false)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Korrektur-2")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)
	if rec := bestelleMitTopf(t, srv, lieferant, titel, mitteltopf.Land); rec.Code != http.StatusOK {
		t.Fatalf("Bestellung anlegen: %d", rec.Code)
	}
	var id string
	if err := pool.QueryRow(ctx, `SELECT id FROM bestellungen_verlauf WHERE lieferant_id = $1`, lieferant).Scan(&id); err != nil {
		t.Fatal(err)
	}

	for _, rumpf := range []string{
		`{"mittel":"schultraeger","grund":"   "}`,
		`{"mittel":"schultraeger"}`,
		`{"mittel":"kreis","grund":"x"}`,
		`{"grund":"x"}`,
	} {
		if rec := korrigiereTopfUeberTuer(t, srv, pool, id, rumpf); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: Status %d, erwartet 400: %s", rumpf, rec.Code, rec.Body.String())
		}
	}
	if got := topfInDB(t, pool, id); got == nil || *got != "land" {
		t.Errorf("Topf wurde trotz abgewiesener Anfrage verändert: %v", got)
	}
	var anzahl int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE aktion = $1`, aktionBestellungMittelKorrigiert).Scan(&anzahl); err != nil {
		t.Fatal(err)
	}
	if anzahl != 0 {
		t.Errorf("%d Audit-Einträge für abgewiesene Anfragen", anzahl)
	}

	unbekannt := "00000000-0000-0000-0000-000000000000"
	if rec := korrigiereTopfUeberTuer(t, srv, pool, unbekannt, `{"mittel":"land","grund":"x"}`); rec.Code != http.StatusNotFound {
		t.Errorf("unbekannte Bestellung: Status %d, erwartet 404", rec.Code)
	}
}

// Alt-Bestellung „ohne Zuordnung" (NULL): Der Rückweg ordnet sie zu, das Protokoll nennt
// von="" — so ist im Protokoll sichtbar, dass hier erstmals zugeordnet wurde.
func TestBestellungTopfKorrektur_OrdnetAltBestellungOhneZuordnungZu(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	if _, err := pool.Exec(ctx, `TRUNCATE audit_logs`); err != nil {
		t.Fatal(err)
	}

	id := testdaten.LegeBestellungOhneTopfAn(t, pool, "alt-ohne-zuordnung", nil)
	rec := korrigiereTopfUeberTuer(t, srv, pool, id, `{"mittel":"land","grund":"Rechnung liegt vor, war Lernmittel"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"von":""`) {
		t.Fatalf("Alt-Bestellung zuordnen: %d %s", rec.Code, rec.Body.String())
	}
	if got := topfInDB(t, pool, id); got == nil || *got != "land" {
		t.Errorf("Topf: %v, erwartet land", got)
	}
}

// Ein kleinerer Nachlass macht die Summe größer: Fasst ihre Spalte sie im neuen Topf nicht mehr,
// kommt der Satz zur Grenze statt eines Serverfehlers, und Topf, Satz und Summe bleiben.
func TestBestellungTopfKorrektur_SummeUeberDerGrenzeAendertNichts(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Korrektur-Grenze", false)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Korrektur-Grenze")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)
	if rec := bestelleMitTopf(t, srv, lieferant, titel, mitteltopf.Land); rec.Code != http.StatusOK {
		t.Fatalf("Bestellung anlegen: %d %s", rec.Code, rec.Body.String())
	}
	var id string
	if err := pool.QueryRow(ctx, `SELECT id FROM bestellungen_verlauf WHERE lieferant_id = $1`, lieferant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	// Nach 12 % fassen 1.136 Stück zu 99.999,99 € die Spalte (99.967.988,64 €), nach 10 % nicht mehr
	// (102.239.988,64 €).
	if _, err := pool.Exec(ctx, `
		INSERT INTO bestellungen_positionen (bestellung_id, titel_name, menge, einzelpreis)
		SELECT $1, 'Füllposten', m, 99999.99 FROM unnest(ARRAY[200, 200, 200, 200, 200, 136]) AS m`, id); err != nil {
		t.Fatalf("Füllposten anlegen: %v", err)
	}
	var summeVorher string
	if err := pool.QueryRow(ctx, `SELECT gesamtbetrag::text FROM bestellungen_verlauf WHERE id = $1`, id).Scan(&summeVorher); err != nil {
		t.Fatal(err)
	}

	rec := korrigiereTopfUeberTuer(t, srv, pool, id, `{"mittel":"schultraeger","grund":"Bücherei"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "99.999.999,99") {
		t.Errorf("Status %d, %s; erwartet 400 mit der Grenze der Summe", rec.Code, rec.Body.String())
	}
	var mittel, summe string
	var nachlass int
	if err := pool.QueryRow(ctx, `SELECT mittel, nachlass, gesamtbetrag::text FROM bestellungen_verlauf WHERE id = $1`, id).
		Scan(&mittel, &nachlass, &summe); err != nil {
		t.Fatal(err)
	}
	if mittel != "land" || nachlass != 12 || summe != summeVorher {
		t.Errorf("Topf %s, Nachlass %d, Summe %s; erwartet land, 12 und %s", mittel, nachlass, summe, summeVorher)
	}
}
