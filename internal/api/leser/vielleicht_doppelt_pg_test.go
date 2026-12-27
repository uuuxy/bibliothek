package leser

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/testweg"
	"bibliothek/internal/tuertest"
)

// „Vielleicht doppelt“ über seine beiden Routen. Welche Paare die Erkennung bildet, prüft
// internal/lusd/doppelt_test.go ohne Datenbank; hier steht, was die Datenbank dazutut: der
// ältere Datensatz vorn, ein Nein, das bleibt, und ein Paar, das mit seinem Leser fällt.

// vdHole ruft GET /api/schueler/vielleicht-doppelt.
func vdHole(t *testing.T, srv *Tueren, benutzerID string) []lusd.DoppeltPaar {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/schueler/vielleicht-doppelt", nil)
	rec := httptest.NewRecorder()
	srv.VielleichtDoppelt()(rec, tuertest.AlsKonto(req, benutzerID))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET: Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	if strings.TrimSpace(rec.Body.String()) == "null" {
		t.Fatal("GET: Antwort null, erwartet eine Liste")
	}
	var paare []lusd.DoppeltPaar
	if err := json.Unmarshal(rec.Body.Bytes(), &paare); err != nil {
		t.Fatalf("GET: Antwort nicht lesbar: %v (%s)", err, rec.Body.String())
	}
	return paare
}

// vdNein ruft POST /api/schueler/nicht-doppelt.
func vdNein(t *testing.T, srv *Tueren, benutzerID, rumpf string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/schueler/nicht-doppelt", strings.NewReader(rumpf))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.NichtDoppelt()(rec, tuertest.AlsKonto(req, benutzerID))
	return rec
}

func vdRumpf(ids ...string) string {
	return `{"leser_ids":["` + strings.Join(ids, `","`) + `"]}`
}

