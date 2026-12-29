package repository

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/testdaten"
)

// Die Auskunft nennt an einer Ausleihe, wie oft sie verlängert und wann zuletzt gemahnt wurde.
func TestLadeDSGVOAusleihen_NenntVerlaengerungenUndMahnung(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	kind := legeSchuelerAn(t, pool, "DSA-1", "Mia", "7a")
	frist := testdaten.FristEnde(2031, time.February, 12)
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, pool, kind, "Buch der Auskunft", frist)
	for range 2 {
		if _, _, err := VerlaengereAusleihe(ctx, pool, ausleihe, frist); err != nil {
			t.Fatalf("verlängern: %v", err)
		}
	}
	gemahnt := time.Date(2031, time.February, 20, 9, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, `UPDATE ausleihen SET mahnstufe = 1, letztes_mahndatum = $2 WHERE id = $1`, ausleihe, gemahnt); err != nil {
		t.Fatalf("mahnen: %v", err)
	}
	zeilen, err := LadeDSGVOAusleihen(ctx, pool, kind)
	if err != nil {
		t.Fatal(err)
	}
	if len(zeilen) != 1 || zeilen[0].Verlaengerungen != 2 || zeilen[0].Mahnstufe != 1 ||
		zeilen[0].LetztesMahndatum == nil || !zeilen[0].LetztesMahndatum.Equal(gemahnt) {
		t.Errorf("Auskunft = %+v, erwartet zwei Verlängerungen und die Mahnung vom 20.02.2031", zeilen)
	}
}
