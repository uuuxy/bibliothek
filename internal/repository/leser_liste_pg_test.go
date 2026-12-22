package repository

import (
	"context"
	"testing"

	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
)

// TestLadeLeserListe_ZeigtKollegium ist der Rot-Test der Leserdatei: Eine Liste über die
// Sicht `schueler` zeigt nur Schüler. Ein Kollege
// stünde in keiner Liste — man sähe nicht, welche Bücher er hat.
//
// Zwei Eigenschaften prüft dieser Test, und keine ist selbstverständlich:
//
//  1. Die Spalten klasse, abgaenger_jahr und barcode_id sind seit Migration 123 nullbar.
//     Ohne coalesce zerbricht der Scan an der ersten Lehrkraft — ein 500 an der Stelle,
//     wo eben noch eine Liste stand (Bugklasse „nullbare Spalte → 500").
//  2. Kollegium steht vorn. Die ungefilterte Liste ist bei 500 Zeilen gekappt; stünde
//     das Kollegium hinter den Schülern, wäre es bei 875 Schülern nie zu sehen — und
//     zwar lautlos.
func TestLadeLeserListe_ZeigtKollegium(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	legeSuchSchuelerAn(t, pool, "LLIST-1", "Lena", "Hoffmann")
	legeSuchLeserAn(t, pool, "LLIST-2", "Katrin", "Wendlandt", "lehrkraft")
	legeSuchLeserAn(t, pool, "", "Hendrik", "Aalbers", "liv")

	repo := NewLeserAbfragen(pool)

	// Die Schülerdatei-Sicht bleibt, was sie war.
	nurSchueler, err := repo.LadeSchuelerListe(ctx, nil, "", LeserSortierung{})
	if err != nil {
		t.Fatalf("Schülerliste: %v", err)
	}
	if len(nurSchueler) != 1 || nurSchueler[0].Nachname != "Hoffmann" {
		t.Errorf("ohne Art-Angabe darf die Liste nur Schüler zeigen, bekommen: %+v", nurSchueler)
	}

	alle, err := repo.LadeLeserListe(ctx, nil, "", LeserSortierung{})
	if err != nil {
		t.Fatalf("Leserliste: %v", err)
	}
	if len(alle) != 3 {
		t.Fatalf("die Leserdatei zeigt alle drei, bekommen: %d (%+v)", len(alle), alle)
	}
	if alle[0].Nachname != "Aalbers" || alle[1].Nachname != "Wendlandt" {
		t.Errorf("Kollegium gehört an den Anfang (die Liste ist bei 500 gekappt), bekommen: %s, %s, %s",
			alle[0].Nachname, alle[1].Nachname, alle[2].Nachname)
	}
	if alle[0].Art != "liv" || alle[1].Art != "lehrkraft" || alle[2].Art != "schueler" {
		t.Errorf("Art je Zeile: %q, %q, %q", alle[0].Art, alle[1].Art, alle[2].Art)
	}
	if alle[0].BarcodeID != "" || alle[0].Klasse != "" || alle[0].AbgaengerJahr != 0 {
		t.Errorf("ein Kollege ohne Ausweis und ohne Klasse muss leere Felder liefern: %+v", alle[0])
	}

	// Die Suche läuft über alle — genau das ist „eine Suche über alle Leser".
	treffer, err := repo.LadeLeserListe(ctx, nil, "Wendlandt", LeserSortierung{})
	if err != nil {
		t.Fatalf("Suche in der Leserdatei: %v", err)
	}
	if len(treffer) != 1 || treffer[0].Nachname != "Wendlandt" {
		t.Errorf("Suche nach einem Kollegen: %+v", treffer)
	}
}

// TestLadeKlassen_OhneEhemalige: Die Klassenauswahl (Leserakte, Klassensätze, Klassenleitungen,
// LMF-Verlängerung, Ausweise je Klasse) bietet die Klassen der aktiven Schüler. Eine Klasse, in der
// nur noch Ehemalige stehen, fehlt, gleich ob sie ihre letzte Klasse behalten haben oder aus der
// bisherigen Bibliothekssoftware ohne eine kamen („ABG“); eine Klasse mit beiden bleibt.
func TestLadeKlassen_OhneEhemalige(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)

	testdaten.LegeSchuelerAn(t, pool, "LKL-1", "Aktiv", "05F1")
	testdaten.LegeAbgaengerAn(t, pool, "LKL-2", "Gemischt", "05F1")
	testdaten.LegeAbgaengerAn(t, pool, "LKL-3", "Altbestand", "ABG")
	testdaten.LegeAbgaengerAn(t, pool, "LKL-4", "Abgleich", "13T3")

	klassen, err := NewLeserAbfragen(pool).LadeKlassen(context.Background())
	if err != nil {
		t.Fatalf("Klassen laden: %v", err)
	}
	if diff := cmp.Diff([]string{"05F1"}, klassen); diff != "" {
		t.Errorf("Klassen der aktiven Schüler (-erwartet +bekommen):\n%s", diff)
	}
}
