package auskunft

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// altdatenZeile ist eine Zeile der Altsoftware auf dem Blatt.
type altdatenZeile struct{ Tabelle, Werte string }

// altdatenZeilen schreibt die Angaben aus der Altsoftware aus (leser.altdaten: je Person eine Liste der
// Zeilen, nach Tabelle). Was eine andere Form hat, steht im Wortlaut da, statt still zu fehlen.
func altdatenZeilen(roh json.RawMessage) []altdatenZeile {
	if len(roh) == 0 {
		return nil
	}
	var personen []map[string][]map[string]string
	if err := json.Unmarshal(roh, &personen); err != nil {
		return []altdatenZeile{{Tabelle: "Angaben", Werte: string(roh)}}
	}
	var zeilen []altdatenZeile
	for _, tabellen := range personen {
		for _, tabelle := range slices.Sorted(maps.Keys(tabellen)) {
			for _, zeile := range tabellen[tabelle] {
				var werte []string
				for _, spalte := range slices.Sorted(maps.Keys(zeile)) {
					werte = append(werte, spalte+": "+zeile[spalte])
				}
				zeilen = append(zeilen, altdatenZeile{Tabelle: tabelle, Werte: strings.Join(werte, " · ")})
			}
		}
	}
	return zeilen
}
