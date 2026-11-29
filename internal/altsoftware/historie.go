package altsoftware

import (
	"io"
	"slices"
	"strings"
	"time"
)

// Die früheren Ausleihen stehen in Altsoftwares Tabelle ExemplarHistorie: je Ausleihe Exemplar, Leser,
// Verleih- und Rückgabedatum. Was noch verliehen ist, steht auch dort und kommt aus der Tabelle Verleih
// (verleih.go); die Historie ergänzt nur, was es dort nicht mehr gibt.

// leseHistorie liest die Tabelle ExemplarHistorie. laufende sind die Ausleihen der Tabelle Verleih.
//
// Eine Verlängerung legt in Altsoftware eine neue Zeile an und lässt die alte ohne Rückgabedatum stehen.
// Sie endet mit der nächsten Ausleihe desselben Buchs.
func leseHistorie(r io.Reader, laufende []Ausleihe) ([]Ausleihe, error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, err
	}
	if err := spaltenDa(zeilen, "Buchungsnummer", "Exemplar", "Leser", "Verleih", "Verleihdatum", "Rueckgabedatum"); err != nil {
		return nil, err
	}
	inVerleih := make(map[string]bool, len(laufende))
	ausgaben := map[string][]time.Time{}
	for _, a := range laufende {
		inVerleih[a.ID] = true
		ausgaben[a.ExemplarID] = append(ausgaben[a.ExemplarID], a.AusgeliehenAm)
	}

	var frueher []Ausleihe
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
		ausgaben[exemplar] = append(ausgaben[exemplar], am)
		frueher = append(frueher, a)
	}
	beendeVerlaengerte(frueher, ausgaben)
	return frueher, nil
}

// beendeVerlaengerte setzt die Rückgabe der Ausleihen, die ohne sie stehen blieben: auf die nächste
// Ausgabe desselben Buchs, sonst auf den Tag der eigenen.
func beendeVerlaengerte(frueher []Ausleihe, ausgaben map[string][]time.Time) {
	for _, liste := range ausgaben {
		slices.SortFunc(liste, func(a, b time.Time) int { return a.Compare(b) })
	}
	offen := map[string][]int{}
	for i, a := range frueher {
		if a.RueckgabeAm.IsZero() || a.RueckgabeAm.Before(a.AusgeliehenAm) {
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

// FruehereOhneLeser zählt die früheren Ausleihen, deren Leser es in Altsoftware nicht mehr gibt. Sie kommen
// ohne Person an, wie nach der Tilgung der Lesehistorie.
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
