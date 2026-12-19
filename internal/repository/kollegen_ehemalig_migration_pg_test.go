package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"bibliothek/internal/pgtest"
)

// Migration 216 lässt einen Kollegen ehemalig sein und hält LUSD-ID und Anonymisierung weiter beim
// Schüler. Geprüft wird die echte Migrationsdatei, zweimal hintereinander, am Stand davor und in
// einer Transaktion, die am Ende zurückgerollt wird. Wer schon ehemalig ist, bleibt es, und kein
// Konto wechselt seinen Zustand.
func TestKollegenAlsEhemalige_Migration216(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tx := beginne(t, pool)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()
	if _, err := tx.Exec(ctx, `
		ALTER TABLE leser DROP CONSTRAINT chk_leser_lusd_anonymisierung_nur_schueler;
		ALTER TABLE leser ADD CONSTRAINT chk_leser_nur_schueler_werden_abgaenger
			CHECK (art = 'schueler' OR (ist_abgaenger = false AND anonymized_at IS NULL AND lusd_id IS NULL));
		ALTER TABLE benutzer DROP COLUMN mit_abgang_deaktiviert CASCADE`); err != nil {
		t.Fatalf("Stand vor der Migration herstellen: %v", err)
	}

	lege := func(sql string) string {
		t.Helper()
		var id string
		if err := tx.QueryRow(ctx, sql).Scan(&id); err != nil {
			t.Fatalf("Zeile anlegen: %v", err)
		}
		return id
	}
	liv := lege(`INSERT INTO leser (barcode_id, vorname, nachname, art)
		VALUES ('M216-LIV', 'Lars', 'Liv', 'liv') RETURNING id::text`)
	schueler := lege(`INSERT INTO leser (barcode_id, vorname, nachname, art, klasse, abgaenger_jahr, ist_abgaenger, lusd_id)
		VALUES ('M216-SCH', 'Sina', 'Schueler', 'schueler', '10A', 2026, true, 'M216-4711') RETURNING id::text`)
	zu := lege(`INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Zoe', 'Zu', 'm216-zu@schule.invalid', 'kollegium', false) RETURNING id::text`)
	offen := lege(`INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Ole', 'Offen', 'm216-offen@schule.invalid', 'kollegium', true) RETURNING id::text`)

	// Die Anlage der Konten hat Trigger vorgemerkt; mit ihnen im Rücken ließe sich die Tabelle nicht
	// ändern. Die Migration läuft in ihrer eigenen Transaktion und hat keine.
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS ALL IMMEDIATE`); err != nil {
		t.Fatalf("vorgemerkte Trigger ausführen: %v", err)
	}

	const markiereLiv = `UPDATE leser SET ist_abgaenger = true WHERE id = $1`
	versuche := func(sql string, args ...any) error {
		t.Helper()
		punkt, err := tx.Begin(ctx)
		if err != nil {
			t.Fatalf("Zwischenpunkt setzen: %v", err)
		}
		_, fehler := punkt.Exec(ctx, sql, args...)
		if err := punkt.Rollback(ctx); err != nil {
			t.Fatalf("zum Zwischenpunkt zurück: %v", err)
		}
		return fehler
	}
	// Die Gegenprobe: Ohne die Migration ginge das Markieren nicht.
	if err := versuche(markiereLiv, liv); err == nil {
		t.Fatal("eine LiV ließ sich schon vor der Migration markieren, die Probe misst nichts")
	}

	migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", "216_kollegen_als_ehemalige.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	for lauf := 1; lauf <= 2; lauf++ {
		if _, err := tx.Exec(ctx, string(migration)); err != nil {
			t.Fatalf("Lauf %d: Migration scheitert: %v", lauf, err)
		}
	}

	if err := versuche(markiereLiv, liv); err != nil {
		t.Errorf("nach der Migration lässt sich eine LiV nicht markieren: %v", err)
	}
	var ehemalig bool
	if err := tx.QueryRow(ctx, `SELECT ist_abgaenger FROM leser WHERE id = $1`, schueler).Scan(&ehemalig); err != nil || !ehemalig {
		t.Errorf("der ehemalige Schüler steht nach der Migration als ehemalig=%v (%v), erwartet true", ehemalig, err)
	}
	for id, soll := range map[string]bool{zu: false, offen: true} {
		var aktiv, mitAbgang bool
		if err := tx.QueryRow(ctx, `SELECT aktiv, mit_abgang_deaktiviert FROM benutzer WHERE id = $1`, id).Scan(&aktiv, &mitAbgang); err != nil {
			t.Fatalf("Konto lesen: %v", err)
		}
		if aktiv != soll || mitAbgang {
			t.Errorf("Konto %s nach der Migration: aktiv=%v mit_abgang_deaktiviert=%v, erwartet %v und false", id, aktiv, mitAbgang, soll)
		}
	}

	// Danach hält die Datenbank beide Regeln selbst, auch gegen ein Reparaturskript.
	for _, fall := range []struct{ bedingung, sql, id string }{
		{"chk_leser_lusd_anonymisierung_nur_schueler", `UPDATE leser SET anonymized_at = now() WHERE id = $1`, liv},
		{"chk_leser_lusd_anonymisierung_nur_schueler", `UPDATE leser SET lusd_id = 'M216-1' WHERE id = $1`, liv},
		{"benutzer_mit_abgang_deaktiviert_ist_inaktiv", `UPDATE benutzer SET mit_abgang_deaktiviert = true WHERE id = $1`, offen},
	} {
		var pgFehler *pgconn.PgError
		if err := versuche(fall.sql, fall.id); !errors.As(err, &pgFehler) || pgFehler.ConstraintName != fall.bedingung {
			t.Errorf("%s: %v, erwartet die Ablehnung durch %s", fall.sql, err, fall.bedingung)
		}
	}
}
