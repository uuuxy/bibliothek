package repository

import (
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Die Frist von Hand, die Verlängerung einer überfälligen Ausleihe und die Übergabe eines Bescheids
// tragen im Verwaltungsprotokoll nur die Kennung der Ausleihe oder des Bescheids. Die Auskunft findet
// sie darüber, nennt das Buch oder Gerät dazu und nichts, was zu einem anderen Leser gehört.
func TestLadeDSGVOVerwaltungsEintraege_AusleiheUndBescheid(t *testing.T) {
	pool := pgTestPool(t)
	ctx := t.Context()
	f := legeBriefFallAn(t, pool)
	anderer := legeSchuelerAn(t, pool, "BRIEF-S2", "Andere", "7b")
	exemplar := testdaten.LegeExemplarAn(t, pool, testdaten.LegeLernmittelAn(t, pool, "Erdkunde 7"), "FRIST-1", false, "")
	var buch, geraet string
	if err := pool.QueryRow(ctx, `
		WITH g AS (INSERT INTO geraete (modellname, seriennummer, barcode_id) VALUES ('Tablet', 'SN-FRIST', 'FRIST-2') RETURNING id),
		     a AS (INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist) VALUES ($1, $2, NOW()) RETURNING id),
		     b AS (INSERT INTO ausleihen (geraet_id, schueler_id, rueckgabe_frist) SELECT id, $3, NOW() FROM g RETURNING id)
		SELECT a.id, b.id FROM a, b`, exemplar, f.leser, anderer).Scan(&buch, &geraet); err != nil {
		t.Fatalf("Ausleihen anlegen: %v", err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM ausleihen WHERE geraet_id = (SELECT id FROM geraete WHERE barcode_id = 'FRIST-2')`)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM geraete WHERE barcode_id = 'FRIST-2'`)
	})
	protokoll, bearbeiter := NewProtokollAbfragen(pool), legeBearbeiterAn(t, pool)
	for _, e := range []struct {
		aktion  string
		details map[string]any
	}{
		{"FRIST_OVERRIDE", map[string]any{"ausleihe_id": buch, "neue_frist": "2027-01-14T23:59:59+01:00"}},
		{"SCHADENSERSATZ_BESCHEID_UEBERGEBEN", map[string]any{"bescheid_id": f.bescheid}},
		{"UEBERFAELLIG_VERLAENGERT", map[string]any{"ausleihe_id": geraet}},
	} {
		if err := protokoll.ProtokolliereAdminAktion(ctx, bearbeiter, e.aktion, e.details); err != nil {
			t.Fatal(err)
		}
	}

	for leser, erwartet := range map[string]map[string]string{
		f.leser: {"FRIST_OVERRIDE": "Erdkunde 7 FRIST-1", "SCHADENSERSATZ_BESCHEID_UEBERGEBEN": " "},
		anderer: {"UEBERFAELLIG_VERLAENGERT": "Tablet FRIST-2"},
	} {
		zeilen, err := LadeDSGVOVerwaltungsEintraege(ctx, pool, leser)
		if err != nil {
			t.Fatal(err)
		}
		if len(zeilen) != len(erwartet) {
			t.Errorf("%d Einträge, erwartet %d: %+v", len(zeilen), len(erwartet), zeilen)
		}
		for _, z := range zeilen {
			if ding, da := erwartet[z.Aktion]; !da || z.Gegenstand+" "+z.Barcode != ding {
				t.Errorf("%s mit „%s %s“, erwartet %q", z.Aktion, z.Gegenstand, z.Barcode, ding)
			}
		}
	}
}
