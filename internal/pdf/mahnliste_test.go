package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/coverdatei"
	"bibliothek/internal/pkg/imageutil"
)

// Die Mahnliste, geprüft am gedruckten Blatt. Der Erzeuger kennt weder Klassen noch Abfragen:
// Er druckt je Schüler eine Seite aus dem, was seine Eingabe trägt. Dass die Tür sie richtig
// füllt, prüft internal/api/mahnwesen/mahnwesen_mail_test.go.

// mahnlisteUmgebung legt ein Arbeitsverzeichnis mit dem Ordner der Cover an. Der Erzeuger sucht
// ein Cover vom Arbeitsverzeichnis des Servers aus.
func mahnlisteUmgebung(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.Mkdir(coverdatei.Wurzel, 0o750); err != nil {
		t.Fatalf("Ordner der Cover anlegen: %v", err)
	}
}

// schreibeCoverDatei legt ein Cover als WebP ab, wie der Abruf der Cover es tut
// (internal/pkg/coverquelle/abruf.go), und liefert die Adresse, wie sie am Titel steht.
func schreibeCoverDatei(t *testing.T, name string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 60, 90))
	for y := 0; y < 90; y++ {
		for x := 0; x < 60; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 2), B: uint8(x + y), A: 255})
		}
	}
	daten, err := imageutil.ErzeugeWebP(img, 80)
	if err != nil {
		t.Fatalf("WebP schreiben: %v", err)
	}
	if err := os.WriteFile(filepath.Join(coverdatei.Wurzel, name), daten, 0o600); err != nil {
		t.Fatalf("Cover ablegen: %v", err)
	}
	return "/" + coverdatei.Wurzel + "/" + name
}

// mahnlisteMit baut eine Liste mit einem Schüler und einem Buch über der Frist.
func mahnlisteMit(coverURL string) []MahnlisteSchueler {
	return []MahnlisteSchueler{{
		Name:   "Test Schüler",
		Klasse: "07B",
		Medien: []MahnlisteMedium{{
			Titel:            "Das überfällige Buch",
			Autor:            "A. Utor",
			Barcode:          "B-0001",
			CoverURL:         coverURL,
			FaelligAm:        "01.06.2026",
			TageUeberfaellig: 21,
		}},
	}}
}

func mahnliste(t *testing.T, schueler []MahnlisteSchueler) []byte {
	t.Helper()
	roh, err := ErzeugeMahnliste(schueler)
	if err != nil {
		t.Fatalf("Mahnliste drucken: %v", err)
	}
	pdftest.IstPDF(t, roh, "Mahnliste")
	return roh
}

// gofpdf erkennt den Bildtyp an der Dateiendung und liest kein WebP. Der Fehler bliebe am
// Dokument stehen und kostete bei Output die ganze Liste.
func TestMahnliste_WebPCoverBrichtDasDokumentNicht(t *testing.T) {
	mahnlisteUmgebung(t)
	coverURL := schreibeCoverDatei(t, "cover_auto_9780000000163.webp")

	mitCover := mahnliste(t, mahnlisteMit(coverURL))
	ohneCover := mahnliste(t, mahnlisteMit(""))

	// Ein still weggelassenes Cover bestünde den Test sonst auch. Das Bild des Strichcodes
	// tragen beide Blätter, deshalb zählt das zweite Bild.
	if n := bytes.Count(mitCover, []byte("/Subtype /Image")); n != 2 {
		t.Errorf("Blatt mit Cover trägt %d Bilder, erwartet 2 (Cover und Strichcode)", n)
	}
	if n := bytes.Count(ohneCover, []byte("/Subtype /Image")); n != 1 {
		t.Errorf("Blatt ohne Cover trägt %d Bilder, erwartet 1 (Strichcode)", n)
	}
}

// Was auch immer im Ordner der Cover liegt: Die Liste wird gedruckt, mit allem außer dem Bild.
func TestMahnliste_DefektesCoverKostetNurDasBild(t *testing.T) {
	mahnlisteUmgebung(t)
	kaputt := filepath.Join(coverdatei.Wurzel, "cover_kaputt.webp")
	if err := os.WriteFile(kaputt, []byte("das ist kein bild"), 0o600); err != nil {
		t.Fatalf("Datei ablegen: %v", err)
	}

	roh := mahnliste(t, mahnlisteMit("/"+coverdatei.Wurzel+"/cover_kaputt.webp"))

	pruefeBlatt(t, blattText(t, roh), []string{"Test Schüler", "Das überfällige Buch", "B-0001", "21 Tage"}, nil)
	if n := bytes.Count(roh, []byte("/Subtype /Image")); n != 1 {
		t.Errorf("Blatt trägt %d Bilder, erwartet 1 (nur der Strichcode)", n)
	}
}

