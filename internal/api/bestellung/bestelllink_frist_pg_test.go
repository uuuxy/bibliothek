package bestellung

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/bestelllink"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die unter „Bestellwesen" eingestellte Frist kommt an beiden Stellen an, die einen
// Bestätigungs-Link erzeugen: beim Bestellen und bei „Neuen Link erzeugen". Gemessen wird am
// Ablauf in der Datenbank: Er ist das Ende des Tages, den Mail und Seite nennen.

// setzeLinkFrist hinterlegt die Frist direkt in der Tabelle und nimmt sie nach dem Test weg.
func setzeLinkFrist(t *testing.T, pool *pgxpool.Pool, tage string) {
	t.Helper()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		INSERT INTO system_einstellungen (schluessel, wert) VALUES ('bestelllink_gueltigkeit_tage', $1)
		ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`, tage); err != nil {
		t.Fatalf("Frist setzen: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx,
			`DELETE FROM system_einstellungen WHERE schluessel = 'bestelllink_gueltigkeit_tage'`); err != nil {
			t.Errorf("Frist entfernen: %v", err)
		}
	})
}

// pruefeLinkEnde vergleicht den Ablauf des Links mit dem Ende des Tages in so vielen Tagen.
func pruefeLinkEnde(t *testing.T, was string, ist time.Time, tage int) {
	t.Helper()
	if will := schulzeit.TagesEnde(schulzeit.Jetzt().AddDate(0, 0, tage)); !ist.Equal(will) {
		t.Errorf("%s: der Link läuft am %s ab, erwartet %s", was, ist.In(schulzeit.Zone()), will)
	}
}

// linkEnde liest, wann der Link der Bestellung abläuft.
func linkEnde(t *testing.T, pool *pgxpool.Pool, bestellungID string) time.Time {
	t.Helper()
	var ende time.Time
	if err := pool.QueryRow(context.Background(),
		`SELECT token_gueltig_bis FROM bestellungen_verlauf WHERE id = $1`, bestellungID).Scan(&ende); err != nil {
		t.Fatalf("Ablauf des Links lesen: %v", err)
	}
	return ende
}

func TestBestelllinkFrist_BeimBestellenGiltDieEinstellung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	testdaten.SetzeOeffentlicheAdresse(t, pool, "https://bib.example.invalid")
	t.Cleanup(func() { testdaten.SetzeOeffentlicheAdresse(t, pool, "") })
	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch", true)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Frist")
	bestelle := func() *service.BestellErgebnis {
		t.Helper()
		testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 1, titel)
		res, err := svc.LegeAn(ctx, service.BestellAuftrag{
			Mittel:      mitteltopf.Land,
			LieferantID: lieferant,
			Positionen:  []service.BestellAuftragPosition{{TitelID: titel, Menge: 1, Preis: 1000, MitVorabBarcode: true}},
		})
		if err != nil {
			t.Fatalf("Bestellung: %v", err)
		}
		return res
	}

	ohne := bestelle()
	pruefeLinkEnde(t, "ohne Einstellung", linkEnde(t, pool, ohne.BestellungID), bestelllink.TageVorgabe)

	setzeLinkFrist(t, pool, "45")
	mit := bestelle()
	pruefeLinkEnde(t, "eingestellt sind 45 Tage", linkEnde(t, pool, mit.BestellungID), 45)
	// Die Mail nennt den Ablauf aus dem Ergebnis; er ist derselbe wie in der Datenbank.
	if mit.LinkGueltigBis == nil {
		t.Fatal("das Ergebnis der Bestellung nennt keinen Ablauf des Links")
	}
	pruefeLinkEnde(t, "Ergebnis der Bestellung", *mit.LinkGueltigBis, 45)
}

func TestBestelllinkFrist_NeuerLinkBekommtDieEingestellteFrist(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch", true)
	// Der alte Link läuft in drei Tagen ab; der neue bekommt die eingestellte Frist ab heute.
	bestellungID, _ := bestellungMitToken(t, pool, lieferant, 3)
	testdaten.SetzeOeffentlicheAdresse(t, pool, "https://bib.example.invalid")
	t.Cleanup(func() { testdaten.SetzeOeffentlicheAdresse(t, pool, "") })
	setzeLinkFrist(t, pool, "45")

	req := httptest.NewRequest(http.MethodPut, "/api/bestellungen/"+bestellungID+"/bestaetigungs-link", nil)
	req.SetPathValue("id", bestellungID)
	rec := httptest.NewRecorder()
	srv.BestaetigungsLinkErneuern().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	pruefeLinkEnde(t, "neuer Link", linkEnde(t, pool, bestellungID), 45)
	var antwort struct {
		GueltigBis time.Time `json:"gueltig_bis"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort lesen: %v", err)
	}
	pruefeLinkEnde(t, "Antwort", antwort.GueltigBis, 45)
}
