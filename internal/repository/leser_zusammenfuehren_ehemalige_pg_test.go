package repository_test

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Zwei Ehemalige bleiben beim Zusammenführen ein Ehemaliger: mit dem Abgangsjahr, dem früheren
// Abgang und der Sperre. Würde das Ziel wieder aktiv, erfassten ihn weder die Anonymisierung noch
// die Löschung (PraedikatAnonymisierung, praedikatAbgaengerLoeschung), und das Abgangsjahr rückte
// mit der Klasse „ABG“ Jahre nach vorn. Auch der letzte Vorgang gilt für beide: Ab ihm läuft die
// Karenz, und die Rückgabe der Quelle steht nur noch dort, sobald ihre Ausleihe vom Namen getrennt ist.
// Der frühere Abgang gilt, an welcher der beiden Akten er auch steht.
func TestZusammenfuehren_ZweiEhemaligeBleibenEhemalig(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	frueher := time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC)
	spaeter := frueher.AddDate(0, 1, 0)

	for _, fall := range []struct {
		name         string
		ziel, quelle time.Time
	}{
		{"früherer Abgang an der Quelle", spaeter, frueher},
		{"früherer Abgang am Ziel", frueher, spaeter},
	} {
		t.Run(fall.name, func(t *testing.T) {
			testdaten.LeereBestandsdaten(t, pool)
			ziel := testdaten.LegeSchuelerAn(t, pool, "ZF-EH-1", "Ehe", "10a")
			quelle := testdaten.LegeSchuelerAn(t, pool, "ZF-EH-2", "Ehe", "10a")
			for id, seit := range map[string]time.Time{ziel: fall.ziel, quelle: fall.quelle} {
				if _, err := pool.Exec(ctx, `UPDATE leser SET ist_abgaenger = true, klasse = 'ABG', abgaenger_jahr = 2025,
					abgaenger_seit = $2, ist_gesperrt = true, block_reason = $3 WHERE id = $1`,
					id, seit, repository.AbgaengerSperrgrund); err != nil {
					t.Fatalf("Ehemaligen anlegen: %v", err)
				}
			}
			letzteRueckgabe := frueher.AddDate(0, 2, 0)
			if _, err := pool.Exec(ctx, `UPDATE leser SET letzter_vorgang_am = $2 WHERE id = $1`, quelle, letzteRueckgabe); err != nil {
				t.Fatal(err)
			}

			if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
				t.Fatal(err)
			}
			var abgaenger, gesperrt bool
			var jahr int
			var seit, vorgang *time.Time
			var grund *string
			if err := pool.QueryRow(ctx, `SELECT ist_abgaenger, abgaenger_jahr, abgaenger_seit, letzter_vorgang_am, ist_gesperrt, block_reason
				FROM leser WHERE id = $1`, ziel).Scan(&abgaenger, &jahr, &seit, &vorgang, &gesperrt, &grund); err != nil {
				t.Fatal(err)
			}
			if !abgaenger || jahr != 2025 {
				t.Errorf("das Ziel ist kein Ehemaliger mehr: ist_abgaenger=%v, abgaenger_jahr=%d", abgaenger, jahr)
			}
			if seit == nil || !seit.Equal(frueher) {
				t.Errorf("abgaenger_seit = %v, erwartet der frühere Abgang %v", seit, frueher)
			}
			if vorgang == nil || !vorgang.Equal(letzteRueckgabe) {
				t.Errorf("letzter_vorgang_am = %v, erwartet die letzte Rückgabe der Quelle %v", vorgang, letzteRueckgabe)
			}
			if !gesperrt || grund == nil || *grund != repository.AbgaengerSperrgrund {
				t.Errorf("die Sperre des Ehemaligen ist weg: gesperrt=%v, grund=%v", gesperrt, grund)
			}
		})
	}
}
