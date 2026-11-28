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
	Titel     []Titel
	Exemplare []Exemplar
	// ExemplareOhneTitel verweisen auf keinen Titel der Tabelle Titel, leer oder ins Leere. Sie
	// lassen sich nicht übernehmen und stehen einzeln als FEHLER im Protokoll, damit der Bericht
	// keine vollständige Übernahme meldet, in der ein Buch aus dem Regal fehlt.
	ExemplareOhneTitel []Exemplar
	Leser              []Leser
	Ausleihen          []Ausleihe
	// LeereLeser zählt die Leser ohne Vor- und Nachnamen und ohne Ausleihe, die nicht mitkommen
	// (ohneLeereLeser).
	LeereLeser  int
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
	// Altsoftware-Tabellen für fremde Nummern (siehe fremdnummern.go); die Ausweise kommen an der
	// Schule aus dem Etikettendruck, Ersatzetiketten hat sie keine.
	Ausweisnummern map[string]string
	Fremdbarcodes  map[string]string
	// AusweisMehrfach nennt Leser mit mehr als einer hinterlegten Karte.
	AusweisMehrfach []string

	// Schlagworte der Titel (schlagworte.go).
	Schlagworte SchlagwortQuelle
	// Interessenkreise der Titel, geschrieben als Schlagworte (schlagworte.go); die
	// Verweis-Zähler bleiben hier leer.
	Interessenkreise SchlagwortQuelle
}

// Dateien sind die mdb-export-Ausgaben, die LeseAltbestandMit erwartet.
//
//	mdb-export altsoftware_sav.mdb Titel              > titel.csv
//	mdb-export altsoftware_sav.mdb Exemplar           > exemplar.csv
//	mdb-export altsoftware_sav.mdb Verlag             > verlag.csv
//	mdb-export altsoftware_sav.mdb Medienart          > medienart.csv
//	mdb-export altsoftware_sav.mdb Personen           > personen.csv
//	mdb-export altsoftware_sav.mdb Personen_Zuordnung > personen_zuordnung.csv
//	mdb-export altsoftware_sav.mdb Leser              > leser.csv
//	mdb-export altsoftware_sav.mdb Leser_UG           > leser_ug.csv
//	mdb-export altsoftware_sav.mdb Leser_OG           > leser_og.csv   (freiwillig)
//	mdb-export altsoftware_sav.mdb Verleih            > verleih.csv
//	mdb-export altsoftware_sav.mdb Schlagworte            > schlagworte.csv
//	mdb-export altsoftware_sav.mdb Schlag_zuord           > schlag_zuord.csv
//	mdb-export altsoftware_sav.mdb Verweise_Schlagworte   > verweise_schlagworte.csv
//	mdb-export altsoftware_sav.mdb Verweis_Zu_Schlagworte > verweis_zu_schlagworte.csv
//	mdb-export altsoftware_sav.mdb Interessenskreis       > interessenskreis.csv
//	mdb-export altsoftware_sav.mdb IntZuMed               > intzumed.csv
const (
	dateiTitel             = "titel.csv"
	dateiExemplar          = "exemplar.csv"
	dateiVerlag            = "verlag.csv"
	dateiMedienart         = "medienart.csv"
	dateiPersonen          = "personen.csv"
	dateiPersonenZuordnung = "personen_zuordnung.csv"
	dateiLeser             = "leser.csv"
	dateiLeserUG           = "leser_ug.csv"
	// Die Obergruppen sind freiwillig: Bis 2010 trug die Untergruppe die Art („Schüler“), und eine
	// Gruppe, die ohne sie keine Art hat, hält den Lauf an (OhneZuordnung) statt still zu fehlen.
	dateiLeserOG = "leser_og.csv"
	dateiVerleih = "verleih.csv"
	// Die Schlagworte sind Pflicht wie die übrigen: Fehlte eine Datei, kämen die Titel still ohne
	// ihre Schlagworte an. Altsoftware führt alle vier Tabellen schon im Stand von 2010, die beiden
	// Verweis-Tabellen dort leer.
	dateiSchlagworte          = "schlagworte.csv"
	dateiSchlagZuord          = "schlag_zuord.csv"
	dateiVerweiseSchlagworte  = "verweise_schlagworte.csv"
	dateiVerweisZuSchlagworte = "verweis_zu_schlagworte.csv"
	// Die Interessenkreise ebenso; die Sicherung von 2010 führt beide Tabellen.
	dateiInteressenkreise = "interessenskreis.csv"
	dateiIntZuMed         = "intzumed.csv"
	// Die beiden Tabellen der Fremdnummern sind freiwillig: Ohne Kartenliste und ohne
	// Ersatzetiketten fehlen sie.
	// Fehlen sie, läuft der Import mit den Altsoftware-eigenen Nummern.
	dateiFremdLeserNummer = "fremdlesernummer.csv"
	dateiFremdBarcode     = "fremdbarcode.csv"
)

