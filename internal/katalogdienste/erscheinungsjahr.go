package katalogdienste

import "fmt"

// Erscheinungsjahr liest das Jahr aus der Angabe der Quelle, wenn es eines sein kann
// (IstErscheinungsjahr); sonst nil. Die Quellen liefern es als Text, die DNB etwa „2021“ oder
// „2021-“.
func (e *MetadatenErgebnis) Erscheinungsjahr() *int {
	if e.Jahr == "" {
		return nil
	}
	var jahr int
	if _, err := fmt.Sscanf(e.Jahr, "%d", &jahr); err == nil && IstErscheinungsjahr(jahr) {
		return &jahr
	}
	return nil
}

// IstErscheinungsjahr sagt, ob eine Zahl als Erscheinungsjahr taugt: 1001 bis 2099. Dieselbe Grenze
// gilt beim Speichern eines Titels und beim Übernehmen aus den Katalogdiensten.
func IstErscheinungsjahr(jahr int) bool { return jahr > 1000 && jahr < 2100 }
