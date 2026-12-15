package druck_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/routertest"
	"bibliothek/internal/testdaten"
)

// Nach einem Druck merkt sich der Server je Bogen, auf welchem Feld der nächste beginnt, und die
// Schriftgröße der Signatur; GET /api/print/etikettenboegen gibt beides zurück. Die Vorschau holt
// dasselbe PDF ohne „merken“ und ändert nichts, ebenso das Muster des Ausweis-Designers. Die
// Untertests bauen aufeinander auf.
func TestEtikettenboegen_DruckMerktSichDasNaechsteFeld(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	_, rufe := routertest.MitAufruf(t, pool)

	titel := testdaten.LegeTitelMitSignaturAn(t, pool, "Tintenherz", "Sk / Fun")
	testdaten.LegeExemplarAn(t, pool, titel, "B-BOG-1", true, "")
	testdaten.LegeExemplarAn(t, pool, titel, "B-BOG-2", true, "")
	schueler := testdaten.LegeSchuelerAn(t, pool, "S-BOG-001", "Lea", "7b")
	zwei := []map[string]string{{"BarcodeID": "B-BOG-1"}, {"BarcodeID": "B-BOG-2"}}

	drucke := func(t *testing.T, pfad string, rumpf map[string]any) {
		t.Helper()
		roh, err := json.Marshal(rumpf)
		if err != nil {
			t.Fatal(err)
		}
		if rec := rufe(t, http.MethodPost, pfad, string(roh)); rec.Code != http.StatusOK {
			t.Fatalf("Status %d — %s", rec.Code, rec.Body.String())
		}
	}
	buchEtiketten := func(t *testing.T, rumpf map[string]any) {
		t.Helper()
		rumpf["items"] = zwei
		drucke(t, "/api/print/labels", rumpf)
	}
	stand := func(t *testing.T) map[string]repository.Etikettenbogen {
		t.Helper()
		rec := rufe(t, http.MethodGet, "/api/print/etikettenboegen", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("Status %d — %s", rec.Code, rec.Body.String())
		}
		var boegen map[string]repository.Etikettenbogen
		if err := json.Unmarshal(rec.Body.Bytes(), &boegen); err != nil {
			t.Fatalf("Antwort %s: %v", rec.Body.String(), err)
		}
		return boegen
	}
	erwarte := func(t *testing.T, formatID string, want repository.Etikettenbogen) {
		t.Helper()
		if got := stand(t)[formatID]; got != want {
			t.Errorf("Stand von %s %+v, erwartet %+v", formatID, got, want)
		}
	}

	if got := stand(t); len(got) != 0 {
		t.Fatalf("vor dem ersten Druck %+v, erwartet keinen Stand", got)
	}

	t.Run("die Vorschau ändert nichts", func(t *testing.T) {
		buchEtiketten(t, map[string]any{"formatId": "herma_4610", "startPosition": 5})
		if got := stand(t); len(got) != 0 {
			t.Errorf("nach der Vorschau %+v, erwartet keinen Stand", got)
		}
	})
	t.Run("der Druck rückt hinter das letzte Etikett", func(t *testing.T) {
		buchEtiketten(t, map[string]any{"formatId": "herma_4610", "startPosition": 5, "merken": true})
		erwarte(t, "herma_4610", repository.Etikettenbogen{NaechstesFeld: 7})
	})
	t.Run("Code und Signatur belegen zwei Felder je Exemplar und merken die Schriftgröße", func(t *testing.T) {
		buchEtiketten(t, map[string]any{"formatId": "herma_4610", "startPosition": 7, "mitSignatur": true,
			"signaturSchrift": 18, "merken": true})
		erwarte(t, "herma_4610", repository.Etikettenbogen{NaechstesFeld: 11, SignaturSchrift: 18})
	})
	t.Run("ein Druck ohne Signatur lässt die Schriftgröße stehen", func(t *testing.T) {
		buchEtiketten(t, map[string]any{"formatId": "herma_4610", "startPosition": 11, "signaturSchrift": 14,
			"merken": true})
		erwarte(t, "herma_4610", repository.Etikettenbogen{NaechstesFeld: 13, SignaturSchrift: 18})
	})
	t.Run("nach dem letzten Feld beginnt ein neuer Bogen", func(t *testing.T) {
		buchEtiketten(t, map[string]any{"formatId": "herma_4610", "startPosition": 39, "alsSignatur": true,
			"signaturSchrift": 20, "merken": true})
		erwarte(t, "herma_4610", repository.Etikettenbogen{NaechstesFeld: 1, SignaturSchrift: 20})
	})
	t.Run("Schüler-Etiketten rücken ihren Bogen weiter, das Muster nicht", func(t *testing.T) {
		drucke(t, "/api/print/schueler-etiketten", map[string]any{"formatId": "zweckform_l4760",
			"startPosition": 20, "schuelerIds": []string{schueler}})
		erwarte(t, "zweckform_l4760", repository.Etikettenbogen{NaechstesFeld: 21})
		drucke(t, "/api/print/schueler-etiketten", map[string]any{"formatId": "zweckform_l4760",
			"startPosition": 3, "muster": true})
		erwarte(t, "zweckform_l4760", repository.Etikettenbogen{NaechstesFeld: 21})
		erwarte(t, "herma_4610", repository.Etikettenbogen{NaechstesFeld: 1, SignaturSchrift: 20})
	})
}
