package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/sse"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// aufruf ist eine Anfrage an die ganze Anwendung in der Sitzung eines Kontos.
type aufruf func(t *testing.T, methode, pfad, rumpf string) *httptest.ResponseRecorder

// ehemaligStand stellt die Anwendung mit drei Konten bereit: Ein Administrator, eine Leitung mit
// edit_students und manage_users und ein Mitarbeiter mit edit_students allein.
type ehemaligStand struct {
	pool                             *pgxpool.Pool
	anmeldung                        *auth.Anmeldung
	router                           http.Handler
	adminID                          string
	alsAdmin, alsLeitung, alsMitarbt aufruf
}

func baueEhemaligStand(t *testing.T) *ehemaligStand {
	t.Helper()
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	t.Setenv("RATE_LIMIT", "100000")
	ctx := context.Background()

	adminID, adminSitzung, anmeldung := tuertest.AdminSitzung(t, pool, "ada@ehemalig.example", "Ada", "Admin")
	// Routes legt das Verzeichnis uploads an.
	t.Chdir(t.TempDir())
	srv := NewServer(&db.Verbindung{Pool: pool}, anmeldung, sse.NewBroker(), ServerKonfig{})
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
	tuertest.SetzeGenauEinRecht(t, pool, &srv.Rechte, "edit_students")
	if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE role = 'LEITUNG'`); err != nil {
		t.Fatalf("Rechte der Leitung leeren: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO role_permissions (role, permission, allowed)
		VALUES ('LEITUNG', 'edit_students', true), ('LEITUNG', 'manage_users', true)`); err != nil {
		t.Fatalf("Rechte der Leitung setzen: %v", err)
	}
	srv.Rechte.Leere()

	s := &ehemaligStand{pool: pool, anmeldung: anmeldung, router: srv.Routes(), adminID: adminID}
	s.alsAdmin = tuertest.RouterAufruf(s.router, adminSitzung)
	_, s.alsLeitung = s.konto(t, "lea@ehemalig.example", auth.RolleLeitung)
	_, s.alsMitarbt = s.konto(t, "mia@ehemalig.example", auth.RolleMitarbeiter)
	return s
}

// konto legt ein aktives Konto samt Leserzeile an und liefert deren Kennung und seine Sitzung.
func (s *ehemaligStand) konto(t *testing.T, email string, rolle auth.Rolle) (leserID string, als aufruf) {
	t.Helper()
	kontoID := testdaten.LegeKontoAn(t, s.pool, "Kora", "Kollegin", email, strings.ToLower(string(rolle)), true)
	sitzung, err := s.anmeldung.ErzeugeToken(kontoID, rolle, "")
	if err != nil {
		t.Fatalf("ErzeugeToken(%s) = %v", email, err)
	}
	return s.leserVon(t, kontoID), tuertest.RouterAufruf(s.router, sitzung)
}

func (s *ehemaligStand) leserVon(t *testing.T, kontoID string) string {
	t.Helper()
	var leserID string
	if err := s.pool.QueryRow(context.Background(), `SELECT leser_id::text FROM benutzer WHERE id = $1`, kontoID).Scan(&leserID); err != nil {
		t.Fatalf("Leserzeile des Kontos lesen: %v", err)
	}
	return leserID
}

