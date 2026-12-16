package service_test

import (
	"context"
	"fmt"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// bestellstand ist, was eine Bestellung über ihren Nachlass festhält.
type bestellstand struct {
	summe        betrag.Cent
	nachlass     *int
	kundennummer string
}

func ladeBestellstand(t *testing.T, pool *pgxpool.Pool, id string) bestellstand {
	t.Helper()
	var s bestellstand
	if err := pool.QueryRow(context.Background(), `
		SELECT gesamtbetrag, nachlass, kundennummer FROM bestellungen_verlauf WHERE id = $1`, id).
		Scan(&s.summe, &s.nachlass, &s.kundennummer); err != nil {
		t.Fatalf("Bestellung %s lesen: %v", id, err)
	}
	return s
}

// einkaufspreiseDer liefert die Einkaufspreise der Exemplare einer Bestellung, ohne Doppelte.
func einkaufspreiseDer(t *testing.T, pool *pgxpool.Pool, id string) []betrag.Cent {
	t.Helper()
	rows, err := pool.Query(context.Background(), `
		SELECT DISTINCT einkaufspreis FROM buecher_exemplare WHERE bestellung_id = $1 ORDER BY 1`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var preise []betrag.Cent
	for rows.Next() {
		var p betrag.Cent
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		preise = append(preise, p)
	}
	return preise
}

func satz(n int) *int { return &n }

// wert schreibt einen Zeiger für die Fehlermeldung als seinen Wert, „ohne“ für nil.
func wert[T any](p *T) string {
	if p == nil {
		return "ohne"
	}
	return fmt.Sprint(*p)
}

func gleicherSatz(a, b *int) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// Der Satz kommt vom Lieferanten und hängt am Topf: Eine Bestellung der Lernmittelfreiheit rechnet
// mit seinem ersten Satz, eine Spende wie die Schülerbücherei mit dem zweiten. Die Position behält
// den getippten Ladenpreis, Exemplare und Summe tragen den Preis nach Nachlass, und die Bestellung
// hält den Satz fest.
func TestLegeBestellungAn_RechnetMitDemNachlassDesTopfs(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
	lieferant := testdaten.LegeLieferantAn(t, pool, "Nachlass", false)
	if _, err := pool.Exec(ctx, `
		UPDATE lieferanten SET nachlass_land = 15, nachlass_schultraeger = 5, kundennummer_schultraeger = 'BIB-5'
		WHERE id = $1`, lieferant); err != nil {
		t.Fatal(err)
	}
	lernmittel := testdaten.LegeTitelAn(t, pool, "Nachlass Lernmittel")
	gespendet := testdaten.LegeTitelAn(t, pool, "Nachlass Spende")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, lernmittel)
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Spende, 1, gespendet)

	land, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel: mitteltopf.Land, LieferantID: lieferant,
		Positionen: []service.BestellAuftragPosition{{TitelID: lernmittel, Menge: 2, Preis: 2000, MitVorabBarcode: true}},
	})
	if err != nil {
		t.Fatalf("Bestellung Lernmittelfreiheit: %v", err)
	}
	spende, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel: mitteltopf.Spende, LieferantID: lieferant,
		Positionen: []service.BestellAuftragPosition{{TitelID: gespendet, Menge: 1, Preis: 1000, MitVorabBarcode: true}},
	})
	if err != nil {
		t.Fatalf("Bestellung Spende: %v", err)
	}

	for _, fall := range []struct {
		name          string
		id            string
		want          bestellstand
		einkaufspreis betrag.Cent
		ladenpreis    betrag.Cent
	}{
		{"Lernmittelfreiheit", land.BestellungID, bestellstand{3400, satz(15), "K-Nachlass"}, 1700, 2000},
		{"Spende", spende.BestellungID, bestellstand{950, satz(5), "BIB-5"}, 950, 1000},
	} {
		got := ladeBestellstand(t, pool, fall.id)
		if got.summe != fall.want.summe || !gleicherSatz(got.nachlass, fall.want.nachlass) || got.kundennummer != fall.want.kundennummer {
			t.Errorf("%s: Summe %d, Satz %s, Kundennummer %q; erwartet %d, %d, %q", fall.name,
				got.summe, wert(got.nachlass), got.kundennummer, fall.want.summe, *fall.want.nachlass, fall.want.kundennummer)
		}
		if preise := einkaufspreiseDer(t, pool, fall.id); len(preise) != 1 || preise[0] != fall.einkaufspreis {
			t.Errorf("%s: Einkaufspreise %v, erwartet [%d]", fall.name, preise, fall.einkaufspreis)
		}
		var ladenpreis betrag.Cent
		if err := pool.QueryRow(ctx, `SELECT einzelpreis FROM bestellungen_positionen WHERE bestellung_id = $1`, fall.id).
			Scan(&ladenpreis); err != nil {
			t.Fatal(err)
		}
		if ladenpreis != fall.ladenpreis {
			t.Errorf("%s: Position trägt %d, erwartet den Ladenpreis %d", fall.name, ladenpreis, fall.ladenpreis)
		}
	}
}

