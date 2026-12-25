package service

import (
	"strings"
	"testing"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/mitteltopf"
)

// Die Mail nennt nur den Weg zu den Etiketten, den es gibt: den Bogen, wenn er anhängt, die Auswahl,
// wenn sie hinter dem Link liegt, und ohne Etiketten kein Wort davon.
func TestBestellmail_NenntNurDenWegZuDenEtikettenDenEsGibt(t *testing.T) {
	const (
		auswahl        = "\n\nEtiketten wählen, drucken und Bestellung bestätigen:\n" + testLink
		nurBestaetigen = "\n\nBestellung bestätigen:\n" + testLink
	)
	for name, fall := range map[string]struct {
		weg        pdf.EtikettenWeg
		link, muss string
	}{
		"Bogen an der Mail":         {pdf.BogenLiegtBei, "", "\n\n" + pdf.BarcodebogenSatz + "\n\n" + pdf.Gruss},
		"Etiketten hinter dem Link": {pdf.BogenHinterLink, testLink, auswahl},
		"Link ohne Etiketten":       {pdf.OhneEtiketten, testLink, nurBestaetigen},
		"weder Link noch Etiketten": {pdf.OhneEtiketten, "", ""},
	} {
		_, text := LoeseBestellMailAuf(bestellMailVorgabeBetreff, bestellMailVorgabeText, BestellMailWerte{
			Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: fall.link, GueltigBis: nil,
			Mittel: mitteltopf.Land, Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: fall.weg,
		})
		for _, absatz := range []string{"\n\n" + pdf.BarcodebogenSatz + "\n\n" + pdf.Gruss, auswahl, nurBestaetigen} {
			if steht := strings.Contains(text, absatz); steht != (absatz == fall.muss) {
				t.Errorf("%s: Absatz %q in der Mail = %v, erwartet %v:\n%s", name, absatz, steht, absatz == fall.muss, text)
			}
		}
		if fall.weg != pdf.OhneEtiketten {
			continue
		}
		for _, wort := range []string{"Etikett", "Aufkleber", "Bogen"} {
			if strings.Contains(text, wort) {
				t.Errorf("%s: die Mail spricht von %q:\n%s", name, wort, text)
			}
		}
	}
}
