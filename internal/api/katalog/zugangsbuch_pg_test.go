package katalog

import (
	"context"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
)

// Das Zugangsbuch ist wie das Abgangsbuch ein Nachweis zum Abheften. Gemessen wird an den
// Rändern des Zeitraums, am Topf und am fertigen Blatt.
func TestZugangsbuch_ZeitraumToepfeUndBestellung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	loc := schulzeit.Zone()

	titelID := testdaten.LegeTitelMitSignaturAn(t, pool, "Zugangs-Titel", "Zug 1")

	// Zwei Bestellungen, je ein Topf — der Topf des Zugangs steht an der Bestellung, nicht
	// am Titel: Ein Titel darf im Warenkorb in den anderen Topf geschoben werden.
	bestellung := func(name, mittel string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, mittel)
			VALUES ($1, 'haendler@example.org', $2) RETURNING id`, name, mittel).Scan(&id); err != nil {
			t.Fatalf("Bestellung %s: %v", name, err)
		}
		return id
	}
	land := bestellung("Buchhandlung Land", mitteltopf.Land)
	traeger := bestellung("Buchhandlung Traeger", mitteltopf.Schultraeger)

	zugang := func(barcode string, wann time.Time, bestellID *string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO buecher_exemplare (titel_id, barcode_id, erworben_am, bestellung_id)
			VALUES ($1, $2, $3::date, $4) RETURNING id`,
			titelID, barcode, wann.Format("2006-01-02"), bestellID).Scan(&id); err != nil {
			t.Fatalf("Zugang %s: %v", barcode, err)
		}
		return id
	}
	tag := func(j int, m time.Month, d int) time.Time { return time.Date(j, m, d, 0, 0, 0, 0, loc) }

	zugang("ZUG-LAND", tag(2026, time.April, 12), &land)
	zugang("ZUG-TRAEGER", tag(2026, time.September, 15), &traeger) // letzter Tag des Halbjahres
	zugang("ZUG-OHNE", tag(2026, time.May, 2), nil)                // ohne Bestellung
	zugang("ZUG-FRUEH", tag(2026, time.March, 15), &land)          // Tag davor
	zugang("ZUG-SPAET", tag(2026, time.September, 16), &land)      // Tag danach

	// Ein Zugang, der später ausgesondert wurde, bleibt im Zugangsbuch: Er ist trotzdem
	// zugegangen. Sonst änderte sich rückwirkend eine Zahl, die jemand unterschrieben hat.
	spaeterWeg := zugang("ZUG-WEG", tag(2026, time.June, 1), &land)
	if _, err := pool.Exec(ctx, `
		UPDATE buecher_exemplare SET ist_ausgesondert = true, ist_ausleihbar = false,
		       aussonderung_grund = 'VERLUST' WHERE id = $1`, spaeterWeg); err != nil {
		t.Fatalf("aussondern: %v", err)
	}

	buch, err := repository.LadeZugangsbuch(ctx, pool, tag(2026, time.March, 16), tag(2026, time.September, 15))
	if err != nil {
		t.Fatalf("Zugangsbuch laden: %v", err)
	}

	gefunden := map[string]repository.ZugangsZeile{}
	for _, z := range buch.Zeilen {
		gefunden[z.Barcode] = z
	}
	if len(buch.Zeilen) != 4 {
		t.Fatalf("Zeilen im Halbjahr: %v — erwartet LAND, TRAEGER, OHNE und WEG", gefunden)
	}
	if _, drin := gefunden["ZUG-FRUEH"]; drin {
		t.Error("der Zugang vom 15.03. gehört ins vorige Halbjahr")
	}
	if _, drin := gefunden["ZUG-SPAET"]; drin {
		t.Error("der Zugang vom 16.09. gehört ins nächste Halbjahr")
	}
	if _, drin := gefunden["ZUG-WEG"]; !drin {
		t.Error("ein später ausgesondertes Exemplar fehlt — es ist trotzdem zugegangen")
	}
	if z := gefunden["ZUG-LAND"]; z.Topf != mitteltopf.Land || z.Lieferant != "Buchhandlung Land" {
		t.Errorf("Topf/Lieferant aus der Bestellung: %+v", z)
	}
	if z := gefunden["ZUG-TRAEGER"]; z.Topf != mitteltopf.Schultraeger {
		t.Errorf("Topf des Schulträgers: %+v", z)
	}
	// Ohne Bestellung wird nicht geraten — auch nicht aus ist_lernmittel des Titels.
	if z := gefunden["ZUG-OHNE"]; z.Topf != "" || z.Lieferant != "" {
		t.Errorf("Exemplar ohne Bestellung: %+v — erwartet leeren Topf und keinen Lieferanten", z)
	}
}

