package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Ausleihe und Papierkorb im selben Augenblick: Die Theke hat den Leser noch gelesen und wartet dann
// auf das Löschen, das seine Zeile hält. Danach entsteht keine Ausleihe; sonst läge er mit dem Buch
// im Papierkorb.

// imPapierkorb legt den Leser in den Papierkorb, ohne festzuschreiben: erst die Sperre, dann das
// Löschen, wie LegeLeserInPapierkorb.
func imPapierkorb(t *testing.T, pool *pgxpool.Pool, leserID string) pgx.Tx {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`SELECT id FROM leser WHERE id = $1 FOR UPDATE`,
		`UPDATE leser SET deleted_at = now(), ist_gesperrt = true, block_reason = 'Probe' WHERE id = $1`,
	} {
		if _, err := tx.Exec(ctx, sql, leserID); err != nil {
			t.Fatalf("in den Papierkorb: %v", err)
		}
	}
	return tx
}

// nachDemWarten schreibt das Löschen fest, sobald die Buchung ansteht, und liefert ihren Fehler.
func nachDemWarten(t *testing.T, pool *pgxpool.Pool, loeschen pgx.Tx, fertig chan error) error {
	t.Helper()
	warteAufWartende(t, pool, loeschen, 1)
	if err := loeschen.Commit(context.Background()); err != nil {
		t.Fatalf("Löschen festschreiben: %v", err)
	}
	return <-fertig
}

func TestBucheAmLeser_EbenGeloeschterLeser(t *testing.T) {
	for _, art := range []string{"schueler", "lehrkraft"} {
		t.Run(art, func(t *testing.T) {
			w := newAussonderWelt(t)
			if art != "schueler" {
				if err := w.pool.QueryRow(t.Context(), `INSERT INTO leser (art, vorname, nachname)
					VALUES ($1, 'Probe', 'Kollegium') RETURNING id`, art).Scan(&w.schueler); err != nil {
					t.Fatal(err)
				}
			}
			loeschen := imPapierkorb(t, w.pool, w.schueler)
			defer db.Verwerfe(context.Background(), loeschen)

			if err := nachDemWarten(t, w.pool, loeschen, w.scanne(t)); !errors.Is(err, ErrNichtGefunden) {
				t.Errorf("BucheAmLeser = %v, erwartet ErrNichtGefunden", err)
			}
			if _, offen := w.endzustand(t); offen != 0 {
				t.Errorf("%d offene Ausleihen an einen Leser im Papierkorb", offen)
			}
		})
	}
}

func TestGeraetAusleihe_EbenGeloeschterLeser(t *testing.T) {
	g := newGeraeteTheke(t)
	nummer := g.geraet(t, "papierkorb")
	leser := g.schueler(t, "Papierkorb")
	loeschen := imPapierkorb(t, g.pool, leser)
	defer db.Verwerfe(context.Background(), loeschen)

	fertig := make(chan error, 1)
	go func() {
		_, err := g.dienst.verarbeiteScan(context.Background(), nummer, &leser, true, false, g.ausgabe)
		fertig <- err
	}()
	if err := nachDemWarten(t, g.pool, loeschen, fertig); !errors.Is(err, ErrNichtGefunden) {
		t.Errorf("Ausleihe des Geräts: %v, erwartet ErrNichtGefunden", err)
	}
	if n := g.offeneAusleihen(t, nummer); n != 0 {
		t.Errorf("%d offene Ausleihen an einen Leser im Papierkorb", n)
	}
}

// Beim Nachbuchen steht niemand daneben: Die Ausleihe wird eine Meldung, die Rückgabe gilt trotzdem.
func TestBucheNach_EbenGeloeschterLeser(t *testing.T) {
	for _, fall := range []struct {
		absicht, ergebnis string
		verliehen, offen  int
	}{
		{NachbuchAbsichtAusleihe, repository.NachbuchNichtGebucht, 0, 0},
		{NachbuchAbsichtRueckgabe, repository.NachbuchZurueckgegeben, 1, 0},
	} {
		t.Run(fall.absicht, func(t *testing.T) {
			w := nbAufbau(t)
			ctx := context.Background()
			if fall.verliehen > 0 {
				vorher := w.eintrag(NachbuchAbsichtAusleihe, &w.ben, time.Now().Add(-24*time.Hour))
				if erg, err := w.dienst.BucheNach(ctx, vorher); err != nil || erg.Ergebnis != repository.NachbuchAusgeliehen {
					t.Fatalf("Vorbedingung: %v %+v", err, erg)
				}
			}
			loeschen := imPapierkorb(t, w.pool, w.anna)
			defer db.Verwerfe(ctx, loeschen)

			var erg *NachbuchErgebnis
			fertig := make(chan error, 1)
			go func() {
				var err error
				erg, err = w.dienst.BucheNach(ctx, w.eintrag(fall.absicht, &w.anna, time.Now().Add(-time.Minute)))
				fertig <- err
			}()
			if err := nachDemWarten(t, w.pool, loeschen, fertig); err != nil || erg.Ergebnis != fall.ergebnis {
				t.Fatalf("BucheNach = %+v, %v, erwartet %s", erg, err, fall.ergebnis)
			}
			if n, _ := w.offeneAusleihen(t); n != fall.offen {
				t.Errorf("%d offene Ausleihen, erwartet %d", n, fall.offen)
			}
			if fall.ergebnis == repository.NachbuchNichtGebucht && erg.Grund != "Aktiver Leser nicht gefunden" {
				t.Errorf("Grund %q", erg.Grund)
			}
		})
	}
}
