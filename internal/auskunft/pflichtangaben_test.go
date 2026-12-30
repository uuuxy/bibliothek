package auskunft

import (
	"strings"
	"testing"
)

// Die Speicherdauer nennt die eingestellte Karenzzeit, keine feste Zahl: Der Löschjob rechnet
// mit abgaenger_karenz_tage, und die Auskunft nennt dieselbe Frist.
func TestDSGVOVerarbeitungsangaben_KarenzAusEinstellung(t *testing.T) {
	va := dsgvoVerarbeitungsangaben(90, 730, 5, 24)
	if !strings.Contains(va.Speicherdauer, "Karenzzeit von 5 Tagen") {
		t.Errorf("Speicherdauer nennt die Karenz nicht: %q", va.Speicherdauer)
	}
	if strings.Contains(va.Speicherdauer, "360") {
		t.Errorf("Speicherdauer trägt noch die alte feste Frist: %q", va.Speicherdauer)
	}
	if va := dsgvoVerarbeitungsangaben(90, 730, 0, 24); !strings.Contains(va.Speicherdauer, "sofort nach dem letzten Vorgang") {
		t.Errorf("Karenz 0 muss sofort heißen: %q", va.Speicherdauer)
	}
}

// Die Herkunft nennt jeden Weg, auf dem Stammdaten in die Leserdatei kommen, auch die
// Übernahme aus dem bisherigen Bibliotheksprogramm (internal/altsoftware/schreiber_personen.go
// legt Schüler und Lehrkräfte an).
func TestDSGVOHerkunft_NenntDieUebernahme(t *testing.T) {
	for art, va := range map[string]Verarbeitungsangaben{
		"schueler":  dsgvoVerarbeitungsangaben(90, 730, 90, 24),
		"lehrkraft": dsgvoVerarbeitungsangabenKollegium(FristWerte{LesehistorieTage: 90, LernmittelTage: 730, KarenzTage: 90, ProtokollMonate: 24, AnliegenTage: 365}),
	} {
		if !strings.Contains(va.Herkunft, "Übernahme aus dem bisherigen Bibliotheksprogramm") {
			t.Errorf("%s: Herkunft nennt die Übernahme nicht: %q", art, va.Herkunft)
		}
		// Was sie mitbringt, steht ganz da: Die Auskunft nennt die Herkunft jeder Angabe.
		for _, angabe := range []string{"Ausweisnummer", "Geburtsdatum", "Telefon", "E-Mail", "Bemerkung", "Foto", "Ausleihen", "allen weiteren Angaben"} {
			if !strings.Contains(va.Herkunft, angabe) {
				t.Errorf("%s: Herkunft nennt %s nicht: %q", art, angabe, va.Herkunft)
			}
		}
	}
}

// Welche Klasse eine Lehrkraft leitet, trägt auch der LUSD-Import ein (internal/lusd/klassenleitungen.go).
func TestDSGVOHerkunft_NenntDieKlassenleitungAusDerSchuelerliste(t *testing.T) {
	va := dsgvoVerarbeitungsangabenKollegium(FristWerte{LesehistorieTage: 90, LernmittelTage: 730, KarenzTage: 90, ProtokollMonate: 24, AnliegenTage: 365})
	if !strings.Contains(va.Herkunft, "welche Klasse die Person leitet, aus der Schülerliste des Schulverwaltungsprogramms") {
		t.Errorf("die Herkunft der Klassenleitung fehlt: %q", va.Herkunft)
	}
}

// Die Theke schickt auch Helfern die Angaben aus thekenLeser (internal/api/theke/theken_leser.go) und
// beim Schüler die Hinweise der eingabeAntwort; die Auskunft nennt sie vollständig. Vormerken können
// nur Schüler, deshalb fehlen die Vormerkungen im Satz für das Kollegium. Was die Rückgabe über den
// Ausleiher und eine stornierte Forderung meldet, gilt für jede Leserart.
func TestDSGVOEmpfaenger_NenntWasHelferSehen(t *testing.T) {
	for art, fall := range map[string]struct {
		va   Verarbeitungsangaben
		satz string
	}{
		"schueler": {dsgvoVerarbeitungsangaben(90, 730, 90, 24),
			"Helfer an der Theke sehen vom Schülerdatensatz nur Name, Klasse, Ausweisnummer und Sperrstatus. Beim Ausleihen und Zurückgeben sehen sie außerdem die Titel vorgemerkter Bücher, die im Abholfach liegen, gerade zurückkommen oder aus dem Regal geholt sind, bis wann ein Buch im Abholfach bereitliegt, ob die Person ein Schulbuch schon hat, und die Zahl überfälliger Medien, unbezahlter Schadensfälle oder laufender Ausleihen, wenn diese eine Ausleihe aufhalten. " +
				"Beim Zurückgeben sehen sie, wer das Buch ausgeliehen hatte, und kommt ein Buch zurück, für das eine Forderung offen war, deren Betrag oder die Nummer des Bescheids, auf dem sie steht."},
		"lehrkraft": {dsgvoVerarbeitungsangabenKollegium(FristWerte{LesehistorieTage: 90, LernmittelTage: 730, KarenzTage: 90, ProtokollMonate: 24, AnliegenTage: 365}),
			"Helfer an der Theke sehen vom Leserdatensatz nur Name, Art, Ausweisnummer, Sperrstatus und ob die Person ehemalig ist. " +
				"Beim Zurückgeben sehen sie, wer das Buch ausgeliehen hatte, und kommt ein Buch zurück, für das eine Forderung offen war, deren Betrag oder die Nummer des Bescheids, auf dem sie steht."},
	} {
		if !strings.Contains(fall.va.Empfaenger, fall.satz) {
			t.Errorf("%s: die Auskunft nennt nicht, was Helfer sehen: %q", art, fall.va.Empfaenger)
		}
	}
}
