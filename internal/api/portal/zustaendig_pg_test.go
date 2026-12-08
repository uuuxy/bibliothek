package portal

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// sitzungVon setzt das angemeldete Konto in die Anfrage, wie es die Prüfung der Sitzung tut.
func sitzungVon(req *http.Request, kontoID string) *http.Request {
	return req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, &auth.Claims{KontoID: kontoID}))
}

// Die Bücherei sieht nur ihren Bestand: Liste, Zahl am Menüpunkt und Erledigen der
// Klassensatz-Reservierungen und Meldungen folgen „Zuständig für“ am Konto (Migration 200).
// Was zu keinem Bereich gehört, sieht jedes Konto.
func TestZustaendigkeit_ListeZahlUndErledigen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	srv.Mail = versandAntwortet(nil)

	buecherei := legeZustaendigesKontoAn(t, pool, "zust-buecherei@test.invalid", "{buecherei}")
	oberstufe := legeZustaendigesKontoAn(t, pool, "zust-oberstufe@test.invalid", "{oberstufe}")
	lehrkraft := testdaten.LegeKollegiumskontoAn(t, pool, "zust-lehrkraft@test.invalid")

	roman := legeTitelImBereichAn(t, pool, "Zust Roman", false, "NULL", "NULL")
	leistungskurs := legeTitelImBereichAn(t, pool, "Zust Leistungskurs", true, "11", "13")
	mathe := legeTitelImBereichAn(t, pool, "Zust Mathe 7", true, "7", "7")
	atlas := legeTitelImBereichAn(t, pool, "Zust Atlas", true, "NULL", "NULL")
	uebergreifend := legeTitelImBereichAn(t, pool, "Zust Lektüre 9 bis 12", true, "9", "12")
	reservierung := map[string]string{}
	for titel, id := range map[string]string{"Zust Roman": roman, "Zust Leistungskurs": leistungskurs,
		"Zust Mathe 7": mathe, "Zust Atlas": atlas, "Zust Lektüre 9 bis 12": uebergreifend} {
		reservierung[titel] = legeReservierungAn(t, pool, id, lehrkraft, "08A")
	}
	meldung := map[string]string{
		"Zust Roman":         legeMeldungAn(t, pool, "Zust Roman", roman, lehrkraft),
		"Zust Leistungskurs": legeMeldungAn(t, pool, "Zust Leistungskurs", leistungskurs, lehrkraft),
		"Zust ohne Buch":     legeMeldungAn(t, pool, "Zust ohne Buch", "", lehrkraft),
	}

	t.Run("Klassensätze", func(t *testing.T) {
		for _, fall := range []struct {
			konto  string
			sieht  []string
			anzahl int
		}{
			{buecherei, []string{"Zust Atlas", "Zust Lektüre 9 bis 12", "Zust Roman"}, 3},
			{oberstufe, []string{"Zust Atlas", "Zust Leistungskurs", "Zust Lektüre 9 bis 12"}, 3},
		} {
			if got := titelDerListe(t, srv.KlassensatzReservierungen(), "/api/reservierungen/klassensatz", fall.konto, "titel_name"); !slices.Equal(got, fall.sieht) {
				t.Errorf("Liste = %v, erwartet %v", got, fall.sieht)
			}
			if got := anzahlDerTuer(t, srv.KlassensatzReservierungenAnzahl(), fall.konto); got != fall.anzahl {
				t.Errorf("Anzahl = %d, erwartet %d", got, fall.anzahl)
			}
		}
		pfad := "/api/reservierungen/klassensatz/{id}/erledigen"
		erledige(t, srv.KlassensatzReservierungErledigen(), pfad, reservierung["Zust Leistungskurs"], buecherei, http.StatusForbidden)
		erledige(t, srv.KlassensatzReservierungErledigen(), pfad, reservierung["Zust Leistungskurs"], oberstufe, http.StatusOK)
		erledige(t, srv.KlassensatzReservierungErledigen(), pfad, reservierung["Zust Atlas"], buecherei, http.StatusOK)
	})

	t.Run("Meldungen", func(t *testing.T) {
		got := titelDerListe(t, srv.OffeneAnliegen(), "/api/anliegen/offen", buecherei, "titel_text")
		if want := []string{"Zust Roman", "Zust ohne Buch"}; !slices.Equal(got, want) {
			t.Errorf("Liste der Bücherei = %v, erwartet %v", got, want)
		}
		if n := anzahlDerTuer(t, srv.OffeneAnliegenAnzahl(), buecherei); n != 2 {
			t.Errorf("Anzahl der Bücherei = %d, erwartet 2", n)
		}
		pfad := "/api/anliegen/{id}/erledigen"
		erledige(t, srv.AnliegenErledigen(), pfad, meldung["Zust Leistungskurs"], buecherei, http.StatusForbidden)
		erledige(t, srv.AnliegenErledigen(), pfad, meldung["Zust ohne Buch"], oberstufe, http.StatusOK)
		erledige(t, srv.AnliegenErledigen(), pfad, meldung["Zust Leistungskurs"], oberstufe, http.StatusOK)
	})
}

