package katalogdienste

import (
	"regexp"
	"slices"
	"strings"
)

// warengruppeSchulbuch ist im Schlüssel des Buchhandels „Schule, Lernen/Schulbücher Allgemeinbildende
// Schulen“.
const warengruppeSchulbuch = "81"

// vlbWarengruppe liest die Warengruppe aus 653 $a: „(VLB-WN)1810: Hardcover, Softcover / Schule,
// Lernen/…“. Die erste Ziffer nennt die Form des Buchs, die beiden danach die Gruppe.
var vlbWarengruppe = regexp.MustCompile(`^\(VLB-WN\)\d(\d{2})\d`)

// verarbeiteSachgruppe merkt sich aus Tag 082 $a die Sachgruppe S der DNB, „Schulbücher“.
func (b *marcBibDaten) verarbeiteSachgruppe(subfelder []marcSubfield) {
	for _, unterFeld := range subfelder {
		if unterFeld.Code == "a" && strings.TrimSpace(unterFeld.Value) == "S" {
			b.sachgruppeSchulbuch = true
		}
	}
}

// verarbeiteWarengruppe sammelt die Warengruppen des Buchhandels aus Tag 653 $a.
func (b *marcBibDaten) verarbeiteWarengruppe(subfelder []marcSubfield) {
	for _, unterFeld := range subfelder {
		if teile := vlbWarengruppe.FindStringSubmatch(strings.TrimSpace(unterFeld.Value)); unterFeld.Code == "a" && teile != nil {
			b.warengruppen = append(b.warengruppen, teile[1])
		}
	}
}

// istSchulbuch sagt, ob der Satz ein Schulbuch beschreibt. Die Sachgruppe S allein genügt nicht: Sie
// tragen auch Lernhilfen, Lektüreschlüssel und Material für Lehrkräfte. Nennt der Satz eine
// Warengruppe, muss deshalb die der Schulbücher dabei sein.
func (b *marcBibDaten) istSchulbuch() bool {
	return b.sachgruppeSchulbuch &&
		(len(b.warengruppen) == 0 || slices.Contains(b.warengruppen, warengruppeSchulbuch))
}
