package altsoftware

import (
	"slices"
	"strings"
)

// Die Hinweise am Exemplar. Altsoftware führt drei Texte: Rückgabehinweis und Ausleihtext, die es an der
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

// hinweisregel sagt, welche Hinweise mitkommen. Ein Hinweis ist Freitext und kann eine Person nennen,
// und die Notiz liest auch eine Hilfskraft. Ohne die Angabe dessen, der das Paket baut, kommt deshalb
// keiner mit.
type hinweisregel struct {
	Mitnehmen bool
	// Ausgenommen sind Textstellen: Ein Hinweis, der eine davon enthält, kommt nicht mit.
	Ausgenommen []string
}

// hinweisVon ist der Hinweis, mit dem ein Exemplar ankommt. ausgenommen meldet, dass einer seiner
// Texte nicht mitkommt.
func (r hinweisregel) hinweisVon(e Exemplar) (text string, ausgenommen bool) {
	if !r.Mitnehmen {
		return "", false
	}
	var behalten []string
	for _, h := range e.Hinweise {
		if r.nimmtAus(h) {
			ausgenommen = true
			continue
		}
		behalten = append(behalten, h)
	}
	return strings.Join(ohneWiederholung(behalten), "; "), ausgenommen
}

func (r hinweisregel) nimmtAus(hinweis string) bool {
	klein := strings.ToLower(hinweis)
	for _, stelle := range r.Ausgenommen {
		if strings.Contains(klein, strings.ToLower(stelle)) {
			return true
		}
	}
	return false
}

// ohneWiederholung nimmt heraus, was ganz in einem anderen der Texte steht: Altsoftware führt denselben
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

// HinweisBilanz zählt, was von den Hinweisen ankäme. Wer die Liste liest, sieht, welcher eine Person
// nennt, und nimmt ihn mit -kein-hinweis aus.
type HinweisBilanz struct {
	InAltsoftware   int        // Exemplare, die in Altsoftware einen Hinweis tragen
	Exemplare   int        // davon mit Hinweis angekommen
	Ausgenommen int        // davon mit einem Text, der nicht mitkommt
	Texte       []Wertzahl // je Hinweis die Exemplare
}

// ZaehleHinweise rechnet die HinweisBilanz aus dem gelesenen Altbestand.
func ZaehleHinweise(ab *Altbestand) HinweisBilanz {
	var b HinweisBilanz
	texte := map[string]int{}
	for _, e := range ab.Exemplare {
		if len(e.Hinweise) == 0 {
			continue
		}
		b.InAltsoftware++
		hinweis, ausgenommen := ab.hinweise.hinweisVon(e)
		if hinweis != "" {
			b.Exemplare++
			texte[hinweis]++
		}
		if ausgenommen {
			b.Ausgenommen++
		}
	}
	b.Texte = nachHaeufigkeit(texte)
	return b
}
