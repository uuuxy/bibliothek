package schaden

import (
	"context"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Eine Forderung, die schon einen Betrag trägt, kommt mit ihm in den Dialog des Bescheids, nicht
// mit der Staffel: Akte und Reiter „Schadensersatz“ nennen ihn, und beim Erstellen schrieb der
// Bescheid sonst still einen anderen in die Forderung. Eine Forderung ohne Betrag bekommt den
// Vorschlag der Staffel.
func TestBescheidVorschlag_NimmtDenBetragDerMeldung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	testdaten.LeereBescheide(t, pool)
	testdaten.SetzeBescheidAngaben(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	ctx := context.Background()

	sid := testdaten.LegeSchuelerAn(t, pool, "S-VORSCHLAG-BETRAG", "Betragkind", "07A")
	titelID := testdaten.LegeLernmittelAn(t, pool, "Mathematik 7")
	if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET listenpreis = 24.00 WHERE id = $1`, titelID); err != nil {
		t.Fatal(err)
	}
	mitBetrag := testdaten.LegeExemplarAn(t, pool, titelID, "VB-EX-1", false, "")
	ohneBetrag := testdaten.LegeExemplarAn(t, pool, titelID, "VB-EX-2", false, "")
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET einkaufspreis = 24.00 WHERE titel_id = $1`, titelID); err != nil {
		t.Fatal(err)
	}
	gemeldet := testdaten.LegeForderungAn(t, pool, sid, mitBetrag, "beschaedigt", "Eingerissener Einband")
	if _, err := pool.Exec(ctx, `UPDATE schadensfaelle SET betrag = 5.00 WHERE id = $1`, gemeldet); err != nil {
		t.Fatal(err)
	}
	ohne := testdaten.LegeForderungAn(t, pool, sid, ohneBetrag, "beschaedigt", "Wasserschaden")

	je := map[string]bescheidVorschlagPosition{}
	for _, p := range bescheidVorschlagUeberTuer(t, srv, pool, sid).Positionen {
		je[p.SchadensfallID] = p
	}
	if p := je[gemeldet]; p.Betrag != 500 || p.Herleitung != "Bei der Meldung eingetragen" {
		t.Errorf("Forderung mit Betrag: %+v, erwartet 5,00 € aus der Meldung", p)
	}
	if p := je[ohne]; p.Betrag != 2400 {
		t.Errorf("Forderung ohne Betrag: %+v, erwartet den Vorschlag der Staffel, 24,00 €", p)
	}
}