// Das Blatt: drei Abschnitte mit Summen und der Hinweis zu „ohne Zuordnung".
func TestZugangsbuchPDF_AbschnitteUndHinweis(t *testing.T) {
	loc := schulzeit.Zone()
	buch := repository.Zugangsbuch{
		Von: time.Date(2026, time.March, 16, 0, 0, 0, 0, loc),
		Bis: time.Date(2026, time.September, 15, 0, 0, 0, 0, loc),
		Zeilen: []repository.ZugangsZeile{
			{Datum: time.Date(2026, time.April, 12, 0, 0, 0, 0, loc), Barcode: "B-00100",
				Titel: "Mathebuch 7", Lieferant: "Buchhandlung Land", Topf: mitteltopf.Land},
			{Datum: time.Date(2026, time.May, 3, 0, 0, 0, 0, loc), Barcode: "B-00200",
				Titel: "Gregs Tagebuch", Lieferant: "Buchhandlung Traeger", Topf: mitteltopf.Schultraeger},
			{Datum: time.Date(2026, time.May, 4, 0, 0, 0, 0, loc), Barcode: "B-00300",
				Titel: "Fundstueck aus dem Schrank"},
		},
	}

	roh, err := pdf.ErzeugeZugangsbuch(zugangsbuchBlatt(zugangsbuchAntwortAus(buch)), pdf.SchuleInfo{Name: "Erika-Muster-Schule", Strasse: "Schulstr. 1", PLZ: "12347", Ort: "Musterstadt"})
	if err != nil {
		t.Fatalf("Zugangsbuch drucken: %v", err)
	}
	blatt := strings.Join(pdftest.TexteInReihenfolge(t, roh), " ")

	for _, muss := range []string{
		"Zugangsbuch",
		"16.03.2026", "15.09.2026",
		"B-00100", "B-00200", "B-00300",
		"Buchhandlung Land",
		"Summe " + mitteltopf.Beschriftung(mitteltopf.Land) + " 1 Exemplar",
		"Summe " + mitteltopf.Beschriftung(mitteltopf.Schultraeger) + " 1 Exemplar",
		"Summe " + mitteltopf.OhneZuordnung + " 1 Exemplar",
		"keine Bestellung hinterlegt", // der Hinweis, der die Einschränkung nennt
		"Zugänge im Zeitraum 3 Exemplare",
	} {
		if !strings.Contains(blatt, muss) {
			t.Errorf("auf dem Blatt fehlt %q:\n%s", muss, blatt)
		}
	}
}

// Ohne Zugänge gibt es keinen Hinweis auf „ohne Zuordnung" — und das Blatt sagt, dass
// nichts kam, statt ein leeres Gerüst zu zeigen.
func TestZugangsbuchPDF_LeererZeitraum(t *testing.T) {
	loc := schulzeit.Zone()
	buch := repository.Zugangsbuch{
		Von:    time.Date(2026, time.March, 16, 0, 0, 0, 0, loc),
		Bis:    time.Date(2026, time.September, 15, 0, 0, 0, 0, loc),
		Zeilen: []repository.ZugangsZeile{},
	}
	roh, err := pdf.ErzeugeZugangsbuch(zugangsbuchBlatt(zugangsbuchAntwortAus(buch)), pdf.SchuleInfo{Name: "Erika-Muster-Schule"})
	if err != nil {
		t.Fatalf("Zugangsbuch drucken: %v", err)
	}
	blatt := strings.Join(pdftest.TexteInReihenfolge(t, roh), " ")
	if !strings.Contains(blatt, "kein Exemplar in den Bestand gekommen") {
		t.Errorf("leerer Zeitraum sagt es nicht:\n%s", blatt)
	}
	if strings.Contains(blatt, "keine Bestellung hinterlegt") {
		t.Errorf("Hinweis auf „ohne Zuordnung\" ohne solche Zeilen:\n%s", blatt)
	}
}

