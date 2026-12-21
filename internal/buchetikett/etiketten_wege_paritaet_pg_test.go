package buchetikett

import (
	"context"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
)

// Dieselben Daten auf beiden Wegen zum Etikett. Das Druck-Center bekommt Anschaffungsjahr,
// Signatur und Topf von ErgaenzeServerfelder, der Lieferanten-Link von LadeDerBestellung: zwei
// Abfragen für dieselbe Frage. Wer eine erweitert und die andere vergisst, bekommt zwei
// verschiedene Aufkleber für dasselbe Buch, und jeder Weg für sich funktioniert.
//
// Verglichen wird, was der Server auf das Etikett bringt; Titel und Autor schickt im
// Druck-Center der Browser mit. Die ISBN zeichnet keiner der Erzeuger.
func TestEtikettenDatenSindAufBeidenWegenGleich(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))

	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Paritaet", true)
	// Die Signatur ist gesetzt: Zwei leere Felder wären auf beiden Wegen gleich, auch wenn eine
	// der Abfragen das Feld nicht läse.
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "LMF-Paritaet", "LMF-Deutsch 5")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 3, titel)

	res, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel:      mitteltopf.Land,
		LieferantID: lieferant,
		Positionen:  []service.BestellAuftragPosition{{TitelID: titel, Menge: 3, Preis: 1000, MitVorabBarcode: true}},
	})
	if err != nil {
		t.Fatalf("Bestellung: %v", err)
	}

	// Weg 1: Lieferantenseite hinter dem Bestätigungs-Link
	lieferantenweg, err := LadeDerBestellung(ctx, pool, res.BestellungID)
	if err != nil {
		t.Fatalf("Lieferanten-Etiketten laden: %v", err)
	}
	if len(lieferantenweg) != 3 {
		t.Fatalf("Lieferantenweg %d Etiketten, erwartet 3", len(lieferantenweg))
	}

	// Weg 2: ein Druckauftrag des Druck-Centers mit denselben Nummern, wie der Browser ihn schickt
	druckcenter := make([]Etikett, 0, len(lieferantenweg))
	for _, e := range lieferantenweg {
		druckcenter = append(druckcenter, Etikett{BarcodeID: e.BarcodeID, Titel: e.Titel, Autor: e.Autor})
	}
	ErgaenzeServerfelder(ctx, pool, druckcenter)

	for i, eigen := range druckcenter {
		fremd := lieferantenweg[i]
		felder := []struct{ name, a, b string }{
			{"Anschaffungsjahr", eigen.AnschaffungsJahr, fremd.AnschaffungsJahr},
			{"Signatur", eigen.Signatur, fremd.Signatur},
			{"Topf", eigen.Topf, fremd.Topf},
		}
		for _, f := range felder {
			if f.a == "" {
				t.Errorf("Exemplar %s: %s ist im Druck-Center leer, der Vergleich prüft an diesem Feld nichts",
					eigen.BarcodeID, f.name)
			}
			if f.a != f.b {
				t.Errorf("Exemplar %s: %s unterscheidet sich — Druck-Center %q, Lieferantenweg %q.\n"+
					"→ Beide Abfragen müssen dieselben Felder liefern, sonst trägt dasselbe Buch "+
					"je nach Druckweg einen anderen Aufkleber.", eigen.BarcodeID, f.name, f.a, f.b)
			}
		}
	}
}

// Ein ausgesondertes Exemplar steht nicht im Regal; ein Etikett dafür wäre immer falsch
// (repository.EtikettOffenBedingung). Der Händler bekommt über den Link, die erneute Mail und die
// Mail zum Topfwechsel deshalb nur die Etiketten der übrigen.
func TestLadeDerBestellung_OhneAusgesonderteExemplare(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Ausgesondert", true)
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "LMF-Ausgesondert", "LMF-Deutsch 5")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 3, titel)
	res, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel:      mitteltopf.Land,
		LieferantID: lieferant,
		Positionen:  []service.BestellAuftragPosition{{TitelID: titel, Menge: 3, Preis: 1000, MitVorabBarcode: true}},
	})
	if err != nil {
		t.Fatalf("Bestellung: %v", err)
	}
	vorher, err := LadeDerBestellung(ctx, pool, res.BestellungID)
	if err != nil || len(vorher) != 3 {
		t.Fatalf("vor dem Aussondern %d Etiketten (%v), erwartet 3", len(vorher), err)
	}
	// Ausgesondert wird ein bestelltes Exemplar wie in der Buchakte; es verlässt damit den Zulauf.
	weg := vorher[0].BarcodeID
	var exemplarID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM buecher_exemplare WHERE barcode_id = $1`, weg).Scan(&exemplarID); err != nil {
		t.Fatalf("Exemplar %s: %v", weg, err)
	}
	bearbeiter := testdaten.LegeKollegiumskontoAn(t, pool, "etikett-ausgesondert@test.invalid")
	if _, err := repository.NewKatalogAbfragen(pool).SondereExemplarAus(ctx, exemplarID, "AUSSORTIERT", bearbeiter); err != nil {
		t.Fatalf("aussondern: %v", err)
	}

	nachher, err := LadeDerBestellung(ctx, pool, res.BestellungID)
	if err != nil {
		t.Fatalf("Etiketten laden: %v", err)
	}
	if len(nachher) != 2 {
		t.Errorf("nach dem Aussondern %d Etiketten, erwartet 2", len(nachher))
	}
	for _, e := range nachher {
		if e.BarcodeID == weg {
			t.Errorf("Etikett für das ausgesonderte Exemplar %s", weg)
		}
	}
}
