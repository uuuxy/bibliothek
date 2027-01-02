package pdf

import (
	"strings"
	"testing"
	"time"
)

func probeSchulbuchnachweis() Schulbuchbestand {
	tag := time.Date(2027, time.March, 15, 9, 0, 0, 0, time.UTC)
	return Schulbuchbestand{
		Tag: tag, AnzahlTitel: 3, Exemplare: 1234, Verliehen: 1100, Verfuegbar: 120, Uebrige: 1014,
		Faecher: []SchulbuchFach{
			{Titel: "Deutsch", Exemplare: 1, Zeilen: []Schulbuch{
				{Titel: "Lesebuch", ISBN: "9783060000011", JahrgangVon: 5, JahrgangBis: 5, Gesamt: 1, Verliehen: 0, Verfuegbar: 1}}},
			{Titel: "Mathematik", Exemplare: 1233, Zeilen: []Schulbuch{
				{Titel: "Atlas der Zahlen", ISBN: "9783060000028", JahrgangVon: 7, JahrgangBis: 10, Gesamt: 1203, Verliehen: 1090, Verfuegbar: 104,
					Auflagen: []SchulbuchAuflage{{Auflage: "6. Aufl.", Erscheinungsjahr: 2024, Gesamt: 1200}, {Auflage: "5. Aufl.", Erscheinungsjahr: 2018, Gesamt: 3}}},
				{Titel: "Formelsammlung", Gesamt: 30, Verliehen: 10, Verfuegbar: 15}}},
		},
		Aussonderungen: AbgangsAbschnitt{Titel: "Aussonderungen seit dem 16.09.2026", Exemplare: 2, Zeilen: []AbgangsZeile{
			{Datum: tag.AddDate(0, 0, -3), Titel: "Erdkunde alt", Signatur: "Erd 5", GrundText: "Alter Bestand", Anzahl: 2, Barcodes: "B-1, B-2"}}},
	}
}

// Das Blatt druckt die Zahlen seiner Eingabe und zählt nicht nach: Die Summen der Kacheln weichen hier
// mit Absicht von den Zeilen ab.
func TestSchulbuchbestand_DrucktBestandJeFachUndAussonderungen(t *testing.T) {
	roh, err := ErzeugeSchulbuchbestand(probeSchulbuchnachweis(), SchuleInfo{Name: "Erika-Muster-Schule", Ort: "Musterstadt"})
	pruefeBlatt(t, buchText(t, roh, err), []string{
		"Erika-Muster-Schule", "Schulbuch-Bestand", "Bestand am 15.03.2027",
		"Titel 3", "Exemplare 1.234", "Verliehen 1.100", "Verfügbar 120",
		"Titel ISBN Jahrgang Exemplare Verliehen Verfügbar",
		"Deutsch · 1 Exemplar Lesebuch 9783060000011 5 1 0 1",
		"Mathematik · 1.233 Exemplare Atlas der Zahlen",
		"Bestand aus 2 Auflagen: 1.200 Exemplare der 6. Aufl.", "3 Exemplare der 5. Aufl. · 2018",
		"9783060000028 7–10 1.203 1.090 104",
		"Formelsammlung 30 10 15",
		"1.014 weitere Exemplare sind gesperrt, reserviert oder liegen im Abholfach.",
		"Aussonderungen seit dem 16.09.2026 Abgang Titel Signatur Grund Anzahl Barcodes",
		"12.03.2027 Erdkunde alt Erd 5 Alter Bestand 2 B-1, B-2",
		"Summe Aussonderungen seit dem 16.09.2026 2 Exemplare",
	}, []string{"kein Schulbuch ausgesondert", "Keine Einträge"})
}

// Ging nichts ab, steht das da: Ein fehlender Abschnitt ließe offen, ob jemand nachgesehen hat.
func TestSchulbuchbestand_OhneAussonderungSagtEs(t *testing.T) {
	b := probeSchulbuchnachweis()
	b.Aussonderungen = AbgangsAbschnitt{Titel: "Aussonderungen seit dem 16.09.2026"}
	b.Uebrige = 0
	roh, err := ErzeugeSchulbuchbestand(b, SchuleInfo{})
	pruefeBlatt(t, buchText(t, roh, err),
		[]string{"Aussonderungen seit dem 16.09.2026 In dieser Zeit wurde kein Schulbuch ausgesondert."},
		[]string{"Summe Aussonderungen", "Barcodes", "gesperrt"})
	if satz := hinweisUebrige(1); satz != "1 weiteres Exemplar ist gesperrt, reserviert oder liegt im Abholfach." {
		t.Errorf("der Satz zu einem Exemplar lautet %q", satz)
	}
}

// Ein Fach beginnt nie am Fuß einer Seite ohne ein Buch darunter, und jede Seite mit Büchern trägt die
// Spaltenköpfe.
func TestSchulbuchbestand_SeitenMitKoepfenUndOhneVerwaisteFaecher(t *testing.T) {
	const isbn = "9783060000011"
	b := probeSchulbuchnachweis()
	b.Faecher = nil
	for range 60 {
		b.Faecher = append(b.Faecher, SchulbuchFach{Titel: "Fachname", Exemplare: 3, Zeilen: []Schulbuch{
			{Titel: "Buch", ISBN: isbn, Gesamt: 1}, {Titel: "Buch", ISBN: isbn, Gesamt: 1}, {Titel: "Buch", ISBN: isbn, Gesamt: 1}}})
	}
	roh, err := ErzeugeSchulbuchbestand(b, SchuleInfo{})
	if err != nil {
		t.Fatalf("Blatt drucken: %v", err)
	}
	seiten := leseBlatt(t, roh)
	if len(seiten) < 4 {
		t.Fatalf("%d Seiten für 60 Fächer, erwartet mindestens 4", len(seiten))
	}
	buecher := 0
	for nr, seite := range seiten {
		koepfe, imFach := false, 0
		for _, g := range seite.texte {
			switch {
			case g.text == "Jahrgang":
				koepfe = true
			case strings.HasPrefix(g.text, "Fachname"):
				imFach = 0
			case g.text == isbn:
				imFach++
				buecher++
				if !koepfe {
					t.Errorf("Seite %d trägt ein Buch vor den Spaltenköpfen", nr+1)
				}
			}
		}
		if imFach == 0 {
			t.Errorf("Seite %d endet mit einem Fach ohne Buch", nr+1)
		}
	}
	if buecher != 180 {
		t.Errorf("%d Bücher gedruckt, erwartet 180", buecher)
	}
}
