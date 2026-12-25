package repository_test

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Zwei Jahre mit bekannten Zahlen, die Grenzfälle an Silvester und Neujahr in Ortszeit: Die
// Jahresstatistik nennt dasselbe wie Zugangsbuch, Abgangsbuch und Statistik, und der Bestand geht von
// einem Jahr zum nächsten auf.
func TestJahresstatistik_ZaehltWieDieBuecher(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx, loc := context.Background(), schulzeit.Zone()
	mussGehen := func(anweisung string, werte ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, anweisung, werte...); err != nil {
			t.Fatalf("%s: %v", anweisung, err)
		}
	}
	um := func(jahr int, monat time.Month, tag, stunde, minute int) time.Time {
		return time.Date(jahr, monat, tag, stunde, minute, 0, 0, loc)
	}
	roman, mathe := testdaten.LegeTitelAn(t, pool, "Krabat"), testdaten.LegeLernmittelAn(t, pool, "Mathebuch 7")
	exemplar := func(titel, barcode, zugang string) {
		t.Helper()
		mussGehen(`INSERT INTO buecher_exemplare (titel_id, barcode_id, zugang_am) VALUES ($1, $2, $3::text::date)`, titel, barcode, zugang)
	}
	geht := func(barcode, grund string, am *time.Time) {
		t.Helper()
		mussGehen(`UPDATE buecher_exemplare SET ist_ausleihbar = false, ist_ausgesondert = true, aussonderung_grund = $2 WHERE barcode_id = $1`, barcode, grund)
		mussGehen(`UPDATE buecher_exemplare SET ausgesondert_am = $2 WHERE barcode_id = $1`, barcode, am)
	}
	silvester, neujahr := um(2025, time.December, 31, 23, 30), um(2026, time.January, 1, 0, 30)
	september := um(2026, time.September, 10, 9, 0)

	exemplar(roman, "JS-BLEIBT", "2024-05-10")
	exemplar(roman, "JS-SILVESTER", "2025-12-31")
	exemplar(roman, "JS-NEUJAHR", "2026-01-01")
	exemplar(roman, "JS-VERLOREN-SILVESTER", "2024-05-10")
	geht("JS-VERLOREN-SILVESTER", "VERLUST", &silvester)
	exemplar(roman, "JS-AUSSORTIERT-NEUJAHR", "2024-05-10")
	geht("JS-AUSSORTIERT-NEUJAHR", "AUSSORTIERT", &neujahr)
	exemplar(roman, "JS-OHNE-ABGANGSTAG", "2025-02-02")
	geht("JS-OHNE-ABGANGSTAG", "AUSSORTIERT", nil)
	exemplar(mathe, "JS-MATHE", "2025-08-01")
	exemplar(mathe, "JS-MATHE-BESCHAEDIGT", "2026-08-01")
	geht("JS-MATHE-BESCHAEDIGT", "BESCHAEDIGUNG", &september)
	testdaten.LegeExemplarImZulaufAn(t, pool, roman, "JS-ZULAUF")
	mussGehen(`INSERT INTO geloeschte_exemplare (exemplar_id, barcode, titel, zugang_am, topf, abgang_am, grund, ist_lernmittel)
		VALUES (gen_random_uuid(), 'JS-GELOESCHT-LAND', 'Mathebuch 6', '2024-05-10', 'land', $1, 'VERLUST', NULL),
		       (gen_random_uuid(), 'JS-GELOESCHT-OHNE-ZUGANG', 'Momo', NULL, 'schultraeger', $1, 'AUSSORTIERT', false)`,
		um(2026, time.March, 5, 12, 0))
	for barcode, tage := range map[string][]time.Time{
		"JS-BLEIBT": {silvester, neujahr, um(2026, time.June, 1, 10, 0)}, "JS-MATHE": {september},
	} {
		for _, tag := range tage {
			mussGehen(`INSERT INTO ausleihen (exemplar_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
				SELECT id, $2, $2, $2 FROM buecher_exemplare WHERE barcode_id = $1`, barcode, tag)
		}
	}

	soll := map[int]repository.Jahresstatistik{
		2025: {Bibliothek: repository.JahresstatistikTeil{Bestand: 4, Zugaenge: 2, Abgaenge: 1, Verluste: 1, Ausleihen: 1},
			Lernmittel: repository.JahresstatistikTeil{Bestand: 2, Zugaenge: 1}},
		2026: {Bibliothek: repository.JahresstatistikTeil{Bestand: 3, Zugaenge: 1, Abgaenge: 2, Ausleihen: 2},
			Lernmittel: repository.JahresstatistikTeil{Bestand: 1, Zugaenge: 1, Abgaenge: 2, Verluste: 2, Ausleihen: 1}},
	}
	for jahr, will := range soll {
		von, bis := um(jahr, time.January, 1, 0, 0), um(jahr, time.December, 31, 0, 0)
		ist, err := repository.LadeJahresstatistik(ctx, pool, von, bis)
		if err != nil {
			t.Fatal(err)
		}
		if ist != will {
			t.Errorf("%d: %+v, erwartet %+v", jahr, ist, will)
		}
		zugang, err := repository.LadeZugangsbuch(ctx, pool, von, bis)
		if err != nil {
			t.Fatal(err)
		}
		abgang, err := repository.LadeAbgangsbuch(ctx, pool, von, bis)
		if err != nil {
			t.Fatal(err)
		}
		if z, a := ist.Bibliothek.Zugaenge+ist.Lernmittel.Zugaenge, ist.Bibliothek.Abgaenge+ist.Lernmittel.Abgaenge; z != len(zugang.Zeilen) || a != len(abgang.Zeilen) {
			t.Errorf("%d: %d Zugänge und %d Abgänge, die Bücher nennen %d und %d", jahr, z, a, len(zugang.Zeilen), len(abgang.Zeilen))
		}
	}
	heute, err := repository.LadeBestandKennzahlen(ctx, pool, "")
	if err != nil {
		t.Fatal(err)
	}
	if n := soll[2026].Bibliothek.Bestand + soll[2026].Lernmittel.Bestand; heute.AktiverBestand != n {
		t.Errorf("die Statistik nennt %d Exemplare im Bestand, die Jahresstatistik %d", heute.AktiverBestand, n)
	}
}
