package repository

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Aussonderungs-Paritäts-Gate: Wer ein Exemplar aussondert, muss es auch unausleihbar machen.
//
// `ist_ausgesondert` und `ist_ausleihbar` sind zwei Spalten für einen Zustand. Setzt ein Weg
// nur `ist_ausgesondert = true`, bleibt das Exemplar "ausleihbar" zurück. Schaden richtet das
// nur deshalb nicht an, weil jeder heutige Leser beide Spalten prüft. Diese Art Übereinstimmung
// hält nichts: Der erste Leser, der nur `ist_ausleihbar` abfragt, verleiht ein ausgesondertes
// Exemplar, und niemand sieht es kommen.
//
// Das Gate liest die SQL-Anweisungen lexikalisch. Die Gegenrichtung (`ist_ausgesondert = false`
// beim Zurückholen eines Fundes) ist ausdrücklich nicht gemeint — dort gehört `ist_ausleihbar =
// true` dazu, und das prüft der zweite Fall.
func TestAussonderungSetztBeideSpalten(t *testing.T) {
	// Anweisungen, die buecher_exemplare anfassen — grob am UPDATE-Schlüsselwort
	// aufgetrennt, damit jede Anweisung für sich beurteilt wird. Auch mit Kürzel der Tabelle: So
	// schreibt der Abschluss einer Inventur (UPDATE buecher_exemplare e SET …).
	anweisung := regexp.MustCompile(`(?is)UPDATE\s+buecher_exemplare(?:\s+(?:AS\s+)?\w+)?\s+SET\s+(.*?)(?:WHERE|RETURNING|` + "`" + `)`)

	geprueft := 0
	for _, pfad := range goDateien(t) {
		roh, err := os.ReadFile(pfad)
		if err != nil {
			t.Fatalf("%s lesen: %v", pfad, err)
		}
		for _, m := range anweisung.FindAllStringSubmatch(string(roh), -1) {
			satz := m[1]
			switch {
			case strings.Contains(satz, "ist_ausgesondert = true"):
				geprueft++
				if !strings.Contains(satz, "ist_ausleihbar = false") {
					t.Errorf("%s: sondert aus (ist_ausgesondert = true), setzt aber ist_ausleihbar nicht auf false:\n    %s",
						pfad, einzeilig(satz))
				}
			case strings.Contains(satz, "ist_ausgesondert = false"):
				geprueft++
				if !strings.Contains(satz, "ist_ausleihbar = true") {
					t.Errorf("%s: holt ein Exemplar zurück (ist_ausgesondert = false), macht es aber nicht wieder ausleihbar:\n    %s",
						pfad, einzeilig(satz))
				}
			}
		}
	}

	// Gegenprobe am Detektor: Findet er gar nichts, prüft er auch nichts.
	if geprueft < 4 {
		t.Fatalf("nur %d Aussonderungs-Anweisungen gefunden — der Detektor greift ins Leere", geprueft)
	}
}

// Der Bewegungsstempel läuft nie rückwärts (docs/invarianten.md): Wer letzte_bewegung_am setzt,
// nimmt sqlStempelJetzt oder sqlStempelVor. Ein rohes CURRENT_TIMESTAMP ist der Beginn der
// Transaktion und setzt den Stempel zurück, wenn sie vor der letzten Bewegung begann; der Trigger
// greift dann nicht, weil der Schreiber den Stempel selbst gesetzt hat.
func TestBewegungsstempelNurUeberSQLStempel(t *testing.T) {
	zuweisung := regexp.MustCompile(`letzte_bewegung_am\s*=\s*([^\n]{0,40})`)
	ueberStempel := regexp.MustCompile("^[`\"]\\s*\\+\\s*sqlStempel(?:Vor|Jetzt)\\b")

	geprueft := 0
	for _, pfad := range goDateien(t) {
		roh, err := os.ReadFile(pfad)
		if err != nil {
			t.Fatalf("%s lesen: %v", pfad, err)
		}
		for _, m := range zuweisung.FindAllStringSubmatch(string(roh), -1) {
			geprueft++
			if !ueberStempel.MatchString(m[1]) {
				t.Errorf("%s: setzt letzte_bewegung_am ohne sqlStempelJetzt oder sqlStempelVor: %s", pfad, einzeilig(m[0]))
			}
		}
	}
	if geprueft < 6 {
		t.Fatalf("nur %d Zuweisungen an letzte_bewegung_am gefunden — der Detektor greift ins Leere", geprueft)
	}
}

// goDateien liefert alle Go-Quellen des Baums (ohne Tests): Ein Aussonderungsweg außerhalb
// von internal/repository/ fiele sonst nicht auf.
func goDateien(t *testing.T) []string {
	t.Helper()
	var aus []string
	wurzel := filepath.Join("..", "..")
	err := filepath.Walk(wurzel, func(pfad string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == "node_modules" || info.Name() == ".git" || info.Name() == "frontend" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(pfad, ".go") && !strings.HasSuffix(pfad, "_test.go") {
			aus = append(aus, pfad)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Baum durchlaufen: %v", err)
	}
	return aus
}

func einzeilig(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
