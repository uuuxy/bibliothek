package db_test

import (
	"context"
	"testing"

	"bibliothek/internal/pgtest"

	"github.com/google/uuid"
)

// Migration 192 nimmt den vorhandenen Meldungen den Namen dessen, für den ein Buch bereitlag, und den
// Freitext einer Sperre. Was danach steht, und jeder Grund ohne Person bleiben Wort für Wort. Ein
// zweiter Lauf ändert nichts.
func TestMigration192_MeldungenVerlierenNamenUndSperrgrund(t *testing.T) {
	ctx := context.Background()
	tx, err := pgtest.Pool(t).Begin(ctx)
	if err != nil {
		t.Fatalf("Transaktion öffnen: %v", err)
	}
	t.Cleanup(func() {
		if err := tx.Rollback(context.Background()); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	})

	const (
		abholfach = "Vorgemerkt: nicht ins Regal stellen, ins Abholfach legen."
		regal     = "Das reservierte Exemplar B-7 muss zurück ins Regal."
		aufsicht  = "Die Forderung steht auf Bescheid 2026-1, der bereits an die Schulaufsicht übergeben wurde. Die Schulaufsicht ist unverzüglich zu informieren. Die Forderung bleibt bis dahin offen."
		fremd     = "Achtung: dieses Exemplar ist noch für jemand anderen reserviert"
		vonHand   = "Die Ausleihe ist gesperrt: Manuelle Sperre"
	)
	erwartet := map[string]string{
		"Achtung: dieses Exemplar ist noch für Ben Zweiter reserviert":                           fremd,
		"Achtung: dieses Exemplar ist noch für Ben von der Au reserviert. " + regal:              fremd + ". " + regal,
		"Achtung: dieses Exemplar ist noch für Ben Zweiter reserviert. " + aufsicht:              fremd + ". " + aufsicht,
		"Die Ausleihe ist gesperrt: Manuelle Sperre: zahlt nicht. Vater angerufen.":              vonHand,
		"Die Ausleihe ist gesperrt: Manuelle Sperre: zahlt nicht. " + abholfach:                  vonHand + ". " + abholfach,
		"Die Ausleihe ist gesperrt: Manuelle Sperre: zahlt nicht. " + abholfach + " " + aufsicht: vonHand + ". " + abholfach + " " + aufsicht,
		"Die Ausleihe ist gesperrt: Automatisierte Ehemaligen-Sperre":                            "Die Ausleihe ist gesperrt",
		"Die Ausleihe ist gesperrt: Familie Muster, 3 Bücher fehlen":                             "Die Ausleihe ist gesperrt",
		"Die Ausleihe ist gesperrt: Familie Muster. " + aufsicht:                                 "Die Ausleihe ist gesperrt. " + aufsicht,
	}
	for _, bleibt := range []string{
		fremd + ". " + regal,
		vonHand,
		vonHand + ". " + abholfach,
		"Die Ausleihe ist gesperrt",
		"Die Ausleihe ist gesperrt: 1 unbezahlter Schadensfall offen",
		"Die Ausleihe ist gesperrt: 2 unbezahlte Schadensfälle offen. " + abholfach,
		"Die Ausleihe ist gesperrt: 1 überfälliges Medium vorhanden",
		"Die Ausleihe ist gesperrt: 3 überfällige Medien vorhanden",
		"Die Ausleihe ist gesperrt: Ausleihlimit von 5 Büchern überschritten, ausgeliehen sind schon 5",
		"Die Ausleihe ist gesperrt: der Datensatz ist anonymisiert",
		"Exemplar wurde soeben an einem anderen Arbeitsplatz verbucht",
		abholfach,
	} {
		erwartet[bleibt] = bleibt
	}

	schluessel := map[string]string{}
	for grund := range erwartet {
		schluessel[grund] = uuid.NewString()
		if _, err := tx.Exec(ctx, `INSERT INTO nachbuch_meldungen (idempotency_key, barcode, ergebnis, grund, gescannt_am)
			VALUES ($1, 'B-192', 'nicht_gebucht', $2, now())`, schluessel[grund], grund); err != nil {
			t.Fatalf("Meldung anlegen: %v", err)
		}
	}
	for _, lauf := range []string{"erster Lauf", "zweiter Lauf"} {
		fuehreAus(t, ctx, tx, "192_nachbuch_meldungen_ohne_person.sql")
		for vorher, nachher := range erwartet {
			var got string
			if err := tx.QueryRow(ctx, `SELECT grund FROM nachbuch_meldungen WHERE idempotency_key = $1`, schluessel[vorher]).Scan(&got); err != nil {
				t.Fatalf("Meldung lesen: %v", err)
			}
			if got != nachher {
				t.Errorf("%s: aus %q wurde %q, erwartet %q", lauf, vorher, got, nachher)
			}
		}
	}
}
