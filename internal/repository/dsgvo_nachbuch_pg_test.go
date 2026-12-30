package repository

import (
	"testing"
)

// Eine Meldung aus dem Nachbuchen kann zwei Personen nennen. Der gescannte Ausweis gehört dem
// Ausleiher: In der Auskunft des Vorbesitzers wäre er die Nummer eines anderen.
func TestLadeDSGVONachbuchMeldungen_AusweisNurBeimAusleiher(t *testing.T) {
	pool := pgTestPool(t)
	ausleiher := legeSchuelerAn(t, pool, "NBA-1", "Mia", "7a")
	vorbesitzer := legeSchuelerAn(t, pool, "NBA-2", "Noah", "7b")
	if _, err := pool.Exec(t.Context(), `INSERT INTO nachbuch_meldungen
			(idempotency_key, barcode, ergebnis, ausleiher_schueler_id, vorbesitzer_schueler_id, ausweis_text, gescannt_am)
		VALUES (gen_random_uuid(), 'B-NBA', $1, $2, $3, 'NBA-1', now())`, NachbuchUmgebucht, ausleiher, vorbesitzer); err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct{ leser, rolle, ausweis string }{
		{ausleiher, "ausleiher", "NBA-1"},
		{vorbesitzer, "vorbesitzer", ""},
	} {
		meldungen, err := LadeDSGVONachbuchMeldungen(t.Context(), pool, f.leser)
		if err != nil {
			t.Fatal(err)
		}
		if len(meldungen) != 1 {
			t.Fatalf("%s: %d Meldungen, erwartet 1", f.rolle, len(meldungen))
		}
		ausweis := ""
		if m := meldungen[0]; m.Ausweis != nil {
			ausweis = *m.Ausweis
		}
		if meldungen[0].Rolle != f.rolle || ausweis != f.ausweis {
			t.Errorf("Rolle %q mit Ausweis %q, erwartet %q mit %q", meldungen[0].Rolle, ausweis, f.rolle, f.ausweis)
		}
	}
}
