package mahnwesen_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/smtptest"
	"bibliothek/internal/sse"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Listen einer Klasse nennen Schüler mit ihren Büchern. Geht ihre Klassenleitung und wird in der
// Akte als ehemalig markiert, bekommt sie keine mehr: Für jede Stelle, die eine Klassenleitung nennt
// oder anschreibt, hat die Klasse dann keine. Geprüft an den Türen des Betriebs, mit einer
// Abschlussklasse, weil sie in der Mahnliste und unter den Abgängern steht.

const klasseDesTests = "09H3"

// leitungsProbe ist der Router mit einem Kollegen, der Klassenleitung von klasseDesTests ist.
type leitungsProbe struct {
	pool           *pgxpool.Pool
	srv            *api.Server
	rufe           func(t *testing.T, methode, pfad, rumpf string) *httptest.ResponseRecorder
	leserID, email string
}

func baueLeitungsProbe(t *testing.T) *leitungsProbe {
	t.Helper()
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	t.Setenv("RATE_LIMIT", "100000")
	_, sitzung, anmeldung := tuertest.AdminSitzung(t, pool, "ada@leitung-ehemalig.example", "Ada", "Admin")
	// Routes legt das Verzeichnis uploads an.
	t.Chdir(t.TempDir())
	srv := api.NewServer(&db.Verbindung{Pool: pool}, anmeldung, sse.NewBroker(), api.ServerKonfig{})
	// Die Abgängerliste gibt es nur in ihrer Saison.
	srv.Uhr = testdaten.SaisonUhr

	p := &leitungsProbe{pool: pool, srv: srv, rufe: tuertest.RouterAufruf(srv.Routes(), sitzung), email: "kora@leitung-ehemalig.example"}
	kontoID := testdaten.LegeKontoAn(t, pool, "Kora", "Kollegin", p.email, "kollegium", true)
	if err := pool.QueryRow(t.Context(), `SELECT leser_id::text FROM benutzer WHERE id = $1`, kontoID).Scan(&p.leserID); err != nil {
		t.Fatalf("Leserzeile des Kontos lesen: %v", err)
	}
	kind := testdaten.LegeSchuelerAn(t, pool, "KLE-1", "Nora", klasseDesTests)
	testdaten.LegeAusleiheMitFristAn(t, pool, kind, "Atlas", time.Now().AddDate(0, 0, -30))
	// Von Hand eingetragen, in anderer Schreibweise als am Konto.
	testdaten.SetzeKlassenleitung(t, pool, klasseDesTests, "Kora@Leitung-Ehemalig.example")
	return p
}

// markiere stellt die Klassenleitung in der Akte um.
func (p *leitungsProbe) markiere(t *testing.T, ehemalig bool) {
	t.Helper()
	rec := p.rufe(t, http.MethodPatch, "/api/schueler/"+p.leserID, fmt.Sprintf(`{"ist_abgaenger":%t}`, ehemalig))
	if rec.Code != http.StatusOK {
		t.Fatalf("als ehemalig markieren (%t): Status %d — %s", ehemalig, rec.Code, rec.Body.String())
	}
}

func (p *leitungsProbe) lies(t *testing.T, pfad string, ziel any) {
	t.Helper()
	rec := p.rufe(t, http.MethodGet, pfad, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: Status %d — %s", pfad, rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), ziel); err != nil {
		t.Fatalf("GET %s lesen: %v", pfad, err)
	}
}

