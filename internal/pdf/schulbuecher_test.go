package pdf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/pdfzeichen"
)

// Bildplatzierungen im Inhaltsstrom: `q 10.00 0 0 15.00 17.00 260.00 cm /I1 Do Q`.
// Die vierte Zahl ist die Höhe, die sechste die y-Position von unten (PDF-Koordinaten).
var bildMatrix = regexp.MustCompile(`([0-9.]+) 0 0 ([0-9.]+) ([0-9.]+) ([0-9.]+) cm`)

// Hält den Seitenumbruch fest.
//
// gofpdf prüft den Umbruch erst in der ersten Zelle der Tabelle. Das Cover wird aber mit fester
// Position gezeichnet und ginge deshalb noch auf die alte Seite, während seine Zeile schon auf
// der neuen steht: Ab der 14. Zeile klebte auf jedem Blattende ein herrenloses Cover im Fußsteg,
// und die zugehörige Zeile hätte oben ein leeres Bildkästchen, was aussieht wie „für dieses Buch
// ist kein Cover hinterlegt". Der Test an Postgres sieht das nicht: drei Titel, eine Seite.
func TestErzeugeSchulbuecher_CoverBleibtBeiSeinerZeile(t *testing.T) {
	// coverdatei liest relativ zum Arbeitsverzeichnis; ein eigenes uploads/ mit einem
	// echten Bild darin macht den Cover-Pfad im Test begehbar.
	verzeichnis := t.TempDir()
	t.Chdir(verzeichnis)
	if err := os.MkdirAll(filepath.Join(verzeichnis, "uploads"), 0o750); err != nil {
		t.Fatal(err)
	}
	bild := image.NewRGBA(image.Rect(0, 0, 40, 60))
	for y := 0; y < 60; y++ {
		for x := 0; x < 40; x++ {
			bild.Set(x, y, color.RGBA{R: 20, G: 60, B: 160, A: 255})
		}
	}
	var puffer bytes.Buffer
	if err := png.Encode(&puffer, bild); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(verzeichnis, "uploads", "cover.png"), puffer.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	titel := make([]Schulbuch, 0, 30)
	for i := 1; i <= 30; i++ {
		titel = append(titel, Schulbuch{
			Titel: fmt.Sprintf("Titel %02d", i), Autor: "Verlag",
			CoverURL: "/uploads/cover.png", Gesamt: i, Verfuegbar: i,
		})
	}

	doc, err := ErzeugeSchulbuecher(titel, "Biologie", "", testSchule())
	if err != nil {
		t.Fatal(err)
	}
	pdftest.IstPDF(t, doc, "Schulbuch-Export über mehrere Seiten")

	treffer := bildMatrix.FindAllStringSubmatch(string(pdftest.Inhalt(t, doc)), -1)
	if len(treffer) < 20 {
		t.Fatalf("erwartet ein Cover je Zeile, gefunden %d Bildplatzierungen — "+
			"der Detektor greift nicht mehr", len(treffer))
	}
	// Kein Bild darf in den Fußsteg ragen: Unterkante = y (von unten) muss mindestens
	// dem unteren Rand entsprechen. Mit dem alten Fehler lag ein Bild je Seite bei y≈5.
	for _, m := range treffer {
		y, err := strconv.ParseFloat(m[4], 64)
		if err != nil {
			t.Fatalf("Bildmatrix unlesbar: %v", m)
		}
		if y < 15 {
			t.Errorf("Cover ragt in den Fußsteg (y=%.1f von unten) — es gehört zur Zeile "+
				"auf der nächsten Seite, steht aber noch auf dieser", y)
		}
	}
}

