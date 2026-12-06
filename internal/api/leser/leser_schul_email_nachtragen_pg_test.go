package leser

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Die Schul-E-Mail in der Akte nachtragen: die Reparatur für den Altbestand.
//
// „Leser anlegen" verlangt bei Lehrkraft und LiV die Adresse, und damit entsteht das Konto
// sofort: Die spätere Selbstanmeldung findet es und legt nichts Zweites an
// (leser_kollegium_konto_pg_test.go). Wer ohne Adresse und ohne Konto in der Leserdatei
// steht, bekäme bei der Selbstanmeldung einen zweiten Eintrag; ohne das Feld in der Akte
// wäre das nur hinterher durch Zusammenführen zu reparieren.
//
// Geprüft wird hier der ganze Weg über die echte Tür: Adresse nachtragen, Konto
// entsteht an derselben Leserzeile, und die Grenzen drumherum (Schüler, belegte Adresse,
// vorhandenes Konto, Freischaltungsrecht).
func TestSchulEmailNachtragen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	patch := func(t *testing.T, id, body string, rolle auth.Rolle) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPatch, "/api/schueler/"+id, strings.NewReader(body))
		req.SetPathValue("id", id)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: "00000000-0000-0000-0000-0000000000aa", Rolle: rolle}))
		rec := httptest.NewRecorder()
		srv.LeserAendern(repository.NewProtokollAbfragen(pool))(rec, req)
		return rec
	}

	// Ein Kollege aus dem Altbestand: Leserzeile ohne Adresse, ohne Konto. Er wird direkt in
	// die Tabelle geschrieben, weil der Anlegeweg genau das nicht zulässt; der Altbestand ist
	// der Fall, den es zu reparieren gilt.
	altbestand := func(t *testing.T, vorname, nachname, art string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO leser (vorname, nachname, art) VALUES ($1, $2, $3) RETURNING id::text`,
			vorname, nachname, art).Scan(&id); err != nil {
			t.Fatalf("Altbestand anlegen: %v", err)
		}
		return id
	}

	kontoVon := func(t *testing.T, leserID string) (email, rolle string, aktiv, beantragt bool) {
		t.Helper()
		err := pool.QueryRow(ctx, `
			SELECT COALESCE(email, ''), rolle::text, aktiv, zugang_beantragt_am IS NOT NULL
			  FROM benutzer WHERE leser_id = $1`, leserID).Scan(&email, &rolle, &aktiv, &beantragt)
		if err != nil {
			return "", "", false, false
		}
		return email, rolle, aktiv, beantragt
	}

	t.Run("Mitarbeiter trägt nach: Konto entsteht, freigeschaltet wird es nicht", func(t *testing.T) {
		id := altbestand(t, "Agnes", "Altbestand", "lehrkraft")
		rec := patch(t, id, `{"vorname":"Agnes","nachname":"Altbestand","email":"agnes.altbestand@schule.invalid"}`,
			auth.RolleMitarbeiter)
		if rec.Code != http.StatusOK {
			t.Fatalf("Antwort %d: %s", rec.Code, rec.Body.String())
		}

		email, rolle, aktiv, beantragt := kontoVon(t, id)
		if email != "agnes.altbestand@schule.invalid" {
			t.Fatalf("kein Konto an der Leserzeile (Adresse %q)", email)
		}
		if rolle != "kollegium" {
			t.Errorf("Rolle %q, erwartet kollegium", rolle)
		}
		// Der Kern der Rechte-Paarung: Das Konto entsteht immer (daran hängt der Schutz
		// vor dem Doppel), freigeschaltet wird es nur von dem, der das auch sonst darf.
		if aktiv {
			t.Error("ein Mitarbeiter ohne manage_users darf kein AKTIVES Konto erzeugen")
		}
		if !beantragt {
			t.Error("ohne zugang_beantragt_am sieht der Admin den Antrag nicht in der Freischaltungs-Zeile")
		}

		// Eine Leserzeile: Der Wächter trg_benutzer_hat_leserzeile darf keine zweite
		// angelegt haben — genau der Doppeleintrag, den das hier verhindern soll.
		if n := zaehleLeser(t, pool, "Altbestand"); n != 1 {
			t.Fatalf("zaehleLeser(…, \"Altbestand\") = %d, erwartet genau 1", n)
		}
	})

	t.Run("dieselbe Adresse noch einmal ist kein Fehler", func(t *testing.T) {
		id := altbestand(t, "Wieder", "Holung", "liv")
		if rec := patch(t, id, `{"nachname":"Holung","email":"wieder.holung@schule.invalid"}`, auth.RolleAdmin); rec.Code != http.StatusOK {
			t.Fatalf("erster Nachtrag: %d %s", rec.Code, rec.Body.String())
		}
		// Das Formular schickt die angezeigte Adresse bei jedem Speichern mit.
		if rec := patch(t, id, `{"nachname":"Holung","email":"wieder.holung@schule.invalid"}`, auth.RolleAdmin); rec.Code != http.StatusOK {
			t.Fatalf("zweites Speichern: %d %s", rec.Code, rec.Body.String())
		}
		// Die Benutzerverwaltung speichert die Adresse, wie sie getippt wurde; dieselbe bleibt sie.
		if _, err := pool.Exec(ctx, `UPDATE benutzer SET email = 'Wieder.Holung@schule.invalid' WHERE leser_id = $1`, id); err != nil {
			t.Fatal(err)
		}
		if rec := patch(t, id, `{"nachname":"Holung","email":"wieder.holung@schule.invalid"}`, auth.RolleAdmin); rec.Code != http.StatusOK {
			t.Fatalf("Speichern nach anderer Schreibweise am Konto: %d %s", rec.Code, rec.Body.String())
		}
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM benutzer WHERE leser_id = $1`, id).Scan(&n); err != nil {
			t.Fatalf("Konten zählen: %v", err)
		}
		if n != 1 {
			t.Fatalf("Konten des Lesers = %d, erwartet genau 1", n)
		}
	})

	t.Run("eine vorhandene Adresse wird hier nicht überschrieben", func(t *testing.T) {
		id := altbestand(t, "Fest", "Stehend", "lehrkraft")
		if rec := patch(t, id, `{"nachname":"Stehend","email":"fest.stehend@schule.invalid"}`, auth.RolleAdmin); rec.Code != http.StatusOK {
			t.Fatalf("Nachtrag: %d %s", rec.Code, rec.Body.String())
		}
		rec := patch(t, id, `{"nachname":"Stehend","email":"ganz.anders@schule.invalid"}`, auth.RolleAdmin)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("Antwort %d (erwartet 400): %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "Benutzerverwaltung") {
			t.Errorf("die Meldung soll die zuständige Tür nennen: %s", rec.Body.String())
		}
		if email, _, _, _ := kontoVon(t, id); email != "fest.stehend@schule.invalid" {
			t.Errorf("die Adresse am Konto wurde verändert: %q", email)
		}
	})

	t.Run("die Adresse lässt sich nicht entfernen", func(t *testing.T) {
		id := altbestand(t, "Nicht", "Weg", "lehrkraft")
		if rec := patch(t, id, `{"nachname":"Weg","email":"nicht.weg@schule.invalid"}`, auth.RolleAdmin); rec.Code != http.StatusOK {
			t.Fatalf("Nachtrag: %d %s", rec.Code, rec.Body.String())
		}
		rec := patch(t, id, `{"nachname":"Weg","email":""}`, auth.RolleAdmin)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("Antwort %d (erwartet 400): %s", rec.Code, rec.Body.String())
		}
		if email, _, _, _ := kontoVon(t, id); email != "nicht.weg@schule.invalid" {
			t.Errorf("die Adresse am Konto ist weg: %q", email)
		}
	})

	t.Run("ein Schüler bekommt kein Konto", func(t *testing.T) {
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO leser (vorname, nachname, art, klasse, abgaenger_jahr, barcode_id, geburtsdatum)
			VALUES ('Kind', 'Kontolos', 'schueler', '07A', 2031, 'A-SCHULMAIL-1', '2012-05-04')
			RETURNING id::text`).Scan(&id); err != nil {
			t.Fatalf("Schüler anlegen: %v", err)
		}
		rec := patch(t, id, `{"nachname":"Kontolos","email":"kind@schule.invalid"}`, auth.RolleAdmin)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("Antwort %d (erwartet 400): %s", rec.Code, rec.Body.String())
		}
		if email, _, _, _ := kontoVon(t, id); email != "" {
			t.Errorf("der Schüler hat ein Konto bekommen: %q", email)
		}
	})

	t.Run("eine belegte Adresse ist eine Auskunft", func(t *testing.T) {
		erster := altbestand(t, "Erster", "Belegt", "lehrkraft")
		if rec := patch(t, erster, `{"nachname":"Belegt","email":"belegt@schule.invalid"}`, auth.RolleAdmin); rec.Code != http.StatusOK {
			t.Fatalf("Nachtrag: %d %s", rec.Code, rec.Body.String())
		}
		zweiter := altbestand(t, "Zweiter", "Belegt2", "lehrkraft")
		rec := patch(t, zweiter, `{"nachname":"Belegt2-Neu","email":"belegt@schule.invalid"}`, auth.RolleAdmin)
		if rec.Code != http.StatusConflict {
			t.Fatalf("Antwort %d (erwartet 409): %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "bereits ein Zugang") {
			t.Errorf("die Meldung soll auf den vorhandenen Eintrag zeigen: %s", rec.Body.String())
		}
		// Abgelehnt heißt nicht gespeichert: Der Name aus demselben Speichern steht nicht in der
		// Leserzeile, sonst sagte die Maske „Fehler“, während die Hälfte geschrieben ist.
		var nachname string
		if err := pool.QueryRow(ctx, `SELECT nachname FROM leser WHERE id = $1`, zweiter).Scan(&nachname); err != nil {
			t.Fatalf("Leserzeile lesen: %v", err)
		}
		if nachname != "Belegt2" {
			t.Errorf("Nachname %q nach der Ablehnung, erwartet unverändert %q", nachname, "Belegt2")
		}
	})

	t.Run("ein neuer Name in der Akte steht auch am Konto", func(t *testing.T) {
		id := altbestand(t, "Hanna", "Ledig", "lehrkraft")
		if rec := patch(t, id, `{"nachname":"Ledig","email":"hanna.ledig@schule.invalid"}`, auth.RolleAdmin); rec.Code != http.StatusOK {
			t.Fatalf("Nachtrag: %d %s", rec.Code, rec.Body.String())
		}
		if rec := patch(t, id, `{"vorname":"Johanna","nachname":"Verheiratet"}`, auth.RolleAdmin); rec.Code != http.StatusOK {
			t.Fatalf("Namensänderung: %d %s", rec.Code, rec.Body.String())
		}
		// Kontenliste, Anmeldung, Protokoll und Auskunft lesen den Namen am Konto.
		var vorname, nachname string
		if err := pool.QueryRow(ctx, `SELECT vorname, nachname FROM benutzer WHERE leser_id = $1`, id).Scan(&vorname, &nachname); err != nil {
			t.Fatalf("Konto lesen: %v", err)
		}
		if vorname != "Johanna" || nachname != "Verheiratet" {
			t.Errorf("Konto heißt %q %q, erwartet den neuen Namen aus der Akte", vorname, nachname)
		}
	})

	t.Run("die Akte zeigt die Adresse", func(t *testing.T) {
		id := altbestand(t, "Sicht", "Bar", "lehrkraft")
		if rec := patch(t, id, `{"nachname":"Bar","email":"sicht.bar@schule.invalid"}`, auth.RolleAdmin); rec.Code != http.StatusOK {
			t.Fatalf("Nachtrag: %d %s", rec.Code, rec.Body.String())
		}

		// Ohne die Adresse im Profil kann das Formular sie nicht anzeigen — und was es
		// nicht anzeigt, schickt es beim Speichern auch nicht mit.
		req := httptest.NewRequest(http.MethodGet, "/api/schueler/"+id, nil)
		req.SetPathValue("id", id)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: id, Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		srv.Leserakte(repository.NewLeserAbfragen(pool))(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("Profil: %d %s", rec.Code, rec.Body.String())
		}
		var antwort map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
			t.Fatalf("Profil lesen: %v", err)
		}
		if antwort["email"] != "sicht.bar@schule.invalid" {
			t.Errorf("die Akte zeigt %q statt der Schul-Adresse", antwort["email"])
		}
	})
}

// Die Ausweisnummer eines Kollegen ohne aktives Konto lässt sich wieder entfernen, die eines
// aktiven Kontos wird dabei neu gezogen (Migration 145) — die des Schülers nicht.
//
// Der Hinweis unter dem Feld sagt dem Kollegen „Leer lassen, solange kein Ausweis gedruckt
// ist"; ließe sich das Feld nicht mehr leeren, sobald einmal etwas drinsteht, wäre ein
// Tippfehler in der Nummer endgültig.
func TestAusweisnummerLeeren(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	patch := func(t *testing.T, id, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPatch, "/api/schueler/"+id, strings.NewReader(body))
		req.SetPathValue("id", id)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: "00000000-0000-0000-0000-0000000000aa", Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		srv.LeserAendern(repository.NewProtokollAbfragen(pool))(rec, req)
		return rec
	}

	t.Run("beim Kollegen wird die Spalte NULL", func(t *testing.T) {
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO leser (vorname, nachname, art, barcode_id)
			VALUES ('Tipp', 'Fehler', 'lehrkraft', 'A-TIPPFEHLER')
			RETURNING id::text`).Scan(&id); err != nil {
			t.Fatalf("Kollegen anlegen: %v", err)
		}
		if rec := patch(t, id, `{"nachname":"Fehler","barcode_id":""}`); rec.Code != http.StatusOK {
			t.Fatalf("Antwort %d: %s", rec.Code, rec.Body.String())
		}
		// NULL und nicht der leere String: `uniq_schueler_barcode_active` ließe genau
		// einen zweiten Leser mit "" nicht zu.
		var nummer *string
		if err := pool.QueryRow(ctx, `SELECT barcode_id FROM leser WHERE id = $1`, id).Scan(&nummer); err != nil {
			t.Fatalf("Ausweisnummer lesen: %v", err)
		}
		if nummer != nil {
			t.Fatalf("die Nummer steht noch da: %q", *nummer)
		}
	})

	// Seit Migration 145: Hat der Kollege ein aktives Konto, zieht
	// Leeren eine neue Nummer — die Tippfehler-Nummer ist weg, eine Lücke entsteht nicht.
	t.Run("mit aktivem Konto kommt eine neue Nummer", func(t *testing.T) {
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO benutzer (email, vorname, nachname, rolle)
			VALUES ('tipp.konto@schule.invalid', 'Tipp', 'Konto', 'kollegium')
			RETURNING leser_id::text`).Scan(&id); err != nil {
			t.Fatalf("Konto anlegen: %v", err)
		}
		if _, err := pool.Exec(ctx, `UPDATE leser SET barcode_id = 'A-TIPPKONTO' WHERE id = $1`, id); err != nil {
			t.Fatalf("Tippfehler eintragen: %v", err)
		}
		if rec := patch(t, id, `{"nachname":"Konto","barcode_id":""}`); rec.Code != http.StatusOK {
			t.Fatalf("Antwort %d: %s", rec.Code, rec.Body.String())
		}
		var nummer *string
		if err := pool.QueryRow(ctx, `SELECT barcode_id FROM leser WHERE id = $1`, id).Scan(&nummer); err != nil {
			t.Fatalf("Ausweisnummer lesen: %v", err)
		}
		if nummer == nil || !strings.HasPrefix(*nummer, "A-") || *nummer == "A-TIPPKONTO" {
			t.Fatalf("barcode_id = %v, erwartet eine neue Nummer aus dem Generator", nummer)
		}
	})

	t.Run("zwei Kollegen dürfen zugleich ohne Nummer dastehen", func(t *testing.T) {
		for _, name := range []string{"OhneA", "OhneB"} {
			var id string
			if err := pool.QueryRow(ctx, `
				INSERT INTO leser (vorname, nachname, art, barcode_id)
				VALUES ('Leer', $1, 'lehrkraft', $2) RETURNING id::text`,
				name, "A-"+name).Scan(&id); err != nil {
				t.Fatalf("Kollegen anlegen: %v", err)
			}
			if rec := patch(t, id, `{"nachname":"`+name+`","barcode_id":""}`); rec.Code != http.StatusOK {
				t.Fatalf("%s: Antwort %d: %s", name, rec.Code, rec.Body.String())
			}
		}
	})

	t.Run("beim Schüler bleibt sie Pflicht, mit Begründung", func(t *testing.T) {
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO leser (vorname, nachname, art, klasse, abgaenger_jahr, barcode_id, geburtsdatum)
			VALUES ('Kind', 'MitAusweis', 'schueler', '07A', 2031, 'A-KIND-1', '2012-05-04')
			RETURNING id::text`).Scan(&id); err != nil {
			t.Fatalf("Schüler anlegen: %v", err)
		}
		rec := patch(t, id, `{"nachname":"MitAusweis","barcode_id":""}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("Antwort %d (erwartet 400): %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "Theke") {
			t.Errorf("die Meldung soll den Grund nennen: %s", rec.Body.String())
		}
		var nummer string
		if err := pool.QueryRow(ctx, `SELECT COALESCE(barcode_id, '') FROM leser WHERE id = $1`, id).Scan(&nummer); err != nil {
			t.Fatalf("Ausweisnummer lesen: %v", err)
		}
		if nummer != "A-KIND-1" {
			t.Errorf("die Nummer des Schülers wurde verändert: %q", nummer)
		}
	})
}

// Die beiden Nachträge über die Akte stehen im Protokoll, mit dem Konto, das sie eintrug, und
// dem Leser, den sie betreffen: die Schul-E-Mail eines Kollegen und die LUSD-ID eines Schülers.
// Ein zweites Speichern derselben Werte schreibt keinen zweiten Eintrag.
func TestNachtraegeUeberDieAkteStehenImProtokoll(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	adminID := testdaten.LegeKontoAn(t, pool, "Nach", "Trag", "nachtrag-admin@test.invalid", "admin", true)
	patch := func(t *testing.T, id, body string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPatch, "/api/schueler/"+id, strings.NewReader(body))
		req.SetPathValue("id", id)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: adminID, Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		srv.LeserAendern(repository.NewProtokollAbfragen(pool))(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("Antwort %d: %s", rec.Code, rec.Body.String())
		}
	}
	// eintraege zählt die Einträge einer Aktion zu diesem Konto und Leser; mit lusdID != ""
	// muss der Eintrag auch diese Nummer tragen.
	eintraege := func(t *testing.T, aktion, leserID, lusdID string) int {
		t.Helper()
		return pgtest.ZaehleZeilen(t, pool, `
			SELECT count(*) FROM audit_logs
			WHERE aktion = $1 AND admin_id = $2 AND details->>'schueler_id' = $3
			  AND ($4 = '' OR details->>'lusd_id' = $4)`, aktion, adminID, leserID, lusdID)
	}

	var kollegeID, schuelerID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO leser (vorname, nachname, art) VALUES ('Kurt', 'Kollege', 'lehrkraft') RETURNING id::text`).Scan(&kollegeID); err != nil {
		t.Fatalf("Kollegen anlegen: %v", err)
	}
	schuelerID = testdaten.LegeSchuelerMitNamenAn(t, pool, "NT-1", "Susi", "Schueler", "5a", 2030)

	for range 2 {
		patch(t, kollegeID, `{"nachname":"Kollege","email":"kurt.kollege@schule.invalid"}`)
		patch(t, schuelerID, `{"nachname":"Schueler","lusd_id":"L-4711"}`)
	}
	if n := eintraege(t, "KOLLEGIUMSKONTO_NACHGETRAGEN", kollegeID, ""); n != 1 {
		t.Errorf("%d Einträge zum nachgetragenen Konto, erwartet 1", n)
	}
	if n := eintraege(t, "LUSD_ID_NACHGETRAGEN", schuelerID, "L-4711"); n != 1 {
		t.Errorf("%d Einträge zur nachgetragenen LUSD-ID, erwartet 1", n)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM audit_logs WHERE aktion IN ('KOLLEGIUMSKONTO_NACHGETRAGEN', 'LUSD_ID_NACHGETRAGEN')`); n != 2 {
		t.Errorf("%d Einträge zu Nachträgen insgesamt, erwartet 2", n)
	}
}
