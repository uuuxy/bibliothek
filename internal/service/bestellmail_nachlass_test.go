package service

import (
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/mitteltopf"
)

func prozent(n int) *int { return &n }

// Der Nachlass steht im Betreff hinter dem Topf, wo die Vorlage {{.Nachlass}} setzt, und sonst
// am Ende. Ohne Satz fällt der Platzhalter samt Komma weg.
func TestBestellMail_NachlassImBetreff(t *testing.T) {
	// 23:30 UTC ist in der Schule schon der nächste Tag: {{.Datum}} nennt den Tag der Schule.
	bestellt := time.Date(2026, time.March, 2, 23, 30, 0, 0, time.UTC)
	const heute = "03.03.2026"
	for _, fall := range []struct {
		name, vorlage, mittel string
		nachlass              *int
		want                  string
	}{
		{"Vorgabe", bestellMailVorgabeBetreff, mitteltopf.Land, prozent(12),
			"Buchbestellung Lernmittelfreiheit, 12 % Nachlass, vom " + heute + ", Kundennummer 4711"},
		{"Vorgabe ohne Satz", bestellMailVorgabeBetreff, mitteltopf.Land, nil,
			"Buchbestellung Lernmittelfreiheit vom " + heute + ", Kundennummer 4711"},
		{"Vorlage ohne Platzhalter", "Buchbestellung {{.Mittel}} vom {{.Datum}}, Kundennummer {{.Kundennummer}}",
			mitteltopf.Schultraeger, prozent(10),
			"Buchbestellung Schülerbücherei vom " + heute + ", Kundennummer 4711 · 10 % Nachlass"},
		{"Vorlage ohne Topf und Satz", "Bestellung", mitteltopf.Land, prozent(12),
			"Bestellung · Lernmittelfreiheit · 12 % Nachlass"},
	} {
		betreff, _ := LoeseBestellMailAuf(fall.vorlage, "Text {{.Mittel}}",
			BestellMailWerte{
				Kundennummer: "4711", AnzahlTitel: 1, AnzahlExemplare: 1, Link: "", GueltigBis: nil, Mittel: fall.mittel, Nachlass: fall.nachlass,
				Bestelldatum: bestellt, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten,
			})
		if betreff != fall.want {
			t.Errorf("%s: %q, erwartet %q", fall.name, betreff, fall.want)
		}
	}
}

// Der Kasten steht als erste Zeilen im Text und als Kasten im HTML: Topf mit Geld, Nachlass,
// Titel und Exemplare, Kundennummer mit der Bitte zur Rechnung. Im HTML ist der Text maskiert
// und der Bestätigungs-Link anklickbar.
func TestSetzeKasten_TextUndHTML(t *testing.T) {
	link := "https://bibliothek.example/bestellung/abc"
	text := "Sehr geehrte Damen und Herren <Schule & Co>,\n\nLink:\n" + link
	mitKasten, html, err := SetzeKasten(text, BestellMailWerte{
		Kundennummer: "4711", AnzahlTitel: 2, AnzahlExemplare: 3, Link: link, GueltigBis: nil, Mittel: mitteltopf.Land, Nachlass: prozent(12), Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten,
	})
	if err != nil {
		t.Fatal(err)
	}
	kasten := "Lernmittelfreiheit · Landesmittel\n12 % Nachlass\n2 Titel · 3 Exemplare\n" +
		"Kundennummer 4711 · Bitte die Rechnung mit diesem Vermerk ausstellen\n\n"
	if mitKasten != kasten+text {
		t.Errorf("Text:\n%s\nerwartet:\n%s", mitKasten, kasten+text)
	}
	for _, soll := range []string{
		">Lernmittelfreiheit · Landesmittel<", ">12 % Nachlass<", ">2 Titel · 3 Exemplare<",
		">Kundennummer 4711 · Bitte die Rechnung mit diesem Vermerk ausstellen<",
		"Herren &lt;Schule &amp; Co&gt;,", `<a href="` + link + `" style="color:#004880;">` + link + "</a>",
	} {
		if !strings.Contains(html, soll) {
			t.Errorf("HTML ohne %q:\n%s", soll, html)
		}
	}
	if strings.Contains(html, "<Schule") {
		t.Errorf("HTML mit unmaskiertem Text:\n%s", html)
	}
}

// Eine Spende mit einem Exemplar und eine Bestellung von vor dem Nachlass: Einzahl, das Geld der
// Spende und keine Zeile für den Nachlass.
func TestSetzeKasten_SpendeOhneSatz(t *testing.T) {
	mitKasten, html, err := SetzeKasten("Text", BestellMailWerte{
		Kundennummer: "BIB-5", AnzahlTitel: 1, AnzahlExemplare: 1, Link: "", GueltigBis: nil, Mittel: mitteltopf.Spende, Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "Spende · Spendenmittel\n1 Titel · 1 Exemplar\nKundennummer BIB-5 · Bitte die Rechnung mit diesem Vermerk ausstellen\n\nText"
	if mitKasten != want {
		t.Errorf("Text %q, erwartet %q", mitKasten, want)
	}
	if strings.Contains(html, "Nachlass") {
		t.Errorf("HTML nennt einen Nachlass, den die Bestellung nicht hat:\n%s", html)
	}
	if _, _, err := SetzeKasten("Text", BestellMailWerte{
		Kundennummer: "", AnzahlTitel: 0, AnzahlExemplare: 0, Link: "", GueltigBis: nil, Mittel: "kreis", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten,
	}); err == nil {
		t.Error("unbekannter Topf ohne Fehler")
	}
}