func TestErzeugeSchulbuecher_Inhalt(t *testing.T) {
	titel := []Schulbuch{
		{
			Titel:       "Chemie Heute",
			Autor:       "Schroedel",
			ISBN:        "978-3-507-86221-0",
			Fach:        "Chemie",
			JahrgangVon: 8,
			JahrgangBis: 10,
			Zweig:       "G-Zweig",
			Gezaehlt:    "01.01.2023",
			Gesamt:      50,
			Verliehen:   30,
			Verfuegbar:  20,
		},
	}

	doc, err := ErzeugeSchulbuecher(titel, "Chemie", "Filter", testSchule())
	if err != nil {
		t.Fatal(err)
	}

	texte := pdftest.Texte(t, doc)

	erwartet := []string{
		"Chemie",
		"Chemie Heute",
		"Schroedel",
		"978-3-507-86221-0",
		"8–10",
		"G-Zweig",
		"01.01.2023",
		"50",
		"30",
		"20",
		"Filter · 1 Titel",
	}

	for _, e := range erwartet {
		gefunden := false
		for _, text := range texte {
			if strings.Contains(text, e) {
				gefunden = true
				break
			}
		}
		if !gefunden {
			t.Errorf("Erwarteter Text %q fehlt im PDF", e)
		}
	}
}

// Ein langer Titel läuft in seiner Spalte um und steht ganz da. Autor und Zweig sind einzeilig und
// enden mit Auslassungszeichen, sobald sie gedruckt breiter wären als ihre Spalte; hinter einem
// langen Autor steht noch, was bestellt ist.
func TestErzeugeSchulbuecher_Kuerzen(t *testing.T) {
	const (
		langerTitel = "DEUTSCHBUCH GYMNASIUM – ALLGEMEINE AUSGABE 2019, 5. SCHULJAHR, SCHÜLERBUCH MIT ARBEITSHEFT"
		langerAutor = "Annegret Müller-Lüdenscheidt, Bernd Kollege, Carla Kollegin und weitere"
		langerZweig = "Gymnasialzweig und Realschulzweig"
		bestellt    = " · 30 bestellt"
	)
	doc, err := ErzeugeSchulbuecher([]Schulbuch{
		{Titel: langerTitel, Autor: langerAutor, ISBN: "ISBN-PROBE-1", JahrgangVon: 7, JahrgangBis: 7, Zweig: langerZweig, ImZulauf: 30},
		{Titel: "Atlas", Autor: "Diercke", ISBN: "ISBN-PROBE-2", JahrgangVon: 7, JahrgangBis: 7, Zweig: "G"},
	}, "", "", testSchule())
	if err != nil {
		t.Fatal(err)
	}

	texte := pdftest.TexteInReihenfolge(t, doc)
	spalte := tabellenSpalte{Breite: titelBreite(false)}
	if linien := pruefeUmbruch(t, texte, langerTitel, spalte); linien < 2 {
		t.Errorf("der lange Titel steht in %d Linien, erwartet mehrere", linien)
	}
	// Vor der ISBN steht der Autor, hinter ihr Jahrgang und Zweig.
	stelle := slices.Index(texte, "ISBN-PROBE-1")
	if stelle < 1 || stelle+2 >= len(texte) {
		t.Fatalf("die erste Zeile fehlt: %q", texte)
	}
	zusatz, zweig := texte[stelle-1], texte[stelle+2]
	autor, da := strings.CutSuffix(zusatz, bestellt)
	if gekuerzt, istGekuerzt := strings.CutSuffix(autor, "…"); !da || !istGekuerzt || !strings.HasPrefix(langerAutor, gekuerzt) {
		t.Errorf("unter dem Titel steht %q, erwartet den gekürzten Autor und %q", zusatz, bestellt)
	}
	pdftest.InSpalte(t, zusatz, zusatz, zusatzSchrift, spalte.Breite-2*berichtZellRand)
	if zweig == langerZweig {
		t.Errorf("der Zweig steht ungekürzt da: %q", zweig)
	}
	pdftest.InSpalte(t, zweig, langerZweig, tabellenSchrift, spZweig-2*berichtZellRand)

	stelle = slices.Index(texte, "ISBN-PROBE-2")
	if titel, autor, zweig := texte[stelle-2], texte[stelle-1], texte[stelle+2]; titel != "Atlas" || autor != "Diercke" || zweig != "G" {
		t.Errorf("kurze Texte stehen als %q, %q und %q da", titel, autor, zweig)
	}
}

