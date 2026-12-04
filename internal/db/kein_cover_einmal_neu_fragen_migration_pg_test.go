package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
)

// Migration 195 stellt jeden Titel mit dem Vermerk „kein Cover“ und ohne Adresse zurück, und der
// Abgleich wählt ihn wieder. Ein Titel mit Adresse, ein gescheiterter und einer mit Cover bleiben, wie
// sie sind. Ein zweiter Lauf ändert nichts.
func TestMigration195_KeinCoverEinmalNeuFragen(t *testing.T) {
	ctx := context.Background()
	tx, err := pgtest.Pool(t).Begin(ctx)
	if err != nil {
		t.Fatalf("Transaktion öffnen: %v", err)
	}
	t.Cleanup(func() {
		if err := tx.Rollback(context.Background()); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	})

	zeilen := []struct {
		isbn, status, adresse, soll string
		gewaehlt                    bool
	}{
		{"9798000019504", "NOT_FOUND", "", "PENDING", true},
		{"9798000019511", "NOT_FOUND", "https://portal.dnb.de/opac/mvb/cover?isbn=9798000019511", "NOT_FOUND", true},
		{"9798000019528", "NOT_FOUND", "/uploads/cover_m195.webp", "NOT_FOUND", false},
		{"9798000019535", "FAILED", "", "FAILED", true},
		{"9798000019542", "FOUND", "/uploads/cover_m195_2.webp", "FOUND", false},
	}
	ids := make([]string, len(zeilen))
	for i, z := range zeilen {
		if err := tx.QueryRow(ctx, `
			INSERT INTO buecher_titel (titel, isbn, cover_status, cover_url)
			VALUES ('M195', $1, $2, NULLIF($3, '')) RETURNING id`,
			z.isbn, z.status, z.adresse).Scan(&ids[i]); err != nil {
			t.Fatalf("%s anlegen: %v", z.isbn, err)
		}
	}

	// Die Datenbank der Tests kann weitere Titel mit dem Vermerk tragen; der erste Lauf trifft alle.
	var vermerkt int64
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM buecher_titel
		WHERE cover_status = 'NOT_FOUND' AND COALESCE(cover_url, '') = ''`).Scan(&vermerkt); err != nil {
		t.Fatalf("zählen: %v", err)
	}
	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "195_kein_cover_einmal_neu_fragen.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	for lauf, soll := range []int64{vermerkt, 0} {
		tag, err := tx.Exec(ctx, string(sql))
		if err != nil {
			t.Fatalf("Lauf %d: %v", lauf+1, err)
		}
		if tag.RowsAffected() != soll {
			t.Errorf("Lauf %d: %d Zeilen geändert, erwartet %d", lauf+1, tag.RowsAffected(), soll)
		}
	}

	for i, z := range zeilen {
		var status string
		var gewaehlt bool
		if err := tx.QueryRow(ctx, `SELECT cover_status, EXISTS (SELECT 1 FROM (`+repository.CoverAbgleichAuswahl+`) a WHERE a.id = t.id)
			FROM buecher_titel t WHERE t.id = $1`, ids[i]).Scan(&status, &gewaehlt); err != nil {
			t.Fatalf("%s lesen: %v", z.isbn, err)
		}
		if status != z.soll || gewaehlt != z.gewaehlt {
			t.Errorf("%s: Status %q, vom Abgleich gewählt %v; erwartet %q, %v", z.isbn, status, gewaehlt, z.soll, z.gewaehlt)
		}
	}
}
