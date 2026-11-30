package repository

import (
	"context"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Katalogliste und Einzel-Read zählen die verliehenen Exemplare getrennt von den verfügbaren: Ein
// gesperrtes Exemplar ist nicht verfügbar und trotzdem nicht verliehen. Die Bücherliste des
// Medienkatalogs schreibt sonst „verliehen“ neben ein Buch, auf dessen Rückgabe niemand warten kann.
func TestLadeTitelListe_NenntDieVerliehenen(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	abfragen := NewTitelAbfragen(pool)

	const marke = "Verliehenzahl"
	schueler := testdaten.LegeSchuelerMitNamenAn(t, pool, "A-VLZ-1", "Vorname", "Nachname", "06C", 2032)
	verliehen := testdaten.LegeTitelAn(t, pool, marke+" eins weg, eins da")
	gesperrt := testdaten.LegeTitelAn(t, pool, marke+" gesperrt")
	t.Cleanup(func() {
		for _, sql := range []string{
			`DELETE FROM ausleihen WHERE schueler_id = $1`,
			`DELETE FROM schueler WHERE id = $1`,
		} {
			if _, err := pool.Exec(context.Background(), sql, schueler); err != nil {
				t.Errorf("Aufräumen: %v", err)
			}
		}
		if _, err := pool.Exec(context.Background(),
			`DELETE FROM buecher_titel WHERE id = ANY($1::uuid[])`, []string{verliehen, gesperrt}); err != nil {
			t.Errorf("Aufräumen: %v", err)
		}
	})
	weg := testdaten.LegeExemplarAn(t, pool, verliehen, "B-VLZ-1", true, "")
	testdaten.LegeExemplarAn(t, pool, verliehen, "B-VLZ-2", true, "")
	testdaten.LegeAusleiheVorZweiTagenAn(t, pool, weg, schueler)
	testdaten.LegeExemplarAn(t, pool, gesperrt, "B-VLZ-3", false, "Präsenzbestand")

	// {gesamt, verfügbar, verliehen}
	erwartet := map[string][3]int{verliehen: {2, 1, 1}, gesperrt: {1, 0, 0}}
	liste, err := abfragen.LadeTitelListe(ctx, "", marke, false)
	if err != nil {
		t.Fatalf("LadeTitelListe: %v", err)
	}
	einzeln, err := abfragen.LadeTitelNachIDs(ctx, []string{verliehen, gesperrt})
	if err != nil {
		t.Fatalf("LadeTitelNachIDs: %v", err)
	}
	for tuer, titel := range map[string][]KatalogTitel{"LadeTitelListe": liste, "LadeTitelNachIDs": einzeln} {
		if len(titel) != len(erwartet) {
			t.Errorf("%s: %d Titel, erwartet %d", tuer, len(titel), len(erwartet))
		}
		for _, b := range titel {
			if ist := [3]int{b.Gesamt, b.Verfuegbar, b.Verliehen}; ist != erwartet[b.ID] {
				t.Errorf("%s, %s: gesamt, verfügbar, verliehen = %v, erwartet %v", tuer, b.Titel, ist, erwartet[b.ID])
			}
		}
	}
}
