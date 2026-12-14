package lernmittel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/testdaten"
)

// Veröffentlichen, Korrigieren und Verwerfen eines Rückgabe-Plans schreiben die
// Rückgabefristen aller Klassen des Plans um und löschen dabei Mahnstufe und Mahndatum der
// betroffenen Ausleihen (repository.LMFAbfragen.SetzeLernmittelFristFuerKlassen). Die Frist
// einer einzelnen Ausleihe steht im Protokoll („FRIST_OVERRIDE", internal/api/theke/ausleihe.go); die
// tausendfache Fassung desselben Eingriffs muss ebenso eine Spur hinterlassen.
//
// Geprüft wird am Ergebnis in audit_logs, nicht am Aufruf: Wer hat wann welchen Plan bewegt,
// und wie viele Fristen hingen daran. Ein Entwurf fasst keine Frist an und schreibt deshalb
// auch nichts, sonst stünde im Protokoll jeder Zwischenstand.
func TestLMFPlan_MassenaenderungDerFristenWirdProtokolliert(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	// Echter Benutzer für den Audit-FK (audit_logs.admin_id).
	var adminID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('LMF', 'Planer', 'lmf-planer@test.invalid', 'admin', true)
		ON CONFLICT (email) DO UPDATE SET vorname = EXCLUDED.vorname
		RETURNING id`).Scan(&adminID); err != nil {
		t.Fatalf("Test-Admin: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM lmf_plaene`); err != nil {
			t.Logf("Aufräumen Pläne: %v", err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM audit_logs WHERE admin_id = $1`, adminID); err != nil {
			t.Logf("Aufräumen Audit: %v", err)
		}
	})

	tag := func(d string) time.Time {
		x, err := time.ParseInLocation("2006-01-02", d, schulzeit.Zone())
		if err != nil {
			t.Fatalf("Testdatum %q: %v", d, err)
		}
		return schulzeit.TagesEnde(x)
	}
	anna := testdaten.LegeSchuelerAn(t, pool, "AUD-1", "Anna", "9H1")
	testdaten.LegeAusleiheAmTagAn(t, pool, anna, "LMF Mathe 9 Audit", ausleihtagImSchuljahr(), tag("2027-07-31"))

	// Wie lmfPlanAufruf, aber mit angemeldetem Benutzer im Kontext — ohne ihn schreibt
	// kein Audit, und der Test wäre grün, ohne etwas zu belegen.
	ruf := func(methode, art, body string) *httptest.ResponseRecorder {
		t.Helper()
		ziel := "/api/lmf-plan/" + art
		switch methode {
		case http.MethodPut:
			body = mitGeladenemStand(t, pool, art, body)
		case http.MethodDelete:
			ziel += "?stand=" + url.QueryEscape(geladenerStand(t, pool, art))
		}
		req := httptest.NewRequest(methode, ziel, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("art", art)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: adminID, Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		switch methode {
		case http.MethodPut:
			srv.LMFPlanSchreiben()(rec, req)
		case http.MethodPost:
			srv.LMFPlanVeroeffentlichen()(rec, req)
		default:
			srv.LMFPlanVerwerfen()(rec, req)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s: %d %s", methode, art, rec.Code, rec.Body.String())
		}
		return rec
	}
	// eintraege liefert die Protokollzeilen dieses Admins, älteste zuerst, als
	// „AKTION/fristen_angepasst".
	eintraege := func() []string {
		t.Helper()
		zeilen, err := pool.Query(ctx, `
			SELECT aktion, COALESCE(details->>'fristen_angepasst', '?'), COALESCE(details->>'art', '?')
			FROM audit_logs WHERE admin_id = $1 AND aktion LIKE 'LMF_PLAN%'
			ORDER BY zeitstempel, aktion`, adminID)
		if err != nil {
			t.Fatalf("Audit lesen: %v", err)
		}
		defer zeilen.Close()
		var alle []string
		for zeilen.Next() {
			var aktion, fristen, art string
			if err := zeilen.Scan(&aktion, &fristen, &art); err != nil {
				t.Fatalf("Audit-Zeile: %v", err)
			}
			alle = append(alle, aktion+"/"+fristen+"/"+art)
		}
		if err := zeilen.Err(); err != nil {
			t.Fatalf("Audit-Zeilen: %v", err)
		}
		return alle
	}

	// 1. Entwurf speichern: keine Frist bewegt, keine Spur.
	ruf(http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-06-28","letzte_stunde":4,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1"]}]}`)
	if got := eintraege(); len(got) != 0 {
		t.Errorf("ein Entwurf gehört nicht ins Protokoll: %v", got)
	}

	// 2. Veröffentlichen: Annas Schulbuch folgt dem Termin — mit Zahl im Protokoll.
	rec := ruf(http.MethodPost, "rueckgabe", "")
	var antwort lmfPlanSpeicherAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	if antwort.FristenAngepasst != 1 {
		t.Fatalf("Veröffentlichen sollte genau eine Frist bewegen: %d", antwort.FristenAngepasst)
	}
	if got := eintraege(); len(got) != 1 || got[0] != "LMF_PLAN_VEROEFFENTLICHT/1/rueckgabe" {
		t.Errorf("Veröffentlichen im Protokoll: %v", got)
	}

	// 3. Korrektur eines veröffentlichten Plans: gilt sofort, gehört also ins Protokoll.
	ruf(http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-06-30","letzte_stunde":1,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1"]}]}`)
	if got := eintraege(); len(got) != 2 || got[1] != "LMF_PLAN_GESPEICHERT/1/rueckgabe" {
		t.Errorf("Korrektur im Protokoll: %v", got)
	}

	// 4. Verwerfen: die Fristen kehren zum Stichtag zurück — auch das steht drin.
	ruf(http.MethodDelete, "rueckgabe", "")
	got := eintraege()
	if len(got) != 3 || got[2] != "LMF_PLAN_VERWORFEN/1/rueckgabe" {
		t.Errorf("Verwerfen im Protokoll: %v", got)
	}
}
