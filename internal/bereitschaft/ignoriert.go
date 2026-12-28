package bereitschaft

import (
	"slices"
	"time"
)

// Ignorierung hält fest, seit wann ein Bereich ignoriert wird und auf welcher Stufe er dabei stand.
type Ignorierung struct {
	Seit  time.Time `json:"seit"`
	Stufe string    `json:"stufe"`
}

// Ignorierte nennt je Bereich, den die Schule kennt und so lassen will, seine Ignorierung. Geprüft
// und gezeigt wird er weiter; er zählt nur nicht als offen und löst keine Alarm-Mail aus.
type Ignorierte map[string]Ignorierung

// Seit liefert, seit wann ein Bereich ignoriert wird, der jetzt auf dieser Stufe steht, sonst nil.
// Wurde aus der Warnung ein kritischer Befund, gilt das Ignorieren nicht: Ihn hat beim Klick
// niemand gesehen.
func (i Ignorierte) Seit(bereich, stufe string) *time.Time {
	eintrag, ok := i[bereich]
	if !ok || stufe == StufeOK || (stufe == StufeKritisch && eintrag.Stufe != StufeKritisch) {
		return nil
	}
	return &eintrag.Seit
}

// Erledigte nennt die ignorierten Bereiche, die nichts mehr zu melden haben. Ihr Ignorieren endet
// damit: Was behoben war und wiederkommt, ist ein neuer Mangel, und der soll sich melden.
func (i Ignorierte) Erledigte(befunde []Befund) []string {
	var erledigt []string
	for bereich := range i {
		if !slices.ContainsFunc(befunde, func(b Befund) bool { return b.Bereich == bereich && b.Stufe != StufeOK }) {
			erledigt = append(erledigt, bereich)
		}
	}
	slices.Sort(erledigt)
	return erledigt
}

// NichtIgnorierte lässt die ignorierten Befunde weg.
func NichtIgnorierte(befunde []Befund) []Befund {
	return slices.DeleteFunc(slices.Clone(befunde), func(b Befund) bool { return b.IgnoriertSeit != nil })
}

// IstBereich sagt, ob die Selbstprüfung einen Bereich dieses Namens hat. Die Fehler im Log sind
// keiner: Ein Programmfehler lässt sich nicht ignorieren.
func IstBereich(name string) bool {
	return slices.ContainsFunc(Pruefe(Lage{}), func(b Befund) bool { return b.Bereich == name })
}
