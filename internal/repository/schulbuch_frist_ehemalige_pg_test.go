package repository

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/lmfplan"
	"bibliothek/internal/testdaten"
)

// Drei Anweisungen schreiben die Fristen der Schulbücher ganzer Klassen um: die
// Klassenverlängerung, der LMF-Plan (auch auf dem Rückweg zum Stichtag) und der Beginn des
// Büchertauschs. Ein Ehemaliger behält seine letzte Klasse: Sein überfälliges Buch bleibt in allen
// überfällig, sonst fiele er aus der Mahnliste. Was bei ihm noch läuft, geht mit der Klasse mit.
func TestSchulbuchFristen_UeberfaelligesEinesEhemaligenBleibt(t *testing.T) {
	ctx := context.Background()
	jetzt := time.Now()
	vorbei, laeuft, neu := jetzt.AddDate(0, -1, 0), jetzt.AddDate(0, 1, 0), jetzt.AddDate(0, 2, 0)
	von, bis := jetzt.AddDate(0, -6, 0), jetzt.AddDate(0, 6, 0)

	for name, setze := range map[string]func(q Datenbank) error{
		"Klassenverlängerung": func(q Datenbank) error {
			_, err := VerlaengereLernmittelDerKlasse(ctx, q, "10r1", neu)
			return err
		},
		"Termin im LMF-Plan": func(q Datenbank) error {
			_, err := NewLMFAbfragen(nil).SetzeLernmittelFristFuerKlassen(ctx, q, []string{"10r1"}, neu, von, bis, nil)
			return err
		},
		"Beginn des Büchertauschs": func(q Datenbank) error {
			_, err := NewLMFAbfragen(nil).SetzeLernmittelFristAbTauschbeginn(ctx, q, vorbei, lmfplan.FerientabelleAus(""), von, bis)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			pool := pgtest.Pool(t)
			testdaten.LeereBestandsdaten(t, pool)
			schuelerin := testdaten.LegeSchuelerAn(t, pool, "S-SFE-1", "Mia", "10R1")
			ehemalig := testdaten.LegeAbgaengerAn(t, pool, "S-SFE-2", "Tom", "10R1")
			faelle := []struct {
				was       string
				ausleihe  string
				frist     time.Time
				gehtNicht bool
			}{
				{was: "überfällig, noch in der Klasse", ausleihe: testdaten.LegeAusleiheMitFristAn(t, pool, schuelerin, "LMF Mathe 10", vorbei)},
				{was: "überfällig, ehemalig", ausleihe: testdaten.LegeAusleiheMitFristAn(t, pool, ehemalig, "LMF Physik 10", vorbei), gehtNicht: true},
				{was: "läuft noch, ehemalig", ausleihe: testdaten.LegeAusleiheMitFristAn(t, pool, ehemalig, "LMF Chemie 10", laeuft)},
			}
			for i := range faelle {
				faelle[i].frist = testdaten.LadeFrist(t, pool, faelle[i].ausleihe)
			}
			if err := setze(pool); err != nil {
				t.Fatal(err)
			}
			for _, fall := range faelle {
				if steht := testdaten.LadeFrist(t, pool, fall.ausleihe).Equal(fall.frist); steht != fall.gehtNicht {
					t.Errorf("%s: Frist unverändert = %v, erwartet %v", fall.was, steht, fall.gehtNicht)
				}
			}
		})
	}
}
