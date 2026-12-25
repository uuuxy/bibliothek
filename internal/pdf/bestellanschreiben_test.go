package pdf

// Das Anschreiben an den Lieferanten, geprüft am gedruckten Blatt. Der Erzeuger kennt weder
// Töpfe noch die Anlagen der Mail: Er druckt Betreff und Vermerk seiner Eingabe und den Satz
// zum Weg der Etiketten. Dass die Tür sie richtig füllt, prüft internal/api/bestellung/bestellanschreiben_test.go.

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/schulzeit"
)

// Das Anschreiben verspricht den Bogen mit Aufklebern nur, wenn er der Mail beiliegt. Eine
// Anweisung zu einem Bogen, den es nicht gibt, kann der Lieferant nur übergehen oder nachfragen;
// beides kostet die Lieferung Zeit.
func TestBestellanschreibenNenntBarcodebogenNurWennErBeiliegt(t *testing.T) {
	const vermerk = "Vermerk-Probe."
	mit := bestellanschreibenText(BogenLiegtBei, vermerk)
	if !strings.Contains(mit, barcodebogenSatz) {
		t.Error("Mit Bogen: Der Hinweis auf die Aufkleber fehlt im Anschreiben")
	}

	ohne := bestellanschreibenText(OhneEtiketten, vermerk)
	if strings.Contains(ohne, barcodebogenSatz) {
		t.Error("Ohne Bogen: Das Anschreiben verweist auf eine Anlage, die nicht existiert")
	}

	// Liegen die Etiketten hinter dem Link der Mail, nennt der Brief den Link. Bliebe der Satz
	// vom beigefügten Bogen stehen, suchte der Händler eine Anlage, die es nicht gibt, und der
	// Link, der die Bestätigung trägt, bliebe ungeklickt.
	ueberLink := bestellanschreibenText(BogenHinterLink, vermerk)
	if strings.Contains(ueberLink, barcodebogenSatz) {
		t.Error("Bogen hinter dem Link: Das Anschreiben verweist trotzdem auf eine beigefügte Anlage")
	}
	if !strings.Contains(ueberLink, "Link in dieser E-Mail") {
		t.Error("Bogen hinter dem Link: Das Anschreiben sagt nicht, wo der Händler die Etiketten bekommt")
	}

	// Der Rest des Briefs ist in allen Fällen gleich: Es fällt genau ein Satz weg.
	for name, text := range map[string]string{"mit Bogen": mit, "ohne Bogen": ohne, "hinter dem Link": ueberLink} {
		for _, satz := range []string{"Sehr geehrte Damen und Herren", vermerk, "Die Rechnung senden Sie bitte", "Bestellte Titel:"} {
			if !strings.Contains(text, satz) {
				t.Errorf("%s: %q fehlt im Anschreiben", name, satz)
			}
		}
	}
}

