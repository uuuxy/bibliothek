package portal_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/routertest"
	"bibliothek/internal/testdaten"
)

// Katalog und Monitor haben keine Anmeldung und tragen trotzdem den Namen der Schule. Die
// Schüleransicht gibt es nur auf einem Server zum Vorführen.
func TestSchule_NenntNameUndAnschriftOhneAnmeldung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.SetzeBescheidAngaben(t, pool)
	_, _, router := routertest.MitSitzung(t, pool, "schule@schule.example", "Test", "Admin")

	for _, tt := range []struct{ ansicht, want string }{
		{"", `{"name":"Testschule","strasse":"Schulweg 1","plz":"12345","ort":"Musterstadt","schuelerkonto":false,"schueleransicht":false}` + "\n"},
		{"true", `{"name":"Testschule","strasse":"Schulweg 1","plz":"12345","ort":"Musterstadt","schuelerkonto":false,"schueleransicht":true}` + "\n"},
	} {
		t.Setenv("SCHUELERANSICHT", tt.ansicht)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/public/schule", nil))
		if got := rec.Body.String(); rec.Code != http.StatusOK || got != tt.want {
			t.Errorf("SCHUELERANSICHT=%q: GET /api/public/schule = %d %s, erwartet 200 %s", tt.ansicht, rec.Code, got, tt.want)
		}
	}
}
