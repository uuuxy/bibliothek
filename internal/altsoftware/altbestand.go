package altsoftware

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Altbestand ist ein vollständig gelesener Altsoftware-Export.
//
// Die Nachschlagetabellen sind hier bereits aufgelöst gehalten (Schlüssel → Name), damit
// der Schreibpfad keine Altsoftware-Interna mehr kennen muss.
type Altbestand struct {
	Titel       []Titel
	Exemplare   []Exemplar
	Leser       []Leser
	Ausleihen   []Ausleihe
	Verlage     map[string]string // Verlag.Buchungsnummer → Name
	Medienarten map[string]string // Medienart.Buchungsnummer → Bezeichnung
	Signaturen  map[string]string // Titel.Buchungsnummer → Signatur (aus den Exemplaren)
	// SignaturAbweichend nennt die Titel, deren Exemplare untereinander verschiedene
	// Signaturen tragen. Sie werden übernommen (häufigster Wert gewinnt), stehen aber
	// hier, damit der Bericht sie nennen kann.
	SignaturAbweichend []string
	// Standortvermerke bildet Titel.Buchungsnummer → Vermerke am Titel ab (standort.go).
	// Sie gelten für jedes Exemplar des Titels ohne eigenen Sonderstandort.
	Standortvermerke map[string][]string

	// Ausweisnummern bildet Leser.Buchungsnummer → Barcode des Schülerausweises ab,
	// Fremdbarcodes Exemplar.Buchungsnummer → Barcode am Buch. Beide stammen aus
	// Altsoftware-Tabellen für FREMDE Nummern (siehe fremdnummern.go) und sind leer, wenn die
	// Schule keine herstellerbedruckten Ausweise oder Ersatzetiketten benutzt.
	Ausweisnummern map[string]string
	Fremdbarcodes  map[string]string
	// AusweisMehrfach nennt Leser mit mehr als einer hinterlegten Karte.
	AusweisMehrfach []string

	// Schlagworte der Titel (schlagworte.go, docs/OFFEN.md 4.20).
	Schlagworte SchlagwortQuelle
	// Interessenkreise der Titel, geschrieben als Schlagworte (schlagworte.go); die
	// Verweis-Zähler bleiben hier leer.
	Interessenkreise SchlagwortQuelle
}

// Dateien sind die mdb-export-Ausgaben, die LeseAltbestand erwartet.
//
//	mdb-export altsoftware_sav.mdb Titel              > titel.csv
//	mdb-export altsoftware_sav.mdb Exemplar           > exemplar.csv
//	mdb-export altsoftware_sav.mdb Verlag             > verlag.csv
//	mdb-export altsoftware_sav.mdb Medienart          > medienart.csv
//	mdb-export altsoftware_sav.mdb Personen           > personen.csv
//	mdb-export altsoftware_sav.mdb Personen_Zuordnung > personen_zuordnung.csv
//	mdb-export altsoftware_sav.mdb Leser              > leser.csv
//	mdb-export altsoftware_sav.mdb Leser_UG           > leser_ug.csv
//	mdb-export altsoftware_sav.mdb Verleih            > verleih.csv
//	mdb-export altsoftware_sav.mdb Schlagworte            > schlagworte.csv
//	mdb-export altsoftware_sav.mdb Schlag_zuord           > schlag_zuord.csv
//	mdb-export altsoftware_sav.mdb Verweise_Schlagworte   > verweise_schlagworte.csv
//	mdb-export altsoftware_sav.mdb Verweis_Zu_Schlagworte > verweis_zu_schlagworte.csv
//	mdb-export altsoftware_sav.mdb Interessenskreis       > interessenskreis.csv
//	mdb-export altsoftware_sav.mdb IntZuMed               > intzumed.csv
const (
	DateiTitel             = "titel.csv"
	DateiExemplar          = "exemplar.csv"
	DateiVerlag            = "verlag.csv"
	DateiMedienart         = "medienart.csv"
	DateiPersonen          = "personen.csv"
	DateiPersonenZuordnung = "personen_zuordnung.csv"
	DateiLeser             = "leser.csv"
	DateiLeserUG           = "leser_ug.csv"
	DateiVerleih           = "verleih.csv"
	// Die Schlagworte sind Pflicht wie die übrigen (seit dem 30.09.2026, docs/OFFEN.md 4.20):
	// Fehlte eine Datei, kämen die Titel still ohne ihre Schlagworte an. Altsoftware führt alle vier
	// Tabellen schon im Stand von 2010, die beiden Verweis-Tabellen dort leer.
	DateiSchlagworte          = "schlagworte.csv"
	DateiSchlagZuord          = "schlag_zuord.csv"
	DateiVerweiseSchlagworte  = "verweise_schlagworte.csv"
	DateiVerweisZuSchlagworte = "verweis_zu_schlagworte.csv"
	// Die Interessenkreise ebenso (seit dem 30.09.2026, docs/OFFEN.md 4.20); die Sicherung von
	// 2010 führt beide Tabellen.
	DateiInteressenkreise = "interessenskreis.csv"
	DateiIntZuMed         = "intzumed.csv"
	// Die beiden Fremdnummern-Tabellen sind OPTIONAL: In einer Installation ohne
	// herstellerbedruckte Ausweise sind sie leer, und mdb-export erzeugt die Dateien
	// dann gar nicht erst. Fehlen sie, läuft der Import mit den Altsoftware-eigenen Nummern.
	DateiFremdLeserNummer = "fremdlesernummer.csv"
	DateiFremdBarcode     = "fremdbarcode.csv"
)