// Was der Brief setzt, in der Folge von oben nach unten: Kopf der Schule, Ort und Tag, Betreff,
// Text mit Vermerk und dem Satz zu den Etiketten, die Tabelle mit ihren Spalten, der Gruß.
func TestBestellanschreiben_SetztKopfBetreffTextUndTabelleInIhrerFolge(t *testing.T) {
	roh, err := ErzeugeBestellanschreiben(Bestellanschreiben{
		Lieferant: "Buchhandlung-Probe", Betreff: "Betreff-Probe", Vermerk: "Vermerk-Probe.", Etiketten: OhneEtiketten,
		Positionen: []BestellPosition{
			{Titel: "Mathematik 7", Autor: "Lambacher", ISBN: "978-3-12-733771-9", Menge: 30},
			{Titel: "Atlas", Autor: "Diercke", ISBN: "978-3-14-100800-5", Menge: 2},
		},
	}, SchuleInfo{Name: "Testschule", Strasse: "Schulweg 1", PLZ: "12345", Ort: "Beispielhausen"})
	if err != nil {
		t.Fatalf("Anschreiben drucken: %v", err)
	}
	pdftest.IstPDF(t, roh, "Bestellanschreiben")

	gesetzt := strings.Join(pdftest.TexteInReihenfolge(t, roh), " | ")
	folge := strings.Join([]string{
		"Testschule", "Schulweg 1 · 12345 Beispielhausen",
		"Beispielhausen, den " + schulzeit.Jetzt().Format(datumsformat),
		"Testschule · Schulweg 1 · 12345 Beispielhausen", "Buchhandlung-Probe",
		"Betreff-Probe",
		"Sehr geehrte Damen und Herren,",
		"hiermit bestellen wir die nachfolgend aufgeführten Buchtitel zur Lieferung.",
		"Vermerk-Probe.",
		// Der Satz ist länger als die Zeile und bricht um.
		"Die Rechnung senden Sie bitte an die oben angegebene Anschrift und führen Sie darauf",
		"denselben Vermerk.",
		"Bestellte Titel:",
		"Titel", "Autor", "ISBN", "Menge",
		"Mathematik 7", "Lambacher", "978-3-12-733771-9", "30",
		"Atlas", "Diercke", "978-3-14-100800-5", "2",
		"Mit freundlichen Grüßen", "Das Bibliotheksteam",
	}, " | ")
	if gesetzt != folge {
		t.Errorf("gesetzt:\n%s\nerwartet:\n%s", gesetzt, folge)
	}
}

// Jeder Weg der Etiketten steht mit seinem Satz auf dem Blatt, der Weg ohne Etiketten mit keinem.
func TestBestellanschreiben_DerSatzZuDenEtikettenStehtAufDemBlatt(t *testing.T) {
	for _, f := range []struct {
		weg      EtikettenWeg
		muss     string
		darfNich []string
	}{
		{OhneEtiketten, "", []string{"Aufklebern"}},
		{BogenLiegtBei, "aus dem beigefügten Bogen", []string{"Link in dieser E-Mail"}},
		{BogenHinterLink, "Link in dieser E-Mail", []string{"aus dem beigefügten Bogen"}},
	} {
		roh, err := ErzeugeBestellanschreiben(Bestellanschreiben{Betreff: "B", Vermerk: "V.", Etiketten: f.weg}, SchuleInfo{})
		if err != nil {
			t.Fatalf("Weg %d: %v", f.weg, err)
		}
		// Der Satz ist länger als die Zeile; verglichen wird ohne die Umbrüche des Blatts.
		blatt := strings.Join(pdftest.TexteInReihenfolge(t, roh), " ")
		if f.muss != "" && !strings.Contains(blatt, f.muss) {
			t.Errorf("Weg %d: auf dem Blatt fehlt %q:\n%s", f.weg, f.muss, blatt)
		}
		for _, d := range f.darfNich {
			if strings.Contains(blatt, d) {
				t.Errorf("Weg %d: auf dem Blatt steht %q:\n%s", f.weg, d, blatt)
			}
		}
	}
}

// Der Ort der Schule steht in der Datumszeile, wie er heißt, auch mit Umlaut.
func TestBestellanschreiben_OrtMitUmlautStehtLesbarInDerDatumszeile(t *testing.T) {
	roh, err := ErzeugeBestellanschreiben(Bestellanschreiben{Betreff: "B", Vermerk: "V."},
		SchuleInfo{Name: "Schule", Strasse: "Weg 1", PLZ: "50667", Ort: "Köln"})
	if err != nil {
		t.Fatalf("Anschreiben drucken: %v", err)
	}
	pruefeBlatt(t, strings.Join(pdftest.Texte(t, roh), "\n"),
		[]string{"Köln, den " + schulzeit.Jetzt().Format(datumsformat)}, []string{"Ã"})
}

