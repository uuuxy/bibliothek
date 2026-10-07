package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"bibliothek/pkg/lmf"
)

// Der Katalog-Import liest einen Wert wie die Übernahme (altsoftware.LeseTitel): erst die
// Nichtsortierzeichen weg, dann der Rand. Andersherum bliebe das Leerzeichen neben einem
// Zeichen stehen, und ein Titel nur aus Nichtsortierzeichen käme ohne Wortlaut in den Katalog.
func TestParseKatalogisat_NichtsortierzeichenVorDemRand(t *testing.T) {
	lies := func(roh string) (altsoftwareFelder, bool) {
		f := parseKatalogisat(Katalogisat{Felder: []Feld{{MAB: "310 ", Value: roh}}})
		_, ok := bookTitleAusFelder(f)
		return f, ok
	}
	for _, roh := range []string{"¬ ¬", " ¬ ", "¬¬", "  "} {
		if f, ok := lies(roh); ok {
			t.Errorf("%q: als Titel %q übernommen — ein Titel ohne Wortlaut fällt weg", roh, f.titel)
		}
	}
	faelle := map[string]string{
		"¬ Das IGL-Buch 1 ¬":    "Das IGL-Buch 1",
		" ¬Die¬ schwarze Katze": "Die schwarze Katze",
		"Die Welle":             "Die Welle",
	}
	for roh, erwartet := range faelle {
		if f, ok := lies(roh); !ok || f.titel != erwartet {
			t.Errorf("%q: Titel %q (übernommen %v), erwartet %q", roh, f.titel, ok, erwartet)
		}
	}
}

// Falsche XML-Dateien (z. B. der Schlagwort-Export systematik+.xml mit
// <Schlagworte>-Wurzel) sind Nutzer-Formatfehler: ParseAltsoftwareXML muss sie als
// ErrKeinKatalogisat melden, damit der Handler 400 statt 500 antwortet.
func TestParseAltsoftwareXML_FalscheWurzelIstKeinKatalogisat(t *testing.T) {
	tests := []struct {
		name string
		xml  string
	}{
		{"Schlagwort-Export", `<?xml version="1.0"?><Schlagworte><SW>Test</SW></Schlagworte>`},
		{"kaputtes XML", `<?xml version="1.0"?><Katalogisate><Katalogisat>`},
		{"leere Katalogisate", `<?xml version="1.0"?><Katalogisate></Katalogisate>`},
		{"gar kein XML", `Titel,Autor,Barcode`},
	}

	svc := NewImportService(&stubBookRepo{}, nil)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.ParseAltsoftwareXML(context.Background(), strings.NewReader(tt.xml))
			if !errors.Is(err, ErrKeinKatalogisat) {
				t.Errorf("err = %v, want ErrKeinKatalogisat", err)
			}
		})
	}
}

func TestBereinigeImportTitel(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		// Streu-Anführungszeichen aus der PDF-konvertierten Bestands-CSV
		{`"Elemente Chemie 1`, "Elemente Chemie 1"},
		{`"Mensch und Politik Sekundarstufe 1"`, "Mensch und Politik Sekundarstufe 1"},
		{`  Faust  `, "Faust"},
		{"Faust", "Faust"},
		// Anführungszeichen IM Titel bleiben erhalten
		{`Das "besondere" Buch`, `Das "besondere" Buch`},
	}
	for _, tt := range tests {
		if got := bereinigeImportTitel(tt.in); got != tt.want {
			t.Errorf("bereinigeImportTitel(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestTitelZeilenFelder_LMFAusKategorieUndSignatur(t *testing.T) {
	headerMap := map[string]int{"titel": 0, "kategorie": 1, "signatur": 2}

	// LMF-Token in der Kategorie (Bestands-CSV-Fall): Titel und Signatur bleiben, wie
	// sie sind (Migration 093); aus dem LMF-Teil kommen Fach und Jahrgang.
	z := titelZeilenFelder([]string{"Deutschbuch 9", "Buch LMF Ma 6", "De 9"}, headerMap)
	if z.titel != "Deutschbuch 9" || z.kategorie != "Buch Ma 6" || z.signatur != "De 9" || !z.lernmittel {
		t.Errorf("Kategorie-LMF: %+v", z)
	}
	if z.fach != lmf.FachMathematik || z.von != 6 || z.bis != 6 {
		t.Errorf("Kategorie-LMF: Fach/Jahrgang aus LMF Ma 6 erwartet, war %+v", z)
	}

	// LMF-Präfix in der Signatur (Altsoftware-Konvention wie im XML-Feld 700)
	z = titelZeilenFelder([]string{"Biologie heute 7", "Buch", "LMF Bio 7"}, headerMap)
	if z.titel != "Biologie heute 7" || z.signatur != "LMF Bio 7" || !z.lernmittel || z.fach != lmf.FachBiologie || z.von != 7 {
		t.Errorf("Signatur-LMF: %+v", z)
	}

	// Ohne LMF bleibt alles unangetastet
	z = titelZeilenFelder([]string{"Harry Potter", "Roman", "JF"}, headerMap)
	if z.titel != "Harry Potter" || z.signatur != "JF" || z.lernmittel || z.fach != "" {
		t.Errorf("ohne LMF: %+v", z)
	}
}

// sammleSignaturUpdates trägt Signaturen für BESTEHENDE Titel nach — aber nur,
// wenn die Datei überhaupt eine Signatur-Spalte hat und der Wert nicht leer ist
// (das Rücken-Etikett gewinnt, leer überschreibt nie).
func TestSammleSignaturUpdates(t *testing.T) {
	headerMap := map[string]int{"titel": 0, "signatur": 1, "barcode": 2}
	rows := [][]string{
		{"Titel", "Signatur", "Barcode"},
		{"Faust", "De GOE", "1001"},
		{"Unbekanntes Buch", "Xy 1", "1002"}, // nicht im Bestand → kein Update
		{"Faust", "", "1003"},                // leer → darf "De GOE" nicht verdrängen
	}
	lookup := titelLookup{
		isbnToID:  map[string]string{},
		titelToID: map[string]string{"Faust": "id-faust"},
	}

	updates := sammleSignaturUpdates(rows, headerMap, lookup)
	if len(updates) != 1 || updates["id-faust"] != "De GOE" {
		t.Errorf("updates = %v, want {id-faust: De GOE}", updates)
	}

	// Ohne Signatur-Spalte: gar keine Updates (nil)
	if u := sammleSignaturUpdates(rows, map[string]int{"titel": 0}, lookup); u != nil {
		t.Errorf("ohne Signatur-Spalte: updates = %v, want nil", u)
	}
}
