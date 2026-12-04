package service

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"bibliothek/internal/lusd"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// Die Reihenfolge, mit der ein neuer LMF-Plan beginnt, und was die Tür dazu über einen Plan
// fragt: welche Klassen seine Art auslässt, ob er vorbei ist, welcher Vermerk vorbelegt wird.
// Den Rahmen eines neuen Plans rechnet lmf_plan_vorgabe.go.

// Woher die Reihenfolge eines neuen Plans kommt. Die Werte stehen in der Antwort an den Planer.
const (
	lmfPlanQuelleVorjahr = "vorjahr"
	lmfPlanQuelleRegel   = "regel"
)

// LMFPlanReihenfolge ist die Reihenfolge, mit der ein neuer Plan beginnt: die Zeilen und die
// Klassen, die draußen bleiben.
type LMFPlanReihenfolge struct {
	// Quelle nennt, woher sie kommt: aus dem letzten Plan der Art oder aus der Regel.
	Quelle      string
	Zeilen      []repository.LMFPlanZeile
	Ausgelassen []string
}

// IstAusgelassenImLMFPlan ist die eine Regel, welche Klasse nicht in den Plan einer Art gehört. Der
// Büchertausch lässt die Oberstufe aus, sie organisiert sich selbst; die Ausgabe nach den
// Ferien alles außer den Eingangsjahrgängen, nur die neu gebildeten Klassen bekommen Bücher.
// Der Vorschlag und die Liste „bleiben draußen" des Planers fragen sie hier.
func IstAusgelassenImLMFPlan(art string, eingang []int, k repository.KlasseImPlan) bool {
	if art == repository.LMFTerminAusgabe {
		return !slices.Contains(eingang, k.Jahrgang)
	}
	return k.Oberstufe
}

// LMFPlanReihenfolgeVorgabe baut die Reihenfolge, mit der ein neuer Plan beginnt: das Vorjahr,
// wenn es eines gibt, ergänzt um Klassen, die inzwischen neu sind, jede hinter ihrem Jahrgang
// (lmfPlanNachbarZeile); sonst die Regel. Klassen ohne Schüler fallen aus dem Vorjahr heraus,
// wie beim Abgleich nach dem Import (zeileMitSchuelern); kommt eine „7G6" wieder, setzt der
// Abgleich sie hinter ihren Jahrgang. Beim Ausgabe-Plan kommen nur die Eingangsjahrgänge in die
// Reihenfolge, alle anderen Klassen stehen unter den ausgelassenen.
func LMFPlanReihenfolgeVorgabe(art string, eingang []int, vorjahr bool, stand repository.LMFPlanStand, klassen []repository.KlasseImPlan) LMFPlanReihenfolge {
	v := LMFPlanReihenfolge{Quelle: lmfPlanQuelleRegel, Zeilen: []repository.LMFPlanZeile{}, Ausgelassen: []string{}}
	bekannt := map[string]bool{}
	if vorjahr {
		v.Quelle = lmfPlanQuelleVorjahr
		v.uebernehmeVorjahr(stand, klassen, bekannt)
	}
	for _, k := range klassen {
		if bekannt[lusd.KlassenSchluessel(k.Name)] {
			continue
		}
		if IstAusgelassenImLMFPlan(art, eingang, k) {
			v.Ausgelassen = append(v.Ausgelassen, k.Name)
			continue
		}
		v.fuegeKlasseEin(k.Name)
	}
	if v.Quelle == lmfPlanQuelleRegel {
		// Die zwei Zeilen ohne Klasse, mit denen die Pläne der Schule enden: wer nicht dran war,
		// und dann das Aufräumen. Das Vorjahr bringt sie von selbst mit; die Regel setzt sie,
		// damit der erste Plan aussieht wie der der Schule.
		v.Zeilen = append(v.Zeilen,
			repository.LMFPlanZeile{Klassen: []string{}, Vermerk: "Nachzügler"},
			repository.LMFPlanZeile{Klassen: []string{}, Vermerk: "Aufräumen"})
	}
	return v
}

// fuegeKlasseEin gibt einer neuen Klasse eine eigene Zeile. Nach der Regel kommt sie ans Ende,
// in die Reihenfolge des Vorjahrs dorthin, wo der Planer sie im laufenden Plan hinsetzt: hinter
// „Aufräumen" wäre sie zuletzt dran.
func (v *LMFPlanReihenfolge) fuegeKlasseEin(klasse string) {
	zeile := repository.LMFPlanZeile{Klassen: []string{klasse}}
	if v.Quelle != lmfPlanQuelleVorjahr {
		v.Zeilen = append(v.Zeilen, zeile)
		return
	}
	v.Zeilen = slices.Insert(v.Zeilen, lmfPlanNachbarZeile(v.Zeilen, klasse)+1, zeile)
}

// lmfPlanKlassenMuster liest Jahrgang und Zweig wie klassenTeile im Planer
// (lmfplanZeilen.js). Die Klasse der Leerzeichen ist die von `\s` in JavaScript, das mehr
// Zeichen kennt als `\s` in Go, etwa das geschützte Leerzeichen.
var lmfPlanKlassenMuster = regexp.MustCompile(`^[\t\n\v\f\r\x{FEFF}\pZ]*0*(\d{1,2})[\t\n\v\f\r\x{FEFF}\pZ]*([A-Za-z]*)`)

