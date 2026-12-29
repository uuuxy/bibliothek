package katalogdienste

import "strings"

// verarbeiteSprache liest die Sprachen des Textes aus Tag 041 $a. Die Sprache der Vorlage einer
// Übersetzung ($h) zählt nicht: In ihr steht das Buch nicht im Regal.
func (b *marcBibDaten) verarbeiteSprache(subfelder []marcSubfield) {
	for _, unterFeld := range subfelder {
		if unterFeld.Code == "a" {
			b.sprachcodes = append(b.sprachcodes, unterFeld.Value)
		}
	}
}

// verarbeiteReihe liest die Reihe aus Tag 490 $a, die erste, wenn der Satz mehrere nennt; die Bandzählung
// ($v) bleibt weg.
func (b *marcBibDaten) verarbeiteReihe(subfelder []marcSubfield) {
	for _, unterFeld := range subfelder {
		if unterFeld.Code == "a" && b.reihe == "" {
			b.reihe = ohneKlammerUmAlles(strings.Trim(unterFeld.Value, ":;,/ "))
		}
	}
}

// ohneKlammerUmAlles nimmt die eckige Klammer um den ganzen Namen weg, mit der die DNB kennzeichnet, was
// nicht im Buch steht („[Fischer-Taschenbücher]“). Eine um einen Teil bleibt, sonst stünde eine halbe da
// („[Ullstein-Bücher] Ullstein-Buch“).
func ohneKlammerUmAlles(reihe string) string {
	innen, auf := strings.CutPrefix(reihe, "[")
	innen, zu := strings.CutSuffix(innen, "]")
	if !auf || !zu || strings.ContainsAny(innen, "[]") {
		return reihe
	}
	return strings.TrimSpace(innen)
}

// reiheOhneVerlag ist die Reihe, wenn sie mehr nennt als den Verlag: „Carlsen“ von Carlsen ist die
// Zählung seiner Taschenbücher.
func (b *marcBibDaten) reiheOhneVerlag() string {
	if strings.EqualFold(b.reihe, b.verlag) {
		return ""
	}
	return b.reihe
}
