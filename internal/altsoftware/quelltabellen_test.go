package altsoftware

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// Das Export-Skript und das Programm nennen dieselben Tabellen. Fehlte eine im Skript, käme eine
// Sicherung ohne sie an; fehlte sie hier, käme sie nicht ins Paket.
func TestExportskriptFuehrtDieselbenTabellen(t *testing.T) {
	roh, err := os.ReadFile("../../scripts/altsoftware_export.sh")
	if err != nil {
		t.Fatalf("Skript lesen: %v", err)
	}
	liste := func(name string) []string {
		t.Helper()
		_, rest, ok := strings.Cut(string(roh), "\n"+name+`="`)
		wert, _, zu := strings.Cut(rest, `"`)
		if !ok || !zu {
			t.Fatalf("die Liste %s fehlt im Skript", name)
		}
		return slices.Sorted(slices.Values(strings.Fields(wert)))
	}
	var pflicht, freiwillig []string
	for _, tabelle := range Quelltabellen() {
		if tabelle.Freiwillig {
			freiwillig = append(freiwillig, tabelle.Name)
		} else {
			pflicht = append(pflicht, tabelle.Name)
		}
	}
	slices.Sort(pflicht)
	slices.Sort(freiwillig)
	if got := liste("TABELLEN"); !slices.Equal(got, pflicht) {
		t.Errorf("TABELLEN im Skript = %v, Quelltabellen %v", got, pflicht)
	}
	if got := liste("WAHLWEISE"); !slices.Equal(got, freiwillig) {
		t.Errorf("WAHLWEISE im Skript = %v, Quelltabellen %v", got, freiwillig)
	}
}

// Jede Datei, die LeseAltbestandMit liest, gehört zu einer Quelltabelle.
func TestQuelltabellenDeckenDieDateienDerUebernahme(t *testing.T) {
	var dateien []string
	for _, tabelle := range Quelltabellen() {
		dateien = append(dateien, tabelle.Datei())
	}
	for _, datei := range []string{
		dateiTitel, dateiExemplar, dateiVerlag, dateiMedienart, dateiPersonen, dateiPersonenZuordnung,
		dateiLeser, dateiLeserUG, dateiLeserOG, dateiVerleih, dateiSchlagworte, dateiSchlagZuord,
		dateiVerweiseSchlagworte, dateiVerweisZuSchlagworte, dateiInteressenkreise, dateiIntZuMed,
		dateiFremdLeserNummer, dateiFremdBarcode,
	} {
		if !slices.Contains(dateien, datei) {
			t.Errorf("Quelltabellen nennen %s nicht", datei)
		}
	}
	if len(dateien) != 18 {
		t.Errorf("Quelltabellen = %d Tabellen, erwartet 18", len(dateien))
	}
}
