package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

// probeWoerter ist eine Seite des Etikettendrucks mit zwei Spalten, wie pdftotext -bbox sie ausgibt:
// je Etikett erst der Strichcode, darunter die Bibliotheksnummer und die Lesernummer, dann der Name.
const probeWoerter = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd"><html xmlns="http://www.w3.org/1999/xhtml">
<head><title>Druck</title><meta name="Creator" content="x"/></head>
<body><doc>
  <page width="595" height="842">
    <word xMin="108" yMin="90.2" xMax="130" yMax="98">[1234]</word>
    <word xMin="133" yMin="90.2" xMax="150" yMax="98">101</word>
    <word xMin="108" yMin="100" xMax="150" yMax="108">Pr&ouml;be</word>
    <word xMin="378" yMin="90.2" xMax="400" yMax="98">[1234]</word>
    <word xMin="403" yMin="91.0" xMax="420" yMax="98">102</word>
    <word xMin="108" yMin="190" xMax="130" yMax="198">[1234]</word>
    <word xMin="133" yMin="190" xMax="150" yMax="198">103</word>
  </page>
  <page width="595" height="842"></page>
</doc></body></html>`

// probeCodes sind die Strichcodes der Seite, wie zbarimg --xml sie ausgibt, in Bildpunkten bei 300
// Punkten je Zoll.
const probeCodes = `<barcodes xmlns='http://zbar.sourceforge.net/2008/barcode'>
<source href='/tmp/seite.png'><index num='0'>
<symbol type='CODE-128' quality='238' orientation='UP'><polygon points='+450,+700 +892,+701 +450,+750 +892,+751'/><data><![CDATA[B00000000103]]></data></symbol>
<symbol type='CODE-128' quality='237' orientation='UP'><polygon points='+450,+200 +892,+201 +450,+360 +892,+361'/><data><![CDATA[B00000000101]]></data></symbol>
<symbol type='CODE-128' quality='237' orientation='UP'><polygon points='+1572,+200 +2014,+201 +1572,+360 +2014,+361'/><data><![CDATA[B00000000102]]></data></symbol>
</index></source></barcodes>`

func liesProbe(t *testing.T) ([]wortlage, []codelage) {
	t.Helper()
	seiten, err := leseSeiten([]byte(probeWoerter))
	if err != nil || len(seiten) != 2 || len(seiten[0]) != 7 || len(seiten[1]) != 0 {
		t.Fatalf("leseSeiten = %v, %v, erwartet zwei Seiten mit 7 und 0 Wörtern", seiten, err)
	}
	codes, err := leseCodes([]byte(probeCodes))
	if err != nil || len(codes) != 3 {
		t.Fatalf("leseCodes = %v, %v, erwartet drei Strichcodes", codes, err)
	}
	return seiten[0], codes
}

// Jede Lesernummer bekommt den Strichcode ihrer Spalte, der am nächsten darüber steht. Einen weiter
// verschoben, öffnete jeder Ausweis an der Theke ein anderes Kind.
func TestOrdneZu(t *testing.T) {
	woerter, codes := liesProbe(t)
	b := ausweisbilanz{Nummern: map[string]string{}}
	b.ordneZu(woerter, codes)
	want := ausweisbilanz{Seiten: 1, Codes: 3,
		Nummern: map[string]string{"101": "B00000000101", "102": "B00000000102", "103": "B00000000103"}}
	if diff := cmp.Diff(want, b); diff != "" {
		t.Errorf("ordneZu (-erwartet +ist):\n%s", diff)
	}
	if !b.vollstaendig() {
		t.Error("vollstaendig = false, erwartet true: Jedes Etikett hat seinen Strichcode")
	}
}

// Was sich nicht eindeutig zuordnen lässt, zählt die Bilanz, und das Werkzeug hält an.
func TestOrdneZuNenntWasNichtPasst(t *testing.T) {
	woerter, codes := liesProbe(t)
	for name, f := range map[string]struct {
		codes []codelage
		want  ausweisbilanz
	}{
		"Strichcode fehlt": {codes[:2], ausweisbilanz{Seiten: 1, Codes: 2, OhneCode: 1,
			Nummern: map[string]string{"101": "B00000000101", "103": "B00000000103"}}},
		"Strichcode ohne Etikett": {append(codes[:3:3], codelage{x0: 108, x1: 214, y1: 700, wert: "B9"}),
			ausweisbilanz{Seiten: 1, Codes: 4, Ungenutzt: 1,
				Nummern: map[string]string{"101": "B00000000101", "102": "B00000000102", "103": "B00000000103"}}},
		"zwei gleich nah": {append(codes[:3:3], codelage{x0: 108, x1: 214, y1: 88, wert: "B9"}),
			ausweisbilanz{Seiten: 1, Codes: 4, Mehrdeutig: 1, Ungenutzt: 2,
				Nummern: map[string]string{"102": "B00000000102", "103": "B00000000103"}}},
	} {
		b := ausweisbilanz{Nummern: map[string]string{}}
		b.ordneZu(woerter, f.codes)
		if diff := cmp.Diff(f.want, b); diff != "" {
			t.Errorf("%s: ordneZu (-erwartet +ist):\n%s", name, diff)
		}
		if b.vollstaendig() {
			t.Errorf("%s: vollstaendig = true, erwartet false", name)
		}
	}
}

// Ist der Strichcode eines Etiketts unlesbar und steht in seiner Spalte ein anderes darüber, bekäme
// das Kind die Nummer des anderen: Das Werkzeug hält an, statt zwei Lesern eine Karte zu geben.
func TestOrdneZuMeldetEinenStrichcodeAnZweiLesern(t *testing.T) {
	woerter, codes := liesProbe(t)
	b := ausweisbilanz{Nummern: map[string]string{}}
	b.ordneZu(woerter, codes[1:]) // ohne den Strichcode von 103, dem zweiten Etikett der ersten Spalte
	if b.Nummern["103"] != b.Nummern["101"] {
		t.Fatalf("Nummern = %v, erwartet derselbe Strichcode an 101 und 103", b.Nummern)
	}
	if b.doppelt() != 1 || b.vollstaendig() {
		t.Errorf("doppelt = %d, vollständig %v, erwartet 1 und false", b.doppelt(), b.vollstaendig())
	}
}

// Dieselbe Lesernummer mit einem zweiten Strichcode ist ein Widerspruch, kein Ersatz.
func TestOrdneZuMeldetZweiCodesEinerNummer(t *testing.T) {
	woerter, codes := liesProbe(t)
	b := ausweisbilanz{Nummern: map[string]string{"101": "B99999999999"}}
	b.ordneZu(woerter, codes)
	if b.Mehrdeutig != 1 || b.vollstaendig() {
		t.Errorf("ordneZu = %d mehrdeutig, vollständig %v, erwartet 1 und false", b.Mehrdeutig, b.vollstaendig())
	}
}

func TestLeseCodesOhneStrichcode(t *testing.T) {
	if codes, err := leseCodes([]byte("\n")); err != nil || len(codes) != 0 {
		t.Errorf("leseCodes einer Seite ohne Strichcode = %v, %v, erwartet keine", codes, err)
	}
	if _, err := leseCodes([]byte("<barcodes><source><index><symbol><polygon points='1;2'/></symbol></index></source></barcodes>")); err == nil {
		t.Error("leseCodes mit unlesbarer Lage = nil, erwartet einen Fehler")
	}
	if _, err := leseSeiten([]byte("<html")); err == nil {
		t.Error("leseSeiten einer abgeschnittenen Ausgabe = nil, erwartet einen Fehler")
	}
}
