package pdf

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"testing"
	"time"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/pdfzeichen"
)

// Der LMF-Plan hängt im Lehrerzimmer und geht als ein Blatt an die Schulleitung; alles steht auf
// einer Seite. Ein zweites Blatt ist kein Schönheitsfehler, sondern ein verlorener Termin: Wer
// nur Seite 1 abheftet, sieht die Hälfte der Klassen nicht.

// seitenZahl misst am fertigen Dokument, nicht an der Absicht des Satzes: gofpdf schreibt
// je Seite ein „/Type /Page"-Objekt und einmal „/Type /Pages" für den Baum darüber.
func seitenZahl(t *testing.T, b []byte) int {
	t.Helper()

	seiten := bytes.Count(b, []byte("/Type /Page")) - bytes.Count(b, []byte("/Type /Pages"))
	if seiten < 1 {
		t.Fatalf("kein /Type /Page im Dokument gefunden (%d Bytes)", len(b))
	}
	return seiten
}

const (
	lmfRueckgabeSatz = "Alle Klassen geben die alten Schulbücher ab und bekommen direkt die neuen; „Nur Rückgabe“ " +
		"gilt für Abschlussklassen und für Klassen, die zum neuen Schuljahr neu gebildet werden"
	lmfAusgabeSatz = "Die Eingangsjahrgänge 5 und 7 bekommen ihre Bücher; die übrigen Klassen haben sie " +
		"beim Tausch vor den Ferien erhalten."
)

// lmfTestPlan baut einen Plan mit je n Terminen in Rückgabe und Ausgabe. vermerk steht in
// jeder vierten Zeile, wie die Bibliothek schreibt („Nur Rückgabe"); an langen Vermerken läge
// eine Schätzung daneben.
func lmfTestPlan(n int, vermerk string) []LMFPlanAbschnitt {
	tag := time.Date(2026, 7, 13, 0, 0, 0, 0, time.UTC)
	bauen := func(titel, unter string) LMFPlanAbschnitt {
		a := LMFPlanAbschnitt{Titel: titel, Untertitel: unter}
		for i := range n {
			z := LMFPlanZeile{Datum: tag.AddDate(0, 0, i/6), Stunde: i%6 + 1,
				Klassen: fmt.Sprintf("%02dF%d", 5+i%6, i%3+1)}
			if i%4 == 0 {
				z.Vermerk = vermerk
			}
			a.Zeilen = append(a.Zeilen, z)
		}
		return a
	}
	return []LMFPlanAbschnitt{
		bauen("Bücherrückgabe", lmfRueckgabeSatz),
		bauen("Bücherausgabe", lmfAusgabeSatz),
	}
}

// Jeder Termin steht auf dem einen Blatt, und nichts ragt über den Rand oder in die Fußzeile. Gemessen
// wird am fertigen Dokument mit der Verkleinerung, die es trägt.
func TestLMFPlanPasstAufEineSeite(t *testing.T) {
	for _, vermerk := range []string{"Nur Rückgabe", "Nur Rückgabe, Abschlussklasse, Bücher bitte gebündelt in die Bibliothek"} {
		for _, zeilen := range []int{1, 10, 20, 30, 45, 60, 100, 150} {
			t.Run(fmt.Sprintf("%d je Abschnitt, Vermerk %d Zeichen", zeilen, len(vermerk)), func(t *testing.T) {
				got, err := ErzeugeLMFPlan(lmfTestPlan(zeilen, vermerk), testSchule())
				if err != nil {
					t.Fatalf("ErzeugeLMFPlan: %v", err)
				}
				istPDF(t, got, "LMF-Plan")
				if s := seitenZahl(t, got); s != 1 {
					t.Fatalf("%d Seiten — der Plan muss auf ein Blatt", s)
				}
				klassen := 0
				for _, stueck := range lmfGedruckt(t, got) {
					if lmfKlasse.MatchString(stueck.text) {
						klassen++
					}
					if stueck.x < 25-0.1 || stueck.rechts > 190+0.1 || stueck.y > tabellenEnde {
						t.Errorf("%q steht bei %.1f bis %.1f mm auf Höhe %.1f, erwartet zwischen 25 und 190 über %.0f",
							stueck.text, stueck.x, stueck.rechts, stueck.y, tabellenEnde)
					}
				}
				if klassen != 2*zeilen {
					t.Errorf("%d Klassen auf dem Blatt, erwartet %d", klassen, 2*zeilen)
				}
			})
		}
	}
}

var (
	lmfKlasse = regexp.MustCompile(`^\d\dF\d$`)
	lmfMatrix = regexp.MustCompile(`(?s)q\n([0-9.]+) 0(?:\.0+)? 0(?:\.0+)? ([0-9.]+) ([0-9.]+) ([0-9.]+) cm\n(.*)\nQ`)
)

type lmfStueck struct {
	text         string
	x, rechts, y float64 // mm auf dem Blatt, y von oben
}

