package bestellung

import (
	"reflect"
	"slices"
	"testing"

	"bibliothek/internal/pdf"
	"bibliothek/internal/repository"
	"bibliothek/internal/tuertest"
)

// Die Tür übernimmt jedes Feld des Bedarfs in die Zeile der Liste, die Menge aus dem Fehlen. Ein
// Feld, das die Zeile später dazubekommt und das niemand füllt, fällt an tuertest.LeereFelder auf.
func TestBestelllistenZeilen_FuelltJedesFeldAusDemBedarf(t *testing.T) {
	ist := bestelllistenZeilen([]repository.Bestellbedarf{
		{Titel: "Mathebuch 7", Autor: "A. Utor", ISBN: "9783120000111", Bedarf: 30, GesamtBestand: 24, Fehlen: 6},
	})
	will := []pdf.BestelllistenZeile{{Titel: "Mathebuch 7", Autor: "A. Utor", ISBN: "9783120000111", Bedarf: 30, Bestand: 24, Menge: 6}}
	if !slices.Equal(ist, will) {
		t.Errorf("Zeilen = %+v, erwartet %+v", ist, will)
	}
	if leer := tuertest.LeereFelder(reflect.ValueOf(ist), "Zeilen"); len(leer) > 0 {
		t.Errorf("bestelllistenZeilen füllt diese Felder nicht: %v", leer)
	}
}
