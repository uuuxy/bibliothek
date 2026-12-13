package repository

import (
	"context"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
)

// Die Titel-Verwaltung ordnet nach „Zuletzt geliehen“: Liste und Einzelabruf nennen den Tag der
// jüngsten Ausleihe in der Zeitzone der Schule, auch wenn sie an einem ausgesonderten Exemplar hängt,
// und für einen nie ausgeliehenen Titel den ältesten Zugang. Der Einzelabruf gehört dazu, weil die
// Zeile nach dem Speichern seine Antwort übernimmt; ohne das Datum stünde dort „Nie“.
func TestLadeTitelListe_NenntDieLetzteAusleihe(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	abfragen := NewTitelAbfragen(pool)

	const marke = "Ausleihstandprobe"
	leser := testdaten.LegeSchuelerMitNamenAn(t, pool, "A-LAP-1", "Vorname", "Nachname", "06C", 2032)
	geliehen := testdaten.LegeTitelAn(t, pool, marke+" geliehen")
	nie := testdaten.LegeTitelAn(t, pool, marke+" nie")
	imZulauf := testdaten.LegeTitelAn(t, pool, marke+" bestellt")
	titel := []string{geliehen, nie, imZulauf}
	t.Cleanup(func() {
		for _, sql := range []string{
			`DELETE FROM ausleihen WHERE schueler_id = $1`,
			`DELETE FROM schueler WHERE id = $1`,
		} {
			if _, err := pool.Exec(context.Background(), sql, leser); err != nil {
				t.Errorf("Aufräumen: %v", err)
			}
		}
		if _, err := pool.Exec(context.Background(),
			`DELETE FROM buecher_titel WHERE id = ANY($1::uuid[])`, titel); err != nil {
			t.Errorf("Aufräumen: %v", err)
		}
	})

	imRegal := testdaten.LegeExemplarAn(t, pool, geliehen, "B-LAP-1", true, "")
	ausgesondert := testdaten.LegeExemplarAn(t, pool, geliehen, "B-LAP-2", true, "")
	juenger := testdaten.LegeExemplarAn(t, pool, nie, "B-LAP-3", true, "")
	aelter := testdaten.LegeExemplarAn(t, pool, nie, "B-LAP-4", true, "")
	testdaten.LegeExemplarImZulaufAn(t, pool, imZulauf, "B-LAP-5")
	for _, schritt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
			VALUES ($1, $2, '2019-03-01 10:00+01', '2019-03-15', '2019-03-10 10:00+01')`, []any{imRegal, leser}},
		// 23:30 Uhr UTC ist in der Schule schon der nächste Tag.
		{`INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
			VALUES ($1, $2, '2021-05-10 23:30+00', '2021-05-25', '2021-05-20 10:00+02')`, []any{ausgesondert, leser}},
		{`UPDATE buecher_exemplare SET ist_ausgesondert = true, ist_ausleihbar = false,
			aussonderung_grund = 'AUSSORTIERT' WHERE id = $1`, []any{ausgesondert}},
		{`UPDATE buecher_exemplare SET zugang_am = '2015-09-01' WHERE id = $1`, []any{juenger}},
		{`UPDATE buecher_exemplare SET zugang_am = '2012-02-03' WHERE id = $1`, []any{aelter}},
	} {
		if _, err := pool.Exec(ctx, schritt.sql, schritt.args...); err != nil {
			t.Fatalf("%s: %v", schritt.sql, err)
		}
	}

	// {letzte Ausleihe, ältester Zugang}; "" heißt, das Feld fehlt in der Antwort.
	erwartet := map[string][2]string{
		geliehen: {"2021-05-11", ""},
		nie:      {"", "2012-02-03"},
		imZulauf: {"", ""},
	}
	liste, err := abfragen.LadeTitelListe(ctx, "", marke, false)
	if err != nil {
		t.Fatalf("LadeTitelListe: %v", err)
	}
	einzeln, err := abfragen.LadeTitelNachIDs(ctx, titel)
	if err != nil {
		t.Fatalf("LadeTitelNachIDs: %v", err)
	}
	wert := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	for tuer, eintraege := range map[string][]KatalogTitel{"LadeTitelListe": liste, "LadeTitelNachIDs": einzeln} {
		ist := map[string][2]string{}
		for _, e := range eintraege {
			ist[e.ID] = [2]string{wert(e.LetzteAusleihe), wert(e.AeltesterZugang)}
		}
		if diff := cmp.Diff(erwartet, ist); diff != "" {
			t.Errorf("%s (-erwartet +ist):\n%s", tuer, diff)
		}
	}
}
