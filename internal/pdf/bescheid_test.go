package pdf

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pdftest"
)

// Der Bescheid wird am entpackten Inhaltsstrom geprüft, nicht an den Eingabedaten.
//
// Das Blatt ist ein Bescheid: Fehlt ein Satz, ist es ein anderer Brief. Am Bildschirm
// sieht man das nicht, das PDF geht direkt in den Drucker und dann in ein Kuvert.
// Dieselbe Technik wie beim Lernmittel-Etikett und beim Bestellanschreiben.

// pdfText liefert das PDF als durchsuchbaren Text: die rohen Bytes und dahinter die Texte
// der entpackten Ströme (kleine Ströme lässt gofpdf offen).
func pdfText(t *testing.T, roh []byte) string {
	t.Helper()
	return string(roh) + "\n" + strings.Join(pdftest.Texte(t, roh), "\n")
}

func testBescheid() BescheidBrief {
	return BescheidBrief{
		Schule: SchuleInfo{
			Name: "Erika-Muster-Schule", Strasse: "Musterstraße 4", PLZ: "12345", Ort: "Beispielhausen",
		},
		Empfaenger: BescheidEmpfaenger{
			Anrede:  "Sehr geehrte Erziehungsberechtigte,",
			AnZeile: BescheidAnAnErzieher,
			Name:    "Ayşe Demir",
			Strasse: "Musterweg 12",
			PLZ:     "12345",
			Ort:     "Beispielhausen",
		},
		Geschaeftszeichen: "LMF-2026-014",
		Bearbeiter:        "Frau Beispiel",
		Durchwahl:         "01234 5678-23",
		BriefDatum:        time.Date(2026, 9, 10, 0, 0, 0, 0, time.Local),
		FristBis:          time.Date(2026, 10, 8, 0, 0, 0, 0, time.Local),
		NichtZurueckgegeben: []BescheidPosition{
			{SchuelerName: "Ayşe Demir", Titel: "Mathematik 7", ISBN: "978-3-12-733071-6", Betrag: 2490},
			{SchuelerName: "Ayşe Demir", Titel: "Deutschbuch 8 — Sprach- und Lesebuch", ISBN: "978-3-06-062477-3", Betrag: 1850},
		},
		Beschaedigt: []BescheidPosition{
			{SchuelerName: "Ayşe Demir", Titel: "Englisch Green Line 7", ISBN: "978-3-12-834271-0", Betrag: 1200},
		},
		Gesamtbetrag:   5540,
		Zahlstelle:     "HCC-Schulbereich bei der Landesbank Hessen-Thüringen",
		Bankverbindung: "Konto-Nr. 1002401\nBankleitzahl 500 500 00\nIBAN DE86500500000001002401\nBIC HELADEFFXXX",
		Referenznummer: "4711 2026 1234 0001",
		Aufsicht:       "Staatlichen Schulamt für den Musterkreis und den Beispielkreis, Beispielallee 1-11, 12349 Musterheim",
		Schulleitung:   "Dr. M. Beispiel, Schulleiterin",
	}
}

// Der Wortlaut der Vorlage, Satz für Satz. Geprüft werden Anker, Wortgruppen, die im
// Strom am Stück stehen; ganze Absätze bricht gofpdf um.
func TestBescheidTraegtDenWortlautDerVorlage(t *testing.T) {
	roh, err := ErzeugeBescheid(testBescheid())
	if err != nil {
		t.Fatalf("Bescheid erzeugen: %v", err)
	}
	text := pdfText(t, roh)

	anker := []string{
		// Betreff
		"Nutzungsverh", "Schadenersatzforderung",
		// Die beiden einleitenden Absätze
		"Lernmittelfreiheit", "Eigentum des Landes",
		"pfleglich zu behandeln",
		"Bei Verlust oder Besch",
		// Beide Fallgruppen samt Einleitung
		"Sie haben/Ihr Kind hat die Lernmittel",
		"nicht ordnungsgem", "so stark besch",
		"Folgende Lernmittel sind betroffen",
		// Die Bitte-Sätze mit dem Fristdatum
		"Ich bitte um R", "Wiederbeschaffungspreises", "08.10.2026",
		// Zahlung
		"Gesamtbetrag", "55,40", "HCC-Schulbereich",
		"IBAN DE86500500000001002401", "BIC HELADEFFXXX",
		"Referenz-Nr", "4711 2026 1234 0001",
		// Androhung und Schluss
		"Verwaltungsvollstreckungsverfahrens",
		"Mit freundlichen Gr", "Schulleiterin",
		"Rechtsbehelfsbelehrung", "innerhalb eines Monats", "Widerspruch",
		// Tabellenkopf und Inhalt
		"Titel", "ISBN", "Preis", "Mathematik 7", "978-3-12-733071-6", "24,90",
		// Kopf und Anschrift
		"Erika-Muster-Schule", "Musterweg 12", "12345 Beispielhausen",
		"An die Erziehungsberechtigten",
		// Angaben neben der Anschrift und der Tag des Briefs
		"Gesch", "Bearbeiter", "Durchwahl", "Beispielhausen, den 10.09.2026",
	}
	for _, a := range anker {
		if !strings.Contains(text, a) {
			t.Errorf("%q steht nicht im Bescheid", a)
		}
	}

	// Die Ausfüllhilfe der Vorlage gehört nicht auf den fertigen Brief.
	for _, unerwuenscht := range []string{"4stellig", "E N T W U R F", "Summe Tabelle"} {
		if strings.Contains(text, unerwuenscht) {
			t.Errorf("%q ist ein Feld der Vorlage und darf im Brief nicht stehen", unerwuenscht)
		}
	}
}

