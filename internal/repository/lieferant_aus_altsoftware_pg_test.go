package repository

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Das Zugangsbuch nennt den Lieferanten der Bestellung; hat das Exemplar keine, den, den die bisherige Bibliothekssoftware an ihm
// führte. Gelöscht behält das Exemplar ihn, sonst stünde der Zugang danach ohne da.
func TestZugangsbuch_LieferantAusAltsoftware(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	titelID := testdaten.LegeTitelAn(t, pool, "Lieferantenprobe")
	nurAltsoftware := testdaten.LegeExemplarAn(t, pool, titelID, "LIEF-1", true, "")
	beides := testdaten.LegeExemplarAn(t, pool, titelID, "LIEF-2", true, "")
	testdaten.LegeExemplarAn(t, pool, titelID, "LIEF-3", true, "")
	var bestellung string
	if err := pool.QueryRow(ctx, `INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email)
		VALUES ('Händler der Bestellung', '') RETURNING id`).Scan(&bestellung); err != nil {
		t.Fatalf("Bestellung anlegen: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET erweiterte_eigenschaften = '{"altsoftware_lieferant": "Händler aus der bisherigen Bibliothekssoftware"}',
		bestellung_id = CASE WHEN id = $2 THEN $3::uuid END WHERE id IN ($1, $2)`, nurAltsoftware, beides, bestellung); err != nil {
		t.Fatalf("Lieferanten setzen: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET zugang_am = DATE '2026-05-04'`); err != nil {
		t.Fatalf("Zugang setzen: %v", err)
	}
	tag := time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)
	pruefe := func(wann string) {
		t.Helper()
		buch, err := LadeZugangsbuch(ctx, pool, tag, tag)
		if err != nil {
			t.Fatalf("%s: LadeZugangsbuch: %v", wann, err)
		}
		got := map[string]string{}
		for _, z := range buch.Zeilen {
			got[z.Barcode] = z.Lieferant
		}
		for barcode, want := range map[string]string{"LIEF-1": "Händler aus der bisherigen Bibliothekssoftware", "LIEF-2": "Händler der Bestellung", "LIEF-3": ""} {
			if lieferant, da := got[barcode]; !da || lieferant != want {
				t.Errorf("%s: Lieferant an %s = %q, erwartet %q", wann, barcode, lieferant, want)
			}
		}
	}
	pruefe("im Bestand")
	if _, err := NewTitelAbfragen(pool).LoescheTitel(ctx, TitelLoeschauftrag{TitelIDs: []string{titelID}, Grund: "AUSSORTIERT",
		BearbeiterID: testdaten.LegeBearbeiterAn(t, pool)}); err != nil {
		t.Fatalf("Titel löschen: %v", err)
	}
	pruefe("nach dem Löschen")
}
