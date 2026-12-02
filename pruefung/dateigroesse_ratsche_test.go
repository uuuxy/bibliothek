package pruefung_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Ratsche auf höchstens 400 Zeilen je Go-Datei ohne Tests, wie frontend-hygiene-dateigroesse.test.js
// für die Oberfläche. Googles Maßstab ist das Thema, nicht eine Zahl: „files should be focused
// enough that a maintainer can tell which file contains something“ (Best Practices, „Package
// size“). Go braucht für dieselbe Sache mehr Zeilen als die Oberfläche (Fehlerprüfung, SQL im
// Code), daher 400 statt 200.
//
//   - Eine neue Datei über 400 Zeilen ist rot.
//   - Eine Datei aus dem Bestand, die weiter wächst, ist rot: Sie wird nach Thema geteilt, nicht
//     gequetscht.
//   - Wer eine Datei aus dem Bestand kleiner macht, zieht die Zahl nach oder trägt sie aus.
//
// Blind für Themen: Gezählt werden Zeilen samt Kommentaren. Zwei Themen in einer Datei unter der
// Grenze und ein Teilen nach Kennzahl statt nach Thema sind grün; Testdateien zählt sie nicht.
const dateiGrenze = 400

func TestDateigroesse_KeineGoDateiUeberDerGrenze(t *testing.T) {
	wechsleInDieWurzel(t)
	// Der Bestand ist eine Arbeitsliste: Welche Datei ein zweites Thema trägt, steht in docs/OFFEN.md.
	bestand := map[string]int{
		"cmd/altsoftware-altbestand/main.go":               456,
		"internal/api/katalog/listenimport.go":         492,
		"internal/api/lernmittel/lmf_plan.go":          504,
		"internal/api/leser/leser_aendern.go":          695,
		"internal/api/leser/leser_anlegen.go":          421,
		"internal/api/middleware.go":                   430,
		"internal/api/router.go":                       419,
		"internal/api/theke/ausleihe.go":               425,
		"internal/auskunft/blatt.go":                   404,
		"internal/auth/anmelden.go":                    632,
		"internal/katalogdienste/dnb.go":               453,
		"internal/altsoftware/leser.go":                    419,
		"internal/altsoftware/schreiber_bestand.go":        541,
		"internal/altsoftware/schreiber_personen.go":       601,
		"internal/pdf/bescheid.go":                     407,
		"internal/pkg/logger/fehlerstand.go":           466,
		"internal/repository/leser_zusammenfuehren.go": 674,
		"internal/repository/schlagworte_pflege.go":    523,
		"internal/repository/titel_aendern.go":         432,
		"internal/repository/titel_anlegen.go":         424,
		"internal/repository/titel_loeschen.go":        412,
		"internal/service/bestellung_anlegen.go":       424,
		"internal/service/omnibox.go":                  492,
	}
	aktuell := zeilenJeProgrammdatei(leseGoQuellen(t, "."))
	// Nicht-leer-Garantie: Liest der Sammler kaum Dateien, misst er nichts.
	if len(aktuell) < 500 {
		t.Fatalf("nur %d Go-Dateien gezählt — der Sammler greift nicht mehr", len(aktuell))
	}
	neu, gewachsen, veraltet := dateigroesseBefund(aktuell, bestand)
	if len(neu) > 0 {
		t.Errorf("Neue Go-Datei über %d Zeilen:\n  %s\nNach Thema teilen, je Sache eine Datei "+
			"(docs/ARCHITEKTUR.md 2.3).", dateiGrenze, strings.Join(neu, "\n  "))
	}
	if len(gewachsen) > 0 {
		t.Errorf("Eine Datei aus dem Bestand ist weiter gewachsen:\n  %s\nErst nach Thema teilen, dann "+
			"ergänzen; die Ausnahme ist kein Freibrief.", strings.Join(gewachsen, "\n  "))
	}
	if len(veraltet) > 0 {
		t.Errorf("Der Bestand ist überholt:\n  %s\nZahl nachziehen oder austragen: Eine Liste, die "+
			"Erledigtes weiterführt, verliert ihre Aussage.", strings.Join(veraltet, "\n  "))
	}
}

