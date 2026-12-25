package service

import (
	"testing"
	"time"

	"bibliothek/internal/pdf"
)

// testBestelldatum ist der Tag der Bestellung in den Tests der Mail, die nicht nach ihm fragen.
var testBestelldatum = time.Date(2026, time.September, 1, 8, 0, 0, 0, time.UTC)

// Kundennummer, Zahl der Titel und Zahl der Exemplare stehen an ihrem Platzhalter. Die beiden
// Zahlen haben denselben Typ; vertauscht nennt die Mail dem Händler eine falsche Menge.
func TestBestellmail_KundennummerUndZahlenStehenAnIhremPlatzhalter(t *testing.T) {
	_, body := LoeseBestellMailAuf("Betreff",
		"Kunde {{.Kundennummer}}, Titel {{.AnzahlTitel}}, Exemplare {{.AnzahlExemplare}}",
		BestellMailWerte{Kundennummer: "K-77", AnzahlTitel: 2, AnzahlExemplare: 5, Link: "", GueltigBis: nil, Mittel: "", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten})
	if will := "Kunde K-77, Titel 2, Exemplare 5"; body != will {
		t.Errorf("Text %q, erwartet %q", body, will)
	}
}
