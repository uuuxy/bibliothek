package leser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/lmfplan"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Nach dem Abgleich über die Tür des Imports steht der Büchertausch-Plan, der noch nicht begonnen
// hat, auf den neuen Klassen: Die neue 06F3 steht hinter 06F2, die 07X9, deren letzte Schülerin der
// Abgleich zur Abgängerin macht, fällt mit ihrer Zeile heraus. Die von Hand eingetragene 07G9 hatte
// schon vor dem Import keine Schüler und bleibt. Die feste Zeile bleibt, auch mit einer Klasse ohne
// Schüler; „Aufräumen", die bewusst ausgelassene 08R1 und die Oberstufe bleiben, wo sie sind. Der
// Plan bleibt veröffentlicht, und das Protokoll nennt beide Klassen. Hat der Plan schon begonnen
// oder rückte die Anpassung seinen Beginn auf heute, ändert der Abgleich nichts.
func TestLUSDImport_PasstLMFPlanAn(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	raeume := func() {
		testdaten.LeereBestandsdaten(t, pool)
		if _, err := pool.Exec(ctx, `DELETE FROM lmf_plaene`); err != nil {
			t.Fatalf("Pläne leeren: %v", err)
		}
	}
	const datei = "Nachname;Vorname;Klasse;Geburtsdatum\r\n" +
		"Alt;Anna;06F1;1.2.2014\r\nBerg;Ben;06F2;1.2.2014\r\nCan;Cem;05F1;1.2.2015\r\n" +
		"Dorn;Dora;08R1;1.2.2013\r\nNeu;Nils;06F3;3.4.2014\r\nEck;Emil;E1;1.2.2010\r\n"
	bereite := func(t *testing.T) (*Tueren, *auth.Claims) {
		t.Helper()
		raeume()
		t.Cleanup(raeume)
		geb := func(j, m, d int) *time.Time { g := time.Date(j, time.Month(m), d, 0, 0, 0, 0, time.UTC); return &g }
		for _, s := range []nmSchueler{
			{vorname: "Anna", nachname: "Alt", klasse: "06F1", barcode: "PL-1", geb: geb(2014, 2, 1)},
			{vorname: "Ben", nachname: "Berg", klasse: "06F2", barcode: "PL-2", geb: geb(2014, 2, 1)},
			{vorname: "Cem", nachname: "Can", klasse: "05F1", barcode: "PL-3", geb: geb(2015, 2, 1)},
			{vorname: "Dora", nachname: "Dorn", klasse: "08R1", barcode: "PL-4", geb: geb(2013, 2, 1)},
			{vorname: "Zoe", nachname: "Zorn", klasse: "07X9", barcode: "PL-5", geb: geb(2013, 5, 6), bestaetigt: true},
		} {
			legeNmSchuelerAn(t, ctx, pool, s)
		}
		schreibeLMFPlan(t, pool, []repository.LMFPlanZeile{
			{Klassen: []string{"06F1"}}, {Klassen: []string{"06F2"}}, {Klassen: []string{"05F1"}},
			{Klassen: []string{"07X9"}}, {Klassen: []string{"07G9"}, Vermerk: "neue Klasse"},
			{Klassen: []string{"05F2"}, Fest: true, Datum: "2027-06-21", Stunde: 1},
			{Klassen: []string{}, Vermerk: "Aufräumen"},
		}, []string{"08R1"})
		adminID := testdaten.LegeKontoAn(t, pool, "Pia", "Plan", "pia@lmf-abgleich.invalid", "admin", true)
		s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
		return s, &auth.Claims{KontoID: adminID, Rolle: auth.RolleAdmin}
	}
	importiere := func(t *testing.T, s *Tueren, admin *auth.Claims) {
		t.Helper()
		if rec := sendeLUSDDatei(t, s, admin, "/api/lusd/import", datei); rec.Code != http.StatusOK {
			t.Fatalf("Übernahme = %d: %s", rec.Code, rec.Body.String())
		}
	}

	t.Run("vor dem ersten Termin", func(t *testing.T) {
		s, admin := bereite(t)
		broker, zaehleBisMarke := tuertest.BeobachteLeitung(t)
		s.Broker = broker
		s.Uhr = func() time.Time { return time.Date(2026, 12, 4, 10, 0, 0, 0, schulzeit.Zone()) }
		importiere(t, s, admin)
		if n := zaehleBisMarke("lmf-plan"); n != 1 {
			t.Errorf("%d Meldungen zum geänderten Plan, erwartet 1: Ein offener Planer bliebe auf dem alten Stand", n)
		}
		stand := ladeLMFPlan(t, pool)
		ist := make([]string, 0, len(stand.Zeilen))
		for _, z := range stand.Zeilen {
			zeile := strings.Join(z.Klassen, "+") + "|" + z.Vermerk
			if z.Fest {
				zeile += fmt.Sprintf("|fest %s %d", z.Datum, z.Stunde)
			}
			ist = append(ist, zeile)
		}
		will := []string{"06F1|", "06F2|", "06F3|", "05F1|", "07G9|neue Klasse", "05F2||fest 2027-06-21 1", "|Aufräumen"}
		if !slices.Equal(ist, will) {
			t.Errorf("Zeilen nach dem Abgleich %q, erwartet %q", ist, will)
		}
		if !slices.Equal(stand.Ausgelassen, []string{"08R1", "E1"}) {
			t.Errorf("ausgelassen %q, erwartet 08R1 und die Oberstufe E1", stand.Ausgelassen)
		}
		if stand.Plan.VeroeffentlichtAm == nil {
			t.Error("Der Plan ist nach dem Abgleich nicht mehr veröffentlicht")
		}
		var details string
		if err := pool.QueryRow(ctx, `SELECT details::text FROM audit_logs WHERE admin_id = $1 AND aktion = 'LMF_PLAN_ABGEGLICHEN'`,
			admin.KontoID).Scan(&details); err != nil {
			t.Fatalf("Protokolleintrag des Abgleichs: %v", err)
		}
		var eintrag struct {
			Art            string   `json:"art"`
			Eingeplant     []string `json:"eingeplant"`
			Herausgenommen []string `json:"herausgenommen"`
		}
		if err := json.Unmarshal([]byte(details), &eintrag); err != nil {
			t.Fatal(err)
		}
		if eintrag.Art != repository.LMFTerminRueckgabe || !slices.Equal(eintrag.Eingeplant, []string{"06F3"}) ||
			!slices.Equal(eintrag.Herausgenommen, []string{"07X9"}) {
			t.Errorf("Protokoll %s, erwartet rueckgabe, 06F3 eingeplant, 07X9 herausgenommen", details)
		}
	})

	t.Run("nach dem ersten Termin", func(t *testing.T) {
		s, admin := bereite(t)
		vorher := ladeLMFPlan(t, pool)
		// Der erste Termin liegt im Juni 2027; am Tag des Imports läuft der Büchertausch schon.
		s.Uhr = func() time.Time { return time.Date(2027, 6, 23, 8, 0, 0, 0, schulzeit.Zone()) }
		importiere(t, s, admin)
		if nachher := ladeLMFPlan(t, pool); nachher.Plan.AktualisiertAm != vorher.Plan.AktualisiertAm {
			t.Errorf("Ein laufender Plan wurde angepasst: %+v", nachher.Zeilen)
		}
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE aktion = 'LMF_PLAN_ABGEGLICHEN'`).Scan(&n); err != nil || n != 0 {
			t.Errorf("%d Protokolleinträge des Abgleichs (%v), erwartet keinen", n, err)
		}
	})

	t.Run("Anpassung rückte den Beginn auf heute", func(t *testing.T) {
		s, admin := bereite(t)
		if _, err := pool.Exec(ctx, `DELETE FROM lmf_plaene`); err != nil {
			t.Fatalf("Pläne leeren: %v", err)
		}
		// Vier Zeilen füllen den letzten Tag ab der 1. Stunde; die neue 06F3 schöbe 06F1 auf den Vortag.
		schreibeLMFPlan(t, pool, []repository.LMFPlanZeile{
			{Klassen: []string{"06F1"}}, {Klassen: []string{"06F2"}}, {Klassen: []string{"05F1"}},
			{Klassen: []string{}, Vermerk: "Aufräumen"},
		}, []string{"08R1"})
		vorher := ladeLMFPlan(t, pool)
		if vorher.Plan.ErsterTag != "2027-06-24" || vorher.Plan.Startstunde != 1 {
			t.Fatalf("Der Plan beginnt am %s in der %d. Stunde, erwartet am 2027-06-24 in der 1.",
				vorher.Plan.ErsterTag, vorher.Plan.Startstunde)
		}
		s.Uhr = func() time.Time { return time.Date(2027, 6, 23, 14, 0, 0, 0, schulzeit.Zone()) }
		importiere(t, s, admin)
		if nachher := ladeLMFPlan(t, pool); nachher.Plan.AktualisiertAm != vorher.Plan.AktualisiertAm {
			t.Errorf("Der Plan beginnt nach dem Abgleich am %s in der %d. Stunde, also heute",
				nachher.Plan.ErsterTag, nachher.Plan.Startstunde)
		}
	})
}

// schreibeLMFPlan legt den veröffentlichten Büchertausch-Plan an, der am Donnerstag vor den
// Sommerferien 2027 endet, über den Weg des Planers (service.SchreibeLMFPlan).
func schreibeLMFPlan(t *testing.T, pool db.Pool, zeilen []repository.LMFPlanZeile, ausgelassen []string) {
	t.Helper()
	ctx := context.Background()
	e := service.LMFPlanEntwurf{
		Plan: repository.LMFPlan{Art: repository.LMFTerminRueckgabe, ErsterTag: "2027-06-24", Startstunde: 4,
			StundenJeTag: 6, LetzterTag: "2027-06-24", LetzteStunde: 4, FreieTage: []repository.LMFFreierTag{}},
		Zeilen: zeilen, Ausgelassen: ausgelassen,
	}
	for _, z := range zeilen {
		var fest *lmfplan.Platz
		if z.Fest {
			tag, err := schulzeit.Kalendertag(z.Datum)
			if err != nil {
				t.Fatal(err)
			}
			fest = &lmfplan.Platz{Datum: tag, Stunde: z.Stunde}
		}
		e.Fest = append(e.Fest, fest)
	}
	plaetze, _, err := service.VerteileLMFPlan(&e)
	if err != nil {
		t.Fatalf("Verteilung: %v", err)
	}
	abfragen := repository.NewLMFAbfragen(pool)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(ctx, tx)
	stand, _, err := service.SchreibeLMFPlan(ctx, abfragen, tx, e, plaetze, nil)
	if err != nil {
		t.Fatalf("Plan schreiben: %v", err)
	}
	if _, err := abfragen.VeroeffentlichePlan(ctx, tx, stand.Plan.ID, time.Now()); err != nil {
		t.Fatalf("Plan veröffentlichen: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

// ladeLMFPlan liest den neuesten Büchertausch-Plan.
func ladeLMFPlan(t *testing.T, pool db.Pool) repository.LMFPlanStand {
	t.Helper()
	stand, err := repository.NewLMFAbfragen(pool).LadeNeuestenPlan(context.Background(), repository.LMFTerminRueckgabe)
	if err != nil {
		t.Fatalf("Plan lesen: %v", err)
	}
	return stand
}
