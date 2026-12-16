package altsoftware

import (
	"fmt"
	"io"
	"io/fs"
)

// Altbestand ist ein vollständig gelesener Export aus der bisherigen Bibliothekssoftware.
//
// Die Nachschlagetabellen sind hier bereits aufgelöst gehalten (Schlüssel → Name), damit
// der Schreibpfad keine Interna aus der bisherigen Bibliothekssoftware mehr kennen muss.
type Altbestand struct {
	Titel     []Titel
	Exemplare []Exemplar
	// FehlendeTitel zählt die Titel, auf die Exemplare zeigen und die es in der Tabelle Titel nicht
	// gibt; sie stehen mit Platzhalter in Titel (ergaenzeFehlendeTitel).
	FehlendeTitel int
	// NurBedarf zählt die Exemplare, die die bisherige Bibliothekssoftware nur als Bedarf führt und die nicht mitkommen
	// (trenneBedarf).
	NurBedarf int
	// Verliehen nennt die Exemplare mit offener Ausleihe; sie gehen ihrem Status vor (zustandAus).
	Verliehen map[string]bool
	Leser     []Leser
	Ausleihen []Ausleihe
	// Frueher sind die zurückgegebenen Ausleihen aus der Historie der bisherigen Bibliothekssoftware und vom Exemplar (historie.go).
	Frueher []Ausleihe
	// Ausgesondert sind die Bücher, die nicht mehr im Bestand sind (ausgesondert.go), Bestellungen die
	// Bestellungen, aus denen Exemplare kamen (bestellungen.go).
	Ausgesondert []Ausgesondert
	Bestellungen []Bestellung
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
	// Tabellen aus der bisherigen Bibliothekssoftware für fremde Nummern (siehe fremdnummern.go); die Ausweise kommen an der
	// Schule aus dem Etikettendruck, Ersatzetiketten hat sie keine.
	Ausweisnummern map[string]string
	Fremdbarcodes  map[string]string
	// AusweisMehrfach nennt Leser mit mehr als einer hinterlegten Karte.
	AusweisMehrfach []string

	// Schlagworte der Titel (schlagworte.go).
	Schlagworte SchlagwortQuelle
	// Interessenkreise der Titel, geschrieben als Schlagworte (schlagworte.go).
	Interessenkreise SchlagwortQuelle

	// Fotos der Leser aus dem Paket (fotos.go); nil ohne Paket.
	Fotos fs.FS
	// Vermerke ordnet die Eigentumsvermerke zu, die nur diese Schule führt (eigentum.go).
	Vermerke Vermerkzuordnung
	// spenden nennt die Erwerbungsarten, die eine Spende sind (eigentum.go).
	spenden map[string]bool
	// quelle sind die Tabellen des Pakets; aus ihnen kommen die Altdaten (altdaten.go).
	quelle fs.FS
}

// entscheidungen sind, was beim Bauen des Pakets über den Stand entschieden ist.
type entscheidungen struct {
	Standorte standortregel
	Gruppen   Gruppenzuordnung
	Vermerke  Vermerkzuordnung
	Spenden   map[string]bool
}

