package katalog

import (
	"net/http"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Stand ein aufgelöster Titel auf einer Bestellung, zeigt sie danach den anderen: Die offene Bestellung an
// einem anderen Platz führte sonst zu einem Titel, den es nicht mehr gibt. Die Vorschau ändert nichts.
func TestTitelZusammenfuehren_SignalNurMitBestellung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}
	bearbeiter := testdaten.LegeBearbeiterAn(t, pool)
	ziel := testdaten.LegeTitelAn(t, pool, "Biologie 7")
	bestellt := testdaten.LegeTitelAn(t, pool, "Biologie 7 bestellt")
	unbestellt := testdaten.LegeTitelAn(t, pool, "Biologie 7 unbestellt")
	testdaten.LegeBestellungOhneTopfAn(t, pool, "Signal-Haendler", []string{bestellt})

	for _, s := range []struct {
		name, methode, quelle string
		status, signale       int
	}{
		{"Vorschau", http.MethodGet, bestellt, http.StatusOK, 0},
		{"mit sich selbst", http.MethodPost, ziel, http.StatusBadRequest, 0},
		{"ohne Bestellung", http.MethodPost, unbestellt, http.StatusOK, 0},
		{"mit Bestellung", http.MethodPost, bestellt, http.StatusOK, 1},
	} {
		tuerDerProbe, rumpf := srv.FuehreTitelZusammen(), `{"quelle_id":"`+s.quelle+`"}`
		if s.methode == http.MethodGet {
			tuerDerProbe, rumpf = srv.TitelZusammenfuehrungVorschau(), ""
		}
		rec := tuertest.RufeAlsAdmin(t, bearbeiter, tuerDerProbe, s.methode,
			"/api/buecher/titel/"+ziel+"/zusammenfuehren?quelle_id="+s.quelle, rumpf, map[string]string{"id": ziel})
		if rec.Code != s.status {
			t.Fatalf("%s: Status %d, erwartet %d: %s", s.name, rec.Code, s.status, rec.Body.String())
		}
		if n := signale("bestellstand"); n != s.signale {
			t.Errorf("%s: %d Signale, erwartet %d", s.name, n, s.signale)
		}
	}
}

// Lag der aufgelöste Titel im Warenkorb, holen die übrigen Fenster den Warenkorb neu: Sie zeigten
// sonst die Zeile eines Titels, den es nicht mehr gibt, und ihr Bestellen scheiterte daran.
func TestTitelZusammenfuehren_SignalWarenkorb(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}
	bearbeiter := testdaten.LegeBearbeiterAn(t, pool)
	ziel := testdaten.LegeTitelAn(t, pool, "Chemie 8")
	imWarenkorb := testdaten.LegeTitelAn(t, pool, "Chemie 8 im Warenkorb")
	nichtImWarenkorb := testdaten.LegeTitelAn(t, pool, "Chemie 8 nicht im Warenkorb")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 1, imWarenkorb)

	for _, s := range []struct {
		name, quelle string
		signale      int
	}{
		{"nicht im Warenkorb", nichtImWarenkorb, 0},
		{"im Warenkorb", imWarenkorb, 1},
	} {
		rec := tuertest.RufeAlsAdmin(t, bearbeiter, srv.FuehreTitelZusammen(), http.MethodPost,
			"/api/buecher/titel/"+ziel+"/zusammenfuehren", `{"quelle_id":"`+s.quelle+`"}`, map[string]string{"id": ziel})
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: Status %d: %s", s.name, rec.Code, rec.Body.String())
		}
		if n := signale("warenkorb"); n != s.signale {
			t.Errorf("%s: %d Signale warenkorb, erwartet %d", s.name, n, s.signale)
		}
	}
}
