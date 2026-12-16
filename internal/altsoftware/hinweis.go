package altsoftware

import (
	"slices"
	"strings"
)

// Die Hinweise am Exemplar. Die bisherige Bibliothekssoftware führt drei Texte: Rückgabehinweis und Ausleihtext, die es an der
// Theke zeigt („1 CD“, „Lösungsheft im Buch“), und die Bemerkung; dazu einen Rückgabehinweis am Titel,
// der für jedes seiner Exemplare gilt. Sie kommen in die Notiz des Exemplars
// (buecher_exemplare.zustand_notiz). Die Notiz leert das Programm, wenn ein gesperrtes oder verlorenes
// Exemplar zurückkehrt; der Wortlaut steht deshalb auch bei den Angaben zur Herkunft.

// hinweiseAus liest die Hinweise eines Exemplars in der Reihenfolge, in der sie in der Notiz stehen.
func hinweiseAus(z map[string]string) []string {
	var hinweise []string
	for _, spalte := range []string{"Rückgabehinweis", "AusleihText", "Bemerkung"} {
		if text := strings.Join(strings.Fields(z[spalte]), " "); text != "" {
			hinweise = append(hinweise, text)
		}
	}
	return hinweise
}

// verteileTitelhinweise hängt den Hinweis eines Titels an jedes seiner Exemplare, hinter dessen
// eigene: Am Titel führt das Programm keine Notiz.
func verteileTitelhinweise(titel []Titel, exemplare []Exemplar) {
	hinweise := make(map[string]string)
	for _, t := range titel {
		if t.Hinweis != "" {
			hinweise[t.ID] = t.Hinweis
		}
	}
	for i, e := range exemplare {
		if hinweis := hinweise[e.TitelID]; hinweis != "" {
			exemplare[i].Hinweise = append(slices.Clone(e.Hinweise), hinweis)
		}
	}
}

// hinweisVon ist der Hinweis, mit dem ein Exemplar ankommt.
func hinweisVon(e Exemplar) string {
	return strings.Join(ohneWiederholung(e.Hinweise), "; ")
}

// ohneWiederholung nimmt heraus, was ganz in einem anderen der Texte steht: die bisherige Bibliothekssoftware führt denselben
// Hinweis für Ausleihe und Rückgabe meist zweimal („1 CD“ und „1 CD hinten im Buch“).
func ohneWiederholung(texte []string) []string {
	var behalten []string
	for i := range texte {
		if !stehtInAnderem(texte, i) {
			behalten = append(behalten, texte[i])
		}
	}
	return behalten
}

// stehtInAnderem meldet, ob der Text in einem anderen der Liste enthalten ist; von zwei gleichen gilt
// das nur für den zweiten.
func stehtInAnderem(texte []string, i int) bool {
	text := strings.ToLower(texte[i])
	for j := range texte {
		anderer := strings.ToLower(texte[j])
		if j != i && strings.Contains(anderer, text) && (anderer != text || j < i) {
			return true
		}
	}
	return false
}

// notizAus verbindet den Grund des Zustands mit dem Hinweis.
func notizAus(zustand, hinweis string) string {
	if zustand == "" || hinweis == "" {
		return zustand + hinweis
	}
	return zustand + "; " + hinweis
}

// HinweisBilanz zählt die Hinweise, die am Exemplar ankämen.
type HinweisBilanz struct {
	Exemplare int        // Exemplare mit Hinweis
	Texte     []Wertzahl // je Hinweis die Exemplare
}

// ZaehleHinweise rechnet die HinweisBilanz aus dem gelesenen Altbestand.
func ZaehleHinweise(ab *Altbestand) HinweisBilanz {
	var b HinweisBilanz
	texte := map[string]int{}
	for _, e := range ab.Exemplare {
		if hinweis := hinweisVon(e); hinweis != "" {
			b.Exemplare++
			texte[hinweis]++
		}
	}
	b.Texte = nachHaeufigkeit(texte)
	return b
}
