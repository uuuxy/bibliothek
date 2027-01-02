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

// Eine Tür, die aus einem breiteren Recht herausgelöst ist, öffnet nur ihr eigenes: Mit dem alten
// allein antwortet sie 403 wegen des Rechts, mit dem neuen nicht. Die Anfragen tragen einen leeren
// oder unlesbaren Rumpf, die Sperre einen ohne Grund; mit dem Recht scheitern die schreibenden an der
// Prüfung des Inhalts (400) oder an der unbekannten Kennung (404), geschrieben wird nichts.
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
		{http.MethodGet, "/api/schlagworte/pflege", "edit_systematik", "edit_keywords", http.StatusOK, ""},
		{http.MethodPut, "/api/signaturen", "edit_books", "edit_systematik", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/systematics", "edit_books", "edit_systematik", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/admin/books/export", "import_export_books", "export_books", http.StatusOK, ""},
		{http.MethodPost, "/api/books/import", "edit_books", "import_export_books", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/reservierungen/klassensatz/" + keineKennung + "/erledigen", "create_orders", "handle_requests", http.StatusNotFound, ""},
		{http.MethodPut, "/api/anliegen/" + keineKennung + "/erledigen", "handle_requests", "handle_reports", http.StatusNotFound, ""},
		{http.MethodGet, "/api/reservierungen/klassensatz", "view_orders", "handle_requests", http.StatusOK, ""},
		{http.MethodGet, "/api/reservierungen/klassensatz/anzahl", "view_orders", "handle_requests", http.StatusOK, ""},
		{http.MethodGet, "/api/anliegen/offen", "handle_requests", "handle_reports", http.StatusOK, ""},
		{http.MethodGet, "/api/anliegen/anzahl", "handle_requests", "handle_reports", http.StatusOK, ""},
		{http.MethodPost, "/api/students/promote", "manage_students_admin", "promote_students", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/schueler/" + keineKennung + "/dsgvo-auskunft", "manage_students_admin", "disclose_student_data", http.StatusNotFound, ""},
		{http.MethodGet, "/api/schueler/" + keineKennung + "/dsgvo-auskunft/pdf", "manage_students_admin", "disclose_student_data", http.StatusNotFound, ""},
		{http.MethodGet, "/api/klassen-mapping", "manage_settings", "assign_class_teachers", http.StatusOK, ""},
		{http.MethodPost, "/api/klassen-mapping", "manage_settings", "assign_class_teachers", http.StatusBadRequest, ""},
		{http.MethodDelete, "/api/klassen-mapping/keine-klasse", "manage_settings", "assign_class_teachers", http.StatusNotFound, ""},
		{http.MethodPut, "/api/ausweis-layout", "manage_school_settings", "edit_card_layout", http.StatusBadRequest, "kein JSON"},
		{http.MethodGet, "/api/einstellungen", "assign_class_teachers", "manage_school_settings", http.StatusOK, ""},
		{http.MethodPut, "/api/einstellungen", "manage_settings", "manage_school_settings", http.StatusBadRequest, `{"frist_buch_tage": 0}`},
		{http.MethodPut, "/api/einstellungen", "manage_school_settings", "manage_settings", http.StatusBadRequest, `{"sperre_minuten": -1}`},
		{http.MethodPatch, "/api/admin/students/" + keineKennung + "/lock", "edit_students", "lock_students", http.StatusBadRequest, `{"is_locked": true}`},
		{http.MethodPost, "/api/damage/report", "edit_students", "report_damage", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/buecher/exemplare/" + keineKennung + "/ersatzwert-vorschlag", "edit_students", "report_damage", http.StatusNotFound, ""},
		{http.MethodPost, "/api/bestellungen/bulk-receive", "create_orders", "receive_deliveries", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/mahnwesen", "view_students", "view_dunning", http.StatusOK, ""},
		{http.MethodGet, "/api/bescheide", "view_students", "view_dunning", http.StatusOK, ""},
		{http.MethodGet, "/api/bescheide/ausstehend", "view_students", "view_dunning", http.StatusOK, ""},
		{http.MethodGet, "/api/schueler/" + keineKennung + "/bescheid-vorschlag", "manage_claims", "issue_notices", http.StatusNotFound, ""},
		{http.MethodPost, "/api/schueler/" + keineKennung + "/bescheide", "manage_claims", "issue_notices", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/bescheide/" + keineKennung + "/uebergeben", "manage_claims", "issue_notices", http.StatusConflict, ""},
		{http.MethodGet, "/api/bestand/zugangsbuch", "view_books", "view_stock_books", http.StatusOK, ""},
		{http.MethodGet, "/api/bestand/zugangsbuch/pdf", "view_books", "view_stock_books", http.StatusOK, ""},
		{http.MethodGet, "/api/bestand/abgangsbuch", "view_books", "view_stock_books", http.StatusOK, ""},
		{http.MethodGet, "/api/bestand/abgangsbuch/pdf", "view_books", "view_stock_books", http.StatusOK, ""},
		{http.MethodGet, "/api/bestand/schulbuecher", "view_books", "view_stock_books", http.StatusOK, ""},
		{http.MethodGet, "/api/bestand/schulbuecher/pdf", "view_books", "view_stock_books", http.StatusOK, ""},
		{http.MethodGet, "/api/exemplare/etiketten-offen", "edit_books", "edit_copies", http.StatusOK, ""},
		{http.MethodGet, "/api/exemplare/etiketten-offen/anzahl", "edit_books", "edit_copies", http.StatusOK, ""},
		{http.MethodPost, "/api/exemplare/etiketten-gedruckt", "edit_books", "edit_copies", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/exemplare/etiketten-zuruecksetzen", "edit_books", "edit_copies", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/exemplare/eigentum", "edit_books", "edit_copies", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/exemplare/standort", "edit_books", "edit_copies", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/exemplare/signatur", "edit_books", "edit_copies", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/buecher/exemplare/" + keineKennung + "/barcode", "edit_books", "edit_copies", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/buecher/exemplare/" + keineKennung + "/status", "edit_books", "edit_copies", http.StatusNotFound, ""},
		{http.MethodGet, "/api/barcode/next", "edit_books", "edit_copies", http.StatusOK, ""},
		{http.MethodGet, "/api/admin/class-books", "edit_books", "edit_class_sets", http.StatusOK, ""},
		{http.MethodPost, "/api/admin/class-books", "edit_books", "edit_class_sets", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/admin/class-books/add", "edit_books", "edit_class_sets", http.StatusBadRequest, ""},
		{http.MethodDelete, "/api/admin/class-books", "edit_books", "edit_class_sets", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/geraete", "edit_books", "manage_devices", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/geraete/" + keineKennung, "edit_books", "manage_devices", http.StatusNotFound, ""},
		{http.MethodDelete, "/api/buecher/exemplare/" + keineKennung, "delete_books", "delete_copies", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/buecher/titel/" + keineKennung + "/zusammenfuehren", "delete_books", "merge_books", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/buecher/titel/" + keineKennung + "/zusammenfuehren", "delete_books", "merge_books", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/buecher/exemplare/verlust-endgueltig-loeschen", "manage_inventory", "delete_losses", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/schlagworte/" + keineKennung + "/wort", "edit_systematik", "edit_keywords", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/schlagworte/" + keineKennung + "/filter", "edit_systematik", "edit_keywords", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/schlagworte/" + keineKennung + "/zusammenfuehren", "edit_systematik", "edit_keywords", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/schlagworte/verweise", "edit_systematik", "edit_keywords", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/schlagworte/loeschen", "edit_systematik", "edit_keywords", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/lieferanten", "create_orders", "manage_suppliers", http.StatusBadRequest, ""},
		{http.MethodPut, "/api/lieferanten/" + keineKennung, "create_orders", "manage_suppliers", http.StatusNotFound, ""},
		{http.MethodDelete, "/api/lieferanten/" + keineKennung, "create_orders", "manage_suppliers", http.StatusNotFound, ""},
		{http.MethodGet, "/api/mail-templates", "manage_settings", "edit_mail_templates", http.StatusOK, ""},
		{http.MethodPut, "/api/mail-templates/" + keineKennung, "manage_settings", "edit_mail_templates", http.StatusNotFound, ""},
		{http.MethodGet, "/api/admin/system/backup-status", "manage_settings", "view_system_status", http.StatusOK, ""},
		{http.MethodGet, "/api/admin/system/betriebsbereitschaft", "manage_settings", "view_system_status", http.StatusOK, ""},
		{http.MethodPut, "/api/admin/system/betriebsbereitschaft/ignoriert", "view_system_status", "manage_settings", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/admin/system/fehler-im-log", "manage_settings", "view_system_status", http.StatusOK, ""},
		{http.MethodGet, "/api/import/altsoftware-paket", "manage_settings", "import_altsoftware", http.StatusOK, ""},
		{http.MethodPost, "/api/import/altsoftware-paket", "manage_settings", "import_altsoftware", http.StatusBadRequest, ""},
		{http.MethodGet, "/api/import/altsoftware-paket/protokoll", "manage_settings", "import_altsoftware", http.StatusNotFound, ""},
		{http.MethodGet, "/api/admin/auditlog", "manage_users", "view_admin_log", http.StatusOK, ""},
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
	// Die Vorschläge zum Standort liest die Buchakte mit edit_copies und die Titelmaske mit edit_books.
	for recht, erwartet := range map[string]int{
		"edit_copies": http.StatusOK, "edit_books": http.StatusOK, "view_books": http.StatusForbidden,
	} {
		tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, recht)
		if rec := rufe(http.MethodGet, "/api/exemplare/standorte", ""); rec.Code != erwartet {
			t.Errorf("mit %s: GET /api/exemplare/standorte = %d %s, erwartet %d", recht, rec.Code, rec.Body.String(), erwartet)
		}
	}
	// Die Liste „Für Schüler zurücklegen“ druckt, wer sie sieht. Der leere Rumpf scheitert erst hinter dem Recht.
	for recht, erwartet := range map[string]int{
		"manage_vormerkungen": http.StatusBadRequest, "perform_actions": http.StatusForbidden,
	} {
		tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, recht)
		if rec := rufe(http.MethodPost, "/api/print/liste", ""); rec.Code != erwartet {
			t.Errorf("mit %s: POST /api/print/liste = %d %s, erwartet %d", recht, rec.Code, rec.Body.String(), erwartet)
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