// Eine Fallgruppe ohne Positionen erscheint gar nicht: Ein Kästchen mit leerer Tabelle
// wäre ein unausgefülltes Formular, kein Bescheid.
func TestBescheidZeigtNurBelegteFallgruppen(t *testing.T) {
	b := testBescheid()
	b.Beschaedigt = nil
	text := pdfText(t, mussErzeugen(t, b))
	if !strings.Contains(text, "nicht ordnungsgem") {
		t.Error("die belegte Gruppe fehlt")
	}
	if strings.Contains(text, "so stark besch") {
		t.Error("die leere Gruppe „beschädigt\" steht trotzdem im Brief")
	}

	b = testBescheid()
	b.NichtZurueckgegeben = nil
	text = pdfText(t, mussErzeugen(t, b))
	if strings.Contains(text, "nicht ordnungsgem") {
		t.Error("die leere Gruppe „nicht zurückgegeben\" steht trotzdem im Brief")
	}
	if !strings.Contains(text, "so stark besch") {
		t.Error("die belegte Gruppe fehlt")
	}
}

// Fehlt die Anschrift, sagt der Brief es an der Stelle, an der sie stehen müsste, nach
// derselben Regel wie beim Eltern-Mahnbrief. Ein Bescheid ohne Empfänger darf nicht
// aussehen wie ein vollständiger.
func TestBescheidOhneAnschriftSagtEs(t *testing.T) {
	b := testBescheid()
	b.Empfaenger.Strasse = ""
	b.Empfaenger.Ort = ""
	text := pdfText(t, mussErzeugen(t, b))
	if !strings.Contains(text, "Keine Adresse hinterlegt") {
		t.Error("der Brief verschweigt die fehlende Anschrift")
	}
}

// Leere freiwillige Angaben lassen ihre Zeile weg, statt ein leeres Etikett zu drucken.
func TestBescheidLaesstLeereInfozeilenWeg(t *testing.T) {
	b := testBescheid()
	b.Geschaeftszeichen = ""
	b.Bearbeiter = ""
	b.Durchwahl = ""
	text := pdfText(t, mussErzeugen(t, b))
	for _, weg := range []string{"Bearbeiter", "Durchwahl"} {
		if strings.Contains(text, weg) {
			t.Errorf("%q steht im Brief, obwohl die Angabe leer ist", weg)
		}
	}
}

func mussErzeugen(t *testing.T, b BescheidBrief) []byte {
	t.Helper()
	roh, err := ErzeugeBescheid(b)
	if err != nil {
		t.Fatalf("Bescheid erzeugen: %v", err)
	}
	return roh
}

// Zum Ansehen mit eigenen Augen: BESCHEID_PDF_AUSGABE=/tmp/bescheid.pdf go test -run Muster
func TestBescheidMusterSchreiben(t *testing.T) {
	ziel := os.Getenv("BESCHEID_PDF_AUSGABE")
	if ziel == "" {
		t.Skip("BESCHEID_PDF_AUSGABE nicht gesetzt")
	}
	if err := os.WriteFile(ziel, mussErzeugen(t, testBescheid()), 0o600); err != nil {
		t.Fatalf("schreiben: %v", err)
	}
	t.Logf("Muster geschrieben: %s", ziel)
}

