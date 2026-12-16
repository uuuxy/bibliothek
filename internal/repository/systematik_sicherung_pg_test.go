package repository_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
)

// Ein besetztes Kürzel darf die Transaktion eines Imports nicht abbrechen: Die Importe
// registrieren ihre Fächer in der eigenen Transaktion, und ein Fehler der Datenbank ließe dort
// keinen zweiten Versuch mit Endung mehr zu (25P02). Die Übernahme aus der bisherigen Bibliothekssoftware verlöre jeden Titel
// des Fachs.
func TestStelleFaecherSicher_KuerzelBesetztInDerTransaktion(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	const vorhanden, neu = "Kollisionsprobe vorhanden", "Kollisions probe"

	var ids []string
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(),
			`DELETE FROM systematik_kategorien WHERE id = ANY($1::uuid[])`, ids); err != nil {
			t.Errorf("Aufräumen: %v", err)
		}
	})
	var id string
	// Das Kürzel ist genau der Kandidat des neuen Fachs: dessen Bezeichnung ohne Leerzeichen.
	if err := pool.QueryRow(ctx, `INSERT INTO systematik_kategorien (kuerzel, bezeichnung)
		VALUES ('Kollisionsprobe', $1) RETURNING id`, vorhanden).Scan(&id); err != nil {
		t.Fatalf("vorhandenes Fach anlegen: %v", err)
	}
	ids = append(ids, id)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(ctx, tx)

	got, err := repository.StelleFaecherSicher(ctx, tx, []string{neu})
	if err != nil {
		t.Fatalf("repository.StelleFaecherSicher(tx, %q) = Fehler %v, erwartet das angelegte Fach", neu, err)
	}
	if got[neu] != neu {
		t.Errorf("repository.StelleFaecherSicher(tx, %q)[%q] = %q, erwartet %q", neu, neu, got[neu], neu)
	}
	// Die Transaktion bleibt brauchbar: Der Import schreibt danach weiter und schließt ab.
	var kuerzel string
	if err := tx.QueryRow(ctx, `SELECT id, kuerzel FROM systematik_kategorien WHERE bezeichnung = $1`, neu).
		Scan(&id, &kuerzel); err != nil {
		t.Fatalf("neues Fach in der Transaktion lesen: %v", err)
	}
	ids = append(ids, id)
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("Commit nach dem Anlegen: %v", err)
	}
	if !strings.HasPrefix(kuerzel, "Kollisionsprobe~") {
		t.Errorf("Kürzel des neuen Fachs = %q, erwartet „Kollisionsprobe~“ mit Endung", kuerzel)
	}
}

// Ein umbenanntes Fach behält sein Kürzel. Legt jemand den alten Namen danach wieder an, braucht das
// neue Fach jedes Mal ein eigenes: Sonst hieße es „gibt es schon“, und jeder Titel und jede Liste mit
// diesem Fach scheiterte.
func TestLegeSachgruppeAn_NachMehrmaligemUmbenennen(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM systematik_kategorien WHERE bezeichnung LIKE 'Kuerzelprobe%'`)
	})
	for i := range 4 {
		id, err := repository.LegeSachgruppeAn(ctx, pool, "Kuerzelprobe")
		if err != nil {
			t.Fatalf("Anlegen nach %d-mal Umbenennen: %v", i, err)
		}
		if err := repository.BenenneSachgruppeUm(ctx, pool, id, fmt.Sprintf("Kuerzelprobe %d", i)); err != nil {
			t.Fatal(err)
		}
	}
}

// Ein anderer Platz kann das Fach löschen, während hier sein neuer Name ankommt. Das ist kein Erfolg:
// Wer umbenennt, erfährt, dass es das Fach nicht mehr gibt.
func TestBenenneSachgruppeUm_UnbekannteKennung(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	id, err := repository.LegeSachgruppeAn(ctx, pool, "Umbenennprobe")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM systematik_kategorien WHERE bezeichnung LIKE 'Umbenennprobe%'`)
	})
	if err := repository.BenenneSachgruppeUm(ctx, pool, id, "Umbenennprobe neu"); err != nil {
		t.Errorf("vorhandenes Fach: %v", err)
	}
	if err := repository.LoescheSachgruppe(ctx, pool, id); err != nil {
		t.Fatal(err)
	}
	if err := repository.BenenneSachgruppeUm(ctx, pool, id, "Umbenennprobe wieder"); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("gelöschtes Fach: %v, erwartet pgx.ErrNoRows", err)
	}
	if _, err := repository.LegeSachgruppeAn(ctx, pool, "Umbenennprobe"); err != nil {
		t.Errorf("noch einmal anlegen: %v", err)
	}
	if _, err := repository.LegeSachgruppeAn(ctx, pool, "umbenennprobe"); !errors.Is(err, repository.ErrSachgruppeVorhanden) {
		t.Errorf("dasselbe Fach, klein geschrieben: %v, erwartet ErrSachgruppeVorhanden", err)
	}
}
