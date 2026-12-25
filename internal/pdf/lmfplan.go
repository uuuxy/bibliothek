package pdf

import (
	"bytes"
	"strconv"
	"time"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// LMFPlanZeile ist eine Zeile des Plans, wie ihn das Kollegium kennt: Wochentag,
// Datum, Stunde, Klassen, Besonderheiten.
type LMFPlanZeile struct {
	Datum   time.Time
	Stunde  int
	Klassen string // „6F1/6F2" oder leer
	Vermerk string
}

// LMFPlanAbschnitt ist der Tausch vor oder die Ausgabe nach den Ferien mit seinen Zeilen.
type LMFPlanAbschnitt struct {
	Titel      string
	Untertitel string // der eine Satz unter der Überschrift (was in diesem Abschnitt geschieht)
	Zeilen     []LMFPlanZeile
}

var wochentage = [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}

// ErzeugeLMFPlan baut den Plan: je Abschnitt eine Überschrift und die Tabelle, sortiert nach
// Zeitpunkt. Ein Abschnitt ohne Zeilen wird ausgelassen.
//
// Das Ergebnis ist ein Blatt, auch bei einem vollen Plan (lmfplan_satz.go).
func ErzeugeLMFPlan(abschnitte []LMFPlanAbschnitt, schule SchuleInfo) ([]byte, error) {
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	p.AddPage()
	zeichneBlattKopf(p, tr, schule, "LMF-Plan", "Sortiert nach Datum und Uhrzeit")
	if bau, spalten, ok := waehleLMFSatz(p, tr, abschnitte); ok {
		bau.zeichne(spalten)
	} else {
		zeichneLMFPlanUeberSeiten(p, tr, abschnitte)
	}
	zeichneBlattFuss(p, tr, 1, fussMitTag("LMF-Plan"))

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// lmfTabelle hat die Spalten des Plans. Die Klasse steht fett: Nach ihr sucht man auf dem Blatt.
// Nebeneinander fehlt zwei Tabellen der Platz für den ausgeschriebenen Wochentag.
func lmfTabelle(nebeneinander bool) tabelle {
	tag, stunde := "Wochentag", "Stunde"
	if nebeneinander {
		tag, stunde = "Tag", "Std."
	}
	return tabelle{spalten: []tabellenSpalte{
		{Kopf: tag}, {Kopf: "Datum"}, {Kopf: stunde}, {Kopf: "Klassen", Umbrechen: true, Fett: true},
		{Kopf: "Besonderheiten", Umbrechen: true},
	}}
}

// lmfZellen sind die Werte eines Termins in den Spalten von lmfTabelle.
func lmfZellen(z LMFPlanZeile, nebeneinander bool) []tabellenZelle {
	tag, stunde := wochentage[z.Datum.Weekday()], strconv.Itoa(z.Stunde)+"."
	if nebeneinander {
		tag = string([]rune(tag)[:2]) + "."
	} else {
		stunde += " Std."
	}
	return textZellen(tag, z.Datum.Format(datumsformat), stunde, z.Klassen, z.Vermerk)
}

// zeichneLMFPlanUeberSeiten setzt einen Plan, der auch in der kleinsten Schrift nicht auf ein Blatt
// passt, wie jede andere Liste über mehrere Seiten: Kein Termin fehlt.
func zeichneLMFPlanUeberSeiten(p *gofpdf.Fpdf, tr func(string) string, abschnitte []LMFPlanAbschnitt) {
	for _, a := range abschnitte {
		if len(a.Zeilen) == 0 {
			continue
		}
		zellen := make([][]tabellenZelle, len(a.Zeilen))
		for i, z := range a.Zeilen {
			zellen[i] = lmfZellen(z, false)
		}
		t, _ := lmfTabelle(false).passeSpaltenAn(p, tr, zellen, blattBreite)
		zeichneAbschnittKopf(p, tr, a.Titel, 4*tabellenZeile)
		zeichneNebentext(p, tr, a.Untertitel)
		t.beginne(p, tr)
		for _, zeile := range zellen {
			t.zeichneZeile(p, tr, zeile...)
		}
		p.Ln(lmfAbstand)
	}
}
