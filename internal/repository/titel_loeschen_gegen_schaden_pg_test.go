package repository

import (
	"context"
	"testing"

	"bibliothek/internal/db"
)

// Meldet ein Platz einen Schaden, während ein anderer den Titel löscht, wartet das Löschen und
// nimmt die neue Forderung mit. Ohne die Sperre vorher suchte es die Forderungen, bevor die Meldung
// festgeschrieben ist, und scheiterte danach am Exemplar, an dem sie hängt.
func TestLoescheTitel_NimmtDieEbenGemeldeteForderungMit(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	f := stempelAufbau(t, pool)
	titelID := titelIDVonExemplar(t, pool, f.exemplarID)

	ausleihe := legeAusleiheAn(t, pool, f.exemplarID, f.schuelerID, f.bearbeiterID)
	theke := beginne(t, pool)
	defer db.Verwerfe(ctx, theke)
	forderung, _, err := meldeSchaden(ctx, theke, schadensMeldung{
		ausleiheID: ausleihe, bearbeiterID: f.bearbeiterID, beschreibung: "Wasserschaden",
		art: SchadensArtBeschaedigt, betrag: 500, weg: AussonderungsWegSchaden,
	})
	if err != nil || forderung == "" {
		t.Fatalf("meldeSchaden: Forderung %q, Fehler %v", forderung, err)
	}

	fertig := make(chan error, 1)
	go func() {
		_, err := NewTitelAbfragen(pool).LoescheTitel(ctx, TitelLoeschauftrag{
			TitelIDs: []string{titelID}, Verliehene: []string{f.exemplarID}, Grund: "AUSSORTIERT", BearbeiterID: f.bearbeiterID,
		})
		fertig <- err
	}()
	ueberschneidung(t, pool, theke, fertig)
	if err := theke.Commit(ctx); err != nil {
		t.Fatalf("Schadensmeldung festschreiben: %v", err)
	}

	if err := <-fertig; err != nil {
		t.Fatalf("LoescheTitel: %v", err)
	}
	var uebrig int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM schadensfaelle WHERE id = $1)
		+ (SELECT count(*) FROM buecher_titel WHERE id = $2)`, forderung, titelID).Scan(&uebrig); err != nil {
		t.Fatalf("Endzustand lesen: %v", err)
	}
	if uebrig != 0 {
		t.Errorf("%d Zeilen von Forderung und Titel sind geblieben, erwartet 0", uebrig)
	}
}
