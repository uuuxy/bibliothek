package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bibliothek/internal/pgtest"
)

// Migration 199 nimmt den Mitarbeitern einer bestehenden Anlage „Mein Portal“ (create_reservations)
// und fasst sonst nichts an: nicht das Portal des Kollegiums und der Leitung, nicht die übrigen
// Rechte der Mitarbeiter.
func TestMigration199_MitarbeiterOhnePortal(t *testing.T) {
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

	// Der Stand vor dem Update: Die alte Vorgabe gab jeder dieser Zeilen true.
	vorher := [][2]string{
		{"MITARBEITER", "create_reservations"}, {"MITARBEITER", "view_books"},
		{"KOLLEGIUM", "create_reservations"}, {"LEITUNG", "create_reservations"},
	}
	for _, z := range vorher {
		if _, err := tx.Exec(ctx, `INSERT INTO role_permissions (role, permission, allowed) VALUES ($1, $2, true)
			ON CONFLICT (role, permission) DO UPDATE SET allowed = true`, z[0], z[1]); err != nil {
			t.Fatalf("%s/%s setzen: %v", z[0], z[1], err)
		}
	}

	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", "199_mitarbeiter_ohne_portal.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	if _, err := tx.Exec(ctx, string(sql)); err != nil {
		t.Fatalf("Migration: %v", err)
	}

	for _, z := range vorher {
		var erlaubt bool
		if err := tx.QueryRow(ctx, `SELECT allowed FROM role_permissions WHERE role = $1 AND permission = $2`,
			z[0], z[1]).Scan(&erlaubt); err != nil {
			t.Fatalf("%s/%s lesen: %v", z[0], z[1], err)
		}
		soll := z[0] != "MITARBEITER" || z[1] != "create_reservations"
		if erlaubt != soll {
			t.Errorf("nach der Migration: %s/%s = %v, erwartet %v", z[0], z[1], erlaubt, soll)
		}
	}
}