// Titel und Autor laufen in ihrer Spalte um und stehen ganz da: Band und Ausgabe stehen am Ende
// eines Titels, und der Lieferant liefert danach. Eine ISBN ist einzeilig.
func TestBestellanschreiben_TitelAutorUndISBNBleibenInIhrerSpalte(t *testing.T) {
	const isbn = "99999999999999999999999999999999999999999999"
	positionen := []BestellPosition{
		{Titel: strings.Repeat("W", 60), Autor: strings.Repeat("M", 30), ISBN: isbn, Menge: 1001},
		{Titel: "Seydlitz – Geographie Gymnasium Hessen, Schülerband für die Klassen 5 und 6, Ausgabe 2024",
			Autor: "Annegret Müller-Lüdenscheidt und Kollegen", ISBN: "9783141004267", Menge: 1002},
		{Titel: "Kurz", Autor: "A. Utor", ISBN: "978", Menge: 1003},
	}
	roh, err := ErzeugeBestellanschreiben(Bestellanschreiben{Betreff: "B", Vermerk: "V.", Positionen: positionen}, SchuleInfo{})
	if err != nil {
		t.Fatalf("Anschreiben drucken: %v", err)
	}
	texte := pdftest.TexteInReihenfolge(t, roh)
	for i, pos := range positionen {
		linien := pruefeUmbruch(t, texte, pos.Titel, anschreibenSpalten[0])
		pruefeUmbruch(t, texte, pos.Autor, anschreibenSpalten[1])
		if (linien > 1) != (i < 2) {
			t.Errorf("%q steht in %d Linien", pos.Titel, linien)
		}
		stelle := slices.Index(texte, betrag.Ganzzahl(pos.Menge))
		if stelle < 1 {
			t.Fatalf("die Menge %d steht nicht auf dem Blatt", pos.Menge)
		}
		pdftest.InSpalte(t, texte[stelle-1], pos.ISBN, tabellenSchrift, anschreibenSpalten[2].Breite-2*berichtZellRand)
	}
}

// Der Brief nennt den Lieferanten im Anschriftfeld und daneben die Kundennummer der Schule: Danach
// ordnet er die Bestellung zu. Kopf, Anschrift, Betreff und Gruß beginnen am selben linken Rand.
func TestBestellanschreiben_NenntLieferantUndKundennummer(t *testing.T) {
	roh, err := ErzeugeBestellanschreiben(Bestellanschreiben{Lieferant: "Buchhandlung am Markt", Kundennummer: "K-4711", Betreff: "Betreff-Probe", Vermerk: "V."},
		SchuleInfo{Name: "Testschule", Strasse: "Schulweg 1", PLZ: "12345", Ort: "Beispielhausen"})
	if err != nil {
		t.Fatalf("Anschreiben drucken: %v", err)
	}
	seite := seitenMitOrten(t, roh)[0]
	const mm = 72 / 25.4
	for _, text := range []string{"Testschule", "Buchhandlung am Markt", "Betreff-Probe", "Mit freundlichen Grüßen"} {
		if links, da := seite.links[text]; !da || math.Abs(links/mm-25) > 0.2 {
			t.Errorf("%q beginnt %.1f mm von der Kante (auf dem Blatt: %v), erwartet 25", text, links/mm, da)
		}
	}
	if math.Abs(seite.texte["K-4711"]-seite.texte["Buchhandlung am Markt"])/mm > 1 || seite.links["K-4711"] < seite.links["Kundennummer"] {
		t.Errorf("die Kundennummer steht nicht neben der Anschrift: %v", seite.texte)
	}
}

// anschreibenTabelleAuf zählt die Positionen einer Seite und sagt, ob sie die Spaltenköpfe trägt.
func anschreibenTabelleAuf(seite []string) (zeilen int, koepfe bool) {
	for _, text := range seite {
		if strings.HasPrefix(text, "Titel ") {
			zeilen++
		}
		if text == "ISBN" {
			koepfe = true
		}
	}
	return zeilen, koepfe
}

