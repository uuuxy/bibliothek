package repository

import (
	"context"
	"errors"
	"testing"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// Eine Zahlung ist gebucht, aber noch nicht abgeschlossen, als das Sekretariat den Brief an die
// Schulaufsicht übergibt. Die Übergabe wartet auf die Zahlung und lässt den bezahlten Brief
// danach liegen. Ohne Sperre sah sie die Forderung noch offen, und der bezahlte Brief ging zur
// Vollstreckung.
func TestUebergebe_WartetAufLaufendeZahlung(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	f := legeBriefFallAn(t, pool)

	// Die Schritte von VerbucheZahlung: die Forderung sperren, dann bezahlt setzen.
	zahlung := beginne(t, pool)
	defer db.Verwerfe(ctx, zahlung)
	for _, sql := range []string{
		`SELECT 1 FROM schadensfaelle WHERE id = $1 FOR UPDATE`,
		`UPDATE schadensfaelle SET ist_bezahlt = true WHERE id = $1`,
	} {
		if _, err := zahlung.Exec(ctx, sql, f.forderung); err != nil {
			t.Fatalf("Zahlung: %v", err)
		}
	}

	fertig := make(chan error, 1)
	go func() {
		_, err := NewBescheidAbfragen(pool).Uebergebe(ctx, f.bescheid)
		fertig <- err
	}()
	ueberschneidung(t, pool, zahlung, fertig)
	if err := zahlung.Commit(ctx); err != nil {
		t.Fatalf("Zahlung abschließen: %v", err)
	}
	if err := <-fertig; !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("Übergabe des bezahlten Briefs: Fehler %v, erwartet pgx.ErrNoRows", err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM schadensersatz_bescheide WHERE id = $1`,
		f.bescheid).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "offen" {
		t.Errorf("Spalte status = %q, erwartet „offen“: Der bezahlte Brief ging zur Schulaufsicht", status)
	}
}

// Das verlorene Buch kommt an der Theke zurück, während das Sekretariat den Brief übergibt. Die
// Rückkehr wartet auf die Übergabe und behandelt den Brief danach als übergeben: Die Forderung
// bleibt offen, der Brief bekommt den Merker, und die Theke nennt die Aufsicht. Las sie den Brief
// mit der Sperre, sah sie ihn noch offen und stornierte die Forderung, ohne dass die
// Schulaufsicht je davon erfuhr.
func TestRueckkehr_LiestDenBriefNachDerUebergabe(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	f := legeBriefFallAn(t, pool)
	bearbeiter := legeBearbeiterAn(t, pool)

	// Die Schritte von Uebergebe: die offenen Forderungen sperren, dann den Brief ändern.
	uebergabe := beginne(t, pool)
	defer db.Verwerfe(ctx, uebergabe)
	if _, err := uebergabe.Exec(ctx, `
		SELECT 1 FROM schadensfaelle WHERE bescheid_id = $1 AND ist_bezahlt = false FOR UPDATE`,
		f.bescheid); err != nil {
		t.Fatalf("Übergabe sperren: %v", err)
	}
	if _, err := uebergabe.Exec(ctx, `
		UPDATE schadensersatz_bescheide SET status = 'uebergeben', uebergeben_am = NOW() WHERE id = $1`,
		f.bescheid); err != nil {
		t.Fatalf("Übergabe buchen: %v", err)
	}

	var befund RueckkehrBefund
	fertig := make(chan error, 1)
	go func() {
		tx, err := pool.Begin(ctx)
		if err != nil {
			fertig <- err
			return
		}
		defer db.Verwerfe(ctx, tx)
		if befund, err = HoleExemplarZurueck(ctx, tx, f.exemplar, bearbeiter, nil); err == nil {
			err = tx.Commit(ctx)
		}
		fertig <- err
	}()
	ueberschneidung(t, pool, uebergabe, fertig)
	if err := uebergabe.Commit(ctx); err != nil {
		t.Fatalf("Übergabe abschließen: %v", err)
	}
	if err := <-fertig; err != nil {
		t.Fatalf("Rückkehr: %v", err)
	}

	if befund.StornierteForderungen != 0 || len(befund.AufsichtInformieren) != 1 {
		t.Errorf("Befund %+v: erwartet keine Stornierung und einen Hinweis an die Aufsicht", befund)
	}
	var bezahlt, merker bool
	if err := pool.QueryRow(ctx, `
		SELECT f.ist_bezahlt, b.rueckgabe_nach_uebergabe
		FROM schadensfaelle f JOIN schadensersatz_bescheide b ON b.id = f.bescheid_id
		WHERE f.id = $1`, f.forderung).Scan(&bezahlt, &merker); err != nil {
		t.Fatal(err)
	}
	if bezahlt || !merker {
		t.Errorf("Forderung erledigt = %v, Merker = %v: erwartet offen und gemerkt", bezahlt, merker)
	}
}
