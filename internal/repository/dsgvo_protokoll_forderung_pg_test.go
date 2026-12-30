package repository

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Bezahlung und „nach der Übergabe zurück“ tragen die Kennung des Lesers nicht im Eintrag. Er hängt
// an der Forderung und am Bescheid, und nur dort steht, wann das war.
func TestLadeDSGVOProtokollEintraege_ForderungUndBescheid(t *testing.T) {
	pool := pgTestPool(t)
	for _, fall := range []struct {
		vorgang string
		buche   func(ctx context.Context, pool *pgxpool.Pool, f briefFall, bearbeiter string) error
	}{
		{"schadensfaelle ZAHLUNG", func(ctx context.Context, pool *pgxpool.Pool, f briefFall, bearbeiter string) error {
			_, err := NewSchadensAbfragen(pool).VerbucheZahlung(ctx, f.forderung, bearbeiter)
			return err
		}},
		{"schadensersatz_bescheide UPDATE", func(ctx context.Context, pool *pgxpool.Pool, f briefFall, bearbeiter string) error {
			if _, err := NewBescheidAbfragen(pool).Uebergebe(ctx, f.bescheid); err != nil {
				return err
			}
			_, err := HoleExemplarZurueck(ctx, pool, f.exemplar, bearbeiter)
			return err
		}},
	} {
		t.Run(fall.vorgang, func(t *testing.T) {
			ctx := t.Context()
			f := legeBriefFallAn(t, pool)
			anderer := legeSchuelerAn(t, pool, "BRIEF-S2", "Andere", "7b")
			if err := fall.buche(ctx, pool, f, legeBearbeiterAn(t, pool)); err != nil {
				t.Fatal(err)
			}
			for leser, erwartet := range map[string]int{f.leser: 1, anderer: 0} {
				zeilen, err := LadeDSGVOProtokollEintraege(ctx, pool, leser)
				if err != nil {
					t.Fatal(err)
				}
				if len(zeilen) != erwartet {
					t.Fatalf("%d Einträge, erwartet %d: %+v", len(zeilen), erwartet, zeilen)
				}
				if erwartet == 1 && zeilen[0].Tabelle+" "+zeilen[0].Aktion != fall.vorgang {
					t.Errorf("Eintrag %s %s, erwartet %s", zeilen[0].Tabelle, zeilen[0].Aktion, fall.vorgang)
				}
			}
		})
	}
}
