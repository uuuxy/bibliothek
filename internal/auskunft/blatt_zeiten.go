package auskunft

import (
	"strings"
	"time"
)

// dsgvoZeitenOderStrich liefert mehrere Zeitpunkte durch Komma getrennt oder einen Strich, wie
// dsgvoZeitOderStrich für einen. Eigene Datei, weil blatt.go an der Grenze der Dateigröße steht.
func dsgvoZeitenOderStrich(zeiten []time.Time) string {
	texte := make([]string, len(zeiten))
	for i, t := range zeiten {
		texte[i] = dsgvoZeit(t)
	}
	return dsgvoWertOderStrich(strings.Join(texte, ", "))
}
