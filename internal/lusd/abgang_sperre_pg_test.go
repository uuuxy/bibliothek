package lusd

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Mia holt ihr Buch ab, während der Abgleich sie zur Abgängerin macht. Er wartet auf ihre Zeile,
// bevor er das Exemplar im Abholfach sperrt; sonst hielte die Theke Mia und wartete auf das Buch,
// der Abgleich umgekehrt, und die Datenbank bräche einen ab (40P01).
func TestBehandleAbgaenger_VerklemmtSichNichtMitDerAbholung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := t.Context()
	titel := testdaten.LegeTitelAn(t, pool, "Begehrtes Buch")
	exemplar := testdaten.LegeExemplarAn(t, pool, titel, "AS-1", true, "")
	mia := testdaten.LegeSchuelerAn(t, pool, "AS-S1", "Mia", "9a")
	if _, err := pool.Exec(ctx, `INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
		VALUES ($1, $2, 'abholbereit', $3, now() + interval '3 days')`, titel, mia, exemplar); err != nil {
		t.Fatal(err)
	}

	theke, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(context.Background(), theke)
	var pid int
	if err := theke.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.SperreLeserzeile(ctx, theke, mia); err != nil {
		t.Fatal(err)
	}

	fertig := make(chan error, 1)
	go func() {
		tx, err := pool.Begin(ctx)
		if err != nil {
			fertig <- err
			return
		}
		defer db.Verwerfe(context.Background(), tx)
		if err := behandleAbgaenger(ctx, tx, []string{mia}, 30); err != nil {
			fertig <- err
			return
		}
		fertig <- tx.Commit(ctx)
	}()
	frist := time.Now().Add(10 * time.Second)
	for wartend := 0; wartend == 0; time.Sleep(20 * time.Millisecond) {
		if err := pool.QueryRow(ctx, `SELECT count(*)::int FROM pg_stat_activity
			WHERE $1 = ANY (pg_blocking_pids(pid))`, pid).Scan(&wartend); err != nil {
			t.Fatal(err)
		}
		if wartend == 0 && time.Now().After(frist) {
			t.Fatal("der Abgleich wartet nicht auf Mias Zeile")
		}
	}

	if _, err := repository.SperreExemplarzeile(ctx, theke, exemplar); err != nil {
		t.Fatalf("die Theke bekommt das Exemplar nicht: %v", err)
	}
	if err := theke.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-fertig; err != nil {
		t.Errorf("Abgleich nach der Abholung: %v", err)
	}
}
