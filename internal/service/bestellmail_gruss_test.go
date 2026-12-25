package service

import (
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/mitteltopf"
)

// Die Bestellmail endet mit Gruß, Name und Schule wie die festen Mails. Den Vermerk des Topfs und
// den Link, die das Programm ergänzt, liest der Händler davor; unter der Unterschrift übersieht er
// sie.
func TestBestellmail_ErgaenztesStehtVorDemGruss(t *testing.T) {
	bis := time.Date(2026, time.September, 29, 12, 0, 0, 0, time.UTC)
	werte := BestellMailWerte{
		Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: testLink, GueltigBis: &bis,
		Mittel: mitteltopf.Land, Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{Name: "Testschule"},
		EtikettenWeg: pdf.BogenHinterLink,
	}
	const (
		link = "Etiketten wählen, drucken und Bestellung bestätigen:\n" + testLink +
			"\n\nDer Link ist bis zum 29.09.2026 gültig und gehört nur zu dieser Bestellung."
		vermerk = "Bitte führen Sie diesen Vermerk auch auf der Rechnung."
	)
	texte, err := mitteltopf.TexteFuer(mitteltopf.Land)
	if err != nil {
		t.Fatal(err)
	}
	for name, fall := range map[string]struct{ vorlage, erwartet string }{
		"Ende der Vorgabe": {
			"Exemplare: {{.AnzahlExemplare}} {{.Mittel}}\n\nMit freundlichen Grüßen\n\nDas Bibliotheksteam\n{{.Schule}}",
			"Exemplare: 5 " + texte.Kurz + "\n\n" + link + "\n\nMit freundlichen Grüßen\n\nDas Bibliotheksteam\nTestschule",
		},
		"eigenes Ende ohne Leerzeile und ohne Topf": {
			"anbei die Bestellung.\nMit freundlichen Grüßen\nM. Muster",
			"anbei die Bestellung.\n\n" + texte.Vermerk + " " + vermerk + "\n\n" + link + "\n\nMit freundlichen Grüßen\nM. Muster",
		},
		"anderer Gruß": {
			"{{.Mittel}}\n\nViele Grüße",
			texte.Kurz + "\n\nViele Grüße\n\n" + link,
		},
	} {
		if _, text := LoeseBestellMailAuf("Betreff", fall.vorlage, werte); text != fall.erwartet {
			t.Errorf("%s: Text %q, erwartet %q", name, text, fall.erwartet)
		}
	}
}

// Die Vorgabe endet wörtlich wie die festen Mails.
func TestBestellmail_VorgabeEndetWieDieFestenMails(t *testing.T) {
	schule := pdf.SchuleInfo{Name: "Testschule"}
	_, text := LoeseBestellMailAuf(bestellMailVorgabeBetreff, bestellMailVorgabeText, BestellMailWerte{
		Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: "", GueltigBis: nil,
		Mittel: mitteltopf.Land, Nachlass: nil, Bestelldatum: testBestelldatum, Schule: schule, EtikettenWeg: pdf.OhneEtiketten,
	})
	if erwartet := "Gesamtanzahl Exemplare: 5\n\n" + schule.MailGruss(); !strings.HasSuffix(text, erwartet) {
		t.Errorf("Text %q, erwartet das Ende %q", text, erwartet)
	}
}