// Mehrere Exemplare desselben Titels über der Frist: Das Cover steht einmal im Dokument.
func TestMahnliste_MehrfachesCoverWirdEinmalEingebettet(t *testing.T) {
	mahnlisteUmgebung(t)
	coverURL := schreibeCoverDatei(t, "cover_doppelt.webp")

	schueler := mahnlisteMit(coverURL)
	zweites := schueler[0].Medien[0]
	zweites.Barcode = "B-0002"
	schueler[0].Medien = append(schueler[0].Medien, zweites)

	roh := mahnliste(t, schueler)

	// Zwei Strichcodes und ein Cover.
	if n := bytes.Count(roh, []byte("/Subtype /Image")); n != 3 {
		t.Errorf("Blatt trägt %d Bilder, erwartet 3 (zwei Strichcodes, ein Cover)", n)
	}
}

func TestMahnliste_JeSchuelerEineSeiteMitSeinenBuechern(t *testing.T) {
	roh := mahnliste(t, []MahnlisteSchueler{
		{Name: "Anna Apfel", Klasse: "05F", Medien: []MahnlisteMedium{
			{Titel: "Gregs Tagebuch", Autor: "Jeff Kinney", Barcode: "B-00042", FaelligAm: "01.06.2026", TageUeberfaellig: 9},
		}},
		{Name: "Ben Birne", Klasse: "Ehemalige", Medien: []MahnlisteMedium{
			{Titel: "Atlas", Autor: "Diercke", Barcode: "B-00815", FaelligAm: "12.05.2026", TageUeberfaellig: 29},
			{Titel: "Mathebuch 7", Autor: "Lambacher", Barcode: "B-00816", FaelligAm: "13.05.2026", TageUeberfaellig: 28},
		}},
	})

	seiten := pdftest.TexteJeSeite(t, roh)
	if len(seiten) != 2 {
		t.Fatalf("%d Seiten, erwartet 2 (je Schüler eine)", len(seiten))
	}
	pruefeBlatt(t, strings.Join(seiten[0], "\n"), []string{
		"Anna Apfel", "05F", "Bitte gib das folgende Medium umgehend in der Schulbibliothek ab.",
		"Gregs Tagebuch", "Jeff Kinney", "B-00042", "01.06.2026", "9 Tage",
	}, []string{"Ben Birne", "Ehemalige", "Atlas", "B-00815", "Medien", "folgenden 1"})
	pruefeBlatt(t, strings.Join(seiten[1], "\n"), []string{
		"Ben Birne", "Ehemalige", "Bitte gib die folgenden 2 Medien umgehend in der Schulbibliothek ab.",
		"Atlas", "Diercke", "B-00815", "12.05.2026", "29 Tage",
		"Mathebuch 7", "Lambacher", "B-00816", "13.05.2026", "28 Tage",
	}, []string{"Anna Apfel", "05F", "Gregs Tagebuch", "B-00042"})

	// Name und Klasse stehen hinter ihrem Wort, die Spalten einer Zeile in der Reihenfolge der Köpfe.
	gesetzt := strings.Join(pdftest.TexteInReihenfolge(t, roh), " | ")
	for _, zeile := range []string{
		"Name | Anna Apfel | Klasse | 05F",
		"Buchtitel | Autor | Barcode | Fällig | Tage überfällig",
		"Gregs Tagebuch | Jeff Kinney | B-00042 | 01.06.2026 | 9 Tage",
		"Atlas | Diercke | B-00815 | 12.05.2026 | 29 Tage | Mathebuch 7 | Lambacher | B-00816 | 13.05.2026 | 28 Tage",
	} {
		if !strings.Contains(gesetzt, zeile) {
			t.Errorf("auf dem Blatt fehlt die Folge %q:\n%s", zeile, gesetzt)
		}
	}
}

func TestMahnliste_OhneSchuelerSagtEs(t *testing.T) {
	for name, schueler := range map[string][]MahnlisteSchueler{"keine Liste": nil, "leere Liste": {}} {
		seiten := pdftest.TexteJeSeite(t, mahnliste(t, schueler))
		if len(seiten) != 1 || len(seiten[0]) != 1 || seiten[0][0] != "Keine überfälligen Ausleihen vorhanden." {
			t.Errorf("%s: gedruckt %q, erwartet eine Seite mit dem Satz, dass nichts überfällig ist", name, seiten)
		}
	}
}

