package service

import "testing"

func TestImportTrennzeichen(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    rune
	}{
		{"Komma-Header", "Titel,Autor,ISBN\nx,y,z", ','},
		{"Semikolon-Header", "Titel;Autor;ISBN;Zustand\nx;y;z;verfuegbar", ';'},
		{"Semikolon trotz Komma im Wert", "Titel;Kategorie\nx;\"a, b, c\"", ';'},
		{"nur eine Spalte", "Titel", ','},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ImportTrennzeichen(tt.content); got != tt.want {
				t.Errorf("ImportTrennzeichen(%q) = %q, erwartet %q", tt.content, got, tt.want)
			}
		})
	}
}

func TestImportKopfzeile(t *testing.T) {
	// Schlanker Altsoftware-Export (7 Spalten, ohne Zustand)
	m := ImportKopfzeile([]string{"Titel", "Autor", "Verlag", "ISBN", "Jahr", "Kategorie", "Barcode"})
	// Mit ok gelesen: Eine fehlende Spalte ergäbe sonst 0 und gälte als die erste.
	for col, want := range map[string]int{"titel": 0, "autor": 1, "verlag": 2, "isbn": 3, "jahr": 4, "kategorie": 5, "barcode": 6} {
		if idx, ok := m[col]; !ok || idx != want {
			t.Errorf("Altsoftware-Header: %s = %d (ok=%v), erwartet %d", col, idx, ok, want)
		}
	}
	if _, ok := m["zustand"]; ok {
		t.Errorf("Altsoftware-Header sollte keine Zustand-Spalte haben")
	}

	// Volle Bestandsdatei (8 Spalten, inkl. Zustand)
	full := ImportKopfzeile([]string{"Titel", "Autor", "Verlag", "ISBN", "Jahr", "Kategorie", "Barcode", "Zustand"})
	if idx, ok := full["zustand"]; !ok || idx != 7 {
		t.Errorf("Bestand-Header: zustand = %d (ok=%v), erwartet 7", idx, ok)
	}

	// Alternative Spaltennamen (Exemplarnummer statt Barcode, Systematik statt Kategorie)
	alt := ImportKopfzeile([]string{"Titelliste", "Verfasser", "Systematik", "Exemplarnummer"})
	for col, want := range map[string]int{"titel": 0, "autor": 1, "kategorie": 2, "barcode": 3} {
		if idx, ok := alt[col]; !ok || idx != want {
			t.Errorf("Alternative Header: %s = %d (ok=%v), erwartet %d", col, idx, ok, want)
		}
	}
}

// Die Signatur ist das Rücken-Etikett (buecher_titel.signatur) und kein Barcode-Alias: Als
// Barcode gelesen, kämen Signaturen als Exemplar-Barcodes in den Bestand und verdrängten die
// echte Barcode-Spalte.
func TestImportKopfzeile_SignaturIstKeinBarcode(t *testing.T) {
	m := ImportKopfzeile([]string{"Titel", "Signatur", "Barcode"})
	if idx, ok := m["signatur"]; !ok || idx != 1 {
		t.Errorf("signatur = %d (ok=%v), erwartet 1", idx, ok)
	}
	if idx, ok := m["barcode"]; !ok || idx != 2 {
		t.Errorf("barcode = %d (ok=%v), erwartet 2 — Signatur darf Barcode nicht verdrängen", idx, ok)
	}

	// Datei nur mit Signatur-Spalte: kein Barcode-Mapping mehr — der Handler
	// meldet dann sauber die fehlende Pflichtspalte, statt Signaturen als
	// Barcodes zu importieren.
	nurSignatur := ImportKopfzeile([]string{"Titel", "Signatur"})
	if _, ok := nurSignatur["barcode"]; ok {
		t.Errorf("Signatur-Spalte darf nicht mehr als barcode gemappt werden: %+v", nurSignatur)
	}
}
