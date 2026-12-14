package bestellung

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/bestelllink"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Das Signal folgt dem Eintrag: Es kommt über den Link wie beim Nachtrag von Hand, und es bleibt
// aus, wo nichts geschrieben wurde. Sonst holten alle offenen Fenster bei einem Doppelklick des
// Händlers oder einem abgewiesenen Aufruf ihre Listen neu.
func TestBestaetigung_SignalNurNachDemEintrag(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}

	haupt := testdaten.LegeLieferantAn(t, pool, "Musterbuch", true)
	_, token := bestellungMitToken(t, pool, haupt, bestelllink.TageVorgabe)
	_, abgelaufen := bestellungMitToken(t, pool, haupt, -1)
	vonHand := bestellungFuerLieferant(t, pool, haupt)
	ohneSchritt := bestellungFuerLieferant(t, pool, testdaten.LegeLieferantAn(t, pool, "Normalhaendler", false))

	const klein = `{"etiketten_groesse":"klein"}`
	for _, s := range []struct {
		name            string
		aufruf          func() *httptest.ResponseRecorder
		status, signale int
	}{
		{"Link: unbekannte Größe", func() *httptest.ResponseRecorder {
			return bestaetigeUeberLink(srv, token, `{"etiketten_groesse":"riesig"}`)
		}, http.StatusBadRequest, 0},
		{"Link: abgelaufen", func() *httptest.ResponseRecorder {
			return bestaetigeUeberLink(srv, abgelaufen, `{}`)
		}, http.StatusNotFound, 0},
		{"Link: erster Klick", func() *httptest.ResponseRecorder {
			return bestaetigeUeberLink(srv, token, `{}`)
		}, http.StatusOK, 1},
		{"Link: zweiter Klick", func() *httptest.ResponseRecorder {
			return bestaetigeUeberLink(srv, token, `{}`)
		}, http.StatusConflict, 0},
		{"von Hand: ohne Größe", func() *httptest.ResponseRecorder {
			return bestaetigeVonHand(srv, vonHand, `{}`)
		}, http.StatusBadRequest, 0},
		{"von Hand: ohne Bestätigungsschritt", func() *httptest.ResponseRecorder {
			return bestaetigeVonHand(srv, ohneSchritt, klein)
		}, http.StatusBadRequest, 0},
		{"von Hand: Nachtrag", func() *httptest.ResponseRecorder {
			return bestaetigeVonHand(srv, vonHand, klein)
		}, http.StatusOK, 1},
		{"von Hand: schon bestätigt", func() *httptest.ResponseRecorder {
			return bestaetigeVonHand(srv, vonHand, klein)
		}, http.StatusConflict, 0},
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

// Scheitert das Schreiben, meldet die Antwort bereits=false. Ein Signal schickte dann alle
// Fenster auf den alten Stand zurück.
func TestBestaetigung_KeinSignalWennDasSchreibenScheitert(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}

	bestellung, _ := bestellungMitToken(t, pool, testdaten.LegeLieferantAn(t, pool, "Musterbuch", true), bestelllink.TageVorgabe)
	abgebrochen, abbrechen := context.WithCancel(context.Background())
	abbrechen()

	if _, err := srv.bestaetigeBestellung(abgebrochen, bestellung, "", "", "lieferant"); err == nil {
		t.Fatal("bestaetigeBestellung mit abgebrochenem Kontext: kein Fehler")
	}
	if n := signale("bestellstand"); n != 0 {
		t.Errorf("%d Signale nach dem gescheiterten Schreiben, erwartet 0", n)
	}
}

// Eine eingebuchte Lieferung fällt an den übrigen Arbeitsplätzen aus der Liste. Wo nichts eingebucht ist,
// bleibt das Signal aus.
func TestWareneingang_SignalNurNachDemEinbuchen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}

	exemplar := testdaten.LegeExemplarImZulaufAn(t, pool, testdaten.LegeTitelAn(t, pool, "Signal-Titel"), "SIG-1")
	for _, s := range []struct {
		name, rumpf     string
		status, signale int
	}{
		{"ohne Exemplare", `{"exemplar_ids":[]}`, http.StatusBadRequest, 0},
		{"eingebucht", `{"exemplar_ids":["` + exemplar + `"]}`, http.StatusOK, 1},
		{"schon eingebucht", `{"exemplar_ids":["` + exemplar + `"]}`, http.StatusNotFound, 0},
	} {
		rec := httptest.NewRecorder()
		srv.WareneingangBuchen()(rec, httptest.NewRequest(http.MethodPost, "/api/bestellungen/bulk-receive", strings.NewReader(s.rumpf)))
		if rec.Code != s.status {
			t.Fatalf("%s: Status %d, erwartet %d: %s", s.name, rec.Code, s.status, rec.Body.String())
		}
		if n := signale("bestellstand"); n != s.signale {
			t.Errorf("%s: %d Signale, erwartet %d", s.name, n, s.signale)
		}
	}
}

// Eine neue Bestellung steht sofort im Wareneingang der übrigen Arbeitsplätze; eine abgewiesene ruft nicht.
func TestBestellung_SignalNurNachDemAnlegen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}
	lieferant, titel := testdaten.LegeLieferantAn(t, pool, "Signalbuch", false), testdaten.LegeTitelAn(t, pool, "Signal-Titel")

	if rec := bestelleMitTopf(t, srv, lieferant, titel, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("ohne Topf: Status %d, erwartet 400", rec.Code)
	}
	if n := signale("bestellstand"); n != 0 {
		t.Errorf("abgewiesene Bestellung: %d Signale, erwartet 0", n)
	}
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)
	if rec := bestelleMitTopf(t, srv, lieferant, titel, "land"); rec.Code != http.StatusOK {
		t.Fatalf("Bestellung: Status %d: %s", rec.Code, rec.Body.String())
	}
	if n := signale("bestellstand"); n != 2 {
		t.Errorf("neue Bestellung: %d Signale, erwartet 2: gespeichert, und mit dem Stand der Mail", n)
	}
}