// Ein Titel ohne Listenpreis bekommt den Ladenpreis seiner Position, nicht den Preis nach Nachlass.
// Ein erfasster Listenpreis bleibt, auch 0 („kostet nichts“), und ein Ladenpreis von null ergänzt
// nichts.
func TestLegeBestellungAn_ErgaenztDenListenpreis(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
	lieferant := testdaten.LegeLieferantAn(t, pool, "Listenpreis", false)
	if _, err := pool.Exec(ctx, `UPDATE lieferanten SET nachlass_land = 15 WHERE id = $1`, lieferant); err != nil {
		t.Fatal(err)
	}
	ohne := testdaten.LegeTitelAn(t, pool, "Listenpreis fehlt")
	erfasst := testdaten.LegeTitelAn(t, pool, "Listenpreis erfasst")
	kostenlos := testdaten.LegeTitelAn(t, pool, "Listenpreis null")
	ohneLadenpreis := testdaten.LegeTitelAn(t, pool, "Ladenpreis null")
	for titel, preis := range map[string]betrag.Cent{erfasst: 2500, kostenlos: 0} {
		if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET listenpreis = $2 WHERE id = $1`, titel, preis); err != nil {
			t.Fatal(err)
		}
	}
	positionen := []service.BestellAuftragPosition{
		{TitelID: ohne, Menge: 1, Preis: 2000},
		{TitelID: erfasst, Menge: 1, Preis: 2000},
		{TitelID: kostenlos, Menge: 1, Preis: 2000},
		{TitelID: ohneLadenpreis, Menge: 1, Preis: 0},
	}
	for _, p := range positionen {
		testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, p.Menge, p.TitelID)
	}
	if _, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel: mitteltopf.Land, LieferantID: lieferant, Positionen: positionen,
	}); err != nil {
		t.Fatalf("Bestellung: %v", err)
	}

	cent := func(c betrag.Cent) *betrag.Cent { return &c }
	for _, fall := range []struct {
		name  string
		titel string
		want  *betrag.Cent
	}{
		{"ohne Listenpreis", ohne, cent(2000)},
		{"Listenpreis erfasst", erfasst, cent(2500)},
		{"Listenpreis 0", kostenlos, cent(0)},
		{"Ladenpreis 0", ohneLadenpreis, nil},
	} {
		var got *betrag.Cent
		if err := pool.QueryRow(ctx, `SELECT listenpreis FROM buecher_titel WHERE id = $1`, fall.titel).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if (got == nil) != (fall.want == nil) || (got != nil && *got != *fall.want) {
			t.Errorf("%s: Listenpreis %s, erwartet %s", fall.name, wert(got), wert(fall.want))
		}
	}
}

// Ein neuer Topf zieht Kundennummer und Satz des Lieferanten nach und rechnet Einkaufspreise und
// Summe neu; derselbe Topf ändert nichts. Eine Bestellung von vor dem Nachlass bekommt die
// Kundennummer des neuen Topfs, behält aber ihre Beträge.
func TestKorrigiereBestellungMittel_ZiehtNachlassUndKundennummerMit(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
	lieferant := testdaten.LegeLieferantAn(t, pool, "Topfwechsel", false)
	if _, err := pool.Exec(ctx, `
		UPDATE lieferanten SET nachlass_land = 15, nachlass_schultraeger = 5, kundennummer_schultraeger = 'BIB-5'
		WHERE id = $1`, lieferant); err != nil {
		t.Fatal(err)
	}
	titel := testdaten.LegeTitelAn(t, pool, "Topfwechsel Titel")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)
	res, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel: mitteltopf.Land, LieferantID: lieferant,
		Positionen: []service.BestellAuftragPosition{{TitelID: titel, Menge: 2, Preis: 2000, MitVorabBarcode: true}},
	})
	if err != nil {
		t.Fatalf("Bestellung: %v", err)
	}

	k, err := repository.KorrigiereBestellungMittel(ctx, pool, res.BestellungID, mitteltopf.Schultraeger)
	if err != nil {
		t.Fatalf("Topf ändern: %v", err)
	}
	if k.Vorher == nil || *k.Vorher != mitteltopf.Land || k.KundennummerVorher != "K-Topfwechsel" ||
		!gleicherSatz(k.NachlassVorher, satz(15)) || k.Kundennummer != "BIB-5" || !gleicherSatz(k.Nachlass, satz(5)) {
		t.Errorf("Ergebnis: Topf vorher %s, Kundennummer %q nach %q, Satz %s nach %s; erwartet land, K-Topfwechsel nach BIB-5, 15 nach 5",
			wert(k.Vorher), k.KundennummerVorher, k.Kundennummer, wert(k.NachlassVorher), wert(k.Nachlass))
	}
	if got := ladeBestellstand(t, pool, res.BestellungID); got.summe != 3800 || !gleicherSatz(got.nachlass, satz(5)) || got.kundennummer != "BIB-5" {
		t.Errorf("Nach dem Wechsel: Summe %d, Satz %s, Kundennummer %q; erwartet 3800, 5, BIB-5", got.summe, wert(got.nachlass), got.kundennummer)
	}
	if preise := einkaufspreiseDer(t, pool, res.BestellungID); len(preise) != 1 || preise[0] != 1900 {
		t.Errorf("Einkaufspreise nach dem Wechsel %v, erwartet [1900]", preise)
	}

	// Derselbe Topf rechnet nicht neu, auch wenn der Satz am Lieferanten inzwischen ein anderer ist.
	if _, err := pool.Exec(ctx, `UPDATE lieferanten SET nachlass_schultraeger = 7 WHERE id = $1`, lieferant); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.KorrigiereBestellungMittel(ctx, pool, res.BestellungID, mitteltopf.Schultraeger); err != nil {
		t.Fatal(err)
	}
	if got := ladeBestellstand(t, pool, res.BestellungID); got.summe != 3800 || !gleicherSatz(got.nachlass, satz(5)) {
		t.Errorf("Derselbe Topf: Summe %d, Satz %s; erwartet unverändert 3800 und 5", got.summe, wert(got.nachlass))
	}

	var alt string
	if err := pool.QueryRow(ctx, `
		INSERT INTO bestellungen_verlauf (lieferant_id, lieferant_name, lieferant_email, kundennummer, gesamtbetrag, mittel)
		VALUES ($1, 'Topfwechsel', 'alt@example.invalid', 'K-Topfwechsel', 20.00, 'land') RETURNING id`, lieferant).Scan(&alt); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, menge, einzelpreis)
		VALUES ($1, $2, 'Topfwechsel Titel', 1, 20.00)`, alt, titel); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.KorrigiereBestellungMittel(ctx, pool, alt, mitteltopf.Schultraeger); err != nil {
		t.Fatal(err)
	}
	if got := ladeBestellstand(t, pool, alt); got.summe != 2000 || got.nachlass != nil || got.kundennummer != "BIB-5" {
		t.Errorf("Alte Bestellung: Summe %d, Satz %s, Kundennummer %q; erwartet 2000, ohne, BIB-5", got.summe, wert(got.nachlass), got.kundennummer)
	}
}