// lmfPlanNachbarZeile ist die Zeile, hinter die eine neue Klasse gehört, wie nachbarZeile im
// Planer: hinter die letzte Klasse desselben Jahrgangs und Zweigs, sonst des Jahrgangs, sonst
// hinter die letzte Klasse überhaupt, also vor die Zeilen ohne Klasse am Schluss. -1 heißt: an
// den Anfang. Beide Seiten prüfen dieselben Fälle (lmfplanZeilen.faelle.json).
func lmfPlanNachbarZeile(zeilen []repository.LMFPlanZeile, klasse string) int {
	jahrgang, zweig, mitJahrgang := lmfPlanKlassenTeile(klasse)
	gleicherZweig, gleicherJahrgang, mitKlasse := -1, -1, -1
	for i, z := range zeilen {
		for _, k := range z.Klassen {
			mitKlasse = i
			j, zw, ok := lmfPlanKlassenTeile(k)
			if !mitJahrgang || !ok || j != jahrgang {
				continue
			}
			gleicherJahrgang = i
			if zw == zweig {
				gleicherZweig = i
			}
		}
	}
	switch {
	case gleicherZweig >= 0:
		return gleicherZweig
	case gleicherJahrgang >= 0:
		return gleicherJahrgang
	}
	return mitKlasse
}

// lmfPlanKlassenTeile liest Jahrgang und Zweig einer Klasse: „06F4" ist Jahrgang 6, Zweig F.
// Ohne Jahrgangszahl („ET1") ist ok falsch.
func lmfPlanKlassenTeile(klasse string) (jahrgang int, zweig string, ok bool) {
	m := lmfPlanKlassenMuster.FindStringSubmatch(klasse)
	if m == nil {
		return 0, "", false
	}
	jahrgang, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, "", false
	}
	return jahrgang, strings.ToUpper(m[2]), true
}

// IstLMFPlanVorbei sagt, ob der letzte Platz des Plans vor dem heutigen Kalendertag der Schule
// liegt; bei einem Plan ohne Zeilen zählt sein erster Tag. Der Planer bietet dann den nächsten
// Plan an.
func IstLMFPlanVorbei(stand repository.LMFPlanStand, jetzt time.Time) bool {
	letzter := stand.Plan.ErsterTag
	for _, z := range stand.Zeilen {
		if z.Datum > letzter {
			letzter = z.Datum
		}
	}
	heute := jetzt.In(schulzeit.Zone()).Format(time.DateOnly)
	return letzter < heute
}

// uebernehmeVorjahr setzt Zeilen und ausgelassene Klassen des Vorjahrs ein, ohne Datum, Stunde
// und „fest"; Klassen ohne Schüler fallen heraus (zeileMitSchuelern). Jede übernommene Klasse
// steht danach in bekannt.
func (v *LMFPlanReihenfolge) uebernehmeVorjahr(stand repository.LMFPlanStand, klassen []repository.KlasseImPlan, bekannt map[string]bool) {
	mitSchuelern := lmfPlanKlassenMitSchuelern(klassen)
	for _, z := range stand.Zeilen {
		z, _, bleibt := zeileMitSchuelern(repository.LMFPlanZeile{Klassen: z.Klassen, Vermerk: z.Vermerk}, mitSchuelern)
		if !bleibt {
			continue
		}
		v.Zeilen = append(v.Zeilen, z)
		for _, k := range z.Klassen {
			bekannt[lusd.KlassenSchluessel(k)] = true
		}
	}
	v.Ausgelassen = append(v.Ausgelassen, stand.Ausgelassen...)
	for _, k := range stand.Ausgelassen {
		bekannt[lusd.KlassenSchluessel(k)] = true
	}
}

// lmfPlanVermerkNurRueckgabe ist der Text, den der Vorschlag Zeilen voranstellt, deren Klassen
// vor den Ferien nur abgeben: Abschlussklassen und Klassen, die neu gebildet werden.
const lmfPlanVermerkNurRueckgabe = "nur Rückgabe"

// BelegeVermerkNurRueckgabeVor belegt den Vermerk der Zeilen vor, in denen jede Klasse nur
// abgibt, außer der Vermerk aus dem Vorjahr sagt es schon. Danach gehört der Text der
// Bibliothek: Sie kann ihn ändern oder löschen, nichts rechnet ihn nach.
func BelegeVermerkNurRueckgabeVor(zeilen []repository.LMFPlanZeile, nurRueckgabe []string) {
	ist := map[string]bool{}
	for _, k := range nurRueckgabe {
		ist[repository.KlassenSchluessel(k)] = true
	}
	for i := range zeilen {
		z := &zeilen[i]
		if len(z.Klassen) == 0 || strings.Contains(strings.ToLower(z.Vermerk), strings.ToLower(lmfPlanVermerkNurRueckgabe)) {
			continue
		}
		alle := true
		for _, k := range z.Klassen {
			if !ist[repository.KlassenSchluessel(k)] {
				alle = false
				break
			}
		}
		if !alle {
			continue
		}
		if z.Vermerk == "" {
			z.Vermerk = lmfPlanVermerkNurRueckgabe
		} else {
			z.Vermerk = lmfPlanVermerkNurRueckgabe + " · " + z.Vermerk
		}
	}
}
