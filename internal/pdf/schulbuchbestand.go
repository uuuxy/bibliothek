package pdf

import (
	"bytes"
	"fmt"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/pdfzeichen"
)

// SchulbuchFach ist ein Fach des Schulbuch-Bestands mit der Zahl seiner Exemplare.
type SchulbuchFach struct {
	Titel     string
	Exemplare int
	Zeilen    []Schulbuch
}

// Schulbuchbestand ist die Eingabe des Blatts. Gliederung, Überschriften und Zahlen kommen von der Tür;
// sie sind dieselben wie auf dem Bildschirm.
type Schulbuchbestand struct {
	// Tag ist der Tag, an dem gezählt wurde.
	Tag         time.Time
	AnzahlTitel int
	Exemplare   int
	Verliehen   int
	Verfuegbar  int
	// Uebrige zählt die Exemplare im Bestand, die weder verliehen noch verfügbar sind.
	Uebrige        int
	Faecher        []SchulbuchFach
	Aussonderungen AbgangsAbschnitt
}

// ErzeugeSchulbuchbestand setzt den Nachweis, den der Leitfaden Lernmittelfreiheit zum 15.3. und 15.9.
// verlangt (11.3, 11.5): den Bestand der Schulbücher je Fach und darunter die Aussonderungen des
// Halbjahres in den Spalten des Abgangsbuchs. Titelbilder trägt das Blatt nicht, es wird abgeheftet.
func ErzeugeSchulbuchbestand(b Schulbuchbestand, schule SchuleInfo) ([]byte, error) {
	l := schulbuchbestandListe(b)
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	p.AddPage()
	zeichneBlattKopf(p, tr, schule, l.Titel, l.Nebenzeile)
	zeichneKennzahlen(p, tr, l.Kennzahlen)
	zeichneListe(p, tr, l)
	if b.Uebrige > 0 {
		zeichneHinweis(p, tr, hinweisUebrige(b.Uebrige))
	}
	p.Ln(6)
	if abgangsbuchAbschnitt(p, tr, b.Aussonderungen) == 0 {
		zeichneAbschnittKopf(p, tr, b.Aussonderungen.Titel, tabellenZeile)
		zeichneLeerSatz(p, tr, "In dieser Zeit wurde kein Schulbuch ausgesondert.")
	}
	zeichneBlattFuss(p, tr, 1, fussMitTag(l.Titel))

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, fmt.Errorf("schulbuchbestand-pdf: %w", err)
	}
	return buf.Bytes(), nil
}

// hinweisUebrige erklärt, warum „Verliehen“ und „Verfügbar“ zusammen nicht die Zahl der Exemplare ergeben.
func hinweisUebrige(n int) string {
	if n == 1 {
		return "1 weiteres Exemplar ist gesperrt, reserviert oder liegt im Abholfach."
	}
	return betrag.Ganzzahl(n) + " weitere Exemplare sind gesperrt, reserviert oder liegen im Abholfach."
}

func schulbuchbestandListe(b Schulbuchbestand) Liste {
	l := Liste{
		Titel:      "Schulbuch-Bestand",
		Nebenzeile: "Bestand am " + b.Tag.Format(datumsformat),
		Kennzahlen: []Kennzahl{
			{Beschriftung: "Titel", Wert: betrag.Ganzzahl(b.AnzahlTitel)},
			{Beschriftung: "Exemplare", Wert: betrag.Ganzzahl(b.Exemplare)},
			{Beschriftung: "Verliehen", Wert: betrag.Ganzzahl(b.Verliehen)},
			{Beschriftung: "Verfügbar", Wert: betrag.Ganzzahl(b.Verfuegbar)},
		},
		Spalten: []ListenSpalte{{Kopf: "Titel"}, {Kopf: "ISBN", Art: ListenEinzeilig}, {Kopf: "Jahrgang", Art: ListenEinzeilig},
			{Kopf: "Exemplare", Art: ListenZahl}, {Kopf: "Verliehen", Art: ListenZahl}, {Kopf: "Verfügbar", Art: ListenZahl}},
	}
	for _, fach := range b.Faecher {
		l.Zeilen = append(l.Zeilen, ListenZeile{Gruppe: fach.Titel + " · " + exemplarText(fach.Exemplare)})
		for _, t := range fach.Zeilen {
			titel := t.Titel
			if len(t.Auflagen) > 1 {
				titel += "\n" + auflagenAufschluesselung(t.Auflagen)
			}
			l.Zeilen = append(l.Zeilen, ListenZeile{Zellen: []string{titel, t.ISBN, jahrgangText(t),
				betrag.Ganzzahl(t.Gesamt), betrag.Ganzzahl(t.Verliehen), betrag.Ganzzahl(t.Verfuegbar)}})
		}
	}
	return l
}
