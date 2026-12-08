package portal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Die Antwort auf eine Reservierung nennt, wer beim Speichern vor ihr stand.
//
// Das Portal lädt die Warteschlange beim Öffnen; reserviert eine zweite Lehrkraft denselben
// Titel fast gleichzeitig, kennt ihre Seite die erste nicht. Gezählt wird nur, wer denselben
// Titel will und noch offen ist.
func TestKlassensatzReservierungAnlegen_NenntDieVorgaenger(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	erste := testdaten.LegeKollegiumskontoAn(t, pool, "vorgaenger-1@test.invalid")
	zweite := testdaten.LegeKollegiumskontoAn(t, pool, "vorgaenger-2@test.invalid")

	titelID := testdaten.LegeTitelAn(t, pool, "Tschick")
	andererID := testdaten.LegeTitelAn(t, pool, "Andorra")
	for i := 0; i < 10; i++ {
		testdaten.LegeExemplarAn(t, pool, titelID, fmt.Sprintf("BC-VG-T%d", i), true, "")
		testdaten.LegeExemplarAn(t, pool, andererID, fmt.Sprintf("BC-VG-A%d", i), true, "")
	}
	erledigt := legeReservierungAn(t, pool, titelID, erste, "09G1")
	if _, err := pool.Exec(ctx, `UPDATE klassensatz_reservierungen SET erledigt = true WHERE id = $1`, erledigt); err != nil {
		t.Fatalf("erledigen: %v", err)
	}
	legeReservierungAn(t, pool, andererID, erste, "05B")

	if davor := reserviere(t, srv, erste, titelID, "11t4", 8); davor != "[]" {
		t.Errorf("erste Reservierung: davor = %s, erwartet []", davor)
	}
	davor := reserviere(t, srv, zweite, titelID, "10a", 5)
	var liste []struct {
		Klasse string `json:"klasse"`
		Anzahl int    `json:"anzahl"`
	}
	if err := json.Unmarshal([]byte(davor), &liste); err != nil {
		t.Fatalf("davor unlesbar: %v / %s", err, davor)
	}
	if len(liste) != 1 || liste[0].Klasse != "11t4" || liste[0].Anzahl != 8 {
		t.Errorf("zweite Reservierung: davor = %s, erwartet nur 11t4 mit 8", davor)
	}
}

// reserviere ruft die echte Tür mit der Sitzung der Lehrkraft auf und liefert das Feld davor
// der Antwort, wie es gesendet wurde.
func reserviere(t *testing.T, srv *Tueren, kontoID, titelID, klasse string, anzahl int) string {
	t.Helper()
	body := fmt.Sprintf(`{"titel_id":%q,"klasse":%q,"anzahl":%d}`, titelID, klasse, anzahl)
	req := httptest.NewRequest(http.MethodPost, "/api/reservierungen/klassensatz", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.KlassensatzReservierungAnlegen()(rec, sitzungVon(req, kontoID))
	if rec.Code != http.StatusCreated {
		t.Fatalf("Reservierung %s: HTTP %d: %s", klasse, rec.Code, rec.Body.String())
	}
	var antwort struct {
		Davor json.RawMessage `json:"davor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort unlesbar: %v / %s", err, rec.Body.String())
	}
	return string(antwort.Davor)
}
