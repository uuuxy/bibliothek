package repository

import (
	"context"
	"testing"

	"bibliothek/internal/pgtest"
)

// Der Vergleich mit dem Vorjahr zählt die Ausleihen desselben Kalendermonats ein Jahr davor,
// und nur dort: Die Ausleihe des Vorjahrs erhöht weder die Ausleihen noch einen anderen Monat.
func TestLadeMonatsTrend_ZaehltDieAusleihenDesVorjahrs(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tx := beginne(t, pool)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()
	// Gezählt wird der Unterschied: Die Testdatenbank trägt Ausleihen anderer Tests.
	zaehle := func() []MonatsTrendPunkt {
		t.Helper()
		trend, err := LadeMonatsTrend(ctx, tx, "")
		if err != nil || len(trend) != 12 {
			t.Fatalf("LadeMonatsTrend: %d Monate, %v", len(trend), err)
		}
		return trend
	}
	vorher := zaehle()

	_, leserID, bearbeiterID := geraeteAufbau(t, tx, "vorjahr")
	// Mitte des Monats vor einem Jahr liegt in jeder Zone weit weg von einer Monatsgrenze.
	if _, err := tx.Exec(ctx, `
		WITH ti AS (INSERT INTO buecher_titel (titel) VALUES ('Vorjahr-Probe') RETURNING id),
		     e AS (INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, 'VORJAHR-1' FROM ti RETURNING id),
		     z AS (SELECT (date_trunc('month', now() AT TIME ZONE 'Europe/Berlin') - INTERVAL '1 year' + INTERVAL '14 days')
		                  AT TIME ZONE 'Europe/Berlin' AS am)
		INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		SELECT e.id, $1, $2, z.am, z.am + INTERVAL '14 days', z.am + INTERVAL '7 days'
		FROM e, z`, leserID, bearbeiterID); err != nil {
		t.Fatalf("Ausleihe anlegen: %v", err)
	}

	nachher := zaehle()
	for i := range nachher {
		vorjahr := vorher[i].AusleihenVorjahr
		if i == len(nachher)-1 {
			vorjahr++
		}
		if nachher[i].AusleihenVorjahr != vorjahr || nachher[i].Ausleihen != vorher[i].Ausleihen {
			t.Errorf("Monat %s: %d Ausleihen und %d im Vorjahr, erwartet %d und %d",
				nachher[i].Monat, nachher[i].Ausleihen, nachher[i].AusleihenVorjahr, vorher[i].Ausleihen, vorjahr)
		}
	}
}

// Die Zahlen je Fach: Zum Bestand zählen die Exemplare, die eingetroffen und nicht ausgesondert
// sind; die Ausleihen zählen im Zeitraum, auch die eines ausgesonderten Exemplars. Ein Titel ohne
// Fach zählt unter dem leeren Fach, und der Filter des Bestands gilt wie in der übrigen Statistik.
func TestLadeAusleihenJeFach_ZaehltBestandUndAusleihenImZeitraum(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tx := beginne(t, pool)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()
	const fach = "Fach-Probe der Statistik"
	zeileZu := func(zeitraum, bestand, name string) (FachAusleihen, bool) {
		t.Helper()
		filter, _ := BestandsFilterBedingung(bestand)
		zeilen, err := LadeAusleihenJeFach(ctx, tx, AusleihZeitraumBedingung(zeitraum), filter)
		if err != nil {
			t.Fatalf("LadeAusleihenJeFach: %v", err)
		}
		for _, z := range zeilen {
			if z.Fach == name {
				return z, true
			}
		}
		return FachAusleihen{}, false
	}
	ohneFachVorher, _ := zeileZu("", "", "")

	_, leserID, bearbeiterID := geraeteAufbau(t, tx, "fachstat")
	if _, err := tx.Exec(ctx, `
		WITH k AS (INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('FPSTAT', $1) RETURNING bezeichnung),
		     ti AS (INSERT INTO buecher_titel (titel, subject) SELECT 'Fach-Probe', bezeichnung FROM k RETURNING id),
		     e AS (
		         INSERT INTO buecher_exemplare (titel_id, barcode_id, zugang_am, ist_ausgesondert, aussonderung_grund,
		                                        bestellstatus, ist_ausleihbar)
		         SELECT ti.id, x.barcode, x.zugang, x.aus, x.grund, x.bestellt, x.bestellt IS NULL FROM ti, (VALUES
		             ('FPSTAT-1', CURRENT_DATE, false, NULL, NULL),
		             ('FPSTAT-2', CURRENT_DATE, false, NULL, NULL),
		             ('FPSTAT-3', CURRENT_DATE, true, 'AUSSORTIERT', NULL),
		             ('FPSTAT-4', NULL::date, false, NULL, 'bestellt')) AS x(barcode, zugang, aus, grund, bestellt)
		         RETURNING id, barcode_id)
		INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		SELECT e.id, $2, $3, a.am, a.am + INTERVAL '14 days', a.am
		FROM e JOIN (VALUES
		    ('FPSTAT-1', now()),
		    ('FPSTAT-2', now()),
		    ('FPSTAT-3', now()),
		    ('FPSTAT-1', now() - INTERVAL '2 years')) AS a(barcode, am) ON a.barcode = e.barcode_id`,
		fach, leserID, bearbeiterID); err != nil {
		t.Fatalf("Fach mit Exemplaren und Ausleihen anlegen: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		WITH ti AS (INSERT INTO buecher_titel (titel) VALUES ('Ohne-Fach-Probe') RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, zugang_am) SELECT id, 'FPSTAT-5', CURRENT_DATE FROM ti`); err != nil {
		t.Fatalf("Titel ohne Fach anlegen: %v", err)
	}

	for _, f := range []struct {
		zeitraum  string
		ausleihen int
	}{{"", 4}, {"schuljahr", 3}} {
		z, gefunden := zeileZu(f.zeitraum, "", fach)
		if !gefunden || z.Exemplare != 2 || z.Ausleihen != f.ausleihen {
			t.Errorf("Zeitraum %q: %+v (gefunden %v), erwartet 2 Exemplare und %d Ausleihen", f.zeitraum, z, gefunden, f.ausleihen)
		}
	}
	if z, gefunden := zeileZu("", "lmf", fach); gefunden {
		t.Errorf("Der Filter Lernmittel lässt das Fach eines freien Titels durch: %+v", z)
	}
	if z, _ := zeileZu("", "", ""); z.Exemplare != ohneFachVorher.Exemplare+1 {
		t.Errorf("ohne Fach: %d Exemplare, erwartet %d", z.Exemplare, ohneFachVorher.Exemplare+1)
	}
}