// LeseAltbestand liest alle Tabellen aus einem Verzeichnis mit mdb-export-CSVs.
//
// Alle Dateien sind Pflicht. Eine fehlende Nachschlagetabelle würde nicht auffallen,
// sondern still „11" statt „Klett" in den Katalog schreiben — der Lauf soll dann
// abbrechen, nicht mit halbem Ergebnis weitermachen.
func LeseAltbestand(verzeichnis string) (*Altbestand, error) {
	return LeseAltbestandMit(verzeichnis, Standortregel{})
}

// LeseAltbestandMit liest wie LeseAltbestand und nimmt aus, was nach der Regel kein
// Standort ist.
func LeseAltbestandMit(verzeichnis string, regel Standortregel) (*Altbestand, error) {
	ab := &Altbestand{}
	var err error

	if ab.Titel, err = mitDatei(verzeichnis, DateiTitel, LeseTitel); err != nil {
		return nil, err
	}
	if ab.Exemplare, err = mitDatei(verzeichnis, DateiExemplar, LeseExemplare); err != nil {
		return nil, err
	}
	regel.wendeStandortregelAn(ab.Exemplare)
	if ab.Verlage, err = mitDatei(verzeichnis, DateiVerlag, VerlagNamen); err != nil {
		return nil, err
	}
	if ab.Medienarten, err = mitDatei(verzeichnis, DateiMedienart, MedienartNamen); err != nil {
		return nil, err
	}
	if err = leseAutoren(verzeichnis, ab, regel); err != nil {
		return nil, err
	}
	if err = leseSchlagworte(verzeichnis, ab); err != nil {
		return nil, err
	}
	if err = leseLeserUndAusleihen(verzeichnis, ab); err != nil {
		return nil, err
	}

	if err = leseFremdnummern(verzeichnis, ab); err != nil {
		return nil, err
	}

	ab.Signaturen, ab.SignaturAbweichend = SignaturJeTitel(ab.Exemplare)
	return ab, nil
}

// leseFremdnummern liest die beiden optionalen Tabellen mit herstellereigenen Barcodes.
//
// Eine fehlende Datei ist hier ausdrücklich kein Fehler — anders als bei den
// Nachschlagetabellen, deren Fehlen still „11" statt „Klett" in den Katalog schriebe.
// Ist eine Datei aber DA und unlesbar, bricht der Lauf ab: Dann stimmt etwas mit dem
// Export nicht, und stillschweigend auf die Altsoftware-Nummern zurückzufallen hieße, die
// Etiketten zu ignorieren, die tatsächlich an Karte und Buch kleben.
func leseFremdnummern(verzeichnis string, ab *Altbestand) error {
	ab.Ausweisnummern = map[string]string{}
	ab.Fremdbarcodes = map[string]string{}

	if vorhanden(verzeichnis, DateiFremdLeserNummer) {
		erg, err := mitDatei(verzeichnis, DateiFremdLeserNummer, leseAusweisPaare)
		if err != nil {
			return err
		}
		ab.Ausweisnummern, ab.AusweisMehrfach = erg.nummern, erg.mehrfach
	}
	if vorhanden(verzeichnis, DateiFremdBarcode) {
		barcodes, err := mitDatei(verzeichnis, DateiFremdBarcode, LeseFremdbarcodes)
		if err != nil {
			return err
		}
		ab.Fremdbarcodes = barcodes
	}
	return nil
}

