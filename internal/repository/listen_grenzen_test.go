package repository

import (
	"context"
	"strings"
	"testing"
)

// Die Grenze steht in der Meldung wie jede Anzahl auf der Seite: „1.000“.
func TestListenGrenzen_MeldungMitPunkt(t *testing.T) {
	ctx := context.Background()
	zuViele := make([]string, schlagworteLoeschenMax+1)
	_, _, anTiteln := SetzeSchlagwortAnTiteln(ctx, nil, SchlagwortAnTiteln{Wort: "Steinzeit", TitelIDs: zuViele})
	_, loeschen := LoescheSchlagworte(ctx, nil, zuViele)
	for _, fall := range []struct {
		was, erwartet string
		err           error
	}{
		{"Eigentum", "höchstens 1.000 Exemplare auf einmal", pruefeEigentumAenderung(EigentumAenderung{ExemplarIDs: zuViele})},
		{"Signatur", "höchstens 1.000 Exemplare auf einmal", pruefeSignaturAenderung(SignaturAenderung{ExemplarIDs: zuViele})},
		{"Standort", "höchstens 1.000 Exemplare auf einmal", pruefeStandortAenderung(StandortAenderung{ExemplarIDs: zuViele})},
		{"Schlagwort an Titeln", "höchstens 1.000 Titel auf einmal, genannt waren 5.001", anTiteln},
		{"Schlagworte löschen", "höchstens 5.000 Schlagworte auf einmal", loeschen},
	} {
		if fall.err == nil || !strings.HasSuffix(fall.err.Error(), fall.erwartet) {
			t.Errorf("%s: %v, erwartet „%s“", fall.was, fall.err, fall.erwartet)
		}
	}
}