func TestVielleichtDoppelt_AelterVornUndNeinBleibt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeBearbeiterAn(t, pool)

	// Lena heißt seit dem letzten Import anders, und niemand hat das Paar bestätigt. Der neue
	// Datensatz wird zuerst angelegt; vorn stehen muss trotzdem der, den es länger gibt.
	neu := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Lena", Nachname: "Schmitt", Klasse: "07B", Barcode: "VD-2", Geburtsdatum: testdaten.Datum(2013, 3, 14)})
	alt := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Lena", Nachname: "Schmidt", Klasse: "07B", Barcode: "VD-1", Geburtsdatum: testdaten.Datum(2013, 3, 14), IstAbgaenger: true})
	testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Mia", Nachname: "Krüger", Klasse: "05A", Barcode: "VD-3", Geburtsdatum: testdaten.Datum(2015, 1, 1)})
	if _, err := pool.Exec(context.Background(), `UPDATE leser SET erstellt_am = now() - interval '2 years' WHERE id = $1`, alt); err != nil {
		t.Fatalf("Alter setzen: %v", err)
	}

	paare := vdHole(t, srv, admin)
	if len(paare) != 1 || paare[0].A.ID != alt || paare[0].B.ID != neu {
		t.Fatalf("Paare %+v, erwartet eins mit VD-1 vor VD-2", paare)
	}
	if a := paare[0].A; a.BarcodeID != "VD-1" || a.Nachname != "Schmidt" || !a.IstAbgaenger || a.Geburtsdatum == nil {
		t.Errorf("A = %+v, erwartet Ausweis, Name, Geburtsdatum und „ehemalig“ für die Karte", a)
	}

	// Das Nein in umgekehrter Reihenfolge und zweimal: eine Zeile, und das Paar kommt nicht wieder.
	for range 2 {
		if rec := vdNein(t, srv, admin, vdRumpf(neu, alt)); rec.Code != http.StatusNoContent {
			t.Fatalf("Nein: Status %d, erwartet 204: %s", rec.Code, rec.Body.String())
		}
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM leser_nicht_doppelt`); n != 1 {
		t.Errorf("%d Zeilen in leser_nicht_doppelt, erwartet 1", n)
	}
	if paare := vdHole(t, srv, admin); len(paare) != 0 {
		t.Errorf("nach dem Nein noch %d Paare, erwartet keins", len(paare))
	}
}

// Wer von Hand angelegt ist, trägt die Hausnummer in einem eigenen Feld; die LUSD führt sie meist hinter
// der Straße. Hier hält allein die Anschrift das Paar: Geburtsdatum und Klasse sind vertippt.
func TestVielleichtDoppelt_HausnummerImEigenenFeld(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeBearbeiterAn(t, pool)
	vonHand := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Nils", Nachname: "Wolf", Klasse: "05A", Barcode: "VD-H1", Geburtsdatum: testdaten.Datum(2012, 5, 6)})
	ausLUSD := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Nils", Nachname: "Wolf", Klasse: "08B", Barcode: "VD-H2", Geburtsdatum: testdaten.Datum(2012, 6, 5)})
	if _, err := pool.Exec(context.Background(), `UPDATE schueler SET lusd_bestaetigt_am = NULL WHERE id = $1`, vonHand); err != nil {
		t.Fatal(err)
	}

	for _, fall := range []struct {
		nummer string
		paare  int
	}{{"12", 1}, {"14", 0}} {
		for id, anschrift := range map[string][2]string{vonHand: {"Musterweg", fall.nummer}, ausLUSD: {"Musterweg 12", ""}} {
			if _, err := pool.Exec(context.Background(), `UPDATE schueler SET strasse = $2, hausnummer = NULLIF($3, ''), plz = '12345' WHERE id = $1`,
				id, anschrift[0], anschrift[1]); err != nil {
				t.Fatal(err)
			}
		}
		if paare := vdHole(t, srv, admin); len(paare) != fall.paare {
			t.Errorf("Musterweg und %s gegen „Musterweg 12“: %d Paare, erwartet %d", fall.nummer, len(paare), fall.paare)
		}
	}
}

func TestNichtDoppelt_AbweisungNenntDenGrund(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeBearbeiterAn(t, pool)
	a := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ida", Nachname: "Berg", Klasse: "08A", Barcode: "VD-A", Geburtsdatum: testdaten.Datum(2012, 6, 1)})
	b := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ole", Nachname: "Berg", Klasse: "08A", Barcode: "VD-B", Geburtsdatum: testdaten.Datum(2012, 6, 1)})
	const unbekannt = "0b5e9c1e-0000-4000-8000-000000000000"

	for _, f := range []struct {
		name, rumpf, meldung string
		status               int
	}{
		{"eine Kennung", vdRumpf(a), "zweier Leser", http.StatusBadRequest},
		{"drei Kennungen", vdRumpf(a, b, unbekannt), "zweier Leser", http.StatusBadRequest},
		{"keine Kennung", vdRumpf(a, "Berg"), "zweier Leser", http.StatusBadRequest},
		{"zweimal derselbe", vdRumpf(a, a), "derselbe Mensch", http.StatusBadRequest},
		{"Großbuchstaben", vdRumpf(a, strings.ToUpper(b)), "zweier Leser", http.StatusBadRequest},
		{"unbekannter Leser", vdRumpf(a, unbekannt), "nicht gefunden", http.StatusNotFound},
	} {
		t.Run(f.name, func(t *testing.T) {
			rec := vdNein(t, srv, admin, f.rumpf)
			if rec.Code != f.status || !strings.Contains(rec.Body.String(), f.meldung) {
				t.Errorf("Status %d %s, erwartet %d mit „%s“", rec.Code, rec.Body.String(), f.status, f.meldung)
			}
		})
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM leser_nicht_doppelt`); n != 0 {
		t.Errorf("%d Zeilen nach lauter Abweisungen, erwartet keine", n)
	}
}

// Das Zusammenführen nimmt kein Nein mit: Das Paar fällt mit der Quelle (ON DELETE CASCADE). Ein
// Fremdschlüssel ohne CASCADE ließe das Zusammenführen scheitern.
func TestVielleichtDoppelt_ZusammenfuehrenNimmtDasPaarMit(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeBearbeiterAn(t, pool)
	anderer := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ben", Nachname: "Ahrens", Klasse: "07C", Barcode: "VD-X", Geburtsdatum: testdaten.Datum(2013, 11, 12)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ben", Nachname: "Arens", Klasse: "07C", Barcode: "VD-Q", Geburtsdatum: testdaten.Datum(2013, 11, 12)})
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Benjamin", Nachname: "Arens", Klasse: "06C", Barcode: "VD-Z", Geburtsdatum: testdaten.Datum(2013, 11, 12), IstAbgaenger: true})

	if rec := vdNein(t, srv, admin, vdRumpf(anderer, quelle)); rec.Code != http.StatusNoContent {
		t.Fatalf("Nein: Status %d: %s", rec.Code, rec.Body.String())
	}
	if rec := zusammenfuehrenUeberRoute(t, srv, pool, admin, ziel, zrRumpf(quelle)); rec.Code != http.StatusOK {
		t.Fatalf("Zusammenführen: Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM leser_nicht_doppelt`); n != 0 {
		t.Errorf("%d Zeilen nach dem Zusammenführen, erwartet keine", n)
	}
}
