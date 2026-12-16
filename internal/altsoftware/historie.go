package altsoftware

import (
	"io"
	"slices"
	"strings"
	"time"
)

// Die früheren Ausleihen stehen in der Tabelle ExemplarHistorie der bisherigen Bibliothekssoftware: je Ausleihe Exemplar, Leser,
// Verleih- und Rückgabedatum. Was noch verliehen ist, steht auch dort und kommt aus der Tabelle Verleih
// (verleih.go); die Historie ergänzt nur, was es dort nicht mehr gibt.

// ausleihtag ist, woran eine zweite Zeile derselben Ausleihe zu erkennen ist.
type ausleihtag struct{ exemplar, leser, tag string }

func (a Ausleihe) ausleihtag() ausleihtag {
	return ausleihtag{a.ExemplarID, a.LeserID, a.AusgeliehenAm.Format(time.DateOnly)}
}

// leseHistorie liest die Tabelle ExemplarHistorie. laufende sind die Ausleihen der Tabelle Verleih.
//
// Die bisherige Bibliothekssoftware führt manche Ausleihe zweimal: Neben der Zeile mit der Rückgabe oder der laufenden steht eine ohne
// Rückgabedatum, mit demselben Buch, demselben Leser und demselben Tag. Sie ist keine eigene Ausleihe und
// kommt nur in die Altdaten. Ohne eine solche andere Zeile endet sie mit der nächsten Ausgabe des Buchs.
func leseHistorie(r io.Reader, laufende []Ausleihe) ([]Ausleihe, error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, err
	}
	if err := spaltenDa(zeilen, "Buchungsnummer", "Exemplar", "Leser", "Verleih", "Verleihdatum", "Rueckgabedatum"); err != nil {
		return nil, err
	}
	inVerleih, gefuehrt := make(map[string]bool, len(laufende)), make(map[ausleihtag]bool, len(zeilen))
	ausgaben := map[string][]time.Time{}
	for _, a := range laufende {
		inVerleih[a.ID], gefuehrt[a.ausleihtag()] = true, true
		ausgaben[a.ExemplarID] = append(ausgaben[a.ExemplarID], a.AusgeliehenAm)
	}

	alle := make([]Ausleihe, 0, len(zeilen))
	for _, z := range zeilen {
		am, datiert := datumAus(z["Verleihdatum"])
		exemplar := strings.TrimSpace(z["Exemplar"])
		if !datiert || exemplar == "" || inVerleih[strings.TrimSpace(z["Verleih"])] {
			continue
		}
		a := Ausleihe{
			ID: strings.TrimSpace(z["Buchungsnummer"]), ExemplarID: exemplar,
			LeserID: strings.TrimSpace(z["Leser"]), AusgeliehenAm: am, Zurueckgegeben: true, Frueher: true,
		}
		a.RueckgabeAm, _ = datumAus(z["Rueckgabedatum"])
		gefuehrt[a.ausleihtag()] = gefuehrt[a.ausleihtag()] || a.hatRueckgabe()
		alle = append(alle, a)
	}
	frueher := make([]Ausleihe, 0, len(alle))
	for _, a := range alle {
		if !a.hatRueckgabe() && gefuehrt[a.ausleihtag()] {
			continue
		}
		gefuehrt[a.ausleihtag()] = true
		ausgaben[a.ExemplarID] = append(ausgaben[a.ExemplarID], a.AusgeliehenAm)
		frueher = append(frueher, a)
	}
	beendeOffene(frueher, ausgaben)
	return frueher, nil
}

// hatRueckgabe sagt, ob die Zeile eine Rückgabe nennt, die nicht vor der Ausgabe liegt. Ein fehlendes Datum
// ist time.Time{} und liegt davor.
func (a Ausleihe) hatRueckgabe() bool {
	return !a.RueckgabeAm.Before(a.AusgeliehenAm)
}

// beendeOffene setzt die Rückgabe der Ausleihen, die ohne sie stehen blieben: auf die nächste Ausgabe
// desselben Buchs, sonst auf den Tag der eigenen.
func beendeOffene(frueher []Ausleihe, ausgaben map[string][]time.Time) {
	for _, liste := range ausgaben {
		slices.SortFunc(liste, func(a, b time.Time) int { return a.Compare(b) })
	}
	offen := map[string][]int{}
	for i, a := range frueher {
		if !a.hatRueckgabe() {
			offen[a.ExemplarID] = append(offen[a.ExemplarID], i)
		}
	}
	for exemplar, stellen := range offen {
		for _, i := range stellen {
			a := &frueher[i]
			a.RueckgabeAm = a.AusgeliehenAm
			naechste, _ := slices.BinarySearchFunc(ausgaben[exemplar], a.AusgeliehenAm, nachOderGleich)
			if naechste < len(ausgaben[exemplar]) {
				a.RueckgabeAm = ausgaben[exemplar][naechste]
			}
		}
	}
}

// nachOderGleich sucht die erste Ausgabe nach der genannten.
func nachOderGleich(ausgabe, genannt time.Time) int {
	if ausgabe.After(genannt) {
		return 1
	}
	return -1
}

// FruehereOhneLeser zählt die früheren Ausleihen, deren Leser es in der bisherigen Bibliothekssoftware nicht mehr gibt oder die nur am
// Exemplar stehen. Sie kommen ohne Person an, wie nach der Tilgung der Lesehistorie.
func FruehereOhneLeser(ab *Altbestand) int {
	bekannt := make(map[string]bool, len(ab.Leser))
	for _, l := range ab.Leser {
		bekannt[l.ID] = true
	}
	ohne := 0
	for _, a := range ab.Frueher {
		if !bekannt[a.LeserID] {
			ohne++
		}
	}
	return ohne
}

// letzteAusleihen sind die Ausleihen, die die bisherige Bibliothekssoftware nur noch am Exemplar führt: Die Historie beginnt spät, und
// ohne sie gälte ein früher verliehenes Buch als nie ausgeliehen. Wer es hatte, kommt nicht mit.
func letzteAusleihen(ab *Altbestand) []Ausleihe {
	juengste := make(map[string]string, len(ab.Exemplare))
	for _, a := range slices.Concat(ab.Ausleihen, ab.Frueher) {
		juengste[a.ExemplarID] = max(juengste[a.ExemplarID], a.AusgeliehenAm.Format(time.DateOnly))
	}
	var letzte []Ausleihe
	for _, e := range ab.Exemplare {
		if e.LetztVon.IsZero() || e.LetztVon.Format(time.DateOnly) <= juengste[e.ID] {
			continue
		}
		a := Ausleihe{ID: e.ID, ExemplarID: e.ID, AusgeliehenAm: e.LetztVon, RueckgabeAm: e.LetztBis, Zurueckgegeben: true, Frueher: true}
		if !a.hatRueckgabe() {
			a.RueckgabeAm = a.AusgeliehenAm
		}
		letzte = append(letzte, a)
	}
	return letzte
}
