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

// Ausleihe und Sperre im selben Augenblick: Die Theke hat den Leser noch ungesperrt gelesen und
// wartet dann auf die Sperre von Hand oder die Anonymisierung, die seine Zeile hält. Danach
// entsteht keine Ausleihe, denn geprüft wird der Stand unter der Sperre der Zeile.

// sperrFaelle schreiben je eine Sperre, die jede Ausleihe anhält, auch die eines Lernmittels.
var sperrFaelle = []struct{ name, sql string }{
	{"von Hand gesperrt", `UPDATE leser SET is_manually_blocked = true, block_reason = 'Probe' WHERE id = $1`},
	{"anonymisiert", `UPDATE leser SET anonymized_at = now(), block_reason = 'Anonymisiert (DSGVO)' WHERE id = $1`},
}

// imSperren hält die Zeile des Lesers und schreibt sql, ohne festzuschreiben: erst die Sperre der
// Zeile, dann die Änderung, wie SetzeSperreVonHand und die Anonymisierung.
func imSperren(t *testing.T, pool *pgxpool.Pool, leserID, sql string) pgx.Tx {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`SELECT id FROM leser WHERE id = $1 FOR UPDATE`, sql} {
		if _, err := tx.Exec(ctx, s, leserID); err != nil {
			t.Fatalf("sperren: %v", err)
		}
	}
	return tx
}

func TestBucheAmLeser_EbenGesperrterLeser(t *testing.T) {
	for _, fall := range sperrFaelle {
		t.Run(fall.name, func(t *testing.T) {
			w := newAussonderWelt(t)
			sperren := imSperren(t, w.pool, w.schueler, fall.sql)
			defer db.Verwerfe(context.Background(), sperren)

			if err := nachDemWarten(t, w.pool, sperren, w.scanne(t)); !errors.Is(err, ErrGesperrt) {
				t.Errorf("BucheAmLeser = %v, erwartet ErrGesperrt", err)
			}
			if _, offen := w.endzustand(t); offen != 0 {
				t.Errorf("%d offene Ausleihen an einen gesperrten Leser", offen)
			}
		})
	}
}

func TestGeraetAusleihe_EbenGesperrterLeser(t *testing.T) {
	for i, fall := range sperrFaelle {
		t.Run(fall.name, func(t *testing.T) {
			g := newGeraeteTheke(t)
			nummer := g.geraet(t, "sperre"+string(rune('a'+i)))
			leser := g.schueler(t, "Sperre"+string(rune('A'+i)))
			sperren := imSperren(t, g.pool, leser, fall.sql)
			defer db.Verwerfe(context.Background(), sperren)

			fertig := make(chan error, 1)
			go func() {
				_, err := g.dienst.verarbeiteScan(context.Background(), nummer, &leser, true, false, g.ausgabe)
				fertig <- err
			}()
			if err := nachDemWarten(t, g.pool, sperren, fertig); !errors.Is(err, ErrGesperrt) {
				t.Errorf("Ausleihe des Geräts: %v, erwartet ErrGesperrt", err)
			}
			if n := g.offeneAusleihen(t, nummer); n != 0 {
				t.Errorf("%d offene Ausleihen an einen gesperrten Leser", n)
			}
		})
	}
}

// Beim Nachbuchen steht niemand daneben: Die Ausleihe wird eine Meldung.
func TestBucheNach_EbenGesperrterLeser(t *testing.T) {
	for _, fall := range sperrFaelle {
		t.Run(fall.name, func(t *testing.T) {
			w := nbAufbau(t)
			ctx := context.Background()
			sperren := imSperren(t, w.pool, w.anna, fall.sql)
			defer db.Verwerfe(ctx, sperren)

			var erg *NachbuchErgebnis
			fertig := make(chan error, 1)
			go func() {
				var err error
				erg, err = w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtAusleihe, &w.anna, time.Now().Add(-time.Minute)))
				fertig <- err
			}()
			if err := nachDemWarten(t, w.pool, sperren, fertig); err != nil || erg.Ergebnis != repository.NachbuchNichtGebucht {
				t.Fatalf("BucheNach = %+v, %v, erwartet %s", erg, err, repository.NachbuchNichtGebucht)
			}
			if n, _ := w.offeneAusleihen(t); n != 0 {
				t.Errorf("%d offene Ausleihen an einen gesperrten Leser", n)
			}
		})
	}
}
