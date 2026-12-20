package bestellung

import (
	"context"
	"net/http"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/buchetikett"
	"bibliothek/internal/db"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
)

// Der Eigentumsvermerk folgt dem Topf des Exemplars, auch auf den zwei Wegen zum Händler. Die
// zwei Wege des Hauses prüft internal/api/druck/etiketten_topf_pg_test.go.

// Die beiden Wege zum Händler: der Lieferanten-Link (buchetikett.LadeDerBestellung) und der
// Mailanhang (Etiketten aus BestellDienst.LegeAn). Bestellt wird ein Lernmittel-Titel für die
// Schülerbücherei — der Fall, in dem Titel und Bestellung einander widersprechen.
func TestEigentumsvermerkFolgtDemTopf_LieferantenLinkUndMailanhang(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	testdaten.SetzeVermerkSchuelerbuecherei(t, pool, testdaten.VermerkStadt)
	testdaten.SetzeOeffentlicheAdresse(t, pool, "https://bib.example.invalid")
	t.Cleanup(func() { testdaten.SetzeOeffentlicheAdresse(t, pool, "") })
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	svc := service.NewBestellDienst(srv.DB, repository.NewKatalogAbfragen(pool))
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Topfprobe")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Schultraeger, 2, titel)
	res, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel:      mitteltopf.Schultraeger,
		LieferantID: testdaten.LegeLieferantAn(t, pool, "Musterbuch", true),
		Positionen: []service.BestellAuftragPosition{{
			TitelID: titel, Menge: 2, Preis: 1000, MitVorabBarcode: true}},
	})
	if err != nil {
		t.Fatalf("Bestellung: %v", err)
	}

	// Weg 3: der Link, in beiden Größen. Das große Etikett trägt denselben Vermerk wie das kleine.
	for _, groesse := range []string{"klein", "gross"} {
		rec := etikettenBogenHolen(t, srv, res.BestaetigungsToken, groesse, testdaten.EtikettFormatMitVermerk)
		if rec.Code != http.StatusOK {
			t.Fatalf("Lieferanten-Link %s: Status %d — %s", groesse, rec.Code, rec.Body.String())
		}
		pdftest.Aufdruck(t, "Lieferanten-Link "+groesse, pdftest.Suchtext(t, rec.Body.Bytes()), testdaten.VermerkStadt, testdaten.VermerkLand)
	}

	// Weg 4: der Mailanhang, mit dem Kopf, den die Tür der Bestellung baut.
	einstellungen, err := repository.NewEinstellungsAbfragen(pool).Lade(ctx)
	if err != nil {
		t.Fatalf("Einstellungen lesen: %v", err)
	}
	// Die Etiketten gehen durch dieselbe Füll-Funktion wie an der Tür der Bestellung.
	boegen, err := etikettenboegen(bestellmailDatenAus(res).Etiketten, buchetikett.KopfAus(einstellungen), true, time.Now())
	if err != nil {
		t.Fatalf("etikettenboegen: %v", err)
	}
	// Der Hauptlieferant bekommt beide Bögen, auch zu einer Bestellung für die Schülerbücherei.
	if len(boegen) != 2 {
		t.Fatalf("%d Bögen im Anhang, erwartet den kleinen und den großen", len(boegen))
	}
	for _, b := range boegen {
		pdftest.Aufdruck(t, "Mailanhang "+b.Name, pdftest.Suchtext(t, b.Inhalt), testdaten.VermerkStadt, testdaten.VermerkLand)
	}
}
