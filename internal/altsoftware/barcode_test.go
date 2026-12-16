package altsoftware

import (
	"testing"
	"time"
)

// TestBarcodeInhalt entschlüsselt die Zeichenketten des Etikettendrucks. Die Nummern sind erfunden.
//
// Der interessante Fall ist die 720: Ohne die Längenangabe an vorletzter Stelle wären
// „72" und „720" beide `200000` — die Nummer wäre aus dem Etikett nicht eindeutig
// rekonstruierbar, und der Import müsste raten, was auf dem Buch klebt.
func TestBarcodeInhalt(t *testing.T) {
	faelle := []struct {
		roh        string
		nummer     string
		bibliothek string
	}{
		{"7 *qjpöpö#-yxccv*", "717", "0123"},
		{"7 *qkpöpö#-yxccc*", "718", "0123"},
		{"7 *wöpöpö#-yxcc,*", "720", "0123"}, // endet auf 0 – nur über die Länge lesbar
		{"4 *esquöö#-yxcb-*", "43217", "0123"},
		{"5 *rdsqpö#-yxcb,*", "54321", "0123"},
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
	for _, roh := range []string{"", "B-00042", "7 *qjpöpö*", "7 *qjpöp?#-yxccv*", "*qjpöpö#-yxccv*"} {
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

// TestEtikettBarcode rechnet den EAN-13 des Etiketts; drei der Nummern stehen auch als Druckzeichenkette
// in TestBarcodeInhalt.
//
// Die Werte für kurze Nummern (717, 54321) stammen aus ihren Druckzeichenketten, nicht aus
// der Annahme, kürzere Nummern würden links aufgefüllt.
func TestEtikettBarcode(t *testing.T) {
	faelle := []struct {
		exemplarnummer string
		erwartet       string
	}{
		{"256789", "2567890012363"},
		{"267891", "2678910012369"},
		{"234567", "2345670012365"},
		{"76887", "7688700012351"},
		{"717", "7170000012334"},   // Druckzeichenkette 7 *qjpöpö#-yxccv*
		{"43217", "4321700012350"}, // Druckzeichenkette 4 *esquöö#-yxcb-*
		{"54321", "5432100012358"}, // Druckzeichenkette 5 *rdsqpö#-yxcb,*
	}
	for _, f := range faelle {
		got, ok := EtikettBarcode(f.exemplarnummer, "123")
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
		{"", "123"},         // keine Exemplarnummer
		{"12345678", "123"}, // passt nicht in sieben Stellen
		{"0717", "123"},     // führende Null, rechts aufgefüllt nicht von 717 zu trennen
		{"12A456", "123"},   // keine reine Ziffernfolge
		{"256789", ""},      // keine Bibliotheksnummer
		{"256789", "12345"}, // Bibliotheksnummer zu lang
	}
	for _, f := range faelle {
		if got, ok := EtikettBarcode(f.nummer, f.bib); ok {
			t.Errorf("(%q, %q) hätte abgelehnt werden müssen, ergab %q", f.nummer, f.bib, got)
		}
	}
}

// TestEtikettZiffern liest aus der Druckzeichenkette den EAN-13 und hält ihn gegen die
// Rechnung aus Nummer und Bibliotheksnummer: Beide beschreiben dasselbe Etikett.
func TestEtikettZiffern(t *testing.T) {
	faelle := []struct{ roh, ean string }{
		{"7 *qjpöpö#-yxccv*", "7170000012334"},
		{"7 *qkpöpö#-yxccc*", "7180000012333"},
		{"7 *wöpöpö#-yxcc,*", "7200000012338"},
		{"4 *esquöö#-yxcb-*", "4321700012350"},
		{"5 *rdsqpö#-yxcb,*", "5432100012358"},
		{"6 *tfdspp#-yxcb.*", "6543200012359"}, // in der bisherigen Bibliothekssoftware zweimal, einmal mit Bibliotheksnummer 0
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
		"7 *ajpöpö#-yxccv*", // erste Ziffer passt nicht zur Parität der linken Hälfte
		"7 *qjpöpö#-yxccy*", // falsche Prüfziffer
		"7 *qjpöpö#pyxccv*", // rechte Hälfte aus der falschen Reihe
		"7 *qjpöp?#-yxccv*", // unbekanntes Zeichen
	} {
		if ean, ok := etikettZiffern(roh); ok {
			t.Errorf("%q hätte abgelehnt werden müssen, ergab %q", roh, ean)
		}
	}
}
