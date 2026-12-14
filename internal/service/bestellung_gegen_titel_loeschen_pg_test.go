package service

import (
	"context"
	"errors"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Löscht ein anderer Platz einen Titel, während bestellt wird, wartet die Bestellung auf ihn und
// nennt danach die Position, deren Titel es nicht mehr gibt. Bestellt ist dann nichts.
func TestLegeBestellungAn_WartetAufDasLoeschenEinesTitels(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	lieferant := testdaten.LegeLieferantAn(t, pool, "Zugleich", false)
	bleibt, geht := testdaten.LegeTitelAn(t, pool, "Bleibt"), testdaten.LegeTitelAn(t, pool, "Geht")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 1, bleibt)
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, geht)

	andere, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(ctx, andere)
	if _, err := andere.Exec(ctx, `DELETE FROM buecher_titel WHERE id = $1`, geht); err != nil {
		t.Fatalf("Titel löschen: %v", err)
	}

	fertig := make(chan error, 1)
	go func() {
		_, err := NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool)).
			LegeAn(ctx, BestellAuftrag{
				Mittel: mitteltopf.Land, LieferantID: lieferant,
				Positionen: []BestellAuftragPosition{{TitelID: bleibt, Menge: 1}, {TitelID: geht, Menge: 2}},
			})
		fertig <- err
	}()
	warteAufWartende(t, pool, andere, 1)
	if err := andere.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	var position *BestellpositionFehler
	if err := <-fertig; !errors.As(err, &position) || position.Position != 2 || !errors.Is(err, ErrTitelUnbekannt) {
		t.Errorf("LegeAn = %v, erwartet ErrTitelUnbekannt an Position 2", err)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM bestellungen_verlauf`); n != 0 {
		t.Errorf("%d Bestellungen angelegt, erwartet keine", n)
	}
}
