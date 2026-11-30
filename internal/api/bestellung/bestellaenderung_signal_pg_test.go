package bestellung

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/mailservice"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/bestelllink"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/smtptest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/testweg"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// rufeBestellTuer ruft eine Tür, die zur Bestellung nur die Kennung braucht.
func rufeBestellTuer(tuerDerBestellung http.HandlerFunc, bestellungID string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/bestellungen/x", nil)
	req.SetPathValue("id", bestellungID)
	rec := httptest.NewRecorder()
	tuerDerBestellung(rec, req)
	return rec
}

func vermerkeScheitern(t *testing.T, pool *pgxpool.Pool, bestellungID string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`UPDATE bestellungen_verlauf SET mail_gescheitert_am = now() WHERE id = $1`, bestellungID); err != nil {
		t.Fatalf("Vermerk setzen: %v", err)
	}
}

// Wer an einer Bestellung Preis, Topf, Link oder den Stand ihrer Mail ändert, ändert, was die übrigen
// Arbeitsplätze von ihr zeigen. Das Signal kommt einmal je Änderung und bleibt aus, wo nichts
// geschrieben wurde.
func TestBestellung_SignalNurNachEinerAenderung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}
	bestellung, position := bestellungMitPosition(t, srv, pool, "Signal-Haendler")
	mitLink, _ := bestellungMitToken(t, pool, testdaten.LegeLieferantAn(t, pool, "Musterbuch", true), bestelllink.TageVorgabe)
	t.Cleanup(func() { testdaten.SetzeOeffentlicheAdresse(t, pool, "") })
	signale("bestellstand") // das Signal der angelegten Bestellung

	for _, s := range []struct {
		name            string
		aufruf          func() *httptest.ResponseRecorder
		status, signale int
	}{
		{"Preis: ungültig", func() *httptest.ResponseRecorder {
			return aenderePreisUeberTuer(t, srv, pool, bestellung, position, `{"einzelpreis": -1}`)
		}, http.StatusBadRequest, 0},
		{"Preis: geändert", func() *httptest.ResponseRecorder {
			return aenderePreisUeberTuer(t, srv, pool, bestellung, position, `{"einzelpreis": 11.00}`)
		}, http.StatusOK, 1},
		{"Preis: derselbe", func() *httptest.ResponseRecorder {
			return aenderePreisUeberTuer(t, srv, pool, bestellung, position, `{"einzelpreis": 11.00}`)
		}, http.StatusOK, 0},
		{"Topf: ohne Grund", func() *httptest.ResponseRecorder {
			return korrigiereTopfUeberTuer(t, srv, pool, bestellung, `{"mittel":"`+mitteltopf.Schultraeger+`"}`)
		}, http.StatusBadRequest, 0},
		{"Topf: geändert", func() *httptest.ResponseRecorder {
			return korrigiereTopfUeberTuer(t, srv, pool, bestellung, `{"mittel":"`+mitteltopf.Schultraeger+`","grund":"Probe"}`)
		}, http.StatusOK, 1},
		{"Topf: derselbe", func() *httptest.ResponseRecorder {
			return korrigiereTopfUeberTuer(t, srv, pool, bestellung, `{"mittel":"`+mitteltopf.Schultraeger+`","grund":"Probe"}`)
		}, http.StatusOK, 0},
		{"Vermerk: genommen", func() *httptest.ResponseRecorder {
			vermerkeScheitern(t, pool, bestellung)
			return rufeBestellTuer(srv.BestellmailVermerkNehmen(), bestellung)
		}, http.StatusOK, 1},
		{"Vermerk: keiner mehr da", func() *httptest.ResponseRecorder {
			return rufeBestellTuer(srv.BestellmailVermerkNehmen(), bestellung)
		}, http.StatusConflict, 0},
		{"Link: ohne öffentliche Adresse", func() *httptest.ResponseRecorder {
			testdaten.SetzeOeffentlicheAdresse(t, pool, "")
			return rufeBestellTuer(srv.BestaetigungsLinkErneuern(), mitLink)
		}, http.StatusBadRequest, 0},
		{"Link: ohne Bestätigungsschritt", func() *httptest.ResponseRecorder {
			return rufeBestellTuer(srv.BestaetigungsLinkErneuern(), bestellung)
		}, http.StatusBadRequest, 0},
		{"Link: neu erzeugt", func() *httptest.ResponseRecorder {
			testdaten.SetzeOeffentlicheAdresse(t, pool, "https://bib.example.invalid")
			return rufeBestellTuer(srv.BestaetigungsLinkErneuern(), mitLink)
		}, http.StatusOK, 1},
	} {
		rec := s.aufruf()
		if rec.Code != s.status {
			t.Fatalf("%s: Status %d, erwartet %d: %s", s.name, rec.Code, s.status, rec.Body.String())
		}
		if n := signale("bestellstand"); n != s.signale {
			t.Errorf("%s: %d Signale, erwartet %d", s.name, n, s.signale)
		}
	}
}