// ausweispaare bündelt die zwei Rückgabewerte von LeseAusweisnummern, damit mitDatei
// (das genau einen Wert liefert) sie durchreichen kann.
type ausweispaare struct {
	nummern  map[string]string
	mehrfach []string
}

func leseAusweisPaare(r io.Reader) (ausweispaare, error) {
	nummern, mehrfach, err := LeseAusweisnummern(r)
	return ausweispaare{nummern: nummern, mehrfach: mehrfach}, err
}

func vorhanden(verzeichnis, name string) bool {
	_, err := os.Stat(filepath.Join(verzeichnis, name))
	return err == nil
}

func leseAutoren(verzeichnis string, ab *Altbestand, regel Standortregel) error {
	personen, err := mitDatei(verzeichnis, DateiPersonen, LesePersonen)
	if err != nil {
		return err
	}
	z, err := mitDatei(verzeichnis, DateiPersonenZuordnung,
		func(r io.Reader) (Zuordnungen, error) { return LeseZuordnungen(personen, r, regel) })
	if err != nil {
		return err
	}
	for i := range ab.Titel {
		ab.Titel[i].Autor = ohneVermerke(ab.Titel[i].Autor, z.VermerkNamen)
	}
	ab.Titel = MitAutoren(ab.Titel, z.Autoren)
	ab.Standortvermerke = z.Standortvermerke
	return nil
}

func leseSchlagworte(verzeichnis string, ab *Altbestand) error {
	woerter, err := mitDatei(verzeichnis, DateiSchlagworte, LeseSchlagworte)
	if err != nil {
		return err
	}
	if ab.Schlagworte, err = mitDatei(verzeichnis, DateiSchlagZuord,
		func(r io.Reader) (SchlagwortQuelle, error) { return SchlagworteJeTitel(woerter, r) }); err != nil {
		return err
	}
	if ab.Schlagworte.VerweisWoerter, err = mitDatei(verzeichnis, DateiVerweiseSchlagworte, zaehleZeilen); err != nil {
		return err
	}
	if ab.Schlagworte.VerweisZuordnungen, err = mitDatei(verzeichnis, DateiVerweisZuSchlagworte, zaehleZeilen); err != nil {
		return err
	}
	kreise, err := mitDatei(verzeichnis, DateiInteressenkreise, LeseInteressenkreise)
	if err != nil {
		return err
	}
	ab.Interessenkreise, err = mitDatei(verzeichnis, DateiIntZuMed,
		func(r io.Reader) (SchlagwortQuelle, error) { return InteressenkreiseJeTitel(kreise, r) })
	return err
}

func leseLeserUndAusleihen(verzeichnis string, ab *Altbestand) error {
	gruppen, err := mitDatei(verzeichnis, DateiLeserUG, LeseLesergruppen)
	if err != nil {
		return err
	}
	if ab.Leser, err = mitDatei(verzeichnis, DateiLeser,
		func(r io.Reader) ([]Leser, error) { return LeseLeser(r, gruppen) }); err != nil {
		return err
	}
	ab.Ausleihen, err = mitDatei(verzeichnis, DateiVerleih, LeseAusleihen)
	return err
}

// mitDatei öffnet eine Exportdatei, reicht sie an den Leser weiter und schließt sie.
func mitDatei[T any](verzeichnis, name string, lies func(io.Reader) (T, error)) (T, error) {
	var leer T
	pfad := filepath.Join(verzeichnis, name)
	f, err := os.Open(pfad) // #nosec G304 - Pfad kommt aus dem Aufruf des Werkzeugs
	if err != nil {
		return leer, fmt.Errorf("%s: %w", name, err)
	}
	defer func() { _ = f.Close() }() //nolint:errcheck

	wert, err := lies(f)
	if err != nil {
		return leer, fmt.Errorf("%s: %w", pfad, err)
	}
	return wert, nil
}

// ExemplareJeTitel gruppiert die Exemplare nach ihrem Titel.
//
// Der Schreibpfad braucht diese Sicht, weil der TITEL die atomare Einheit ist: Er trägt
// Exemplar-Zeilen, und ein Titel mit 5 Stück, dem nur drei Exemplare folgen, wäre ein
// stiller Bestandsfehler.
func ExemplareJeTitel(exemplare []Exemplar) map[string][]Exemplar {
	jeTitel := make(map[string][]Exemplar)
	for _, e := range exemplare {
		jeTitel[e.TitelID] = append(jeTitel[e.TitelID], e)
	}
	return jeTitel
}
