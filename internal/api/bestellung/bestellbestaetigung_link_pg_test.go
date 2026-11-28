package bestellung

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/bestelllink"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Der Bestätigungs-Link ist der einzige schreibende Zugang ohne Anmeldung. Diese Tests
// gehen ihn am echten Postgres durch — vom Token bis zum zweiten Klick.

// bestellungMitToken legt eine Bestellung samt Link-Token an und liefert den Klartext.
func bestellungMitToken(t *testing.T, pool *pgxpool.Pool, lieferantID string, gueltigTage int) (bestellungID, token string) {
	t.Helper()
	token, hash, err := bestelllink.ErzeugeToken()
	if err != nil {
		t.Fatalf("Token erzeugen: %v", err)
	}
	err = pool.QueryRow(context.Background(), `
		INSERT INTO bestellungen_verlauf
			(lieferant_id, lieferant_name, lieferant_email, kundennummer, anzahl_exemplare,
			 bestaetigungs_token_hash, token_gueltig_bis)
		VALUES ($1, 'Musterbuch', 'musterbuch@example.invalid', 'K-1', 2, $2, now() + make_interval(days => $3))
		RETURNING id
	`, lieferantID, hash, gueltigTage).Scan(&bestellungID)
	if err != nil {
		t.Fatalf("Bestellung mit Token anlegen: %v", err)
	}
	return bestellungID, token
}

func holeOeffentlicheBestellung(srv *Tueren, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/public/bestellung/"+token, nil)
	req.SetPathValue("token", token)
	rec := httptest.NewRecorder()
	srv.OeffentlicheBestellung().ServeHTTP(rec, req)
	return rec
}

func bestaetigeUeberLink(srv *Tueren, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/public/bestellung/"+token+"/bestaetigen", strings.NewReader(body))
	req.SetPathValue("token", token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.OeffentlichBestaetigen().ServeHTTP(rec, req)
	return rec
}

// Der Regelweg: Lieferant öffnet den Link, sieht seine Bestellung, bestätigt einmal —
// und die Bibliothek sieht in der Historie, dass ER es war und nicht jemand im Haus.
func TestOeffentlicheBestaetigung_Regelweg(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch", true)
	bestellungID, token := bestellungMitToken(t, pool, lieferant, bestelllink.TageVorgabe)

	rec := holeOeffentlicheBestellung(srv, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET Status = %d, erwartet 200, Rumpf: %s", rec.Code, rec.Body.String())
	}
	var ansicht oeffentlicheBestellung
	if err := json.Unmarshal(rec.Body.Bytes(), &ansicht); err != nil {
		t.Fatalf("Antwort lesen: %v", err)
	}
	if ansicht.LieferantName != "Musterbuch" || ansicht.BestaetigtAm != nil {
		t.Fatalf("Ansicht = %+v, erwartet Musterbuch und unbestätigt", ansicht)
	}

	if rec := bestaetigeUeberLink(srv, token, `{"etiketten_groesse":"gross"}`); rec.Code != http.StatusOK {
		t.Fatalf("POST Status = %d, erwartet 200, Rumpf: %s", rec.Code, rec.Body.String())
	}

	var durch, groesse string
	var bestaetigt bool
	err := pool.QueryRow(ctx, `
		SELECT bestaetigt_am IS NOT NULL, coalesce(bestaetigt_durch, ''), coalesce(etiketten_groesse, '')
		FROM bestellungen_verlauf WHERE id = $1
	`, bestellungID).Scan(&bestaetigt, &durch, &groesse)
	if err != nil {
		t.Fatalf("Zustand lesen: %v", err)
	}
	if !bestaetigt || durch != "lieferant" || groesse != "gross" {
		t.Fatalf("bestaetigt=%v durch=%q groesse=%q — erwartet true/lieferant/gross", bestaetigt, durch, groesse)
	}
}

// Zweimal bestätigen darf nicht zweimal gelten: Der Lieferant klickt doppelt, oder er
// bestätigt, während jemand im Haus dasselbe nachträgt. Genau einer gewinnt.
func TestOeffentlicheBestaetigung_ZweiterKlickIstKonflikt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch", true)
	_, token := bestellungMitToken(t, pool, lieferant, bestelllink.TageVorgabe)

	if rec := bestaetigeUeberLink(srv, token, `{}`); rec.Code != http.StatusOK {
		t.Fatalf("erster POST = %d, erwartet 200", rec.Code)
	}
	rec := bestaetigeUeberLink(srv, token, `{}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("zweiter POST = %d, erwartet 409, Rumpf: %s", rec.Code, rec.Body.String())
	}
}

// Abgelaufen und erfunden sehen von außen gleich aus — sonst verriete die Antwort,
// dass ein geratener Token einmal echt war.
func TestOeffentlicheBestaetigung_AbgelaufenUndUnbekannt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch", true)
	_, abgelaufen := bestellungMitToken(t, pool, lieferant, -1)

	faelle := map[string]string{
		"abgelaufen": abgelaufen,
		"unbekannt":  "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
	}
	for name, token := range faelle {
		t.Run(name, func(t *testing.T) {
			if rec := holeOeffentlicheBestellung(srv, token); rec.Code != http.StatusNotFound {
				t.Fatalf("GET = %d, erwartet 404", rec.Code)
			}
			if rec := bestaetigeUeberLink(srv, token, `{}`); rec.Code != http.StatusNotFound {
				t.Fatalf("POST = %d, erwartet 404", rec.Code)
			}
		})
	}
}

// Ein neuer Link tötet den alten. Das ist der Zweck des Knopfes in der Historie: Ging
// die Mail an die falsche Adresse, darf der verschickte Link nicht weiterleben.
func TestNeuerLinkEntwertetDenAlten(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch", true)
	bestellungID, alterToken := bestellungMitToken(t, pool, lieferant, bestelllink.TageVorgabe)

	if _, err := pool.Exec(ctx,
		`INSERT INTO system_einstellungen (schluessel, wert) VALUES ('oeffentliche_adresse', 'https://bib.example.invalid')
		 ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`); err != nil {
		t.Fatalf("Einstellung setzen: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/api/bestellungen/"+bestellungID+"/bestaetigungs-link", nil)
	req.SetPathValue("id", bestellungID)
	rec := httptest.NewRecorder()
	srv.BestaetigungsLinkErneuern().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, erwartet 200, Rumpf: %s", rec.Code, rec.Body.String())
	}

	var antwort struct {
		Link string `json:"link"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort lesen: %v", err)
	}
	if !strings.HasPrefix(antwort.Link, "https://bib.example.invalid/bestellung/") {
		t.Fatalf("Link = %q — erwartet Adresse aus den Einstellungen", antwort.Link)
	}

	if rec := holeOeffentlicheBestellung(srv, alterToken); rec.Code != http.StatusNotFound {
		t.Fatalf("alter Token = %d, erwartet 404 (er muss tot sein)", rec.Code)
	}
	neuerToken := strings.TrimPrefix(antwort.Link, "https://bib.example.invalid/bestellung/")
	if rec := holeOeffentlicheBestellung(srv, neuerToken); rec.Code != http.StatusOK {
		t.Fatalf("neuer Token = %d, erwartet 200", rec.Code)
	}
}

