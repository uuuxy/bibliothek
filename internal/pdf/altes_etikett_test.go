package pdf

import (
	"bytes"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
)

// Jedes Papier nennt bei einem Buch aus der bisherigen Bibliothekssoftware die Nummer, die auf seinem
// Etikett steht. Die Balken tragen den ganzen Strichcode, sonst fände der Scanner das Buch nicht: Zwei
// erfundene Bücher mit demselben Aufdruck aus zwei Bibliotheken bekommen verschiedene Balken.
func TestPapiere_DruckenDieNummerVomAltenEtikett(t *testing.T) {
	const aufdruck, strichcode, andereBibliothek = "76887", "7688700012351", "7688700045656"
	drucke := mussDrucken(t)
	type papier struct {
		name       string
		drucke     func(barcode string) []byte
		ohneBalken bool
	}
	papiere := []papier{
		{name: "Lernmittel-Etikett", drucke: func(b string) []byte {
			return drucke(ErzeugeLernmittelEtiketten([]BuchEtikett{{Schulname: "Schule", BarcodeID: b, Titel: "Titel"}}))
		}},
		{name: "Mahnbrief", drucke: func(b string) []byte {
			e := MahnbriefEmpfaenger{Vorname: "Ayşe", Nachname: "Demir", Buecher: []MahnbriefBuch{{Titel: "Titel", Barcode: b, AusgeliehenAm: probeTag, Frist: probeTag}}}
			return drucke(ErzeugeMahnbriefe([]MahnbriefEmpfaenger{e}, MahnbriefVorlage{Betreff: "Betreff", Text: "{{.BuchListe}}"}, testSchule()))
		}},
		{name: "Mahnliste", drucke: func(b string) []byte {
			return mahnliste(t, []MahnlisteSchueler{{Name: "N", Klasse: "K", Medien: []MahnlisteMedium{{Titel: "T", Barcode: b}}}})
		}},
		{name: "Rechnung", drucke: func(b string) []byte {
			return drucke(ErzeugeRechnung(Schueler{Vorname: "Ayşe", Nachname: "Demir"},
				[]RechnungsPosition{{Titel: "Titel", Barcode: b, Ausleihdatum: probeTag, Ersatzpreis: 1299}}, testSchule(), testZahlung()))
		}},
		{name: "Kontoauszug", ohneBalken: true, drucke: func(b string) []byte {
			return drucke(ErzeugeKontoauszug(KontoauszugSchueler{Vorname: "Ayşe", Nachname: "Demir"},
				[]KontoauszugBuch{{Titel: "Titel", Barcode: b, Ausleihdatum: probeTag, Rueckgabedatum: probeTag}}, testSchule()))
		}},
	}
	for _, format := range etikettFormatReihenfolge {
		for name, qr := range map[string]bool{"Strichcode": false, "QR-Code": true} {
			papiere = append(papiere, papier{name: format + ", " + name, drucke: func(b string) []byte {
				return buchBogen(t, format, qr, BuchEtikett{Schulname: "Schule", BarcodeID: b, Titel: "Titel"})
			}})
		}
	}
	for _, p := range papiere {
		t.Run(p.name, func(t *testing.T) {
			blatt := p.drucke(strichcode)
			if text := strings.Join(pdftest.Texte(t, blatt), "\n"); !strings.Contains(text, aufdruck) || strings.Contains(text, strichcode) {
				t.Errorf("gedruckt steht %q, erwartet %s ohne den ganzen Strichcode", text, aufdruck)
			}
			if gleich := bytes.Equal(bilderAuf(blatt), bilderAuf(p.drucke(andereBibliothek))); gleich != p.ohneBalken {
				t.Errorf("die Balken der beiden Bücher sind gleich: %v, erwartet %v", gleich, p.ohneBalken)
			}
		})
	}
}

// bilderAuf liefert die Ströme aller Bilder eines Dokuments hintereinander.
func bilderAuf(roh []byte) (bilder []byte) {
	for teil := range bytes.SplitSeq(roh, []byte("endstream")) {
		objekt := teil[max(0, bytes.LastIndex(teil, []byte(" 0 obj"))):]
		if kopf, strom, ok := bytes.Cut(objekt, []byte("stream")); ok && bytes.Contains(kopf, []byte("/Subtype /Image")) {
			bilder = append(bilder, strom...)
		}
	}
	return bilder
}
