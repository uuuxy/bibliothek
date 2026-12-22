package katalogdienste

import (
	"regexp"
	"strings"

	"bibliothek/internal/repository"
)

// --- Kandidaten des Schlagwort-Vorschlags beim Bestellen ---

// verarbeiteGenre sammelt Angaben zu Genre und Form aus Tag 655 $a (Vokabular der GND), die
// Gattungsbegriffe. Eine Signatur leitet sich daraus nicht ab: Die Signaturen der
// Schülerbücherei sind die Codes von der bisherigen Bibliothekssoftware am Regal. Die gesammelten Begriffe sind eine Quelle
// des Vorschlags für Schlagworte (stichwoerter): Vorgeschlagen wird nur, was es schon als
// Schlagwort oder Verweis gibt.
func (b *marcBibDaten) verarbeiteGenre(subfelder []marcSubfield) {
	for _, unterFeld := range subfelder {
		if unterFeld.Code == "a" {
			if genre := strings.TrimSpace(unterFeld.Value); genre != "" {
				b.genres = append(b.genres, genre)
			}
		}
	}
}

// verarbeiteFreieWoerter sammelt die Verlagswörter aus Tag 653 $a — alles ohne Vorsatz in
// Klammern. Sie sind ungeprüfter Text und taugen nur als Treffer gegen die eigene Liste.
func (b *marcBibDaten) verarbeiteFreieWoerter(subfelder []marcSubfield) {
	for _, unterFeld := range subfelder {
		wert := strings.TrimSpace(unterFeld.Value)
		if unterFeld.Code == "a" && wert != "" && !strings.HasPrefix(wert, "(") {
			b.freieWoerter = append(b.freieWoerter, wert)
		}
	}
}

// zeitMitJahren trennt ein Zeitschlagwort der Normdatei in Wort und Jahre: „Geschichte 1918-1933",
// „Geschichte 1250 v. Chr.".
var zeitMitJahren = regexp.MustCompile(`^(.*\S) (\d{1,4}( v\. Chr\.)?(-\d{1,4}( v\. Chr\.)?)?)$`)

// verarbeiteNormdaten liest ein Schlagwort der Gemeinsamen Normdatei: Person (600), Körperschaft
// (610, 611), Werk (630), Zeit (648), Sache (650) und Ort (651), jeweils nur mit $2 gnd; andere
// Vokabulare stehen in denselben Feldern. Feld 689 wiederholt dieselben Begriffe als Kette und
// wird nicht gelesen.
//
// Angeboten wird in der Schreibweise der Liste aus der bisherigen Bibliothekssoftware, in der ein Zusatz in spitzen Klammern
// steht: „Kafka, Franz" wird „Kafka <Franz>", „Friedrich" mit „II." und „Preußen, König" wird
// „Friedrich <Preußen, König, II.>", „Geschichte 1918-1933" wird „Geschichte <1918-1933>", der
// Zusatz $g einer Sache oder eines Orts kommt in die Klammer. Gesucht wird unter beiden Formen.
func (b *marcBibDaten) verarbeiteNormdaten(tag string, subfelder []marcSubfield) {
	werte := map[string]string{}
	for _, s := range subfelder {
		if _, da := werte[s.Code]; !da {
			werte[s.Code] = strings.TrimSpace(s.Value)
		}
	}
	a := werte["a"]
	if werte["2"] != "gnd" || a == "" {
		return
	}
	anzeige := a
	switch nach, vor, komma := strings.Cut(a, ", "); {
	case tag == "600" && komma && vor != "":
		anzeige = nach + " <" + vor + ">"
	case tag == "600" && werte["c"] != "":
		zusatz := werte["c"]
		if werte["b"] != "" {
			zusatz += ", " + werte["b"]
		}
		anzeige = a + " <" + zusatz + ">"
	case tag == "648" && zeitMitJahren.MatchString(a):
		teile := zeitMitJahren.FindStringSubmatch(a)
		anzeige = teile[1] + " <" + teile[2] + ">"
	case werte["g"] != "":
		anzeige = a + " <" + werte["g"] + ">"
	}
	formen := []string{anzeige}
	if anzeige != a {
		formen = append(formen, a)
	}
	b.normdaten = append(b.normdaten, repository.Normdatenbegriff{Anzeige: anzeige, Formen: formen})
}

// stichwoerter sind die Kandidaten des Schlagwort-Vorschlags: Gattungsbegriffe und
// Verlagswörter in der Reihenfolge des Satzes.
func (b *marcBibDaten) stichwoerter() []string {
	return append(append([]string{}, b.genres...), b.freieWoerter...)
}
