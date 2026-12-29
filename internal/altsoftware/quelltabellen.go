package altsoftware

import (
	"slices"
	"strings"
)

// Quelltabelle ist eine Tabelle aus der bisherigen Bibliothekssoftware, die mit ins Paket kommt.
type Quelltabelle struct {
	Name string
	// Freiwillig heißt: Ohne die Tabelle läuft die Übernahme mit dem, was die bisherige Bibliothekssoftware sonst führt.
	Freiwillig bool
	// Leser ist die Spalte, die auf Leser.Buchungsnummer zeigt. Die Zeile einer übernommenen Person
	// kommt in deren Altdaten, jede andere ohne diese Spalte zu den übrigen (altdaten.go).
	Leser string
	// Ohne sind Spalten, die nicht in die Altdaten kommen, weil sie eine Person nennen oder nennen
	// können: Wer was ausgeliehen hat, steht an der Ausleihe und wird dort nach den Löschfristen getilgt,
	// und ein Hinweis steht am Exemplar im Feld „Hinweis beim Scannen“, wo er sich leeren lässt.
	Ohne []string
	// Freitext sind Spalten, die an der Person bleiben: Gibt es sie nicht mehr, nennte der Text sie weiter.
	Freitext []string
	// Verknuepft heißt: Die Tabelle steht nicht in den Altdaten; sie ordnet nur Nummern zu, die das
	// Programm an seinen eigenen Zeilen führt.
	Verknuepft bool
}

// Datei ist der Name der CSV, unter dem die Übernahme die Tabelle liest.
func (t Quelltabelle) Datei() string { return strings.ToLower(t.Name) + ".csv" }

// Quelltabellen nennt die Tabellen, die eine Ausgabe aus der bisherigen Bibliothekssoftware enthalten muss oder kann;
// altsoftware-paket legt genau sie ins Paket. Die Sichten (sichten) fehlen: Ihre Zeilen stehen in den
// Tabellen, aus denen die bisherige Bibliothekssoftware sie bildet.
func Quelltabellen() []Quelltabelle {
	return []Quelltabelle{
		{Name: "Titel"}, {Name: "Exemplar", Ohne: []string{"LetztLeser", "Rückgabehinweis", "AusleihText", "Bemerkung"}}, {Name: "Verlag"}, {Name: "Medienart"},
		{Name: "Personen"}, {Name: "Personen_Zuordnung"}, {Name: "Leser", Leser: "Buchungsnummer"}, {Name: "Leser_UG"},
		{Name: "Verleih", Ohne: []string{"Leser"}},
		{Name: "Schlagworte"}, {Name: "Schlag_zuord"}, {Name: "Verweise_Schlagworte"},
		{Name: "Verweis_Zu_Schlagworte"}, {Name: "Interessenskreis"}, {Name: "IntZuMed"},
		{Name: "FremdLeserNummer", Freiwillig: true, Verknuepft: true},
		{Name: "FremdBarcode", Freiwillig: true, Verknuepft: true},
		{Name: "Leser_OG", Freiwillig: true}, {Name: "Reihe", Freiwillig: true}, {Name: "Sprache", Freiwillig: true},
		{Name: "ExemplarHistorie", Freiwillig: true, Ohne: []string{"Leser", "LeserAnzeige"}},
		{Name: "Abgang", Freiwillig: true}, {Name: "Lieferant", Freiwillig: true},
		{Name: "BestellungenMetaData", Freiwillig: true},

		// Ab hier kommt jede Zeile in die Altdaten und sonst nirgendwohin.
		{Name: "LeserSchueler", Freiwillig: true, Leser: "Lesernummer"},
		// Der Etikettendruck führt Namen und Anschrift, wie sie beim letzten Druck waren.
		{Name: "LeserEtkDaten", Freiwillig: true, Leser: "Buchungsnummer",
			Freitext: []string{"Titel", "Vorname", "Nachname", "Adresse", "PLZ", "Ort", "Abs1", "Abs2"}},
		{Name: "Leser_Akt", Freiwillig: true, Leser: "Leser"},
		{Name: "Beleg", Freiwillig: true, Leser: "Leser"},
		{Name: "Verrechnung", Freiwillig: true, Leser: "Leser", Freitext: []string{"Text"}},
		{Name: "Mahnhistorie", Freiwillig: true, Leser: "Leser", Freitext: []string{"Text"}},
		{Name: "Beleg_Exemplare", Freiwillig: true, Ohne: []string{"Beleg"}},
		{Name: "Beleg_Verrechnung", Freiwillig: true}, {Name: "Beleg2Kasse", Freiwillig: true},
		{Name: "Beleg2Protokoll", Freiwillig: true}, {Name: "VerrechGruppe", Freiwillig: true},
		{Name: "VerrechDetail", Freiwillig: true}, {Name: "Leserfrequenz", Freiwillig: true},
		{Name: "Statistik", Freiwillig: true}, {Name: "Protokoll", Freiwillig: true},
		{Name: "Systematik_OG", Freiwillig: true}, {Name: "Systematik_UG", Freiwillig: true},
		{Name: "Systematik_Zuordnung", Freiwillig: true}, {Name: "Stati", Freiwillig: true},
		{Name: "sonderwerte", Freiwillig: true}, {Name: "Personen_Funktionen", Freiwillig: true},
		{Name: "Verweise_Personen", Freiwillig: true}, {Name: "Verweis_Zu_Personen", Freiwillig: true},
		{Name: "BarcodeServiceBestellung", Freiwillig: true}, {Name: "BarcodeServiceExemplar", Freiwillig: true},
		{Name: "BarcodeServiceLieferant", Freiwillig: true}, {Name: "interlitLeser", Freiwillig: true},
		{Name: "RegisteredWorkstation", Freiwillig: true}, {Name: "Titelliste", Freiwillig: true},
	}
}

