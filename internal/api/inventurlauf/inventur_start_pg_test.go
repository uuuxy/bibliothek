package inventurlauf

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
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Der Inventurstart über seine Route. Bereichsbedingung und Überschneidung prüft
// internal/repository/inventur_*_test.go; hier steht, was die Route dazutut: Sie leitet aus der
// Anfrage Bereich und Bezeichnung ab, nennt die erwartete Zahl und beantwortet einen
// belegten Bereich mit 409. Die Oberfläche zeigt Bezeichnung und Zahl aus dieser Antwort.

// inventurStarten ruft POST /api/inventur/start.
func inventurStarten(t *testing.T, srv *Tueren, benutzerID, rumpf string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/inventur/start", strings.NewReader(rumpf))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.InventurStarten()(rec, tuertest.AlsKonto(req, benutzerID))
	return rec
}

// inventurGestartet verlangt eine 200 und liefert die Antwort.
func inventurGestartet(t *testing.T, rec *httptest.ResponseRecorder) startAntwort {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	var antwort startAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort nicht lesbar: %v (%s)", err, rec.Body.String())
	}
	if antwort.LaufID == "" {
		t.Fatalf("Antwort ohne Kennung der Inventur: %s", rec.Body.String())
	}
	return antwort
}

// inventurFach trägt das Fach in die Systematik ein, auf die das Fach eines Titels
// verweist, und nimmt es am Ende wieder heraus.
func inventurFach(t *testing.T, pool *pgxpool.Pool, fach string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES (left($1::text, 50), $1::text)`, fach); err != nil {
		t.Fatalf("Fach %q eintragen: %v", fach, err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `UPDATE buecher_titel SET subject = NULL WHERE subject = $1`, fach)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM systematik_kategorien WHERE bezeichnung = $1`, fach)
	})
}

// inventurTitel legt einen Titel mit Signatur, Fach und Jahrgangsbereich samt Exemplaren
// an; ein leeres Fach bleibt ohne Eintrag.
func inventurTitel(t *testing.T, pool *pgxpool.Pool, signatur, fach string, von, bis int, barcodes ...string) {
	t.Helper()
	var titelID string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO buecher_titel (titel, signatur, subject, jahrgang_von, jahrgang_bis)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5) RETURNING id`,
		"Titel "+signatur, signatur, fach, von, bis).Scan(&titelID); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}
	for _, b := range barcodes {
		testdaten.LegeExemplarAn(t, pool, titelID, b, true, "")
	}
}

func offeneInventuren(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	return pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM inventur_sessions WHERE abgeschlossen_am IS NULL`)
}

