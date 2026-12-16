package altsoftware

import (
	"fmt"
	"strings"

	"bibliothek/internal/pkg/mitteltopf"
)

// Der Eigentumsvermerk aus der bisherigen Bibliothekssoftware.
//
// Die bisherige Bibliothekssoftware führt das Eigentum je Exemplar als Freitext mit Wertehilfe. Übernommen wird nur ein
// bekannter Vermerk: die feste Liste hier und was der Aufrufer dazu nennt (Vermerkzuordnung). Ein
// Freitext kann alles enthalten, auch einen Personennamen, und ein Wert, den niemand gesehen hat,
// gehört nicht in den Bestand.
//
// Ein eindeutiger Vermerk setzt das Eigentum (buecher_exemplare.eigentum). Die übrigen bleiben
// ohne Zuordnung, bis die Schule sagt, wem diese Bücher gehören; bis dahin gilt für sie die
// Faustregel aus dem Titel. Ihr Wortlaut kommt trotzdem mit, denn die Übernahme läuft einmal.
type vermerkZuordnung struct {
	// Wortlaut ist die Schreibweise, die am Exemplar aufgehoben wird: „land hessen" wird dabei zu
	// „Land Hessen".
	Wortlaut string
	// Eigentum ist mitteltopf.Land, mitteltopf.Schultraeger oder mitteltopf.Spende, leer
	// heißt: keine Zuordnung, es gilt die Faustregel.
	Eigentum string
}

// vermerkeAltsoftware ist die feste Liste, Schlüssel in Kleinschreibung.
var vermerkeAltsoftware = map[string]vermerkZuordnung{
	"land hessen":   {"Land Hessen", mitteltopf.Land},
	"bibliothek":    {"Bibliothek", ""},
	"förderverein":  {"Förderverein", mitteltopf.Spende},
	"dauerleihgabe": {"Dauerleihgabe", ""},
}

// Vermerkzuordnung nennt die Vermerke, die nur eine Schule führt, und ihren Topf: ihren
// Schulträger, ihren Namen. Ein leerer Topf heißt bekannt, aber ohne Zuordnung. Im Programm
// stehen sie nicht, weil sie sagen, welche Schule es ist.
type Vermerkzuordnung map[string]string

// LeseVermerkzuordnung liest Zuordnungen der Form „Vermerk=Topf“ und prüft sie.
func LeseVermerkzuordnung(eintraege []string) (Vermerkzuordnung, error) {
	zuordnung := Vermerkzuordnung{}
	for _, eintrag := range eintraege {
		vermerk, topf, ok := strings.Cut(eintrag, "=")
		vermerk, topf = strings.Join(strings.Fields(vermerk), " "), strings.TrimSpace(topf)
		if !ok || vermerk == "" {
			return nil, fmt.Errorf("-vermerk %q: erwartet „Vermerk=Topf“", eintrag)
		}
		if topf != "" && !mitteltopf.IstGueltig(topf) {
			return nil, fmt.Errorf("-vermerk %q: %w", eintrag, mitteltopf.ErrUngueltig)
		}
		zuordnung[vermerk] = topf
	}
	return zuordnung, nil
}

// zuordnung liefert die Zuordnung eines Vermerks, zuerst aus z, dann aus der festen Liste. bekannt
// ist false, wenn der Vermerk nicht leer ist und in keiner von beiden steht — dann wird nichts
// davon übernommen. Ein leerer Vermerk ist bekannt und ergibt eine leere Zuordnung.
func (z Vermerkzuordnung) zuordnung(vermerk string) (v vermerkZuordnung, bekannt bool) {
	schluessel := vermerkSchluessel(vermerk)
	if schluessel == "" {
		return vermerkZuordnung{}, true
	}
	for wortlaut, topf := range z {
		if vermerkSchluessel(wortlaut) == schluessel {
			return vermerkZuordnung{Wortlaut: wortlaut, Eigentum: topf}, true
		}
	}
	v, bekannt = vermerkeAltsoftware[schluessel]
	return v, bekannt
}

func vermerkSchluessel(vermerk string) string {
	return strings.ToLower(strings.Join(strings.Fields(vermerk), " "))
}

// eigentumsangabe ist, was die bisherige Bibliothekssoftware über das Eigentum eines Exemplars sagt.
type eigentumsangabe struct {
	vermerkZuordnung
	// Bekannt ist falsch bei einem Vermerk, der in keiner Liste steht; von ihm kommt nichts mit.
	Bekannt bool
	// Gespendet heißt: Das Eigentum kommt aus der Erwerbungsart.
	Gespendet bool
}

// eigentumVon liest das Eigentum eines Exemplars: aus dem Vermerk und, wo keiner steht, aus der
// Erwerbungsart. Ein Vermerk geht vor, auch ein unbekannter oder einer ohne Topf: Er nennt den
// Eigentümer, die Erwerbungsart nur, wie das Buch ins Haus kam.
func (ab *Altbestand) eigentumVon(e Exemplar) eigentumsangabe {
	vermerk, bekannt := ab.Vermerke.zuordnung(e.Eigentumsvermerk)
	angabe := eigentumsangabe{vermerkZuordnung: vermerk, Bekannt: bekannt}
	if vermerkSchluessel(e.Eigentumsvermerk) == "" && ab.spenden[e.Erwerbungsart] {
		angabe.Eigentum, angabe.Gespendet = mitteltopf.Spende, true
	}
	return angabe
}

// ZaehleSpenden zählt je Erwerbungsart, die als Spende genannt ist, die Exemplare, die dadurch ihr
// Eigentum bekommen. Eine Nummer ohne Exemplar steht mit 0 da: Sie ist vertippt.
func ZaehleSpenden(ab *Altbestand) []Wertzahl {
	zahlen := make(map[string]int, len(ab.spenden))
	for nummer := range ab.spenden {
		zahlen[nummer] = 0
	}
	for _, e := range ab.Exemplare {
		if ab.eigentumVon(e).Gespendet {
			zahlen[e.Erwerbungsart]++
		}
	}
	return nachHaeufigkeit(zahlen)
}

// ZaehleUnbekannteVermerke zählt die Exemplare, deren Vermerk nicht mitkommt.
func ZaehleUnbekannteVermerke(ab *Altbestand) int {
	unbekannt := 0
	for _, e := range ab.Exemplare {
		if _, bekannt := ab.Vermerke.zuordnung(e.Eigentumsvermerk); !bekannt {
			unbekannt++
		}
	}
	return unbekannt
}
