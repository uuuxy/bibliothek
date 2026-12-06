package repository

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/testdaten"
)

// Der nächtliche Lauf liest seine Liste, bevor er löscht. Wer danach nicht mehr löschreif ist,
// hier vom LUSD-Import wieder als Schüler geführt, bleibt stehen; der löschreife Abgänger daneben
// geht.
func TestLoescheAbgaengerEndgueltig_NurWennNochLoeschreif(t *testing.T) {
	pool := pgTestPool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	jetzt := time.Now()

	geht := testdaten.LegeSchuelerAn(t, pool, "S-REIF-1", "Geht", "10a")
	bleibt := testdaten.LegeSchuelerAn(t, pool, "S-REIF-2", "Bleibt", "10a")
	if _, err := pool.Exec(ctx, `UPDATE leser SET ist_abgaenger = true, abgaenger_jahr = 2020, anonymized_at = now()
		WHERE id = ANY($1)`, []string{geht, bleibt}); err != nil {
		t.Fatalf("Abgänger anlegen: %v", err)
	}
	liste, err := LadeLoeschreifeAbgaenger(ctx, pool, jetzt)
	if err != nil {
		t.Fatalf("Liste lesen: %v", err)
	}
	if len(liste) != 2 {
		t.Fatalf("die Liste des Laufs nennt %d Abgänger, erwartet beide", len(liste))
	}

	if _, err := pool.Exec(ctx, `UPDATE leser SET ist_abgaenger = false WHERE id = $1`, bleibt); err != nil {
		t.Fatalf("zurückholen: %v", err)
	}
	for _, a := range liste {
		weg, err := NewLeserAbfragen(pool).LoescheAbgaengerEndgueltig(ctx, a.ID, jetzt)
		if err != nil {
			t.Fatalf("löschen: %v", err)
		}
		if weg != (a.ID == geht) {
			t.Errorf("Abgänger %s: weg=%v", a.ID, weg)
		}
	}
	if leserzeileExistiert(t, pool, geht) {
		t.Error("der löschreife Abgänger steht noch da")
	}
	if !leserzeileExistiert(t, pool, bleibt) {
		t.Error("der Schüler, den der LUSD-Import zurückgeholt hat, ist endgültig gelöscht")
	}
}
