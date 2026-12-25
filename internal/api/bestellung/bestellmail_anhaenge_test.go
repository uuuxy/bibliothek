package bestellung

import (
	"strings"
	"testing"

	"bibliothek/internal/buchetikett"
	"bibliothek/internal/pdf"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/mitteltopf"
)

// Was hängt an der Bestellmail — und was ausdrücklich nicht?
//
// Bekäme der Hauptlieferant beide fertigen Etikettenbögen ins Postfach und dazu einen Link,
// über den er dieselben Bögen abrufen und dabei bestätigen soll, klickte er den Link nie: Wer
// die Anlage druckt, braucht ihn nicht. Die Bücher kämen beklebt an, die Bestellhistorie
// wartete weiter auf eine Bestätigung, und niemand merkte, dass das Warten sinnlos ist.
//
// Geprüft wird an den Dateinamen der fertigen Anlagen, nicht an Zwischenzuständen — das
// ist das, was im Postfach des Händlers ankommt.

func testEtiketten() []buchetikett.Etikett {
	return []buchetikett.Etikett{
		{BarcodeID: "B-10001", Titel: "Mathematik 5", Autor: "Autor", Signatur: "LMF-Mathe 5"},
		{BarcodeID: "B-10002", Titel: "Mathematik 5", Autor: "Autor", Signatur: "LMF-Mathe 5"},
	}
}

func testBestellMail() bestellMail {
	return bestellMail{
		Empfaenger:   "haendler@example.invalid",
		Betreff:      "Buchbestellung",
		Text:         "Sehr geehrte Damen und Herren,",
		Positionen:   []bestellterTitel{{Titel: "Mathematik 5", Autor: "Autor", ISBN: "978", Menge: 2}},
		Etiketten:    testEtiketten(),
		EtikettenWeg: pdf.BogenLiegtBei,
		Schule:       pdf.SchuleInfo{Name: "Testschule"},
		Mittel:       mitteltopf.Land,
	}
}

// anhangNamen liefert die Dateinamen ohne das angehängte Datum, damit die Erwartung nicht
// morgen eine andere ist.
func anhangNamen(t *testing.T, m bestellMail) []string {
	t.Helper()
	anhaenge, err := bestellAnhaenge(m)
	if err != nil {
		t.Fatalf("Anhänge erzeugen: %v", err)
	}
	namen := make([]string, 0, len(anhaenge))
	for _, a := range anhaenge {
		if len(a.Inhalt) == 0 {
			t.Errorf("Anlage %q ist leer — der Händler öffnet eine kaputte Datei", a.Name)
		}
		namen = append(namen, a.Name[:strings.LastIndex(a.Name, "_")])
	}
	return namen
}

func TestBestellAnhaenge_MitLinkKeineEtikettenbogen(t *testing.T) {
	m := testBestellMail()
	m.IstHauptlieferant = true
	m.EtikettenWeg = pdf.BogenHinterLink

	namen := anhangNamen(t, m)

	for _, name := range namen {
		if strings.HasPrefix(name, "etiketten_") {
			t.Errorf("%q hängt an der Mail, obwohl die Etiketten hinter dem Link liegen — "+
				"der Händler druckt aus dem Postfach und bestätigt nie", name)
		}
	}
	pruefeEnthalten(t, namen, "bestellanschreiben", "barcode_mapping")
}

// Rückfallebene: Ohne Link (keine öffentliche Adresse hinterlegt) muss der Bogen beiliegen
// — sonst hat der Händler nichts zum Bekleben, und die Exemplare gelten trotzdem schon als
// etikettiert (siehe BestellDienst.LegeAn, beklebtGeliefert).
func TestBestellAnhaenge_OhneLinkLiegenDieBoegenBei(t *testing.T) {
	m := testBestellMail()
	m.IstHauptlieferant = true

	pruefeEnthalten(t, anhangNamen(t, m),
		"bestellanschreiben", "barcode_mapping", "etiketten_klein", "etiketten_gross")
}

// Ein normaler Händler klebt nicht selbst: kleiner Bogen ja, großes Lernmittel-Etikett nein.
func TestBestellAnhaenge_NormalerLieferantOhneGrossesEtikett(t *testing.T) {
	namen := anhangNamen(t, testBestellMail())

	pruefeEnthalten(t, namen, "bestellanschreiben", "barcode_mapping", "etiketten_klein")
	for _, name := range namen {
		if name == "etiketten_gross" {
			t.Error("normaler Lieferant bekommt das große Lernmittel-Etikett, das nur der Hauptlieferant klebt")
		}
	}
}

