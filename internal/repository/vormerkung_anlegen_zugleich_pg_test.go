package repository

import (
	"context"
	"errors"
	"testing"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Vormerken an einem Platz, während ein anderer dasselbe Buch, denselben Schüler oder denselben
// Titel gerade ändert.

// merkeVorWaehrend lässt andere offen, ruft LegeAn und schreibt andere erst fest, wenn LegeAn
// wartet. Es liefert, was LegeAn nach dessen Stand sagt.
func merkeVorWaehrend(t *testing.T, pool *pgxpool.Pool, andere pgx.Tx, titelID, schuelerID string) error {
	t.Helper()
	ctx := context.Background()
	fertig := make(chan error, 1)
	go func() {
		_, err := NewVormerkungsAbfragen(pool).LegeAn(ctx, titelID, "", schuelerID)
		fertig <- err
	}()
	ueberschneidung(t, pool, andere, fertig)
	if err := andere.Commit(ctx); err != nil {
		t.Fatalf("anderen Platz festschreiben: %v", err)
	}
	return <-fertig
}

// Kommt das letzte Exemplar im selben Augenblick zurück, sieht die Rückgabe die neue Vormerkung nicht,
// und das Buch geht ins Regal. Verloren ist sie nicht: Es steht danach auf der Liste zum Zurücklegen.
func TestVormerkungLegeAn_WaehrendDerRueckgabe(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	exemplar := legeSignaturMitExemplarenAn(t, pool, "Zugleich", 1)[0]
	titel := titelIDVonExemplar(t, pool, exemplar)
	wartender := legeSchuelerAn(t, pool, "VZ-1", "Mia", "7a")
	bearbeiter := legeBearbeiterAn(t, pool)
	ausleihe := legeAusleiheAn(t, pool, exemplar, legeSchuelerAn(t, pool, "VZ-2", "Ben", "7a"), bearbeiter)

	theke := beginne(t, pool)
	defer db.Verwerfe(ctx, theke)
	if err := NewAusleihAbfragen(pool).BucheRueckgabe(ctx, theke, ausleihe, bearbeiter, false); err != nil {
		t.Fatalf("Rückgabe buchen: %v", err)
	}
	if _, err := SperreExemplarzeile(ctx, theke, exemplar); err != nil {
		t.Fatalf("Exemplar sperren: %v", err)
	}

	if _, wartet, err := SperreNaechsteWartendeVormerkung(ctx, theke, titel, nil); err != nil || wartet {
		t.Fatalf("vor der Vormerkung wartet jemand: %v, %v", wartet, err)
	}
	abfragen := NewVormerkungsAbfragen(pool)
	id, err := abfragen.LegeAn(ctx, titel, "", wartender)
	if err != nil {
		t.Fatalf("LegeAn: %v", err)
	}
	if err := theke.Commit(ctx); err != nil {
		t.Fatalf("Rückgabe festschreiben: %v", err)
	}

	liste, err := abfragen.LadeImRegal(ctx, bearbeiter)
	if err != nil {
		t.Fatalf("LadeImRegal: %v", err)
	}
	if len(liste) != 1 || liste[0].ID != id {
		t.Errorf("LadeImRegal = %+v, erwartet die Vormerkung %s", liste, id)
	}
}

// Macht der LUSD-Import den Schüler im selben Augenblick zum Ehemaligen, hat er die Vormerkungen
// schon gelöscht; eine neue bliebe stehen, und die Warteschlange bediente sie nie.
func TestVormerkungLegeAn_WartetAufDenAbgang(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	exemplar := legeSignaturMitExemplarenAn(t, pool, "Zugleich", 1)[0]
	titel := titelIDVonExemplar(t, pool, exemplar)
	schueler := legeSchuelerAn(t, pool, "VZ-3", "Mia", "7a")

	abgleich := beginne(t, pool)
	defer db.Verwerfe(ctx, abgleich)
	if err := SperreAbgaenger(ctx, abgleich, schueler, "Schule verlassen"); err != nil {
		t.Fatalf("zum Ehemaligen machen: %v", err)
	}

	if err := merkeVorWaehrend(t, pool, abgleich, titel, schueler); !errors.Is(err, ErrVormerkungNurFuerAktive) {
		t.Errorf("LegeAn = %v, erwartet ErrVormerkungNurFuerAktive", err)
	}
}

// Wird der Titel im selben Augenblick gelöscht, sagt LegeAn, dass es ihn nicht mehr gibt; ebenso
// bei einer Kennung, die es nie gab.
func TestVormerkungLegeAn_OhneTitel(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	exemplar := legeSignaturMitExemplarenAn(t, pool, "Zugleich", 1)[0]
	titel := titelIDVonExemplar(t, pool, exemplar)
	schueler := legeSchuelerAn(t, pool, "VZ-4", "Mia", "7a")

	loeschen := beginne(t, pool)
	defer db.Verwerfe(ctx, loeschen)
	for _, sql := range []string{"DELETE FROM buecher_exemplare WHERE titel_id = $1", "DELETE FROM buecher_titel WHERE id = $1"} {
		if _, err := loeschen.Exec(ctx, sql, titel); err != nil {
			t.Fatalf("Titel löschen: %v", err)
		}
	}
	if err := merkeVorWaehrend(t, pool, loeschen, titel, schueler); !errors.Is(err, ErrTitelNichtGefunden) {
		t.Errorf("LegeAn zum Titel, der eben fällt = %v, erwartet ErrTitelNichtGefunden", err)
	}

	for _, wer := range []string{schueler, ""} {
		if _, err := NewVormerkungsAbfragen(pool).LegeAn(ctx, titel, "", wer); !errors.Is(err, ErrTitelNichtGefunden) {
			t.Errorf("LegeAn zum gelöschten Titel für %q = %v, erwartet ErrTitelNichtGefunden", wer, err)
		}
	}
}