// lmfGedruckt liefert die Texte der Tabellen mit ihrem Ort auf dem Blatt, die Verkleinerung
// eingerechnet.
func lmfGedruckt(t *testing.T, roh []byte) []lmfStueck {
	t.Helper()
	m := lmfMatrix.FindSubmatch(pdftest.InhaltJeSeite(t, roh)[0])
	if m == nil {
		t.Fatal("die Verkleinerung steht nicht im Dokument")
	}
	faktor, dx, dy := zahl(t, string(m[1])), zahl(t, string(m[3])), zahl(t, string(m[4]))
	const mm = 25.4 / 72
	var stuecke []lmfStueck
	for _, ort := range textOrt.FindAllSubmatch(m[5], -1) {
		text := pdftest.Klartext(ort[3])
		x, y := zahl(t, string(ort[1]))*faktor+dx, zahl(t, string(ort[2]))*faktor+dy
		// Fett ist der breiteste Schnitt in der Tabelle: Was darin passt, passt.
		breite := pdftest.Breite(text, pdfzeichen.Schrift, "", tabellenSchrift) * faktor
		stuecke = append(stuecke, lmfStueck{text: text, x: x * mm, rechts: x*mm + breite, y: 297 - y*mm})
	}
	return stuecke
}

// Ein einzelner, sehr langer Abschnitt bricht innerhalb seiner Tabelle nach nebenan um. Damit dort
// keine Termine ohne Überschrift stehen, stehen Titel und Spaltenköpfe noch einmal da, und auch
// dieser Fall bleibt ein Blatt.
func TestLMFPlanEinLangerAbschnittBleibtEinBlatt(t *testing.T) {
	plan := lmfTestPlan(120, "Nur Rückgabe")
	plan[1].Zeilen = nil

	got, err := ErzeugeLMFPlan(plan, testSchule())
	if err != nil {
		t.Fatalf("ErzeugeLMFPlan: %v", err)
	}
	if s := seitenZahl(t, got); s != 1 {
		t.Fatalf("%d Seiten", s)
	}
	gezaehlt := map[string]int{}
	for _, text := range pdftest.Texte(t, got) {
		gezaehlt[text]++
	}
	if gezaehlt["Bücherrückgabe, Fortsetzung"] != 1 || gezaehlt["Besonderheiten"] != 2 {
		t.Errorf("Fortsetzung %d-mal, Spaltenköpfe %d-mal; erwartet eine Fortsetzung mit Spaltenköpfen",
			gezaehlt["Bücherrückgabe, Fortsetzung"], gezaehlt["Besonderheiten"])
	}
}

// Die Verkleinerung ist ein Notnagel, kein Normalfall: Ein Plan in der Größenordnung der
// Schule (zwei Abschnitte, je ein Termin für jede Klasse) steht untereinander in voller Größe da.
func TestLMFPlanGewoehnlicherPlanBleibtInVollerGroesse(t *testing.T) {
	for zeilen, hoehe := range map[int]struct{ von, bis float64 }{
		8: {tabellenZeile, tabellenZeile}, 14: {tabellenLinie + 0.5, tabellenZeile - 0.5}, 18: {tabellenLinie, tabellenLinie + 0.5},
	} {
		bau, _, ok := lmfTestSatz(t, lmfTestPlan(zeilen, "Nur Rückgabe"))
		if !ok || bau.satz.spalten != 1 || bau.satz.faktor != 1 {
			t.Errorf("%d Termine je Abschnitt: %d Tabellen nebeneinander, Faktor %.2f; erwartet eine in voller Größe",
				zeilen, bau.satz.spalten, bau.satz.faktor)
		}
		if bau.satz.zeile < hoehe.von || bau.satz.zeile > hoehe.bis {
			t.Errorf("%d Termine je Abschnitt: Zeilen %.1f mm hoch, erwartet %.1f bis %.1f", zeilen, bau.satz.zeile, hoehe.von, hoehe.bis)
		}
	}
}

func lmfTestSatz(t *testing.T, plan []LMFPlanAbschnitt) (lmfBau, [][]lmfBlock, bool) {
	t.Helper()
	p := newBlatt()
	p.AddPage()
	zeichneBlattKopf(p, pdfzeichen.Ersetze, testSchule(), "LMF-Plan", "Sortiert")
	return waehleLMFSatz(p, pdfzeichen.Ersetze, plan)
}

// Ein Abschnitt ohne Termine steht nicht im Plan, auch nicht als leere Überschrift.
func TestLMFPlanLeererAbschnittFaelltWeg(t *testing.T) {
	plan := lmfTestPlan(5, "")
	plan[0].Zeilen = nil
	got, err := ErzeugeLMFPlan(plan, testSchule())
	if err != nil {
		t.Fatal(err)
	}
	texte := pdftest.Texte(t, got)
	if slices.Contains(texte, "Bücherrückgabe") || !slices.Contains(texte, "Bücherausgabe") {
		t.Errorf("auf dem Plan steht %q, erwartet nur die Ausgabe", texte)
	}
}

// Mehr Termine, als die kleinste Schrift fasst, gehen über mehrere Seiten; keiner fehlt.
func TestLMFPlanUebervollGehtUeberMehrereSeiten(t *testing.T) {
	const zeilen = 900
	got, err := ErzeugeLMFPlan(lmfTestPlan(zeilen, "Nur Rückgabe"), testSchule())
	if err != nil {
		t.Fatal(err)
	}
	klassen := 0
	for _, text := range pdftest.Texte(t, got) {
		if lmfKlasse.MatchString(text) {
			klassen++
		}
	}
	if seiten := seitenZahl(t, got); klassen != 2*zeilen || seiten < 10 {
		t.Errorf("%d Klassen auf %d Seiten, erwartet %d auf mehreren", klassen, seiten, 2*zeilen)
	}
}