// Die Dateien, die leseAltbestandMit erwartet (Quelltabelle.Datei).
const (
	dateiTitel             = "titel.csv"
	dateiExemplar          = "exemplar.csv"
	dateiVerlag            = "verlag.csv"
	dateiMedienart         = "medienart.csv"
	dateiPersonen          = "personen.csv"
	dateiPersonenZuordnung = "personen_zuordnung.csv"
	dateiLeser             = "leser.csv"
	dateiLeserUG           = "leser_ug.csv"
	// Die Obergruppen sind freiwillig: Früher trug die Untergruppe die Art („Schüler“), und eine
	// Gruppe, die ohne sie keine Art hat, hält den Lauf an (OhneZuordnung) statt still zu fehlen.
	dateiLeserOG = "leser_og.csv"
	dateiVerleih = "verleih.csv"
	// Die Schlagworte sind Pflicht wie die übrigen: Fehlte eine Datei, kämen die Titel still ohne
	// ihre Schlagworte an. Die Verweis-Tabellen gibt es auch leer.
	dateiSchlagworte          = "schlagworte.csv"
	dateiSchlagZuord          = "schlag_zuord.csv"
	dateiVerweiseSchlagworte  = "verweise_schlagworte.csv"
	dateiVerweisZuSchlagworte = "verweis_zu_schlagworte.csv"
	// Die Interessenkreise ebenso.
	dateiInteressenkreise = "interessenskreis.csv"
	dateiIntZuMed         = "intzumed.csv"
	// Die beiden Tabellen der Fremdnummern sind freiwillig: Ohne Kartenliste und ohne
	// Ersatzetiketten fehlen sie.
	// Fehlen sie, läuft der Import mit den eigenen Nummern der bisherigen
	// Bibliothekssoftware.
	dateiFremdLeserNummer = "fremdlesernummer.csv"
	dateiFremdBarcode     = "fremdbarcode.csv"
	// Reihe und Sprache stehen am Titel als Nummer; ohne die Tabellen bleiben sie weg.
	dateiReihe   = "reihe.csv"
	dateiSprache = "sprache.csv"
	// Was die bisherige Bibliothekssoftware über frühere Ausleihen, ausgesonderte Bücher und Bestellungen führt.
	dateiHistorie     = "exemplarhistorie.csv"
	dateiAbgang       = "abgang.csv"
	dateiBestellungen = "bestellungenmetadata.csv"
	dateiLieferant    = "lieferant.csv"
)

// leseAltbestandMit liest alle Tabellen aus den CSVs des Pakets, nimmt aus, was kein Standort ist,
// und ordnet Lesergruppen und Eigentumsvermerke zu, wie es entschieden ist. Das Paket wird nur im
// Speicher entpackt (Paket.Altbestand).
//
// Alle Dateien sind Pflicht. Eine fehlende Nachschlagetabelle würde nicht auffallen,
// sondern still „11" statt „Klett" in den Katalog schreiben — der Lauf soll dann
// abbrechen, nicht mit halbem Ergebnis weitermachen.
func leseAltbestandMit(dateien fs.FS, entschieden entscheidungen) (*Altbestand, error) {
	ab := &Altbestand{Vermerke: entschieden.Vermerke, spenden: entschieden.Spenden, quelle: dateien}
	var err error

	if ab.Titel, err = mitDatei(dateien, dateiTitel, leseTitel); err != nil {
		return nil, err
	}
	if err = ergaenzeNachschlagewerte(dateien, ab.Titel); err != nil {
		return nil, err
	}
	if ab.Exemplare, err = mitDatei(dateien, dateiExemplar, leseExemplare); err != nil {
		return nil, err
	}
	ab.Titel, ab.FehlendeTitel = ergaenzeFehlendeTitel(ab.Titel, ab.Exemplare)
	verteileTitelhinweise(ab.Titel, ab.Exemplare)
	entschieden.Standorte.wendeStandortregelAn(ab.Exemplare)
	if ab.Verlage, err = mitDatei(dateien, dateiVerlag, leseVerlage); err != nil {
		return nil, err
	}
	if ab.Medienarten, err = mitDatei(dateien, dateiMedienart, leseMedienarten); err != nil {
		return nil, err
	}
	if err = leseAutoren(dateien, ab, entschieden.Standorte); err != nil {
		return nil, err
	}
	if err = leseSchlagworteUndInteressenkreise(dateien, ab); err != nil {
		return nil, err
	}
	if err = leseLeserUndAusleihen(dateien, ab, entschieden.Gruppen); err != nil {
		return nil, err
	}

	if err = leseFremdnummern(dateien, ab); err != nil {
		return nil, err
	}
	if err = leseVergangenes(dateien, ab); err != nil {
		return nil, err
	}

	// Die Signatur kommt auch aus den Exemplaren, die nur als Bedarf erfasst sind: Ein Titel, der
	// noch kein anderes hat, verlöre sonst seine Regaladresse und wäre kein Lernmittel.
	ab.Signaturen, ab.SignaturAbweichend = signaturJeTitel(ab.Exemplare)
	ab.Verliehen = verlieheneExemplare(ab.Ausleihen)
	ab.Exemplare, ab.NurBedarf = trenneBedarf(ab.Exemplare, ab.Verliehen)
	ab.Frueher = append(ab.Frueher, letzteAusleihen(ab)...)
	return ab, nil
}