// Der Zugang ist die Lieferung, nicht die Bestellung (Migration 129, Spalte zugang_am). Läse
// das Buch `erworben_am`, den Tag, an dem die Zeile entstand, und die entsteht im Bestellweg
// beim Bestellen, stünde ein im Dezember bestelltes, im Februar geliefertes Buch im Dezember,
// und Bücher, die noch beim Händler liegen, stünden mit im Nachweis.
func TestZugangsbuch_ZulaufIstKeinZugang(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	loc := schulzeit.Zone()
	heute := time.Now().In(loc)

	titelID := testdaten.LegeTitelMitSignaturAn(t, pool, "Zulauf-Titel", "Zul 1")

	var bestellID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, mittel)
		VALUES ('Buchhandlung Zulauf', 'haendler@example.org', $1) RETURNING id`,
		mitteltopf.Land).Scan(&bestellID); err != nil {
		t.Fatalf("Bestellung: %v", err)
	}

	// Beide Exemplare sind heute „bestellt" worden — erworben_am trägt bei beiden den
	// heutigen Tag, weil das Bestellwesen die Zeile beim Bestellen anlegt.
	bestellt := func(barcode string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, bestellstatus, bestellung_id)
			VALUES ($1, $2, false, 'im_zulauf', $3) RETURNING id`, titelID, barcode, bestellID).Scan(&id); err != nil {
			t.Fatalf("Bestellung %s: %v", barcode, err)
		}
		return id
	}
	unterwegs := bestellt("ZUL-UNTERWEGS")
	geliefert := bestellt("ZUL-GELIEFERT")

	if _, err := service.BucheWareneingang(ctx, pool, repository.NewProtokollAbfragen(pool), service.WareneingangAngaben{
		ExemplarIDs: []string{geliefert}, BearbeiterID: "",
	}); err != nil {
		t.Fatalf("Wareneingang: %v", err)
	}

	tagVon := time.Date(heute.Year(), heute.Month(), heute.Day(), 0, 0, 0, 0, loc)
	buch, err := repository.LadeZugangsbuch(ctx, pool, tagVon, tagVon)
	if err != nil {
		t.Fatalf("Zugangsbuch laden: %v", err)
	}

	var barcodes []string
	for _, z := range buch.Zeilen {
		barcodes = append(barcodes, z.Barcode)
	}
	if len(buch.Zeilen) != 1 || barcodes[0] != "ZUL-GELIEFERT" {
		t.Fatalf("Zugangsbuch von heute: %v — erwartet allein das gelieferte Exemplar", barcodes)
	}
	_ = unterwegs
}

// Ein gelöschter Titel nimmt seine Exemplare nicht aus dem Zugangsbuch: Die Lieferung bleibt mit
// Lieferant und Topf stehen, und im Abgangsbuch steht der Abgang mit demselben Topf.
func TestZugangsbuch_GeloeschtesExemplarBleibtDrin(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	loc := schulzeit.Zone()
	bearbeiter := testdaten.LegeKollegiumskontoAn(t, pool, "zugang-geloescht@test.invalid")

	titelID := testdaten.LegeTitelMitSignaturAn(t, pool, "Geloeschter Zugang", "Gel 1")
	var bestellID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, mittel)
		VALUES ('Buchhandlung Land', 'haendler@example.org', $1) RETURNING id`, mitteltopf.Land).Scan(&bestellID); err != nil {
		t.Fatalf("Bestellung: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO buecher_exemplare (titel_id, barcode_id, erworben_am, bestellung_id)
		VALUES ($1, 'ZUG-GELOESCHT', '2026-04-12'::date, $2)`, titelID, bestellID); err != nil {
		t.Fatalf("Zugang: %v", err)
	}

	if _, err := repository.NewTitelAbfragen(pool).LoescheTitel(ctx, repository.TitelLoeschauftrag{TitelIDs: []string{titelID}, Grund: "AUSSORTIERT", BearbeiterID: bearbeiter}); err != nil {
		t.Fatalf("Titel löschen: %v", err)
	}

	zugaenge, err := repository.LadeZugangsbuch(ctx, pool,
		time.Date(2026, time.March, 16, 0, 0, 0, 0, loc), time.Date(2026, time.September, 15, 0, 0, 0, 0, loc))
	if err != nil {
		t.Fatalf("Zugangsbuch: %v", err)
	}
	if len(zugaenge.Zeilen) != 1 {
		t.Fatalf("Zugangsbuch nach dem Löschen: %d Zeilen, erwartet die eine Lieferung", len(zugaenge.Zeilen))
	}
	z := zugaenge.Zeilen[0]
	if z.Barcode != "ZUG-GELOESCHT" || z.Titel != "Geloeschter Zugang" || z.Signatur != "Gel 1" ||
		z.Lieferant != "Buchhandlung Land" || z.Topf != mitteltopf.Land || z.Datum.Format("2006-01-02") != "2026-04-12" {
		t.Errorf("Zeile im Zugangsbuch: %+v", z)
	}

	von, bis := schulzeit.Halbjahr(schulzeit.Jetzt())
	abgaenge, err := repository.LadeAbgangsbuch(ctx, pool, von, bis)
	if err != nil {
		t.Fatalf("Abgangsbuch: %v", err)
	}
	if len(abgaenge.Zeilen) != 1 || abgaenge.Zeilen[0].Topf != mitteltopf.Land {
		t.Errorf("Abgangsbuch nach dem Löschen: %+v, erwartet ZUG-GELOESCHT im Topf des Landes", abgaenge.Zeilen)
	}
}
