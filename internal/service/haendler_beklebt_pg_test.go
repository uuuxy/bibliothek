package service_test

import (
	"context"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Händler, die die Bücher vor der Lieferung selbst mit unseren Barcodes bekleben.
//
// etikett_gedruckt am Exemplar bedeutet „wir haben gedruckt", nicht „am Buch klebt ein
// Etikett". Ohne eigenes Merkmal wäre ein fertig beklebt geliefertes Buch von einem unbeklebten
// nicht zu unterscheiden: Es stünde dauerhaft auf der Nachdruck-Liste und entwertete den
// Hinweis im Bestellwesen mit einer Zahl, die niemand abarbeiten kann.
//
// Warum ein Go-Test und kein E2E: Der Weg über POST /api/bestellungen verschickt die Bestellung
// per Mail. Der lokale Stack trägt den echten Schulserver in der Umgebung — ein Test, der dort
// Bestellmails auslöst, ist das Risiko nicht wert. BestellDienst.LegeAn ist ohnehin die Stelle,
// an der entschieden wird; hier wird sie direkt geprüft.

// offeneEtiketten zählt, wie viele Exemplare des Titels auf der Nachdruck-Liste stünden.
// Bewusst dieselbe Bedingung wie repository.EtikettOffenBedingung.
func offeneEtiketten(t *testing.T, pool *pgxpool.Pool, titelID string) int {
	t.Helper()
	var n int
	err := pool.QueryRow(context.Background(), `
		SELECT count(*) FROM buecher_exemplare e
		WHERE e.titel_id = $1 AND e.etikett_gedruckt = false AND e.ist_ausgesondert = false
	`, titelID).Scan(&n)
	if err != nil {
		t.Fatalf("offene Etiketten zählen: %v", err)
	}
	return n
}

func TestLegeBestellungAn_HaendlerBeklebtSelbst(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))

	beklebtID := testdaten.LegeLieferantAn(t, pool, "Beklebt", true)
	selbstID := testdaten.LegeLieferantAn(t, pool, "Selbst", false)

	titelBeklebt := testdaten.LegeTitelAn(t, pool, "LMF-Beklebt")
	titelSelbst := testdaten.LegeTitelAn(t, pool, "LMF-Selbst")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titelBeklebt, titelSelbst)

	if _, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel:      mitteltopf.Land,
		LieferantID: beklebtID,
		Positionen:  []service.BestellAuftragPosition{{TitelID: titelBeklebt, Menge: 2, Preis: 1000, MitVorabBarcode: true}},
	}); err != nil {
		t.Fatalf("Bestellung beim beklebenden Händler: %v", err)
	}

	if _, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel:      mitteltopf.Land,
		LieferantID: selbstID,
		Positionen:  []service.BestellAuftragPosition{{TitelID: titelSelbst, Menge: 2, Preis: 1000, MitVorabBarcode: true}},
	}); err != nil {
		t.Fatalf("Bestellung beim normalen Händler: %v", err)
	}

	// Der Kern: Wer beklebt liefert, erzeugt keine offenen Etiketten.
	if n := offeneEtiketten(t, pool, titelBeklebt); n != 0 {
		t.Errorf("beklebt gelieferte Exemplare gelten als erledigt: offen = %d, erwartet 0", n)
	}

	// Gegenprobe im selben Lauf — sonst bewiese der Test nur, dass die Abfrage nichts findet.
	if n := offeneEtiketten(t, pool, titelSelbst); n != 2 {
		t.Errorf("selbst zu beklebende Exemplare bleiben offen: offen = %d, erwartet 2", n)
	}

	// Die Barcodes müssen trotzdem entstehen: Ohne sie hätte der Händler nichts
	// aufzukleben, und die Annahme „kommt beklebt an" wäre falsch.
	var mitBarcode int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM buecher_exemplare WHERE titel_id = $1 AND barcode_id <> ''
	`, titelBeklebt).Scan(&mitBarcode); err != nil {
		t.Fatalf("Barcodes zählen: %v", err)
	}
	if mitBarcode != 2 {
		t.Errorf("Exemplare müssen Barcodes tragen: %d von 2", mitBarcode)
	}
}

// Die Etiketten im Lieferanten-Mailanhang entstehen aus BestellDienst.LegeAn, nicht aus dem
// Druck-Center-Pfad (buchetikett.ErgaenzeServerfelder) — die Signatur muss deshalb hier ankommen, über
// die echte Kette KatalogAbfragen.LadeTitel → buchetikett.Etikett. Ein Unit-Test, der Signatur
// direkt ans Struct schreibt, beweist das nicht: Genau so blieb sie im Mailanhang leer.
func TestLegeBestellungAn_EtikettenTragenSignatur(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))

	lieferant := testdaten.LegeLieferantAn(t, pool, "MitSignatur", false)
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "Deutschbuch 5", "LMF-Deutsch 5")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 1, titel)

	res, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel:      mitteltopf.Land,
		LieferantID: lieferant,
		Positionen:  []service.BestellAuftragPosition{{TitelID: titel, Menge: 1, Preis: 1000, MitVorabBarcode: true}},
	})
	if err != nil {
		t.Fatalf("Bestellung: %v", err)
	}

	if len(res.Etiketten) != 1 {
		t.Fatalf("Labels = %d, erwartet 1", len(res.Etiketten))
	}
	if got := res.Etiketten[0].Signatur; got != "LMF-Deutsch 5" {
		t.Errorf("Label-Signatur = %q, erwartet %q — der Mailanhang an den Lieferanten bliebe ohne Signatur", got, "LMF-Deutsch 5")
	}
}

// Ohne erzeugten Barcode steht für die Position nichts auf dem Bogen — der Händler kann
// nichts aufkleben, also bleibt das Etikett unsere Aufgabe, auch wenn er sonst beklebt.
func TestLegeBestellungAn_BeklebenderHaendlerOhneBarcodebogen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))

	lieferant := testdaten.LegeLieferantAn(t, pool, "BeklebtOhneBogen", true)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-OhneBogen")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 1, titel)

	if _, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel:      mitteltopf.Land,
		LieferantID: lieferant,
		Positionen:  []service.BestellAuftragPosition{{TitelID: titel, Menge: 1, Preis: 1000, MitVorabBarcode: false}},
	}); err != nil {
		t.Fatalf("Bestellung ohne Barcodebogen: %v", err)
	}

	if n := offeneEtiketten(t, pool, titel); n != 1 {
		t.Errorf("ohne Bogen bleibt das Etikett offen: offen = %d, erwartet 1", n)
	}
}
