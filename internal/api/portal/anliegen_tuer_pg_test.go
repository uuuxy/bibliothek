package portal_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/portal"
	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Die Annahme-Tür für Meldungen nimmt, was das Formular im Kollegiums-Portal schickt — Art,
// Text, Klasse, Beschreibung und am Treffer das Buch — und nichts darüber hinaus.
//
// Der Test schickt `isbn` trotzdem mit, mit einem Wert, den eine Tür mit diesem Feld annähme.
// Landet sie in der Zeile, ist er rot.
func TestAnliegenAnlegen_NimmtNurDieFelderDesFormulars(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &portal.Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	var lehrkraftID, titelID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Tilda', 'Tuer', 'anliegen-tuer@test.invalid', 'kollegium', true)
		ON CONFLICT (email) DO UPDATE SET vorname = EXCLUDED.vorname
		RETURNING id`).Scan(&lehrkraftID); err != nil {
		t.Fatalf("Lehrkraft anlegen: %v", err)
	}
	titelID = testdaten.LegeTitelAn(t, pool, "Anliegen-Tür: vorhandener Titel")
	t.Cleanup(func() {
		aufraeumen := context.Background()
		if _, err := pool.Exec(aufraeumen, `DELETE FROM lehrer_anliegen WHERE angefordert_von = $1`, lehrkraftID); err != nil {
			t.Logf("Aufräumen Anliegen: %v", err)
		}
		if _, err := pool.Exec(aufraeumen, `DELETE FROM buecher_titel WHERE id = $1`, titelID); err != nil {
			t.Logf("Aufräumen Titel: %v", err)
		}
	})

	rumpf := `{"art":"meldung","titel_text":"Markl Biologie 2","klasse":"8G3",` +
		`"kommentar":"falsche Auflage bekommen","isbn":"978-3-12-150010-9","titel_id":"` + titelID + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/anliegen", strings.NewReader(rumpf))
	req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
		&auth.Claims{KontoID: lehrkraftID}))
	rec := httptest.NewRecorder()
	srv.AnliegenAnlegen()(rec, req)

	// Unbekannte Felder sind kein Fehler: Wer sie schickt, bekommt seine Meldung trotzdem
	// angelegt. Verloren ginge sonst eine Meldung, nicht ein Feld.
	if rec.Code != http.StatusCreated {
		t.Fatalf("Status = %d, erwartet 201 — %s", rec.Code, rec.Body.String())
	}
	var antwort map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil || antwort["id"] == "" {
		t.Fatalf("Antwort ohne id: %v — %s", err, rec.Body.String())
	}

	var buch, isbn, titelText, klasse, kommentar string
	if err := pool.QueryRow(ctx, `
		SELECT COALESCE(titel_id::text, ''), isbn, titel_text, klasse, kommentar
		FROM lehrer_anliegen WHERE id = $1`, antwort["id"]).
		Scan(&buch, &isbn, &titelText, &klasse, &kommentar); err != nil {
		t.Fatalf("Zeile lesen: %v", err)
	}
	if buch != titelID {
		t.Errorf("titel_id = %q, erwartet %q: Die Meldung hat ihr Buch verloren", buch, titelID)
	}
	if isbn != "" {
		t.Errorf("isbn = %q, erwartet leer — die Tür nimmt wieder eine ISBN an", isbn)
	}
	// Die Gegenprobe: Was das Formular wirklich schickt, kommt an, jedes in seiner Spalte.
	if titelText != "Markl Biologie 2" || klasse != "8G3" || kommentar != "falsche Auflage bekommen" {
		t.Errorf("Formularfelder falsch: titel_text=%q klasse=%q kommentar=%q", titelText, klasse, kommentar)
	}
}