// Das erneute Senden ändert die Bestellung auch dann, wenn es scheitert: Der Vermerk trägt danach den
// Zeitpunkt des neuen Versuchs. Wer keinen Auftrag bekommt, hat nichts geändert.
func TestBestellmailErneut_SignalNachJedemVersuch(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}
	bestellung, _ := bestellungMitPosition(t, srv, pool, "Versuch-Haendler")
	signale("bestellstand") // das Signal der angelegten Bestellung

	nimmtAn, _ := tuertest.FangeMailAb(t)
	lehntAb, _ := tuertest.FangeMailAbMit(t, smtptest.LehntNachrichtAb)
	for _, s := range []struct {
		name            string
		mail            *mailservice.Postausgang
		vermerk         bool
		status, signale int
	}{
		{"kein Mailserver", nil, true, http.StatusBadRequest, 1},
		{"Mailserver lehnt ab", lehntAb, true, http.StatusBadGateway, 1},
		{"gesendet", nimmtAn, true, http.StatusOK, 1},
		{"kein Versand offen", nimmtAn, false, http.StatusConflict, 0},
	} {
		srv.Mail = nil
		if s.mail != nil {
			srv.Mail = s.mail
		}
		if s.vermerk {
			vermerkeScheitern(t, pool, bestellung)
		}
		rec := rufeBestellTuer(srv.BestellmailErneutSenden(), bestellung)
		if rec.Code != s.status {
			t.Fatalf("%s: Status %d, erwartet %d: %s", s.name, rec.Code, s.status, rec.Body.String())
		}
		if n := signale("bestellstand"); n != s.signale {
			t.Errorf("%s: %d Signale, erwartet %d", s.name, n, s.signale)
		}
	}
}

// Lassen sich die Positionen nicht lesen, geht keine Mail hinaus. Der Vermerk steht dann weiter an der
// Bestellung; ohne ihn sähe sie aus wie versendet.
func TestBestellmailErneut_LesefehlerLaesstDenVermerkStehen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	ungestoert := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	bestellung, _ := bestellungMitPosition(t, ungestoert, pool, "Lesefehler-Haendler")
	vermerkeScheitern(t, pool, bestellung)

	gestoert := testweg.PoolMitLesefehler{Pool: pool, Muster: "FROM bestellungen_positionen p"}
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: gestoert}, Broker: broker}}
	rec := rufeBestellTuer(srv.BestellmailErneutSenden(), bestellung)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("Status %d, erwartet 500: %s", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, pool,
		`SELECT count(*) FROM bestellungen_verlauf WHERE id = $1 AND mail_gescheitert_am IS NOT NULL`, bestellung); n != 1 {
		t.Error("der Vermerk ist weg, obwohl keine Mail hinausging")
	}
	if n := signale("bestellstand"); n != 0 {
		t.Errorf("%d Signale, erwartet 0: Geändert hat sich nichts", n)
	}
}
