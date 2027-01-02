package katalog

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/bestandsbuch"
	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/tuertest"

	"github.com/google/go-cmp/cmp"
)

// Jedes Fach steht einmal, ein Buch ohne Exemplar im Bestand gar nicht, und die Summen zählen nur, was
// dasteht.
func TestSchulbuchbestandAus_GliedertNachFachUndZaehlt(t *testing.T) {
	a := schulbuchbestandAus([]repository.LernmittelTitel{
		{ID: "bestellt", Fach: "Biologie", ImZulauf: 30},
		{ID: "d5", Fach: "Deutsch", Gesamt: 30, Verliehen: 20, Verfuegbar: 9},
		{ID: "d6", Fach: "Deutsch", Gesamt: 10, Verliehen: 10},
		{ID: "ohne", Fach: "", Gesamt: 2, Verfuegbar: 2},
	})
	var gliederung []string
	for _, fach := range a.Faecher {
		var ids []string
		for _, z := range fach.Zeilen {
			ids = append(ids, z.ID)
		}
		gliederung = append(gliederung, fach.Titel+": "+strings.Join(ids, ","))
	}
	if will := []string{"Deutsch: d5,d6", "ohne Fach: ohne"}; !cmp.Equal(gliederung, will) {
		t.Errorf("Gliederung = %q, erwartet %q", gliederung, will)
	}
	if a.Faecher[0].Exemplare != 40 || a.Faecher[1].Exemplare != 2 {
		t.Errorf("Exemplare je Fach = %d und %d, erwartet 40 und 2", a.Faecher[0].Exemplare, a.Faecher[1].Exemplare)
	}
	ist := [5]int{a.AnzahlTitel, a.Exemplare, a.Verliehen, a.Verfuegbar, a.Uebrige}
	if will := [5]int{3, 42, 30, 11, 1}; ist != will {
		t.Errorf("Titel, Exemplare, verliehen, verfügbar, übrige = %v, erwartet %v", ist, will)
	}
}

// Die Oberfläche läuft über die Listen; ein null an ihrer Stelle bräche die Seite ab.
func TestSchulbuchbestand_LeereListenSindAmDrahtKeinNull(t *testing.T) {
	a := schulbuchbestandAus(nil)
	a.Aussonderungen = aussonderungenAus(nil, time.Date(2026, time.September, 16, 0, 0, 0, 0, time.UTC))
	roh, err := json.Marshal(a)
	if err != nil {
		t.Fatalf("Antwort schreiben: %v", err)
	}
	if text := string(roh); strings.Contains(text, "null") || !strings.Contains(text, `"titel":"Aussonderungen seit dem 16.09.2026"`) {
		t.Errorf("leere Antwort = %s", text)
	}
}

// Nur Schulbücher, nach dem Tag geordnet und nicht nach dem Topf, nach dem die Abfrage ordnet. Ein Buch
// der Bücherei aus Landesmitteln ist kein Schulbuch, auch wenn sein Topf „Land“ heißt.
func TestAussonderungenAus_NurSchulbuecherNachTag(t *testing.T) {
	tag := func(d int) time.Time { return time.Date(2026, time.October, d, 10, 0, 0, 0, time.UTC) }
	a := aussonderungenAus([]repository.AbgangsZeile{
		{Datum: tag(9), Barcode: "B-3", Titel: "Atlas", Grund: "VERLUST", Topf: mitteltopf.Land, IstLernmittel: true},
		{Datum: tag(2), Barcode: "B-9", Titel: "Roman", Grund: "VERLUST", Topf: mitteltopf.Land},
		{Datum: tag(2), Barcode: "B-1", Titel: "Fibel", Grund: "VERLUST", Topf: mitteltopf.Schultraeger, IstLernmittel: true},
		{Datum: tag(9), Barcode: "B-7", Titel: "Atlas", Grund: "VERLUST", Topf: mitteltopf.Spende, IstLernmittel: true},
	}, tag(1))
	var zeilen []string
	for _, z := range a.Zeilen {
		zeilen = append(zeilen, z.Titel+" "+z.Barcodes)
	}
	if will := []string{"Fibel B-1", "Atlas B-3, B-7"}; !cmp.Equal(zeilen, will) {
		t.Errorf("Zeilen = %q, erwartet %q", zeilen, will)
	}
	if a.Exemplare != 3 {
		t.Errorf("Exemplare = %d, erwartet 3", a.Exemplare)
	}
}

// Ein Feld, das die Eingabe des Blatts später dazubekommt und das niemand füllt, fällt an
// tuertest.LeereFelder auf.
func TestSchulbuchbestandBlatt_FuelltJedesFeldDerEingabe(t *testing.T) {
	tag := time.Date(2027, time.March, 15, 9, 0, 0, 0, time.UTC)
	a := schulbuchbestandAntwort{AnzahlTitel: 1, Exemplare: 30, Verliehen: 12, Verfuegbar: 17, Uebrige: 1,
		Faecher: []nachweisAbschnitt[repository.LernmittelTitel]{{Titel: "Mathematik", Exemplare: 30,
			Zeilen: []repository.LernmittelTitel{{Titel: "Mathematik 7", Gesamt: 30}}}},
		Aussonderungen: nachweisAbschnitt[bestandsbuch.Abgang]{Titel: "Aussonderungen", Exemplare: 2, Zeilen: []bestandsbuch.Abgang{
			{Datum: tag, Titel: "Atlas", Signatur: "Erd 5", Grund: "VERLUST", GrundText: "Verlust", Anzahl: 2, Barcodes: "B-1, B-2"}}},
	}
	ist := schulbuchbestandBlatt(a, tag)
	will := pdf.Schulbuchbestand{Tag: tag, AnzahlTitel: 1, Exemplare: 30, Verliehen: 12, Verfuegbar: 17, Uebrige: 1,
		Faecher: []pdf.SchulbuchFach{{Titel: "Mathematik", Exemplare: 30, Zeilen: []pdf.Schulbuch{{Titel: "Mathematik 7", Gesamt: 30}}}},
		Aussonderungen: pdf.AbgangsAbschnitt{Titel: "Aussonderungen", Exemplare: 2, Zeilen: []pdf.AbgangsZeile{
			{Datum: tag, Titel: "Atlas", Signatur: "Erd 5", GrundText: "Verlust", Anzahl: 2, Barcodes: "B-1, B-2"}}},
	}
	if !cmp.Equal(ist, will) {
		t.Errorf("Eingabe des Blatts =\n%+v\nerwartet\n%+v", ist, will)
	}
	// Die Felder eines Buchs füllt tuer.SchulbuecherAus; ihr eigener Test zählt sie.
	ist.Faecher[0].Zeilen = []pdf.Schulbuch{}
	if leer := tuertest.LeereFelder(reflect.ValueOf(ist), "pdf.Schulbuchbestand"); len(leer) != 1 || !strings.Contains(leer[0], "Zeilen") {
		t.Errorf("schulbuchbestandBlatt füllt diese Felder nicht: %v", leer)
	}
}
