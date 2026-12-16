package main

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

// probeLeser ist die Tabelle Leser mit den Spalten, die das Werkzeug liest: Buchungsnummer,
// Lesernummer, Fotodateiname.
type probeLeser [][]string

func (p probeLeser) Zeilen() int { return len(p) }

func (p probeLeser) Text(zeile int, spalte string) string {
	return p[zeile][map[string]int{"Buchungsnummer": 0, "Lesernummer": 1, "Fotodateiname": 2}[spalte]]
}

func probeJPEG(t *testing.T, farbe color.Color) []byte {
	t.Helper()
	bild := image.NewRGBA(image.Rect(0, 0, 28, 35))
	for y := range 35 {
		for x := range 28 {
			bild.Set(x, y, farbe)
		}
	}
	var puffer bytes.Buffer
	if err := jpeg.Encode(&puffer, bild, nil); err != nil {
		t.Fatalf("JPEG bauen: %v", err)
	}
	return puffer.Bytes()
}

// Jedes Foto geht an den Leser, der seine Datei nennt, gewandelt in die Form des Programms. Was
// nicht zusammenpasst, zählt die Bilanz.
func TestLeseFotos(t *testing.T) {
	var puffer bytes.Buffer
	schreiber := zip.NewWriter(&puffer)
	rot, blau := color.RGBA{R: 200, A: 255}, color.RGBA{B: 200, A: 255}
	for name, inhalt := range map[string][]byte{
		"00AB.jpeg": probeJPEG(t, rot), "Fotos/00CD.JPEG": probeJPEG(t, blau),
		"fremd.jpeg": probeJPEG(t, rot), "kaputt.jpeg": []byte("kein bild"),
	} {
		w, err := schreiber.Create(name)
		if err != nil {
			t.Fatalf("Archiv bauen: %v", err)
		}
		if _, err := w.Write(inhalt); err != nil {
			t.Fatalf("Archiv bauen: %v", err)
		}
	}
	if _, err := schreiber.Create("leerer Ordner/"); err != nil {
		t.Fatalf("Archiv bauen: %v", err)
	}
	if err := schreiber.Close(); err != nil {
		t.Fatalf("Archiv bauen: %v", err)
	}
	archiv, err := zip.NewReader(bytes.NewReader(puffer.Bytes()), int64(puffer.Len()))
	if err != nil {
		t.Fatalf("Archiv öffnen: %v", err)
	}

	b := leseFotos(archiv, probeLeser{
		{"1", "101", "00AB.jpeg"}, {"2", "102", `D:\die bisherige Bibliothekssoftware\Fotos\00cd.jpeg`},
		{"3", "103", ""}, {"4", "104", "weg.jpeg"}, {"5", "105", "kaputt.jpeg"}})
	if len(b.Fotos) != 2 || b.OhneDatei != 1 || b.OhneLeser != 1 || b.Unlesbar != 1 {
		t.Fatalf("leseFotos = %d Fotos, %d ohne Datei, %d ohne Leser, %d unlesbar, erwartet 2, 1, 1, 1",
			len(b.Fotos), b.OhneDatei, b.OhneLeser, b.Unlesbar)
	}
	for nummer, rotErwartet := range map[string]bool{"1": true, "2": false} {
		bild, format, err := image.Decode(bytes.NewReader(b.Fotos[nummer]))
		if err != nil || format != "webp" {
			t.Fatalf("Foto des Lesers %s ist %q, %v, erwartet webp", nummer, format, err)
		}
		r, _, bl, _ := bild.At(14, 17).RGBA()
		if (r > bl) != rotErwartet {
			t.Errorf("Leser %s trägt das Foto eines anderen", nummer)
		}
	}
}

// Die Karte gehört zur Buchungsnummer des Lesers; der Druck nennt seine Lesernummer.
func TestKartenCSV(t *testing.T) {
	csv, ohneKarte := kartenCSV(probeLeser{{"7", "101", ""}, {"8", "102", ""}, {"9", "", ""}},
		map[string]string{"101": "B00000000101", "102": "B00000000102"})
	want := "FremdNummer,Leser\n\"B00000000101\",7\n\"B00000000102\",8\n"
	if string(csv) != want || ohneKarte != 1 {
		t.Errorf("kartenCSV = %q, %d ohne Karte, erwartet %q und 1", csv, ohneKarte, want)
	}
}

func TestErzeugePasswort(t *testing.T) {
	a, b := erzeugePasswort(), erzeugePasswort()
	if len(a) != 23 || a == b {
		t.Errorf("erzeugePasswort = %d Zeichen, zweimal gleich %v, erwartet 23 und verschieden", len(a), a == b)
	}
	if len(passwortZeichen) != 32 {
		t.Errorf("passwortZeichen = %d Zeichen, erwartet 32: Sonst kämen manche öfter vor", len(passwortZeichen))
	}
}
