package repository

import (
	"context"
	"testing"

	"bibliothek/internal/pgtest"

	"github.com/google/go-cmp/cmp"
)

// Die Seite eines Fachs zählt wie seine Zeile in den Fächern: Exemplare, die eingetroffen und nicht
// ausgesondert sind, und Ausleihen im Zeitraum, auch die eines ausgesonderten Exemplars. Ein Titel
// steht dort, wenn er Exemplare im Bestand oder Ausleihen im Zeitraum hat; die Zeilen ergeben
// zusammen die Zahlen des Fachs.
func TestLadeTitelImFach_ZaehltWieDieZeileDesFachs(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tx := beginne(t, pool)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()
	const fach = "Fach-Probe der Titelliste"
	type zeile struct {
		Titel     string
		Exemplare int
		Anzahl    int
	}
	titelZu := func(name, zeitraum, bestand string) []zeile {
		t.Helper()
		filter, _ := BestandsFilterBedingung(bestand)
		titel, err := LadeTitelImFach(ctx, tx, name, AusleihZeitraumBedingung(zeitraum), filter)
		if err != nil {
			t.Fatalf("LadeTitelImFach: %v", err)
		}
		zeilen := []zeile{}
		for _, f := range titel {
			zeilen = append(zeilen, zeile{f.Titel, f.Exemplare, f.Anzahl})
		}
		return zeilen
	}

	_, leserID, bearbeiterID := geraeteAufbau(t, tx, "fachtitel")
	if _, err := tx.Exec(ctx, `
		WITH k AS (
		         INSERT INTO systematik_kategorien (kuerzel, bezeichnung)
		         VALUES ('FTSTAT', $1), ('FTSTA2', 'Anderes Fach der Probe') RETURNING kuerzel, bezeichnung),
		     ti AS (
		         INSERT INTO buecher_titel (titel, subject)
		         SELECT x.titel, k.bezeichnung
		         FROM (VALUES ('Probe A', 'FTSTAT'), ('Probe B', 'FTSTAT'), ('Probe C', 'FTSTAT'), ('Probe D', 'FTSTA2'))
		             AS x(titel, kuerzel) JOIN k ON k.kuerzel = x.kuerzel
		         RETURNING id, titel),
		     e AS (
		         INSERT INTO buecher_exemplare (titel_id, barcode_id, zugang_am, ist_ausgesondert, aussonderung_grund,
		                                        bestellstatus, ist_ausleihbar)
		         SELECT ti.id, x.barcode, x.zugang, x.aus, x.grund, x.bestellt, x.bestellt IS NULL
		         FROM ti JOIN (VALUES
		             ('Probe A', 'FTSTAT-1', CURRENT_DATE, false, NULL, NULL),
		             ('Probe A', 'FTSTAT-2', CURRENT_DATE, false, NULL, NULL),
		             ('Probe A', 'FTSTAT-3', CURRENT_DATE, true, 'AUSSORTIERT', NULL),
		             ('Probe A', 'FTSTAT-4', NULL::date, false, NULL, 'bestellt'),
		             ('Probe B', 'FTSTAT-5', CURRENT_DATE, false, NULL, NULL),
		             ('Probe C', 'FTSTAT-6', CURRENT_DATE, true, 'AUSSORTIERT', NULL),
		             ('Probe D', 'FTSTAT-7', CURRENT_DATE, false, NULL, NULL))
		             AS x(titel, barcode, zugang, aus, grund, bestellt) ON x.titel = ti.titel
		         RETURNING id, barcode_id)
		INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		SELECT e.id, $2, $3, a.am, a.am + INTERVAL '14 days', a.am
		FROM e JOIN (VALUES
		    ('FTSTAT-1', now()),
		    ('FTSTAT-2', now()),
		    ('FTSTAT-3', now()),
		    ('FTSTAT-1', now() - INTERVAL '2 years'),
		    ('FTSTAT-6', now()),
		    ('FTSTAT-7', now())) AS a(barcode, am) ON a.barcode = e.barcode_id`,
		fach, leserID, bearbeiterID); err != nil {
		t.Fatalf("Fach mit Titeln, Exemplaren und Ausleihen anlegen: %v", err)
	}

	for _, f := range []struct {
		zeitraum string
		want     []zeile
	}{
		{"", []zeile{{"Probe A", 2, 4}, {"Probe C", 0, 1}, {"Probe B", 1, 0}}},
		{"schuljahr", []zeile{{"Probe A", 2, 3}, {"Probe C", 0, 1}, {"Probe B", 1, 0}}},
	} {
		got := titelZu(fach, f.zeitraum, "")
		if diff := cmp.Diff(f.want, got); diff != "" {
			t.Errorf("Zeitraum %q: LadeTitelImFach (-erwartet +ist):\n%s", f.zeitraum, diff)
		}
		faecher, err := LadeAusleihenJeFach(ctx, tx, AusleihZeitraumBedingung(f.zeitraum), "")
		if err != nil {
			t.Fatalf("LadeAusleihenJeFach: %v", err)
		}
		summe := FachAusleihen{Fach: fach}
		for _, z := range got {
			summe.Exemplare += z.Exemplare
			summe.Ausleihen += z.Anzahl
		}
		gefunden := false
		for _, z := range faecher {
			if z.Fach == fach {
				gefunden = true
				if z != summe {
					t.Errorf("Zeitraum %q: Zeile des Fachs %+v, Summe der Titel %+v", f.zeitraum, z, summe)
				}
			}
		}
		if !gefunden {
			t.Errorf("Zeitraum %q: Das Fach fehlt in LadeAusleihenJeFach", f.zeitraum)
		}
	}
	if got := titelZu(fach, "", "lmf"); len(got) != 0 {
		t.Errorf("Der Filter Lernmittel lässt freie Titel durch: %+v", got)
	}

	if _, err := tx.Exec(ctx, `
		WITH ti AS (INSERT INTO buecher_titel (titel) VALUES ('Ohne-Fach-Probe der Titelliste') RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, zugang_am) SELECT id, 'FTSTAT-8', CURRENT_DATE FROM ti`); err != nil {
		t.Fatalf("Titel ohne Fach anlegen: %v", err)
	}
	gefunden := false
	for _, z := range titelZu("", "", "") {
		if z.Titel == "Ohne-Fach-Probe der Titelliste" {
			gefunden = z.Exemplare == 1 && z.Anzahl == 0
		}
	}
	if !gefunden {
		t.Errorf("Der Titel ohne Fach fehlt unter dem leeren Fach oder zählt falsch")
	}
}

