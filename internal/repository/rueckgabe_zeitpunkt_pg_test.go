package repository

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/db"
)

// Zwei Theken scannen dasselbe Buch oder Gerät zugleich: Die eine beginnt ihre Transaktion zuerst,
// die andere verleiht es, bevor die erste es sperrt, und die erste nimmt es dann als fremde
// Rückgabe zurück. CURRENT_TIMESTAMP ist der Beginn der Transaktion; die Rückgabe läge vor der
// Ausleihe, check_return_date bräche die Buchung ab, und die Theke zeigte einen Serverfehler.
// TestBucheAmLeser_ZwanzigThekenEinExemplar trifft diese Reihenfolge nur zufällig, hier steht sie
// fest. Eine mitgegebene Zeit (Nachbuchen) prüft nachbuchen_abweisungen_pg_test.go.
func TestBucheRueckgabe_TransaktionBeganVorDerAusleihe(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	exemplar := legeSignaturMitExemplarenAn(t, pool, "Rückgabezeit", 1)[0]
	schueler := legeSchuelerAn(t, pool, "RZ-1", "Rita", "7a")
	bearbeiter := legeBearbeiterAn(t, pool)
	geraet, lehrkraft, konto := geraeteAufbau(t, pool, "rueckzeit")
	t.Cleanup(func() {
		for _, schritt := range []struct{ sql, id string }{
			{`DELETE FROM ausleihen WHERE geraet_id = $1`, geraet},
			{`DELETE FROM geraete WHERE id = $1`, geraet},
			{`DELETE FROM leser WHERE id = $1`, lehrkraft},
			{`DELETE FROM benutzer WHERE id = $1`, konto},
		} {
			if _, err := pool.Exec(ctx, schritt.sql, schritt.id); err != nil {
				t.Errorf("aufräumen (%s): %v", schritt.sql, err)
			}
		}
	})
	frist := time.Now().AddDate(0, 0, 14)
	repo := NewAusleihAbfragen(pool)

	fruehBuch := beginne(t, pool)
	defer db.Verwerfe(ctx, fruehBuch)
	fruehGeraet := beginne(t, pool)
	defer db.Verwerfe(ctx, fruehGeraet)
	// Die Uhr einer Transaktion steht ab BEGIN; die Ausleihen danach bekommen eine spätere Zeit.
	time.Sleep(20 * time.Millisecond)
	spaet := beginne(t, pool)
	buch, err := repo.LegeAn(ctx, spaet, exemplar, schueler, bearbeiter, frist, false)
	if err != nil || buch == nil {
		t.Fatalf("Ausleihe des Buchs: %v", err)
	}
	if err := spaet.Commit(ctx); err != nil {
		t.Fatalf("Ausleihe des Buchs festschreiben: %v", err)
	}
	geraeteAusleihe, err := LeiheGeraetAus(ctx, pool, GeraeteAusleihe{
		GeraetID: geraet, LeserID: lehrkraft, BearbeiterID: bearbeiter, RueckgabeFrist: frist,
	})
	if err != nil {
		t.Fatalf("Ausleihe des Geräts: %v", err)
	}

	if err := BucheRueckgabeZum(ctx, fruehBuch, buch.ID, bearbeiter, true, nil); err != nil {
		t.Errorf("Rückgabe des Buchs: %v", err)
	} else if err := fruehBuch.Commit(ctx); err != nil {
		t.Errorf("Rückgabe des Buchs festschreiben: %v", err)
	}
	if err := BucheGeraeteRueckgabe(ctx, fruehGeraet, geraeteAusleihe, bearbeiter, true); err != nil {
		t.Errorf("Rückgabe des Geräts: %v", err)
	} else if err := fruehGeraet.Commit(ctx); err != nil {
		t.Errorf("Rückgabe des Geräts festschreiben: %v", err)
	}
	if t.Failed() {
		return
	}
	var offen int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ausleihen WHERE id IN ($1, $2) AND rueckgabe_am IS NULL`,
		buch.ID, geraeteAusleihe).Scan(&offen); err != nil {
		t.Fatalf("offene Ausleihen zählen: %v", err)
	}
	if offen != 0 {
		t.Errorf("%d Ausleihen sind nach der Rückgabe noch offen", offen)
	}
}
