package bestellung

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
)

// Eine Bestellung kennt ihren Topf (Migration 109), belegt an der echten Tür und an der
// Zeile in bestellungen_verlauf, nicht an der Anfrage.
//
// Ohne Topf: 400 an der Tür, keine Bestellung, keine reservierten Barcodes. Mit Topf: die
// Spalte trägt ihn, und die Kundennummer auf dem Beleg ist die des Topfs — die zweite
// Nummer des Händlers, falls hinterlegt, sonst die erste.

// bestelleMitTopf löst eine Bestellung über die echte Tür aus; mittel "" heißt:
// das Feld fehlt im Rumpf.
func bestelleMitTopf(t *testing.T, srv *Tueren, lieferantID, titelID, mittel string) *httptest.ResponseRecorder {
	t.Helper()
	topf := ""
	if mittel != "" {
		topf = fmt.Sprintf(`"mittel":%q,`, mittel)
	}
	rumpf := fmt.Sprintf(`{"supplier_id":%q,%s"items":[{"titel_id":%q,"menge":2,"preis":9.5,"generate_barcodes":false}]}`,
		lieferantID, topf, titelID)
	req := httptest.NewRequest(http.MethodPost, "/api/bestellungen", strings.NewReader(rumpf))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler := srv.BestellungAnlegen(service.NewBestellDienst(srv.DB, repository.NewKatalogAbfragen(srv.DB.Pool)))
	handler(rec, req)
	return rec
}

func TestBestellungOhneTopfWirdAbgewiesen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "OhneTopf", false)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-OhneTopf")

	for _, mittel := range []string{"", "kreis"} {
		rec := bestelleMitTopf(t, srv, lieferant, titel, mittel)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("mittel=%q: Status %d, erwartet 400: %s", mittel, rec.Code, rec.Body.String())
		}
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM bestellungen_verlauf WHERE lieferant_id = $1`, lieferant); n != 0 {
		t.Errorf("%d Bestellung(en) trotz fehlendem Topf angelegt", n)
	}
	// Keine Exemplare reserviert — die Prüfung sitzt vor dem ersten Datenbankzugriff.
	var exemplare int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM buecher_exemplare`).Scan(&exemplare); err != nil {
		t.Fatal(err)
	}
	if exemplare != 0 {
		t.Errorf("%d Exemplare reserviert, obwohl die Bestellung abgewiesen wurde", exemplare)
	}
}

func TestBestellungTraegtTopfUndKundennummerDesTopfs(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Topf")

	// Händler mit zweiter Kundennummer für den Schulträger …
	mitZweiter := testdaten.LegeLieferantAn(t, pool, "ZweiKonten", false)
	if _, err := pool.Exec(ctx, `UPDATE lieferanten SET kundennummer_schultraeger = 'BIB-77' WHERE id = $1`, mitZweiter); err != nil {
		t.Fatal(err)
	}
	// … und einer ohne.
	ohneZweite := testdaten.LegeLieferantAn(t, pool, "EinKonto", false)

	faelle := []struct {
		name, lieferant, mittel, kundennummer string
	}{
		{"Land nimmt die erste Nummer", mitZweiter, mitteltopf.Land, "K-ZweiKonten"},
		{"Schulträger nimmt die zweite Nummer", mitZweiter, mitteltopf.Schultraeger, "BIB-77"},
		{"Schulträger ohne zweite Nummer nimmt die erste", ohneZweite, mitteltopf.Schultraeger, "K-EinKonto"},
		// Eine Spende läuft beim Händler wie die Schülerbücherei.
		{"Spende nimmt die Nummer der Schülerbücherei", mitZweiter, mitteltopf.Spende, "BIB-77"},
		{"Spende ohne zweite Nummer nimmt die erste", ohneZweite, mitteltopf.Spende, "K-EinKonto"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			testdaten.LegeInWarenkorb(t, pool, f.mittel, 2, titel)
			rec := bestelleMitTopf(t, srv, f.lieferant, titel, f.mittel)
			if rec.Code != http.StatusOK {
				t.Fatalf("Status %d: %s", rec.Code, rec.Body.String())
			}
			var mittel, kundennummer string
			err := pool.QueryRow(ctx, `
				SELECT mittel, kundennummer FROM bestellungen_verlauf
				WHERE lieferant_id = $1 ORDER BY bestelldatum DESC LIMIT 1`, f.lieferant).Scan(&mittel, &kundennummer)
			if err != nil {
				t.Fatalf("Bestellung lesen: %v", err)
			}
			if mittel != f.mittel {
				t.Errorf("mittel = %q, erwartet %q", mittel, f.mittel)
			}
			if kundennummer != f.kundennummer {
				t.Errorf("kundennummer = %q, erwartet %q", kundennummer, f.kundennummer)
			}
		})
	}
}

// Der CHECK in der Datenbank ist die zweite Tür: Auch wer an Tür und Dienst vorbei
// schreibt, bekommt keinen Topf außerhalb des Vokabulars hinein.
func TestBestellungMittelPruefungInDerDatenbank(t *testing.T) {
	pool := pgtest.Pool(t)
	_, err := pool.Exec(context.Background(), `
		INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, mittel)
		VALUES ('x', 'x@example.invalid', 'kreis')`)
	if err == nil || !strings.Contains(err.Error(), "bestellungen_verlauf_mittel_check") {
		t.Errorf("CHECK greift nicht: %v", err)
	}
}
