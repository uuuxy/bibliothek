package theke

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/auth"
	"bibliothek/internal/repository"

	"github.com/google/uuid"
)

// Der Freitext einer Sperre (schueler.block_reason) erreicht auch über die Nachbuch-Tür nur, wer
// view_students hat — wie an der Online-Theke (ohneSperrgrund) und bei der Verlängerung. Die
// Tür selbst steht hinter perform_actions, das auch ein Helfer hat. Der Helfer erfährt, dass
// gesperrt ist, nicht warum. Die Meldung trägt den Freitext nicht: Sie überlebt die Löschung der
// Person, und wer view_students hat, liest ihn in deren Akte.
func TestNachbuchen_SperrgrundNurMitRechtSchuelerdateiAnzeigen(t *testing.T) {
	w := baueNachbuchWelt(t)
	// Der Helfer darf an die Tür (perform_actions), aber keine Schülerdaten ansehen.
	helferOhneRechte(w.srv.Basis).Rechte.MerkeFuerTest("helfer", "perform_actions", true)
	ctx := context.Background()
	const grund = "Eltern zahlen Schadensrechnung nicht - Fall Jugendamt"
	if _, err := w.pool.Exec(ctx, `UPDATE schueler SET ist_gesperrt = false, is_manually_blocked = true, block_reason = $2 WHERE id = $1`, w.carla, grund); err != nil {
		t.Fatalf("Sperre von Hand setzen: %v", err)
	}

	nachbuchenAls := func(rolle auth.Rolle, schluessel string) nachbuchErgebnis {
		t.Helper()
		body, err := json.Marshal(map[string]any{"gesendet_am": time.Now(), "eintraege": []map[string]any{
			w.eintrag(schluessel, "ausleihe", &w.carla, time.Now().Add(-time.Minute)),
		}})
		if err != nil {
			t.Fatalf("Rumpf: %v", err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/action/nachbuchen", strings.NewReader(string(body)))
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, &auth.Claims{Rolle: rolle, KontoID: w.bearbeiter}))
		rec := httptest.NewRecorder()
		w.srv.WarteschlangeNachbuchen(w.nachbuch)(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("Nachbuchen als %s: Status %d, %s", rolle, rec.Code, rec.Body.String())
		}
		var resp nachbuchAntwort
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Ergebnisse) != 1 {
			t.Fatalf("Antwort als %s: %v, %s", rolle, err, rec.Body.String())
		}
		return resp.Ergebnisse[0]
	}

	schluesselHelfer := uuid.NewString()
	helfer := nachbuchenAls(auth.Rolle("helfer"), schluesselHelfer)
	if helfer.Ergebnis != repository.NachbuchNichtGebucht || !strings.Contains(helfer.Grund, "gesperrt") {
		t.Fatalf("Helfer: %+v — erwartet nicht_gebucht mit dem Hinweis auf die Sperre", helfer)
	}
	if strings.Contains(helfer.Grund, grund) {
		t.Errorf("der Grund der Sperre erreicht einen Aufrufer ohne view_students: %q", helfer.Grund)
	}
	// Eine wiederholte Portion bekommt die abgelegte Antwort — auch sie ohne den Freitext.
	if nochmal := nachbuchenAls(auth.Rolle("helfer"), schluesselHelfer); strings.Contains(nochmal.Grund, grund) || nochmal.Grund != helfer.Grund {
		t.Errorf("wiederholte Portion: Grund %q, erwartet dieselbe gekürzte Antwort %q", nochmal.Grund, helfer.Grund)
	}

	admin := nachbuchenAls(auth.RolleAdmin, uuid.NewString())
	if admin.Ergebnis != repository.NachbuchNichtGebucht || !strings.Contains(admin.Grund, grund) {
		t.Errorf("Admin: %+v — wer view_students hat, liest den Grund", admin)
	}

	var meldungen, ohneFreitext int
	if err := w.pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE grund = 'Die Ausleihe ist gesperrt: Manuelle Sperre')
		FROM nachbuch_meldungen WHERE barcode = $1 AND ergebnis = 'nicht_gebucht'`,
		w.code).Scan(&meldungen, &ohneFreitext); err != nil {
		t.Fatalf("Meldungen lesen: %v", err)
	}
	if meldungen != 2 || ohneFreitext != 2 {
		t.Errorf("%d Meldungen, %d davon mit der Sperre ohne Freitext; erwartet 2 und 2", meldungen, ohneFreitext)
	}
}

// Die Warteschlange der Theke gehört dem Rechner, nicht der angemeldeten Person. Kommt die
// Antwort auf eine Portion nicht an, schickt sie der Rechner noch einmal — auch nachdem sich
// jemand anderes angemeldet hat. Die Tür legt das Ergebnis mit dem Grund ab, wie ihn der erste
// Absender lesen durfte, und gibt es der Wiederholung unverändert zurück.
func TestNachbuchen_WiederholtePortionTraegtKeinenSperrgrund(t *testing.T) {
	w := baueNachbuchWelt(t)
	helferOhneRechte(w.srv.Basis).Rechte.MerkeFuerTest("helfer", "perform_actions", true)
	ctx := context.Background()
	const grund = "Eltern zahlen Schadensrechnung nicht - Fall Jugendamt"
	if _, err := w.pool.Exec(ctx, `UPDATE schueler SET ist_gesperrt = false, is_manually_blocked = true, block_reason = $2 WHERE id = $1`, w.carla, grund); err != nil {
		t.Fatalf("Sperre von Hand setzen: %v", err)
	}

	nachbuchenAls := func(rolle auth.Rolle, schluessel string) nachbuchErgebnis {
		t.Helper()
		body, err := json.Marshal(map[string]any{"gesendet_am": time.Now(), "eintraege": []map[string]any{
			w.eintrag(schluessel, "ausleihe", &w.carla, time.Now().Add(-time.Minute)),
		}})
		if err != nil {
			t.Fatalf("Rumpf: %v", err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/action/nachbuchen", strings.NewReader(string(body)))
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, &auth.Claims{Rolle: rolle, KontoID: w.bearbeiter}))
		rec := httptest.NewRecorder()
		w.srv.WarteschlangeNachbuchen(w.nachbuch)(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("Nachbuchen als %s: Status %d, %s", rolle, rec.Code, rec.Body.String())
		}
		var resp nachbuchAntwort
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Ergebnisse) != 1 {
			t.Fatalf("Antwort als %s: %v, %s", rolle, err, rec.Body.String())
		}
		return resp.Ergebnisse[0]
	}

	// Gegenprobe: Ein Helfer mit eigenem Schlüssel bekommt den Hinweis ohne den Freitext.
	if eigen := nachbuchenAls(auth.Rolle("helfer"), uuid.NewString()); strings.Contains(eigen.Grund, grund) {
		t.Fatalf("Gegenprobe: ein Helfer mit eigenem Schlüssel liest den Freitext: %q", eigen.Grund)
	}

	// Wer view_students hat, bucht zuerst nach; seine Antwort trägt den Grund zu Recht.
	schluessel := uuid.NewString()
	admin := nachbuchenAls(auth.RolleAdmin, schluessel)
	if admin.Ergebnis != repository.NachbuchNichtGebucht || !strings.Contains(admin.Grund, grund) {
		t.Fatalf("Admin: %+v — erwartet nicht_gebucht mit dem Grund der Sperre", admin)
	}

	// Dieselbe Portion noch einmal, jetzt unter der Anmeldung eines Helfers.
	helfer := nachbuchenAls(auth.Rolle("helfer"), schluessel)
	if helfer.Ergebnis != repository.NachbuchNichtGebucht || !strings.Contains(helfer.Grund, "gesperrt") {
		t.Fatalf("Helfer, wiederholte Portion: %+v — erwartet nicht_gebucht mit dem Hinweis auf die Sperre", helfer)
	}
	if strings.Contains(helfer.Grund, grund) {
		t.Errorf("die wiederholte Portion gibt den Freitext der Sperre an einen Aufrufer ohne view_students: %q", helfer.Grund)
	}

	// Unter dem Schlüssel liegt der Freitext nicht, auch nicht für die nächste Wiederholung.
	var abgelegt string
	if err := w.pool.QueryRow(ctx, `SELECT response_data::text FROM idempotency_keys WHERE idempotency_key = $1`, schluessel).Scan(&abgelegt); err != nil {
		t.Fatalf("abgelegtes Ergebnis lesen: %v", err)
	}
	if strings.Contains(abgelegt, grund) {
		t.Errorf("unter dem Schlüssel liegt der Freitext der Sperre: %s", abgelegt)
	}
}
