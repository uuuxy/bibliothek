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

// Die Türen, die aus „Medienkatalog bearbeiten“, „Ausleihen verlängern“, „Bestellungen anzeigen“
// und „… verwalten“, „Leser endgültig löschen“, „Technik einstellen“ und „Leser bearbeiten“
// herausgelöst sind, öffnet nur ihr eigenes Recht: Mit dem alten allein antworten sie 403 wegen des
// Rechts, mit dem neuen nicht. Die Anfragen tragen einen leeren oder unlesbaren Rumpf, die Sperre einen ohne
// Grund; mit dem Recht scheitern die schreibenden an der Prüfung des Inhalts (400) oder an der
// unbekannten Kennung (404), geschrieben wird nichts.
// Die Einstellungen öffnet jedes ihrer zwei Rechte, ein Feld nur seines.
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
	rufe := func(methode, pfad, rumpf string) *httptest.ResponseRecorder {
		if rumpf == "" {
			rumpf = "{}"
		}
		req := tuertest.MitCSRF(httptest.NewRequest(methode, pfad, strings.NewReader(rumpf)))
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
		rumpf                   string
	}{
		{http.MethodGet, "/api/lmf-plan/rueckgabe", "edit_books", "edit_lmf_plan", http.StatusOK, ""},
		{http.MethodPut, "/api/lmf-plan/rueckgabe", "edit_books", "edit_lmf_plan", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/ausleihen/global-extend-lmf", "extend_loans", "edit_lmf_plan", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/schlagworte/pflege", "edit_books", "edit_systematik", http.StatusOK, ""},
		{http.MethodPut, "/api/signaturen", "edit_books", "edit_systematik", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/systematics", "edit_books", "edit_systematik", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/admin/books/export", "edit_books", "import_export_books", http.StatusOK, ""},
		{http.MethodPost, "/api/books/import", "edit_books", "import_export_books", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/reservierungen/klassensatz/" + keineKennung + "/erledigen", "create_orders", "handle_requests", http.StatusNotFound, ""},
		{http.MethodPut, "/api/anliegen/" + keineKennung + "/erledigen", "create_orders", "handle_requests", http.StatusNotFound, ""},
		{http.MethodGet, "/api/reservierungen/klassensatz", "view_orders", "handle_requests", http.StatusOK, ""},
		{http.MethodGet, "/api/reservierungen/klassensatz/anzahl", "view_orders", "handle_requests", http.StatusOK, ""},
		{http.MethodGet, "/api/anliegen/offen", "view_orders", "handle_requests", http.StatusOK, ""},
		{http.MethodGet, "/api/anliegen/anzahl", "view_orders", "handle_requests", http.StatusOK, ""},
		{http.MethodPost, "/api/students/promote", "manage_students_admin", "promote_students", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/schueler/" + keineKennung + "/dsgvo-auskunft", "manage_students_admin", "disclose_student_data", http.StatusNotFound, ""},
		{http.MethodGet, "/api/schueler/" + keineKennung + "/dsgvo-auskunft/pdf", "manage_students_admin", "disclose_student_data", http.StatusNotFound, ""},
		{http.MethodGet, "/api/klassen-mapping", "manage_settings", "assign_class_teachers", http.StatusOK, ""},
		{http.MethodPost, "/api/klassen-mapping", "manage_settings", "assign_class_teachers", http.StatusBadRequest, ""},
		{http.MethodDelete, "/api/klassen-mapping/keine-klasse", "manage_settings", "assign_class_teachers", http.StatusNotFound, ""},
		{http.MethodPut, "/api/ausweis-layout", "manage_settings", "manage_school_settings", http.StatusBadRequest, "kein JSON"},
		{http.MethodGet, "/api/einstellungen", "assign_class_teachers", "manage_school_settings", http.StatusOK, ""},
		{http.MethodPut, "/api/einstellungen", "manage_settings", "manage_school_settings", http.StatusBadRequest, `{"frist_buch_tage": 0}`},
		{http.MethodPut, "/api/einstellungen", "manage_school_settings", "manage_settings", http.StatusBadRequest, `{"sperre_minuten": -1}`},
		{http.MethodPatch, "/api/admin/students/" + keineKennung + "/lock", "edit_students", "lock_students", http.StatusBadRequest, `{"is_locked": true}`},
		{http.MethodPost, "/api/damage/report", "edit_students", "report_damage", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/buecher/exemplare/" + keineKennung + "/ersatzwert-vorschlag", "edit_students", "report_damage", http.StatusNotFound, ""},
		{http.MethodPost, "/api/bestellungen/bulk-receive", "create_orders", "receive_deliveries", http.StatusBadRequest, ""},
	}
	for _, f := range faelle {
		tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, f.alt)
		if rec := rufe(f.methode, f.pfad, f.rumpf); rec.Code != http.StatusForbidden ||
			!strings.Contains(rec.Body.String(), "Keine Berechtigung für diese Aktion") {
			t.Errorf("nur %s: %s %s = %d %s, erwartet 403 wegen des Rechts",
				f.alt, f.methode, f.pfad, rec.Code, rec.Body.String())
		}
		tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, f.neu)
		if rec := rufe(f.methode, f.pfad, f.rumpf); rec.Code != f.mitNeu {
			t.Errorf("mit %s: %s %s = %d %s, erwartet %d",
				f.neu, f.methode, f.pfad, rec.Code, rec.Body.String(), f.mitNeu)
		}
	}
	// Ein Speichern über Felder beider Rechte verlangt beide.
	for _, recht := range []string{"manage_school_settings", "manage_settings"} {
		tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, recht)
		if rec := rufe(http.MethodPut, "/api/einstellungen", `{"frist_buch_tage": 0, "sperre_minuten": -1}`); rec.Code != http.StatusForbidden {
			t.Errorf("nur %s: Felder beider Rechte = %d %s, erwartet 403", recht, rec.Code, rec.Body.String())
		}
	}
}
