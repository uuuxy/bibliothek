package repository

import (
	"errors"
	"slices"
	"testing"
)

func text(s string) *string { return &s }

// Leer heißt unbekannt und wird aufgefüllt, auch ein Feld aus Leerraum; was am Ziel steht,
// bleibt. Der Schulzweig ist die Ausnahme: Leer heißt dort „gilt für alle".
func TestFuegeTitelZusammen_FuelltLeeresAuf(t *testing.T) {
	ziel := titelStand{
		id: "z", titel: "Mathematik 5", medientyp: "Buch", erweitert: "{}",
		untertitel: text("  "), autor: text("Anna Autorin"), sprache: text("Deutsch"),
	}
	quelle := titelStand{
		id: "q", titel: "Mathematik 5", medientyp: "Buch", erweitert: `{"altsoftware_eigentumsvermerk": "Land"}`,
		isbn: text("9783060130764"), untertitel: text("Arbeitsheft"), autor: text("A. Autorin"),
		zweig: text("G"), jahrgangVon: text("5"), jahrgangBis: text("6"), zaehldatum: text("2026-10-01"),
		coverURL: text("/uploads/cover/q.jpg"), coverStatus: text("FOUND"),
		reihe: text("Musterreihe"), sprache: text("Englisch"),
	}

	nachher, uebernommen, abweichend, err := fuegeTitelZusammen(ziel, quelle)
	if err != nil {
		t.Fatalf("fuegeTitelZusammen: %v", err)
	}
	if wert(nachher.isbn) != "9783060130764" || wert(nachher.untertitel) != "Arbeitsheft" ||
		wert(nachher.autor) != "Anna Autorin" || nachher.zweig != nil ||
		wert(nachher.jahrgangVon) != "5" || wert(nachher.coverStatus) != "FOUND" ||
		wert(nachher.reihe) != "Musterreihe" || wert(nachher.sprache) != "Deutsch" {
		t.Errorf("nachher: %+v", nachher)
	}
	if nachher.erweitert != quelle.erweitert {
		t.Errorf("weitere Angaben %q, erwartet die der Quelle zum Ergänzen", nachher.erweitert)
	}
	want := []TitelFeld{
		{"ISBN", "9783060130764"}, {"Untertitel", "Arbeitsheft"}, {"Reihe", "Musterreihe"}, {"Zähldatum", "01.10.2026"},
		{"Jahrgang", "5–6"}, {"Cover", ""},
	}
	if !slices.Equal(uebernommen, want) {
		t.Errorf("übernommen %+v, erwartet %+v", uebernommen, want)
	}
	wantAb := []TitelAbweichung{{"Schulzweig", "alle", "G"}, {"Autor", "Anna Autorin", "A. Autorin"}, {"Sprache", "Deutsch", "Englisch"}}
	if !slices.Equal(abweichend, wantAb) {
		t.Errorf("abweichend %+v, erwartet %+v", abweichend, wantAb)
	}
}

// Titel, Art und Lernmittel füllt die Quelle nie auf; sind sie verschieden, stehen sie vorn,
// weil sie bestimmen, was das Ziel danach ist.
func TestFuegeTitelZusammen_NenntAbweichungenVorn(t *testing.T) {
	ziel := titelStand{titel: "Natur und Technik 7/10", medientyp: "Buch", istLernmittel: true, verlag: text("Cornelsen"), listenpreis: text("28.99")}
	quelle := titelStand{titel: "Natur und Technik - Biologie", medientyp: "Arbeitsheft", verlag: text("Klett"), listenpreis: text("12.50")}

	_, _, abweichend, err := fuegeTitelZusammen(ziel, quelle)
	if err != nil {
		t.Fatalf("fuegeTitelZusammen: %v", err)
	}
	want := []TitelAbweichung{
		{"Titel", "Natur und Technik 7/10", "Natur und Technik - Biologie"},
		{"Art des Mediums", "Buch", "Arbeitsheft"},
		{"Lernmittel", "ja", "nein"},
		{"Verlag", "Cornelsen", "Klett"},
		{"Listenpreis", "28,99 €", "12,50 €"},
	}
	if !slices.Equal(abweichend, want) {
		t.Errorf("abweichend %+v, erwartet %+v", abweichend, want)
	}
}