// Titel und Autor stehen gekürzt mit Auslassungszeichen da, sobald sie gedruckt breiter wären als
// ihre Spalte. Gemessen wird die Breite und nicht die Zahl der Zeichen: 30 breite Buchstaben
// passen nicht in die Spalte des Titels, 60 schmale schon. Ein Name mit Buchstaben
// außerhalb von cp1252 steht mit allen Buchstaben da.
func TestMahnliste_TitelUndAutorBleibenInIhrerSpalte(t *testing.T) {
	medien := []MahnlisteMedium{
		{Titel: strings.Repeat("W", 30), Autor: strings.Repeat("M", 15), Barcode: "B-1"},
		{Titel: strings.Repeat("i", 60), Autor: strings.Repeat("l", 30), Barcode: "B-2"},
		{Titel: "Seydlitz – Geographie Gymnasium Hessen, Schülerband für die Klassen 5 und 6", Autor: "Annegret Müller-Lüdenscheidt und Kollegen", Barcode: "B-3"},
		{Titel: "Kurz", Autor: "A. Utor", Barcode: "B-4"},
	}
	texte := pdftest.TexteInReihenfolge(t, mahnliste(t, []MahnlisteSchueler{{Name: "Şafak Łukasz", Klasse: "07B", Medien: medien}}))
	if !strings.Contains(strings.Join(texte, "\n"), "Şafak Łukasz") {
		t.Errorf("der Name steht nicht lesbar auf dem Blatt: %q", texte)
	}

	gekuerzt := map[string]bool{}
	for stelle, text := range texte {
		for _, med := range medien {
			if text != med.Barcode {
				continue
			}
			// Vor der Nummer des Strichcodes stehen Titel und Autor der Zeile.
			titel, autor := texte[stelle-2], texte[stelle-1]
			pdftest.InSpalte(t, titel, med.Titel, tabellenSchrift, mahnlisteSpalteTitel-2*berichtZellRand)
			pdftest.InSpalte(t, autor, med.Autor, tabellenSchrift, mahnlisteSpalteAutor-2*berichtZellRand)
			gekuerzt[med.Barcode+" Titel"] = titel != med.Titel
			gekuerzt[med.Barcode+" Autor"] = autor != med.Autor
		}
	}
	erwartet := map[string]bool{
		"B-1 Titel": true, "B-1 Autor": true,
		"B-2 Titel": false, "B-2 Autor": false,
		"B-3 Titel": true, "B-3 Autor": true,
		"B-4 Titel": false, "B-4 Autor": false,
	}
	if fmt.Sprint(gekuerzt) != fmt.Sprint(erwartet) {
		t.Errorf("gekürzt: %v\nerwartet: %v", gekuerzt, erwartet)
	}
}

// Ab 15 Tagen über der Frist steht die Zahl der Tage in Rot, bis 14 nicht.
func TestMahnliste_AbFuenfzehnTagenStehtDieZahlInRot(t *testing.T) {
	// So schreibt gofpdf die Farbe für Fehler in den Inhalt der Seite.
	r, g, b := farbeFehler.rgb()
	rot := fmt.Sprintf("%.3f %.3f %.3f rg", float64(r)/255, float64(g)/255, float64(b)/255)
	for _, f := range []struct {
		tage    int
		willRot bool
	}{{14, false}, {15, true}} {
		roh := mahnliste(t, []MahnlisteSchueler{{Name: "N", Klasse: "K", Medien: []MahnlisteMedium{
			{Titel: "T", Barcode: "B-1", TageUeberfaellig: f.tage},
		}}})
		if hat := bytes.Contains(pdftest.Inhalt(t, roh), []byte(rot)); hat != f.willRot {
			t.Errorf("%d Tage: Rot gesetzt = %v, erwartet %v", f.tage, hat, f.willRot)
		}
	}
}