// genannt liefert je Stelle die Adresse, die sie für die Klasse nennt; leer heißt keine.
func (p *leitungsProbe) genannt(t *testing.T) map[string]string {
	t.Helper()
	var mahnliste struct {
		Klassen []struct {
			Klasse      string `json:"klasse"`
			LehrerEmail string `json:"lehrer_email"`
		} `json:"klassen"`
	}
	p.lies(t, "/api/mahnwesen", &mahnliste)
	var abgaenger struct {
		Abgaenger []struct {
			Klasse      string `json:"klasse"`
			LehrerEmail string `json:"lehrer_email"`
		} `json:"abgaenger"`
	}
	p.lies(t, "/api/abgaenger", &abgaenger)
	if len(mahnliste.Klassen) != 1 || len(abgaenger.Abgaenger) != 1 {
		t.Fatalf("Mahnliste mit %d Klassen, Abgängerliste mit %d Schülern; erwartet je eine Zeile, sonst prüft der Test nichts",
			len(mahnliste.Klassen), len(abgaenger.Abgaenger))
	}
	var eingetragen []struct {
		Klasse      string `json:"klasse"`
		LehrerEmail string `json:"lehrer_email"`
	}
	p.lies(t, "/api/klassen-mapping", &eingetragen)

	ist := map[string]string{
		"Mahnliste":     mahnliste.Klassen[0].LehrerEmail,
		"Abgängerliste": abgaenger.Abgaenger[0].LehrerEmail,
		"Einstellungen": "",
		"Selbstprüfung": "",
	}
	for _, zeile := range eingetragen {
		if zeile.Klasse == klasseDesTests {
			ist["Einstellungen"] = zeile.LehrerEmail
		}
	}
	// Die Selbstprüfung kennt nur die Klassen mit Klassenleitung, nicht die Adresse.
	_, zuordnungen, _, err := repository.NewBetriebszustandAbfragen(p.pool).LadeKlassenBestand(t.Context())
	if err != nil {
		t.Fatalf("LadeKlassenBestand: %v", err)
	}
	if slices.Contains(zuordnungen, klasseDesTests) {
		ist["Selbstprüfung"] = "eingetragen"
	}
	return ist
}

// verschicke schickt der Klasse eine Liste und liefert die Mail; leer heißt, sie wurde übersprungen.
func (p *leitungsProbe) verschicke(t *testing.T, pfad string) string {
	t.Helper()
	post, sitzungen := tuertest.FangeMailAb(t)
	p.srv.Mail = post
	rec := p.rufe(t, http.MethodPost, pfad, `{"klassen":["`+klasseDesTests+`"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST %s: Status %d — %s", pfad, rec.Code, rec.Body.String())
	}
	var antwort struct {
		Versendet     int `json:"sent_count"`
		Uebersprungen int `json:"skipped_count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("POST %s lesen: %v", pfad, err)
	}
	if antwort.Versendet+antwort.Uebersprungen != 1 {
		t.Fatalf("POST %s: %d verschickt, %d übersprungen, erwartet zusammen die eine Klasse", pfad, antwort.Versendet, antwort.Uebersprungen)
	}
	if antwort.Versendet == 1 {
		return smtptest.WarteAufMail(t, sitzungen)
	}
	select {
	case s := <-sitzungen:
		t.Errorf("POST %s: als übersprungen gemeldet, doch eine Mail ging hinaus:\n%s", pfad, smtptest.Kopf(s.Nachricht))
	default:
	}
	return ""
}

// erwarte verlangt, dass jede Stelle diese Klassenleitung nennt und beide Listen an sie gehen; leer
// heißt, die Klasse hat keine.
func (p *leitungsProbe) erwarte(t *testing.T, wann, email string) {
	t.Helper()
	for stelle, ist := range p.genannt(t) {
		soll := email
		if stelle == "Selbstprüfung" && email != "" {
			soll = "eingetragen"
		}
		if !strings.EqualFold(ist, soll) {
			t.Errorf("%s, %s: Klassenleitung %q, erwartet %q", wann, stelle, ist, soll)
		}
	}
	for _, pfad := range []string{"/api/mail/send-bulk-overdue", "/api/abgaenger/mail"} {
		mail := p.verschicke(t, pfad)
		if email == "" && mail != "" {
			t.Errorf("%s, POST %s: Die Liste der Klasse ging hinaus, erwartet keine Mail:\n%s", wann, pfad, smtptest.Kopf(mail))
		}
		if email != "" && !strings.Contains(strings.ToLower(mail), strings.ToLower(email)) {
			t.Errorf("%s, POST %s: Die Mail ging nicht an %s:\n%s", wann, pfad, email, smtptest.Kopf(mail))
		}
	}
}

