package repository_test

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Zugangs- und Abgangsbuch lesen das Eigentum nach derselben Regel wie das Etikett
// (repository.ExemplarTopfSQL): Eigentum am Exemplar, sonst Topf
// der Bestellung, sonst der Titel. Das Zugangsbuch nimmt davon nur die belegten Teile.
//
// Die Fälle sind die, in denen die alten Regeln danebenlagen: ein Lernmittel-Titel, den der
// Schulträger bezahlt hat, und ein Büchereibuch, das die bisherige Bibliothekssoftware dem Land zuschreibt.

func TestAbgangsbuch_TopfFolgtDemEigentum(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	loc := schulzeit.Zone()

	lernmittel := testdaten.LegeTitelMitSignaturAn(t, pool, "Mathebuch 7", "Mat 7")
	if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET ist_lernmittel = true WHERE id = $1`, lernmittel); err != nil {
		t.Fatalf("Lernmittel setzen: %v", err)
	}
	lektuere := testdaten.LegeTitelMitSignaturAn(t, pool, "Nathan der Weise", "Ga Les")
	traeger := testdaten.LegeBestellungAn(t, mitteltopf.Schultraeger)
	spende := testdaten.LegeBestellungAn(t, mitteltopf.Spende)

	abgang := func(titelID, barcode string, bestellung *string, eigentum string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `
			INSERT INTO buecher_exemplare (titel_id, barcode_id, bestellung_id, eigentum, eigentum_quelle,
			                               ist_ausleihbar, ist_ausgesondert, aussonderung_grund)
			VALUES ($1, $2, $3, NULLIF($4, ''), CASE WHEN $4 = '' THEN NULL ELSE 'altsoftware' END,
			        false, true, 'VERLUST')`,
			titelID, barcode, bestellung, eigentum); err != nil {
			t.Fatalf("Abgang %s: %v", barcode, err)
		}
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ausgesondert_am = $2 WHERE barcode_id = $1`,
			barcode, time.Date(2026, time.May, 4, 10, 0, 0, 0, loc)); err != nil {
			t.Fatalf("datieren %s: %v", barcode, err)
		}
	}
	abgang(lernmittel, "EIG-LMF-TRAEGER", &traeger, "")           // bis 29.09.: Land
	abgang(lektuere, "EIG-LEKTUERE-LAND", nil, mitteltopf.Land)   // bis 29.09.: Schulträger
	abgang(lernmittel, "EIG-LMF-ALT", nil, "")                    // Faustregel: Land
	abgang(lektuere, "EIG-ROMAN-ALT", nil, "")                    // Faustregel: Schulträger
	abgang(lektuere, "EIG-SPENDE", &spende, "")                   // Topf der Bestellung: Spende
	abgang(lektuere, "EIG-FOERDERVEREIN", nil, mitteltopf.Spende) // die bisherige Bibliothekssoftware: Förderverein

	buch, err := repository.LadeAbgangsbuch(ctx, pool,
		time.Date(2026, time.March, 16, 0, 0, 0, 0, loc), time.Date(2026, time.September, 15, 0, 0, 0, 0, loc))
	if err != nil {
		t.Fatalf("Abgangsbuch laden: %v", err)
	}
	erwartet := map[string]string{
		"EIG-LMF-TRAEGER":   mitteltopf.Schultraeger,
		"EIG-LEKTUERE-LAND": mitteltopf.Land,
		"EIG-LMF-ALT":       mitteltopf.Land,
		"EIG-ROMAN-ALT":     mitteltopf.Schultraeger,
		"EIG-SPENDE":        mitteltopf.Spende,
		"EIG-FOERDERVEREIN": mitteltopf.Spende,
	}
	if len(buch.Zeilen) != len(erwartet) {
		t.Fatalf("Zeilen: %+v — erwartet %d", buch.Zeilen, len(erwartet))
	}
	for i, z := range buch.Zeilen {
		if z.Topf != erwartet[z.Barcode] {
			t.Errorf("%s: Topf %q, erwartet %q", z.Barcode, z.Topf, erwartet[z.Barcode])
		}
		// Land zuerst, die Spende zuletzt — die Reihenfolge des Ausdrucks.
		if i > 0 && buch.Zeilen[i-1].Topf == mitteltopf.Schultraeger && z.Topf == mitteltopf.Land {
			t.Errorf("Reihenfolge: %s (Land) steht hinter einer Zeile des Schulträgers", z.Barcode)
		}
		if i > 0 && buch.Zeilen[i-1].Topf == mitteltopf.Spende && z.Topf != mitteltopf.Spende {
			t.Errorf("Reihenfolge: %s (%s) steht hinter einer Spende", z.Barcode, z.Topf)
		}
	}
}

