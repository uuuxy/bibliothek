package altsoftware

import (
	"regexp"
	"strconv"
	"strings"
)

// klassenMuster zerlegt eine Altsoftware-Klassenbezeichnung: führende Ziffern = Jahrgang,
// Rest = Zweig und Zug ("07H1" → 7, "H1"; "12T3" → 12, "T3"). Dieselbe Auslegung wie im
// Versetzungslauf (internal/repository/schuljahreswechsel.go: substring(klasse from '^\d+')).
var klassenMuster = regexp.MustCompile(`^(\d+)(.*)$`)

// abschlussJahrgang liefert den Jahrgang, nach dem ein Zweig die Schule verlässt. Die Regel ist
// dieselbe wie im Versetzungslauf (repository.AbschlussklasseSQL); liefen beide auseinander,
// hätte ein übernommener Schüler ein anderes Abgangsjahr als nach dem ersten Schuljahreswechsel.
//
//	H  Hauptschulzweig    → 9
//	R  Realschulzweig     → 10
//	G  Gymnasialzweig     → 13
//	T  Sekundarstufe II   → 13
//	F  Förderstufe        → 13 (siehe unten)
//
// Von der Förderstufe (Jahrgang 5–6) geht es erst danach in einen der drei Zweige; angesetzt
// wird der längste Weg. Als Abgänger markieren den Schüler Versetzung und LUSD-Import mit dem
// tatsächlichen Jahr; ein zu später Wert kostet also nichts, ein zu früher stünde falsch in der
// Akte.
func abschlussJahrgang(zweigUndZug string) (int, bool) {
	rest := strings.ToUpper(strings.TrimSpace(zweigUndZug))
	if rest == "" {
		return 0, false
	}
	// Nur der erste Buchstabe ist der Zweig; was dahinter steht, ist der Zug
	// ("H1" → Hauptschulzweig, Zug 1). []rune, damit ein Umlaut nicht zerschnitten wird.
	switch []rune(rest)[0] {
	case 'H':
		return 9, true
	case 'R':
		return 10, true
	case 'G', 'T', 'F':
		return 13, true
	}
	return 0, false
}

// abgaengerJahr rechnet aus, in welchem Kalenderjahr ein Schüler die Schule verlässt.
//
// schuljahrEnde ist das Jahr, in dem das laufende Schuljahr endet (Schuljahr 2026/27 → 2027).
// Ein Siebtklässler im Hauptschulzweig verlässt die Schule nach Jahrgang 9, also zwei Schuljahre
// später.
//
// Zweiter Rückgabewert ist false, wenn die Klassenbezeichnung nichts hergibt (kein
// Jahrgang, unbekannter Zweig). Dann erfindet diese Funktion keinen Wert: Was an seine
// Stelle tritt, hängt an der Gruppe und steht beim Aufrufer (personenlauf.abgangsjahr —
// „Abgegangen", „Im Ausland"); ein Schüler einer gewöhnlichen Klasse ohne Jahrgang wird
// nicht übernommen und steht als Fehler im Protokoll.
func abgaengerJahr(klasse string, schuljahrEnde int) (int, bool) {
	treffer := klassenMuster.FindStringSubmatch(strings.TrimSpace(klasse))
	if treffer == nil {
		return 0, false
	}
	jahrgang, err := strconv.Atoi(treffer[1])
	if err != nil || jahrgang <= 0 {
		return 0, false
	}
	abschluss, ok := abschlussJahrgang(treffer[2])
	if !ok {
		return 0, false
	}

	verbleibend := abschluss - jahrgang
	if verbleibend < 0 {
		// Jemand steht über seinem Abschlussjahrgang (Wiederholer in 10H, Datenfehler).
		// Dann ist er am Ende dieses Schuljahres dran, nicht in der Vergangenheit.
		verbleibend = 0
	}
	return schuljahrEnde + verbleibend, true
}

// istAbschlussklasse sagt, ob eine Klasse am Ende dieses Schuljahres abgeht, wie es der
// Versetzungslauf festlegt (repository.AbschlussklasseSQL).
func istAbschlussklasse(klasse string) bool {
	treffer := klassenMuster.FindStringSubmatch(strings.TrimSpace(klasse))
	if treffer == nil {
		return false
	}
	jahrgang, err := strconv.Atoi(treffer[1])
	if err != nil {
		return false
	}
	abschluss, ok := abschlussJahrgang(treffer[2])
	return ok && jahrgang >= abschluss
}