func TestKlassenleitung_WerEhemaligIstBekommtKeineListeMehr(t *testing.T) {
	p := baueLeitungsProbe(t)
	p.erwarte(t, "vor dem Markieren", p.email)

	p.markiere(t, true)
	p.erwarte(t, "nach dem Markieren", "")

	p.markiere(t, false)
	p.erwarte(t, "wieder aktiv", p.email)

	// Bekommt die Klasse inzwischen jemand anderes, bleibt es dabei.
	p.markiere(t, true)
	neu := "neu@leitung-ehemalig.example"
	if rec := p.rufe(t, http.MethodPost, "/api/klassen-mapping",
		`{"klasse":"`+klasseDesTests+`","lehrer_email":"`+neu+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("neue Klassenleitung eintragen: Status %d — %s", rec.Code, rec.Body.String())
	}
	p.erwarte(t, "neu eingetragen", neu)
	p.markiere(t, false)
	p.erwarte(t, "wieder aktiv nach der neuen Klassenleitung", neu)
}

// Ein Eintrag mit der Adresse eines Ehemaligen stünde nirgends und bekäme keine Liste. Die Tür lehnt
// ihn ab, statt ihn als gespeichert zu melden.
func TestKlassenleitungSetzen_LehntDieAdresseEinesEhemaligenAb(t *testing.T) {
	p := baueLeitungsProbe(t)
	trageEin := func() *httptest.ResponseRecorder {
		return p.rufe(t, http.MethodPost, "/api/klassen-mapping", `{"klasse":"08H3","lehrer_email":"KORA@leitung-ehemalig.example"}`)
	}
	p.markiere(t, true)
	rec := trageEin()
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "als ehemalig markiert") {
		t.Errorf("Adresse eines Ehemaligen: Status %d — %s, erwartet 409 mit dem Grund", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, p.pool, `SELECT count(*) FROM klassen_lehrer_mapping WHERE klasse = '08H3'`); n != 0 {
		t.Errorf("%d Zuordnungen der 08H3 nach der Ablehnung, erwartet keine", n)
	}

	p.markiere(t, false)
	if rec := trageEin(); rec.Code != http.StatusOK {
		t.Errorf("dieselbe Adresse, wieder aktiv: Status %d — %s, erwartet 200", rec.Code, rec.Body.String())
	}
}

// Die Umleitung im Versanddialog ist eine von Hand genannte Adresse wie der Eintrag der
// Klassenleitung. Gehört sie einem Ehemaligen, geht keine Liste hinaus, und die Tür sagt warum.
func TestVersandUmleitung_LehntDieAdresseEinesEhemaligenAb(t *testing.T) {
	p := baueLeitungsProbe(t)
	rumpf := `{"klassen":["` + klasseDesTests + `"],"override_email":"KORA@leitung-ehemalig.example"}`
	for _, pfad := range []string{"/api/mail/send-bulk-overdue", "/api/abgaenger/mail"} {
		p.markiere(t, true)
		post, sitzungen := tuertest.FangeMailAb(t)
		p.srv.Mail = post
		rec := p.rufe(t, http.MethodPost, pfad, rumpf)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "als ehemalig markiert") {
			t.Errorf("POST %s an einen Ehemaligen: Status %d — %s, erwartet 409 mit dem Grund", pfad, rec.Code, rec.Body.String())
		}
		select {
		case s := <-sitzungen:
			t.Errorf("POST %s: Die Liste ging an den Ehemaligen:\n%s", pfad, smtptest.Kopf(s.Nachricht))
		default:
		}

		p.markiere(t, false)
		if rec := p.rufe(t, http.MethodPost, pfad, rumpf); rec.Code != http.StatusOK {
			t.Errorf("POST %s, wieder aktiv: Status %d — %s, erwartet 200", pfad, rec.Code, rec.Body.String())
		} else if mail := smtptest.WarteAufMail(t, sitzungen); !strings.Contains(strings.ToLower(mail), "kora@leitung-ehemalig.example") {
			t.Errorf("POST %s, wieder aktiv: Die Mail ging nicht an die Umleitung:\n%s", pfad, smtptest.Kopf(mail))
		}
	}
}
