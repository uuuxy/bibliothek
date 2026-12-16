package service_test

import (
	"context"
	"errors"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
)

// Ein Warenkorb mit zwei Positionen: Betrag und Menge der Bestellung sind die Summe über
// beide, und Zusammenfassung, Etiketten und Positionen nennen jede von ihnen.
func TestLegeBestellungAn_ZweiPositionenZaehlenZusammen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))

	lieferant := testdaten.LegeLieferantAn(t, pool, "Summen", false)
	erster := testdaten.LegeTitelAn(t, pool, "LMF-Summe Eins")
	zweiter := testdaten.LegeTitelAn(t, pool, "LMF-Summe Zwei")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 3, erster)
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, zweiter)

	res, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel: mitteltopf.Land, LieferantID: lieferant,
		Positionen: []service.BestellAuftragPosition{
			{TitelID: erster, Menge: 3, Preis: 1000, MitVorabBarcode: true},
			{TitelID: zweiter, Menge: 2, Preis: 450, MitVorabBarcode: true},
		},
	})
	if err != nil {
		t.Fatalf("Bestellung: %v", err)
	}
	if res.Menge != 5 || len(res.BestellteTitel) != 2 || len(res.Etiketten) != 5 {
		t.Errorf("Ergebnis: %d Exemplare, %d Zeilen, %d Etiketten; erwartet 5, 2 und 5",
			res.Menge, len(res.BestellteTitel), len(res.Etiketten))
	}

	var betrag float64
	var anzahl int
	if err := pool.QueryRow(ctx, `
		SELECT gesamtbetrag::float8, anzahl_exemplare FROM bestellungen_verlauf WHERE id = $1`,
		res.BestellungID).Scan(&betrag, &anzahl); err != nil {
		t.Fatalf("Bestellkopf lesen: %v", err)
	}
	// Nach den vorbelegten 12 % Nachlass der Lernmittelfreiheit: 3 × 8,80 € + 2 × 3,96 €.
	if betrag != 34.32 || anzahl != 5 {
		t.Errorf("Bestellkopf: %.2f Euro und %d Exemplare, erwartet 34,32 Euro und 5", betrag, anzahl)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM bestellungen_positionen WHERE bestellung_id = $1`, res.BestellungID); n != 2 {
		t.Errorf("%d Positionen geschrieben, erwartet 2", n)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_exemplare WHERE bestellung_id = $1`, res.BestellungID); n != 5 {
		t.Errorf("%d Exemplare an der Bestellung, erwartet 5", n)
	}
}

// Ohne gültigen Topf legt das Anlegen nichts an, auch wenn kein Aufrufer vorher prüft: Die
// Tür prüft den Topf selbst, das Anlegen ist die zweite Stelle. Abgelehnt wird mit dem Fehler
// des Vokabulars, bevor ein Barcode reserviert ist.
func TestLegeBestellungAn_OhneGueltigenTopfEntstehtNichts(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
	lieferant := testdaten.LegeLieferantAn(t, pool, "Ohne Topf", true)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Ohne-Topf")

	for _, mittel := range []string{"", "kreis"} {
		res, err := svc.LegeAn(ctx, service.BestellAuftrag{
			Mittel: mittel, LieferantID: lieferant,
			Positionen: []service.BestellAuftragPosition{{TitelID: titel, Menge: 2, Preis: 1000, MitVorabBarcode: true}},
		})
		if !errors.Is(err, mitteltopf.ErrUngueltig) {
			t.Errorf("Topf %q: Fehler %v und Ergebnis %+v, erwartet mitteltopf.ErrUngueltig", mittel, err, res)
		}
	}
	var bestellungen, exemplare int
	if err := pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM bestellungen_verlauf WHERE lieferant_id = $1),
		       (SELECT count(*) FROM buecher_exemplare WHERE titel_id = $2)`, lieferant, titel).Scan(&bestellungen, &exemplare); err != nil {
		t.Fatalf("zählen: %v", err)
	}
	if bestellungen != 0 || exemplare != 0 {
		t.Errorf("ohne gültigen Topf entstanden %d Bestellungen und %d Exemplare", bestellungen, exemplare)
	}
}

// Jede Spalte einer Position trägt ihr Feld: Titel und ISBN als Abschrift, Menge, Einzelpreis
// und die Angabe zum Vorab-Barcode. Die Anweisung reiht die Werte nach ihrer Stelle auf;
// deshalb sind sie je Feld und je Position verschieden.
func TestLegeBestellungAn_JedePositionStehtInIhrenSpalten(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
	lieferant := testdaten.LegeLieferantAn(t, pool, "Spalten", false)
	erster := testdaten.LegeTitelAn(t, pool, "LMF-Spalte Eins")
	zweiter := testdaten.LegeTitelAn(t, pool, "LMF-Spalte Zwei")
	for titel, isbn := range map[string]string{erster: "9783161484100", zweiter: "9780306406157"} {
		if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET isbn = $2 WHERE id = $1`, titel, isbn); err != nil {
			t.Fatalf("ISBN setzen: %v", err)
		}
	}
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 3, erster)
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, zweiter)

	res, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel: mitteltopf.Land, LieferantID: lieferant,
		Positionen: []service.BestellAuftragPosition{
			{TitelID: erster, Menge: 3, Preis: 1050, MitVorabBarcode: true},
			{TitelID: zweiter, Menge: 2, Preis: 425, MitVorabBarcode: false},
		},
	})
	if err != nil {
		t.Fatalf("Bestellung: %v", err)
	}

	type position struct {
		TitelID, TitelName, ISBN string
		Menge                    int
		Einzelpreis              float64
		MitVorabBarcode          bool
	}
	zeilen, err := pool.Query(ctx, `
		SELECT titel_id::text, titel_name, isbn, menge, einzelpreis::float8, mit_vorab_barcode
		FROM bestellungen_positionen WHERE bestellung_id = $1 ORDER BY titel_name`, res.BestellungID)
	if err != nil {
		t.Fatalf("Positionen lesen: %v", err)
	}
	defer zeilen.Close()
	var ist []position
	for zeilen.Next() {
		var p position
		if err := zeilen.Scan(&p.TitelID, &p.TitelName, &p.ISBN, &p.Menge, &p.Einzelpreis, &p.MitVorabBarcode); err != nil {
			t.Fatalf("Position lesen: %v", err)
		}
		ist = append(ist, p)
	}
	if err := zeilen.Err(); err != nil {
		t.Fatalf("Positionen lesen: %v", err)
	}
	will := []position{
		{TitelID: erster, TitelName: "LMF-Spalte Eins", ISBN: "9783161484100", Menge: 3, Einzelpreis: 10.5, MitVorabBarcode: true},
		{TitelID: zweiter, TitelName: "LMF-Spalte Zwei", ISBN: "9780306406157", Menge: 2, Einzelpreis: 4.25, MitVorabBarcode: false},
	}
	if len(ist) != len(will) {
		t.Fatalf("%d Positionen gelesen, erwartet %d: %+v", len(ist), len(will), ist)
	}
	for i := range will {
		if ist[i] != will[i] {
			t.Errorf("Position %d: %+v, erwartet %+v", i+1, ist[i], will[i])
		}
	}
}
