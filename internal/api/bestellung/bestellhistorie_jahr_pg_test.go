package bestellung

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
)

// Betrag und Exemplare im Kopf gelten im laufenden Kalenderjahr, gezogen in der Zone der Schule:
// Eine Bestellung kurz nach Mitternacht am 1. Januar zählt schon, eine von Silvester abends nicht.
// Gesamt zählt beide, denn daran erkennt die Oberfläche, dass die Liste gekürzt ist.
func TestBestellhistorieUebersicht_BetragUndExemplareImLaufendenJahr(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	jahr := schulzeit.Jetzt().Year()

	anlegen := func(datum time.Time, betrag float64, exemplare int) {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO bestellungen_verlauf
			    (lieferant_name, lieferant_email, bestelldatum, gesamtbetrag, anzahl_exemplare, mittel)
			VALUES ('Jahreswechsel', 'haendler@example.invalid', $1, $2, $3, $4)
			RETURNING id
		`, datum, betrag, exemplare, mitteltopf.Land).Scan(&id); err != nil {
			t.Fatalf("Bestellung vom %s anlegen: %v", datum, err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(context.Background(), `DELETE FROM bestellungen_verlauf WHERE id = $1`, id); err != nil {
				t.Errorf("Bestellung %s löschen: %v", id, err)
			}
		})
	}
	land := func(u bestellhistorieUebersicht) bestellhistorieTopf {
		t.Helper()
		for _, topf := range u.NachMittel {
			if topf.Mittel == mitteltopf.Land {
				return topf
			}
		}
		t.Fatalf("kein Topf %q in den Kennzahlen: %+v", mitteltopf.Land, u.NachMittel)
		return bestellhistorieTopf{}
	}

	vorher := holeUebersicht(t, srv)
	// Silvester 23:30 in Berlin liegt im Vorjahr; Neujahr 0:30 in Berlin ist in UTC noch Silvester.
	anlegen(time.Date(jahr-1, time.December, 31, 23, 30, 0, 0, schulzeit.Zone()), 100.00, 10)
	anlegen(time.Date(jahr, time.January, 1, 0, 30, 0, 0, schulzeit.Zone()), 20.00, 2)
	nachher := holeUebersicht(t, srv)

	if nachher.Jahr != jahr {
		t.Errorf("Jahr = %d, erwartet %d", nachher.Jahr, jahr)
	}
	if delta := nachher.Gesamt - vorher.Gesamt; delta != 2 {
		t.Errorf("Gesamt stieg um %d, erwartet 2: Auch die Bestellung aus dem Vorjahr zählt", delta)
	}
	if delta := nachher.BetragImJahr - vorher.BetragImJahr; delta != 2000 {
		t.Errorf("BetragImJahr stieg um %s, erwartet 20,00 €", delta.Euro())
	}
	if delta := nachher.ExemplareImJahr - vorher.ExemplareImJahr; delta != 2 {
		t.Errorf("ExemplareImJahr stiegen um %d, erwartet 2", delta)
	}

	alt, neu := land(vorher), land(nachher)
	if delta := neu.Gesamt - alt.Gesamt; delta != 2 {
		t.Errorf("Lernmittelfreiheit: Gesamt stieg um %d, erwartet 2", delta)
	}
	if delta := neu.AnzahlImJahr - alt.AnzahlImJahr; delta != 1 {
		t.Errorf("Lernmittelfreiheit: AnzahlImJahr stieg um %d, erwartet 1", delta)
	}
	if delta := neu.BetragImJahr - alt.BetragImJahr; delta != 2000 {
		t.Errorf("Lernmittelfreiheit: BetragImJahr stieg um %s, erwartet 20,00 €", delta.Euro())
	}
	if delta := neu.ExemplareImJahr - alt.ExemplareImJahr; delta != 2 {
		t.Errorf("Lernmittelfreiheit: ExemplareImJahr stiegen um %d, erwartet 2", delta)
	}
}
