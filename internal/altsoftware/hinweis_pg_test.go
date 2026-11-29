package altsoftware

import (
	"context"
	"strings"
	"testing"

	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
)

// Hinweis und Spende kommen an der Buchakte an: der Hinweis in der Notiz, hinter dem Grund einer
// Sperre, die Spende als Eigentum „laut Altsoftware“. Ein Vermerk geht der Erwerbungsart vor, und was
// ausgenommen ist, steht weder am Exemplar noch mit seinem Wortlaut im Protokoll.
func TestHinweisUndSpendeKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Vermerke = Vermerkzuordnung{"Erika-Muster-Schule": ""}
	ab.spenden = map[string]bool{"901": true}
	ab.hinweise = hinweisregel{Mitnehmen: true, Ausgenommen: []string{"verliehen an"}}
	faelle := []struct {
		exemplar                  Exemplar
		notiz, eigentum, herkunft string
	}{
		{Exemplar{Exemplarnummer: "101"}, "", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "102", Hinweise: []string{"1 CD hinten im Buch", "1 CD"}}, "1 CD hinten im Buch", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "103", Status: "8", Hinweise: []string{"1 CD"}}, "In Altsoftware: nicht auffindbar; 1 CD", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "104", Hinweise: []string{"verliehen an Erika Muster"}}, "", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "105", Erwerbungsart: "901"}, "", mitteltopf.Spende, "altsoftware"},
		{Exemplar{Exemplarnummer: "106", Erwerbungsart: "902"}, "", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "107", Erwerbungsart: "901", Eigentumsvermerk: "Land Hessen"}, "", mitteltopf.Land, "altsoftware"},
		{Exemplar{Exemplarnummer: "108", Erwerbungsart: "901", Eigentumsvermerk: "Erika-Muster-Schule"}, "", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "109", Erwerbungsart: "901", Eigentumsvermerk: "Erika Muster"}, "", mitteltopf.Schultraeger, "vorgabe"},
		{Exemplar{Exemplarnummer: "110", Eigentumsvermerk: "Förderverein"}, "", mitteltopf.Spende, "altsoftware"},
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
	if bericht.Hinweise != 2 || bericht.HinweisAusgenommen != 1 {
		t.Errorf("Bericht = %d Hinweise, %d ausgenommen, erwartet 2, 1", bericht.Hinweise, bericht.HinweisAusgenommen)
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
		if e.ZustandNotiz != f.notiz || e.Eigentum != f.eigentum || e.EigentumHerkunft != f.herkunft {
			t.Errorf("Exemplar %s = Notiz %q, Eigentum %q (%s), erwartet %q, %q (%s)", f.exemplar.Exemplarnummer,
				e.ZustandNotiz, e.Eigentum, e.EigentumHerkunft, f.notiz, f.eigentum, f.herkunft)
		}
	}
	// Der Wortlaut bleibt bei der Herkunft, auch wenn das Programm die Notiz später leert; der Grund der
	// Sperre gehört nicht dazu.
	for nummer, want := range map[string]string{"102": "1 CD hinten im Buch", "103": "1 CD", "104": "", "101": ""} {
		var got string
		if err := pool.QueryRow(ctx, `SELECT coalesce(erweiterte_eigenschaften->>'altsoftware_hinweis', '')
			FROM buecher_exemplare WHERE id = $1`, bericht.ExemplarIDs["E"+nummer]).Scan(&got); err != nil {
			t.Fatalf("Exemplar %s: %v", nummer, err)
		}
		if got != want {
			t.Errorf("altsoftware_hinweis am Exemplar %s = %q, erwartet %q", nummer, got, want)
		}
	}
	text := protokoll()
	if !strings.Contains(text, "E104") || !strings.Contains(text, "Hinweis ausgenommen") {
		t.Errorf("das Protokoll nennt das Exemplar mit dem ausgenommenen Hinweis nicht:\n%s", text)
	}
	if strings.Contains(text, "Erika Muster") || strings.Contains(text, "verliehen an") {
		t.Errorf("das Protokoll trägt den ausgenommenen Wortlaut weiter:\n%s", text)
	}
}

// Ohne die Entscheidung im Paket bleibt der Freitext draußen, ohne Warnung je Exemplar.
func TestHinweisOhneEntscheidungBleibtDraussen(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Exemplare[0].Hinweise, ab.Exemplare[0].Erwerbungsart = []string{"verliehen an Erika Muster"}, "901"
	bericht, err := s.schreibeBestand(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	if bericht.Hinweise != 0 || bericht.HinweisAusgenommen != 0 || bericht.SpendeNachErwerbungsart != 0 {
		t.Errorf("Bericht = %d Hinweise, %d ausgenommen, %d Spenden, erwartet je 0",
			bericht.Hinweise, bericht.HinweisAusgenommen, bericht.SpendeNachErwerbungsart)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_exemplare WHERE coalesce(zustand_notiz, '') <> ''
		OR erweiterte_eigenschaften ? 'altsoftware_hinweis' OR eigentum IS NOT NULL`); n != 0 {
		t.Errorf("%d Exemplare tragen Hinweis oder Eigentum ohne Entscheidung, erwartet 0", n)
	}
	if text := protokoll(); strings.Contains(text, "Hinweis") {
		t.Errorf("das Protokoll nennt einen Hinweis, über den niemand entschieden hat:\n%s", text)
	}
}
