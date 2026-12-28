package portal_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/routertest"
	"bibliothek/internal/testdaten"
)

// Katalog und Monitor haben keine Anmeldung und tragen trotzdem den Namen der Schule.
func TestSchule_NenntNameUndAnschriftOhneAnmeldung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.SetzeBescheidAngaben(t, pool)
	_, _, router := routertest.MitSitzung(t, pool, "schule@schule.example", "Test", "Admin")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/public/schule", nil))

	const want = `{"name":"Testschule","strasse":"Schulweg 1","plz":"12345","ort":"Musterstadt","schuelerkonto":false}` + "\n"
	if got := rec.Body.String(); rec.Code != http.StatusOK || got != want {
		t.Errorf("GET /api/public/schule = %d %s, erwartet 200 %s", rec.Code, got, want)
	}
}