// Der Mehrjahresband gehört zum Jahrgang: Er sagt, dass das Buch bis zum Ende der Spanne beim
// Kind bleibt, und rechnet so die Frist der Ausleihe. Ein Ziel ohne Jahrgang bekommt beides von
// der Quelle; eines mit Jahrgang behält beides, und ein Unterschied steht unter den Abweichungen.
func TestFuegeTitelZusammen_MehrjahresbandKommtMitDemJahrgang(t *testing.T) {
	quelle := titelStand{titel: "Natur und Technik", medientyp: "Buch", istLernmittel: true,
		jahrgangVon: text("7"), jahrgangBis: text("10"), mehrjahresband: true}

	ohneJahrgang := titelStand{titel: "Natur und Technik", medientyp: "Buch", istLernmittel: true}
	nachher, uebernommen, abweichend, err := fuegeTitelZusammen(ohneJahrgang, quelle)
	if err != nil {
		t.Fatalf("fuegeTitelZusammen: %v", err)
	}
	if !nachher.mehrjahresband || wert(nachher.jahrgangBis) != "10" {
		t.Errorf("ohne eigenen Jahrgang: Mehrjahresband %v, Jahrgang bis %q; erwartet beides von der Quelle",
			nachher.mehrjahresband, wert(nachher.jahrgangBis))
	}
	if want := []TitelFeld{{"Jahrgang", "7–10"}, {"Mehrjahresband", "ja"}}; !slices.Equal(uebernommen, want) {
		t.Errorf("übernommen %+v, erwartet %+v", uebernommen, want)
	}
	if len(abweichend) != 0 {
		t.Errorf("abweichend %+v, erwartet nichts", abweichend)
	}

	mitJahrgang := titelStand{titel: "Natur und Technik", medientyp: "Buch", istLernmittel: true,
		jahrgangVon: text("7"), jahrgangBis: text("10")}
	nachher, uebernommen, abweichend, err = fuegeTitelZusammen(mitJahrgang, quelle)
	if err != nil {
		t.Fatalf("fuegeTitelZusammen: %v", err)
	}
	if nachher.mehrjahresband || len(uebernommen) != 0 {
		t.Errorf("mit eigenem Jahrgang: Mehrjahresband %v, übernommen %+v; erwartet den eigenen Stand", nachher.mehrjahresband, uebernommen)
	}
	if want := []TitelAbweichung{{"Mehrjahresband", "nein", "ja"}}; !slices.Equal(abweichend, want) {
		t.Errorf("abweichend %+v, erwartet %+v", abweichend, want)
	}

	// Ein Buch der Schülerbücherei macht die Quelle zum Lernmittel, und erst damit darf es den
	// Mehrjahresband tragen (chk_mehrjahresband_spanne): Er kommt mit dem Jahrgang.
	buecherei := titelStand{titel: "Natur und Technik", medientyp: "Buch"}
	nachher, uebernommen, abweichend, err = fuegeTitelZusammen(buecherei, quelle)
	if err != nil {
		t.Fatalf("fuegeTitelZusammen: %v", err)
	}
	if !nachher.istLernmittel || !nachher.mehrjahresband {
		t.Errorf("Buch der Schülerbücherei: Lernmittel %v, Mehrjahresband %v; erwartet beides von der Quelle",
			nachher.istLernmittel, nachher.mehrjahresband)
	}
	if want := []TitelFeld{{"Lernmittel", "ja"}, {"Jahrgang", "7–10"}, {"Mehrjahresband", "ja"}}; !slices.Equal(uebernommen, want) {
		t.Errorf("übernommen %+v, erwartet %+v", uebernommen, want)
	}
	if len(abweichend) != 0 {
		t.Errorf("abweichend %+v, erwartet nichts", abweichend)
	}
}

// Lernmittel geht nie verloren, wie beim Listenimport: Ist einer der beiden Titel ein Lernmittel,
// ist es das Ziel danach auch. Sonst bekämen die Schulbücher der Quelle Frist und Ausleihlimit
// der Bücherei.
func TestFuegeTitelZusammen_LernmittelGehtNichtVerloren(t *testing.T) {
	buecherei := titelStand{titel: "Natur und Technik", medientyp: "Buch"}
	lernmittel := titelStand{titel: "Natur und Technik", medientyp: "Buch", istLernmittel: true}

	nachher, uebernommen, abweichend, err := fuegeTitelZusammen(buecherei, lernmittel)
	if err != nil {
		t.Fatalf("fuegeTitelZusammen: %v", err)
	}
	if !nachher.istLernmittel {
		t.Error("Ziel aus der Bücherei, Quelle Lernmittel: Das Ziel ist danach kein Lernmittel")
	}
	if want := []TitelFeld{{"Lernmittel", "ja"}}; !slices.Equal(uebernommen, want) {
		t.Errorf("übernommen %+v, erwartet %+v", uebernommen, want)
	}
	if len(abweichend) != 0 {
		t.Errorf("abweichend %+v, erwartet nichts", abweichend)
	}

	// Umgekehrt behält das Ziel sein Ja, und der Unterschied steht unter den Abweichungen.
	nachher, uebernommen, abweichend, err = fuegeTitelZusammen(lernmittel, buecherei)
	if err != nil {
		t.Fatalf("fuegeTitelZusammen: %v", err)
	}
	if !nachher.istLernmittel || len(uebernommen) != 0 {
		t.Errorf("Ziel Lernmittel: Lernmittel %v, übernommen %+v; erwartet den eigenen Stand", nachher.istLernmittel, uebernommen)
	}
	if want := []TitelAbweichung{{"Lernmittel", "ja", "nein"}}; !slices.Equal(abweichend, want) {
		t.Errorf("abweichend %+v, erwartet %+v", abweichend, want)
	}
}

// Zwei ISBN sind zwei Ausgaben.
func TestFuegeTitelZusammen_ZweiISBN(t *testing.T) {
	_, _, _, err := fuegeTitelZusammen(titelStand{isbn: text("9783060158423")}, titelStand{isbn: text("9783060130764")})
	if !errors.Is(err, ErrTitelZusammenfuehrenZweiISBN) {
		t.Fatalf("Fehler %v, erwartet ErrTitelZusammenfuehrenZweiISBN", err)
	}
}
