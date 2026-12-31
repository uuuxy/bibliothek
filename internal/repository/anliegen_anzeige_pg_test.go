package repository

import (
	"context"
	"slices"
	"testing"

	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
)

// „Mein Portal“ zeigt Erledigtes in beiden Listen gleich lange: ab Werk 30 Tage, sonst so viele,
// wie eingestellt sind, und mit 0, bis der Nachtlauf es löscht. Offenes steht immer da, auch wenn es
// länger wartet. Eine alte Reservierung ohne Zeitpunkt der Erledigung steht nie da.
func TestLadeEigene_ErledigtesVerschwindetNachDerAnzeigefrist(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	lehrkraft := legeEigenenBearbeiterAn(t, pool, "AZF-B")
	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "AZF-Klassensatz", "AZF")

	entferne := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM system_einstellungen WHERE schluessel = 'anliegen_anzeige_tage'`); err != nil {
			t.Fatalf("Einstellung entfernen: %v", err)
		}
	}
	entferne()
	t.Cleanup(entferne)

	// Die Klasse nennt, wie lange die Erledigung her ist; NULL ist offen, angelegt vor zwei Jahren.
	for klasse, her := range map[string]*string{
		"offen":       nil,
		"knapp 30":    ptr("30 days -1 minute"),
		"gut 30":      ptr("30 days 1 minute"),
		"vierhundert": ptr("400 days"),
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO lehrer_anliegen (art, titel_text, klasse, angefordert_von, erstellt_am, erledigt_am)
			VALUES ('meldung', 'AZF', $1, $2, now() - interval '2 years', now() - $3::interval)`, klasse, lehrkraft, her); err != nil {
			t.Fatalf("Anliegen %s: %v", klasse, err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO klassensatz_reservierungen (titel_id, klasse, anzahl, angefordert_von, erstellt_am, erledigt, erledigt_am)
			VALUES ($1, $2, 1, $3, now() - interval '2 years', $4::text IS NOT NULL, now() - $4::interval)`, titel, klasse, lehrkraft, her); err != nil {
			t.Fatalf("Reservierung %s: %v", klasse, err)
		}
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO klassensatz_reservierungen (titel_id, klasse, anzahl, angefordert_von, erledigt)
		VALUES ($1, 'ohne Zeitpunkt', 1, $2, true)`, titel, lehrkraft); err != nil {
		t.Fatalf("Reservierung ohne Zeitpunkt: %v", err)
	}

	for _, fall := range []struct {
		name     string
		tage     *int
		erwartet []string
	}{
		{"ab Werk", nil, []string{"knapp 30", "offen"}},
		{"45 Tage", ptr(45), []string{"gut 30", "knapp 30", "offen"}},
		{"0, also ohne Frist", ptr(0), []string{"gut 30", "knapp 30", "offen", "vierhundert"}},
	} {
		if fall.tage != nil {
			if err := NewEinstellungsAbfragen(pool).Schreibe(ctx, &EinstellungenPatch{AnliegenAnzeigeTage: fall.tage}); err != nil {
				t.Fatalf("%s: einstellen: %v", fall.name, err)
			}
		}
		anliegen, err := NewAnliegenAbfragen(pool).LadeEigene(ctx, lehrkraft)
		if err != nil {
			t.Fatalf("%s: Anliegen: %v", fall.name, err)
		}
		reservierungen, err := NewReservierungsAbfragen(pool).LadeEigene(ctx, lehrkraft)
		if err != nil {
			t.Fatalf("%s: Reservierungen: %v", fall.name, err)
		}
		var gotAnliegen, gotReservierungen []string
		for _, a := range anliegen {
			gotAnliegen = append(gotAnliegen, a.Klasse)
		}
		for _, r := range reservierungen {
			gotReservierungen = append(gotReservierungen, r.Klasse)
		}
		slices.Sort(gotAnliegen)
		slices.Sort(gotReservierungen)
		if diff := cmp.Diff(fall.erwartet, gotAnliegen); diff != "" {
			t.Errorf("%s: „Deine Meldungen“ (-erwartet +ist):\n%s", fall.name, diff)
		}
		if diff := cmp.Diff(fall.erwartet, gotReservierungen); diff != "" {
			t.Errorf("%s: Reservierungen (-erwartet +ist):\n%s", fall.name, diff)
		}
	}
}