// Eine Bestellung über mehrere Seiten: Jede Seite mit Positionen trägt die Spaltenköpfe, jede
// Position steht einmal da, und Gruß und Unterschrift stehen zusammen auf einer Seite.
func TestBestellanschreiben_LangeBestellungWiederholtDieKoepfe(t *testing.T) {
	// Jede Zahl bis über die dritte Seite: Irgendwo darunter liegt die, bei der der Gruß noch
	// passt und die Unterschrift nicht mehr.
	for anzahl := 1; anzahl <= 130; anzahl++ {
		positionen := make([]BestellPosition, 0, anzahl)
		for i := 1; i <= anzahl; i++ {
			positionen = append(positionen, BestellPosition{Titel: fmt.Sprintf("Titel %03d", i), Autor: "Autor", ISBN: "978", Menge: i})
		}
		roh, err := ErzeugeBestellanschreiben(Bestellanschreiben{Betreff: "B", Vermerk: "V.", Positionen: positionen}, SchuleInfo{Name: "Testschule"})
		if err != nil {
			t.Fatalf("%d Positionen: %v", anzahl, err)
		}
		gedruckt, gruss := 0, 0
		for nr, seite := range pdftest.TexteJeSeite(t, roh) {
			text := strings.Join(seite, "\n")
			zeilen, koepfe := anschreibenTabelleAuf(seite)
			gedruckt += zeilen
			if koepfe != (zeilen > 0) {
				t.Errorf("%d Positionen, Seite %d: Spaltenköpfe = %v bei %d Zeilen", anzahl, nr+1, koepfe, zeilen)
			}
			hatGruss, hatTeam := strings.Contains(text, "Mit freundlichen Grüßen"), strings.Contains(text, "Das Bibliotheksteam")
			if hatGruss != hatTeam {
				t.Errorf("%d Positionen, Seite %d: Gruß = %v, Unterschrift = %v — sie gehören zusammen", anzahl, nr+1, hatGruss, hatTeam)
			}
			if hatGruss {
				gruss++
			}
		}
		if gedruckt != anzahl || gruss != 1 {
			t.Errorf("%d Positionen: %d Zeilen gedruckt, Gruß %d-mal", anzahl, gedruckt, gruss)
		}
	}
}

// Schiebt ein langer Vermerk die Tabelle an den Fuß der Seite, beginnt sie auf der nächsten:
// Köpfe ohne Zeile darunter nennen Spalten ohne Inhalt.
func TestBestellanschreiben_KoepfeStehenNichtAlleinAmSeitenfuss(t *testing.T) {
	positionen := []BestellPosition{{Titel: "Titel 001", Autor: "Autor", ISBN: "978", Menge: 1}, {Titel: "Titel 002", Autor: "Autor", ISBN: "978", Menge: 2}}
	verschoben := 0
	for zeilen := 20; zeilen <= 45; zeilen++ {
		roh, err := ErzeugeBestellanschreiben(Bestellanschreiben{Betreff: "B", Vermerk: strings.Repeat("Zeile des Vermerks\n", zeilen), Positionen: positionen}, SchuleInfo{})
		if err != nil {
			t.Fatalf("%d Zeilen: %v", zeilen, err)
		}
		seiten := pdftest.TexteJeSeite(t, roh)
		for nr, seite := range seiten {
			if positionenAuf, koepfe := anschreibenTabelleAuf(seite); koepfe != (positionenAuf > 0) {
				t.Errorf("Vermerk mit %d Zeilen, Seite %d: Spaltenköpfe = %v bei %d Positionen", zeilen, nr+1, koepfe, positionenAuf)
			}
		}
		if _, koepfeAufDerErsten := anschreibenTabelleAuf(seiten[0]); len(seiten) > 1 && !koepfeAufDerErsten {
			verschoben++
		}
	}
	// Ohne einen Fall, in dem die Tabelle auf die zweite Seite rückt, prüfte der Test nichts.
	if verschoben == 0 {
		t.Error("in keinem Fall begann die Tabelle auf der zweiten Seite")
	}
}