// Die Seite eines Fachs nennt die eigenen Signaturen der Exemplare im Bestand wie die Bücherliste;
// ein ausgesondertes Exemplar zählt dort nicht mit.
func TestLadeTitelImFach_NenntDieSignaturenDerExemplare(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tx := beginne(t, pool)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()
	const fach = "Fach-Probe der Signaturen"
	if _, err := tx.Exec(ctx, `
		WITH k AS (INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('FTSIG', $1) RETURNING bezeichnung),
		     ti AS (INSERT INTO buecher_titel (titel, subject, signatur) SELECT 'Probe S', k.bezeichnung, 'Bio 4' FROM k RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, zugang_am, signatur, ist_ausgesondert, aussonderung_grund)
		SELECT ti.id, x.barcode, CURRENT_DATE, x.signatur, x.aus, x.grund
		FROM ti, (VALUES ('FTSIG-1', NULL, false, NULL), ('FTSIG-2', 'KS 11', false, NULL),
		                 ('FTSIG-3', 'ALT 1', true, 'AUSSORTIERT')) AS x(barcode, signatur, aus, grund)`, fach); err != nil {
		t.Fatalf("Fach mit Exemplaren unter eigener Signatur anlegen: %v", err)
	}
	titel, err := LadeTitelImFach(ctx, tx, fach, AusleihZeitraumBedingung(""), "")
	if err != nil {
		t.Fatalf("LadeTitelImFach: %v", err)
	}
	if len(titel) != 1 {
		t.Fatalf("%d Titel, erwartet 1", len(titel))
	}
	will := []SignaturBestand{{Signatur: "KS 11", Gesamt: 1, Verfuegbar: 1, Standorte: []StandortZahl{}}}
	if diff := cmp.Diff(will, titel[0].Signaturen); diff != "" {
		t.Errorf("Signaturen der Exemplare (-erwartet +ist):\n%s", diff)
	}
}

// Wurden die Ausleihen eines Titels mit seinen Exemplaren gelöscht, bleibt ihr letzter Tag am
// Titel (Migration 203). Die Seite des Fachs darf ihn dann nicht „Nie“ nennen, so wenig wie die
// Ladenhüter und die Titel-Verwaltung (sqlLetzteAusleihe).
func TestLadeTitelImFach_KenntGeloeschteAusleihen(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tx := beginne(t, pool)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()
	const fach = "Fach-Probe der gelöschten Ausleihen"
	if _, err := tx.Exec(ctx, `
		WITH k AS (INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('FTGEL', $1) RETURNING bezeichnung),
		     ti AS (INSERT INTO buecher_titel (titel, subject, letzte_ausleihe_geloeschter)
		            SELECT x.titel, k.bezeichnung, x.geloescht
		            FROM k, (VALUES ('Probe früher geliehen', DATE '2026-09-10'), ('Probe nie geliehen', NULL::date))
		                AS x(titel, geloescht)
		            RETURNING id, titel)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, zugang_am)
		SELECT ti.id, 'FTGEL-' || left(md5(ti.titel), 6), CURRENT_DATE FROM ti`, fach); err != nil {
		t.Fatalf("Fach mit zwei Titeln ohne Ausleihen anlegen: %v", err)
	}
	titel, err := LadeTitelImFach(ctx, tx, fach, AusleihZeitraumBedingung(""), "")
	if err != nil {
		t.Fatalf("LadeTitelImFach: %v", err)
	}
	ist := map[string]bool{}
	for _, f := range titel {
		ist[f.Titel] = f.FrueherGeliehen
	}
	will := map[string]bool{"Probe früher geliehen": true, "Probe nie geliehen": false}
	if diff := cmp.Diff(will, ist); diff != "" {
		t.Errorf("früher geliehen je Titel (-erwartet +ist):\n%s", diff)
	}
}
