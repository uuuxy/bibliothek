package schaden_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/sse"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// POST /api/ausleihen/{ausleihe_id}/gesucht am Router: Die Tür verlangt report_damage, meldet mit
// Notiz und lehnt ohne Notiz, mit falscher Kennung und für ein zurückgebuchtes Buch ab. Unter
// „Meldungen“ steht das Buch mit dem Namen nur für ein Konto, das auch view_students hat.
func TestAusleiheGesucht_AmRouter(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	t.Setenv("RATE_LIMIT", "100000")
	ctx := context.Background()

	verbindung := &db.Verbindung{Pool: pool}
	if err := verbindung.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatalf("SchreibeRechteVorgabe: %v", err)
	}
	anmeldung, err := auth.NewAnmeldung("ausleihe-gesucht-testgeheimnis-mind-32-bytes!", pool, time.Hour)
	if err != nil {
		t.Fatalf("NewAnmeldung: %v", err)
	}
	srv := api.NewServer(verbindung, anmeldung, sse.NewBroker(), api.ServerKonfig{})
	router := srv.Routes()
	kontoID := testdaten.LegeKontoAn(t, pool, "Gerd", "Gesucht", "gerd@ausleihe-gesucht.invalid", "mitarbeiter", true)
	token, err := anmeldung.ErzeugeToken(kontoID, auth.RolleMitarbeiter, "")
	if err != nil {
		t.Fatalf("Sitzung: %v", err)
	}
	t.Cleanup(func() {
		// Die Rechte der Rolle stehen danach wieder auf der Vorgabe.
		pgtest.RaeumeAuf(t, pool, `DELETE FROM role_permissions WHERE role = 'MITARBEITER'`)
		for _, e := range db.RechteVorgabe {
			if e.Rolle == "MITARBEITER" {
				pgtest.RaeumeAuf(t, pool, `INSERT INTO role_permissions (role, permission, allowed)
					VALUES ($1, $2, $3) ON CONFLICT (role, permission) DO NOTHING`, e.Rolle, e.Recht, e.Erlaubt)
			}
		}
	})

	leser := testdaten.LegeSchuelerAn(t, pool, "GES-T1", "Ida", "08B")
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, pool, leser, "Andorra", time.Now().AddDate(0, 0, -14))
	pfad := "/api/ausleihen/" + ausleihe + "/gesucht"
	rufe := func(methode, adresse, rumpf string) (int, string) {
		t.Helper()
		req := httptest.NewRequest(methode, adresse, nil)
		if methode == http.MethodPost {
			req = tuertest.JSONPost(adresse, rumpf)
		}
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, "view_students")
	if code, rumpf := rufe(http.MethodPost, pfad, `{"grund":"Notiz"}`); code != http.StatusForbidden {
		t.Errorf("ohne report_damage: %d %s, erwartet 403", code, rumpf)
	}
	tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, "report_damage")
	for _, fall := range []struct {
		name, adresse, rumpf string
		want                 int
	}{
		{"ohne Notiz", pfad, `{"grund":"  "}`, http.StatusBadRequest},
		{"falsche Kennung", "/api/ausleihen/keine-kennung/gesucht", `{"grund":"Notiz"}`, http.StatusBadRequest},
		{"unbekannte Ausleihe", "/api/ausleihen/00000000-0000-0000-0000-000000000000/gesucht", `{"grund":"Notiz"}`, http.StatusConflict},
	} {
		if code, rumpf := rufe(http.MethodPost, fall.adresse, fall.rumpf); code != fall.want {
			t.Errorf("%s: %d %s, erwartet %d", fall.name, code, rumpf, fall.want)
		}
	}
	if code, rumpf := rufe(http.MethodPost, pfad, `{"grund":"Sagt, am 10.12. in den Rückgabekasten gelegt"}`); code != http.StatusOK {
		t.Fatalf("melden: %d %s, erwartet 200", code, rumpf)
	}

	tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, "handle_reports")
	if code, rumpf := rufe(http.MethodGet, "/api/anliegen/offen", ""); code != http.StatusOK || strings.Contains(rumpf, "Ida") {
		t.Errorf("Meldungen ohne view_students: %d %s, erwartet 200 ohne das gesuchte Buch", code, rumpf)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO role_permissions (role, permission, allowed) VALUES ('MITARBEITER', 'view_students', true)`); err != nil {
		t.Fatal(err)
	}
	srv.Rechte.Leere()
	code, rumpf := rufe(http.MethodGet, "/api/anliegen/offen", "")
	for _, teil := range []string{`"art":"gesucht"`, `"leser_name":"Ida Test"`, `"klasse":"08B"`, `"kommentar":"Sagt, am 10.12. in den Rückgabekasten gelegt"`} {
		if code != http.StatusOK || !strings.Contains(rumpf, teil) {
			t.Errorf("Meldungen mit view_students: %d %s, erwartet %s", code, rumpf, teil)
		}
	}
	if code, rumpf := rufe(http.MethodGet, "/api/anliegen/anzahl", ""); code != http.StatusOK || !strings.Contains(rumpf, `"anzahl":1`) {
		t.Errorf("Zahl der Meldungen mit view_students: %d %s, erwartet 1", code, rumpf)
	}

	tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, "report_damage")
	if _, err := pool.Exec(ctx, `UPDATE ausleihen SET rueckgabe_am = now() WHERE id = $1`, ausleihe); err != nil {
		t.Fatal(err)
	}
	if code, rumpf := rufe(http.MethodPost, pfad, `{"grund":"Notiz"}`); code != http.StatusConflict || !strings.Contains(rumpf, "inzwischen zurückgegeben") {
		t.Errorf("zurückgebucht: %d %s, erwartet 409 mit Hinweis", code, rumpf)
	}
}
