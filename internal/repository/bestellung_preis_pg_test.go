package repository

import (
	"context"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/testdaten"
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
		_, err := AenderePositionspreis(ctx, pool, bestellung, andere, betrag.Cent(5000))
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

// Eine Bestellung aus der Übernahme ohne Nachlass trägt Preise nach Rabatt und die Summe ihres
// Dokuments, die die je Buch gerundeten Preise um einen Cent verfehlt. Ein neuer Preis ändert den
// Einkaufspreis der Exemplare und die Summe um seine Zeile; der Listenpreis des Buchs bleibt.
func TestAenderePositionspreis_PreiseWieBezahltBehaltenListenpreisUndDokument(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	titel := testdaten.LegeTitelAn(t, pool, "Preis-wie-bezahlt")
	exemplar := testdaten.LegeExemplarAn(t, pool, titel, "B-PWB-1", true, "")
	var bestellung, position, andere string
	if err := pool.QueryRow(ctx, `
		INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, gesamtbetrag, herkunft)
		VALUES ('Preis-wie-bezahlt', 'preis-wie-bezahlt@example.org', 36.93, 'altsoftware') RETURNING id::text`).Scan(&bestellung); err != nil {
		t.Fatalf("Bestellung anlegen: %v", err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM buecher_exemplare WHERE id = $1`, exemplar)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM bestellungen_verlauf WHERE id = $1`, bestellung)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM buecher_titel WHERE id = $1`, titel)
	})
	if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET listenpreis = 12.10 WHERE id = $1`, titel); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET bestellung_id = $1, einkaufspreis = 10.65 WHERE id = $2`, bestellung, exemplar); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, menge, einzelpreis)
		VALUES ($1, $2, 'Preis-wie-bezahlt', 3, 10.65) RETURNING id::text`, bestellung, titel).Scan(&position); err != nil {
		t.Fatalf("Position anlegen: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO bestellungen_positionen (bestellung_id, titel_name, menge, einzelpreis)
		VALUES ($1, 'Andere Zeile', 1, 4.99) RETURNING id::text`, bestellung).Scan(&andere); err != nil {
		t.Fatalf("Position anlegen: %v", err)
	}
	stand := func() (summe, listenpreis, einkaufspreis string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `
			SELECT b.gesamtbetrag::text, t.listenpreis::text, e.einkaufspreis::text
			FROM bestellungen_verlauf b, buecher_titel t, buecher_exemplare e
			WHERE b.id = $1 AND t.id = $2 AND e.id = $3`, bestellung, titel, exemplar).Scan(&summe, &listenpreis, &einkaufspreis); err != nil {
			t.Fatal(err)
		}
		return summe, listenpreis, einkaufspreis
	}

	kopf, err := NewBestelldetailAbfragen(pool).Lade(ctx, bestellung)
	if err != nil {
		t.Fatal(err)
	}
	if !kopf.PreiseWieBezahlt {
		t.Error("Die Bestellung aus der Übernahme ohne Nachlass nennt ihre Preise nicht wie bezahlt")
	}
	a, err := AenderePositionspreis(ctx, pool, bestellung, position, 1100)
	if err != nil {
		t.Fatal(err)
	}
	if a.Alt != 1065 || a.Exemplare != 1 || a.ListenpreisGesetzt {
		t.Errorf("Änderung %+v, erwartet Alt 1065, ein Exemplar, Listenpreis nicht gesetzt", a)
	}
	if summe, listenpreis, einkaufspreis := stand(); summe != "37.98" || listenpreis != "12.10" || einkaufspreis != "11.00" {
		t.Errorf("Summe %s, Listenpreis %s, Einkaufspreis %s; erwartet 37.98 (36.93 + 3 × 0.35), 12.10, 11.00",
			summe, listenpreis, einkaufspreis)
	}

	// Beide Zeilen auf null: Die Summe fiele einen Cent unter null und bleibt bei null.
	for _, p := range []string{position, andere} {
		if _, err := AenderePositionspreis(ctx, pool, bestellung, p, 0); err != nil {
			t.Fatal(err)
		}
	}
	if summe, _, _ := stand(); summe != "0.00" {
		t.Errorf("Summe %s nach beiden Zeilen auf null, erwartet 0.00", summe)
	}
}
