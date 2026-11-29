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

// Kommt ein verlorenes Buch in der Buchakte zurück, sagt die Antwort, was mit seiner Forderung
// geschah: Liegt sie noch bei der Schule, ist sie storniert. Liegt der Bescheid schon bei der
// Schulaufsicht, bleibt sie offen, und der Hinweis nennt die Nummer, zu der jemand anrufen muss.
func TestExemplarStatus_RueckkehrNenntForderungUndAufsicht(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	testdaten.LeereBescheide(t, pool)
	ctx := context.Background()
	schuelerID := testdaten.LegeSchuelerAn(t, pool, "RK-S1", "Rückkehrkind", "08A")
	titelID := testdaten.LegeTitelMitSignaturAn(t, pool, "Rückkehr-Roman", "Jug Rue")
	admin := testdaten.LegeBearbeiterAn(t, pool)
	var bescheidID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO schadensersatz_bescheide (schueler_id, mittel, kassenjahr, laufende_nr, referenznummer, frist_bis, status, uebergeben_am)
		VALUES ($1, 'land', 2026, 1, 'RK-REF-1', CURRENT_DATE + 28, 'uebergeben', NOW()) RETURNING id`,
		schuelerID).Scan(&bescheidID); err != nil {
		t.Fatalf("Bescheid anlegen: %v", err)
	}
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	handler := srv.ExemplarStatusAendern(repository.NewKatalogAbfragen(pool), repository.NewBescheidAbfragen(pool))

	faelle := []struct {
		barcode   string
		bescheid  *string
		storniert int
		hinweis   string
	}{
		{"RK-B-1", nil, 1, ""},
		{"RK-B-2", &bescheidID, 0, "RK-REF-1"},
	}
	for _, f := range faelle {
		exemplarID := testdaten.LegeExemplarAn(t, pool, titelID, f.barcode, false, "")
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'VERLUST' WHERE id = $1`, exemplarID); err != nil {
			t.Fatalf("%s aussondern: %v", f.barcode, err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag, art, bescheid_id)
			VALUES ($1, $2, 'Forderung im Test', 12.50, 'nicht_zurueckgegeben', $3)`, exemplarID, schuelerID, f.bescheid); err != nil {
			t.Fatalf("Forderung zu %s anlegen: %v", f.barcode, err)
		}

		req := httptest.NewRequest(http.MethodPut, "/api/buecher/exemplare/"+exemplarID+"/status",
			strings.NewReader(`{"ist_ausleihbar":true,"ist_ausgesondert":false,"zustand_notiz":""}`))
		req.SetPathValue("id", exemplarID)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, tuertest.AlsKonto(req, admin))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: Status %d, erwartet 200: %s", f.barcode, rec.Code, rec.Body.String())
		}
		var antwort map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
			t.Fatalf("%s: Antwort nicht lesbar: %v", f.barcode, err)
		}
		if antwort["stornierte_forderungen"] != float64(f.storniert) || antwort["stornierter_betrag"] != 12.5*float64(f.storniert) {
			t.Errorf("%s: storniert %v über %v, erwartet %d", f.barcode, antwort["stornierte_forderungen"], antwort["stornierter_betrag"], f.storniert)
		}
		hinweis, da := antwort["hinweis"].(string)
		if da != (f.hinweis != "") || !strings.Contains(hinweis, f.hinweis) {
			t.Errorf("%s: Hinweis %q (vorhanden: %v), erwartet einen mit %q", f.barcode, hinweis, da, f.hinweis)
		}
	}
}
