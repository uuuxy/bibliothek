package leser

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/testweg"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Dieselbe Person im Kollegium und in der Datei der LUSD: etwa ein Schüler, den die bisherige
// Bibliothekssoftware als Helfer führte. Die Übernahme trägt auch einem Kollegen das Geburtsdatum
// ein. Der Abgleich sieht nur Schüler und legt ihn an; scheiterte das an der Datenbank, bräche der
// Import mit allen anderen Schülern ab, nachdem die Vorschau nichts gemeldet hat.
func TestLUSDImport_PersonStehtAuchImKollegium(t *testing.T) {
	const datei = "vorname,nachname,klasse,geburtsdatum\nMara,Beispiel,9g1,2010-03-04\nNora,Neuling,5g2,2015-07-08\n"
	admin := &auth.Claims{KontoID: "00000000-0000-0000-0000-00000000a130", Rolle: auth.RolleAdmin}
	baue := func(t *testing.T) (*pgxpool.Pool, *Tueren) {
		t.Helper()
		pool := pgtest.Pool(t)
		testdaten.LeereBestandsdaten(t, pool)
		if _, err := pool.Exec(t.Context(), `
			INSERT INTO leser (barcode_id, art, vorname, nachname, geburtsdatum)
			VALUES ('L-MARA', 'praktikum', 'Mara', 'Beispiel', DATE '2010-03-04')`); err != nil {
			t.Fatalf("Kollegin anlegen: %v", err)
		}
		return pool, &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	}
	// erwarteBeide: Kollegin unverändert, Schülerin mit Klasse und Datum.
	erwarteBeide := func(t *testing.T, pool *pgxpool.Pool) {
		t.Helper()
		if n := zaehle(t, pool, "nachname = 'Beispiel' AND klasse = '09G1' AND geburtsdatum = '2010-03-04' AND NOT ist_abgaenger"); n != 1 {
			t.Errorf("%d Schülerinnen Mara Beispiel in der 09G1, erwartet 1", n)
		}
		var kollegen int
		if err := pool.QueryRow(t.Context(), `
			SELECT count(*) FROM leser WHERE art = 'praktikum' AND barcode_id = 'L-MARA' AND vorname = 'Mara' AND klasse IS NULL`).Scan(&kollegen); err != nil {
			t.Fatal(err)
		}
		if kollegen != 1 {
			t.Errorf("%d Kolleginnen Mara Beispiel, erwartet 1", kollegen)
		}
	}

	t.Run("sie kommt neu dazu", func(t *testing.T) {
		pool, srv := baue(t)
		if rec := sendeLUSDDatei(t, srv, admin, "/api/lusd/import", datei); rec.Code != http.StatusOK {
			t.Fatalf("Import = %d, erwartet 200: %s", rec.Code, rec.Body.String())
		}
		erwarteBeide(t, pool)
		if n := zaehle(t, pool, "nachname = 'Neuling'"); n != 1 {
			t.Errorf("%d Zeilen für das andere neue Kind, erwartet 1", n)
		}
	})
	t.Run("ihr Geburtsdatum wird nachgetragen", func(t *testing.T) {
		pool, srv := baue(t)
		testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Mara", Nachname: "Beispiel", Klasse: "09G1", Barcode: "S-MARA"})
		if rec := sendeLUSDDatei(t, srv, admin, "/api/lusd/import", datei); rec.Code != http.StatusOK {
			t.Fatalf("Import = %d, erwartet 200: %s", rec.Code, rec.Body.String())
		}
		erwarteBeide(t, pool)
	})
	t.Run("ihr Name wird über ein Paar berichtigt", func(t *testing.T) {
		pool, srv := baue(t)
		geb, eintritt := testdaten.Datum(2010, 3, 4), testdaten.Datum(2021, 8, 30)
		id := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Mara", Nachname: "Alt", Klasse: "09G1", Barcode: "S-MARA", Geburtsdatum: geb, SchulEintrittAm: eintritt})
		_, err := srv.berechneLUSDLauf(context.Background(), lusd.Datei{Modus: lusd.ModusName, Zeilen: []lusd.Zeile{umbZeile(2, "Mara", "Beispiel", "09G1", geb, eintritt)}},
			lusd.Lauf{Anwenden: true, MassenabgangBestaetigt: true, Umbenennungen: []lusd.UmbenennungWahl{{Zeile: 2, SchuelerID: id}}})
		if err != nil {
			t.Fatalf("Import: %v", err)
		}
		erwarteBeide(t, pool)
	})
	t.Run("sie wird von Hand als Schülerin angelegt", func(t *testing.T) {
		pool, srv := baue(t)
		if code, body := legeLeserUeberTuerAn(t, srv, `{"vorname":"Mara","nachname":"Beispiel","klasse":"09G1","geburtsdatum":"2010-03-04"}`); code != http.StatusCreated {
			t.Fatalf("Anlage = %d, erwartet 201: %s", code, strings.TrimSpace(body))
		}
		erwarteBeide(t, pool)
	})
}
