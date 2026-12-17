package system

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
)

// Ein Buch aus der bisherigen Bibliothekssoftware: Die Übernahme schreibt seine früheren Ausleihen
// nur nach ausleihen, ins Protokoll kommen erst die Vorgänge an der Theke. Gesucht über den
// Strichcode des alten Etiketts oder über die aufgedruckte Nummer, nennt die Auskunft beide
// Ausleihen mit Ausleihe und Rückgabe und keinen Vorgang doppelt.
func TestThekenAuskunft_NenntUebernommeneAusleihen(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	w := baueThekenWelt(t, pool)
	nummer := strconv.FormatInt(1000000+time.Now().UnixNano()%9000000, 10)
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET barcode_id = $1 WHERE id = $2`, nummer, w.exemplarID); err != nil {
		t.Fatalf("Mediennummer setzen: %v", err)
	}
	// Wie sqlFruehereEinfuegen in internal/altsoftware/schreiber_historie.go: ohne Bearbeiter, die
	// Frist auf dem Tag der Rückgabe.
	ausgeliehen := time.Date(2019, time.September, 2, 8, 15, 0, 0, schulzeit.Zone())
	zurueck := time.Date(2020, time.June, 26, 11, 40, 0, 0, schulzeit.Zone())
	if _, err := pool.Exec(ctx, `
		INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am, ist_handapparat, erfasst_am)
		VALUES ($1, $2, $3, $4, $4, false, $3)`, w.exemplarID, w.schuelerID, ausgeliehen, zurueck); err != nil {
		t.Fatalf("übernommene Ausleihe anlegen: %v", err)
	}
	ausleiheID := bucheAusleihe(t, pool, w.exemplarID, w.schuelerID, w.adminID)
	pgtest.InTx(t, pool, func(tx pgx.Tx) error {
		return bucheRueckgabeInTx(ctx, tx, pool, ausleiheID, w.exemplarID, w.schuelerID, w.adminID)
	})

	type vorgang struct{ aktion, bearbeiter string }
	erwartet := []vorgang{{"RETURN", "Theo Theke"}, {"CHECKOUT", "Theo Theke"}, {"RETURN", ""}, {"CHECKOUT", ""}}
	for _, fall := range []struct{ name, eingabe string }{
		{"Strichcode des alten Etiketts", altsoftwareEtikett(nummer)},
		{"aufgedruckte Nummer", nummer},
	} {
		t.Run(fall.name, func(t *testing.T) {
			t.Cleanup(func() {
				pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE details->>'barcode' = $1`, fall.eingabe)
			})
			ereignisse := rufeThekenAuskunft(t, srv, w.adminID, fall.eingabe).Ereignisse
			if len(ereignisse) != len(erwartet) {
				t.Fatalf("%d Vorgänge, erwartet %d: je Ausleihe Ausleihe und Rückgabe, keiner doppelt: %+v",
					len(ereignisse), len(erwartet), ereignisse)
			}
			for i, e := range ereignisse {
				if ist := (vorgang{e.Aktion, e.Bearbeiter}); ist != erwartet[i] {
					t.Errorf("Vorgang %d: %+v, erwartet %+v", i+1, ist, erwartet[i])
				}
				if e.Entleiher != "Selma Suchspur" || e.Klasse != "05A" {
					t.Errorf("Vorgang %d: Entleiher %q, Klasse %q, erwartet Selma Suchspur, 05A", i+1, e.Entleiher, e.Klasse)
				}
			}
			if !ereignisse[2].Zeitpunkt.Equal(zurueck) || !ereignisse[3].Zeitpunkt.Equal(ausgeliehen) {
				t.Errorf("übernommene Ausleihe: Rückgabe %v, Ausleihe %v, erwartet %v und %v",
					ereignisse[2].Zeitpunkt, ereignisse[3].Zeitpunkt, zurueck, ausgeliehen)
			}
		})
	}
}
