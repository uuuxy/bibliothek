package repository

import (
	"context"
	"testing"

	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// briefFall ist ein Kind mit einem verlorenen Buch des Landes, der Forderung über das Buch und
// dem Bescheid, auf dem sie steht. Die Frist des Briefs lief gestern ab: Er kann übergeben
// werden.
type briefFall struct {
	leser, exemplar, forderung, bescheid string
}

// legeBriefFallAn leert Bestand, Leser und Bescheide und legt einen briefFall an.
func legeBriefFallAn(t *testing.T, pool *pgxpool.Pool) briefFall {
	t.Helper()
	resetInventurDaten(t, pool)
	testdaten.LeereBescheide(t, pool)
	ctx := context.Background()

	var f briefFall
	titel := testdaten.LegeLernmittelAn(t, pool, "Mathematik 7")
	f.exemplar = testdaten.LegeExemplarAn(t, pool, titel, "BRIEF-1", false, "")
	if _, err := pool.Exec(ctx, `
		UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'VERLUST'
		WHERE id = $1`, f.exemplar); err != nil {
		t.Fatalf("Exemplar als Verlust buchen: %v", err)
	}
	f.leser = legeSchuelerAn(t, pool, "BRIEF-S1", "Brief", "7a")
	f.forderung = testdaten.LegeForderungAn(t, pool, f.leser, f.exemplar, "nicht_zurueckgegeben", "Verlust")
	if err := pool.QueryRow(ctx, `
		WITH b AS (
			INSERT INTO schadensersatz_bescheide
				(schueler_id, mittel, kassenjahr, laufende_nr, referenznummer, frist_bis,
				 gesamtbetrag, empfaenger_snapshot)
			VALUES ($1, 'land', 2099, 1, '4711 2099 1234 0001', `+sqlSchulHeute+` - 1, 24.90, '{}'::jsonb)
			RETURNING id
		)
		UPDATE schadensfaelle SET bescheid_id = (SELECT id FROM b), betrag = 24.90 WHERE id = $2
		RETURNING bescheid_id`, f.leser, f.forderung).Scan(&f.bescheid); err != nil {
		t.Fatalf("Bescheid anlegen: %v", err)
	}
	return f
}

// Die Auskunft nach Art. 15 DSGVO nennt den Zustand eines Bescheids wie die Akte: Ist die
// Forderung darauf bezahlt, ist er erledigt. Die Spalte allein sagte weiter „offen".
func TestDSGVOBescheide_NennenDenZustandWieDieAkte(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	f := legeBriefFallAn(t, pool)

	vergleiche := func(erwartet string) {
		t.Helper()
		auskunft, err := LadeDSGVOBescheide(ctx, pool, f.leser)
		if err != nil {
			t.Fatalf("Auskunft lesen: %v", err)
		}
		akte, err := NewBescheidAbfragen(pool).LadeZuSchueler(ctx, f.leser)
		if err != nil {
			t.Fatalf("Akte lesen: %v", err)
		}
		if len(auskunft) != 1 || len(akte) != 1 {
			t.Fatalf("Bescheide: Auskunft %d, Akte %d, erwartet je 1", len(auskunft), len(akte))
		}
		if auskunft[0].Status != erwartet || akte[0].Status != erwartet {
			t.Errorf("Zustand: Auskunft %q, Akte %q, erwartet %q", auskunft[0].Status, akte[0].Status, erwartet)
		}
	}

	vergleiche("offen")
	if _, err := pool.Exec(ctx, `UPDATE schadensfaelle SET ist_bezahlt = true WHERE id = $1`, f.forderung); err != nil {
		t.Fatalf("Zahlung buchen: %v", err)
	}
	vergleiche("erledigt")
}
