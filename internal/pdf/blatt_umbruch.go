package pdf

import (
	"strings"

	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// kuerzeAufLinien lässt höchstens so viele Linien stehen; die letzte endet dann mit
// Auslassungszeichen.
func kuerzeAufLinien(p *gofpdf.Fpdf, tr func(string) string, linien []string, breite float64, hoechstens int) []string {
	if len(linien) <= hoechstens {
		return linien
	}
	rest := strings.Join(linien[hoechstens-1:], " ")
	return append(linien[:hoechstens-1:hoechstens-1], pdfzeichen.KuerzeAufBreite(p, tr, rest, breite))
}

// brichUm teilt einen Text in Linien, die gedruckt höchstens breite Millimeter breit sind. Ein
// Zeilenumbruch, den jemand in eine Notiz geschrieben hat, bleibt einer; leere Zeilen entfallen.
func brichUm(p *gofpdf.Fpdf, tr func(string) string, text string, breite float64) []string {
	var linien []string
	for _, absatz := range strings.Split(text, "\n") {
		if strings.TrimSpace(absatz) != "" {
			linien = append(linien, brichAbsatzUm(p, tr, absatz, breite)...)
		}
	}
	if len(linien) == 0 {
		return []string{""}
	}
	return linien
}

// brichAbsatzUm teilt einen Absatz an seinen Leerzeichen. Geschützte Leerzeichen halten einen Bereich
// zusammen. Der Punkt zwischen zwei Angaben („Name · Datum“) entfällt, wo die Zeile umbricht: Dort
// trennt sie der Umbruch.
func brichAbsatzUm(p *gofpdf.Fpdf, tr func(string) string, text string, breite float64) []string {
	const punkt = "·"
	passt := func(s string) bool { return p.GetStringWidth(tr(s)) <= breite }
	var linien []string
	zeile := ""
	for _, wort := range woerter(text, passt) {
		switch {
		case zeile == "":
			zeile = wort
		case passt(zeile + " " + wort):
			zeile += " " + wort
		case wort == punkt:
			linien, zeile = append(linien, zeile), ""
		default:
			linien = append(linien, strings.TrimSuffix(zeile, " "+punkt))
			zeile = wort
		}
	}
	if zeile == "" && len(linien) > 0 {
		return linien
	}
	return append(linien, zeile)
}

// woerter teilt einen Text an seinen Leerzeichen. Ein Wort, das allein nicht in die Spalte passt,
// etwa ein Bereich aus zwei langen Barcodes, wird an seinen geschützten Leerzeichen geteilt und
// danach mitten im Wort, statt in die Nachbarspalte zu laufen.
func woerter(text string, passt func(string) bool) []string {
	var aus []string
	for _, wort := range strings.Split(text, " ") {
		if passt(wort) {
			aus = append(aus, wort)
			continue
		}
		for _, teil := range strings.Split(wort, "\u00a0") {
			aus = append(aus, teileWort(teil, passt)...)
		}
	}
	return aus
}

// teileWort teilt ein Wort, das breiter ist als seine Spalte, hinter dem letzten Bindestrich, der
// noch passt, sonst hinter dem letzten Buchstaben.
func teileWort(wort string, passt func(string) bool) []string {
	var teile []string
	rest := []rune(wort)
	for !passt(string(rest)) && len(rest) > 1 {
		schnitt := 1
		for schnitt+1 < len(rest) && passt(string(rest[:schnitt+1])) {
			schnitt++
		}
		for n := schnitt; n > 1; n-- {
			if rest[n-1] == '-' {
				schnitt = n
				break
			}
		}
		teile = append(teile, string(rest[:schnitt]))
		rest = rest[schnitt:]
	}
	return append(teile, string(rest))
}
