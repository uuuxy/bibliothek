package repository

import (
	"context"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/betrag"
)

// Zwei Plätze tragen die Preise einer Rechnung ein, jeder an einer anderen Position. Die Summe der
// Bestellung trägt danach beide: Der zweite wartet auf den ersten und rechnet mit dessen Preis.
func TestAenderePositionspreis_ZweiZugleichHaltenDieSumme(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	var bestellung string
	if err := pool.QueryRow(ctx, `
		INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, gesamtbetrag)
		VALUES ('Preis-Zugleich', 'preis-zugleich@example.org', 20) RETURNING id::text`).Scan(&bestellung); err != nil {
		t.Fatalf("Bestellung anlegen: %v", err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM bestellungen_verlauf WHERE id = $1`, bestellung)
	})
	var eine, andere string
	for _, position := range []*string{&eine, &andere} {
		if err := pool.QueryRow(ctx, `
			INSERT INTO bestellungen_positionen (bestellung_id, titel_name, menge, einzelpreis)
			VALUES ($1, 'Preis-Zugleich', 1, 10) RETURNING id::text`, bestellung).Scan(position); err != nil {
			t.Fatalf("Position anlegen: %v", err)
		}
	}

	erster := beginne(t, pool)
	defer db.Verwerfe(ctx, erster)
	if _, err := erster.Exec(ctx, `UPDATE bestellungen_positionen SET einzelpreis = 30 WHERE id = $1`, eine); err != nil {
		t.Fatal(err)
	}
	if _, err := erster.Exec(ctx, `UPDATE bestellungen_verlauf SET gesamtbetrag = 40 WHERE id = $1`, bestellung); err != nil {
		t.Fatal(err)
	}
	zweiter := make(chan error, 1)
	go func() {
		_, _, _, err := AenderePositionspreis(ctx, pool, bestellung, andere, betrag.Cent(5000))
		zweiter <- err
	}()
	ueberschneidung(t, pool, erster, zweiter)
	if err := erster.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := wartet(t, zweiter); err != nil {
		t.Fatalf("der zweite Preis: %v", err)
	}

	var summe string
	if err := pool.QueryRow(ctx, `SELECT gesamtbetrag::text FROM bestellungen_verlauf WHERE id = $1`, bestellung).Scan(&summe); err != nil {
		t.Fatal(err)
	}
	if summe != "80.00" {
		t.Errorf("Summe der Bestellung %s, erwartet 80.00 (30 + 50)", summe)
	}
}
