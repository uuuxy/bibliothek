package pruefung_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Sperre der Ehemaligen: ein Präfix, eine Uhr. Der Pfad der Rückkehrer im LUSD-Import und das
// Zusammenführen erkennen die automatische Sperre am Präfix des Sperrgrunds; die Karenz vor der
// Anonymisierung rechnet mit abgaenger_seit. Ein Weg mit anderem Präfix („Automatische" statt
// „Automatisierte", das alte „Abgänger-Sperre") oder ohne Stempel der Uhr erzeugt eine Sperre,
// die diese Pfade nicht erkennen.
// Zwei Regeln, mechanisch:
//  1. Das Präfix steht als Literal nur in internal/repository/abgaenger_sperre.go.
//  2. Jedes SQL, das ist_abgaenger auf true setzt, stempelt im selben Statement abgaenger_seit.
//     Ein INSERT, das ist_abgaenger nennt, nennt auch abgaenger_seit: Den Wert eines Parameters
//     sieht die Prüfung nicht, also gilt die Regel für jede Spaltenliste mit ist_abgaenger.
func TestAbgaengerSperre_EinPraefixEineUhr(t *testing.T) {
	wechsleInDieWurzel(t)
	praefix := regexp.MustCompile(`Automati(sierte|sche) (Abgänger|Ehemaligen)-Sperre`)
	setztAbgaenger := regexp.MustCompile(`(?s)ist_abgaenger\s*=\s*(true|c\.is_graduating)`)
	rohstrings := regexp.MustCompile("(?s)`[^`]*`")
	verkettung := regexp.MustCompile("` *\\+ *[A-Za-z_.]+ *\\+ *`")
	var verstoesse []string
	err := filepath.WalkDir(".", func(pfad string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == ".git" || d.Name() == "frontend" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return nil
		}
		inhalt, err := os.ReadFile(pfad) // #nosec G304 -- Repo-Dateien
		if err != nil {
			return err
		}
		pfad = filepath.ToSlash(pfad)
		if praefix.Match(inhalt) && pfad != "internal/repository/abgaenger_sperre.go" {
			verstoesse = append(verstoesse, pfad+": Sperrgrund-Präfix als Literal — repository.AbgaengerSperrPraefix nutzen")
		}
		// Ein SQL, das eine Go-Konstante einbettet (` + repository.X + `), ist eine einzige Anweisung.
		zusammen := verkettung.ReplaceAllString(string(inhalt), "'K'")
		for _, s := range rohstrings.FindAllString(zusammen, -1) {
			for _, set := range zuweisungenInSet(s) {
				if setztAbgaenger.MatchString(set) && !strings.Contains(set, "abgaenger_seit") {
					verstoesse = append(verstoesse, pfad+": setzt ist_abgaenger = true ohne abgaenger_seit zu stempeln")
				}
			}
			if legtOhneUhrAn(s) {
				verstoesse = append(verstoesse, pfad+": legt mit ist_abgaenger an, ohne abgaenger_seit zu stempeln — "+
					"Ehemalige über repository.SperreAbgaenger anlegen")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range verstoesse {
		t.Error(v)
	}
	// Selbstprobe: Der Detektor fasst beide Schreibformen — und lässt Lesezugriffe
	// (WHERE ist_abgaenger = true) in Ruhe.
	for _, form := range []string{"UPDATE schueler SET ist_abgaenger = true WHERE id = $1", "UPDATE schueler SET jahr = EXTRACT(YEAR FROM NOW()), ist_abgaenger = true WHERE id = $1", "UPDATE schueler s SET klasse = 'ABG',\n ist_abgaenger = c.is_graduating FROM calculated c WHERE s.id = c.id"} {
		if sets := zuweisungenInSet(form); len(sets) != 1 || !setztAbgaenger.MatchString(sets[0]) {
			t.Errorf("Selbstprobe: Detektor fasst %q nicht", form)
		}
	}
	if sets := zuweisungenInSet("UPDATE schueler SET klasse = 'x' WHERE ist_abgaenger = true"); len(sets) != 1 || setztAbgaenger.MatchString(sets[0]) {
		t.Error("Selbstprobe: Lesezugriff in WHERE darf nicht als Schreiber gelten")
	}
	for form, soll := range map[string]bool{
		"INSERT INTO schueler (barcode_id, abgaenger_jahr, ist_abgaenger) VALUES ($1, $2, $3)":           true,
		"INSERT INTO schueler (barcode_id, ist_abgaenger, abgaenger_seit) VALUES ($1, true, now())":      false,
		"INSERT INTO schueler (barcode_id, klasse) VALUES ($1, $2) RETURNING id, ist_abgaenger":          false,
		"INSERT INTO leser (barcode_id, art)\n SELECT barcode_id, art FROM schueler WHERE ist_abgaenger": false,
	} {
		if legtOhneUhrAn(form) != soll {
			t.Errorf("Selbstprobe: Detektor urteilt bei %q nicht %v", form, soll)
		}
	}
}

// legtOhneUhrAn meldet ein INSERT, dessen Spaltenliste ist_abgaenger nennt, abgaenger_seit aber nicht.
func legtOhneUhrAn(sql string) bool {
	spaltenliste := regexp.MustCompile(`(?is)\bINSERT\s+INTO\s+[\w.]+\s*\(([^)]*)\)`)
	for _, m := range spaltenliste.FindAllStringSubmatch(sql, -1) {
		if regexp.MustCompile(`\bist_abgaenger\b`).MatchString(m[1]) && !strings.Contains(m[1], "abgaenger_seit") {
			return true
		}
	}
	return false
}

// zuweisungenInSet schneidet aus einem SQL-Text jede SET-Klausel bis zum nächsten WHERE/FROM/
// RETURNING heraus — nur dort wird geschrieben; ein „ist_abgaenger = true" im WHERE ist
// ein Lesezugriff.
func zuweisungenInSet(sql string) []string {
	// EXTRACT(YEAR FROM …) trägt ein FROM, das keine Klausel beendet.
	sql = regexp.MustCompile(`(?i)EXTRACT\([^)]*\)`).ReplaceAllString(sql, "EXTRACT()")
	setRe := regexp.MustCompile(`(?is)\bSET\b(.*?)(\bWHERE\b|\bFROM\b|\bRETURNING\b|$)`)
	var out []string
	for _, m := range setRe.FindAllStringSubmatch(sql, -1) {
		out = append(out, m[1])
	}
	return out
}
