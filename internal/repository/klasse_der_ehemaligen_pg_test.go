package repository

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Wer geht, behält seine letzte Klasse; im nächsten Schuljahr heißen die Jüngeren so. In einer Liste,
// die sich nach Klasse filtern lässt, steht ein Ehemaliger deshalb unter dem Namen seiner Gruppe wie
// in der Mahnliste: Unter seiner alten Klasse suchte ihn jemand bei den falschen Kindern.
func TestKlasseEinesEhemaligen_HeisstInFilterbarenListenWieInDerMahnliste(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	titel := testdaten.LegeTitelAn(t, pool, "LMF Physik 10")
	leser := map[string]string{
		"Mia": testdaten.LegeSchuelerAn(t, pool, "S-KDE-1", "Mia", "10R1"),
		"Tom": testdaten.LegeAbgaengerAn(t, pool, "S-KDE-2", "Tom", "10R1"),
	}
	laufendeNr := 9100
	for name, id := range leser {
		laufendeNr++
		if _, err := pool.Exec(ctx, `
			INSERT INTO schadensersatz_bescheide
				(schueler_id, mittel, kassenjahr, laufende_nr, referenznummer, frist_bis, gesamtbetrag, empfaenger_snapshot)
			VALUES ($1, 'land', 2099, $2, 'KDE-'||$3, CURRENT_DATE + 28, 5, '{}'::jsonb)`, id, laufendeNr, name); err != nil {
			t.Fatalf("Bescheid für %s: %v", name, err)
		}
		if _, err := pool.Exec(ctx, `
			UPDATE schadensfaelle SET bescheid_id = (SELECT id FROM schadensersatz_bescheide WHERE referenznummer = 'KDE-'||$2)
			WHERE id = $1`, testdaten.LegeForderungAn(t, pool, id, testdaten.LegeExemplarAn(t, pool, titel, "B-KDE-B-"+name, true, ""), "nicht_zurueckgegeben", "mit Brief"), name); err != nil {
			t.Fatalf("Forderung auf den Brief von %s: %v", name, err)
		}
		testdaten.LegeForderungAn(t, pool, id, testdaten.LegeExemplarAn(t, pool, titel, "B-KDE-F-"+name, true, ""), "nicht_zurueckgegeben", "ohne Brief")
		if _, err := pool.Exec(ctx, `INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist) VALUES ($1, $2, $3)`,
			testdaten.LegeExemplarAn(t, pool, titel, "B-KDE-A-"+name, true, ""), id, time.Now().AddDate(0, 0, 14)); err != nil {
			t.Fatalf("Ausleihe von %s: %v", name, err)
		}
	}

	bescheide := NewBescheidAbfragen(pool)
	for liste, lade := range map[string]func() (map[string]string, error){
		"Bescheide": func() (map[string]string, error) {
			zeilen, err := bescheide.LadeListe(ctx, false)
			klassen := map[string]string{}
			for _, z := range zeilen {
				klassen[*z.SchuelerID] = z.Klasse
			}
			return klassen, err
		},
		"Forderungen ohne Bescheid": func() (map[string]string, error) {
			zeilen, err := bescheide.LadeForderungenOhneBescheid(ctx)
			klassen := map[string]string{}
			for _, z := range zeilen {
				klassen[z.SchuelerID] = z.Klasse
			}
			return klassen, err
		},
		"Ausleiher des Titels": func() (map[string]string, error) {
			zeilen, err := LadeAusleiherDesTitels(ctx, pool, titel)
			klassen := map[string]string{}
			for _, z := range zeilen {
				klassen[leser[z.Vorname]] = z.Klasse
			}
			return klassen, err
		},
	} {
		klassen, err := lade()
		if err != nil {
			t.Fatalf("%s: %v", liste, err)
		}
		if klassen[leser["Mia"]] != "10R1" || klassen[leser["Tom"]] != GruppeEhemalige {
			t.Errorf("%s: Mia steht unter %q, Tom unter %q; erwartet „10R1“ und %q", liste, klassen[leser["Mia"]], klassen[leser["Tom"]], GruppeEhemalige)
		}
	}
}