func TestErzeugeSchulbuecher_LeereAuswahl(t *testing.T) {
	doc, err := ErzeugeSchulbuecher(nil, "", "", testSchule())
	if err != nil {
		t.Fatal(err)
	}

	texte := pdftest.Texte(t, doc)

	gefunden := false
	for _, text := range texte {
		if text == "Keine Schulbücher in dieser Auswahl." {
			gefunden = true
			break
		}
	}

	if !gefunden {
		t.Errorf("Hinweistext für leere Auswahl fehlt im PDF")
	}
}

func TestErzeugeSchulbuecher_GezaehltSpalte(t *testing.T) {
	// 1. Ohne Gezaehlt
	titelOhne := []Schulbuch{{Titel: "Buch 1"}}
	docOhne, err := ErzeugeSchulbuecher(titelOhne, "", "", testSchule())
	if err != nil {
		t.Fatal(err)
	}
	texteOhne := pdftest.Texte(t, docOhne)
	for _, text := range texteOhne {
		if text == "Gezählt" {
			t.Errorf("Spalte 'Gezählt' darf nicht erscheinen, wenn kein Buch gezählt wurde")
		}
	}

	// 2. Mit Gezaehlt
	titelMit := []Schulbuch{{Titel: "Buch 1", Gezaehlt: "02.02.2022"}}
	docMit, err := ErzeugeSchulbuecher(titelMit, "", "", testSchule())
	if err != nil {
		t.Fatal(err)
	}
	texteMit := pdftest.Texte(t, docMit)
	gefunden := false
	for _, text := range texteMit {
		if text == "Gezählt" {
			gefunden = true
			break
		}
	}
	if !gefunden {
		t.Errorf("Spalte 'Gezählt' muss erscheinen, wenn mindestens ein Buch gezählt wurde")
	}
}

func TestErzeugeSchulbuecher_JahrgangText(t *testing.T) {
	faelle := []struct {
		name string
		t    Schulbuch
		want string
	}{
		{"0-0", Schulbuch{JahrgangVon: 0, JahrgangBis: 0}, ""},
		{"5-10 ist eine Angabe wie jede andere", Schulbuch{JahrgangVon: 5, JahrgangBis: 10}, "5–10"},
		{"Einzeljahrgang", Schulbuch{JahrgangVon: 7, JahrgangBis: 7}, "7"},
		{"Von-Bis", Schulbuch{JahrgangVon: 7, JahrgangBis: 13}, "7–13"},
	}

	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			got := jahrgangText(f.t)
			if got != f.want {
				t.Errorf("jahrgangText() = %v, erwartet %v", got, f.want)
			}
		})
	}
}

// Der Jahrgang im Ausdruck ist der Zwilling der Browser-Seite (frontend/src/lib/utils/format.js,
// jahrgangSpanne). Beide Seiten lesen dieselben Prüffälle (jahrgangSpanne.faelle.json) —
// rechnen sie verschieden, nennt der Ausdruck einen Jahrgang anders als Titelliste und Buchakte.
func TestJahrgangText_WieImBrowser(t *testing.T) {
	const faelleDatei = "../../frontend/src/lib/utils/jahrgangSpanne.faelle.json"
	roh, err := os.ReadFile(faelleDatei)
	if err != nil {
		t.Fatalf("Prüffälle lesen: %v", err)
	}
	var pruefung struct {
		Faelle []struct {
			Fall string `json:"fall"`
			Von  int    `json:"von"`
			Bis  int    `json:"bis"`
			Soll string `json:"soll"`
		} `json:"faelle"`
	}
	if err := json.Unmarshal(roh, &pruefung); err != nil {
		t.Fatalf("Prüffälle parsen: %v", err)
	}
	if len(pruefung.Faelle) == 0 {
		t.Fatal("keine Prüffälle gelesen — zeigt der Pfad noch auf jahrgangSpanne.faelle.json?")
	}
	for _, f := range pruefung.Faelle {
		if ist := jahrgangText(Schulbuch{JahrgangVon: f.Von, JahrgangBis: f.Bis}); ist != f.Soll {
			t.Errorf("%s: jahrgangText(%d, %d) = %q, erwartet %q", f.Fall, f.Von, f.Bis, ist, f.Soll)
		}
	}
	// Die Browser-Seite muss dieselbe Datei lesen, sonst prüft jede Seite ihre eigenen Fälle.
	vitest, err := os.ReadFile("../../frontend/src/lib/utils/format.test.js")
	if err != nil {
		t.Fatalf("format.test.js lesen: %v", err)
	}
	if !strings.Contains(string(vitest), "./jahrgangSpanne.faelle.json") {
		t.Error("format.test.js liest jahrgangSpanne.faelle.json nicht mehr ein")
	}
}