// leseFremdnummern liest die beiden optionalen Tabellen mit Kartennummern und Ersatzetiketten.
//
// Eine fehlende Datei ist hier ausdrücklich kein Fehler — anders als bei den
// Nachschlagetabellen, deren Fehlen still „11" statt „Klett" in den Katalog schriebe.
// Ist eine Datei aber DA und unlesbar, bricht der Lauf ab: Dann stimmt etwas mit dem
// Export nicht, und stillschweigend auf die Nummern aus der bisherigen Bibliothekssoftware zurückzufallen hieße, die
// Etiketten zu ignorieren, die tatsächlich an Karte und Buch kleben.
func leseFremdnummern(dateien fs.FS, ab *Altbestand) error {
	ab.Ausweisnummern = map[string]string{}
	ab.Fremdbarcodes = map[string]string{}

	if istVorhanden(dateien, dateiFremdLeserNummer) {
		erg, err := mitDatei(dateien, dateiFremdLeserNummer, leseAusweisPaare)
		if err != nil {
			return err
		}
		ab.Ausweisnummern, ab.AusweisMehrfach = erg.nummern, erg.mehrfach
	}
	if istVorhanden(dateien, dateiFremdBarcode) {
		barcodes, err := mitDatei(dateien, dateiFremdBarcode, leseFremdbarcodes)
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

func istVorhanden(dateien fs.FS, name string) bool {
	_, err := fs.Stat(dateien, name)
	return err == nil
}

func leseAutoren(dateien fs.FS, ab *Altbestand, regel standortregel) error {
	personen, err := mitDatei(dateien, dateiPersonen, lesePersonen)
	if err != nil {
		return err
	}
	z, err := mitDatei(dateien, dateiPersonenZuordnung,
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

func leseSchlagworteUndInteressenkreise(dateien fs.FS, ab *Altbestand) error {
	woerter, err := mitDatei(dateien, dateiSchlagworte, leseSchlagworte)
	if err != nil {
		return err
	}
	if ab.Schlagworte, err = mitDatei(dateien, dateiSchlagZuord,
		func(r io.Reader) (SchlagwortQuelle, error) { return schlagworteJeTitel(woerter, r) }); err != nil {
		return err
	}
	ab.Schlagworte.Verweise, err = mitDatei(dateien, dateiVerweiseSchlagworte, func(verweise io.Reader) ([]Verweis, error) {
		return mitDatei(dateien, dateiVerweisZuSchlagworte, func(zuordnungen io.Reader) ([]Verweis, error) {
			return leseVerweise(woerter, verweise, zuordnungen)
		})
	})
	if err != nil {
		return err
	}
	kreise, err := mitDatei(dateien, dateiInteressenkreise, leseInteressenkreise)
	if err != nil {
		return err
	}
	ab.Interessenkreise, err = mitDatei(dateien, dateiIntZuMed,
		func(r io.Reader) (SchlagwortQuelle, error) { return interessenkreiseJeTitel(kreise, r) })
	return err
}

func leseLeserUndAusleihen(dateien fs.FS, ab *Altbestand, zuordnung Gruppenzuordnung) error {
	obergruppen := map[string]string{}
	if istVorhanden(dateien, dateiLeserOG) {
		var err error
		if obergruppen, err = mitDatei(dateien, dateiLeserOG, leseObergruppen); err != nil {
			return err
		}
	}
	gruppen, err := mitDatei(dateien, dateiLeserUG, func(r io.Reader) (map[string]lesergruppe, error) {
		return leseLesergruppen(r, obergruppen, zuordnung)
	})
	if err != nil {
		return err
	}
	if ab.Leser, err = mitDatei(dateien, dateiLeser,
		func(r io.Reader) ([]Leser, error) { return leseLeser(r, gruppen) }); err != nil {
		return err
	}
	if ab.Ausleihen, err = mitDatei(dateien, dateiVerleih, leseAusleihen); err != nil {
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
func mitDatei[T any](dateien fs.FS, name string, lies func(io.Reader) (T, error)) (T, error) {
	var leer T
	f, err := dateien.Open(name)
	if err != nil {
		return leer, fmt.Errorf("%s: %w", name, err)
	}
	defer func() { _ = f.Close() }() //nolint:errcheck

	wert, err := lies(f)
	if err != nil {
		return leer, fmt.Errorf("%s: %w", name, err)
	}
	return wert, nil
}

// ergaenzeFehlendeTitel legt für jeden Titel, auf den ein Exemplar zeigt und den es in der Tabelle
// Titel nicht gibt, einen leeren an; er bekommt beim Schreiben einen Platzhalter. Das Buch steht im
// Regal, auch wenn die bisherige Bibliothekssoftware seinen Titel verloren hat.
func ergaenzeFehlendeTitel(titel []Titel, exemplare []Exemplar) (ergaenzt []Titel, fehlend int) {
	bekannt := make(map[string]bool, len(titel))
	for _, t := range titel {
		bekannt[t.ID] = true
	}
	for _, e := range exemplare {
		if !bekannt[e.TitelID] {
			bekannt[e.TitelID] = true
			titel = append(titel, Titel{ID: e.TitelID})
			fehlend++
		}
	}
	return titel, fehlend
}

// leseVergangenes liest, was nicht mehr im Bestand ist oder nicht mehr läuft. Die Tabellen sind
// freiwillig: Nicht jede Ausgabe aus der bisherigen Bibliothekssoftware führt sie.
func leseVergangenes(dateien fs.FS, ab *Altbestand) error {
	var err error
	if istVorhanden(dateien, dateiHistorie) {
		ab.Frueher, err = mitDatei(dateien, dateiHistorie, func(r io.Reader) ([]Ausleihe, error) {
			return leseHistorie(r, ab.Ausleihen)
		})
		if err != nil {
			return err
		}
	}
	if istVorhanden(dateien, dateiAbgang) {
		if ab.Ausgesondert, err = mitDatei(dateien, dateiAbgang, leseAusgesondert); err != nil {
			return err
		}
	}
	lieferanten := map[string]string{}
	if istVorhanden(dateien, dateiLieferant) {
		lieferanten, err = mitDatei(dateien, dateiLieferant, func(r io.Reader) (map[string]string, error) {
			return leseNamen(r, "Name")
		})
		if err != nil {
			return err
		}
	}
	for i, e := range ab.Exemplare {
		ab.Exemplare[i].Lieferant = lieferanten[e.LieferantNr]
	}
	if istVorhanden(dateien, dateiBestellungen) {
		ab.Bestellungen, err = mitDatei(dateien, dateiBestellungen, func(r io.Reader) ([]Bestellung, error) {
			return leseBestellungen(r, lieferanten)
		})
	}
	return err
}

// exemplareJeTitel gruppiert die Exemplare nach ihrem Titel.
//
// Der Schreibpfad braucht diese Sicht, weil der Titel die atomare Einheit ist: Er trägt
// Exemplar-Zeilen, und ein Titel mit 5 Stück, dem nur drei Exemplare folgen, wäre ein
// stiller Bestandsfehler.
func exemplareJeTitel(exemplare []Exemplar) map[string][]Exemplar {
	jeTitel := make(map[string][]Exemplar)
	for _, e := range exemplare {
		jeTitel[e.TitelID] = append(jeTitel[e.TitelID], e)
	}
	return jeTitel
}
