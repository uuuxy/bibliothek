package pruefung_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// pdfRegeln nennt, was im Code eines Erzeugers nur an seiner Tür stehen darf (tuer leer: nirgends),
// und was es dort anrichtete.
var pdfRegeln = []struct{ muster, tuer, warum string }{
	{"gofpdf.New(", "internal/pkg/pdfzeichen/schrift.go", "Dokument ohne die eingebetteten Schriften; Form: pdfzeichen.NewDokument()"},
	{"gofpdf.NewCustom(", "", "Dokument ohne die eingebetteten Schriften; Form: pdfzeichen.NewDokument()"},
	{`SetFont("`, "", "Familie als Text, womöglich eine Standardschrift; Form: SetFont(pdfzeichen.Schrift, …)"},
	{"UnicodeTranslatorFromDescriptor(", "", "Übersetzer nach cp1252; Form: tr := pdfzeichen.Ersetze"},
	{"config.NewBuilder(", "internal/pdf/maroto_text.go", "maroto ohne die eingebetteten Schriften; Form: marotoKonfig()"},
	{`maroto/v2/pkg/consts/fontfamily"`, "", "Standardfamilie von maroto; die Grundschrift setzt marotoKonfig"},
}

// Ratsche: Jedes Dokument mit gofpdf entsteht über pdfzeichen.NewDokument und setzt nur dessen
// Schriften; jede Konfiguration von maroto beginnt mit pdf.marotoKonfig.
//
// Warum: Die Standardschriften des PDF (Arial, Times, Courier) kennen nur cp1252. Ein Erzeuger, der
// sein Dokument selbst anlegt oder eine von ihnen wählt, druckt für ş, ł oder ǧ einen Punkt. Zwei
// Wege zum selben Papier, und der zweite kennt die Regel des ersten nicht.
//
// Regel: pdfRegeln, Zeile für Zeile. Blindheit: ein Aufruf, der über zwei Zeilen läuft.
func TestPDFDokument_NurUeberPdfzeichen(t *testing.T) {
	wechsleInDieWurzel(t)
	var verstoesse []string
	anDerTuer := map[string]int{}
	setFont := 0
	err := filepath.WalkDir(".", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == ".git" || d.Name() == "frontend" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return nil
		}
		inhalt, err := os.ReadFile(pfad) // #nosec G304 -- Repo-Dateien
		if err != nil {
			return err
		}
		for nr, zeile := range strings.Split(string(inhalt), "\n") {
			if strings.HasPrefix(strings.TrimSpace(zeile), "//") {
				continue
			}
			if strings.Contains(zeile, "SetFont(") {
				setFont++
			}
			for _, regel := range pdfRegeln {
				if !strings.Contains(zeile, regel.muster) {
					continue
				}
				if filepath.ToSlash(pfad) == regel.tuer {
					anDerTuer[regel.muster]++
					continue
				}
				verstoesse = append(verstoesse, pfad+":"+strconv.Itoa(nr+1)+": "+regel.warum)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Nicht-leer-Garantie: Findet der Scanner die Türen und die Schriftwahl nicht mehr, prüft er
	// nichts.
	if setFont < 100 || anDerTuer["gofpdf.New("] == 0 || anDerTuer["config.NewBuilder("] == 0 {
		t.Fatalf("%d SetFont, an den Türen %d gofpdf.New und %d config.NewBuilder gefunden — der Scanner "+
			"greift nicht mehr (erwartet über 100 und je einen)", setFont, anDerTuer["gofpdf.New("], anDerTuer["config.NewBuilder("])
	}
	if len(verstoesse) > 0 {
		t.Fatalf("PDF an den eingebetteten Schriften vorbei, ş, ł oder ǧ stünden als Punkt auf dem Blatt:\n  %s",
			strings.Join(verstoesse, "\n  "))
	}
}

// Ratsche: Jeder Text, den ein Erzeuger mit gofpdf druckt, geht durch den Übersetzer
// (tr := pdfzeichen.Ersetze).
//
// Warum: Ein Zeichen jenseits der Basisebene von Unicode, etwa ein Emoji im Buchtitel, kann gofpdf
// nicht setzen und verweigert das ganze Dokument; Ersetze macht daraus „�". Ein Wert, der roh in
// eine Zelle geht, bringt das Emoji mit.
//
// Regel: Das Text-Argument eines Druckaufrufs ist ein Aufruf des Übersetzers (tr, druck) oder
// sichtbar ohne Buchstaben außerhalb von ASCII: ein Literal, eine Zahl (fmt.Sprintf mit
// Zahlenplatzhaltern, strconv.Itoa), ein formatierter Zeitpunkt (Format) oder eine Verkettung
// daraus. Ein Wert aus einer Variable gilt nicht als übersetzt: Der Aufruf nennt den Übersetzer
// selbst.
//
// Blindheit: ein Übersetzer unter anderem Namen; eine Methode Format, die keinen Zeitpunkt
// formatiert. Die Erzeuger mit maroto hält TestPDFMaroto_TextNurUeberMarotoText.

// druckMethoden nennt je Druckmethode von gofpdf die Zahl ihrer Argumente und die Stelle des
// Texts. Die Zahl hält andere Methoden gleichen Namens heraus (ein Write mit einem Argument).
var druckMethoden = map[string][2]int{
	"Cell":       {3, 2},
	"CellFormat": {9, 2},
	"MultiCell":  {6, 2},
	"Text":       {3, 2},
	"Write":      {2, 1},
}

var zahlenPlatzhalter = regexp.MustCompile(`%%|%[-+ 0-9.]*[dfFeEgGxXbo]`)

func nurASCII(s string) bool {
	for _, r := range s {
		if r > 127 {
			return false
		}
	}
	return true
}

// nurZahlenFormat sagt, ob ein Formattext aus ASCII besteht und nur Zahlen einsetzt.
func nurZahlenFormat(e ast.Expr) bool {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING || !nurASCII(lit.Value) {
		return false
	}
	return !strings.Contains(zahlenPlatzhalter.ReplaceAllString(lit.Value, ""), "%")
}

// druckTextGeprueft sagt, ob ein Ausdruck durch den Übersetzer geht oder sichtbar keinen
// Buchstaben außerhalb von ASCII trägt.
func druckTextGeprueft(e ast.Expr) bool {
	switch a := e.(type) {
	case *ast.BasicLit:
		return a.Kind == token.STRING && nurASCII(a.Value)
	case *ast.ParenExpr:
		return druckTextGeprueft(a.X)
	case *ast.BinaryExpr:
		return a.Op == token.ADD && druckTextGeprueft(a.X) && druckTextGeprueft(a.Y)
	case *ast.CallExpr:
		switch f := a.Fun.(type) {
		case *ast.Ident:
			return f.Name == "tr" || f.Name == "druck"
		case *ast.SelectorExpr:
			paket := ""
			if name, ok := f.X.(*ast.Ident); ok {
				paket = name.Name
			}
			switch {
			case paket == "strconv" && f.Sel.Name == "Itoa":
				return true
			case paket == "fmt" && f.Sel.Name == "Sprintf":
				return len(a.Args) > 0 && nurZahlenFormat(a.Args[0])
			case f.Sel.Name == "Format":
				return true
			}
		}
	}
	return false
}

// druckaufrufeOhneUebersetzer liest eine Go-Datei und nennt die Druckaufrufe, deren Text nicht
// geprüft ist, dazu die Zahl aller gelesenen Druckaufrufe.
func druckaufrufeOhneUebersetzer(t *testing.T, pfad string, quelle any) (verstoesse []string, gelesen int) {
	t.Helper()
	fset := token.NewFileSet()
	datei, err := parser.ParseFile(fset, pfad, quelle, 0)
	if err != nil {
		t.Fatalf("%s nicht lesbar: %v", pfad, err)
	}
	ast.Inspect(datei, func(n ast.Node) bool {
		ruf, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ruf.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		form, bekannt := druckMethoden[sel.Sel.Name]
		if !bekannt || len(ruf.Args) != form[0] {
			return true
		}
		gelesen++
		if text := ruf.Args[form[1]]; !druckTextGeprueft(text) {
			verstoesse = append(verstoesse, pfad+":"+strconv.Itoa(fset.Position(ruf.Pos()).Line)+
				": "+sel.Sel.Name+"(…, "+types.ExprString(text)+")")
		}
		return true
	})
	return verstoesse, gelesen
}

func TestPDFDruck_JederTextGehtDurchDenUebersetzer(t *testing.T) {
	wechsleInDieWurzel(t)
	var verstoesse []string
	gelesen := 0
	err := filepath.WalkDir(".", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == ".git" || d.Name() == "frontend" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return nil
		}
		inhalt, err := os.ReadFile(pfad) // #nosec G304 -- Repo-Dateien
		if err != nil {
			return err
		}
		if !strings.Contains(string(inhalt), `"github.com/phpdave11/gofpdf"`) {
			return nil
		}
		gefunden, anzahl := druckaufrufeOhneUebersetzer(t, pfad, inhalt)
		verstoesse = append(verstoesse, gefunden...)
		gelesen += anzahl
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Nicht-leer-Garantie: Liest der Scanner keine Druckaufrufe mehr, prüft er nichts. Es sind
	// etwa 130, weil die Berichte ihre Tabellen über gemeinsame Helfer zeichnen
	// (internal/pdf/blatt_stil.go).
	if gelesen < 100 {
		t.Fatalf("nur %d Druckaufrufe gelesen — der Scanner greift nicht mehr (erwartet über 100)", gelesen)
	}
	if len(verstoesse) > 0 {
		t.Fatalf("Text ohne Übersetzer gedruckt: Umlaute stünden verstümmelt auf dem Blatt.\n  %s\n"+
			"Form: p.Cell(w, h, tr(text)); eine Zahl als strconv.Itoa oder fmt.Sprintf mit %%d.",
			strings.Join(verstoesse, "\n  "))
	}
}

// Der Detektor kennt jede Form: was er durchlässt und was er meldet.
func TestPDFDruck_DetektorKenntJedeForm(t *testing.T) {
	quelle := func(text string) string {
		return "package x\nfunc f() { p.CellFormat(10, 5, " + text + ", \"1\", 0, \"L\", false, 0, \"\") }\n"
	}
	geprueft := []string{
		`tr(name)`, `druck(name)`, `tr(fmt.Sprintf("%s, %s", a, b))`,
		`"ISBN"`, `""`,
		`fmt.Sprintf("%d Tage", n)`, `fmt.Sprintf("- %d -", p.PageNo())`, `fmt.Sprintf("%.2f %%", x)`,
		`strconv.Itoa(n)`,
		`tag.Format(datumsformat)`, `tag.In(zone).Format("02.01.2006")`,
		`"Datum: " + schulzeit.Jetzt().Format(datumsformat)`, `("Nr. " + strconv.Itoa(n))`,
	}
	for _, text := range geprueft {
		if v, n := druckaufrufeOhneUebersetzer(t, "probe.go", quelle(text)); n != 1 || len(v) != 0 {
			t.Errorf("%s: gelesen %d, gemeldet %v — erwartet einen Aufruf ohne Meldung", text, n, v)
		}
	}
	ungeprueft := []string{
		`name`, `schule.OrtDatum(tag)`, `strings.ToUpper(name)`, `fmt.Sprint(name)`,
		`"Köln"`, `"Fällig"`,
		`fmt.Sprintf("%s", name)`, `fmt.Sprintf("%d Bücher", n)`, `fmt.Sprintf(format, n)`,
		`"Name: " + name`, `name + tr(klasse)`,
	}
	for _, text := range ungeprueft {
		if v, n := druckaufrufeOhneUebersetzer(t, "probe.go", quelle(text)); n != 1 || len(v) != 1 {
			t.Errorf("%s: gelesen %d, gemeldet %v — erwartet eine Meldung", text, n, v)
		}
	}
	// Jede Druckmethode mit ihrer Stelle; gleichnamige Methoden mit anderer Zahl von Argumenten
	// sind keine Druckaufrufe.
	andere := "package x\nfunc f() {\n" +
		"p.Cell(10, 5, name)\np.MultiCell(10, 5, name, \"\", \"L\", false)\np.Text(1, 2, name)\np.Write(5, name)\n" +
		"w.Write(bytes)\nbetrag.Text(wert)\np.Cell(10, 5, tr(name))\n}\n"
	if v, n := druckaufrufeOhneUebersetzer(t, "probe.go", andere); n != 5 || len(v) != 4 {
		t.Errorf("Druckmethoden: gelesen %d, gemeldet %d (%v) — erwartet 5 gelesen und 4 gemeldet", n, len(v), v)
	}
}

// marotoTextPakete sind die Bausteine von maroto, die Text setzen. maroto übersetzt ihn selbst mit
// dem cp1252-Übersetzer von gofpdf, an der Ersetzung aus pdfzeichen vorbei.
var marotoTextPakete = map[string]bool{
	"github.com/johnfercher/maroto/v2/pkg/components/text":      true,
	"github.com/johnfercher/maroto/v2/pkg/components/signature": true,
}

// marotoTextTuer ist die eine Datei, die sie einbinden darf (pdf.marotoText).
const marotoTextTuer = "internal/pdf/maroto_text.go"

// Ratsche: Jeder Text, den ein Erzeuger mit maroto druckt, geht durch pdf.marotoText.
//
// Warum: maroto ruft den cp1252-Übersetzer von gofpdf für jeden Text in einer Standardschrift
// selbst auf. Ein Text, der direkt an text.New geht, steht als „Ay.e" statt „Ayse" auf
// Kontoauszug, Rechnung oder LMF-Plan.
//
// Regel: Die Bausteine mit Text (marotoTextPakete) bindet nur marotoTextTuer ein. Sieht nicht: die
// Seitenzahl aus der Konfiguration von maroto (ein festes Muster) und die Angaben im Kopf des
// Dokuments (Titel, Autor); beides ist nicht im Einsatz.
func TestPDFMaroto_TextNurUeberMarotoText(t *testing.T) {
	wechsleInDieWurzel(t)
	var verstoesse []string
	mitMaroto, tuerGefunden := 0, false
	err := filepath.WalkDir(".", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == ".git" || d.Name() == "frontend" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return nil
		}
		datei, err := parser.ParseFile(token.NewFileSet(), pfad, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range datei.Imports {
			paket, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if strings.HasPrefix(paket, "github.com/johnfercher/maroto/") {
				mitMaroto++
			}
			if !marotoTextPakete[paket] {
				continue
			}
			if filepath.ToSlash(pfad) == marotoTextTuer {
				tuerGefunden = true
				continue
			}
			verstoesse = append(verstoesse, pfad+": "+paket)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Nicht-leer-Garantie: Ohne die Tür und ohne Erzeuger mit maroto prüft die Regel nichts.
	if !tuerGefunden || mitMaroto < 10 {
		t.Fatalf("%s bindet das Text-Paket nicht ein (%v), %d Einbindungen von maroto gefunden — die Regel greift ins Leere",
			marotoTextTuer, tuerGefunden, mitMaroto)
	}
	if len(verstoesse) > 0 {
		t.Fatalf("Text an maroto vorbei an der Ersetzung: ş, ł, ğ stünden als Punkte auf dem Blatt.\n  %s\n"+
			"Form: marotoText(wert, props.Text{…}) aus %s.", strings.Join(verstoesse, "\n  "), marotoTextTuer)
	}
}
