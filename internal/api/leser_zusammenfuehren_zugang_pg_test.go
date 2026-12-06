package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/sse"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Wer zwei Kollegen zusammenführt, hält dieselbe Kontoregel wie beim Löschen: Ein Konto an einer
// der beiden Zeilen wandert oder bekommt einen anderen Namen. Das verlangt manage_users, beim
// Konto eines Administrators einen Administrator (internal/api/benutzer/admin_schutz.go).
// Gegenprobe: Ohne Zugang genügt merge_students weiter.
func TestLeserZusammenfuehren_ZugangVerlangtKontenrecht(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	t.Setenv("RATE_LIMIT", "100000")
	ctx := context.Background()

	_, adminSitzung, anmeldung := tuertest.AdminSitzung(t, pool, "ada@zusammen-zugang.example", "Ada", "Admin")
	t.Chdir(t.TempDir())
	srv := NewServer(&db.Verbindung{Pool: pool}, anmeldung, sse.NewBroker(), ServerKonfig{})
	router := srv.Routes()

	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(),
			`DELETE FROM role_permissions WHERE role IN ('MITARBEITER', 'LEITUNG')`); err != nil {
			t.Errorf("Rechte zurücksetzen: %v", err)
			return
		}
		if err := (&db.Verbindung{Pool: pool}).SchreibeRechteVorgabe(context.Background()); err != nil {
			t.Errorf("SchreibeRechteVorgabe() = %v", err)
		}
	})
	tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, "merge_students")
	if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE role = 'LEITUNG'`); err != nil {
		t.Fatalf("Rechte der Leitung leeren: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO role_permissions (role, permission, allowed)
		VALUES ('LEITUNG', 'merge_students', true), ('LEITUNG', 'manage_users', true)`); err != nil {
		t.Fatalf("Rechte der Leitung setzen: %v", err)
	}
	srv.Rechte.Leere()

	sitzungFuer := func(email string, rolle auth.Rolle) string {
		kontoID := testdaten.LegeKontoAn(t, pool, "Bedien", "Person", email, strings.ToLower(string(rolle)), true)
		sitzung, err := anmeldung.ErzeugeToken(kontoID, rolle, "")
		if err != nil {
			t.Fatalf("ErzeugeToken(%s) = %v", email, err)
		}
		return sitzung
	}
	alsAdmin := tuertest.RouterAufruf(router, adminSitzung)
	alsMitarbeiter := tuertest.RouterAufruf(router, sitzungFuer("mia@zusammen-zugang.example", auth.RolleMitarbeiter))
	alsLeitung := tuertest.RouterAufruf(router, sitzungFuer("lea@zusammen-zugang.example", auth.RolleLeitung))

	leserMitKonto := func(email, rolle string) string {
		kontoID := testdaten.LegeKontoAn(t, pool, "Kora", "Kollegin", email, rolle, true)
		var leserID string
		if err := pool.QueryRow(ctx, `SELECT leser_id::text FROM benutzer WHERE id = $1`, kontoID).Scan(&leserID); err != nil {
			t.Fatalf("Leserzeile zu %s lesen: %v", email, err)
		}
		return leserID
	}
	ohneKonto := func(nachname string) string {
		return testdaten.LegeLeserAn(t, pool, "", "Kora", nachname, "lehrkraft")
	}
	fuehreZusammen := func(rufe func(*testing.T, string, string, string) *httptest.ResponseRecorder, ziel, quelle string) (int, string) {
		rec := rufe(t, http.MethodPost, "/api/schueler/"+ziel+"/zusammenfuehren", `{"quelle_id":"`+quelle+`"}`)
		if rec.Code == http.StatusOK {
			return rec.Code, ""
		}
		return rec.Code, tuertest.Fehlermeldung(t, rec)
	}
	besteht := func(leserID string) bool {
		var ja bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM leser WHERE id = $1)`, leserID).Scan(&ja); err != nil {
			t.Fatal(err)
		}
		return ja
	}

	quelle := leserMitKonto("kora@zusammen-zugang.example", "kollegium")
	ziel := ohneKonto("Ohnekonto")
	if code, meldung := fuehreZusammen(alsMitarbeiter, ziel, quelle); code != http.StatusForbidden || !strings.Contains(meldung, "Benutzer & Rechte verwalten") {
		t.Errorf("ohne manage_users, Quelle mit Zugang: %d %q, erwartet 403 mit dem Recht im Satz", code, meldung)
	}
	if !besteht(quelle) {
		t.Fatal("nach der Ablehnung fehlt die Quelle")
	}
	if code, meldung := fuehreZusammen(alsLeitung, ziel, quelle); code != http.StatusOK {
		t.Errorf("mit manage_users: %d %q, erwartet 200", code, meldung)
	}

	admin := leserMitKonto("adam@zusammen-zugang.example", "admin")
	if code, meldung := fuehreZusammen(alsLeitung, ohneKonto("Zweiter"), admin); code != http.StatusForbidden || !strings.Contains(meldung, "nur ein Administrator") {
		t.Errorf("Leitung, Quelle ist ein Administrator: %d %q, erwartet 403", code, meldung)
	}
	if code, meldung := fuehreZusammen(alsAdmin, ohneKonto("Dritter"), admin); code != http.StatusOK {
		t.Errorf("Administrator: %d %q, erwartet 200", code, meldung)
	}

	if code, meldung := fuehreZusammen(alsMitarbeiter, ohneKonto("Vierter"), ohneKonto("Fuenfter")); code != http.StatusOK {
		t.Errorf("ohne Zugang genügt merge_students: %d %q, erwartet 200", code, meldung)
	}
}
