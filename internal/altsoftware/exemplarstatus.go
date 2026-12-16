package altsoftware

// Der Exemplarstatus der bisherigen Bibliothekssoftware (Exemplar.Status, benannt in der Tabelle Stati; Handbuch, „Status
// (Wertehilfe)“). Die Nummern sind fest, nicht je Installation vergeben.
const (
	statusVerfuegbar      = "1"
	statusVerliehen       = "2"
	statusBestellt        = "3"
	statusNichtErschienen = "7"
	statusBedarfErfasst   = "10"
)

// gesperrteStati sind die Stati eines Buchs, das da ist und nicht verliehen wird. Das Programm
// führt es als gesperrt, die Notiz nennt den Grund.
var gesperrteStati = map[string]string{
	"4": "Präsenzbestand",
	"5": "Reparatur",
	"6": "in Bearbeitung",
	"8": "nicht auffindbar",
	"9": "bedingter Präsenzbestand",
}

// exemplarzustand ist der Zustand, in dem ein Exemplar ankommt. Der Nullwert ist das verfügbare
// Buch im Regal.
type exemplarzustand struct {
	Gesperrt bool
	Bestellt bool   // im Zulauf: bestellt und noch nicht eingetroffen
	Notiz    string // steht an der Buchakte; leer bei einem verfügbaren Buch
	// Unbekannt heißt: die bisherige Bibliothekssoftware nennt einen Status, den die Liste nicht führt. Das Exemplar kommt
	// gesperrt an, damit niemand ein Buch verspricht, von dem die bisherige Bibliothekssoftware selbst nichts sagt.
	Unbekannt bool
}

// zustandAus übersetzt den Status. Eine offene Ausleihe geht vor: Das Buch liegt beim Leser, was
// immer der Status sagt. „Verliehen“ ohne Ausleihe und ein fehlender Status (eine Ausgabe ohne
// die Spalte) sind ein Buch im Regal.
func zustandAus(status string, verliehen bool) exemplarzustand {
	if verliehen {
		return exemplarzustand{}
	}
	switch status {
	case "", statusVerfuegbar, statusVerliehen:
		return exemplarzustand{}
	case statusBestellt, statusNichtErschienen:
		return exemplarzustand{Bestellt: true, Notiz: "In der bisherigen Bibliothekssoftware bestellt"}
	}
	if name, ok := gesperrteStati[status]; ok {
		return exemplarzustand{Gesperrt: true, Notiz: "In der bisherigen Bibliothekssoftware: " + name}
	}
	return exemplarzustand{Gesperrt: true, Unbekannt: true, Notiz: "In der bisherigen Bibliothekssoftware: Status " + status}
}

// verlieheneExemplare nennt die Exemplare mit offener Ausleihe.
func verlieheneExemplare(ausleihen []Ausleihe) map[string]bool {
	verliehen := make(map[string]bool, len(ausleihen))
	for _, a := range ausleihen {
		if a.istOffen() {
			verliehen[a.ExemplarID] = true
		}
	}
	return verliehen
}

// trenneBedarf nimmt die Exemplare heraus, die die bisherige Bibliothekssoftware nur als Bedarf führt: auf einer
// Bestellliste notiert und nie bestellt, also kein Buch. Als Exemplar übernommen, stünden sie
// als Bestand im Katalog. Ein verliehenes bleibt in jedem Fall.
func trenneBedarf(exemplare []Exemplar, verliehen map[string]bool) (behalten []Exemplar, bedarf int) {
	behalten = make([]Exemplar, 0, len(exemplare))
	for _, e := range exemplare {
		if e.Status == statusBedarfErfasst && !verliehen[e.ID] {
			bedarf++
			continue
		}
		behalten = append(behalten, e)
	}
	return behalten, bedarf
}

// Zustandsbilanz zählt, in welchem Zustand die Exemplare ankämen, für den Trockenlauf.
type Zustandsbilanz struct {
	Bestellt, Gesperrt, Unbekannt, NurBedarf int
}

// ZaehleZustaende zählt die Zustände nach dem Status der bisherigen Bibliothekssoftware.
func ZaehleZustaende(ab *Altbestand) Zustandsbilanz {
	b := Zustandsbilanz{NurBedarf: ab.NurBedarf}
	for _, e := range ab.Exemplare {
		z := zustandAus(e.Status, ab.Verliehen[e.ID])
		switch {
		case z.Bestellt:
			b.Bestellt++
		case z.Gesperrt:
			b.Gesperrt++
		}
		if z.Unbekannt {
			b.Unbekannt++
		}
	}
	return b
}
