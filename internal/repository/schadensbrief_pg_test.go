package repository

import (
	"context"
	"maps"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"

	"github.com/google/uuid"
)

// Die Rechnung nennt den Bescheid als Grund, wenn nichts mehr offen abzurechnen ist. Das stimmt nur
// für eine unbezahlte Forderung dieses Lesers, die auf einem Bescheid steht: Sonst hieße es bei einem
// Kind ohne Forderung, seine offenen Forderungen stünden auf einem Bescheid. Die Akte sperrt den Knopf
// „Ersatzforderung“ nach ZaehleOffeneSchaeden; die Zahl ohne Bescheid ist die Zahl der Zeilen, die die
// Rechnung druckt, sonst stünde der Knopf grau neben etwas Druckbarem oder führte ins Leere.
func TestHatOffeneForderungAufBescheid(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	testdaten.LeereBescheide(t, pool)
	ctx := context.Background()
	bearbeiter := testdaten.LegeBearbeiterAn(t, pool)
	titel := testdaten.LegeLernmittelAn(t, pool, "Bescheid-Testband")
	repo := NewBescheidAbfragen(pool)

	forderung := func(t *testing.T, kind, barcode string, aufBescheid bool) string {
		t.Helper()
		id := testdaten.LegeForderungAn(t, pool, kind, testdaten.LegeExemplarAn(t, pool, titel, barcode, true, ""), string(SchadensArtNichtZurueck), barcode)
		if aufBescheid {
			if _, err := repo.LegeAn(ctx, BescheidEingabe{
				SchuelerID: kind, Mittel: "land", Kassenjahr: time.Now().Year(), FristBis: time.Now().AddDate(0, 0, 28),
				Positionen:     []BescheidPositionEingabe{{SchadensfallID: id, Betrag: 1200}},
				Empfaenger:     map[string]string{"name": "Testkind"},
				ErstelltVon:    bearbeiter,
				Referenznummer: func(nr int) string { return barcode },
			}); err != nil {
				t.Fatalf("Bescheid %s: %v", barcode, err)
			}
		}
		return id
	}

	mitBescheid := testdaten.LegeSchuelerAn(t, pool, "S-AUFB-1", "Mitbescheid", "07B")
	forderung(t, mitBescheid, "AUFB-1", true)
	ohneBescheid := testdaten.LegeSchuelerAn(t, pool, "S-AUFB-2", "Ohnebescheid", "07B")
	forderung(t, ohneBescheid, "AUFB-2", false)
	bezahlt := testdaten.LegeSchuelerAn(t, pool, "S-AUFB-3", "Bezahlt", "07B")
	if _, err := pool.Exec(ctx, `UPDATE schadensfaelle SET ist_bezahlt = true WHERE id = $1`, forderung(t, bezahlt, "AUFB-3", true)); err != nil {
		t.Fatal(err)
	}
	ohneForderung := testdaten.LegeSchuelerAn(t, pool, "S-AUFB-4", "Ohneforderung", "07B")
	gemischt := testdaten.LegeSchuelerAn(t, pool, "S-AUFB-5", "Gemischt", "07B")
	forderung(t, gemischt, "AUFB-5", true)
	forderung(t, gemischt, "AUFB-6", false)

	for _, f := range []struct {
		name   string
		kind   string
		soll   bool
		druckt int
	}{
		{"unbezahlt auf einem Bescheid", mitBescheid, true, 0},
		{"unbezahlt ohne Bescheid", ohneBescheid, false, 1},
		{"bezahlt auf einem Bescheid", bezahlt, false, 0},
		{"gar keine Forderung", ohneForderung, false, 0},
		{"eine auf einem Bescheid, eine ohne", gemischt, true, 1},
	} {
		ist, err := HatOffeneForderungAufBescheid(ctx, pool, uuid.MustParse(f.kind))
		if err != nil {
			t.Fatalf("%s: %v", f.name, err)
		}
		if ist != f.soll {
			t.Errorf("%s: %v, erwartet %v", f.name, ist, f.soll)
		}
		zeilen, err := LadeOffeneForderungenOhneBescheid(ctx, pool, uuid.MustParse(f.kind))
		if err != nil {
			t.Fatalf("%s: Rechnung: %v", f.name, err)
		}
		_, ohne, _, err := ZaehleOffeneSchaeden(ctx, pool, f.kind)
		if err != nil {
			t.Fatalf("%s: Akte: %v", f.name, err)
		}
		if len(zeilen) != f.druckt || ohne != f.druckt {
			t.Errorf("%s: Rechnung druckt %d Zeilen, Akte zählt %d ohne Bescheid, erwartet beide %d", f.name, len(zeilen), ohne, f.druckt)
		}
	}
}

// Die Rechnung nennt im Betreff, ob ein Medium verloren oder beschädigt ist; die Art steht an der
// Forderung.
func TestLadeOffeneForderungenOhneBescheid_NenntDieArt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	kind := testdaten.LegeSchuelerAn(t, pool, "S-ART-1", "Artkind", "07B")
	for titel, art := range map[string]SchadensArt{"Verlorener Atlas": SchadensArtNichtZurueck, "Zerrissener Atlas": SchadensArtBeschaedigt} {
		exemplar := testdaten.LegeExemplarAn(t, pool, testdaten.LegeTitelAn(t, pool, titel), "ART-"+titel[:4], true, "")
		testdaten.LegeForderungAn(t, pool, kind, exemplar, string(art), titel)
	}

	positionen, err := LadeOffeneForderungenOhneBescheid(context.Background(), pool, uuid.MustParse(kind))
	if err != nil {
		t.Fatal(err)
	}
	verloren := map[string]bool{}
	for _, p := range positionen {
		verloren[p.Titel] = p.Verloren
	}
	if !maps.Equal(verloren, map[string]bool{"Verlorener Atlas": true, "Zerrissener Atlas": false}) {
		t.Errorf("verloren = %v, erwartet nur den ersten", verloren)
	}
}