// LeseAltbestandMit liest alle Tabellen aus einem Verzeichnis mit mdb-export-CSVs, nimmt aus, was
// nach der Regel kein Standort ist, und ordnet Lesergruppen nach zuordnung zu (darf nil sein).
//
// Alle Dateien sind Pflicht. Eine fehlende Nachschlagetabelle würde nicht auffallen,
// sondern still „11" statt „Klett" in den Katalog schreiben — der Lauf soll dann
// abbrechen, nicht mit halbem Ergebnis weitermachen.
func LeseAltbestandMit(verzeichnis string, regel Standortregel, zuordnung Gruppenzuordnung) (*Altbestand, error) {
	ab := &Altbestand{}
	var err error

	if ab.Titel, err = mitDatei(verzeichnis, dateiTitel, leseTitel); err != nil {
		return nil, err
	}
	if ab.Exemplare, err = mitDatei(verzeichnis, dateiExemplar, leseExemplare); err != nil {
		return nil, err
	}
	ab.Exemplare, ab.ExemplareOhneTitel = trenneOhneTitel(ab.Exemplare, ab.Titel)
	regel.wendeStandortregelAn(ab.Exemplare)
	if ab.Verlage, err = mitDatei(verzeichnis, dateiVerlag, leseVerlage); err != nil {
		return nil, err
	}
	if ab.Medienarten, err = mitDatei(verzeichnis, dateiMedienart, leseMedienarten); err != nil {
		return nil, err
	}
	if err = leseAutoren(verzeichnis, ab, regel); err != nil {
		return nil, err
	}
	if err = leseSchlagworteUndInteressenkreise(verzeichnis, ab); err != nil {
		return nil, err
	}
	if err = leseLeserUndAusleihen(verzeichnis, ab, zuordnung); err != nil {
		return nil, err
	}

	if err = leseFremdnummern(verzeichnis, ab); err != nil {
		return nil, err
	}

	ab.Signaturen, ab.SignaturAbweichend = signaturJeTitel(ab.Exemplare)
	return ab, nil
}

// leseFremdnummern liest die beiden optionalen Tabellen mit Kartennummern und Ersatzetiketten.
//
// Eine fehlende Datei ist hier ausdrücklich kein Fehler — anders als bei den
// Nachschlagetabellen, deren Fehlen still „11" statt „Klett" in den Katalog schriebe.
// Ist eine Datei aber DA und unlesbar, bricht der Lauf ab: Dann stimmt etwas mit dem
// Export nicht, und stillschweigend auf die Altsoftware-Nummern zurückzufallen hieße, die
// Etiketten zu ignorieren, die tatsächlich an Karte und Buch kleben.
func leseFremdnummern(verzeichnis string, ab *Altbestand) error {
	ab.Ausweisnummern = map[string]string{}
	ab.Fremdbarcodes = map[string]string{}

	if istVorhanden(verzeichnis, dateiFremdLeserNummer) {
		erg, err := mitDatei(verzeichnis, dateiFremdLeserNummer, leseAusweisPaare)
		if err != nil {
			return err
		}
		ab.Ausweisnummern, ab.AusweisMehrfach = erg.nummern, erg.mehrfach
	}
	if istVorhanden(verzeichnis, dateiFremdBarcode) {
		barcodes, err := mitDatei(verzeichnis, dateiFremdBarcode, leseFremdbarcodes)
		if err != nil {
			return err
		}
		ab.Fremdbarcodes = barcodes
	}
	return nil
}

// ausweispaare bündelt die zwei Rückgabewerte von leseAusweisnummern, damit mitDatei
// (das genau einen Wert liefert) sie durchreichen kann.
type ausweispaare struct {
	nummern  map[string]string
	mehrfach []string
}

func leseAusweisPaare(r io.Reader) (ausweispaare, error) {
	nummern, mehrfach, err := leseAusweisnummern(r)
	return ausweispaare{nummern: nummern, mehrfach: mehrfach}, err
}

func istVorhanden(verzeichnis, name string) bool {
	_, err := os.Stat(filepath.Join(verzeichnis, name))
	return err == nil
}

func leseAutoren(verzeichnis string, ab *Altbestand, regel Standortregel) error {
	personen, err := mitDatei(verzeichnis, dateiPersonen, lesePersonen)
	if err != nil {
		return err
	}
	z, err := mitDatei(verzeichnis, dateiPersonenZuordnung,
		func(r io.Reader) (personenZuordnungen, error) { return lesePersonenZuordnungen(personen, r, regel) })
	if err != nil {
		return err
	}
	for i := range ab.Titel {
		ab.Titel[i].Autor = ohneVermerke(ab.Titel[i].Autor, z.VermerkNamen)
	}
	ab.Titel = mitAutoren(ab.Titel, z.Autoren)
	ab.Standortvermerke = z.Standortvermerke
	return nil
}

