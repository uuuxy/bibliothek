package altsoftware

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// Aus der Historie kommt, was die Tabelle Verleih nicht führt. Eine Zeile ohne Rückgabe endet mit der
// nächsten Ausgabe desselben Buchs, in der Historie oder in Verleih, und ohne eine am Tag der eigenen.
func TestLeseHistorie(t *testing.T) {
	tag := func(monat, t int) time.Time { return time.Date(2024, time.Month(monat), t, 0, 0, 0, 0, time.UTC) }
	laufende := []Ausleihe{{ID: "900", ExemplarID: "E1", LeserID: "L1", AusgeliehenAm: tag(9, 1)}}
	frueher, err := leseHistorie(strings.NewReader("Buchungsnummer,Exemplar,Leser,Verleih,LeserAnzeige,Rueckgabedatum,Verleihdatum\n"+
		"1,E1,L1,801,\"Muster Erika 12\",\"06/01/24 00:00:00\",\"05/01/24 00:00:00\"\n"+
		"2,E1,L2,802,\"Muster Max 13\",,\"07/01/24 00:00:00\"\n"+ // endet mit Nr. 3
		"3,E1,L2,803,\"Muster Max 13\",,\"08/01/24 00:00:00\"\n"+ // endet mit der laufenden
		"4,E1,L1,900,\"Muster Erika 12\",,\"09/01/24 00:00:00\"\n"+ // die laufende selbst
		"5,E2,L9,804,\"Fremd Ida 14\",,\"03/01/24 00:00:00\"\n"+ // keine spätere
		"6,E2,L9,805,\"Fremd Ida 14\",\"01/01/24 00:00:00\",\"02/01/24 00:00:00\"\n"+ // Rückgabe vor der Ausgabe
		"7,,L9,806,\"Fremd Ida 14\",,\"02/01/24 00:00:00\"\n"+
		"8,E2,L9,807,\"Fremd Ida 14\",,\n"), laufende)
	if err != nil {
		t.Fatalf("leseHistorie: %v", err)
	}
	want := []Ausleihe{
		{ID: "1", ExemplarID: "E1", LeserID: "L1", AusgeliehenAm: tag(5, 1), RueckgabeAm: tag(6, 1), Zurueckgegeben: true, Frueher: true},
		{ID: "2", ExemplarID: "E1", LeserID: "L2", AusgeliehenAm: tag(7, 1), RueckgabeAm: tag(8, 1), Zurueckgegeben: true, Frueher: true},
		{ID: "3", ExemplarID: "E1", LeserID: "L2", AusgeliehenAm: tag(8, 1), RueckgabeAm: tag(9, 1), Zurueckgegeben: true, Frueher: true},
		{ID: "5", ExemplarID: "E2", LeserID: "L9", AusgeliehenAm: tag(3, 1), RueckgabeAm: tag(3, 1), Zurueckgegeben: true, Frueher: true},
		{ID: "6", ExemplarID: "E2", LeserID: "L9", AusgeliehenAm: tag(2, 1), RueckgabeAm: tag(3, 1), Zurueckgegeben: true, Frueher: true},
	}
	if diff := cmp.Diff(want, frueher); diff != "" {
		t.Errorf("leseHistorie (-erwartet +ist):\n%s", diff)
	}
	if n := FruehereOhneLeser(&Altbestand{Leser: []Leser{{ID: "L1"}, {ID: "L2"}}, Frueher: frueher}); n != 2 {
		t.Errorf("FruehereOhneLeser = %d, erwartet 2", n)
	}
	if _, err := leseHistorie(strings.NewReader("Buchungsnummer,Exemplar\n1,E1\n"), nil); err == nil {
		t.Error("eine Historie ohne ihre Spalten ist lesbar")
	}
}

// Die bisherige Bibliothekssoftware führt manche Ausleihe ein zweites Mal ohne Rückgabe: dasselbe Buch, derselbe Leser, derselbe Tag.
// Die zweite Zeile ist keine Ausleihe, gleich ob die andere zurückgegeben ist, noch läuft oder vor ihr steht.
// Zwei mit Rückgabe sind zwei: Das Buch kam am selben Tag zurück und ging noch einmal hinaus.
func TestLeseHistorieOhneDoppelteZeilen(t *testing.T) {
	laufende := []Ausleihe{{ID: "900", ExemplarID: "E2", LeserID: "L1", AusgeliehenAm: time.Date(2024, 9, 1, 0, 0, 0, 0, time.UTC)}}
	frueher, err := leseHistorie(strings.NewReader("Buchungsnummer,Exemplar,Leser,Verleih,Rueckgabedatum,Verleihdatum\n"+
		"1,E1,L1,801,,\"05/01/24 00:00:00\"\n"+ // Nr. 2 ist dieselbe
		"2,E1,L1,802,\"06/01/24 00:00:00\",\"05/01/24 00:00:00\"\n"+
		"3,E2,L1,803,,\"09/01/24 00:00:00\"\n"+ // die laufende unter anderer Nummer
		"4,E1,L2,804,,\"05/01/24 00:00:00\"\n"+ // anderer Leser
		"5,E1,L1,805,,\"05/02/24 00:00:00\"\n"+ // anderer Tag
		"6,E3,L1,806,,\"05/01/24 00:00:00\"\n"+ // anderes Buch
		"7,E3,L1,807,,\"05/01/24 00:00:00\"\n"+ // Nr. 6 noch einmal
		"8,E4,L1,808,\"05/01/24 00:00:00\",\"05/01/24 00:00:00\"\n"+
		"9,E4,L1,809,\"06/01/24 00:00:00\",\"05/01/24 00:00:00\"\n"+
		"10,E5,L1,810,\"04/01/24 00:00:00\",\"05/01/24 00:00:00\"\n"+ // Rückgabe vor der Ausgabe zählt nicht
		"11,E5,L1,811,\"06/01/24 00:00:00\",\"05/01/24 00:00:00\"\n"), laufende)
	if err != nil {
		t.Fatalf("leseHistorie: %v", err)
	}
	var kennungen []string
	for _, a := range frueher {
		kennungen = append(kennungen, a.ID)
	}
	if diff := cmp.Diff([]string{"2", "4", "5", "6", "8", "9", "11"}, kennungen); diff != "" {
		t.Errorf("frühere Ausleihen (-erwartet +ist):\n%s", diff)
	}
}