// legeZustaendigesKontoAn legt ein Konto an, das nur für die genannten Bereiche zuständig ist.
func legeZustaendigesKontoAn(t *testing.T, pool *pgxpool.Pool, email, bereiche string) string {
	t.Helper()
	id := testdaten.LegeKollegiumskontoAn(t, pool, email)
	if _, err := pool.Exec(context.Background(), `UPDATE benutzer SET zustaendig = $1 WHERE id = $2`, bereiche, id); err != nil {
		t.Fatalf("Zuständigkeit setzen: %v", err)
	}
	return id
}

// legeTitelImBereichAn legt einen Titel an; von und bis sind SQL (eine Zahl oder NULL).
func legeTitelImBereichAn(t *testing.T, pool *pgxpool.Pool, name string, lernmittel bool, von, bis string) string {
	t.Helper()
	id := testdaten.LegeTitelAn(t, pool, name)
	if _, err := pool.Exec(context.Background(), `UPDATE buecher_titel
		SET ist_lernmittel = $1, jahrgang_von = `+von+`, jahrgang_bis = `+bis+` WHERE id = $2`, lernmittel, id); err != nil {
		t.Fatalf("Bereich von %s setzen: %v", name, err)
	}
	return id
}

// legeMeldungAn legt eine offene Meldung an; titelID leer heißt ohne Buch aus dem Katalog.
func legeMeldungAn(t *testing.T, pool *pgxpool.Pool, text, titelID, kontoID string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO lehrer_anliegen (art, titel_text, titel_id, kommentar, angefordert_von)
		VALUES ('meldung', $1, NULLIF($2, '')::uuid, 'stimmt nicht', $3) RETURNING id`,
		text, titelID, kontoID).Scan(&id); err != nil {
		t.Fatalf("Meldung %s anlegen: %v", text, err)
	}
	return id
}

// titelDerListe ruft eine Liste mit der Sitzung des Kontos und liefert die Titel der offenen
// Einträge, die mit „Zust“ beginnen, sortiert.
func titelDerListe(t *testing.T, tuer http.HandlerFunc, pfad, kontoID, feld string) []string {
	t.Helper()
	rec := httptest.NewRecorder()
	tuer(rec, sitzungVon(httptest.NewRequest(http.MethodGet, pfad, nil), kontoID))
	var liste []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &liste); err != nil {
		t.Fatalf("%s: HTTP %d, unlesbar: %v / %s", pfad, rec.Code, err, rec.Body.String())
	}
	titel := []string{}
	for _, eintrag := range liste {
		name, ok := eintrag[feld].(string)
		if !ok || !strings.HasPrefix(name, "Zust") {
			continue
		}
		if erledigt, ok := eintrag["erledigt"].(bool); ok && erledigt {
			continue
		}
		titel = append(titel, name)
	}
	slices.Sort(titel)
	return titel
}

// anzahlDerTuer ruft eine Zahl-Tür mit der Sitzung des Kontos.
func anzahlDerTuer(t *testing.T, tuer http.HandlerFunc, kontoID string) int {
	t.Helper()
	rec := httptest.NewRecorder()
	tuer(rec, sitzungVon(httptest.NewRequest(http.MethodGet, "/anzahl", nil), kontoID))
	var antwort struct {
		Anzahl int `json:"anzahl"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Anzahl: HTTP %d, unlesbar: %v / %s", rec.Code, err, rec.Body.String())
	}
	return antwort.Anzahl
}

// erledige ruft eine Erledigen-Tür mit der Sitzung des Kontos. Eine Ablehnung nennt den Weg zur
// Abhilfe, und der Eintrag bleibt offen: Ein zweiter Versuch des zuständigen Kontos gelingt.
func erledige(t *testing.T, tuer http.HandlerFunc, pfad, id, kontoID string, erwartet int) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, strings.Replace(pfad, "{id}", id, 1), strings.NewReader(`{"notiz":""}`))
	req.SetPathValue("id", id)
	rec := httptest.NewRecorder()
	tuer(rec, sitzungVon(req, kontoID))
	if rec.Code != erwartet {
		t.Fatalf("%s: HTTP %d, erwartet %d — %s", pfad, rec.Code, erwartet, rec.Body.String())
	}
	var antwort struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("%s: Antwort unlesbar: %v", pfad, err)
	}
	if erwartet == http.StatusForbidden && !strings.Contains(antwort.Error, "unter Benutzer & Rechte") {
		t.Errorf("%s: Ablehnung ohne Weg zur Abhilfe: %q", pfad, antwort.Error)
	}
}