// Die Beschriftung einer Auflage im Ausdruck ist der Zwilling der Seite im Browser
// (frontend/src/lib/utils/auflagenText.js). Beide Seiten lesen dieselben Prüffälle
// (auflagenText.faelle.json, Bauart wie code39.faelle.json); rechneten sie verschieden, nennte
// das PDF eine Auflage anders als der Bildschirm.
func TestAuflagenBeschriftung_WieImBrowser(t *testing.T) {
	const faelleDatei = "../../frontend/src/lib/utils/auflagenText.faelle.json"
	roh, err := os.ReadFile(faelleDatei)
	if err != nil {
		t.Fatalf("Prüffälle lesen: %v", err)
	}
	var pruefung struct {
		Beschriftung []struct {
			Fall    string `json:"fall"`
			Auflage string `json:"auflage"`
			Jahr    int    `json:"jahr"`
			Soll    string `json:"soll"`
		} `json:"beschriftung"`
		Aufschluesselung []struct {
			Fall     string `json:"fall"`
			Auflagen []struct {
				Auflage string `json:"auflage"`
				Jahr    int    `json:"jahr"`
				Bestand int    `json:"bestand"`
			} `json:"auflagen"`
			Soll string `json:"soll"`
		} `json:"aufschluesselung"`
	}
	if err := json.Unmarshal(roh, &pruefung); err != nil {
		t.Fatalf("Prüffälle: %v", err)
	}
	if len(pruefung.Beschriftung) < 6 || len(pruefung.Aufschluesselung) < 2 {
		t.Fatalf("%d Beschriftungen, %d Aufschlüsselungen — erwartet mindestens 6 und 2: liest der Test "+
			"noch auf auflagenText.faelle.json?", len(pruefung.Beschriftung), len(pruefung.Aufschluesselung))
	}
	for _, f := range pruefung.Beschriftung {
		if ist := auflagenBeschriftung(f.Auflage, f.Jahr); ist != f.Soll {
			t.Errorf("%s: auflagenBeschriftung(%q, %d) = %q, erwartet %q", f.Fall, f.Auflage, f.Jahr, ist, f.Soll)
		}
	}
	for _, f := range pruefung.Aufschluesselung {
		auflagen := make([]SchulbuchAuflage, 0, len(f.Auflagen))
		for _, a := range f.Auflagen {
			auflagen = append(auflagen, SchulbuchAuflage{Auflage: a.Auflage, Erscheinungsjahr: a.Jahr, Gesamt: a.Bestand})
		}
		if ist := auflagenAufschluesselung(auflagen); ist != f.Soll {
			t.Errorf("%s: auflagenAufschluesselung = %q, erwartet %q", f.Fall, ist, f.Soll)
		}
	}

	// Liest die JavaScript-Seite dieselbe Datei? Sonst prüfte jede Seite nur sich selbst.
	vitest, err := os.ReadFile("../../frontend/src/lib/utils/auflagenText.test.js")
	if err != nil {
		t.Fatalf("Vitest lesen: %v", err)
	}
	if !strings.Contains(string(vitest), "./auflagenText.faelle.json") {
		t.Error("auflagenText.test.js liest auflagenText.faelle.json nicht mehr ein")
	}
}

