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

// Den LMF-Plan öffnet und speichert nur, wer „LMF-Plan bearbeiten“ hat; „Medienkatalog bearbeiten“
// allein reicht nicht mehr. Die Speicher-Probe schickt einen leeren Plan: Mit dem Recht scheitert
// sie an der Prüfung des Inhalts (400), ohne an der des Rechts (403), geschrieben wird nichts.
func TestLMFPlan_VerlangtEigenesRecht(t *testing.T) {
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

	anmeldung, err := auth.NewAnmeldung("lmf-plan-recht-testgeheimnis-mit-32-bytes!", pool, time.Hour)
	if err != nil {
		t.Fatalf("NewAnmeldung: %v", err)
	}
	raeumeKonto := func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM benutzer WHERE email = 'lmf-plan-recht@example.org'`)
	}
	raeumeKonto()
	t.Cleanup(raeumeKonto)
	var kontoID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Paula', 'Plan', 'lmf-plan-recht@example.org', 'mitarbeiter', true)
		RETURNING id`).Scan(&kontoID); err != nil {
		t.Fatalf("Mitarbeiter anlegen: %v", err)
	}
	token, err := anmeldung.ErzeugeToken(kontoID, auth.RolleMitarbeiter, "")
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	srv := NewServer(&db.Verbindung{Pool: pool}, anmeldung, sse.NewBroker(), ServerKonfig{})
	router := srv.Routes()
	rufe := func(methode string) *httptest.ResponseRecorder {
		req := tuertest.MitCSRF(httptest.NewRequest(methode, "/api/lmf-plan/rueckgabe", strings.NewReader("{}")))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	abgewiesen := func(rec *httptest.ResponseRecorder) bool {
		return rec.Code == http.StatusForbidden && strings.Contains(rec.Body.String(), "Keine Berechtigung für diese Aktion")
	}

	tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, "edit_books")
	for _, methode := range []string{http.MethodGet, http.MethodPut} {
		if rec := rufe(methode); !abgewiesen(rec) {
			t.Errorf("nur edit_books: %s /api/lmf-plan/rueckgabe = %d %s, erwartet 403 wegen des Rechts",
				methode, rec.Code, rec.Body.String())
		}
	}

	tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, "edit_lmf_plan")
	if rec := rufe(http.MethodGet); rec.Code != http.StatusOK {
		t.Errorf("mit edit_lmf_plan: GET = %d %s, erwartet 200", rec.Code, rec.Body.String())
	}
	if rec := rufe(http.MethodPut); rec.Code != http.StatusBadRequest {
		t.Errorf("mit edit_lmf_plan: PUT mit leerem Plan = %d %s, erwartet 400 aus der Prüfung des Inhalts",
			rec.Code, rec.Body.String())
	}
}
