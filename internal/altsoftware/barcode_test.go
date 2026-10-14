package altsoftware

import (
	"testing"
	"time"
)

// TestBarcodeInhalt entschlüsselt echte Etikettenzeichenketten aus dem Altbestand.
//
// Der interessante Fall ist die 810: Ohne die Längenangabe an vorletzter Stelle wären
// „81" und „810" beide `100000` — die Nummer wäre aus dem Etikett nicht eindeutig
// rekonstruierbar, und der Import müsste raten, was auf dem Buch klebt.
func TestBarcodeInhalt(t *testing.T) {
	faelle := []struct {
		roh        string
		nummer     string
		bibliothek string
	}{
		{"8 *pkpööp#-yxccb*", "808", "0123"},
		{"8 *plpööp#-yxccv*", "809", "0123"},
		{"8 *qöpööp#-yxcc-*", "810", "0123"}, // endet auf 0 – nur über die Länge lesbar
		{"2 *teajpö#-yxcbb*", "25317", "0123"},
		{"6 *qgaspp#-yxcbn*", "61512", "0123"},
	}
	for _, f := range faelle {
		nummer, bib, ok := barcodeInhalt(f.roh)
		if !ok {
			t.Errorf("%q wurde nicht erkannt", f.roh)
			continue
		}
		if nummer != f.nummer || bib != f.bibliothek {
			t.Errorf("%q → %q/%q, erwartet %q/%q", f.roh, nummer, bib, f.nummer, f.bibliothek)
		}
	}
}

// TestBarcodeInhaltLehntUnbekanntesAb: bei einer Zeichenkette, die dem Muster nicht folgt,
// darf niemand raten, was auf dem Buch klebt.
func TestBarcodeInhaltLehntUnbekanntesAb(t *testing.T) {
	for _, roh := range []string{"", "B-00042", "8 *pkpööp*", "8 *pkpöö?#-c.bc-*", "*pkpööp#-c.bc-*"} {
		if _, _, ok := barcodeInhalt(roh); ok {
			t.Errorf("%q hätte abgelehnt werden müssen", roh)
		}
	}
}

// TestGeburtsdatumAus sichert die Jahrhundertgrenze ab. Go legt sie bei „06" fest auf 69;
// für Ausleihdaten stimmt das, für Geburtsdaten nicht.
func TestGeburtsdatumAus(t *testing.T) {
	jetzt := time.Date(2026, 8, 4, 0, 0, 0, 0, time.UTC)
	faelle := []struct {
		roh  string
		jahr int
	}{
		{"05/03/95", 1995},          // Schülerjahrgang, von Go richtig gelesen
		{"03/17/63", 1963},          // Lehrkraft – Go läse 2063
		{"12/31/68", 1968},          // genau an der Grenze
		{"01/15/05", 2005},          // Schülerjahrgang nach 2000, muss so bleiben
		{"06/01/26 00:00:00", 2026}, // schon vergangen – bleibt unangetastet
		{"12/01/26 00:00:00", 1926}, // noch nicht eingetreten – muss zurückgeholt werden
	}
	for _, f := range faelle {
		got, ok := geburtsdatumAus(f.roh, jetzt)
		if !ok {
			t.Errorf("%q wurde nicht gelesen", f.roh)
			continue
		}
		if got.Year() != f.jahr {
			t.Errorf("%q → %d, erwartet %d", f.roh, got.Year(), f.jahr)
		}
		if got.After(jetzt) {
			t.Errorf("%q ergibt ein Geburtsdatum in der Zukunft: %s", f.roh, got)
		}
	}

	if _, ok := geburtsdatumAus("", jetzt); ok {
		t.Error("ein leeres Geburtsdatum darf nicht als gültig durchgehen")
	}
}

