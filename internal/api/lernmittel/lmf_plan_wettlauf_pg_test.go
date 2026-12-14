package lernmittel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
)

// Verwerfen, während ein Veröffentlichen noch läuft: Läse das Verwerfen den Plan vor seiner Sperre,
// hielte es ihn für einen Entwurf und ließe nach dem Löschen die Fristen des eben veröffentlichten
// Plans stehen. Es wartet auf das Veröffentlichen und lässt den Plan stehen, denn der Platz hat nur
// den Entwurf gesehen. Auf dem neuen Stand gilt es und setzt die Fristen zurück.
func TestLMFPlan_VerwerfenWartetAufEinLaufendesVeroeffentlichen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM lmf_plaene`); err != nil {
			t.Logf("Aufräumen Pläne: %v", err)
		}
	})

	tag := func(d string) time.Time {
		x, err := time.ParseInLocation("2006-01-02", d, schulzeit.Zone())
		if err != nil {
			t.Fatalf("Testdatum %q: %v", d, err)
		}
		return schulzeit.TagesEnde(x)
	}
	schueler := testdaten.LegeSchuelerAn(t, pool, "WETT-1", "Wettlauf", "9H1")
	testdaten.LegeAusleiheAmTagAn(t, pool, schueler, "LMF Mathe 9 Wettlauf", ausleihtagImSchuljahr(), tag("2027-07-31"))
	frist := func() string {
		t.Helper()
		var d string
		if err := pool.QueryRow(ctx, `SELECT to_char(rueckgabe_frist AT TIME ZONE 'Europe/Berlin', 'YYYY-MM-DD')
			FROM ausleihen WHERE schueler_id = $1 AND rueckgabe_am IS NULL`, schueler).Scan(&d); err != nil {
			t.Fatalf("Frist lesen: %v", err)
		}
		return d
	}
	anfrage := func(methode, body string) *http.Request {
		req := httptest.NewRequest(methode, "/api/lmf-plan/rueckgabe", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("art", "rueckgabe")
		return req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, &auth.Claims{Rolle: auth.RolleAdmin}))
	}

	rec := httptest.NewRecorder()
	srv.LMFPlanSchreiben()(rec, anfrage(http.MethodPut, mitGeladenemStand(t, pool, "rueckgabe",
		`{"letzter_tag":"2027-06-28","letzte_stunde":4,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1"]}]}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("Entwurf speichern: %d %s", rec.Code, rec.Body.String())
	}

	// Ein Veröffentlichen, das gestempelt und die Fristen gesetzt, aber noch nicht abgeschlossen hat.
	abfragen := repository.NewLMFAbfragen(pool)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(ctx, tx)
	if _, err := abfragen.SperreNeuestenPlan(ctx, tx, "rueckgabe"); err != nil {
		t.Fatal(err)
	}
	entwurf, err := abfragen.LadeNeuestenPlan(ctx, "rueckgabe")
	if err != nil {
		t.Fatal(err)
	}
	veroeffentlicht, err := abfragen.VeroeffentlichePlan(ctx, tx, entwurf.Plan.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.KoppleLMFPlanFristen(ctx, abfragen, tx, "rueckgabe", nil, veroeffentlicht.Zeilen); err != nil {
		t.Fatal(err)
	}

	fertig := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		fertig <- verwirfLMFPlan(srv, "rueckgabe", entwurf.Plan.AktualisiertAm)
	}()
	select {
	case rec := <-fertig:
		t.Fatalf("das Verwerfen wartete nicht auf das Veröffentlichen: %d %s", rec.Code, rec.Body.String())
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if got := frist(); got != "2027-06-28" {
		t.Fatalf("nach dem Veröffentlichen steht die Frist auf %s, erwartet 2027-06-28 (Plan)", got)
	}

	if rec := <-fertig; rec.Code != http.StatusConflict {
		t.Fatalf("Verwerfen auf dem Stand des Entwurfs: %d %s, erwartet 409", rec.Code, rec.Body.String())
	}
	if got := frist(); got != "2027-06-28" {
		t.Fatalf("nach dem abgelehnten Verwerfen steht die Frist auf %s, erwartet 2027-06-28 (Plan)", got)
	}

	rec = verwirfLMFPlan(srv, "rueckgabe", geladenerStand(t, pool, "rueckgabe"))
	if rec.Code != http.StatusOK {
		t.Fatalf("Verwerfen: %d %s", rec.Code, rec.Body.String())
	}
	var antwort struct {
		FristenAngepasst int64 `json:"fristen_angepasst"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	// Die Frist kehrt zum Stichtag zurück wie beim Verwerfen eines veröffentlichten Plans; sie
	// bleibt nicht auf dem Termin des Plans, den es nicht mehr gibt.
	if got := frist(); got == "2027-06-28" || antwort.FristenAngepasst != 1 {
		t.Errorf("nach dem Verwerfen: Frist %s, %d Fristen angepasst; erwartet zurück zum Stichtag und 1", got, antwort.FristenAngepasst)
	}
}

// Zwei Plätze bestätigen das Verwerfen desselben Entwurfs. Nach dem ersten ist der Plan des vorigen
// Schuljahres der neueste der Art; der zweite träfe ihn, samt den Fristen der Bücher, die seitdem
// fehlen.
func TestLMFPlan_ZweitesVerwerfenLaesstDenPlanDesVorjahresStehen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	raeumePlaene := func() { pgtest.RaeumeAuf(t, pool, `DELETE FROM lmf_plaene`) }
	raeumePlaene()
	t.Cleanup(raeumePlaene)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	termin := schulzeit.TagesEnde(time.Date(2026, time.June, 29, 0, 0, 0, 0, schulzeit.Zone()))
	schueler := testdaten.LegeSchuelerAn(t, pool, "WETT-2", "Fehlt", "9H1")
	testdaten.LegeAusleiheAmTagAn(t, pool, schueler, "LMF Mathe 9 fehlt", ausleihtagImSchuljahr().AddDate(-1, 0, 0), termin)

	for _, s := range []struct{ methode, letzterTag string }{
		{http.MethodPut, "2026-06-29"}, {http.MethodPost, ""}, {http.MethodPut, "2027-06-28"},
	} {
		rec := lmfPlanAufruf(t, srv, s.methode, "rueckgabe",
			`{"letzter_tag":"`+s.letzterTag+`","letzte_stunde":4,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1"]}]}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s: %d %s", s.methode, s.letzterTag, rec.Code, rec.Body.String())
		}
	}
	plaene := func() string {
		t.Helper()
		var tage string
		if err := pool.QueryRow(ctx, `SELECT COALESCE(string_agg(to_char(letzter_tag, 'YYYY-MM-DD'), ',' ORDER BY letzter_tag), '')
			FROM lmf_plaene WHERE art = 'rueckgabe'`).Scan(&tage); err != nil {
			t.Fatalf("Pläne lesen: %v", err)
		}
		return tage
	}
	if got := plaene(); got != "2026-06-29,2027-06-28" {
		t.Fatalf("Pläne %q, erwartet den des Vorjahres und den neuen Entwurf", got)
	}

	gezeigt := geladenerStand(t, pool, "rueckgabe")
	if rec := verwirfLMFPlan(srv, "rueckgabe", gezeigt); rec.Code != http.StatusOK {
		t.Fatalf("erstes Verwerfen: %d %s", rec.Code, rec.Body.String())
	}
	// Ein Fenster, das keinen Stand mitschickt, weiß auch nicht, welchen Plan es trifft.
	for _, stand := range []string{gezeigt, ""} {
		rec := verwirfLMFPlan(srv, "rueckgabe", stand)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "an einem anderen Platz geändert") {
			t.Errorf("Verwerfen mit Stand %q: %d %s, erwartet 409 mit dem Hinweis auf den anderen Platz", stand, rec.Code, rec.Body.String())
		}
	}
	if got := plaene(); got != "2026-06-29" {
		t.Errorf("Pläne %q, erwartet den des Vorjahres", got)
	}
	var frist time.Time
	if err := pool.QueryRow(ctx, `SELECT rueckgabe_frist FROM ausleihen WHERE schueler_id = $1`, schueler).Scan(&frist); err != nil {
		t.Fatalf("Frist lesen: %v", err)
	}
	if !frist.Equal(termin) {
		t.Errorf("Die Frist des fehlenden Buches steht auf %s, erwartet %s", frist.In(schulzeit.Zone()), termin)
	}
}
