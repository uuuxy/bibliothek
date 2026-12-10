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
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgconn"
)

// „Leser anlegen" nimmt bei einer Lehrkraft die LDAP-Kennung mit: Das Konto entsteht dann als
// LDAP-Konto, und die Person meldet sich gleich mit ihrem Kürzel an, ohne den zweiten Schritt in
// Benutzer & Rechte. Dieselben Prüfungen wie dort (tuer.PruefeLDAPKennungFrei): Eine Kennung,
// die ein anderes Konto als Kennung oder E-Mail trägt, öffnete zwei Konten.
func TestLeserAnlegen_MitLDAPKennung(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	claims := &auth.Claims{KontoID: "00000000-0000-0000-0000-00000000a129", Rolle: auth.RolleAdmin}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM benutzer WHERE nachname = 'Kennunganlage'`); err != nil {
			t.Errorf("Konten aufräumen: %v", err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM leser WHERE nachname = 'Kennunganlage'`); err != nil {
			t.Errorf("Leser aufräumen: %v", err)
		}
	})
	// Der Bearbeiter muss als Konto bestehen: Das Protokoll verweist auf ihn (audit_logs.admin_id).
	if _, err := pool.Exec(ctx, `INSERT INTO benutzer (id, vorname, nachname, email, rolle, aktiv)
		VALUES ($1, 'Prüf', 'Kennunganlage', 'pruef.kennunganlage@schule.invalid', 'admin', true)`, claims.KontoID); err != nil {
		t.Fatalf("Bearbeiter anlegen: %v", err)
	}
	anlegenAls := func(t *testing.T, rolle auth.Rolle, koerper string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/schueler", strings.NewReader(koerper))
		req.Header.Set("Content-Type", "application/json")
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: claims.KontoID, Rolle: rolle}))
		rec := httptest.NewRecorder()
		srv.LeserAnlegen().ServeHTTP(rec, req)
		return rec
	}
	anlegen := func(t *testing.T, koerper string) *httptest.ResponseRecorder {
		t.Helper()
		return anlegenAls(t, claims.Rolle, koerper)
	}
	leserZahl := func(t *testing.T, vorname string) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM leser WHERE vorname = $1 AND nachname = 'Kennunganlage'`,
			vorname).Scan(&n); err != nil {
			t.Fatalf("zählen: %v", err)
		}
		return n
	}

	rec := anlegen(t, `{"art":"lehrkraft","vorname":"Ada","nachname":"Kennunganlage",
		"email":"ada.kennunganlage@schule.invalid","ldap_kennung":"  KnA1 "}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Lehrkraft mit Kennung anlegen: Status %d, %s", rec.Code, rec.Body.String())
	}
	var antwort struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort lesen: %v", err)
	}
	var verfahren, kennung string
	if err := pool.QueryRow(ctx, `SELECT anmeldeverfahren, coalesce(ldap_kennung, '') FROM benutzer WHERE leser_id = $1`,
		antwort.ID).Scan(&verfahren, &kennung); err != nil {
		t.Fatalf("Konto lesen: %v", err)
	}
	if verfahren != repository.AnmeldeverfahrenLDAP || kennung != "KnA1" {
		t.Errorf("Konto = %q/%q, erwartet ldap/KnA1", verfahren, kennung)
	}
	// Die Akte zeigt die Kennung, und die Anmeldung findet das Konto über sie.
	if _, akte, zugang, err := repository.LadeKontoZugang(ctx, pool, antwort.ID); err != nil || akte != "KnA1" || !zugang {
		t.Errorf("LadeKontoZugang = %q, Zugang %v, %v; erwartet KnA1 mit Zugang", akte, zugang, err)
	}
	if konto, err := repository.LadeAnmeldeKonto(ctx, pool, "kna1", "kna1@schule.invalid"); err != nil || konto.LDAPKennung != "KnA1" {
		t.Errorf("Anmeldung mit dem Kürzel: Konto %q, %v", konto.LDAPKennung, err)
	}
	var protokoll string
	if err := pool.QueryRow(ctx, `SELECT details::text FROM audit_logs WHERE aktion = 'USER_CREATE'
		AND details->>'ldap_kennung' = 'KnA1' AND details->>'anmeldeverfahren' = 'ldap'`).Scan(&protokoll); err != nil {
		t.Errorf("USER_CREATE mit Kennung und Verfahren fehlt: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM audit_logs WHERE details->>'nachname' = 'Kennunganlage'`); err != nil {
			t.Errorf("Protokoll aufräumen: %v", err)
		}
	})

	rec = anlegen(t, `{"art":"lehrkraft","vorname":"Ben","nachname":"Kennunganlage","email":"ben.kennunganlage@schule.invalid"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Lehrkraft ohne Kennung: Status %d, %s", rec.Code, rec.Body.String())
	}
	if err := pool.QueryRow(ctx, `SELECT b.anmeldeverfahren, coalesce(b.ldap_kennung, '') FROM benutzer b
		JOIN leser l ON l.id = b.leser_id WHERE l.vorname = 'Ben' AND l.nachname = 'Kennunganlage'`).Scan(&verfahren, &kennung); err != nil {
		t.Fatalf("Konto ohne Kennung lesen: %v", err)
	}
	if verfahren != repository.AnmeldeverfahrenIMAP || kennung != "" {
		t.Errorf("ohne Kennung: Konto = %q/%q, erwartet imap ohne Kennung", verfahren, kennung)
	}

	// Ohne manage_users bleibt das Konto auch mit Kennung ein Antrag: Anmelden kann sich die Person
	// erst, wenn Benutzer & Rechte es freischaltet.
	rec = anlegenAls(t, auth.RolleMitarbeiter, `{"art":"lehrkraft","vorname":"Gil","nachname":"Kennunganlage",
		"email":"gil.kennunganlage@schule.invalid","ldap_kennung":"KnG7"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Lehrkraft mit Kennung ohne manage_users: Status %d, %s", rec.Code, rec.Body.String())
	}
	var aktiv, beantragt bool
	if err := pool.QueryRow(ctx, `SELECT anmeldeverfahren, aktiv, zugang_beantragt_am IS NOT NULL FROM benutzer
		WHERE ldap_kennung = 'KnG7'`).Scan(&verfahren, &aktiv, &beantragt); err != nil {
		t.Fatalf("Konto des Antrags lesen: %v", err)
	}
	if verfahren != repository.AnmeldeverfahrenLDAP || aktiv || !beantragt {
		t.Errorf("ohne manage_users: Verfahren %q, aktiv %v, beantragt %v; erwartet ldap, inaktiv, beantragt",
			verfahren, aktiv, beantragt)
	}

	abgelehnt := []struct {
		name, koerper, vorname string
	}{
		{"Kennung eines anderen Kontos, andere Schreibung",
			`{"art":"liv","vorname":"Cleo","nachname":"Kennunganlage","email":"cleo.kennunganlage@schule.invalid","ldap_kennung":"kna1"}`, "Cleo"},
		{"Kennung ist die E-Mail eines anderen Kontos",
			`{"art":"lehrkraft","vorname":"Dora","nachname":"Kennunganlage","email":"dora.kennunganlage@schule.invalid","ldap_kennung":"ben.kennunganlage@schule.invalid"}`, "Dora"},
		{"Schüler mit Kennung",
			`{"art":"schueler","vorname":"Emil","nachname":"Kennunganlage","klasse":"07G","geburtsdatum":"2013-05-06","ldap_kennung":"em1"}`, "Emil"},
		{"Praktikum mit Kennung",
			`{"art":"praktikum","vorname":"Fritz","nachname":"Kennunganlage","ldap_kennung":"fr1"}`, "Fritz"},
		// U-plus bekommt einen Zugang, aber über den Mailserver (leserart.HatLDAPKennung).
		{"U-plus mit Kennung",
			`{"art":"uplus","vorname":"Gerd","nachname":"Kennunganlage","email":"gerd.kennunganlage@schule.invalid","ldap_kennung":"ge1"}`, "Gerd"},
	}
	for _, f := range abgelehnt {
		t.Run(f.name, func(t *testing.T) {
			rec := anlegen(t, f.koerper)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("Status %d, erwartet 400, %s", rec.Code, rec.Body.String())
			}
			if feld := tuertest.FehlerFeld(t, rec); feld != "ldap_kennung" {
				t.Errorf("Feld der Ablehnung %q, erwartet ldap_kennung", feld)
			}
			if n := leserZahl(t, f.vorname); n != 0 {
				t.Errorf("abgelehnte Anlage hat %d Leserzeilen hinterlassen", n)
			}
		})
	}
}

// Tragen zwei Plätze dieselbe Kennung zugleich ein, lehnt der Index uniq_benutzer_ldap_kennung_lower
// den zweiten ab. Die Antwort nennt die Kennung und nicht die Adresse: IstAdressenKollision
// erkennt jede verletzte Eindeutigkeit.
func TestKontoFehlerNenntDieKennung(t *testing.T) {
	w := httptest.NewRecorder()
	antworteAufKontoFehler(w, &pgconn.PgError{Code: "23505", ConstraintName: "uniq_benutzer_ldap_kennung_lower"}, "eva@schule.invalid")
	if w.Code != http.StatusConflict {
		t.Errorf("Status %d, erwartet 409", w.Code)
	}
	if feld := tuertest.FehlerFeld(t, w); feld != "ldap_kennung" {
		t.Errorf("Feld der Ablehnung %q, erwartet ldap_kennung", feld)
	}
}