// istEhemalig liest das Kennzeichen aus der Akte, wie sie die Oberfläche lädt.
func (s *ehemaligStand) istEhemalig(t *testing.T, leserID string) bool {
	t.Helper()
	rec := s.alsAdmin(t, http.MethodGet, "/api/schueler/"+leserID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/schueler/%s = %d %s, erwartet 200", leserID, rec.Code, rec.Body.String())
	}
	var akte struct {
		IstAbgaenger bool `json:"ist_abgaenger"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &akte); err != nil {
		t.Fatalf("Akte lesen: %v", err)
	}
	return akte.IstAbgaenger
}

// ehemaligAntwort ist, was die Akte nach dem Markieren liest.
type ehemaligAntwort struct {
	IstAbgaenger     bool `json:"ist_abgaenger"`
	AbgaengerJahr    int  `json:"abgaenger_jahr"`
	ZugangUmgestellt bool `json:"zugang_umgestellt"`
}

// geaendert verlangt eine 200 mit dieser Antwort und denselben Stand in der Akte.
func (s *ehemaligStand) geaendert(t *testing.T, als aufruf, leserID, rumpf string, want ehemaligAntwort) {
	t.Helper()
	rec := als(t, http.MethodPatch, "/api/schueler/"+leserID, rumpf)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH %s = %d %s, erwartet 200", rumpf, rec.Code, rec.Body.String())
	}
	var ist ehemaligAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &ist); err != nil {
		t.Fatalf("Antwort lesen: %v", err)
	}
	if diff := cmp.Diff(want, ist); diff != "" {
		t.Errorf("Antwort auf %s (-erwartet +ist):\n%s", rumpf, diff)
	}
	if ehemalig := s.istEhemalig(t, leserID); ehemalig != want.IstAbgaenger {
		t.Errorf("die Akte nennt ist_abgaenger = %v, erwartet %v", ehemalig, want.IstAbgaenger)
	}
}

// abgelehnt verlangt diesen Status mit diesem Grund, und der Stand der Akte bleibt.
func (s *ehemaligStand) abgelehnt(t *testing.T, als aufruf, leserID, rumpf string, status int, grund string) {
	t.Helper()
	vorher := s.istEhemalig(t, leserID)
	rec := als(t, http.MethodPatch, "/api/schueler/"+leserID, rumpf)
	if rec.Code != status {
		t.Fatalf("PATCH %s = %d %s, erwartet %d", rumpf, rec.Code, rec.Body.String(), status)
	}
	if meldung := tuertest.Fehlermeldung(t, rec); !strings.Contains(meldung, grund) {
		t.Errorf("PATCH %s meldet %q, erwartet den Grund %q", rumpf, meldung, grund)
	}
	if nachher := s.istEhemalig(t, leserID); nachher != vorher {
		t.Errorf("PATCH %s wurde abgelehnt, und die Akte steht auf ist_abgaenger = %v", rumpf, nachher)
	}
}

const (
	ehemaligJa   = `{"ist_abgaenger":true}`
	ehemaligNein = `{"ist_abgaenger":false}`
)

// Ohne Zugang genügt das Recht, Leser zu bearbeiten. Das Abgangsjahr ist das laufende und lässt sich
// danach berichtigen; ein aktiver Kollege hat keines.
func TestLeserEhemalig_KollegeOhneZugang(t *testing.T) {
	s := baueEhemaligStand(t)
	jahr := schulzeit.Jetzt().Year()
	for art, leserID := range map[string]string{
		"Praktikum":             testdaten.LegeLeserAn(t, s.pool, "", "Pia", "Praktikum", "praktikum"),
		"Lehrkraft ohne Konto":  testdaten.LegeLeserAn(t, s.pool, "", "Paul", "Altbestand", "lehrkraft"),
		"Konto der Altsoftware": s.leserVon(t, testdaten.LegeKontoAn(t, s.pool, "Uwe", "Uebernahme", "altsoftware-7@altsoftware.invalid", "kollegium", true)),
	} {
		t.Run(art, func(t *testing.T) {
			s.geaendert(t, s.alsMitarbt, leserID, ehemaligJa, ehemaligAntwort{IstAbgaenger: true, AbgaengerJahr: jahr})
			if rec := s.alsMitarbt(t, http.MethodPatch, "/api/schueler/"+leserID, `{"abgaenger_jahr":2024}`); rec.Code != http.StatusOK {
				t.Errorf("Abgangsjahr eines Ehemaligen berichtigen = %d %s, erwartet 200", rec.Code, rec.Body.String())
			}
			// Ein zweiter Klick an einem anderen Platz lässt die Berichtigung stehen.
			s.geaendert(t, s.alsMitarbt, leserID, ehemaligJa, ehemaligAntwort{IstAbgaenger: true, AbgaengerJahr: 2024})
			s.geaendert(t, s.alsMitarbt, leserID, ehemaligNein, ehemaligAntwort{})
			s.abgelehnt(t, s.alsMitarbt, leserID, `{"abgaenger_jahr":2024}`, http.StatusBadRequest, "erst, wenn er als ehemalig markiert ist")
		})
	}
}

// Mit dem Markieren endet der Zugang: Die offene Sitzung gilt nicht mehr, und auch die
// Benutzerverwaltung schaltet das Konto nicht wieder ein. „Wieder aktiv setzen“ öffnet den Zugang.
// Beides verlangt das Recht für Konten, beim Konto eines Administrators einen Administrator.
func TestLeserEhemalig_ZugangEndet(t *testing.T) {
	s := baueEhemaligStand(t)
	jahr := schulzeit.Jetzt().Year()
	const ohneKontenrecht = "nur, wer „Benutzer & Rechte verwalten“ darf"
	weg := ehemaligAntwort{IstAbgaenger: true, AbgaengerJahr: jahr, ZugangUmgestellt: true}
	wiederDa := ehemaligAntwort{ZugangUmgestellt: true}

	t.Run("Kollegium", func(t *testing.T) {
		kora, alsKora := s.konto(t, "kora@ehemalig.example", auth.RolleKollegium)
		angemeldet := func(want int) {
			t.Helper()
			if rec := alsKora(t, http.MethodGet, "/api/auth/me", ""); rec.Code != want {
				t.Errorf("GET /api/auth/me in der Sitzung der Lehrkraft = %d %s, erwartet %d", rec.Code, rec.Body.String(), want)
			}
		}
		angemeldet(http.StatusOK)
		s.abgelehnt(t, s.alsMitarbt, kora, ehemaligJa, http.StatusForbidden, ohneKontenrecht)
		angemeldet(http.StatusOK)

		s.geaendert(t, s.alsLeitung, kora, ehemaligJa, weg)
		angemeldet(http.StatusUnauthorized)

		var kontoID string
		if err := s.pool.QueryRow(context.Background(), `SELECT id::text FROM benutzer WHERE leser_id = $1`, kora).Scan(&kontoID); err != nil {
			t.Fatal(err)
		}
		rec := s.alsAdmin(t, http.MethodPut, "/api/benutzer/"+kontoID, `{"aktiv":true}`)
		if rec.Code != http.StatusConflict || tuertest.FehlerFeld(t, rec) != "aktiv" ||
			!strings.Contains(tuertest.Fehlermeldung(t, rec), "„Wieder aktiv setzen“ in der Leserakte") {
			t.Errorf("Konto eines Ehemaligen einschalten = %d %s, erwartet 409 am Feld aktiv", rec.Code, rec.Body.String())
		}
		angemeldet(http.StatusUnauthorized)

		s.abgelehnt(t, s.alsMitarbt, kora, ehemaligNein, http.StatusForbidden, ohneKontenrecht)
		s.geaendert(t, s.alsLeitung, kora, ehemaligNein, wiederDa)
		angemeldet(http.StatusOK)
	})

	t.Run("Administrator", func(t *testing.T) {
		anna, _ := s.konto(t, "anna@ehemalig.example", auth.RolleAdmin)
		const nurAdministrator = "schließt und öffnet nur ein Administrator"
		s.abgelehnt(t, s.alsMitarbt, anna, ehemaligJa, http.StatusForbidden, ohneKontenrecht)
		s.abgelehnt(t, s.alsLeitung, anna, ehemaligJa, http.StatusForbidden, nurAdministrator)
		s.geaendert(t, s.alsAdmin, anna, ehemaligJa, weg)
		s.abgelehnt(t, s.alsLeitung, anna, ehemaligNein, http.StatusForbidden, nurAdministrator)
		s.geaendert(t, s.alsAdmin, anna, ehemaligNein, wiederDa)
	})
}

// Wen das Markieren nicht trifft: den eigenen Eintrag, einen Schüler und eine Kennung, die es nicht
// gibt. Und wer gegangen ist, bekommt keinen neuen Zugang.
func TestLeserEhemalig_Abgelehnt(t *testing.T) {
	s := baueEhemaligStand(t)

	s.abgelehnt(t, s.alsAdmin, s.leserVon(t, s.adminID), ehemaligJa, http.StatusForbidden, "Der eigene Eintrag lässt sich nicht als ehemalig markieren")
	schueler := testdaten.LegeSchuelerAn(t, s.pool, "S-EHEMALIG-1", "Sami", "07A")
	s.abgelehnt(t, s.alsAdmin, schueler, ehemaligJa, http.StatusBadRequest, "Von Hand geht das nur beim Kollegium")
	if rec := s.alsAdmin(t, http.MethodPatch, "/api/schueler/00000000-0000-0000-0000-000000000000", ehemaligJa); rec.Code != http.StatusNotFound {
		t.Errorf("unbekannter Leser = %d %s, erwartet 404", rec.Code, rec.Body.String())
	}

	ohneKonto := testdaten.LegeLeserAn(t, s.pool, "", "Paul", "Nachtrag", "lehrkraft")
	s.geaendert(t, s.alsAdmin, ohneKonto, ehemaligJa, ehemaligAntwort{IstAbgaenger: true, AbgaengerJahr: schulzeit.Jetzt().Year()})
	const nachtrag = `{"email":"paul.nachtrag@ehemalig.example"}`
	s.abgelehnt(t, s.alsAdmin, ohneKonto, nachtrag, http.StatusConflict, "Diese Person ist als ehemalig markiert")
	var konten int
	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM benutzer WHERE leser_id = $1`, ohneKonto).Scan(&konten); err != nil || konten != 0 {
		t.Errorf("nach der Ablehnung hängen %d Konten am Ehemaligen (%v), erwartet keines", konten, err)
	}
	s.geaendert(t, s.alsAdmin, ohneKonto, ehemaligNein, ehemaligAntwort{})
	if rec := s.alsAdmin(t, http.MethodPatch, "/api/schueler/"+ohneKonto, nachtrag); rec.Code != http.StatusOK {
		t.Errorf("Schul-E-Mail an einem aktiven Kollegen nachtragen = %d %s, erwartet 200", rec.Code, rec.Body.String())
	}
}

