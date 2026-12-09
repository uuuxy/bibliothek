package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/sse"
	"bibliothek/internal/tuertest"
)

// Die Türen, die aus „Medienkatalog bearbeiten“, „Ausleihen verlängern“, „Bestellungen
// verwalten“ und „Leser endgültig löschen“ herausgelöst sind, öffnet nur ihr eigenes Recht: Mit dem alten allein antworten sie 403
// wegen des Rechts, mit dem neuen nicht. Die Anfragen tragen einen leeren Rumpf; mit dem Recht
// scheitern die schreibenden an der Prüfung des Inhalts (400) oder an der unbekannten Kennung
// (404), geschrieben wird nichts.
func TestAbgetrennteRechte_VerlangenIhrRecht(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	t.Setenv("RATE_LIMIT", "100000")
	vorgabe := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE role = 'MITARBEITER'`); err != nil {
			t.Fatalf("Rechte leeren: %v", err)
		}
		if err := (&db.Verbindung{Pool: pool}).SchreibeRechteVorgabe(ctx); err != nil {
			t.Fatalf("SchreibeRechteVorgabe: %v", err)
		}
	}
	t.Cleanup(vorgabe)

	anmeldung, err := auth.NewAnmeldung("abgetrennte-rechte-testgeheimnis-mit-32-bytes!", pool, time.Hour)
	if err != nil {
		t.Fatalf("NewAnmeldung: %v", err)
	}
	raeumeKonto := func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM benutzer WHERE email = 'abgetrennte-rechte@example.org'`)
	}
	raeumeKonto()
	t.Cleanup(raeumeKonto)
	var kontoID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Paula', 'Plan', 'abgetrennte-rechte@example.org', 'mitarbeiter', true)
		RETURNING id`).Scan(&kontoID); err != nil {
		t.Fatalf("Mitarbeiter anlegen: %v", err)
	}
	token, err := anmeldung.ErzeugeToken(kontoID, auth.RolleMitarbeiter, "")
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	srv := NewServer(&db.Verbindung{Pool: pool}, anmeldung, sse.NewBroker(), ServerKonfig{})
	router := srv.Routes()
	rufe := func(methode, pfad string) *httptest.ResponseRecorder {
		req := tuertest.MitCSRF(httptest.NewRequest(methode, pfad, strings.NewReader("{}")))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	const keineKennung = "00000000-0000-0000-0000-000000000000"
	faelle := []struct {
		methode, pfad, alt, neu string
		mitNeu                  int
	}{
		{http.MethodGet, "/api/lmf-plan/rueckgabe", "edit_books", "edit_lmf_plan", http.StatusOK},
		{http.MethodPut, "/api/lmf-plan/rueckgabe", "edit_books", "edit_lmf_plan", http.StatusBadRequest},
		{http.MethodPost, "/api/ausleihen/global-extend-lmf", "extend_loans", "edit_lmf_plan", http.StatusBadRequest},
		{http.MethodGet, "/api/schlagworte/pflege", "edit_books", "edit_systematik", http.StatusOK},
		{http.MethodPut, "/api/signaturen", "edit_books", "edit_systematik", http.StatusBadRequest},
		{http.MethodPost, "/api/systematics", "edit_books", "edit_systematik", http.StatusBadRequest},
		{http.MethodGet, "/api/admin/books/export", "edit_books", "import_export_books", http.StatusOK},
		{http.MethodPost, "/api/books/import", "edit_books", "import_export_books", http.StatusBadRequest},
		{http.MethodPut, "/api/reservierungen/klassensatz/" + keineKennung + "/erledigen", "create_orders", "handle_requests", http.StatusNotFound},
		{http.MethodPut, "/api/anliegen/" + keineKennung + "/erledigen", "create_orders", "handle_requests", http.StatusNotFound},
		{http.MethodPost, "/api/students/promote", "manage_students_admin", "promote_students", http.StatusBadRequest},
		{http.MethodGet, "/api/schueler/" + keineKennung + "/dsgvo-auskunft", "manage_students_admin", "disclose_student_data", http.StatusNotFound},
		{http.MethodGet, "/api/schueler/" + keineKennung + "/dsgvo-auskunft/pdf", "manage_students_admin", "disclose_student_data", http.StatusNotFound},
	}
	for _, f := range faelle {
		tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, f.alt)
		if rec := rufe(f.methode, f.pfad); rec.Code != http.StatusForbidden ||
			!strings.Contains(rec.Body.String(), "Keine Berechtigung für diese Aktion") {
			t.Errorf("nur %s: %s %s = %d %s, erwartet 403 wegen des Rechts",
				f.alt, f.methode, f.pfad, rec.Code, rec.Body.String())
		}
		tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, f.neu)
		if rec := rufe(f.methode, f.pfad); rec.Code != f.mitNeu {
			t.Errorf("mit %s: %s %s = %d %s, erwartet %d",
				f.neu, f.methode, f.pfad, rec.Code, rec.Body.String(), f.mitNeu)
		}
	}
}