// Ein Feld aus lauter Leerzeichen ist keine öffentliche Adresse: „Neuen Link erzeugen" lehnt
// ab, und der alte Link gilt weiter. Ein neuer Token ohne Adresse entwertete den Link, den der
// Lieferant hat, und die Antwort trüge einen leeren.
func TestNeuerLink_AdresseAusLeerzeichenLaesstDenAltenLinkGelten(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch", true)
	bestellungID, alterToken := bestellungMitToken(t, pool, lieferant, bestelllink.TageVorgabe)
	testdaten.SetzeOeffentlicheAdresse(t, pool, "   ")
	t.Cleanup(func() { testdaten.SetzeOeffentlicheAdresse(t, pool, "") })

	req := httptest.NewRequest(http.MethodPut, "/api/bestellungen/"+bestellungID+"/bestaetigungs-link", nil)
	req.SetPathValue("id", bestellungID)
	rec := httptest.NewRecorder()
	srv.BestaetigungsLinkErneuern().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "keine öffentliche Adresse") {
		t.Errorf("Status %d, erwartet 400 mit dem Hinweis auf die fehlende Adresse: %s", rec.Code, rec.Body.String())
	}
	if rec := holeOeffentlicheBestellung(srv, alterToken); rec.Code != http.StatusOK {
		t.Errorf("der alte Link antwortet mit %d, erwartet 200: Er gilt weiter, solange kein neuer entsteht", rec.Code)
	}
}

// „Neuen Link erzeugen" gibt es nur für eine Bestellung im Bestätigungsweg. Eine unbekannte
// Kennung ist ein 404, eine Bestellung ohne Bestätigungsschritt ein 400, und keine von beiden
// bekommt einen Token: Ein Link zu einer solchen Bestellung böte dem Händler eine Bestätigung an,
// die niemand erwartet.
func TestNeuerLink_NurImBestaetigungsweg(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	testdaten.SetzeOeffentlicheAdresse(t, pool, "https://bib.example.invalid")
	t.Cleanup(func() { testdaten.SetzeOeffentlicheAdresse(t, pool, "") })
	ohneSchritt := testdaten.LegeBestellungOhneTopfAn(t, pool, "Ohne Bestätigungsschritt", nil)

	for _, f := range []struct {
		name, id string
		status   int
		meldung  string
	}{
		{"unbekannte Kennung", "00000000-0000-0000-0000-00000000dead", http.StatusNotFound, "Bestellung nicht gefunden"},
		{"ohne Bestätigungsschritt", ohneSchritt, http.StatusBadRequest, "Diese Bestellung hat keinen Bestätigungsschritt"},
	} {
		req := httptest.NewRequest(http.MethodPut, "/api/bestellungen/"+f.id+"/bestaetigungs-link", nil)
		req.SetPathValue("id", f.id)
		rec := httptest.NewRecorder()
		srv.BestaetigungsLinkErneuern().ServeHTTP(rec, req)
		if rec.Code != f.status || tuertest.Fehlermeldung(t, rec) != f.meldung {
			t.Errorf("%s: Status %d, erwartet %d mit %q: %s", f.name, rec.Code, f.status, f.meldung, rec.Body.String())
		}
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM bestellungen_verlauf WHERE id = $1 AND bestaetigungs_token_hash IS NOT NULL`, ohneSchritt); n != 0 {
		t.Errorf("die Bestellung ohne Bestätigungsschritt hat einen Token bekommen")
	}
}