// Ein neuer Ladenpreis in der Bestellung gilt nach ihrem Nachlass für Exemplare und Summe und wird
// der Listenpreis des Titels; ein Preis von null lässt den Listenpreis stehen.
func TestAenderePositionspreis_RechnetMitNachlassUndSetztDenListenpreis(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
	lieferant := testdaten.LegeLieferantAn(t, pool, "Ladenpreis", false)
	if _, err := pool.Exec(ctx, `UPDATE lieferanten SET nachlass_land = 15 WHERE id = $1`, lieferant); err != nil {
		t.Fatal(err)
	}
	titel := testdaten.LegeTitelAn(t, pool, "Ladenpreis Titel")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)
	res, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel: mitteltopf.Land, LieferantID: lieferant,
		Positionen: []service.BestellAuftragPosition{{TitelID: titel, Menge: 2, Preis: 2000, MitVorabBarcode: true}},
	})
	if err != nil {
		t.Fatalf("Bestellung: %v", err)
	}
	var position string
	if err := pool.QueryRow(ctx, `SELECT id FROM bestellungen_positionen WHERE bestellung_id = $1`, res.BestellungID).Scan(&position); err != nil {
		t.Fatal(err)
	}
	listenpreis := func() *betrag.Cent {
		t.Helper()
		var p *betrag.Cent
		if err := pool.QueryRow(ctx, `SELECT listenpreis FROM buecher_titel WHERE id = $1`, titel).Scan(&p); err != nil {
			t.Fatal(err)
		}
		return p
	}

	a, err := repository.AenderePositionspreis(ctx, pool, res.BestellungID, position, 3000)
	if err != nil {
		t.Fatalf("Preis ändern: %v", err)
	}
	if a.Alt != 2000 || a.Exemplare != 2 || !a.ListenpreisGesetzt {
		t.Errorf("Ergebnis: alter Preis %d, %d Exemplare, Listenpreis gesetzt %t; erwartet 2000, 2, true",
			a.Alt, a.Exemplare, a.ListenpreisGesetzt)
	}
	if got := ladeBestellstand(t, pool, res.BestellungID); got.summe != 5100 {
		t.Errorf("Summe %d, erwartet 2 × 25,50 € = 5100", got.summe)
	}
	if preise := einkaufspreiseDer(t, pool, res.BestellungID); len(preise) != 1 || preise[0] != 2550 {
		t.Errorf("Einkaufspreise %v, erwartet [2550]", preise)
	}
	if p := listenpreis(); p == nil || *p != 3000 {
		t.Errorf("Listenpreis %s, erwartet 3000", wert(p))
	}

	if _, err := repository.AenderePositionspreis(ctx, pool, res.BestellungID, position, 0); err != nil {
		t.Fatalf("Preis null: %v", err)
	}
	if p := listenpreis(); p == nil || *p != 3000 {
		t.Errorf("Nach Preis null: Listenpreis %s, erwartet unverändert 3000", wert(p))
	}
}