// Ohne Barcode bleibt die Zelle leer; mit Barcode stehen Bild und Nummer da.
func TestMahnliste_BarcodeAlsBildUndNummer(t *testing.T) {
	mit := mahnliste(t, []MahnlisteSchueler{{Name: "N", Klasse: "K", Medien: []MahnlisteMedium{{Titel: "T", Barcode: "B-4711"}}}})
	ohne := mahnliste(t, []MahnlisteSchueler{{Name: "N", Klasse: "K", Medien: []MahnlisteMedium{{Titel: "T"}}}})

	if !bytes.Contains(mit, []byte("/Subtype /Image")) || !strings.Contains(blattText(t, mit), "B-4711") {
		t.Error("mit Barcode fehlt das Bild des Strichcodes oder die Nummer darunter")
	}
	if bytes.Contains(ohne, []byte("/Subtype /Image")) {
		t.Error("ohne Barcode trägt das Blatt ein Bild")
	}
}

// Wie im Mahnbrief füllt der Strichcode einer langen Nummer sein Feld mit zwei Pixeln je Strich;
// das Bild der 13 Ziffern aus der bisherigen Bibliothekssoftware bleibt, wie es ist.
func TestMahnliste_LangeNummerFuelltDasFeldDesStrichcodes(t *testing.T) {
	faelle := []struct{ nummer, bildbreite string }{
		{"0000000123456", "/Width 300\n"},
		{"ABCDEFGHIJKLM", "/Width 356\n"},
	}
	for _, f := range faelle {
		roh := mahnliste(t, []MahnlisteSchueler{{Name: "N", Klasse: "K", Medien: []MahnlisteMedium{{Titel: "T", Barcode: f.nummer}}}})
		if !bytes.Contains(roh, []byte(f.bildbreite)) {
			t.Errorf("ErzeugeMahnliste() mit der Nummer %q: kein Bild mit %q", f.nummer, strings.TrimSpace(f.bildbreite))
		}
	}
}

// langeMahnliste baut einen Schüler mit n Büchern, jedes mit Cover und eigenen Texten.
func langeMahnliste(n int, coverURL string) []MahnlisteSchueler {
	medien := make([]MahnlisteMedium, 0, n)
	for i := 1; i <= n; i++ {
		medien = append(medien, MahnlisteMedium{
			Titel: fmt.Sprintf("Titel %02d", i), Autor: fmt.Sprintf("Autor %02d", i), Barcode: fmt.Sprintf("B-9%03d", i),
			CoverURL: coverURL, FaelligAm: fmt.Sprintf("%02d.06.2026", i), TageUeberfaellig: 100 + i,
		})
	}
	return []MahnlisteSchueler{{Name: "Anna Apfel", Klasse: "05F", Medien: medien}}
}

// Eine Zeile setzt Cover, Strichcode und Nummer an feste Stellen. Bricht gofpdf mitten in ihr
// um, stehen ihre Teile auf drei Seiten; Schulbücher eines Jahres sind schnell mehr als zehn.
func TestMahnliste_LangeListeHaeltJedeZeileBeisammen(t *testing.T) {
	mahnlisteUmgebung(t)
	const anzahl = 25
	seiten := seitenMitOrten(t, mahnliste(t, langeMahnliste(anzahl, schreibeCoverDatei(t, "cover_lang.webp"))))

	// Eine Zeile ist 18 mm hoch; halb so viel über und unter dem Titel gehört zu ihr.
	const halbeZeile = 18.0 / 2 / 25.4 * 72
	gefunden := 0
	var jeSeite []int
	for nr, seite := range seiten {
		zeilen := 0
		for i := 1; i <= anzahl; i++ {
			titelHoehe, da := seite.texte[fmt.Sprintf("Titel %02d", i)]
			if !da {
				continue
			}
			zeilen++
			for _, teil := range []string{fmt.Sprintf("Autor %02d", i), fmt.Sprintf("B-9%03d", i), fmt.Sprintf("%02d.06.2026", i), fmt.Sprintf("%d Tage", 100+i)} {
				hoehe, da := seite.texte[teil]
				if !da {
					t.Errorf("Seite %d: %q steht nicht auf der Seite seines Titels", nr+1, teil)
				} else if math.Abs(hoehe-titelHoehe) > halbeZeile {
					t.Errorf("Seite %d: %q steht %.0f Punkt neben seinem Titel", nr+1, teil, hoehe-titelHoehe)
				}
			}
			if bilder := seite.bilderInDerZeile(titelHoehe, halbeZeile); bilder != 2 {
				t.Errorf("Seite %d, Zeile %d: %d Bilder in der Zeile, erwartet Cover und Strichcode", nr+1, i, bilder)
			}
		}
		gefunden += zeilen
		jeSeite = append(jeSeite, zeilen)
		if _, koepfe := seite.texte["Buchtitel"]; zeilen > 0 && !koepfe {
			t.Errorf("Seite %d: %d Zeilen ohne Spaltenköpfe", nr+1, zeilen)
		}
		if _, fortsetzung := seite.texte["Fortsetzung: Anna Apfel, 05F"]; fortsetzung != (nr > 0) {
			t.Errorf("Seite %d: Fortsetzung mit Name und Klasse = %v, erwartet ab der zweiten Seite", nr+1, fortsetzung)
		}
		if len(seite.bildMitten) != 2*zeilen {
			t.Errorf("Seite %d: %d Bilder bei %d Zeilen", nr+1, len(seite.bildMitten), zeilen)
		}
	}
	if gefunden != anzahl {
		t.Errorf("%d Zeilen gedruckt, erwartet %d", gefunden, anzahl)
	}
	if fmt.Sprint(jeSeite) != "[10 12 3]" {
		t.Errorf("Zeilen je Seite: %v, erwartet [10 12 3]", jeSeite)
	}
}

