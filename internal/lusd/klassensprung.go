package lusd

import (
	"sort"

	"bibliothek/internal/repository"
)

// Klassensprung: Trifft eine Zeile über den Namen allein einen Bestandsschüler, dessen Klasse
// mehr als einen Jahrgang entfernt ist, ordnet der Import sie nicht selbst zu. Im Modus Nur Name
// ist das jeder Namenstreffer, im Modus Name + Geburtsdatum die Rückfallstufe für den Bestand
// ohne Datum (ordneUeberNamenZu). Das Paar steht unter „Vermutlich dieselbe Person“, nie
// vorangekreuzt; ohne Bestätigung wird die Zeile neu angelegt.

// istKlassenSprung sagt, ob zwischen zwei Klassen mehr als ein Jahrgang liegt: Ein Jahrgang
// vor ist die Versetzung, einer zurück die Wiederholung nach der Versetzung im Programm. Ohne
// Jahrgang auf einer Seite (Q1, ABG) gilt es nicht als Sprung.
func istKlassenSprung(alt, neu string) bool {
	ja, _, okAlt := repository.AbschlussJahrgang(alt)
	jn, _, okNeu := repository.AbschlussJahrgang(neu)
	return okAlt && okNeu && (jn-ja > 1 || ja-jn > 1)
}

// meldeKlassenSprung: Gleicher Name bei einem Klassensprung ist eher ein anderes Kind, etwa ein
// neuer Fünftklässler und ein Gegangener aus der 10. Die Zeile wird Neuzugang, das Paar steht zur
// Entscheidung (klassenSprungPaare); der Bestandsschüler gilt als nicht im Export gesehen.
func (l *klassifizierungsLauf) meldeKlassenSprung(i int, zeile Zeile, s *bestandsSchueler) {
	l.vorschau.Neuzugaenge = append(l.vorschau.Neuzugaenge, vorschauAusZeile(zeile.zeilenKennung(), zeile, "", zeile.Klasse))
	l.z.neuZeilen = append(l.z.neuZeilen, i)
	l.z.klassenSprung = append(l.z.klassenSprung, paarKandidat{zeile: i, s: s,
		grund: "gleicher Name, aber mehr als ein Jahrgang zwischen den Klassen"})
}

// klassenSprungPaare ergänzt die Paare der Vorschau um die Klassensprünge, nach Zeile geordnet.
// Eine Zeile oder ein Bestandsschüler, die schon in einem Paar stehen oder zugeordnet sind,
// bleiben draußen: Jede Zeile und jeder Datensatz steht in höchstens einem Paar.
func klassenSprungPaare(datei Datei, z Zuordnung, paare []VorschauUmbenennung) []VorschauUmbenennung {
	zeileBelegt, schuelerBelegt := map[int]bool{}, map[string]bool{}
	for _, p := range paare {
		zeileBelegt[p.Zeile], schuelerBelegt[p.SchuelerID] = true, true
	}
	for _, id := range z.zielID {
		schuelerBelegt[id] = true
	}
	for _, k := range z.klassenSprung {
		nr := datei.Zeilen[k.zeile].Nr
		if zeileBelegt[nr] || schuelerBelegt[k.s.ID] {
			continue
		}
		zeileBelegt[nr], schuelerBelegt[k.s.ID] = true, true
		paare = append(paare, vorschauAusKandidat(datei, k))
	}
	sort.SliceStable(paare, func(a, b int) bool { return paare[a].Zeile < paare[b].Zeile })
	return paare
}