// Die Tür nimmt nur Meldungen an, und nur mit einer Beschreibung. Einen Buchwunsch kennt
// das Portal nicht mehr: Ein Buch für eine Klasse wird dort reserviert. Und eine Meldung
// ohne den Satz, was nicht stimmt, nennt nur ein Buch — das Formular verlangt ihn, die Tür
// hält dieselbe Regel.
func TestAnliegenAnlegen_NimmtNurMeldungenMitBeschreibung(t *testing.T) {
	pool, router, token, _ := portalWelt(t)
	ctx := context.Background()

	sende := func(rumpf string) *httptest.ResponseRecorder {
		req := tuertest.MitCSRF(httptest.NewRequest(http.MethodPost, "/api/anliegen", strings.NewReader(rumpf)))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	zeilen := func() int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM lehrer_anliegen`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, err := pool.Exec(ctx, `DELETE FROM lehrer_anliegen`); err != nil {
		t.Fatal(err)
	}

	abgelehnt := map[string]string{
		"ein Wunsch":                       `{"art":"wunsch","titel_text":"Markl Biologie 2","klasse":"8G3","kommentar":"bitte zum Halbjahr"}`,
		"eine Meldung ohne Beschreibung":   `{"art":"meldung","titel_text":"Markl Biologie 2","klasse":"8G3"}`,
		"eine Meldung nur mit Leerzeichen": `{"art":"meldung","titel_text":"Markl Biologie 2","kommentar":"   "}`,
		"ein Buch ohne gültige Kennung":    `{"art":"meldung","titel_text":"Markl Biologie 2","kommentar":"falsche Auflage","titel_id":"markl-2"}`,
	}
	for name, rumpf := range abgelehnt {
		if rec := sende(rumpf); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: HTTP %d statt 400 — %s", name, rec.Code, rec.Body.String())
		}
	}
	if n := zeilen(); n != 0 {
		t.Fatalf("%d Zeilen angelegt, obwohl jede Anfrage abgelehnt sein sollte", n)
	}

	rec := sende(`{"art":"meldung","titel_text":"Markl Biologie 2","klasse":"8G3","kommentar":"falsche Auflage bekommen"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Meldung mit Beschreibung: HTTP %d statt 201 — %s", rec.Code, rec.Body.String())
	}
	var art, kommentar string
	if err := pool.QueryRow(ctx, `SELECT art, kommentar FROM lehrer_anliegen`).Scan(&art, &kommentar); err != nil {
		t.Fatalf("Zeile lesen: %v", err)
	}
	if art != "meldung" || kommentar != "falsche Auflage bekommen" {
		t.Errorf("angelegt: art=%q kommentar=%q", art, kommentar)
	}
}

// Eine Meldung am Buch trägt in beiden Listen, der eigenen im Portal und der offenen der
// Bibliothek, Kennung, ISBN und Cover des Titels. Eine Meldung ohne Buch trägt nichts davon, ein
// Titel, den es beim Absenden nicht mehr gibt, hält sie nicht auf, und fällt der Titel später,
// bleibt sie mit ihrem Text stehen.
func TestAnliegen_ListenTragenDasBuch(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &portal.Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	lehrkraftID := testdaten.LegeKollegiumskontoAn(t, pool, "anliegen-buch@test.invalid")
	if _, err := pool.Exec(ctx, `DELETE FROM lehrer_anliegen`); err != nil {
		t.Fatal(err)
	}
	var titelID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO buecher_titel (titel, isbn, cover_url)
		VALUES ('Markl Biologie 2', '9783121500109', '/uploads/covers/markl.webp') RETURNING id`).Scan(&titelID); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}

	mitSitzung := func(methode, pfad, rumpf string) *http.Request {
		req := httptest.NewRequest(methode, pfad, strings.NewReader(rumpf))
		return req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: lehrkraftID}))
	}
	melde := func(text, buch string) {
		t.Helper()
		rec := httptest.NewRecorder()
		srv.AnliegenAnlegen()(rec, mitSitzung(http.MethodPost, "/api/anliegen",
			`{"art":"meldung","titel_text":"`+text+`","kommentar":"stimmt nicht"`+buch+`}`))
		if rec.Code != http.StatusCreated {
			t.Fatalf("%s: HTTP %d statt 201 — %s", text, rec.Code, rec.Body.String())
		}
	}
	// liste liefert je Titeltext die Zeile einer der beiden Listen.
	liste := func(tuer http.HandlerFunc) map[string]map[string]any {
		t.Helper()
		rec := httptest.NewRecorder()
		tuer(rec, mitSitzung(http.MethodGet, "/api/anliegen", ""))
		var zeilen []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &zeilen); err != nil {
			t.Fatalf("Antwort unlesbar: %v — %s", err, rec.Body.String())
		}
		nachText := map[string]map[string]any{}
		for _, z := range zeilen {
			text, istString := z["titel_text"].(string)
			if !istString {
				t.Fatalf("Zeile ohne titel_text: %+v", z)
			}
			nachText[text] = z
		}
		return nachText
	}
	// buchAn prüft in beiden Listen, welches Buch die Zeile trägt; nil heißt keines.
	buchAn := func(lage, text string, erwartet map[string]any) {
		t.Helper()
		for name, tuer := range map[string]http.HandlerFunc{"eigene": srv.EigeneAnliegen(), "offene": srv.OffeneAnliegen()} {
			zeile, da := liste(tuer)[text]
			if !da {
				t.Errorf("%s, %s: die Meldung %q fehlt", lage, name, text)
				continue
			}
			for _, feld := range []string{"titel_id", "isbn", "cover_url"} {
				if zeile[feld] != erwartet[feld] {
					t.Errorf("%s, %s: %s von %q = %v, erwartet %v", lage, name, feld, text, zeile[feld], erwartet[feld])
				}
			}
		}
	}

	melde("Markl Biologie 2", `,"titel_id":"`+titelID+`"`)
	melde("Beamer in Raum 12", "")
	melde("leere Kennung", `,"titel_id":""`)
	melde("gerade gelöschter Titel", `,"titel_id":"6f1c1f0e-6f53-4a7e-9d0a-0d2b7f6f7a11"`)

	buchAn("am Buch", "Markl Biologie 2", map[string]any{
		"titel_id": titelID, "isbn": "9783121500109", "cover_url": "/uploads/covers/markl.webp"})
	for _, text := range []string{"Beamer in Raum 12", "leere Kennung", "gerade gelöschter Titel"} {
		buchAn("ohne Buch", text, nil)
	}

	if _, err := pool.Exec(ctx, `DELETE FROM buecher_titel WHERE id = $1`, titelID); err != nil {
		t.Fatalf("Titel löschen: %v", err)
	}
	buchAn("nach dem Löschen des Titels", "Markl Biologie 2", nil)
}
