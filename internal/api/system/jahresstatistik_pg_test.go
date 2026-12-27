package system

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/testdaten"
)

// Die Jahresstatistik über ihre Tür: Das gewählte Jahr steht links, das davor rechts, die Ausgaben
// nennt sie je Topf. Ohne Preise im Bestellwesen oder ohne das Recht auf Bestellungen fehlen die
// Beträge, alles andere bleibt.
func TestJahresstatistik_TuerDrucktBeideJahre(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	mussGehen := func(anweisung string, werte ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, anweisung, werte...); err != nil {
			t.Fatalf("%s: %v", anweisung, err)
		}
	}
	// Die Proben liegen in den Jahren 2018 und 2019, vor jeder anderen Bestellung der Testdatenbank.
	t.Cleanup(func() {
		for _, anweisung := range []string{`DELETE FROM bestellungen_verlauf WHERE lieferant_name = 'Jahres-Probe'`,
			`DELETE FROM system_einstellungen WHERE schluessel = 'preise_erfassen'`} {
			if _, err := pool.Exec(context.Background(), anweisung); err != nil {
				t.Errorf("Aufräumen: %v", err)
			}
		}
	})
	setzePreise := func(wert string) {
		t.Helper()
		mussGehen(`INSERT INTO system_einstellungen (schluessel, wert) VALUES ('preise_erfassen', $1)
			ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`, wert)
	}
	bestelle := func(tag time.Time, mittel string, betrag float64) {
		t.Helper()
		mussGehen(`INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, bestelldatum, gesamtbetrag, anzahl_exemplare, mittel)
			VALUES ('Jahres-Probe', 'haendler@example.invalid', $1, $2, 1, $3)`, tag, betrag, mittel)
	}
	mussGehen(`INSERT INTO buecher_exemplare (titel_id, barcode_id, zugang_am)
		SELECT $1, 'JT-' || n, CASE WHEN n <= 1200 THEN '2018-03-01'::date ELSE '2019-03-01'::date END FROM generate_series(1, 1500) n`,
		testdaten.LegeTitelAn(t, pool, "Krabat"))
	bestelle(time.Date(2018, time.May, 2, 10, 0, 0, 0, schulzeit.Zone()), "land", 100)
	bestelle(time.Date(2019, time.January, 1, 0, 30, 0, 0, schulzeit.Zone()), "land", 1200.5)
	bestelle(time.Date(2019, time.December, 31, 23, 30, 0, 0, schulzeit.Zone()), "schultraeger", 49.5)

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	srv.Rechte.MerkeFuerTest("helfer", "view_orders", false)
	rufe := func(rolle auth.Rolle, query string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/print/jahresstatistik"+query, nil)
		rec := httptest.NewRecorder()
		srv.JahresstatistikPDF().ServeHTTP(rec, req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, &auth.Claims{Rolle: rolle})))
		return rec
	}
	drucke := func(rolle auth.Rolle, query string) string {
		t.Helper()
		rec := rufe(rolle, query)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: Status %d: %s", query, rec.Code, rec.Body.String())
		}
		return strings.Join(pdftest.TexteInReihenfolge(t, rec.Body.Bytes()), "|")
	}
	const (
		bestand  = "Exemplare im Bestand am 31.12.2019 und am 31.12.2018|Bibliothek|1.500|1.200|Lernmittel|0|0|Zusammen|1.500|1.200|"
		ausgaben = "Ausgaben laut Bestellungen|Lernmittelfreiheit · Land|1.200,50 €|100,00 €|Schülerbücherei · Schulträger|49,50 €|0,00 €|Zusammen|1.250,00 €|100,00 €"
	)
	setzePreise("true")
	blatt := drucke(auth.RolleAdmin, "?jahr=2019")
	for _, stueck := range []string{"Jahresstatistik 2019|Zeitraum: 01.01.2019 bis 31.12.2019 · zum Vergleich das ganze Jahr 2018|",
		"|Ausgaben|1.250,00 €|", "|2019|2018|" + bestand, "|Zugänge|Bibliothek|300|1.200|", "|Ausleihen|Bibliothek|–|–|Lernmittel|–|–|Zusammen|–|–|", ausgaben} {
		if !strings.Contains(blatt, stueck) {
			t.Errorf("auf dem Blatt fehlt %q:\n%s", stueck, blatt)
		}
	}

	// Vor der Aufzeichnung: Die Kachel sagt dasselbe wie die Tabelle, nicht „0,00 €“ über einem Strich.
	leer := drucke(auth.RolleAdmin, "?jahr=2017")
	for _, stueck := range []string{"|Exemplare im Bestand|–|", "|Ausgaben|–|", "|Ausleihen|–|"} {
		if !strings.Contains(leer, stueck) {
			t.Errorf("auf dem Blatt eines Jahres ohne Einträge fehlt %q:\n%s", stueck, leer)
		}
	}

	ohneRecht := drucke("helfer", "?jahr=2019")
	setzePreise("false")
	for name, blatt := range map[string]string{"ohne view_orders": ohneRecht, "ohne Preise": drucke(auth.RolleAdmin, "?jahr=2019")} {
		if strings.Contains(blatt, "Ausgaben") || strings.Contains(blatt, "€") || !strings.Contains(blatt, bestand) {
			t.Errorf("%s: erwartet ist das Blatt ohne Beträge:\n%s", name, blatt)
		}
	}

	heute := schulzeit.Jetzt()
	if zeitraum := "Zeitraum: 01.01." + heute.Format("2006") + " bis " + heute.Format("02.01.2006"); !strings.Contains(drucke(auth.RolleAdmin, ""), zeitraum) {
		t.Errorf("ohne Jahr fehlt %q", zeitraum)
	}
	for _, jahr := range []string{"abc", "19", "-2019", heute.AddDate(1, 0, 0).Format("2006")} {
		if rec := rufe(auth.RolleAdmin, "?jahr="+jahr); rec.Code != http.StatusBadRequest {
			t.Errorf("Jahr %q: Status %d statt 400", jahr, rec.Code)
		}
	}
}
