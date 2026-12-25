package pdf

import (
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/pdfzeichen"
)

// Eine Bezeichnung, die breiter ist als ihre Spalte, bricht dort um, statt in den Wert daneben
// zu laufen: Jedes gedruckte Stück passt in die Spalte, und die Stücke ergeben in ihrer Folge die
// ganze Bezeichnung.
func TestAuskunftBlatt_LangeBezeichnungBrichtInIhrerSpalteUm(t *testing.T) {
	const bezeichnung = "Aus der bisherigen Bibliothekssoftware: Angaben"
	b := NewAuskunftBlatt(SchuleInfo{Name: "Testschule"}, "Auskunft", "", "Erika Muster", "7b")
	b.ZeichneAngabe(bezeichnung, "Wert daneben")
	roh, err := b.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	texte := pdftest.TexteInReihenfolge(t, roh)
	if linien := pruefeUmbruch(t, texte, bezeichnung, auskunftSpalten[0]); linien < 2 {
		t.Errorf("%q steht in %d Linien: Die Probe bricht nicht um", bezeichnung, linien)
	}
	if !slices.Contains(texte, "Wert daneben") {
		t.Errorf("der Wert steht nicht auf dem Blatt: %q", texte)
	}
}

// Ein Eintrag bleibt mit seinen Angaben zusammen auf einer Seite; einer, der höher ist als eine
// Seite, läuft auf der nächsten weiter.
func TestAuskunftBlatt_EintragBleibtZusammen(t *testing.T) {
	b := NewAuskunftBlatt(SchuleInfo{Name: "Testschule"}, "Auskunft", "", "Erika Muster", "7b")
	for b.p.GetY() < tabellenEnde-tabellenZeile {
		b.ZeichneEintrag("Füllung")
	}
	seite := b.p.PageNo()
	b.ZeichneEintrag("Vorgang am Seitenende", "erste Angabe", "zweite Angabe")
	b.ZeichneEintrag("Langer Vorgang", strings.Repeat("Angabe ", 3000)+"ENDE")
	roh, err := b.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	seiten := pdftest.TexteJeSeite(t, roh)
	naechste := seiten[seite]
	if !slices.Contains(naechste, "Vorgang am Seitenende") || !slices.Contains(naechste, "zweite Angabe") {
		t.Errorf("Seite %d trägt den Eintrag nicht ganz: %q", seite+1, naechste)
	}
	letzte := seiten[len(seiten)-1]
	if len(seiten) < seite+3 || !slices.ContainsFunc(letzte, func(s string) bool { return strings.HasSuffix(s, "ENDE") }) {
		t.Errorf("der lange Eintrag endet nicht auf der letzten von %d Seiten", len(seiten))
	}
	for i, texte := range seiten {
		for _, text := range texte {
			if breite := pdftest.Breite(text, pdfzeichen.Schrift, "", 7.5); strings.HasPrefix(text, "Angabe") && breite > blattBreite-2*berichtZellRand {
				t.Errorf("Seite %d: eine Angabe ist %.1f mm breit", i+1, breite)
			}
		}
	}
}
