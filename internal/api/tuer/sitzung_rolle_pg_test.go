package tuer_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Die Live-Leitung fragt vor jedem Lebenszeichen, ob die Anmeldung noch gilt, und danach, ob das Konto
// die Kennung des Lesers sehen darf. Beides gilt der Rolle von jetzt: Wer herabgestuft ist, läse sonst bis
// zum Abmelden mit, wer hochgestuft ist, dessen Akten blieben bis zum nächsten Aufbau stehen.
func TestIstSitzungGueltig_RolleVonJetzt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	anmeldung, err := auth.NewAnmeldung("sitzung-rolle-testgeheimnis-32-zeichen", pool, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	basis := &tuer.Basis{Auth: anmeldung, DB: &db.Verbindung{Pool: pool}}
	for _, recht := range []string{"perform_actions", "view_students"} {
		basis.Rechte.MerkeFuerTest(string(auth.RolleMitarbeiter), recht, true)
		basis.Rechte.MerkeFuerTest(string(auth.RolleKollegium), recht, false)
	}

	for _, f := range []struct {
		name, vorher, nachher     string
		siehtVorher, siehtNachher bool
	}{
		{"herabgestuft", "mitarbeiter", "kollegium", true, false},
		{"Admin herabgestuft", "admin", "kollegium", true, false},
		{"hochgestuft", "kollegium", "mitarbeiter", false, true},
	} {
		t.Run(f.name, func(t *testing.T) {
			konto := testdaten.LegeKontoAn(t, pool, "Rolle", "Wechsel", "rolle-"+f.vorher+"-"+f.nachher+"@example.org", f.vorher, true)
			sitzung, err := anmeldung.ErzeugeToken(konto, auth.Rolle(f.vorher), "")
			if err != nil {
				t.Fatal(err)
			}
			// Die Anfrage, wie sie der offene Strom trägt: mit den Angaben der Anmeldung vom Aufbau.
			var strom *http.Request
			req := httptest.NewRequest(http.MethodGet, "/events", nil)
			req.AddCookie(&http.Cookie{Name: "session_token", Value: sitzung})
			rec := httptest.NewRecorder()
			basis.VerlangeAnmeldung()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { strom = r })).ServeHTTP(rec, req)
			if strom == nil {
				t.Fatalf("Anmeldung: Status %d: %s", rec.Code, rec.Body.String())
			}
			if got := basis.SiehtLeserKennung(strom); got != f.siehtVorher {
				t.Fatalf("vorher: Kennung des Lesers = %v, erwartet %v", got, f.siehtVorher)
			}

			if _, err := pool.Exec(t.Context(), `UPDATE benutzer SET rolle = $2 WHERE id = $1`, konto, f.nachher); err != nil {
				t.Fatal(err)
			}
			// Ein Aussetzer der Datenbank sagt über die Anmeldung nichts, auch nicht über die Rolle.
			abgebrochen, abbrechen := context.WithCancel(strom.Context())
			abbrechen()
			if !basis.IstSitzungGueltig(strom.WithContext(abgebrochen)) {
				t.Error("nach einem Aussetzer gilt die Anmeldung nicht mehr, erwartet weiter gültig")
			}
			if got := basis.SiehtLeserKennung(strom); got != f.siehtVorher {
				t.Errorf("nach dem Aussetzer: Kennung des Lesers = %v, erwartet %v", got, f.siehtVorher)
			}

			if !basis.IstSitzungGueltig(strom) {
				t.Error("die Anmeldung gilt nicht mehr, erwartet weiter gültig: Nur die Rolle hat gewechselt")
			}
			if got := basis.SiehtLeserKennung(strom); got != f.siehtNachher {
				t.Errorf("nach dem Wechsel der Rolle: Kennung des Lesers = %v, erwartet %v", got, f.siehtNachher)
			}
		})
	}
}
