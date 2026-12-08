package repository

import (
	"context"
	"testing"

	"bibliothek/internal/testdaten"
)

// „Zuletzt bereitgestellt“ zeigt die jüngsten zehn der erledigten Reservierungen. Jung heißt dort
// zuletzt bereitgestellt: Eine alte Anfrage, die heute bereitgestellt wird, steht oben, sonst
// fällt ihre Notiz aus den zehn heraus. Alte Zeilen ohne Zeitpunkt des Bereitstellens stehen am Ende.
func TestLadeAlle_DasZuletztBereitgestellteZuerst(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	repo := NewReservierungsAbfragen(pool)

	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "KSR-Reihenfolge", "KSR")
	bearbeiter := legeEigenenBearbeiterAn(t, pool, "KSR-B")
	ids := map[string]string{}
	for _, klasse := range []string{"7a", "7b", "7c"} {
		id, _, err := repo.LegeAn(ctx, titel, klasse, 1, nil, bearbeiter, nil)
		if err != nil {
			t.Fatalf("Reservierung %s: %v", klasse, err)
		}
		ids[klasse] = id
	}
	// 7a ist die älteste Anfrage und wurde zuletzt bereitgestellt, 7b davor; 7c ist die jüngste
	// Anfrage, aber eine alte Zeile ohne erledigt_am.
	vorEinerStunde, vorEinemTag := "1 hour", "1 day"
	for klasse, z := range map[string]struct {
		erstellt string
		erledigt *string // nil: NULL wie vor Migration 089
	}{
		"7a": {"10 days", &vorEinerStunde},
		"7b": {"2 days", &vorEinemTag},
		"7c": {"1 day", nil},
	} {
		if _, err := pool.Exec(ctx, `UPDATE klassensatz_reservierungen
			SET erledigt = true, erstellt_am = now() - $2::interval, erledigt_am = now() - $3::interval
			WHERE id = $1`, ids[klasse], z.erstellt, z.erledigt); err != nil {
			t.Fatal(err)
		}
	}

	alle, err := repo.LadeAlle(ctx, bearbeiter)
	if err != nil {
		t.Fatalf("LadeAlle: %v", err)
	}
	var reihenfolge []string
	for _, r := range nurTitel(alle, titel) {
		reihenfolge = append(reihenfolge, r.Klasse)
	}
	if len(reihenfolge) != 3 || reihenfolge[0] != "7a" || reihenfolge[1] != "7b" || reihenfolge[2] != "7c" {
		t.Errorf("LadeAlle: erledigte in der Reihenfolge %v, erwartet [7a 7b 7c]", reihenfolge)
	}
}