// Ein Buch in mehreren Auflagen: Unter dem Titel steht im
// Ausdruck, woraus die Zahlen der Zeile bestehen — ein Buch ohne weitere Auflage bleibt, wie es
// war.
func TestErzeugeSchulbuecher_AuflagenUnterDemTitel(t *testing.T) {
	titel := []Schulbuch{
		{
			Titel: "Mathe 7", ISBN: "978-B2", Fach: "Mathematik", JahrgangVon: 7, JahrgangBis: 7,
			Gesamt: 58, Verliehen: 12, Verfuegbar: 46,
			Auflagen: []SchulbuchAuflage{
				{Auflage: "4. Aufl.", Erscheinungsjahr: 2023, Gesamt: 16},
				{Auflage: "3. Aufl.", Erscheinungsjahr: 2019, Gesamt: 42},
			},
		},
		{Titel: "Mathe 8", ISBN: "978-B8", Fach: "Mathematik", JahrgangVon: 8, JahrgangBis: 8, Gesamt: 5, Verfuegbar: 5},
	}
	doc, err := ErzeugeSchulbuecher(titel, "Mathematik", "", testSchule())
	if err != nil {
		t.Fatal(err)
	}
	texte := pdftest.Texte(t, doc)
	alles := strings.Join(texte, "\n")
	for _, e := range []string{"Mathe 7", "58", "Mathe 8"} {
		if !strings.Contains(alles, e) {
			t.Errorf("Erwarteter Text %q fehlt im PDF", e)
		}
	}
	// Die Aufschlüsselung bricht in der Titelspalte um, und pdftest liefert die Zeilen sortiert,
	// nicht in Lesereihenfolge: Der Satz muss aus einer oder zwei Zeilen zusammengehen.
	const soll = "Bestand aus 2 Auflagen: 16 Exemplare der 4. Aufl. · 2023, 42 Exemplare der 3. Aufl. · 2019"
	gefunden := false
	for _, a := range texte {
		for _, b := range append([]string{""}, texte...) {
			if strings.TrimSpace(a+" "+b) == soll {
				gefunden = true
			}
		}
	}
	if !gefunden {
		t.Errorf("Aufschlüsselung %q fehlt im PDF (Texte: %q)", soll, texte)
	}
	if n := strings.Count(alles, "Bestand aus"); n != 1 {
		t.Errorf("die Aufschlüsselung steht %d-mal im PDF — erwartet nur beim Buch in zwei Auflagen", n)
	}
}

// Was bestellt und noch nicht da ist, steht unter dem Titel, auch wenn schon Exemplare da sind: Die
// Zahlen der Zeile zählen es nicht mit, und wer das Blatt liest, bestellte es sonst ein zweites Mal.
// Titel und Zusatz stehen als Block auf einer Höhe mit den übrigen Spalten.
func TestErzeugeSchulbuecher_BestelltStehtUnterDemTitel(t *testing.T) {
	doc, err := ErzeugeSchulbuecher([]Schulbuch{
		{Titel: "Atome", ISBN: "9783000000011", ImZulauf: 30},
		{Titel: "Basen", ISBN: "9783000000028", Gesamt: 25, Verfuegbar: 25, ImZulauf: 5},
		{Titel: "Chemie", ISBN: "9783000000035", Gezaehlt: "21.12.2026", Gesamt: 42, Verfuegbar: 42, ImZulauf: 28, Auflagen: []SchulbuchAuflage{
			{Auflage: "2. Auflage", Erscheinungsjahr: 2026}, {Auflage: "1. Auflage", Erscheinungsjahr: 2019, Gesamt: 42},
		}},
		{Titel: "Dichte", ISBN: "9783000000042", Gesamt: 7, Verfuegbar: 7},
	}, "", "", testSchule())
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(strings.Join(pdftest.Texte(t, doc), "\n"), "bestellt"); n != 3 {
		t.Errorf("%d-mal „bestellt“, erwartet dreimal: nur, wo etwas bestellt ist", n)
	}
	seiten := seitenMitOrten(t, doc)
	if len(seiten) != 1 {
		t.Fatalf("%d Seiten, erwartet eine", len(seiten))
	}
	const mm = 72 / 25.4
	for _, f := range []struct {
		titel, isbn string
		darunter    []string
	}{
		{"Atome", "9783000000011", []string{"30 bestellt"}},
		{"Basen", "9783000000028", []string{"5 bestellt"}},
		{"Chemie", "9783000000035", []string{"28 bestellt", "Bestand aus 2 Auflagen: 0 Exemplare", "der 2. Auflage · 2026, 42 Exemplare der", "1. Auflage · 2019"}},
	} {
		oben := seiten[0].texte[f.titel]
		letzte := oben
		for _, zeile := range f.darunter {
			hoehe, da := seiten[0].texte[zeile]
			if !da || hoehe >= letzte {
				t.Errorf("%s: %q fehlt oder steht nicht unter der Zeile davor. Gedruckt: %q", f.titel, zeile, pdftest.Texte(t, doc))
				continue
			}
			letzte = hoehe
		}
		if ab := ((oben+letzte)/2 - seiten[0].texte[f.isbn]) / mm; ab < -0.5 || ab > 0.5 {
			t.Errorf("%s: Titel und Zusatz stehen %.1f mm neben der Mitte der Zeile", f.titel, ab)
		}
	}
}

