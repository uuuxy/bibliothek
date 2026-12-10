package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Rückfrage beim Abschluss bietet das Verwerfen an, wenn kein Buch gescannt ist. Der Server
// verwirft dann nur einen Lauf ohne Scan; der Scan eines zweiten Geräts hält den Lauf offen.
func TestVerwerfeLeerenLauf_NurOhneScan(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)

	physik, chemie := "Physik", "Chemie"
	ids := legeSignaturMitExemplarenAn(t, pool, physik, 2)
	legeSignaturMitExemplarenAn(t, pool, chemie, 2)
	gescannt := legeLaufAn(t, repo, physik)
	leer := legeLaufAn(t, repo, chemie)

	if _, err := repo.VerbucheScan(ctx, gescannt, InventurBereich{Signatur: &physik}, ids[0]); err != nil {
		t.Fatalf("scannen: %v", err)
	}
	if err := repo.VerwerfeLeerenLauf(ctx, gescannt); !errors.Is(err, ErrInventurlaufNichtLeer) {
		t.Errorf("VerwerfeLeerenLauf(mit Scan) = %v, erwartet ErrInventurlaufNichtLeer", err)
	}
	if !istOffen(t, pool, gescannt) {
		t.Error("der Lauf mit Scan ist nicht mehr offen")
	}

	if err := repo.VerwerfeLeerenLauf(ctx, leer); err != nil {
		t.Fatalf("VerwerfeLeerenLauf(ohne Scan): %v", err)
	}
	var verworfen bool
	if err := pool.QueryRow(ctx, `SELECT verworfen FROM inventur_sessions WHERE id = $1`, leer).Scan(&verworfen); err != nil {
		t.Fatal(err)
	}
	if !verworfen || istOffen(t, pool, leer) {
		t.Errorf("Lauf ohne Scan: verworfen = %v, offen = %v; erwartet verworfen und abgeschlossen", verworfen, istOffen(t, pool, leer))
	}

	if err := repo.VerwerfeLeerenLauf(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, ErrInventurlaufNichtGefunden) {
		t.Errorf("VerwerfeLeerenLauf(unbekannt) = %v, erwartet ErrInventurlaufNichtGefunden", err)
	}
}

// Ein Scan, der eben schreibt, hält den Lauf mit FOR SHARE. Das Verwerfen wartet auf ihn und sieht
// danach seine Erfassung: Der Lauf bleibt offen, der Scan zählt.
func TestVerwerfeLeerenLauf_WartetAufLaufendenScan(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)

	physik := "Physik"
	ids := legeSignaturMitExemplarenAn(t, pool, physik, 2)
	lauf := legeLaufAn(t, repo, physik)

	scan, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(context.Background(), scan)
	if _, err := NewInventurAbfragen(scan).VerbucheScan(ctx, lauf, InventurBereich{Signatur: &physik}, ids[0]); err != nil {
		t.Fatalf("scannen: %v", err)
	}

	ergebnis := make(chan error, 1)
	go func() { ergebnis <- repo.VerwerfeLeerenLauf(ctx, lauf) }()

	// Erst festschreiben, wenn das Verwerfen an der Zeile des Laufs wartet; sonst sähe es den Scan
	// ohnehin, und der Test bewiese nichts.
	frist := time.Now().Add(10 * time.Second)
	for wartend := 0; wartend == 0; {
		select {
		case err := <-ergebnis:
			t.Fatalf("das Verwerfen wartete nicht auf den Scan: %v", err)
		default:
		}
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'
			  AND query LIKE '%inventur_sessions%'`).Scan(&wartend); err != nil {
			t.Fatalf("wartendes Verwerfen suchen: %v", err)
		}
		if wartend == 0 && time.Now().After(frist) {
			t.Fatal("das Verwerfen erschien nie als wartend auf den Lauf")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := scan.Commit(ctx); err != nil {
		t.Fatalf("Scan festschreiben: %v", err)
	}

	if err := <-ergebnis; !errors.Is(err, ErrInventurlaufNichtLeer) {
		t.Errorf("VerwerfeLeerenLauf während eines Scans = %v, erwartet ErrInventurlaufNichtLeer", err)
	}
	if !istOffen(t, pool, lauf) {
		t.Error("der Lauf wurde trotz des Scans verworfen")
	}
}

func legeLaufAn(t *testing.T, repo *InventurAbfragen, signatur string) string {
	t.Helper()
	lauf, err := repo.LegeLaufAn(context.Background(), "signature", InventurBereich{Signatur: &signatur}, signatur, "")
	if err != nil {
		t.Fatalf("Lauf %s anlegen: %v", signatur, err)
	}
	return lauf.ID
}

func istOffen(t *testing.T, pool *pgxpool.Pool, laufID string) bool {
	t.Helper()
	var offen bool
	if err := pool.QueryRow(context.Background(),
		`SELECT abgeschlossen_am IS NULL FROM inventur_sessions WHERE id = $1`, laufID).Scan(&offen); err != nil {
		t.Fatalf("Lauf lesen: %v", err)
	}
	return offen
}
