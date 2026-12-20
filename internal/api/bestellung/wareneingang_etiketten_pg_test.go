package bestellung_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/routertest"
	"bibliothek/internal/testdaten"
)

// Die Meldung nach dem Einbuchen ersetzt die vorige samt ihrem Knopf „Etiketten drucken“. Wer die
// Titel einer Bestellung nacheinander einbucht, bekäme sonst nur die Etiketten des letzten Titels,
// und die übrigen Bücher stünden ohne Etikett im Regal.
func TestWareneingang_NenntOffeneEtikettenDerGanzenBestellung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	_, rufe := routertest.MitAufruf(t, pool)
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE aktion = 'BULK_RECEIVE_ITEMS'`)
	})
	bestellung, andere := testdaten.LegeBestellungAn(t, "land"), testdaten.LegeBestellungAn(t, "land")
	atlas := testdaten.LegeTitelMitSignaturAn(t, pool, "Atlas der Etiketten", "Etk 1")
	zirkel := testdaten.LegeTitelMitSignaturAn(t, pool, "Zirkel und Etikett", "Etk 2")

	// lege legt ein Exemplar im Zulauf einer Bestellung an; ohne Bestellung bleibt sie leer.
	lege := func(titelID, barcode, bestellungID string) string {
		t.Helper()
		id := zulaufExemplarMitNotiz(t, pool, titelID, barcode)
		if _, err := pool.Exec(t.Context(), `UPDATE buecher_exemplare SET bestellung_id = NULLIF($2, '')::uuid WHERE id = $1`,
			id, bestellungID); err != nil {
			t.Fatalf("Exemplar %s der Bestellung zuordnen: %v", barcode, err)
		}
		return id
	}
	setze := func(satz, id string) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), `UPDATE buecher_exemplare SET `+satz+` WHERE id = $1`, id); err != nil {
			t.Fatalf("SET %s: %v", satz, err)
		}
	}
	// buche bucht ein und liefert die Nummern, deren Etiketten die Oberfläche danach zum Druck anbietet.
	buche := func(id string) []string {
		t.Helper()
		rec := rufe(t, http.MethodPost, "/api/bestellungen/bulk-receive", `{"exemplar_ids":["`+id+`"]}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
		}
		var antwort struct {
			Offen []struct {
				BarcodeID string `json:"barcode_id"`
				Titel     string `json:"titel"`
			} `json:"etiketten_offen"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
			t.Fatalf("Antwort unlesbar (%s): %v", rec.Body.String(), err)
		}
		nummern := []string{}
		for _, e := range antwort.Offen {
			if e.Titel == "" {
				t.Errorf("Exemplar %s ohne Titel, das Etikett trüge keinen", e.BarcodeID)
			}
			nummern = append(nummern, e.BarcodeID)
		}
		return nummern
	}
	pruefe := func(wann string, ist, soll []string) {
		t.Helper()
		if diff := cmp.Diff(soll, ist); diff != "" {
			t.Errorf("%s: offene Etiketten weichen ab (-erwartet +geliefert):\n%s", wann, diff)
		}
	}

	ersterAtlas, zweiterAtlas := lege(atlas, "ETK-A1", bestellung), lege(atlas, "ETK-A2", bestellung)
	ersterZirkel, beklebt := lege(zirkel, "ETK-Z1", bestellung), lege(zirkel, "ETK-Z2", bestellung)
	lege(zirkel, "ETK-Z3", bestellung) // noch nicht geliefert
	ausgesondert := lege(zirkel, "ETK-Z4", bestellung)
	fremd, ohneBestellung := lege(atlas, "ETK-A3", andere), lege(atlas, "ETK-A4", "")
	setze("etikett_gedruckt = true", beklebt)
	setze("ist_ausgesondert = true, aussonderung_grund = 'AUSSORTIERT', bestellstatus = NULL", ausgesondert)

	pruefe("andere Bestellung", buche(fremd), []string{"ETK-A3"})
	pruefe("erster Titel", buche(ersterAtlas), []string{"ETK-A1"})
	pruefe("zweiter Titel", buche(ersterZirkel), []string{"ETK-A1", "ETK-Z1"})

	// Was inzwischen gedruckt ist, fällt heraus; ein schon beklebtes kommt nicht dazu.
	setze("etikett_gedruckt = true", ersterAtlas)
	pruefe("nach einem Druck", buche(zweiterAtlas), []string{"ETK-A2", "ETK-Z1"})
	pruefe("das beklebte Exemplar", buche(beklebt), []string{"ETK-A2", "ETK-Z1"})
	pruefe("ohne Bestellung", buche(ohneBestellung), []string{"ETK-A4"})
}