// Die Summe einer Bestellung ist die ihrer Zeilen, jede einmal gerundet (betrag.Cent.ZeileNachNachlass),
// beim Bestellen wie beim Preis ändern: 30 × 9,95 €, 10,29 € und 2 × 5,27 € bei 12 % sind 262,68 €,
// 9,06 € und 9,28 €, zusammen 281,02 €. Je Exemplar gerundet wären es 281,14 €, die Summe erst am
// Ende gerundet 281,01 €. Der Einkaufspreis bleibt je Exemplar gerundet.
func TestLegeBestellungAn_RundetDieSummeJeZeile(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
	lieferant := testdaten.LegeLieferantAn(t, pool, "Zeile", false)
	if _, err := pool.Exec(ctx, `UPDATE lieferanten SET nachlass_land = 12 WHERE id = $1`, lieferant); err != nil {
		t.Fatal(err)
	}
	klassensatz := testdaten.LegeTitelAn(t, pool, "Zeile Klassensatz")
	einzeln := testdaten.LegeTitelAn(t, pool, "Zeile Einzeln")
	paar := testdaten.LegeTitelAn(t, pool, "Zeile Paar")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 30, klassensatz)
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 1, einzeln)
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, paar)

	res, err := svc.LegeAn(ctx, service.BestellAuftrag{
		Mittel: mitteltopf.Land, LieferantID: lieferant,
		Positionen: []service.BestellAuftragPosition{
			{TitelID: klassensatz, Menge: 30, Preis: 995, MitVorabBarcode: true},
			{TitelID: einzeln, Menge: 1, Preis: 1029, MitVorabBarcode: true},
			{TitelID: paar, Menge: 2, Preis: 527, MitVorabBarcode: true},
		},
	})
	if err != nil {
		t.Fatalf("Bestellung: %v", err)
	}
	if got := ladeBestellstand(t, pool, res.BestellungID).summe; got != 28102 {
		t.Errorf("Summe beim Bestellen %d, erwartet 28102", got)
	}
	for titel, want := range map[string]betrag.Cent{klassensatz: 876, einzeln: 906, paar: 464} {
		var preise []betrag.Cent
		zeilen, err := pool.Query(ctx, `
			SELECT DISTINCT einkaufspreis FROM buecher_exemplare WHERE bestellung_id = $1 AND titel_id = $2`,
			res.BestellungID, titel)
		if err != nil {
			t.Fatal(err)
		}
		for zeilen.Next() {
			var p betrag.Cent
			if err := zeilen.Scan(&p); err != nil {
				t.Fatal(err)
			}
			preise = append(preise, p)
		}
		zeilen.Close()
		if len(preise) != 1 || preise[0] != want {
			t.Errorf("Einkaufspreise von %s: %v, erwartet [%d]", titel, preise, want)
		}
	}

	// Preis ändern rechnet die Summe aus allen Zeilen neu: 24,95 € bei 12 % sind 21,96 €.
	var position string
	if err := pool.QueryRow(ctx, `SELECT id FROM bestellungen_positionen WHERE bestellung_id = $1 AND titel_id = $2`,
		res.BestellungID, einzeln).Scan(&position); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.AenderePositionspreis(ctx, pool, res.BestellungID, position, 2495); err != nil {
		t.Fatalf("Preis ändern: %v", err)
	}
	if got := ladeBestellstand(t, pool, res.BestellungID).summe; got != 26268+2196+928 {
		t.Errorf("Summe nach Preis ändern %d, erwartet %d", got, 26268+2196+928)
	}
}
