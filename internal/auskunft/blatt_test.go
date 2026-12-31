package auskunft

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/repository"
)

// Das Blatt schreibt jede Art eines Lesers aus. Die Arten stehen in den Prüffällen, die Server
// und Browser beide lesen; eine Art, die dsgvoLeserart nicht kennt, stünde mit ihrem Wert aus
// der Datenbank auf dem Blatt.
func TestDSGVOLeserart_SchreibtJedeArtAus(t *testing.T) {
	const faelleDatei = "../../frontend/src/lib/components/leser/leserArt.faelle.json"
	roh, err := os.ReadFile(faelleDatei)
	if err != nil {
		t.Fatalf("Prüffälle lesen: %v", err)
	}
	var pruefung struct {
		Arten []struct {
			Art string `json:"art"`
		} `json:"arten"`
	}
	if err := json.Unmarshal(roh, &pruefung); err != nil {
		t.Fatalf("Prüffälle: %v", err)
	}
	if len(pruefung.Arten) < 7 {
		t.Fatalf("%d Arten — erwartet mindestens 7: liest der Test noch auf leserArt.faelle.json?",
			len(pruefung.Arten))
	}
	for _, a := range pruefung.Arten {
		if dsgvoLeserart(a.Art) == a.Art {
			t.Errorf("%s: Die Auskunft schreibt die Art nicht aus", a.Art)
		}
	}
}

// Geburtsdatum und Schuleintritt kommen als Text aus der Datenbank; auf dem Blatt stehen sie wie
// jeder andere Tag.
func TestBlatt_TageAusDerDatenbankStehenDeutsch(t *testing.T) {
	geboren, eintritt := "2013-03-14", "2023-09-04"
	roh, err := ErzeugeBlatt(Antwort{Stammdaten: Stammdaten{Geburtsdatum: &geboren, SchulEintrittAm: &eintritt}}, pdf.SchuleInfo{})
	if err != nil {
		t.Fatal(err)
	}
	texte := pdftest.TexteInReihenfolge(t, roh)
	for feld, tag := range map[string]string{"Geburtsdatum": "14.03.2013", "Schuleintritt": "04.09.2023"} {
		stelle := slices.Index(texte, feld)
		if stelle < 0 || texte[stelle+1] != tag {
			t.Errorf("%s steht nicht als %s auf dem Blatt: %q", feld, tag, texte)
		}
	}
}

// Der Empfänger eines Briefs steht wie auf dem Umschlag, ohne Lücken, wo etwas fehlt; geleert von der
// Tilgung bleibt ein Strich.
func TestDSGVOEmpfaenger_WieAufDemUmschlag(t *testing.T) {
	for gespeichert, erwartet := range map[string]string{
		`{"anrede":"Sehr geehrte Erziehungsberechtigte,","an_zeile":"An die Erziehungsberechtigten von","name":"Mia Muster","strasse":"Weg 1","plz":"12345","ort":"Musterstadt"}`: "An die Erziehungsberechtigten von Mia Muster, Weg 1, 12345 Musterstadt · anrede: Sehr geehrte Erziehungsberechtigte",
		`{"an_zeile":"","name":"Mia Muster","strasse":"","plz":"","ort":"Musterstadt"}`:                                                                                           "Mia Muster, Musterstadt",
		`{}`: "–",
	} {
		if got := dsgvoEmpfaenger(json.RawMessage(gespeichert)); got != erwartet {
			t.Errorf("%s: %q, erwartet %q", gespeichert, got, erwartet)
		}
	}
}

// Was es zu einer Ausleihe nicht gibt, steht nicht auf dem Blatt: keine „Mahnstufe: 0“ und kein
// „verlängert: 0-mal“. Eine übernommene Mahnstufe hat keinen Tag und steht trotzdem da.
func TestDSGVOAusleihZeilen_NurWasEsGibt(t *testing.T) {
	if zeilen := dsgvoAusleihZeilen(Ausleihe{}); len(zeilen) != 1 {
		t.Errorf("gewöhnliche Ausleihe: %q, erwartet eine Zeile", zeilen)
	}
	zeilen := dsgvoAusleihZeilen(Ausleihe{Mahnstufe: 2})
	if len(zeilen) != 2 || zeilen[1] != "Mahnstufe: 2 · letzte Mahnung: –" {
		t.Errorf("übernommene Mahnstufe: %q", zeilen)
	}
}