// zeilenJeProgrammdatei zählt die Zeilen jeder Go-Datei ohne Tests. Gezählt wird wie bei `wc -l`;
// eine letzte Zeile ohne Zeilenumbruch zählt mit.
func zeilenJeProgrammdatei(quellen map[string]string) map[string]int {
	zeilen := map[string]int{}
	for pfad, quelle := range quellen {
		if strings.HasSuffix(pfad, "_test.go") {
			continue
		}
		n := strings.Count(quelle, "\n")
		if quelle != "" && !strings.HasSuffix(quelle, "\n") {
			n++
		}
		zeilen[pfad] = n
	}
	return zeilen
}

// dateigroesseBefund hält die gezählten Zeilen gegen Grenze und Bestand, je Liste sortiert.
func dateigroesseBefund(aktuell, bestand map[string]int) (neu, gewachsen, veraltet []string) {
	for pfad, zeilen := range aktuell {
		if _, geduldet := bestand[pfad]; zeilen > dateiGrenze && !geduldet {
			neu = append(neu, fmt.Sprintf("%s (%d)", pfad, zeilen))
		}
	}
	for pfad, erlaubt := range bestand {
		zeilen, gibtEs := aktuell[pfad]
		switch {
		case !gibtEs:
			veraltet = append(veraltet, pfad+" (gibt es nicht mehr)")
		case zeilen > erlaubt:
			gewachsen = append(gewachsen, fmt.Sprintf("%s: %d → %d", pfad, erlaubt, zeilen))
		case zeilen <= dateiGrenze:
			veraltet = append(veraltet, fmt.Sprintf("%s (nur noch %d Zeilen)", pfad, zeilen))
		case zeilen < erlaubt:
			veraltet = append(veraltet, fmt.Sprintf("%s (geschrumpft auf %d, Eintrag sagt %d)", pfad, zeilen, erlaubt))
		}
	}
	sort.Strings(neu)
	sort.Strings(gewachsen)
	sort.Strings(veraltet)
	return neu, gewachsen, veraltet
}

// Gegenprobe am Detektor: das Zählen mit und ohne letzten Zeilenumbruch, Testdateien, die Grenze
// selbst und jede Form, in der ein Eintrag des Bestands nicht mehr stimmt.
func TestDateigroesse_DetektorErkenntDieFormen(t *testing.T) {
	zeilen := func(n int) string { return strings.Repeat("x\n", n) }
	gezaehlt := zeilenJeProgrammdatei(map[string]string{
		"leer.go":              "",
		"ohne_umbruch.go":      "a\nb",
		"mit_umbruch.go":       "a\nb\n",
		"nur_umbrueche.go":     "\n\n",
		"neu_an_der_grenze.go": zeilen(400),
		"neu_darueber.go":      zeilen(401),
		"neu_darueber_test.go": zeilen(999),
		"bestand_gleich.go":    zeilen(450),
		"bestand_gewachsen.go": zeilen(451),
		"bestand_kleiner.go":   zeilen(449),
		"bestand_an_grenze.go": zeilen(400),
	})
	erwartetGezaehlt := map[string]int{
		"leer.go": 0, "ohne_umbruch.go": 2, "mit_umbruch.go": 2, "nur_umbrueche.go": 2,
		"neu_an_der_grenze.go": 400, "neu_darueber.go": 401, "bestand_gleich.go": 450,
		"bestand_gewachsen.go": 451, "bestand_kleiner.go": 449, "bestand_an_grenze.go": 400,
	}
	if diff := cmp.Diff(erwartetGezaehlt, gezaehlt); diff != "" {
		t.Errorf("zeilenJeProgrammdatei (-erwartet +ist):\n%s", diff)
	}
	neu, gewachsen, veraltet := dateigroesseBefund(gezaehlt, map[string]int{
		"bestand_gleich.go": 450, "bestand_gewachsen.go": 450, "bestand_kleiner.go": 450,
		"bestand_an_grenze.go": 450, "bestand_geloescht.go": 450,
	})
	ist := [][]string{neu, gewachsen, veraltet}
	erwartet := [][]string{
		{"neu_darueber.go (401)"},
		{"bestand_gewachsen.go: 450 → 451"},
		{
			"bestand_an_grenze.go (nur noch 400 Zeilen)",
			"bestand_geloescht.go (gibt es nicht mehr)",
			"bestand_kleiner.go (geschrumpft auf 449, Eintrag sagt 450)",
		},
	}
	if diff := cmp.Diff(erwartet, ist); diff != "" {
		t.Errorf("dateigroesseBefund: neu, gewachsen, veraltet (-erwartet +ist):\n%s", diff)
	}
}
