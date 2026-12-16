package katalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Das Eigentum in der Buchakte: Die Exemplarliste nennt es mit
// Herkunft, und PUT /api/exemplare/eigentum setzt es für markierte Exemplare — mit Grund und
// Protokoll, alle oder keins.

// eigentumSetzen ruft PUT /api/exemplare/eigentum als Admin.
func eigentumSetzen(t *testing.T, srv *Tueren, pool *pgxpool.Pool, ids []string, eigentum, grund string) *httptest.ResponseRecorder {
	t.Helper()
	rumpf, err := json.Marshal(exemplarEigentumAnfrage{ExemplarIDs: ids, Eigentum: eigentum, Grund: grund})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/exemplare/eigentum", strings.NewReader(string(rumpf)))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
		&auth.Claims{KontoID: testdaten.LegeBearbeiterAn(t, pool), Rolle: auth.RolleAdmin}))
	rec := httptest.NewRecorder()
	srv.ExemplarEigentumSetzen()(rec, req)
	return rec
}

// exemplarKarten liest GET /api/buecher/titel/{id}/exemplare, je Barcode eine Zeile.
func exemplarKarten(t *testing.T, srv *Tueren, pool *pgxpool.Pool, titelID string) map[string]map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/buecher/titel/"+titelID+"/exemplare", nil)
	req.SetPathValue("id", titelID)
	rec := httptest.NewRecorder()
	srv.TitelExemplare(repository.NewBescheidAbfragen(pool))(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Exemplarliste: Status %d: %s", rec.Code, rec.Body.String())
	}
	var liste []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &liste); err != nil {
		t.Fatal(err)
	}
	je := map[string]map[string]any{}
	for _, z := range liste {
		je[fmt.Sprint(z["barcode_id"])] = z
	}
	return je
}

func pruefeKarte(t *testing.T, karten map[string]map[string]any, barcode, eigentum, herkunft, vermerk string) {
	t.Helper()
	k := karten[barcode]
	if k == nil {
		t.Fatalf("%s fehlt in der Exemplarliste", barcode)
	}
	if k["eigentum"] != eigentum || k["eigentum_herkunft"] != herkunft || k["altsoftware_eigentumsvermerk"] != vermerk {
		t.Errorf("%s: eigentum %v, herkunft %v, vermerk %v — erwartet %q, %q, %q", barcode,
			k["eigentum"], k["eigentum_herkunft"], k["altsoftware_eigentumsvermerk"], eigentum, herkunft, vermerk)
	}
}

