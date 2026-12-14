package bestellung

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
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Detailansicht einer Bestellung steht und fällt mit zwei Verbindungen, die beide
// unsichtbar reissen können:
//
//  1. bestellungen_positionen → buecher_titel (Autor, Verlag, Cover)
//  2. buecher_exemplare.bestellung_id → die tatsächlich gelieferten Bücher
//
// Punkt 2 ist der eigentliche Zugewinn (Migration 063). Ein Test, der nur den Statuscode
// prüft, würde 200 und eine leere Exemplarliste durchwinken, also genau den Zustand, in dem
// die aufklappende Zeile nichts wert wäre.
//
// Nullbare Spalten sind hier kein Nebenschauplatz: autor, verlag und cover_url dürfen
// leer sein, und ein NULL in einem nicht-nullbaren Go-Typ ist in diesem Projekt eine
// wiederkehrende 500er-Quelle. Der Test legt deshalb einen Titel mit und einen ohne
// diese Angaben an.

func holeDetail(t *testing.T, srv *Tueren, pool *pgxpool.Pool, bestellungID string) repository.BestellungDetail {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/bestellhistorie/"+bestellungID, nil)
	req.SetPathValue("id", bestellungID)
	rec := httptest.NewRecorder()
	srv.Bestelldetail(repository.NewBestelldetailAbfragen(pool)).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Detail Status = %d, body: %s", rec.Code, rec.Body.String())
	}

	var d repository.BestellungDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("Detail lesen: %v", err)
	}
	return d
}

// exemplarAusBestellung legt ein Exemplar an, das seine Herkunft kennt — genau das, was
// BestellDienst.LegeAn beim Bestellen tut.
func exemplarAusBestellung(t *testing.T, pool *pgxpool.Pool, titelID, bestellungID, barcode string, etikettGedruckt bool) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO buecher_exemplare (titel_id, barcode_id, bestellung_id, etikett_gedruckt)
		VALUES ($1, $2, $3, $4)
	`, titelID, barcode, bestellungID, etikettGedruckt)
	if err != nil {
		t.Fatalf("Exemplar %s anlegen: %v", barcode, err)
	}
}

func TestBestelldetail_ZeigtTitelangabenUndGelieferteExemplare(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Detail", true)
	bestellung := bestellungFuerLieferant(t, pool, lieferant)

	// Ein vollständig gepflegter Titel …
	var mitAngaben string
	if err := pool.QueryRow(ctx, `
		INSERT INTO buecher_titel (titel, autor, verlag, isbn, cover_url)
		VALUES ('Lambacher Schweizer 7', 'Ruth Zeidler', 'Klett', '9783127338713', '/uploads/cover/ls7.webp')
		RETURNING id`).Scan(&mitAngaben); err != nil {
		t.Fatalf("Titel mit Angaben: %v", err)
	}
	// … und einer, bei dem autor/verlag/cover_url NULL sind.
	ohneAngaben := testdaten.LegeTitelAn(t, pool, "Titel ohne Angaben")

	for _, p := range []struct {
		titelID string
		name    string
		menge   int
		preis   float64
	}{
		{mitAngaben, "Lambacher Schweizer 7", 2, 24.50},
		{ohneAngaben, "Titel ohne Angaben", 1, 10.00},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, isbn, menge, einzelpreis)
			VALUES ($1, $2, $3, '', $4, $5)
		`, bestellung, p.titelID, p.name, p.menge, p.preis); err != nil {
			t.Fatalf("Position %s: %v", p.name, err)
		}
	}

	// Zwei Exemplare aus dieser Bestellung, eines davon noch ohne Etikett …
	exemplarAusBestellung(t, pool, mitAngaben, bestellung, "DETAIL-0001", true)
	exemplarAusBestellung(t, pool, mitAngaben, bestellung, "DETAIL-0002", false)
	// … und eines desselben Titels ohne Bestellbezug (Altbestand). Es darf nicht
	// auftauchen: Sonst zeigte der Beleg Bücher, die nie in diesem Karton lagen.
	testdaten.LegeExemplarAn(t, pool, mitAngaben, "ALTBESTAND-1", true, "")

	detail := holeDetail(t, srv, pool, bestellung)

	if len(detail.Positionen) != 2 {
		t.Fatalf("Positionen = %d, erwartet 2", len(detail.Positionen))
	}

	// Sortiert nach titel_name: "Lambacher …" vor "Titel ohne Angaben".
	gepflegt := detail.Positionen[0]
	if gepflegt.Autor != "Ruth Zeidler" || gepflegt.Verlag != "Klett" {
		t.Errorf("Autor/Verlag = %q/%q, erwartet Ruth Zeidler/Klett", gepflegt.Autor, gepflegt.Verlag)
	}
	if gepflegt.CoverURL != "/uploads/cover/ls7.webp" {
		t.Errorf("CoverURL = %q — ohne Cover ist die Ansicht nur eine schmalere Tabelle", gepflegt.CoverURL)
	}
	if gepflegt.Gesamtpreis != 4900 {
		t.Errorf("Gesamtpreis = %v, erwartet 49.00 (2 × 24,50)", gepflegt.Gesamtpreis)
	}

	// NULL-Spalten kommen als leere Zeichenkette an, nicht als 500.
	leer := detail.Positionen[1]
	if leer.Autor != "" || leer.Verlag != "" || leer.CoverURL != "" {
		t.Errorf("ungepflegter Titel: Autor=%q Verlag=%q Cover=%q, erwartet jeweils leer",
			leer.Autor, leer.Verlag, leer.CoverURL)
	}

	// Der eigentliche Zugewinn: die Exemplare dieser Lieferung, mit ihren Nummern.
	if len(detail.Exemplare) != 2 {
		t.Fatalf("Exemplare = %d, erwartet 2 (Altbestand ohne bestellung_id gehört nicht dazu)",
			len(detail.Exemplare))
	}
	barcodes := map[string]bool{}
	for _, e := range detail.Exemplare {
		barcodes[e.BarcodeID] = e.EtikettGedruckt
		if e.TitelName != "Lambacher Schweizer 7" {
			t.Errorf("Exemplar %s trägt Titel %q", e.BarcodeID, e.TitelName)
		}
	}
	if gedruckt, ok := barcodes["DETAIL-0001"]; !ok || !gedruckt {
		t.Errorf("DETAIL-0001 fehlt oder gilt als ungedruckt: %v/%v", ok, gedruckt)
	}
	if gedruckt, ok := barcodes["DETAIL-0002"]; !ok || gedruckt {
		t.Errorf("DETAIL-0002 fehlt oder gilt als gedruckt: %v/%v", ok, gedruckt)
	}
	if barcodes["ALTBESTAND-1"] {
		t.Error("Altbestand ohne bestellung_id steht im Beleg dieser Bestellung")
	}
}