// Ohne Vorab-Barcodes gibt es weder Bogen noch CSV — und im Anschreiben keine Klebeanweisung.
func TestBestellAnhaenge_OhneVorabBarcodesNurDasAnschreiben(t *testing.T) {
	m := testBestellMail()
	m.EtikettenWeg = pdf.OhneEtiketten

	if namen := anhangNamen(t, m); len(namen) != 1 || namen[0] != "bestellanschreiben" {
		t.Errorf("Anlagen = %v, erwartet nur das Anschreiben", namen)
	}
}

// Der Satz im Anschreiben und die Anlagen hängen an derselben Entscheidung (etikettenWeg): Der Brief
// nennt den beigefügten Bogen nur, wenn er beiliegt, den Link nur, wenn die Etiketten dahinter
// liegen, und ohne Vorab-Barcodes keines von beiden.
func TestBestellAnhaenge_DasAnschreibenNenntDenWegSeinerEtiketten(t *testing.T) {
	const bogen, link, adresse = "aus dem beigefügten Bogen", "Link in dieser E-Mail", "https://bib.example.invalid/bestellung/T"
	for _, f := range []struct {
		name          string
		etiketten     []buchetikett.Etikett
		adresse       string
		muss          string
		bogenLiegtBei bool
	}{
		{"Bogen an der Mail", testEtiketten(), "", bogen, true},
		{"Etiketten hinter dem Link", testEtiketten(), adresse, link, false},
		{"ohne Vorab-Barcodes", nil, "", "", false},
		{"ohne Vorab-Barcodes, mit Link", nil, adresse, "", false},
	} {
		m := testBestellMail()
		m.Etiketten, m.EtikettenWeg = f.etiketten, etikettenWeg(f.etiketten, f.adresse)
		anhaenge, err := bestellAnhaenge(m)
		if err != nil {
			t.Fatalf("%s: %v", f.name, err)
		}
		brief, liegtBei := "", false
		for _, a := range anhaenge {
			if strings.HasPrefix(a.Name, "bestellanschreiben_") {
				// Der Satz ist länger als die Zeile; verglichen wird ohne die Umbrüche des Blatts.
				brief = strings.Join(pdftest.TexteInReihenfolge(t, a.Inhalt), " ")
			}
			if strings.HasPrefix(a.Name, "etiketten_") {
				liegtBei = true
			}
		}
		if liegtBei != f.bogenLiegtBei {
			t.Errorf("%s: Etikettenbogen an der Mail = %v, erwartet %v", f.name, liegtBei, f.bogenLiegtBei)
		}
		for _, satz := range []string{bogen, link} {
			if steht := strings.Contains(brief, satz); steht != (satz == f.muss) {
				t.Errorf("%s: %q im Anschreiben = %v, erwartet %v:\n%s", f.name, satz, steht, satz == f.muss, brief)
			}
		}
	}
}

func pruefeEnthalten(t *testing.T, namen []string, erwartet ...string) {
	t.Helper()
	vorhanden := make(map[string]bool, len(namen))
	for _, n := range namen {
		vorhanden[n] = true
	}
	for _, e := range erwartet {
		if !vorhanden[e] {
			t.Errorf("%q fehlt in den Anlagen (vorhanden: %v)", e, namen)
		}
	}
}

// Der stille Ausfall: Hauptlieferant, aber keine öffentliche Adresse. Die Mail ging raus
// und die Oberfläche meldete "erfolgreich gesendet" — dass der Händler nichts zum
// Bestätigen hatte, fiel erst auf, als die Bestätigung wochenlang ausblieb.
func TestBestellVersandMeldung_WarntWennDerLinkFehlt(t *testing.T) {
	meldung, warnung := bestellVersandMeldung("Musterbuch", true)
	if status := versandStatus(warnung); status != "warning" {
		t.Errorf("status = %q, erwartet \"warning\" — die Oberfläche zeigt sonst einen Erfolgs-Toast", status)
	}
	for _, teil := range []string{"ohne Bestätigungs-Link", "öffentliche Adresse", "Bestellhistorie"} {
		if !strings.Contains(meldung, teil) {
			t.Errorf("Meldung nennt %q nicht — sie sagt dann nicht, was zu tun ist:\n%s", teil, meldung)
		}
	}

	meldung, warnung = bestellVersandMeldung("Musterbuch", false)
	if status := versandStatus(warnung); status != "success" {
		t.Errorf("status = %q, erwartet \"success\"", status)
	}
	if strings.Contains(meldung, "ohne Bestätigungs-Link") {
		t.Errorf("Warnung erscheint, obwohl der Link mitging:\n%s", meldung)
	}
}