// sichten nennt die Tabellen der Mappe, die die bisherige Bibliothekssoftware aus anderen bildet: Was in ihnen steht, kommt mit den
// Tabellen dahinter.
var sichten = []string{
	"AbfrLeserSuche", "AbgangTest", "Beleg1", "BelegDaten", "ErgaenzungsblaetterTitelExemplarAnzahl",
	"ExemplarAnzahlGesamt", "ExemplarAnzahlVerfuegbar", "GetExemplarNr", "GetExemplarnummer", "GetLeserNr",
	"HTLeserSuche1", "Interessenskreisliste", "Leserdaten", "Lesergebührengruppen", "LeserNummerBuev",
	"Leser_Akt_Mit_Lg", "NichtErsteSystematiken", "PersonenMitVerweisen", "SchlagworteMitVerweisen",
	"Schlagwortliste", "Systematikgruppen", "TitelPersonenZuordnung",
}

// OhnePlatz nennt die Tabellen einer Mappe, die weder ins Paket kommen noch eine Sicht sind. Eine
// zweite Ladung derselben Tabelle („Leser  2“) zählt zur ersten.
func OhnePlatz(tabellen []string) []string {
	var ohne []string
	for _, name := range tabellen {
		stamm, _, _ := strings.Cut(name, "  ")
		if slices.Contains(sichten, stamm) ||
			slices.ContainsFunc(Quelltabellen(), func(t Quelltabelle) bool { return t.Name == stamm }) {
			continue
		}
		ohne = append(ohne, name)
	}
	return ohne
}

// GeheimeSpalten verlassen die bisherige Bibliothekssoftware nicht: Kennwörter und Schlüssel. altsoftware-paket lässt sie schon
// beim Lesen der Mappe weg.
func GeheimeSpalten() []string {
	return []string{"Kennwort", "Passwort", "WorkstationKey", "DirekterwerbUsername", "DirekterwerbPassword",
		"Loginname", "Loginpass", "BVOEPasswort", "SignaturZertifikat", "AES256Schluessel", "AES256Pruefwert"}
}

// bedienspalten nennen, wer in der bisherigen Bibliothekssoftware gearbeitet hat. Das Programm tilgt die Bearbeiter seiner
// eigenen Vorgänge nach einer Frist; die aus der bisherigen Bibliothekssoftware sind älter.
var bedienspalten = []string{"Zugriff_von", "Benutzer", "WinBenutzer", "GesperrtVon"}
