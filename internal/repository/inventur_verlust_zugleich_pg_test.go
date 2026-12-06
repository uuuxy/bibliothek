package repository

import (
	"context"
	"testing"

	"bibliothek/internal/db"
)

// „Gefunden" im Fehlbestandsbericht und eine Änderung am selben Exemplar im selben Augenblick:
// Die Buchakte sperrt das Buch (Wasserschaden), während an einem anderen Platz „Gefunden"
// geklickt wird. Der Fund darf den neuen Stand nicht überschreiben; er findet keinen offenen
// Verlust mehr.
func TestMarkiereVerlustAlsGefunden_UeberschreibtGleichzeitigeSperreNicht(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	bearbeiterID := legeBearbeiterAn(t, pool)
	exemplarID := legeVerlorenesExemplarAn(t, ctx, NewInventurAbfragen(pool), "Wasserschaden 7", "GEF-Z1", bearbeiterID)

	buchakte := beginne(t, pool)
	defer db.Verwerfe(ctx, buchakte)
	if _, err := buchakte.Exec(ctx, `UPDATE buecher_exemplare
		SET ist_ausgesondert = false, ist_ausleihbar = false, aussonderung_grund = NULL, zustand_notiz = 'Wasserschaden'
		WHERE id = $1`, exemplarID); err != nil {
		t.Fatalf("Buchakte sperrt: %v", err)
	}

	var gefunden bool
	fertig := make(chan error, 1)
	go func() {
		tx, err := pool.Begin(ctx)
		if err != nil {
			fertig <- err
			return
		}
		defer db.Verwerfe(ctx, tx)
		gefunden, _, err = NewInventurAbfragen(tx).MarkiereVerlustAlsGefunden(ctx, exemplarID, bearbeiterID)
		if err == nil {
			err = tx.Commit(ctx)
		}
		fertig <- err
	}()
	ueberschneidung(t, pool, buchakte, fertig)
	if err := buchakte.Commit(ctx); err != nil {
		t.Fatalf("Buchakte festschreiben: %v", err)
	}
	if err := <-fertig; err != nil {
		t.Fatalf("MarkiereVerlustAlsGefunden: %v", err)
	}
	if gefunden {
		t.Error("gefunden = true, erwartet false: Das Exemplar war beim Fund kein offener Verlust mehr")
	}

	var ausleihbar bool
	var notiz string
	if err := pool.QueryRow(ctx, `SELECT ist_ausleihbar, coalesce(zustand_notiz, '') FROM buecher_exemplare WHERE id = $1`,
		exemplarID).Scan(&ausleihbar, &notiz); err != nil {
		t.Fatalf("Exemplar lesen: %v", err)
	}
	if ausleihbar || notiz != "Wasserschaden" {
		t.Errorf("Exemplar nach dem Fund: ausleihbar %v, Notiz %q; erwartet gesperrt mit „Wasserschaden“", ausleihbar, notiz)
	}
}