// Erwartet wird, was im Regal stehen kann: nicht das verliehene, das ausgesonderte und
// das gesperrte Exemplar. Die Inventur trägt den Benutzer, der sie gestartet hat.
func TestInventurStarten_GesamtbestandZaehltWasImRegalStehenKann(t *testing.T) {
	pool := pgtest.Pool(t)
	leereInventur(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeBearbeiterAn(t, pool)
	ctx := context.Background()

	titelID := testdaten.LegeTitelMitSignaturAn(t, pool, "Lesebuch 5", "BIB Deu 5 KRÜ")
	testdaten.LegeExemplarAn(t, pool, titelID, "IS-1", true, "")
	testdaten.LegeExemplarAn(t, pool, titelID, "IS-2", true, "")
	testdaten.LegeExemplarAn(t, pool, titelID, "IS-GESPERRT", false, "")
	ausgesondert := testdaten.LegeExemplarAn(t, pool, titelID, "IS-WEG", true, "")
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'AUSSORTIERT' WHERE id = $1`, ausgesondert); err != nil {
		t.Fatalf("Exemplar aussondern: %v", err)
	}
	testdaten.LegeOffeneAusleiheAn(t, pool, testdaten.LegeSchuelerAn(t, pool, "IS-S1", "Leihkind", "07A"), "IS-VERLIEHEN")

	antwort := inventurGestartet(t, inventurStarten(t, srv, admin, `{"type":"global"}`))
	if antwort.Bereich != "global" || antwort.Bezeichnung != "Gesamtbestand" || antwort.Erwartet != 2 {
		t.Errorf("Antwort %+v, erwartet global, „Gesamtbestand“ und 2 Exemplare", antwort)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `
		SELECT count(*) FROM inventur_sessions
		WHERE id = $1 AND scope_type = 'global' AND gestartet_von = $2 AND abgeschlossen_am IS NULL`,
		antwort.LaufID, admin); n != 1 {
		t.Error("die Inventur steht nicht offen und mit dem angemeldeten Benutzer in der Datenbank")
	}
}

// Die Signatur gilt ohne Leerzeichen am Rand, in der Bezeichnung wie im Bereich: Die
// Bezeichnung darf keinen anderen Bereich nennen, als die Inventur erfasst.
func TestInventurStarten_SignaturOhneLeerzeichenAmRand(t *testing.T) {
	pool := pgtest.Pool(t)
	leereInventur(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeBearbeiterAn(t, pool)

	inventurTitel(t, pool, "BIB Deu 5 KRÜ", "", 5, 6, "IS-D1", "IS-D2")
	inventurTitel(t, pool, "BIB Mat 5", "", 5, 6, "IS-M1")

	antwort := inventurGestartet(t, inventurStarten(t, srv, admin, `{"type":"signature","signatur":"  BIB Deu "}`))
	if antwort.Bereich != "signature" || antwort.Bezeichnung != "Signatur BIB Deu" || antwort.Erwartet != 2 {
		t.Errorf("Antwort %+v, erwartet signature, „Signatur BIB Deu“ und 2 Exemplare", antwort)
	}
	if n := pgtest.ZaehleZeilen(t, pool,
		`SELECT count(*) FROM inventur_sessions WHERE id = $1 AND scope_signatur = 'BIB Deu' AND scope_label = 'Signatur BIB Deu'`,
		antwort.LaufID); n != 1 {
		t.Error("Bereich und Bezeichnung stehen nicht ohne die Leerzeichen in der Datenbank")
	}
}

// Fach und Klasse grenzen den Bereich ein und stehen beide in der Bezeichnung; ein Fach
// allein gilt für alle Klassen.
func TestInventurStarten_FilterNachFachUndKlasse(t *testing.T) {
	pool := pgtest.Pool(t)
	leereInventur(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeBearbeiterAn(t, pool)

	inventurFach(t, pool, "Inventurfach Mathe")
	inventurFach(t, pool, "Inventurfach Deutsch")
	inventurTitel(t, pool, "LMF Mat 5", "Inventurfach Mathe", 5, 6, "IS-F1", "IS-F2")
	inventurTitel(t, pool, "LMF Mat 7", "Inventurfach Mathe", 7, 8, "IS-F3")
	inventurTitel(t, pool, "LMF Deu 5", "Inventurfach Deutsch", 5, 6, "IS-F4")

	antwort := inventurGestartet(t, inventurStarten(t, srv, admin, `{"type":"filter","subject":"Inventurfach Mathe","grade":5}`))
	if antwort.Bereich != "filter" || antwort.Bezeichnung != "Inventurfach Mathe · Kl. 5" || antwort.Erwartet != 2 {
		t.Errorf("Antwort %+v, erwartet filter, „Inventurfach Mathe · Kl. 5“ und 2 Exemplare", antwort)
	}

	antwort = inventurGestartet(t, inventurStarten(t, srv, admin, `{"type":"filter","subject":"Inventurfach Deutsch"}`))
	if antwort.Bezeichnung != "Inventurfach Deutsch" || antwort.Erwartet != 1 {
		t.Errorf("Antwort %+v, erwartet „Inventurfach Deutsch“ und 1 Exemplar", antwort)
	}
	if n := offeneInventuren(t, pool); n != 2 {
		t.Errorf("%d offene Inventuren, erwartet 2 nebeneinander", n)
	}
}

// Die Bezeichnung nennt Fach oder Signatur und ein Wort dazu. Beide fassen am Titel 255 Zeichen, und
// auch dann startet die Inventur und nennt sie ganz.
func TestInventurStarten_LangesFachUndLangeSignatur(t *testing.T) {
	pool := pgtest.Pool(t)
	leereInventur(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeBearbeiterAn(t, pool)

	fach := "Inventurfach " + strings.Repeat("Ä", 255-len("Inventurfach "))
	// Sechs Zeichen kürzer: inventurTitel bildet aus ihr den Namen des Titels, „Titel BIB ÜÜ…“.
	signatur := "BIB " + strings.Repeat("Ü", 255-len("Titel BIB "))
	inventurFach(t, pool, fach)
	inventurTitel(t, pool, "LMF Lang 5", fach, 5, 6, "IS-L1")
	inventurTitel(t, pool, signatur, "", 5, 6, "IS-L2", "IS-L3")

	for _, fall := range []struct {
		rumpf, bezeichnung string
		erwartet           int
	}{
		{`{"type":"filter","subject":"` + fach + `","grade":5}`, fach + " · Kl. 5", 1},
		{`{"type":"signature","signatur":"` + signatur + `"}`, "Signatur " + signatur, 2},
	} {
		antwort := inventurGestartet(t, inventurStarten(t, srv, admin, fall.rumpf))
		if antwort.Bezeichnung != fall.bezeichnung || antwort.Erwartet != fall.erwartet {
			t.Errorf("Antwort %+v, erwartet %q und %d Exemplare", antwort, fall.bezeichnung, fall.erwartet)
		}
		if n := pgtest.ZaehleZeilen(t, pool,
			`SELECT count(*) FROM inventur_sessions WHERE id = $1 AND scope_label = $2`, antwort.LaufID, fall.bezeichnung); n != 1 {
			t.Errorf("%q steht nicht ganz in der Datenbank", fall.bezeichnung)
		}
	}
}

// Ein belegter Bereich ist eine Lage und keine Störung: 409, mit dem Satz, der sagt,
// welche Inventur im Weg steht. Eine zweite Inventur entsteht dabei nicht.
func TestInventurStarten_BelegterBereichIst409(t *testing.T) {
	pool := pgtest.Pool(t)
	leereInventur(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeBearbeiterAn(t, pool)
	inventurTitel(t, pool, "BIB Deu 5 KRÜ", "", 5, 6, "IS-B1")

	inventurGestartet(t, inventurStarten(t, srv, admin, `{"type":"global"}`))

	faelle := []struct{ name, rumpf, meldung string }{
		{"derselbe Bereich", `{"type":"global"}`, "läuft bereits eine Inventur"},
		{"Regal im laufenden Gesamtbestand", `{"type":"signature","signatur":"BIB Deu"}`,
			"Der Bereich überschneidet sich mit einer laufenden Inventur: „Gesamtbestand“ läuft bereits"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			rec := inventurStarten(t, srv, admin, f.rumpf)
			if rec.Code != http.StatusConflict {
				t.Errorf("Status %d, erwartet 409: %s", rec.Code, rec.Body.String())
			}
			if meldung := tuertest.Fehlermeldung(t, rec); !strings.Contains(meldung, f.meldung) {
				t.Errorf("Meldung %q, erwartet %q darin", meldung, f.meldung)
			}
		})
	}
	if n := offeneInventuren(t, pool); n != 1 {
		t.Errorf("%d offene Inventuren nach den Abweisungen, erwartet 1", n)
	}
}
