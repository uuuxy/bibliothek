package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"bibliothek/internal/db"
)

// Wer im Papierkorb liegt, hat nichts offen: Das Löschen lehnt ab, solange eine Forderung offen ist,
// und kein Wächter zählt die Leser dort. Eine Schadensmeldung aus einer Akte, die noch offen stand,
// legt deshalb keine Forderung an ihn an, auch nicht, wenn sie mit dem Löschen zusammentrifft.

// papierkorbFall ist ein Schüler mit einer zurückgegebenen Ausleihe; beschädigt melden lässt sie sich
// nach der Rückgabe.
type papierkorbFall struct {
	exemplar, schueler, bearbeiter, ausleihe string
}

func legePapierkorbFallAn(t *testing.T, kuerzel string) (papierkorbFall, func() int) {
	t.Helper()
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	f := papierkorbFall{
		exemplar:   legeSignaturMitExemplarenAn(t, pool, "Papierkorb"+kuerzel, 1)[0],
		schueler:   legeSchuelerAn(t, pool, "PK-"+kuerzel, "Cora", "7a"),
		bearbeiter: legeBearbeiterAn(t, pool),
	}
	f.ausleihe = legeAusleiheAn(t, pool, f.exemplar, f.schueler, f.bearbeiter)
	if _, err := pool.Exec(context.Background(), `UPDATE ausleihen SET rueckgabe_am = now() WHERE id = $1`, f.ausleihe); err != nil {
		t.Fatalf("Rückgabe vorbereiten: %v", err)
	}
	forderungen := func() int {
		var n int
		if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM schadensfaelle WHERE schueler_id = $1`, f.schueler).Scan(&n); err != nil {
			t.Fatalf("Forderungen zählen: %v", err)
		}
		return n
	}
	return f, forderungen
}

func TestSchadenMelden_SchuldnerImPapierkorb(t *testing.T) {
	f, forderungen := legePapierkorbFallAn(t, "A")
	pool := pgTestPool(t)
	ctx := context.Background()
	if err := NewLeserAbfragen(pool).LegeLeserInPapierkorb(ctx, f.schueler, f.bearbeiter, "Probe", nil); err != nil {
		t.Fatalf("LegeLeserInPapierkorb: %v", err)
	}

	if _, _, err := NewSchadensAbfragen(pool).Melde(ctx, f.ausleihe, f.bearbeiter, "Wasserschaden", SchadensArtBeschaedigt, 500); !errors.Is(err, ErrSchuldnerImPapierkorb) {
		t.Errorf("Melde = %v, erwartet ErrSchuldnerImPapierkorb", err)
	}
	if n := forderungen(); n != 0 {
		t.Errorf("%d Forderungen an den Leser im Papierkorb, erwartet keine", n)
	}
}

// Das Löschen hält die Zeile des Lesers, als die Meldung kommt. Sie wartet und sieht ihn danach im
// Papierkorb; ohne Sperre läse sie den Stand vor dem Löschen und legte die Forderung an.
func TestSchadenMelden_WartetAufDasLoeschen(t *testing.T) {
	f, forderungen := legePapierkorbFallAn(t, "B")
	pool := pgTestPool(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	defer db.Verwerfe(ctx, tx)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM leser WHERE id = $1 FOR UPDATE`, f.schueler); err != nil {
		t.Fatalf("Zeile sperren wie das Löschen: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE leser SET deleted_at = now(), ist_gesperrt = true, block_reason = 'Probe' WHERE id = $1`, f.schueler); err != nil {
		t.Fatalf("in den Papierkorb legen: %v", err)
	}

	ergebnis := make(chan error, 1)
	go func() {
		_, _, err := NewSchadensAbfragen(pool).Melde(ctx, f.ausleihe, f.bearbeiter, "Wasserschaden", SchadensArtBeschaedigt, 500)
		ergebnis <- err
	}()
	select {
	case err := <-ergebnis:
		t.Fatalf("Melde kam zurück (%v), während das Löschen die Zeile hielt; erwartet: warten", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	if err := <-ergebnis; !errors.Is(err, ErrSchuldnerImPapierkorb) {
		t.Errorf("Melde = %v, erwartet ErrSchuldnerImPapierkorb", err)
	}
	if n := forderungen(); n != 0 {
		t.Errorf("%d Forderungen an den Leser im Papierkorb, erwartet keine", n)
	}
}