func leseSchlagworteUndInteressenkreise(verzeichnis string, ab *Altbestand) error {
	woerter, err := mitDatei(verzeichnis, dateiSchlagworte, leseSchlagworte)
	if err != nil {
		return err
	}
	if ab.Schlagworte, err = mitDatei(verzeichnis, dateiSchlagZuord,
		func(r io.Reader) (SchlagwortQuelle, error) { return schlagworteJeTitel(woerter, r) }); err != nil {
		return err
	}
	if ab.Schlagworte.VerweisWoerter, err = mitDatei(verzeichnis, dateiVerweiseSchlagworte, zaehleZeilen); err != nil {
		return err
	}
	if ab.Schlagworte.VerweisZuordnungen, err = mitDatei(verzeichnis, dateiVerweisZuSchlagworte, zaehleZeilen); err != nil {
		return err
	}
	kreise, err := mitDatei(verzeichnis, dateiInteressenkreise, leseInteressenkreise)
	if err != nil {
		return err
	}
	ab.Interessenkreise, err = mitDatei(verzeichnis, dateiIntZuMed,
		func(r io.Reader) (SchlagwortQuelle, error) { return interessenkreiseJeTitel(kreise, r) })
	return err
}

func leseLeserUndAusleihen(verzeichnis string, ab *Altbestand, zuordnung Gruppenzuordnung) error {
	obergruppen := map[string]string{}
	if istVorhanden(verzeichnis, dateiLeserOG) {
		var err error
		if obergruppen, err = mitDatei(verzeichnis, dateiLeserOG, leseObergruppen); err != nil {
			return err
		}
	}
	gruppen, err := mitDatei(verzeichnis, dateiLeserUG, func(r io.Reader) (map[string]lesergruppe, error) {
		return leseLesergruppen(r, obergruppen, zuordnung)
	})
	if err != nil {
		return err
	}
	if ab.Leser, err = mitDatei(verzeichnis, dateiLeser,
		func(r io.Reader) ([]Leser, error) { return leseLeser(r, gruppen) }); err != nil {
		return err
	}
	if ab.Ausleihen, err = mitDatei(verzeichnis, dateiVerleih, leseAusleihen); err != nil {
		return err
	}
	ab.Leser, ab.LeereLeser = ohneLeereLeser(ab.Leser, ab.Ausleihen)
	return nil
}

// ohneLeereLeser nimmt die Leser ohne Vor- und Nachnamen heraus, die nichts ausgeliehen haben:
// Sie tragen nichts, was ankommen könnte, und hielten mit ihrer leeren Gruppe den Lauf an. Ein
// leerer Leser mit Ausleihe bleibt, damit seine Bücher nicht als verfügbar gelten.
func ohneLeereLeser(leser []Leser, ausleihen []Ausleihe) (behalten []Leser, leer int) {
	mitAusleihe := make(map[string]bool, len(ausleihen))
	for _, a := range ausleihen {
		mitAusleihe[a.LeserID] = true
	}
	behalten = make([]Leser, 0, len(leser))
	for _, l := range leser {
		if l.Vorname == "" && l.Nachname == "" && !mitAusleihe[l.ID] {
			leer++
			continue
		}
		behalten = append(behalten, l)
	}
	return behalten, leer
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

// exemplareJeTitel gruppiert die Exemplare nach ihrem Titel.
//
// Der Schreibpfad braucht diese Sicht, weil der Titel die atomare Einheit ist: Er trägt
// Exemplar-Zeilen, und ein Titel mit 5 Stück, dem nur drei Exemplare folgen, wäre ein
// stiller Bestandsfehler.
// trenneOhneTitel trennt die Exemplare ab, deren Titel nicht in titel steht. Vor allem anderen,
// damit für sie weder eine Nummer gezogen noch eine Signatur gezählt wird.
func trenneOhneTitel(exemplare []Exemplar, titel []Titel) (mitTitel, ohneTitel []Exemplar) {
	bekannt := make(map[string]bool, len(titel))
	for _, t := range titel {
		bekannt[t.ID] = true
	}
	for _, e := range exemplare {
		if bekannt[e.TitelID] {
			mitTitel = append(mitTitel, e)
		} else {
			ohneTitel = append(ohneTitel, e)
		}
	}
	return mitTitel, ohneTitel
}

func exemplareJeTitel(exemplare []Exemplar) map[string][]Exemplar {
	jeTitel := make(map[string][]Exemplar)
	for _, e := range exemplare {
		jeTitel[e.TitelID] = append(jeTitel[e.TitelID], e)
	}
	return jeTitel
}