// Die Tabelle über zwei Seiten trägt auf jeder ihre Spaltenköpfe, und keine Seite bleibt leer.
// Geprüft wird Seite für Seite: Im Text des ganzen Dokuments steht alles, auch wenn die Köpfe
// fehlen.
func TestBescheidZerreisstDieTabelleNicht(t *testing.T) {
	b := testBescheid()
	// So viele Positionen, dass die Tabelle sicher über den Seitenrand hinausgeht.
	b.NichtZurueckgegeben = nil
	for i := 0; i < 25; i++ {
		b.NichtZurueckgegeben = append(b.NichtZurueckgegeben, BescheidPosition{
			SchuelerName: "Ayşe Demir",
			Titel:        fmt.Sprintf("Lernmittel Nummer %d", i+1),
			ISBN:         fmt.Sprintf("978-3-12-7330%02d-6", i),
			Betrag:       990,
		})
	}
	b.Beschaedigt = nil

	seiten := pdftest.TexteJeSeite(t, mussErzeugen(t, b))
	if len(seiten) < 2 {
		t.Fatalf("nur %d Seite(n) — der Fall „Tabelle über den Seitenrand\" wird nicht geprüft", len(seiten))
	}

	for nr, texte := range seiten {
		seite := strings.Join(texte, "\n")
		if strings.Contains(seite, "978-3-12-7330") && !strings.Contains(seite, "Name des/der Schülers/Schülerin") {
			t.Errorf("Seite %d trägt Tabellenzeilen, aber keine Spaltenköpfe", nr+1)
		}
		// Auf jeder Folgeseite stehen Empfänger und Seitenzahl; mehr muss es sein.
		if len(texte) <= 2 {
			t.Errorf("Seite %d ist leer (nur %d Textstück(e)) — der Umbruch hat eine Lücke gerissen", nr+1, len(texte))
		}
	}
}

// Namen mit Zeichen außerhalb von cp1252 kommen mit allen Buchstaben aufs Papier.
//
// In einer Standardschrift würde „Ayşe" zu „Ay.e": Sie kennt das ş nicht, wie beim Etikett für
// Schüler, und ein Bescheid mit entstelltem Namen ist ein fehlerhafter Bescheid.
func TestBescheidDrucktZeichenAusserhalbVonCp1252(t *testing.T) {
	b := testBescheid()
	b.Empfaenger.Name = "Ayşe Öztürk-Ćurić"
	b.NichtZurueckgegeben = []BescheidPosition{
		{SchuelerName: "Ayşe Öztürk-Ćurić", Titel: "Mathematik 7", ISBN: "978-3-12-733071-6", Betrag: 2490},
	}
	b.Beschaedigt = nil

	text := pdfText(t, mussErzeugen(t, b))
	for _, entstellt := range []string{"Ay.e", ".uri", "Ayse", "Curic"} {
		if strings.Contains(text, entstellt) {
			t.Errorf("%q steht im Brief statt des Namens mit allen Buchstaben", entstellt)
		}
	}
	if !strings.Contains(text, "Ayşe Öztürk-Ćurić") {
		t.Errorf("„Ayşe Öztürk-Ćurić“ steht nicht im Brief:\n%s", text[:min(600, len(text))])
	}
}

// „§ 153 Abs. 2“ liest sich nur zusammen. Ein gewöhnliches Leerzeichen darin ließe die Nummer oder
// den Absatz in die nächste Zeile fallen, sobald ein längerer Name den Umbruch verschiebt.
func TestBescheid_ParagraphBleibtBeiSeinerNummer(t *testing.T) {
	paragraphen := 0
	for _, zeile := range pdftest.Texte(t, mussErzeugen(t, testBescheid())) {
		paragraphen += strings.Count(zeile, "§")
		for _, zeichen := range []string{"§", "Abs."} {
			if strings.Contains(zeile, zeichen+" ") || strings.HasSuffix(zeile, zeichen) {
				t.Errorf("in %q trennt der Umbruch %q von seiner Nummer", zeile, zeichen)
			}
		}
		if strings.HasPrefix(zeile, "Abs.") {
			t.Errorf("%q beginnt mit dem Absatz, der Paragraf steht in der Zeile darüber", zeile)
		}
	}
	if paragraphen < 6 {
		t.Fatalf("nur %d Paragraphen gelesen, der Wortlaut nennt mehr", paragraphen)
	}
}

// Betrag, Konto und Referenznummer stehen auf einer Seite, wo immer der Text darüber endet.
func TestBescheid_ZahlungBleibtZusammen(t *testing.T) {
	umgebrochen := 0
	for anzahl := 1; anzahl <= 12; anzahl++ {
		b := testBescheid()
		b.Beschaedigt, b.NichtZurueckgegeben = nil, nil
		for range anzahl {
			b.NichtZurueckgegeben = append(b.NichtZurueckgegeben, BescheidPosition{SchuelerName: "Ayşe Demir", Titel: "Mathematik 7", ISBN: "978-3-12-733071-6", Betrag: 2490})
		}
		for nr, seite := range leseBlatt(t, mussDrucken(t)(ErzeugeBescheid(b))) {
			if _, da := seite.finde("Der Gesamtbetrag"); !da {
				continue
			}
			umgebrochen += nr
			for _, zeile := range append(strings.Split(b.Bankverbindung, "\n"), bescheidReferenz, b.Referenznummer) {
				if _, da := seite.finde(strings.TrimSpace(zeile)); !da {
					t.Errorf("mit %d Büchern steht %q nicht auf der Seite des Gesamtbetrags", anzahl, zeile)
				}
			}
		}
	}
	if umgebrochen == 0 {
		t.Error("die Zahlung stand nie auf der zweiten Seite: Die Probe prüft nichts")
	}
}
