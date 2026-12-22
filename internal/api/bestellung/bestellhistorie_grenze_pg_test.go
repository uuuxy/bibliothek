package bestellung

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Die Bestellhistorie ist gedeckelt — und ihre Kennzahlen sind es nicht.
//
// Beides gehört zusammen geprüft: Ein Limit allein macht aus den Ausgaben des Jahres still eine
// Teilsumme, die aussieht wie die ganze Summe. Genau das wäre schlimmer als der lange
// Ladevorgang, den das Limit behebt (2,45 MB / 3,9 s auf einer gewachsenen Datenbank).
//
// Die Tests messen Differenzen statt absoluter Zahlen: Sie teilen sich die Test-DB mit
// dem übrigen Paket, und eine Erwartung wie „genau 6 Bestellungen" wäre grün, solange
// dieser Test allein läuft, und rot in der vollen Suite.

func holeHistorie(t *testing.T, srv *Tueren, query string) []repository.BestellVerlaufEintrag {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/bestellhistorie"+query, nil)
	rec := httptest.NewRecorder()
	srv.Bestellhistorie().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Historie Status = %d, body: %s", rec.Code, rec.Body.String())
	}

	var orders []repository.BestellVerlaufEintrag
	if err := json.Unmarshal(rec.Body.Bytes(), &orders); err != nil {
		t.Fatalf("Historie lesen: %v", err)
	}
	return orders
}

func holeUebersicht(t *testing.T, srv *Tueren) bestellhistorieUebersicht {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.BestellhistorieUebersicht().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/bestellhistorie/uebersicht", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("Übersicht Status = %d, body: %s", rec.Code, rec.Body.String())
	}

	var u bestellhistorieUebersicht
	if err := json.Unmarshal(rec.Body.Bytes(), &u); err != nil {
		t.Fatalf("Übersicht lesen: %v", err)
	}
	return u
}

func TestBestellhistorie_UebersichtZaehltAlleTrotzLimit(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	vorher := holeUebersicht(t, srv)

	mitBestaetigung := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Uebersicht", true)
	ohneBestaetigung := testdaten.LegeLieferantAn(t, pool, "Normalo-Uebersicht", false)

	// Drei wartende, eine bestätigte, eine mit gescheiterter Mail, zwei ohne den externen Schritt.
	for i := 0; i < 3; i++ {
		bestellungFuerLieferant(t, pool, mitBestaetigung)
	}
	bestaetigte := bestellungFuerLieferant(t, pool, mitBestaetigung)
	if _, err := srv.bestaetigeBestellung(ctx, bestaetigte, "", "", "lieferant"); err != nil {
		t.Fatalf("bestätigen: %v", err)
	}
	vermerkeScheitern(t, pool, bestellungFuerLieferant(t, pool, mitBestaetigung))
	for i := 0; i < 2; i++ {
		bestellungFuerLieferant(t, pool, ohneBestaetigung)
	}

	// Das Limit greift auf der Liste …
	if geladen := holeHistorie(t, srv, "?limit=2"); len(geladen) != 2 {
		t.Fatalf("mit limit=2 geladen: %d Bestellungen, erwartet 2", len(geladen))
	}

	// … die Kennzahlen sehen davon unbeeindruckt alle sieben neuen Bestellungen.
	nachher := holeUebersicht(t, srv)
	if delta := nachher.Gesamt - vorher.Gesamt; delta != 7 {
		t.Errorf("Gesamt stieg um %d, erwartet 7", delta)
	}
	// Nur Lieferanten mit dem externen Schritt können warten — die zwei Bestellungen bei
	// „Normalo" dürfen den Zähler nicht aufblähen, sonst sucht jemand eine Bestätigung,
	// die es für diesen Händler gar nicht gibt. Wessen Mail nicht rausging, der wartet auch nicht:
	// Der Händler kennt die Bestellung nicht.
	if delta := nachher.OffeneBestaetigungen - vorher.OffeneBestaetigungen; delta != 3 {
		t.Errorf("OffeneBestaetigungen stiegen um %d, erwartet 3", delta)
	}
	if delta := nachher.MailsGescheitert - vorher.MailsGescheitert; delta != 1 {
		t.Errorf("MailsGescheitert stiegen um %d, erwartet 1", delta)
	}
	if delta := nachher.ExemplareImJahr - vorher.ExemplareImJahr; delta != 21 {
		t.Errorf("ExemplareImJahr stiegen um %d, erwartet 21 (7 × 3)", delta)
	}
}

// Die Obergrenze muss auch dann halten, wenn jemand ?limit=99999 anhängt — sonst wäre
// der Deckel eine Bitte und keine Grenze.
func TestBestellhistorie_HoechstgrenzeIstNichtVerhandelbar(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Masse", true)
	// In einer Anweisung, damit der Test schnell bleibt: mehr Zeilen als die Obergrenze.
	if _, err := pool.Exec(ctx, `
		INSERT INTO bestellungen_verlauf (lieferant_id, lieferant_name, lieferant_email, kundennummer, anzahl_exemplare)
		SELECT $1, 'Massen-Test', 'masse@example.invalid', 'K-MASSE', 1 FROM generate_series(1, $2)
	`, lieferant, bestellhistorieHoechstGrenze+20); err != nil {
		t.Fatalf("Massendaten anlegen: %v", err)
	}

	if geladen := holeHistorie(t, srv, "?limit=99999"); len(geladen) != bestellhistorieHoechstGrenze {
		t.Fatalf("geladen: %d, erwartet %d (Obergrenze)", len(geladen), bestellhistorieHoechstGrenze)
	}
	if geladen := holeHistorie(t, srv, ""); len(geladen) != bestellhistorieVorgabeGrenze {
		t.Fatalf("ohne Parameter geladen: %d, erwartet %d (Vorgabe)", len(geladen), bestellhistorieVorgabeGrenze)
	}
}

// Positionen dürfen nur für die geladenen Bestellungen kommen. Holte die Abfrage die
// Positionen aller Bestellungen und würfe die überzähligen beim Zuordnen weg, bliebe das trotz
// der Grenze der teuerste Teil der Anfrage.
func TestBestellhistorie_PositionenNurFuerGeladeneBestellungen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Positionen", true)
	for i := 0; i < 3; i++ {
		id := bestellungFuerLieferant(t, pool, lieferant)
		if _, err := pool.Exec(ctx, `
			INSERT INTO bestellungen_positionen (bestellung_id, titel_name, isbn, menge, einzelpreis)
			VALUES ($1, 'Titel', '', 1, 0)`, id); err != nil {
			t.Fatalf("Position anlegen: %v", err)
		}
	}

	geladen := holeHistorie(t, srv, "?limit=1")
	if len(geladen) != 1 {
		t.Fatalf("geladen = %d, erwartet 1", len(geladen))
	}
	if len(geladen[0].Positionen) != 1 {
		t.Fatalf("Positionen = %d, erwartet 1 — die Zuordnung muss auch mit Limit stimmen", len(geladen[0].Positionen))
	}
}
