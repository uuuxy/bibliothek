package service

import "testing"

// Der Satz in den Meldungen nennt die Nummer, die auf dem Buch steht: bei einem Etikett aus der
// bisherigen Bibliothekssoftware die kurze (erfunden), sonst den Barcode.
func TestAbholfachAufgabe_NenntDieGedruckteNummer(t *testing.T) {
	for _, f := range []struct {
		barcode      string
		bleibtImFach bool
		want         string
	}{
		{"7688700012351", false, "Das reservierte Exemplar 76887 muss zurück ins Regal."},
		{"7688700012351", true, "Das reservierte Exemplar 76887 bleibt im Abholfach, jetzt für den Nächsten in der Warteschlange."},
		{"B-00100", false, "Das reservierte Exemplar B-00100 muss zurück ins Regal."},
	} {
		if got := AbholfachAufgabe(false, f.barcode, f.bleibtImFach); got != f.want {
			t.Errorf("AbholfachAufgabe(false, %q, %v) = %q, erwartet %q", f.barcode, f.bleibtImFach, got, f.want)
		}
	}
}