func TestZugangsbuch_EigentumAmExemplarIstEinBeleg(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	loc := schulzeit.Zone()

	titelID := testdaten.LegeTitelMitSignaturAn(t, pool, "Nathan der Weise", "Ga Les")
	land := testdaten.LegeBestellungAn(t, mitteltopf.Land)
	spende := testdaten.LegeBestellungAn(t, mitteltopf.Spende)

	zugang := func(barcode string, bestellung *string, eigentum string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `
			INSERT INTO buecher_exemplare (titel_id, barcode_id, erworben_am, bestellung_id, eigentum, eigentum_quelle)
			VALUES ($1, $2, '2026-05-04', $3, NULLIF($4, ''), CASE WHEN $4 = '' THEN NULL ELSE 'altsoftware' END)`,
			titelID, barcode, bestellung, eigentum); err != nil {
			t.Fatalf("Zugang %s: %v", barcode, err)
		}
	}
	zugang("ZEIG-ALTSOFTWARE", nil, mitteltopf.Land)         // bis 29.09.: ohne Zuordnung
	zugang("ZEIG-UMGESETZT", &land, mitteltopf.Schultraeger) // bis 29.09.: Land
	zugang("ZEIG-BESTELLT", &land, "")                       // Topf der Bestellung
	zugang("ZEIG-OHNE", nil, "")                             // nicht geraten
	zugang("ZEIG-SPENDE", &spende, "")                       // Topf der Bestellung: Spende

	buch, err := repository.LadeZugangsbuch(ctx, pool,
		time.Date(2026, time.March, 16, 0, 0, 0, 0, loc), time.Date(2026, time.September, 15, 0, 0, 0, 0, loc))
	if err != nil {
		t.Fatalf("Zugangsbuch laden: %v", err)
	}
	erwartet := map[string]string{
		"ZEIG-ALTSOFTWARE": mitteltopf.Land,
		"ZEIG-UMGESETZT":   mitteltopf.Schultraeger,
		"ZEIG-BESTELLT":    mitteltopf.Land,
		"ZEIG-OHNE":        "",
		"ZEIG-SPENDE":      mitteltopf.Spende,
	}
	if len(buch.Zeilen) != len(erwartet) {
		t.Fatalf("Zeilen: %+v — erwartet %d", buch.Zeilen, len(erwartet))
	}
	for _, z := range buch.Zeilen {
		if z.Topf != erwartet[z.Barcode] {
			t.Errorf("%s: Topf %q, erwartet %q", z.Barcode, z.Topf, erwartet[z.Barcode])
		}
	}
	// Der Lieferant hängt weiter an der Bestellung, nicht am Eigentum.
	for _, z := range buch.Zeilen {
		mitBestellung := z.Barcode == "ZEIG-BESTELLT" || z.Barcode == "ZEIG-UMGESETZT" || z.Barcode == "ZEIG-SPENDE"
		if mitBestellung != (z.Lieferant == "Buchhandlung") {
			t.Errorf("%s: Lieferant %q", z.Barcode, z.Lieferant)
		}
	}
}
