package leser

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Nach der Übernahme ändern sich Klassen, Namen und die Vormerkungen der Abgänger: Jede offene Akte lädt
// neu, auf genau eine Meldung ohne Leser. Die Vorschau schreibt nichts und bleibt still.
func TestLUSD_UebernahmeMeldetAllenEinmal(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}
	adminID := testdaten.LegeKontoAn(t, pool, "Ada", "Admin", "ada@rundruf.invalid", "admin", true)
	admin := &auth.Claims{KontoID: adminID, Rolle: auth.RolleAdmin}
	inhalt := "Nachname;Vorname;Klasse;Geburtsdatum\r\nMüller;Jürgen;5a;1.2.2012\r\n"

	for _, f := range []struct {
		name, pfad string
		meldungen  int
	}{
		{"Vorschau", "/api/lusd/preview", 0},
		{"Übernahme", "/api/lusd/import", 1},
	} {
		var rec *httptest.ResponseRecorder
		rundrufe := rundrufeNach(func() { rec = sendeLUSDDatei(t, s, admin, f.pfad, inhalt) })
		if rec.Code != http.StatusOK {
			t.Fatalf("%s = %d: %s", f.name, rec.Code, rec.Body.String())
		}
		if len(rundrufe) != f.meldungen || (f.meldungen == 1 &&
			(!strings.Contains(rundrufe[0], `"event":"aenderung"`) || strings.Contains(rundrufe[0], "student_id"))) {
			t.Errorf("%s: Rundrufe %q, erwartet %d Meldung ohne Leser", f.name, rundrufe, f.meldungen)
		}
	}
}
