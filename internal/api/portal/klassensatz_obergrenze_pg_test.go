package portal

import (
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

// Ein Titel, von dem nichts im Regal steht und etwas bestellt ist, trägt im Portal „N bestellt“
// und den Knopf zum Reservieren. Die Tür nimmt die Reservierung bis zur bestellten Zahl an und
// lehnt erst darüber ab.
func TestKlassensatzReservierungAnlegen_BestellteZaehlenMit(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	lehrkraft := testdaten.LegeKollegiumskontoAn(t, pool, "obergrenze@test.invalid")

	titelID := testdaten.LegeTitelAn(t, pool, "Tschick")
	for i := 0; i < 2; i++ {
		testdaten.LegeExemplarImZulaufAn(t, pool, titelID, fmt.Sprintf("BC-OG-Z%d", i))
	}

	reserviere(t, srv, lehrkraft, titelID, "8a", 2)

	body := fmt.Sprintf(`{"titel_id":%q,"klasse":"8b","anzahl":3}`, titelID)
	req := httptest.NewRequest(http.MethodPost, "/api/reservierungen/klassensatz", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.KlassensatzReservierungAnlegen()(rec, sitzungVon(req, lehrkraft))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("drei von zwei bestellten: HTTP %d, erwartet 400: %s", rec.Code, rec.Body.String())
	}
	if soll := "Nur 2 Exemplare im Bestand oder bestellt"; !strings.Contains(rec.Body.String(), soll) {
		t.Errorf("Meldung = %s, erwartet %q", rec.Body.String(), soll)
	}
}