// Auf einem Buch aus der bisherigen Bibliothekssoftware ist die kurze Nummer gedruckt, und sie steht auf dem
// Blatt; den ganzen Strichcode trägt die Datei der Auskunft.
func TestBlatt_NenntDieNummerVomAltenEtikett(t *testing.T) {
	const strichcode = "7688700012351"
	roh, err := ErzeugeBlatt(Antwort{
		Ausleihen:          []Ausleihe{{Gegenstand: "Momo", Barcode: strichcode}},
		Schadensfaelle:     []Schadensfall{{Gegenstand: "Krabat", Barcode: strichcode}},
		NachbuchMeldungen:  []NachbuchMeldung{{Barcode: strichcode}},
		ProtokollEintraege: []ProtokollEintrag{{Tabelle: "ausleihen", Aktion: "CHECKOUT", Gegenstand: "Ronja", Barcode: strichcode}},
	}, pdf.SchuleInfo{})
	if err != nil {
		t.Fatal(err)
	}
	blatt := strings.Join(pdftest.TexteInReihenfolge(t, roh), "\n")
	for _, soll := range []string{"Barcode: 76887 · ausgeliehen", "Krabat · Barcode: 76887", "Buch: 76887", "Ronja, Barcode 76887"} {
		if !strings.Contains(blatt, soll) {
			t.Errorf("auf dem Blatt fehlt %q", soll)
		}
	}
	if strings.Contains(blatt, strichcode) {
		t.Errorf("auf dem Blatt steht der Strichcode %s", strichcode)
	}
}

// Ein Wort der Datenbank steht in der Schreibweise des Programms auf dem Blatt, und ein unbekanntes
// Abgangsjahr als Strich, nicht als Jahr 0.
func TestBlatt_StatusMitUmlautUndUnbekanntesAbgangsjahr(t *testing.T) {
	roh, err := ErzeugeBlatt(Antwort{Bescheide: []Bescheid{{Status: "uebergeben"}}}, pdf.SchuleInfo{})
	if err != nil {
		t.Fatal(err)
	}
	texte := pdftest.TexteInReihenfolge(t, roh)
	if i := slices.Index(texte, "Abgangsjahr"); i < 0 || texte[i+1] != "–" {
		t.Errorf("unbekanntes Abgangsjahr: %q, erwartet ein Strich", texte)
	}
	if !slices.ContainsFunc(texte, func(z string) bool { return strings.Contains(z, "Status: übergeben") }) {
		t.Errorf("„Status: übergeben“ fehlt: %q", texte)
	}
}

// Was die Datenbank als Kennwort speichert, steht auf dem Blatt in Worten.
func TestBlatt_KennwoerterStehenInWorten(t *testing.T) {
	for _, f := range []struct{ kennwort, blatt, worte string }{
		{"nicht_zurueckgegeben", dsgvoSchadensart(string(repository.SchadensArtNichtZurueck)), "nicht zurückgegeben"},
		{"beschaedigt", dsgvoSchadensart(string(repository.SchadensArtBeschaedigt)), "beschädigt"},
		{"umgebucht", dsgvoNachbuchErgebnis(repository.NachbuchUmgebucht), "lag bei jemand anderem, dort zurückgenommen und neu ausgeliehen"},
		{"nur_reaktiviert", dsgvoNachbuchErgebnis(repository.NachbuchNurReaktiviert), "Buch war abgeschrieben und ist wieder im Umlauf"},
		{"nicht_gebucht", dsgvoNachbuchErgebnis(repository.NachbuchNichtGebucht), "nicht gebucht"},
		{"veraltet", dsgvoNachbuchErgebnis(repository.NachbuchVeraltet), "nicht gebucht, weil es schon eine neuere Buchung gab"},
		{"bereits_ausgeliehen", dsgvoNachbuchErgebnis(repository.NachbuchBereitsAusgeliehen), "war schon ausgeliehen"},
		{"zurueckgegeben", dsgvoNachbuchErgebnis(repository.NachbuchZurueckgegeben), "zurückgegeben"},
		{"ausleiher", dsgvoNachbuchRolle("ausleiher"), "ausleihende Person"},
		{"vorbesitzer", dsgvoNachbuchRolle("vorbesitzer"), "zuvor ausleihende Person"},
	} {
		if f.blatt != f.worte {
			t.Errorf("%s: auf dem Blatt steht %q, erwartet %q", f.kennwort, f.blatt, f.worte)
		}
	}
}