// TestEtikettBarcode rechnet gegen echte Etiketten: vier gescannte Bücher und drei
// Druckzeichenketten aus TestBarcodeInhalt.
//
// Bis zum 28.09.2026 standen hier für 808 und 61512 „0008080012364" und „0615120012361" —
// nicht gemessen, sondern aus der Annahme gerechnet, kürzere Nummern würden links
// aufgefüllt. Ihre eigenen Druckzeichenketten zwei Tests weiter oben sagen etwas anderes.
func TestEtikettBarcode(t *testing.T) {
	faelle := []struct {
		exemplarnummer string
		erwartet       string
	}{
		{"278912", "2789120012367"}, // gescannt, Zeitreise, Ansch.-J. 2022
		{"289123", "2891230012363"}, // gescannt
		{"256789", "2567890012363"}, // gescannt am 18.08.2026 (internal/service)
		{"76887", "7688700012351"},  // gescannt am 18.08.2026, fünfstellig
		{"808", "8080000012335"},    // Druckzeichenkette 8 *pkpööp#-yxccb*
		{"25317", "2531700012355"},  // Druckzeichenkette 2 *teajpö#-yxcbb*
		{"61512", "6151200012356"},  // Druckzeichenkette 6 *qgaspp#-yxcbn*
	}
	for _, f := range faelle {
		got, ok := EtikettBarcode(f.exemplarnummer, "395")
		if !ok {
			t.Errorf("Exemplarnummer %q ergab keinen Barcode", f.exemplarnummer)
			continue
		}
		if got != f.erwartet {
			t.Errorf("Exemplarnummer %q → %q, erwartet %q", f.exemplarnummer, got, f.erwartet)
		}
		if len(got) != 13 {
			t.Errorf("EAN-13 muss 13 Stellen haben, %q hat %d", got, len(got))
		}
		if p := ean13Pruefziffer(got[:12]); string('0'+rune(p)) != got[12:] {
			t.Errorf("%q trägt eine falsche Prüfziffer", got)
		}
	}
}

// TestEtikettBarcodeLehntUnpassendesAb: ein falscher Barcode ist schlimmer als gar
// keiner — dann steht das Buch unter einer Nummer, die es nirgends gibt.
func TestEtikettBarcodeLehntUnpassendesAb(t *testing.T) {
	faelle := []struct{ nummer, bib string }{
		{"", "395"},         // keine Exemplarnummer
		{"12345678", "395"}, // passt nicht in sieben Stellen
		{"0808", "395"},     // führende Null, rechts aufgefüllt nicht von 808 zu trennen
		{"12A456", "395"},   // keine reine Ziffernfolge
		{"278912", ""},      // keine Bibliotheksnummer
		{"278912", "12345"}, // Bibliotheksnummer zu lang
	}
	for _, f := range faelle {
		if got, ok := EtikettBarcode(f.nummer, f.bib); ok {
			t.Errorf("(%q, %q) hätte abgelehnt werden müssen, ergab %q", f.nummer, f.bib, got)
		}
	}
}

// TestEtikettZiffern liest aus echten Druckzeichenketten den EAN-13 und hält ihn gegen die
// Rechnung aus Nummer und Bibliotheksnummer: Beide beschreiben dasselbe Etikett.
func TestEtikettZiffern(t *testing.T) {
	faelle := []struct{ roh, ean string }{
		{"8 *pkpööp#-yxccb*", "8080000012335"},
		{"8 *plpööp#-yxccv*", "8090000012334"},
		{"8 *qöpööp#-yxcc-*", "8100000012330"},
		{"2 *teajpö#-yxcbb*", "2531700012355"},
		{"6 *qgaspp#-yxcbn*", "6151200012356"},
		{"5 *pafopö#-yxcb,*", "5014900012358"}, // in Altsoftware zweimal, einmal mit Bibliotheksnummer 0
	}
	for _, f := range faelle {
		ean, ok := etikettZiffern(f.roh)
		if !ok || ean != f.ean {
			t.Errorf("%q → %q (%v), erwartet %q", f.roh, ean, ok, f.ean)
			continue
		}
		nummer, bib, _ := barcodeInhalt(f.roh)
		if gerechnet, _ := EtikettBarcode(nummer, bib); gerechnet != ean {
			t.Errorf("%q: aus %s/%s gerechnet %q, das Etikett trägt %q", f.roh, nummer, bib, gerechnet, ean)
		}
	}
}

// TestEtikettZifferLehntAb: Stimmen Parität, Prüfziffer oder Zeichenvorrat nicht, ist die
// Zeichenkette kein EAN-13, und es wird gerechnet statt geraten.
func TestEtikettZifferLehntAb(t *testing.T) {
	for _, roh := range []string{
		"",
		"B-00042",
		"8 *ökpööp#-yxccb*", // erste Ziffer passt nicht zur Parität der linken Hälfte
		"8 *pkpööp#-yxccn*", // falsche Prüfziffer
		"8 *pkpööp#pc.bc-*", // rechte Hälfte aus der falschen Reihe
		"8 *pkpöö?#-c.bc-*", // unbekanntes Zeichen
	} {
		if ean, ok := etikettZiffern(roh); ok {
			t.Errorf("%q hätte abgelehnt werden müssen, ergab %q", roh, ean)
		}
	}
}