// Geht die Akte einer Ehemaligen in der einer aktiven Person auf, ist sie da: Ihr Zugang öffnet sich,
// und das Protokoll nennt die Änderung am Konto.
func TestLeserEhemalig_ZusammenfuehrenOeffnetDenZugang(t *testing.T) {
	s := baueEhemaligStand(t)
	kora, alsKora := s.konto(t, "kora@ehemalig-paar.example", auth.RolleKollegium)
	s.geaendert(t, s.alsAdmin, kora, ehemaligJa, ehemaligAntwort{IstAbgaenger: true, AbgaengerJahr: schulzeit.Jetzt().Year(), ZugangUmgestellt: true})
	ziel := testdaten.LegeLeserAn(t, s.pool, "L-EHEMALIG-PAAR", "Kora", "Kollegin", "lehrkraft")

	rec := s.alsAdmin(t, http.MethodPost, "/api/schueler/"+ziel+"/zusammenfuehren", `{"quelle_id":"`+kora+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("Zusammenführen = %d %s, erwartet 200", rec.Code, rec.Body.String())
	}
	if s.istEhemalig(t, ziel) {
		t.Error("die zusammengeführte Akte steht unter „Ehemalige“, erwartet aktiv")
	}
	if rec := alsKora(t, http.MethodGet, "/api/auth/me", ""); rec.Code != http.StatusOK {
		t.Errorf("GET /api/auth/me nach dem Zusammenführen = %d %s, erwartet 200", rec.Code, rec.Body.String())
	}
	var geoeffnet int
	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_logs
		WHERE aktion = 'USER_UPDATE' AND details->>'email' = 'kora@ehemalig-paar.example' AND details->>'aktiv' = 'true'`).Scan(&geoeffnet); err != nil || geoeffnet != 1 {
		t.Errorf("%d Einträge über den geöffneten Zugang (%v), erwartet 1", geoeffnet, err)
	}
}

// Das Protokoll nennt das Markieren und das Zurücksetzen am Leser und den umgestellten Zugang am
// Konto, mit denselben Angaben wie eine Änderung in der Benutzerverwaltung. Ein Klick ohne Wirkung
// schreibt nichts.
func TestLeserEhemalig_Protokoll(t *testing.T) {
	s := baueEhemaligStand(t)
	ctx := context.Background()
	kora, _ := s.konto(t, "kora@ehemalig-protokoll.example", auth.RolleKollegium)
	var kontoID string
	if err := s.pool.QueryRow(ctx, `SELECT id::text FROM benutzer WHERE leser_id = $1`, kora).Scan(&kontoID); err != nil {
		t.Fatal(err)
	}
	for _, rumpf := range []string{ehemaligJa, ehemaligJa, ehemaligNein, ehemaligNein} {
		if rec := s.alsAdmin(t, http.MethodPatch, "/api/schueler/"+kora, rumpf); rec.Code != http.StatusOK {
			t.Fatalf("PATCH %s = %d %s, erwartet 200", rumpf, rec.Code, rec.Body.String())
		}
	}

	type eintrag struct {
		Aktion  string
		Details map[string]any
	}
	rows, err := s.pool.Query(ctx, `SELECT aktion, details FROM audit_logs
		WHERE admin_id = $1 AND (details->>'schueler_id' = $2 OR details->>'ziel_id' = $3)
		ORDER BY zeitstempel, aktion`, s.adminID, kora, kontoID)
	if err != nil {
		t.Fatalf("Protokoll lesen: %v", err)
	}
	defer rows.Close()
	var ist []eintrag
	for rows.Next() {
		var e eintrag
		if err := rows.Scan(&e.Aktion, &e.Details); err != nil {
			t.Fatal(err)
		}
		ist = append(ist, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("Protokoll lesen: %v", err)
	}
	konto := func(aktiv bool) map[string]any {
		return map[string]any{
			"ziel_id": kontoID, "email": "kora@ehemalig-protokoll.example", "rolle": "kollegium", "aktiv": aktiv,
			"anmeldeverfahren": "imap", "zustaendig": []any{"buecherei", "lernmittel", "oberstufe"},
		}
	}
	want := []eintrag{
		{"LESER_EHEMALIG", map[string]any{"schueler_id": kora, "abgaenger_jahr": float64(schulzeit.Jetzt().Year())}},
		{"USER_UPDATE", konto(false)},
		{"LESER_WIEDER_AKTIV", map[string]any{"schueler_id": kora}},
		{"USER_UPDATE", konto(true)},
	}
	if diff := cmp.Diff(want, ist); diff != "" {
		t.Errorf("Protokoll (-erwartet +ist):\n%s", diff)
	}
}
