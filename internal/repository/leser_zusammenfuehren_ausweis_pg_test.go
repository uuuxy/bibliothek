package repository_test

import (
	"context"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Hat das Ziel keinen Ausweis und die Quelle einen, übernimmt das Ziel ihn: Sonst schiede die
// Nummer der Karte, die die Person in der Hand hat, mit der Quelle aus. Hat das Ziel einen,
// bleibt seiner (Faustregel in docs/LUSD.md).
func TestZusammenfuehren_ZielOhneAusweisUebernimmtDenDerQuelle(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	lege := func(ausweis *string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO leser (art, vorname, nachname, barcode_id)
			VALUES ('lehrkraft', 'Kai', 'Doppel', $1) RETURNING id`, ausweis).Scan(&id); err != nil {
			t.Fatalf("Kollegen anlegen: %v", err)
		}
		return id
	}
	ausweis := "A-90042"
	ziel, quelle := lege(nil), lege(&ausweis)

	erg, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle})
	if err != nil {
		t.Fatal(err)
	}
	var barcode *string
	if err := pool.QueryRow(ctx, `SELECT barcode_id FROM leser WHERE id = $1`, ziel).Scan(&barcode); err != nil {
		t.Fatal(err)
	}
	if barcode == nil || *barcode != ausweis || erg.BarcodeID != ausweis {
		t.Errorf("Ausweis des Ziels = %v, Antwort %q, erwartet %q", barcode, erg.BarcodeID, ausweis)
	}
}