// Ein Cover im Querformat bleibt in seiner Spalte. Skaliert nur über die Höhe, wäre es breiter
// als die Spalte und läge über dem Titel.
func TestErzeugeSchulbuecher_QuerformatBleibtInSeinerSpalte(t *testing.T) {
	verzeichnis := t.TempDir()
	t.Chdir(verzeichnis)
	if err := os.MkdirAll(filepath.Join(verzeichnis, "uploads"), 0o750); err != nil {
		t.Fatal(err)
	}
	bild := image.NewRGBA(image.Rect(0, 0, 120, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 120; x++ {
			bild.Set(x, y, color.RGBA{R: 160, G: 60, B: 20, A: 255})
		}
	}
	var puffer bytes.Buffer
	if err := png.Encode(&puffer, bild); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(verzeichnis, "uploads", "quer.png"), puffer.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	doc, err := ErzeugeSchulbuecher([]Schulbuch{{Titel: "Atlas", CoverURL: "/uploads/quer.png", Gesamt: 1}}, "Erdkunde", "", testSchule())
	if err != nil {
		t.Fatal(err)
	}
	const mm = 72 / 25.4
	treffer := bildMatrix.FindAllStringSubmatch(string(pdftest.Inhalt(t, doc)), -1)
	if len(treffer) != 1 {
		t.Fatalf("%d Bildplatzierungen, erwartet das eine Cover", len(treffer))
	}
	var masse [3]float64 // Breite, Höhe, linker Rand
	for i := range masse {
		zahl, err := strconv.ParseFloat(treffer[0][i+1], 64)
		if err != nil {
			t.Fatalf("Bildmatrix unlesbar: %v", treffer[0])
		}
		masse[i] = zahl
	}
	breite, hoehe, links := masse[0], masse[1], masse[2]
	if breite/mm > coverBrt+0.05 || hoehe/mm > coverH+0.05 {
		t.Errorf("Cover ist %.1f × %.1f mm, der Platz %.0f × %.0f", breite/mm, hoehe/mm, coverBrt, coverH)
	}
	if links/mm < blattRandLinks || (links+breite)/mm > blattRandLinks+spCover {
		t.Errorf("Cover reicht von %.1f bis %.1f mm, die Spalte von %.0f bis %.0f", links/mm, (links+breite)/mm, blattRandLinks, blattRandLinks+spCover)
	}
}

// Die Aufschlüsselung unter dem Titel hat höchstens drei Zeilen, auch in Großbuchstaben in der
// schmalen Titelspalte (mit der Spalte „Gezählt"); mit „1200 bestellt“ darüber füllt sie die
// Tabellenzeile, eine weitere stünde in der nächsten. Was passt, bleibt ungekürzt: zwei Auflagen,
// auch als „1. Auflage“ ausgeschrieben. Der Innenabstand ist der des Blatts; SplitText zieht ihn von
// der Breite ab.
func TestAuflagenText_HoechstensDreiZeilen(t *testing.T) {
	pdf := pdfzeichen.NewDokument()
	pdf.AddPage()
	pdf.SetFont(pdfzeichen.Schrift, "", zusatzSchrift)
	pdf.SetCellMargin(berichtZellRand)
	tr := pdfzeichen.Ersetze
	breite := titelBreite(true)

	gross := []SchulbuchAuflage{
		{Auflage: "AUSGABE HESSEN WWW", Erscheinungsjahr: 2019, Gesamt: 100},
		{Auflage: "AUSGABE HESSEN MMM", Erscheinungsjahr: 2020, Gesamt: 100},
		{Auflage: "AUSGABE HESSEN WWW", Erscheinungsjahr: 2021, Gesamt: 100},
	}
	text := auflagenText(pdf, tr, gross, breite)
	if n := len(pdf.SplitText(tr(text), breite)); n > 3 {
		t.Errorf("Aufschlüsselung in Großbuchstaben: %d Zeilen, erwartet höchstens 3: %q", n, text)
	}
	if !strings.HasSuffix(text, "…") {
		t.Errorf("Aufschlüsselung in Großbuchstaben ungekürzt: %q", text)
	}
	zusatz := zusatzzeilen(pdf, tr, Schulbuch{ImZulauf: 1200, Auflagen: gross}, breite)
	if hoehe := titelzeileH + float64(len(zusatz))*zusatzH; len(zusatz) != 4 || hoehe > zeilenH {
		t.Errorf("Titel mit %d Zeilen darunter braucht %.1f mm, die Tabellenzeile hat %.1f: %q", len(zusatz), hoehe, zeilenH, zusatz)
	}

	for _, ueblich := range [][]SchulbuchAuflage{
		{{Auflage: "4. Aufl.", Erscheinungsjahr: 2023, Gesamt: 16}, {Auflage: "3. Aufl.", Erscheinungsjahr: 2019, Gesamt: 42}},
		{{Auflage: "2. Auflage", Erscheinungsjahr: 2023, Gesamt: 16}, {Auflage: "1. Auflage", Erscheinungsjahr: 2019, Gesamt: 42}},
	} {
		if text, soll := auflagenText(pdf, tr, ueblich, breite), auflagenAufschluesselung(ueblich); text != soll {
			t.Errorf("auflagenText = %q, erwartet ungekürzt %q", text, soll)
		}
	}
}

// Mit dem Innenabstand der übrigen Blätter stehen ISBN, Jahrgang, Tag der Zählung, Zahlen und
// Spaltenköpfe ganz in ihren Spalten; gekürzt wird keiner davon.
func TestErzeugeSchulbuecher_SpaltenTragenIhrenInhalt(t *testing.T) {
	const isbn = "9783507862210"
	doc, err := ErzeugeSchulbuecher([]Schulbuch{{
		Titel: "Chemie Heute", ISBN: isbn, JahrgangVon: 10, JahrgangBis: 13,
		Gezaehlt: "21.12.2026", Gesamt: 120, Verliehen: 100, Verfuegbar: 20,
	}}, "", "", testSchule())
	if err != nil {
		t.Fatal(err)
	}
	inhalt := map[string]float64{isbn: spISBN, "10–13": spJg, "21.12.2026": spGezaehlt, "120": spZahl, "100": spZahl}
	koepfe := map[string]float64{"ISBN": spISBN, "Jahrg.": spJg, "Schulzweig": spZweig, "Gezählt": spGezaehlt, "Ges.": spZahl, "Verl.": spZahl, "Verf.": spZahl}
	for _, text := range pdftest.Texte(t, doc) {
		if spalte, ok := inhalt[text]; ok {
			pdftest.InSpalte(t, text, text, tabellenSchrift, spalte-2*berichtZellRand)
			delete(inhalt, text)
		}
		if spalte, ok := koepfe[text]; ok {
			pdftest.InSpalteFett(t, text, text, tabellenKopfSchrift, spalte-2*berichtZellRand)
			delete(koepfe, text)
		}
	}
	if len(inhalt)+len(koepfe) > 0 {
		t.Errorf("nicht ganz auf dem Blatt: %v %v", inhalt, koepfe)
	}
}
