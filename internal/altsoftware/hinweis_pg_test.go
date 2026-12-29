package altsoftware

import (
	"context"
	"testing"

	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
)

// Hinweis und Spende kommen am Exemplar an: der Hinweis im eigenen Feld, der Grund einer Sperre in der
// Notiz, die Spende als Eigentum „laut der bisherigen Bibliothekssoftware“. Ein Vermerk geht der Erwerbungsart vor.
func TestHinweisUndSpendeKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Vermerke = Vermerkzuordnung{"Erika-Muster-Schule": ""}
	ab.spenden = map[string]bool{"901": true}
	faelle := []struct {
		exemplar                           Exemplar
		notiz, hinweis, eigentum, herkunft string
	}{
		{Exemplar{Exemplarnummer: "101"}, "", "", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "102", Hinweise: []string{"1 CD hinten im Buch", "1 CD"}}, "", "1 CD hinten im Buch", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "103", Status: "8", Hinweise: []string{"1 CD"}}, "In der bisherigen Bibliothekssoftware: nicht auffindbar", "1 CD", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "104", Hinweise: []string{"liegt im Lehrerzimmer"}}, "", "liegt im Lehrerzimmer", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "105", Erwerbungsart: "901"}, "", "", mitteltopf.Spende, "altsoftware"},
		{Exemplar{Exemplarnummer: "106", Erwerbungsart: "902"}, "", "", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "107", Erwerbungsart: "901", Eigentumsvermerk: "Land Hessen"}, "", "", mitteltopf.Land, "altsoftware"},
		{Exemplar{Exemplarnummer: "108", Erwerbungsart: "901", Eigentumsvermerk: "Erika-Muster-Schule"}, "", "", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "109", Erwerbungsart: "901", Eigentumsvermerk: "Erika Muster"}, "", "", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "110", Eigentumsvermerk: "Förderverein"}, "", "", mitteltopf.Spende, "altsoftware"},
	}
	ab.Exemplare = nil
	for _, f := range faelle {
		e := f.exemplar
		e.ID, e.TitelID, e.Bibliotheksnummer, e.Zugangsdatum = "E"+e.Exemplarnummer, "1", testBibliothek, "05/03/07"
		ab.Exemplare = append(ab.Exemplare, e)
	}

	bericht, err := s.schreibeBestand(ctx, ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	if bericht.Hinweise != 3 {
		t.Errorf("Bericht = %d Hinweise, erwartet 3", bericht.Hinweise)
	}
	if bericht.SpendeNachErwerbungsart != 1 || bericht.EigentumSpende != 1 || bericht.EigentumLand != 1 ||
		bericht.VermerkOhneZuordnung != 1 || bericht.VermerkUnbekannt != 1 {
		t.Errorf("Bericht = Spende %d nach der Erwerbungsart, %d nach dem Vermerk, Land %d, Vermerk ohne Zuordnung %d, "+
			"unbekannt %d, erwartet je 1", bericht.SpendeNachErwerbungsart, bericht.EigentumSpende, bericht.EigentumLand,
			bericht.VermerkOhneZuordnung, bericht.VermerkUnbekannt)
	}

	akte, err := repository.LadeExemplareDesTitels(ctx, pool, bericht.TitelIDs["1"])
	if err != nil {
		t.Fatalf("LadeExemplareDesTitels: %v", err)
	}
	jeBarcode := map[string]repository.TitelExemplar{}
	for _, e := range akte {
		jeBarcode[e.BarcodeID] = e
	}
	for _, f := range faelle {
		e := jeBarcode[etikett(t, f.exemplar.Exemplarnummer)]
		if e.ZustandNotiz != f.notiz || e.Hinweis != f.hinweis || e.Eigentum != f.eigentum || e.EigentumHerkunft != f.herkunft {
			t.Errorf("Exemplar %s = Notiz %q, Hinweis %q, Eigentum %q (%s), erwartet %q, %q, %q (%s)", f.exemplar.Exemplarnummer,
				e.ZustandNotiz, e.Hinweis, e.Eigentum, e.EigentumHerkunft, f.notiz, f.hinweis, f.eigentum, f.herkunft)
		}
	}
	// Der Wortlaut bleibt bei der Herkunft, auch wenn ihn später jemand ändert; der Grund der Sperre
	// gehört nicht dazu.
	for nummer, want := range map[string]string{"102": "1 CD hinten im Buch", "103": "1 CD", "104": "liegt im Lehrerzimmer", "101": ""} {
		var got string
		if err := pool.QueryRow(ctx, `SELECT coalesce(erweiterte_eigenschaften->>'altsoftware_hinweis', '')
			FROM buecher_exemplare WHERE id = $1`, bericht.ExemplarIDs["E"+nummer]).Scan(&got); err != nil {
			t.Fatalf("Exemplar %s: %v", nummer, err)
		}
		if got != want {
			t.Errorf("altsoftware_hinweis am Exemplar %s = %q, erwartet %q", nummer, got, want)
		}
	}
}
