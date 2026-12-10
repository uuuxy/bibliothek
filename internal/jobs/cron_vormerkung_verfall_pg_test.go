package jobs

import (
	"context"
	"os"
	"testing"
	"time"

	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Der Start lässt abgelaufene Abholfristen verfallen. Lief der Server zur vollen Stunde nach
// einem Fristende nicht, gäbe sonst erst der nächste stündliche Lauf das Buch frei. Die offenen
// Seiten erfahren es einmal, ohne Leser: Die Akte des Säumigen und die des Nachrückers ändern sich.
func TestZeitplan_StartLaesstAbgelaufeneVormerkungVerfallen(t *testing.T) {
	adminDSN := os.Getenv(datenbankVariable)
	if adminDSN == "" {
		t.Skipf("%s nicht gesetzt — Test übersprungen", datenbankVariable)
	}

	_, dsn := legeProbeDatenbankAn(t, adminDSN, "verfall_start")
	befuelleQuelle(t, dsn)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("Pool: %v", err)
	}
	t.Cleanup(pool.Close)

	tag, err := pool.Exec(ctx, `
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
		SELECT e.titel_id, s.id, 'abholbereit', e.id, now() - interval '1 minute'
		FROM buecher_exemplare e CROSS JOIN schueler s`)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("Seed: %v (%d Vormerkungen, erwartet 1)", err, tag.RowsAffected())
	}

	z := NewZeitplan(pool, repository.NewProtokollAbfragen(pool))
	gemeldet := make(chan string, 4)
	z.PlaneVormerkungsVerfall(ctx, func(leserID string) { gemeldet <- leserID })
	t.Cleanup(z.Stoppe)

	frist := time.Now().Add(10 * time.Second)
	for {
		var offen int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM vormerkungen`).Scan(&offen); err != nil {
			t.Fatalf("Vormerkungen zählen: %v", err)
		}
		if offen == 0 {
			break
		}
		if time.Now().After(frist) {
			t.Fatal("die abgelaufene Vormerkung steht zehn Sekunden nach dem Start noch da")
		}
		time.Sleep(50 * time.Millisecond)
	}
	select {
	case leser := <-gemeldet:
		if leser != "" {
			t.Errorf("die Meldung nennt %q, erwartet keinen Leser", leser)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("der Verfall kam nicht als Meldung bei den offenen Seiten an")
	}
}