// Die Historie beginnt spät. Was davor war, steht nur am Exemplar: Tag und Rückgabe der letzten Ausleihe. Sie
// kommt ohne Person mit, wenn keine andere desselben Buchs so jung ist.
func TestLetzteAusleihenStehenAmExemplar(t *testing.T) {
	tag := func(jahr, monat, t int) time.Time { return time.Date(jahr, time.Month(monat), t, 0, 0, 0, 0, time.UTC) }
	exemplare, err := leseExemplare(strings.NewReader("Buchungsnummer,Titel,LetztVerlVon,LetztVerlBis\n" +
		"E1,1,\"03/01/15 00:00:00\",\"04/01/15 00:00:00\"\n" +
		"E2,1,\"03/01/15 00:00:00\",\"02/01/15 00:00:00\"\n" + // Rückgabe vor der Ausgabe
		"E3,1,\"03/01/15 00:00:00\",\n" + // ohne Rückgabe
		"E4,1,,\"04/01/15 00:00:00\"\n" + // nie ausgeliehen
		"E5,1,\"03/01/15 00:00:00\",\"04/01/15 00:00:00\"\n" + // dieselbe steht in der Historie
		"E6,1,\"03/01/15 00:00:00\",\"04/01/15 00:00:00\"\n" + // läuft gerade
		"E7,1,\"03/01/15 00:00:00\",\"04/01/15 00:00:00\"\n" + // die Historie nennt nur eine ältere
		"E8,1,\"03/01/15 00:00:00\",\"04/01/15 00:00:00\"\n")) // die Historie nennt eine jüngere, danach eine ältere
	if err != nil {
		t.Fatalf("leseExemplare: %v", err)
	}
	got := letzteAusleihen(&Altbestand{Exemplare: exemplare,
		Ausleihen: []Ausleihe{{ID: "900", ExemplarID: "E6", LeserID: "L1", AusgeliehenAm: tag(2024, 9, 1)}},
		Frueher: []Ausleihe{{ID: "1", ExemplarID: "E5", LeserID: "L1", AusgeliehenAm: tag(2015, 3, 1).Add(9 * time.Hour)},
			{ID: "2", ExemplarID: "E7", LeserID: "L1", AusgeliehenAm: tag(2015, 2, 28).Add(9 * time.Hour)},
			{ID: "3", ExemplarID: "E8", LeserID: "L1", AusgeliehenAm: tag(2016, 1, 1)},
			{ID: "4", ExemplarID: "E8", LeserID: "L1", AusgeliehenAm: tag(2010, 1, 1)}}})
	letzte := func(exemplar string, bis time.Time) Ausleihe {
		return Ausleihe{ID: exemplar, ExemplarID: exemplar, AusgeliehenAm: tag(2015, 3, 1), RueckgabeAm: bis, Zurueckgegeben: true, Frueher: true}
	}
	want := []Ausleihe{letzte("E1", tag(2015, 4, 1)), letzte("E2", tag(2015, 3, 1)), letzte("E3", tag(2015, 3, 1)), letzte("E7", tag(2015, 4, 1))}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("letzteAusleihen (-erwartet +ist):\n%s", diff)
	}
}

// Ein Exemplar, das nur als Bedarf erfasst ist, kommt nicht mit, und seine letzte Ausleihe auch nicht: Sie
// fände ihr Buch nicht und machte den Lauf unvollständig.
func TestLetzteAusleiheEinesBedarfsFehlt(t *testing.T) {
	ab, err := leseAltbestandMit(schreibeExport(t, map[string]string{
		dateiTitel: "Buchungsnummer,Haupttitel\n1,\"Ein Buch\"\n",
		dateiExemplar: "Buchungsnummer,Titel,Status,LetztVerlVon,LetztVerlBis\n" +
			"E1,1," + statusBedarfErfasst + ",\"03/01/15 00:00:00\",\"04/01/15 00:00:00\"\n" +
			"E2,1,1,\"03/01/15 00:00:00\",\"04/01/15 00:00:00\"\n",
	}), entscheidungen{})
	if err != nil {
		t.Fatalf("leseAltbestandMit: %v", err)
	}
	if ab.NurBedarf != 1 || len(ab.Frueher) != 1 || ab.Frueher[0].ExemplarID != "E2" {
		t.Errorf("leseAltbestandMit: %d nur als Bedarf, frühere Ausleihen %+v, erwartet 1 und die von E2", ab.NurBedarf, ab.Frueher)
	}
}