// Die geöffnete Bestellung nennt, bis wann der Händler über seinen Link bestätigen kann
// (BestellStatusBlock). Ohne das Feld stünde dort nur, dass ein Link unterwegs ist.
func TestBestelldetail_NenntDenAblaufDesLinks(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	mitLink := bestellungFuerLieferant(t, pool, testdaten.LegeLieferantAn(t, pool, "Musterbuch", true))
	ist, will := holeDetail(t, srv, pool, mitLink).LinkGueltigBis, linkEnde(t, pool, mitLink)
	if ist == nil || !ist.Equal(will) {
		t.Errorf("Ablauf des Links = %v, erwartet %v", ist, will)
	}

	ohneLink := bestellungFuerLieferant(t, pool, testdaten.LegeLieferantAn(t, pool, "Buchhandlung", false))
	if ist := holeDetail(t, srv, pool, ohneLink).LinkGueltigBis; ist != nil {
		t.Errorf("Ablauf ohne Link = %v, erwartet keinen", ist)
	}
}

// Eine unbekannte ID ist ein veralteter Verweis, keine Störung. 404 statt 500, sonst
// ersetzt der Sanitizer die Meldung durch "interner Datenbankfehler" und der Benutzer
// erfährt nie, dass die Bestellung schlicht nicht mehr existiert.
func TestBestelldetail_UnbekannteBestellungIst404(t *testing.T) {
	pool := pgtest.Pool(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	const unbekannt = "00000000-0000-0000-0000-0000000000ff"
	req := httptest.NewRequest(http.MethodGet, "/api/bestellhistorie/"+unbekannt, nil)
	req.SetPathValue("id", unbekannt)
	rec := httptest.NewRecorder()
	srv.Bestelldetail(repository.NewBestelldetailAbfragen(pool)).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("Status = %d, erwartet 404 — Rumpf: %s", rec.Code, rec.Body.String())
	}
}

// Zwei Titel mit demselben Wortlaut in einer Lieferung, etwa Schülerbuch und Arbeitsheft, mit
// verschränkten Barcodes: Die Exemplare kommen je Titel zusammen, darin nach Barcode. Die Ansicht
// bündelt aufeinanderfolgende Exemplare desselben Titels; kämen sie verschränkt, zerfiele jeder
// Titel in Gruppen von einem Stück.
func TestBestelldetail_GleicherTitelKommtJeKennungZusammen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Gleichnamig", true)
	bestellung := bestellungFuerLieferant(t, pool, lieferant)
	buch := testdaten.LegeTitelAn(t, pool, "Green Line 3")
	heft := testdaten.LegeTitelAn(t, pool, "Green Line 3")
	exemplarAusBestellung(t, pool, buch, bestellung, "GL-0001", true)
	exemplarAusBestellung(t, pool, heft, bestellung, "GL-0002", true)
	exemplarAusBestellung(t, pool, buch, bestellung, "GL-0003", true)
	exemplarAusBestellung(t, pool, heft, bestellung, "GL-0004", true)

	detail := holeDetail(t, srv, pool, bestellung)

	barcodes := make([]string, 0, len(detail.Exemplare))
	for _, e := range detail.Exemplare {
		barcodes = append(barcodes, e.BarcodeID)
	}
	// Welcher der beiden Titel vorn steht, entscheidet seine Kennung; beide Reihen sind richtig.
	reihe := strings.Join(barcodes, " ")
	if reihe != "GL-0001 GL-0003 GL-0002 GL-0004" && reihe != "GL-0002 GL-0004 GL-0001 GL-0003" {
		t.Errorf("Exemplare in der Reihe %q, erwartet je Titel zusammen und darin nach Barcode", reihe)
	}
}
