package altsoftware

import (
	"slices"
	"testing"
)

// Jede Datei, die leseAltbestandMit liest, gehört zu einer Quelltabelle.
func TestQuelltabellenDeckenDieDateienDerUebernahme(t *testing.T) {
	var dateien []string
	for _, tabelle := range Quelltabellen() {
		dateien = append(dateien, tabelle.Datei())
	}
	for _, datei := range []string{
		dateiTitel, dateiExemplar, dateiVerlag, dateiMedienart, dateiPersonen, dateiPersonenZuordnung,
		dateiLeser, dateiLeserUG, dateiLeserOG, dateiVerleih, dateiSchlagworte, dateiSchlagZuord,
		dateiVerweiseSchlagworte, dateiVerweisZuSchlagworte, dateiInteressenkreise, dateiIntZuMed,
		dateiFremdLeserNummer, dateiFremdBarcode, dateiReihe, dateiSprache,
	} {
		if !slices.Contains(dateien, datei) {
			t.Errorf("Quelltabellen nennen %s nicht", datei)
		}
	}
	if len(dateien) != 20 {
		t.Errorf("Quelltabellen = %d Tabellen, erwartet 20", len(dateien))
	}
}