// Bis zehn Bücher bleibt es eine Seite. Die Fußzeile steht nie allein auf einem Blatt: Jede
// Seite trägt mindestens eine Zeile, die letzte dazu die Fußzeile.
func TestMahnliste_FusszeileStehtBeiDerLetztenZeile(t *testing.T) {
	const fuss = "Bei Fragen wende dich bitte an das Bibliotheksteam."
	for n := 1; n <= 40; n++ {
		seiten := pdftest.TexteJeSeite(t, mahnliste(t, langeMahnliste(n, "")))
		wieViele := 1 + (max(n, 10)-10+11)/12
		if len(seiten) != wieViele {
			t.Errorf("%d Bücher: %d Seiten, erwartet %d", n, len(seiten), wieViele)
		}
		for nr, seite := range seiten {
			text := strings.Join(seite, "\n")
			if !strings.Contains(text, "Titel ") {
				t.Errorf("%d Bücher, Seite %d: keine Zeile auf der Seite:\n%s", n, nr+1, text)
			}
			if strings.Contains(text, fuss) != (nr == len(seiten)-1) {
				t.Errorf("%d Bücher, Seite %d von %d: Fußzeile = %v, erwartet nur auf der letzten", n, nr+1, len(seiten), strings.Contains(text, fuss))
			}
		}
	}
}

// Ohne Klasse nennt die Folgeseite nur den Namen, ohne ein Komma ins Leere.
func TestMahnliste_FortsetzungOhneKlasseNenntNurDenNamen(t *testing.T) {
	schueler := langeMahnliste(11, "")
	schueler[0].Klasse = ""
	seiten := pdftest.TexteJeSeite(t, mahnliste(t, schueler))
	if len(seiten) != 2 {
		t.Fatalf("%d Seiten, erwartet 2", len(seiten))
	}
	fortsetzung := ""
	for _, text := range seiten[1] {
		if strings.HasPrefix(text, "Fortsetzung") {
			fortsetzung = text
		}
	}
	if fortsetzung != "Fortsetzung: Anna Apfel" {
		t.Errorf("Folgeseite beginnt mit %q, erwartet %q", fortsetzung, "Fortsetzung: Anna Apfel")
	}
}

// Das Cover steht im Seitenverhältnis des Bilds in seiner Zelle, nicht auf ihr Maß gestreckt:
// Ein Bild von 60 × 90 Punkten ist in 7 × 17 mm Platz 7 mm breit und 10,5 mm hoch.
func TestMahnliste_CoverBehaeltSeinSeitenverhaeltnis(t *testing.T) {
	mahnlisteUmgebung(t)
	roh := mahnliste(t, mahnlisteMit(schreibeCoverDatei(t, "cover_form.webp")))

	const mm = 72 / 25.4
	gefunden := false
	for _, m := range bildOrt.FindAllSubmatch(pdftest.Inhalt(t, roh), -1) {
		breite, hoehe := zahl(t, string(m[1]))/mm, zahl(t, string(m[2]))/mm
		if breite > 20 {
			continue // der Strichcode
		}
		gefunden = true
		if math.Abs(breite-7) > 0.05 || math.Abs(hoehe-10.5) > 0.05 {
			t.Errorf("Cover ist %.1f × %.1f mm, erwartet 7 × 10,5", breite, hoehe)
		}
	}
	if !gefunden {
		t.Error("kein Cover auf dem Blatt")
	}
}