func TestExemplarEigentum_AnzeigenUndAendern(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lektuere := testdaten.LegeTitelMitSignaturAn(t, pool, "Nathan der Weise", "Ga Les")
	einfach := testdaten.LegeExemplarAn(t, pool, lektuere, "EE-VORGABE", true, "")
	ausAltsoftware := testdaten.LegeExemplarAn(t, pool, lektuere, "EE-ALTSOFTWARE", true, "")
	if _, err := pool.Exec(ctx, `
		UPDATE buecher_exemplare SET eigentum = 'land', eigentum_quelle = 'altsoftware',
		       erweiterte_eigenschaften = '{"altsoftware_eigentumsvermerk": "Land Hessen"}'
		WHERE id = $1`, ausAltsoftware); err != nil {
		t.Fatalf("Stand aus der bisherigen Bibliothekssoftware: %v", err)
	}
	foerderverein := testdaten.LegeExemplarAn(t, pool, lektuere, "EE-FOERDERVEREIN", true, "")
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare
		SET erweiterte_eigenschaften = '{"altsoftware_eigentumsvermerk": "Förderverein"}' WHERE id = $1`, foerderverein); err != nil {
		t.Fatalf("Vermerk ohne Zuordnung: %v", err)
	}
	bestellt := testdaten.LegeExemplarAn(t, pool, lektuere, "EE-BESTELLT", true, "")
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET bestellung_id = $2 WHERE id = $1`,
		bestellt, testdaten.LegeBestellungAn(t, mitteltopf.Land)); err != nil {
		t.Fatalf("Bestellung: %v", err)
	}

	// 1. Anzeigen: Eigentum und Herkunft nach der einen Regel.
	karten := exemplarKarten(t, srv, pool, lektuere)
	pruefeKarte(t, karten, "EE-VORGABE", mitteltopf.Schultraeger, "vorgabe", "")
	pruefeKarte(t, karten, "EE-ALTSOFTWARE", mitteltopf.Land, "altsoftware", "Land Hessen")
	pruefeKarte(t, karten, "EE-FOERDERVEREIN", mitteltopf.Schultraeger, "vorgabe", "Förderverein")
	pruefeKarte(t, karten, "EE-BESTELLT", mitteltopf.Land, "bestellung", "")

	// 2. Ändern: zwei markiert, beide werden „von Hand" — auch das aus der bisherigen Bibliothekssoftware, das schon Land war.
	protokoll := func() int {
		return pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM audit_log WHERE tabelle = 'buecher_exemplare'
			AND kontext = 'Eigentum von Hand geändert'`)
	}
	rec := eigentumSetzen(t, srv, pool, []string{einfach, ausAltsoftware}, mitteltopf.Land, " Klassensatz aus LMF-Mitteln ")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"geaendert":2`) {
		t.Fatalf("Ändern: Status %d: %s — erwartet 200 und 2 geändert", rec.Code, rec.Body.String())
	}
	karten = exemplarKarten(t, srv, pool, lektuere)
	pruefeKarte(t, karten, "EE-VORGABE", mitteltopf.Land, "hand", "")
	pruefeKarte(t, karten, "EE-ALTSOFTWARE", mitteltopf.Land, "hand", "Land Hessen")
	if n := protokoll(); n != 2 {
		t.Errorf("Protokoll: %d Einträge, erwartet 2", n)
	}
	var alt, neu, grund string
	if err := pool.QueryRow(ctx, `SELECT details->>'eigentum_alt', details->>'eigentum_neu', details->>'grund'
		FROM audit_log WHERE datensatz_id = $1 AND kontext = 'Eigentum von Hand geändert'`, einfach).Scan(&alt, &neu, &grund); err != nil {
		t.Fatalf("Protokolleintrag lesen: %v", err)
	}
	if alt != "" || neu != mitteltopf.Land || grund != "Klassensatz aus LMF-Mitteln" {
		t.Errorf("Protokoll: alt %q, neu %q, Grund %q", alt, neu, grund)
	}

	// 3. Dasselbe noch einmal ändert nichts und schreibt nichts.
	if rec := eigentumSetzen(t, srv, pool, []string{einfach}, mitteltopf.Land, "doppelt"); !strings.Contains(rec.Body.String(), `"geaendert":0`) {
		t.Errorf("Wiederholung: %s — erwartet 0 geändert", rec.Body.String())
	}
	if n := protokoll(); n != 2 {
		t.Errorf("Wiederholung schrieb ins Protokoll: %d Einträge", n)
	}

	// 4. Zurück auf die Vorgabe: Die Angabe am Exemplar fällt, die Faustregel gilt wieder.
	if rec := eigentumSetzen(t, srv, pool, []string{einfach}, "", "versehentlich gesetzt"); rec.Code != http.StatusOK {
		t.Fatalf("Vorgabe: Status %d: %s", rec.Code, rec.Body.String())
	}
	pruefeKarte(t, exemplarKarten(t, srv, pool, lektuere), "EE-VORGABE", mitteltopf.Schultraeger, "vorgabe", "")

	// 5. Abweisen, ohne etwas zu ändern.
	unbekannt := "00000000-0000-4000-8000-000000000000"
	faelle := []struct {
		name     string
		ids      []string
		eigentum string
		grund    string
		status   int
		meldung  string
	}{
		{"ohne Grund", []string{foerderverein}, mitteltopf.Land, "  ", http.StatusBadRequest, "Eigentum nicht geändert: der Grund fehlt"},
		{"unbekanntes Eigentum", []string{foerderverein}, "stadt", "Grund", http.StatusBadRequest,
			"Eigentum nicht geändert: unbekanntes Eigentum „stadt“"},
		{"keine Kennung", []string{"EE-FOERDERVEREIN"}, mitteltopf.Land, "Grund", http.StatusBadRequest,
			"Ungültige Kennung im Feld „exemplar_ids[0]“"},
		{"leere Auswahl", nil, mitteltopf.Land, "Grund", http.StatusBadRequest, "Bitte das Feld „exemplar_ids“ ausfüllen"},
		{"eine gibt es nicht", []string{foerderverein, unbekannt}, mitteltopf.Land, "Grund", http.StatusNotFound,
			"Ein gewähltes Exemplar gibt es nicht mehr, geändert wurde nichts. Bitte die Seite neu laden."},
	}
	for _, f := range faelle {
		rec := eigentumSetzen(t, srv, pool, f.ids, f.eigentum, f.grund)
		if rec.Code != f.status {
			t.Errorf("%s: Status %d, erwartet %d: %s", f.name, rec.Code, f.status, rec.Body.String())
		} else if got := tuertest.Fehlermeldung(t, rec); got != f.meldung {
			t.Errorf("%s: Meldung %q, erwartet %q", f.name, got, f.meldung)
		}
	}
	pruefeKarte(t, exemplarKarten(t, srv, pool, lektuere), "EE-FOERDERVEREIN", mitteltopf.Schultraeger, "vorgabe", "Förderverein")

	// 6. Die Datenbank verlangt zum Eigentum die Quelle (chk_exemplar_eigentum_mit_quelle).
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET eigentum = 'land' WHERE id = $1`, foerderverein); err == nil {
		t.Error("Eigentum ohne Quelle wurde angenommen — chk_exemplar_eigentum_mit_quelle fehlt")
	}
}

// Dieselbe Kennung zweimal in einer Auswahl ist ein Exemplar, kein fehlendes: Gezählt wird, was
// verschieden ist. Großbuchstaben weist schon die Prüfung der Kennung ab (kennung.IstUUID).
func TestExemplarEigentum_GleicheKennungZweimal(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "Doppelt gewählt", "Do Pe")
	ex := testdaten.LegeExemplarAn(t, pool, titel, "EE-DOPPELT", true, "")

	rec := eigentumSetzen(t, srv, pool, []string{ex, ex}, mitteltopf.Land, "Beleg")
	if rec.Code != http.StatusOK {
		t.Errorf("Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
}
