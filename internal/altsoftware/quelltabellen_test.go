package altsoftware

import (
	"slices"
	"testing"
)

// Jede Datei, die leseAltbestandMit liest, gehört zu einer Quelltabelle.
func TestQuelltabellenDeckenDieDateienDerUebernahme(t *testing.T) {
	var dateien []string
	for _, tabelle := range Quelltabellen() {
		if slices.Contains(dateien, tabelle.Datei()) {
			t.Errorf("Quelltabellen nennen %s zweimal", tabelle.Datei())
		}
		dateien = append(dateien, tabelle.Datei())
	}
	for _, datei := range []string{
		dateiTitel, dateiExemplar, dateiVerlag, dateiMedienart, dateiPersonen, dateiPersonenZuordnung,
		dateiLeser, dateiLeserUG, dateiLeserOG, dateiVerleih, dateiSchlagworte, dateiSchlagZuord,
		dateiVerweiseSchlagworte, dateiVerweisZuSchlagworte, dateiInteressenkreise, dateiIntZuMed,
		dateiFremdLeserNummer, dateiFremdBarcode, dateiReihe, dateiSprache, dateiHistorie, dateiAbgang,
		dateiBestellungen, dateiLieferant,
	} {
		if !slices.Contains(dateien, datei) {
			t.Errorf("Quelltabellen nennen %s nicht", datei)
		}
	}
}

// Jede Tabelle der Mappe ist entweder im Paket oder eine Sicht; was keins von beiden ist, nennt
// altsoftware-paket. Eine zweite Ladung derselben Tabelle zählt zur ersten.
func TestOhnePlatz(t *testing.T) {
	got := OhnePlatz([]string{"Leser", "Leser  2", "Statistik", "Leserdaten  2", "AbgangTest", "Neuland", "Neuland  2"})
	if want := []string{"Neuland", "Neuland  2"}; !slices.Equal(got, want) {
		t.Errorf("OhnePlatz = %q, erwartet %q", got, want)
	}
}
