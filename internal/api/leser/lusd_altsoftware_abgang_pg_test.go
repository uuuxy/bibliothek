package leser

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Altsoftware führt auch Schüler als aktiv, die seit Jahren gegangen sind. Fehlen sie im ersten
// Export, werden sie Ehemalige, mit Namen und offenen Büchern; die Handanlage bleibt stehen.
// Fehlte nur ihre Klasse in der Datei, holt die vollständige Datei sie zurück: mit Geburtsdatum
// von selbst, ohne als Paar, das ein Mensch bestätigt.
func TestAltsoftwareSchueler_FehltImExportWirdEhemaligerUndKommtZurueck(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	legeAn := func(nr int, vorname, klasse string, mitDatum, ausAltsoftware bool) string {
		neu := nmSchueler{vorname: vorname, nachname: "Altbestand", klasse: klasse, barcode: fmt.Sprintf("LA-%d", nr)}
		if mitDatum {
			neu.geb = testdaten.Datum(2012, 3, nr)
		}
		if ausAltsoftware {
			neu.lusdID = testdaten.ZeigerAuf(fmt.Sprintf("altsoftware:%d", nr))
		}
		return legeNmSchuelerAn(t, ctx, pool, neu)
	}
	mitBuch := legeAn(1, "Mia", "9a", true, true)
	testdaten.LegeOffeneAusleiheAn(t, pool, mitBuch, "LA")
	ohneBuch := legeAn(2, "Ben", "9a", true, true)
	ohneDatum := legeAn(3, "Lea", "7a", false, true)
	vonHand := legeAn(4, "Gast", "8a", true, false)
	bleibt := legeAn(5, "Tom", "6a", true, true)

	type stand struct {
		Abgaenger, Gesperrt, MitUhr, Bestaetigt bool
		Grund, Nachname                         string
	}
	lies := func(id string) (z stand) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT ist_abgaenger, ist_gesperrt, abgaenger_seit IS NOT NULL, lusd_bestaetigt_am IS NOT NULL,
			COALESCE(block_reason, ''), nachname FROM schueler WHERE id = $1`, id).
			Scan(&z.Abgaenger, &z.Gesperrt, &z.MitUhr, &z.Bestaetigt, &z.Grund, &z.Nachname); err != nil {
			t.Fatal(err)
		}
		return z
	}

	zeileTom := nmZeile(2, "Tom", "Altbestand", "7a", testdaten.Datum(2012, 3, 5))
	ohneKlassen := nmDatei(zeileTom)
	prev, err := s.berechneLUSD(ctx, ohneKlassen, false, false)
	if err != nil {
		t.Fatalf("Vorschau: %v", err)
	}
	if len(prev.Abgaenger) != 3 || len(prev.NichtImExport) != 1 || prev.NichtImExport[0].ID != vonHand ||
		len(prev.NichtAbgleichbar) != 0 || prev.AktiveImBestand != 5 {
		t.Fatalf("Vorschau: Ehemalige %+v, nicht im Export %+v, nicht abgleichbar %+v, %d aktive; erwartet 3, die Handanlage, keinen, 5",
			prev.Abgaenger, prev.NichtImExport, prev.NichtAbgleichbar, prev.AktiveImBestand)
	}
	if _, err := s.berechneLUSD(ctx, ohneKlassen, true, true); err != nil {
		t.Fatalf("Anwenden: %v", err)
	}
	ehemalig := stand{Abgaenger: true, Gesperrt: true, MitUhr: true, Grund: repository.AbgaengerSperrgrund, Nachname: "Altbestand"}
	for id, soll := range map[string]stand{
		mitBuch: ehemalig, ohneBuch: ehemalig, ohneDatum: ehemalig,
		vonHand: {Nachname: "Altbestand"},
		bleibt:  {Bestaetigt: true, Nachname: "Altbestand"},
	} {
		if z := lies(id); z != soll {
			t.Errorf("nach dem Import ohne die Klassen = %+v, erwartet %+v", z, soll)
		}
	}
	if n := zaehle(t, pool, "id = $1 AND EXISTS (SELECT 1 FROM ausleihen a WHERE a.schueler_id = schueler.id AND a.rueckgabe_am IS NULL)", mitBuch); n != 1 {
		t.Error("das offene Buch hängt nicht mehr an der Ehemaligen")
	}

	vollstaendig := nmDatei(zeileTom,
		nmZeile(3, "Mia", "Altbestand", "10a", testdaten.Datum(2012, 3, 1)),
		nmZeile(4, "Ben", "Altbestand", "10a", testdaten.Datum(2012, 3, 2)),
		nmZeile(5, "Lea", "Altbestand", "8a", testdaten.Datum(2012, 3, 3)))
	prev, err = s.berechneLUSD(ctx, vollstaendig, false, false)
	if err != nil {
		t.Fatalf("zweite Vorschau: %v", err)
	}
	if len(prev.Rueckkehrer) != 2 || len(prev.Umbenennungen) != 1 || prev.Umbenennungen[0].SchuelerID != ohneDatum ||
		prev.Umbenennungen[0].Sicher || !prev.Umbenennungen[0].WarAbgaenger {
		t.Fatalf("zweite Vorschau: Rückkehrer %+v, Paare %+v; erwartet zwei und Lea als nicht vorangekreuztes Paar",
			prev.Rueckkehrer, prev.Umbenennungen)
	}
	if _, err := s.berechneLUSDLauf(ctx, vollstaendig, lusd.Lauf{Anwenden: true,
		Umbenennungen: []lusd.UmbenennungWahl{{Zeile: 5, SchuelerID: ohneDatum}}}); err != nil {
		t.Fatalf("zweites Anwenden: %v", err)
	}
	zurueck := stand{Bestaetigt: true, Nachname: "Altbestand"}
	mitOffenem := zurueck
	mitOffenem.Gesperrt, mitOffenem.Grund = true, repository.AbgaengerSperrgrundOffen
	for id, soll := range map[string]stand{mitBuch: mitOffenem, ohneBuch: zurueck, ohneDatum: zurueck} {
		if z := lies(id); z != soll {
			t.Errorf("nach der vollständigen Datei = %+v, erwartet %+v", z, soll)
		}
	}
	if n := zaehle(t, pool, "nachname = 'Altbestand'"); n != 5 {
		t.Errorf("%d Datensätze, erwartet weiterhin 5", n)
	}
}

// Die Rückfrage vor dem Massenabgang zählt auch die Schüler ohne Geburtsdatum, auf beiden Seiten
// der Quote. Ohne sie stünden hier drei Aktive im Bestand, zu wenige für die Rückfrage, und neun
// Schüler würden ohne ein Wort zu Ehemaligen.
func TestAltsoftwareSchueler_OhneDatumZaehlenInDerRueckfrage(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	var zeilen []lusd.Zeile
	for i := 1; i <= 12; i++ {
		neu := nmSchueler{vorname: "Kind", nachname: fmt.Sprintf("Nummer%02d", i), klasse: "7a",
			barcode: fmt.Sprintf("LR-%d", i), lusdID: testdaten.ZeigerAuf(fmt.Sprintf("altsoftware:%d", 100+i))}
		if i <= 3 {
			neu.geb = testdaten.Datum(2012, 5, i)
			zeilen = append(zeilen, nmZeile(1+i, neu.vorname, neu.nachname, "8a", neu.geb))
		}
		legeNmSchuelerAn(t, ctx, pool, neu)
	}

	_, err := s.berechneLUSD(ctx, nmDatei(zeilen...), true, false)
	var zuViele *lusd.MassenabgangFehler
	if !errors.As(err, &zuViele) || zuViele.Abgaenger != 9 || zuViele.Aktive != 12 {
		t.Fatalf("berechneLUSD(…) = %v, erwartet die Rückfrage mit 9 von 12", err)
	}
	if n := zaehle(t, pool, "ist_abgaenger"); n != 0 {
		t.Errorf("%d Ehemalige trotz Rückfrage, erwartet 0", n)
	}
}
