// Package altsoftware liest einen Altbestand aus der bisherigen Bibliothekssoftware und bildet ihn auf die Begriffe
// dieser Anwendung ab.
//
// Gelesen werden die Tabellen aus dem Paket, als CSV in der Form, die altsoftware-paket schreibt
// (altsoftwareexcel.Tabelle.SchreibeCSV).
//
// Die Spalten heißen anders, als man raten würde:
//
//	Titel.Buchungsnummer      Schlüssel des Titels
//	Titel.Haupttitel          der Titel
//	Titel.Verfasserangabe     der Autor (Urheber ist fast durchgängig leer)
//	Titel.Erscheinungsjahr    Text, nicht Zahl
//	Titel.Verlag              ein Schlüssel auf die Tabelle Verlag, kein Freitext
//	Exemplar.Buchungsnummer   Schlüssel des Exemplars
//	Exemplar.Titel            Schlüssel des Titels
//	Exemplar.Zugangsdatum     Tag des Zugangs
//
// Die Signatur steht überhaupt nicht am Titel, sondern zweiteilig am Exemplar
// (Sig1 = Regaladresse, Sig2 = Kürzel des Titels darin).
package altsoftware

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/repository"
)

// Titel ist ein Katalogeintrag aus der Tabelle `Titel` der bisherigen Bibliothekssoftware.
type Titel struct {
	ID               string // Buchungsnummer — Schlüssel für die Exemplar-Zuordnung
	Haupttitel       string
	Untertitel       string
	Autor            string
	ISBN             string
	VerlagID         string // Schlüssel auf Verlag.Buchungsnummer, kein Freitext
	MedienartID      string // Schlüssel auf Medienart.Buchungsnummer, kein Freitext
	Erscheinungsjahr int
	// Auflage ist die Auflagenbezeichnung, Freitext mit 50 Zeichen („2. Aufl.", „Sonderausg.").
	// Ohne sie sind zwei Ausgaben desselben Buchs im Katalog nicht zu unterscheiden.
	Auflage string
	// Hinweis ist der Rückgabehinweis der bisherigen Bibliothekssoftware am Titel; er gilt für jedes Exemplar (verteileTitelhinweise).
	Hinweis string
	// Angaben sind die übrigen Angaben zum Titel, für die das Programm kein Feld hat (titelangaben.go),
	// Nummern die Schlüssel auf Reihe und Sprache, nach Spalte.
	Angaben, Nummern map[string]string
}

// Exemplar ist ein physisches Stück aus der Tabelle `Exemplar` der bisherigen Bibliothekssoftware.
//
// Zwei Nummern, wie beim Leser — und wieder mit verschiedenen Aufgaben:
//
//   - ID = `Buchungsnummer` ist der interne Schlüssel. Darauf zeigt `Verleih.Exemplar`.
//   - Exemplarnummer ist die Nummer, die auf dem Etikett am Buch steht. Sie ist der
//     Kandidat für `buecher_exemplare.barcode_id` (siehe barcodeInhalt).
type Exemplar struct {
	ID             string // Buchungsnummer — Ziel des Fremdschlüssels in Verleih
	Exemplarnummer string // die Nummer, die im Klartext auf dem Etikett steht
	// Bibliotheksnummer geht in den EAN-13 des Etiketts ein (siehe EtikettBarcode).
	Bibliotheksnummer string
	TitelID           string // Fremdschlüssel auf Titel.Buchungsnummer
	Barcode           string // Druckzeichenkette der bisherigen Bibliothekssoftware, nicht der Scanwert (siehe barcodeInhalt)
	Signatur          string // Sig1 + Sig2, zusammengesetzt
	Zugangsdatum      string // Rohform, wie exportiert (MM/DD/YY HH:MM:SS)
	Preis             betrag.Cent
	// Eigentumsvermerk ist die Angabe der bisherigen Bibliothekssoftware, wem das Exemplar gehört (Freitext mit
	// Wertehilfe, 50 Zeichen). Was davon übernommen wird, entscheidet vermerkZuordnung.
	Eigentumsvermerk string
	// Sonderstandort: Das Exemplar steht nicht an seinem Platz nach der Signatur (Freitext
	// mit Wertehilfe, 255 Zeichen). Er kommt wörtlich als Standort mit (standort.go).
	Sonderstandort string
	// Status ist die Nummer der bisherigen Bibliothekssoftware (Tabelle Stati): verfügbar, bestellt, nicht auffindbar … Was
	// daraus wird, entscheidet zustandAus.
	Status string
	// Erwerbungsart ist die Nummer der bisherigen Bibliothekssoftware dafür, wie das Exemplar in den Bestand kam. Die Nummern
	// vergibt jede Schule selbst; welche eine Spende ist, nennt der Aufrufer (eigentumVon).
	Erwerbungsart string
	// Hinweise sind die Texte der bisherigen Bibliothekssoftware am Exemplar (hinweis.go).
	Hinweise []string
	// LieferantNr zeigt auf die Tabelle Lieferant, BestellungNr auf BestellungenMetaData; Lieferant ist
	// der Name dazu.
	LieferantNr, Lieferant, BestellungNr string
	// LetztVon und LetztBis sind Ausgabe und Rückgabe der letzten abgeschlossenen Ausleihe, leer ohne.
	LetztVon, LetztBis time.Time
}

// leseTabelle liest die CSV einer Tabelle in Zeilen-Abbildungen (Spaltenname → Wert).
//
// Bewusst der Standard-CSV-Leser: Felder mit Komma oder Zeilenumbruch stehen in
// Anführungszeichen, und genau daran scheitert jedes selbstgebaute Aufteilen an ",".
// Bei den Annotationen im Altbestand kommt beides vor.
func leseTabelle(r io.Reader) ([]map[string]string, error) {
	leser := csv.NewReader(r)
	leser.FieldsPerRecord = -1 // ein fehlendes Randfeld gilt als leer
	leser.LazyQuotes = true

	kopf, err := leser.Read()
	if err != nil {
		return nil, fmt.Errorf("kopfzeile unlesbar: %w", err)
	}

	var zeilen []map[string]string
	for {
		satz, err := leser.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("zeile unlesbar: %w", err)
		}
		zeile := make(map[string]string, len(kopf))
		for i, name := range kopf {
			if i < len(satz) {
				zeile[name] = satz[i]
			}
		}
		zeilen = append(zeilen, zeile)
	}
	return zeilen, nil
}

// isbnAus liefert die ISBN eines Titels. Die bisherige Bibliothekssoftware führt die zehnstellige daneben in einem eigenen
// Feld, und bei manchem Titel steht sie nur dort.
func isbnAus(z map[string]string) string {
	if isbn := strings.TrimSpace(z["ISBN"]); isbn != "" {
		return isbn
	}
	return strings.TrimSpace(z["ISBN10"])
}

// leseTitel liest die Tabelle `Titel`.
func leseTitel(r io.Reader) ([]Titel, error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, err
	}

	titel := make([]Titel, 0, len(zeilen))
	for _, z := range zeilen {
		id := strings.TrimSpace(z["Buchungsnummer"])
		if id == "" {
			continue // ohne Schlüssel lässt sich kein Exemplar zuordnen
		}
		titel = append(titel, Titel{
			ID:               id,
			Haupttitel:       freitext(z["Haupttitel"]),
			Untertitel:       freitext(z["Untertitel"]),
			Autor:            autorAus(z),
			ISBN:             isbnAus(z),
			VerlagID:         strings.TrimSpace(z["Verlag"]),
			MedienartID:      strings.TrimSpace(z["Medienart"]),
			Erscheinungsjahr: jahrAus(z["Erscheinungsjahr"]),
			Auflage:          strings.TrimSpace(z["Auflage"]),
			Hinweis:          strings.Join(strings.Fields(z["Rueckgabehinweis"]), " "),
			Angaben:          titelangabenAus(z),
			Nummern:          map[string]string{"Reihe": strings.TrimSpace(z["Reihe"]), "Sprache": strings.TrimSpace(z["Sprache"])},
		})
	}
	return titel, nil
}

// autorAus wählt das Autorenfeld.
//
// Die bisherige Bibliothekssoftware führt drei Kandidaten. Im Altbestand ist `Urheber` fast durchgängig leer,
// `Verfasserangabe` trägt den Namen in Lesefassung („Reinhard Neebe"), und
// `Haupteintrag` wiederholt bei Sachbüchern schlicht den Titel — der taugt deshalb
// nicht als Rückfall, sonst stünde der Buchtitel im Autorenfeld.
//
// Bestandsvermerke fliegen raus (siehe ohneBestandsmarken): Bei manchem Titel steht in
// diesem Freitextfeld „Buchbestand Bibliothek" oder „LMF" statt oder neben einem Namen.
func autorAus(z map[string]string) string {
	if v := ohneBestandsmarken(freitext(z["Verfasserangabe"])); v != "" {
		return v
	}
	return ohneBestandsmarken(freitext(z["Urheber"]))
}

// ohneNichtsortierzeichen nimmt die Nichtsortierzeichen der bisherigen Bibliothekssoftware aus einem Wert. Die bisherige Bibliothekssoftware schließt
// damit ein, was beim Ordnen übersprungen wird („¬Die¬ schwarze Katze"); zum Titel und zum
// Namen gehören sie nicht. In der Datenbank zeigte und druckte das Programm sie, und die Suche
// nach „Die schwarze Katze" träfe den Titel nicht.
func ohneNichtsortierzeichen(wert string) string {
	return strings.ReplaceAll(wert, "¬", "")
}

// freitext liest einen Titel oder Namen: ohne Nichtsortierzeichen, ohne Leerraum am Rand.
// Erst die Zeichen, dann der Rand, sonst bliebe das Leerzeichen neben einem Zeichen stehen.
func freitext(wert string) string {
	return strings.TrimSpace(ohneNichtsortierzeichen(wert))
}

// jahrAus wandelt das als Text geführte Erscheinungsjahr in eine Zahl.
//
// Im Altbestand steht dort auch „[1997]", „ca. 2003" oder Leerstring. Ein hartes
// strconv.Atoi würde solche Zeilen verwerfen; hier werden die ersten vier
// zusammenhängenden Ziffern genommen und der Rest verworfen. 0 heißt „unbekannt".
func jahrAus(roh string) int {
	ziffern := strings.Builder{}
	for _, r := range roh {
		if r >= '0' && r <= '9' {
			ziffern.WriteRune(r)
			if ziffern.Len() == 4 {
				break
			}
			continue
		}
		if ziffern.Len() > 0 {
			break // angefangene Zahl endet — kein Zusammenkleben über Trenner hinweg
		}
	}
	if ziffern.Len() != 4 {
		return 0
	}
	jahr, err := strconv.Atoi(ziffern.String())
	if err != nil {
		return 0
	}
	return jahr
}

// leseExemplare liest die Tabelle `Exemplar`.
func leseExemplare(r io.Reader) ([]Exemplar, error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, err
	}

	exemplare := make([]Exemplar, 0, len(zeilen))
	for _, z := range zeilen {
		id := strings.TrimSpace(z["Buchungsnummer"])
		titelID := strings.TrimSpace(z["Titel"])
		if id == "" {
			continue // ohne Schlüssel lässt sich kein Exemplar zuordnen
		}
		letztVon, _ := datumAus(z["LetztVerlVon"])
		letztBis, _ := datumAus(z["LetztVerlBis"])
		// Ein Exemplar ohne Titel bleibt stehen: ergaenzeFehlendeTitel legt ihm einen an.
		exemplare = append(exemplare, Exemplar{
			ID:                id,
			Exemplarnummer:    strings.TrimSpace(z["Exemplarnummer"]),
			Bibliotheksnummer: strings.TrimSpace(z["Bibliotheksnummer"]),
			TitelID:           titelID,
			Barcode:           strings.TrimSpace(z["Barcode"]),
			Signatur:          SignaturAus(z["Sig1"], z["Sig2"]),
			Zugangsdatum:      strings.TrimSpace(z["Zugangsdatum"]),
			Preis:             preisAus(z["Preis"]),
			Eigentumsvermerk:  strings.TrimSpace(z["Eigentumsvermerk"]),
			Sonderstandort:    strings.TrimSpace(z["Sonderstandort"]),
			Status:            strings.TrimSpace(z["Status"]),
			Erwerbungsart:     strings.TrimSpace(z["Erwerbungsart"]),
			Hinweise:          hinweiseAus(z),
			LieferantNr:       strings.TrimSpace(z["Lieferant"]),
			BestellungNr:      strings.TrimSpace(z["BestellungenMetaDataId"]),
			LetztVon:          letztVon,
			LetztBis:          letztBis,
		})
	}
	return exemplare, nil
}

// SignaturAus setzt die Aufschrift des Buchrückens aus den beiden Feldern aus der bisherigen Bibliothekssoftware
// zusammen: Sig1 ist die Regaladresse („LMF Deu 7"), Sig2 das Kürzel des Titels darin
// („Bie"). Auf dem Etikett steht beides untereinander, geschrieben „LMF Deu 7 / Bie".
//
// Die Trennung mit " / " ist kein Schmuck: Der Bereich einer Inventur liest die Signatur als
// Präfix mit Grenze am Leerzeichen (repository.signaturPraefixBedingung). Ein Regal
// „LMF Deu 7" trifft damit „LMF Deu 7 / Bie" — ohne die Leerzeichen um den Schrägstrich
// hieße die Adresse „LMF Deu 7/Bie" und das Regal fände sein eigenes Buch nicht.
//
// Der im Altbestand vorkommende Platzhalter „0" bedeutet „keine Angabe" und wird
// verworfen; er stünde sonst als Signatur am Buch.
func SignaturAus(sig1, sig2 string) string {
	a := bereinigeSignaturteil(sig1)
	b := bereinigeSignaturteil(sig2)
	switch {
	case a != "" && b != "":
		return a + repository.SignaturTrenner + b
	case a != "":
		return a
	default:
		return b
	}
}

func bereinigeSignaturteil(s string) string {
	s = strings.TrimSpace(s)
	if s == "0" {
		return ""
	}
	return s
}

// preisAus liest den Preis; unlesbare oder leere Angaben ergeben 0. Die bisherige Bibliothekssoftware exportiert mit
// Punkt als Dezimaltrenner, ein Komma liest LeseEuro ebenso. In einem Bestelldokument steht auch die
// deutsche Form mit Tausenderpunkt („1.025,50“).
func preisAus(roh string) betrag.Cent {
	if strings.Contains(roh, ",") {
		roh = strings.ReplaceAll(roh, ".", "")
	}
	preis, err := betrag.LeseEuro(roh)
	if err != nil {
		return 0
	}
	return preis
}

// leseVerlage liest die Nachschlagetabelle `Verlag` als Schlüssel → Name.
//
// Titel.Verlag ist eine Zahl, kein Freitext — ohne diese Auflösung stünde im Katalog
// „11" statt „Klett".
func leseVerlage(r io.Reader) (map[string]string, error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, err
	}
	namen := make(map[string]string, len(zeilen))
	for _, z := range zeilen {
		id := strings.TrimSpace(z["Buchungsnummer"])
		if id == "" {
			continue
		}
		namen[id] = strings.TrimSpace(z["Verlag"])
	}
	return namen, nil
}

// signaturJeTitel verdichtet die Exemplar-Signaturen auf eine je Titel.
//
// Nötig, weil die bisherige Bibliothekssoftware die Signatur am Exemplar führt, diese Anwendung sie aber am Titel
// (buecher_titel.signatur) und nur, wo eines anders steht, am Exemplar. Im Altbestand tragen rund
// 1 % der Titel uneinheitliche Exemplar-Signaturen.
//
// Für diese Fälle gewinnt am Titel der häufigste Wert; die Exemplare mit einem anderen tragen ihren
// als eigenen (eigeneSignatur). Nicht „der erste gewinnt", weil das von der Zeilenreihenfolge des
// Exports abhinge. Der Titel wird in `abweichend` zurückgegeben, damit der Bericht ihn nennt.
func signaturJeTitel(exemplare []Exemplar) (signaturen map[string]string, abweichend []string) {
	haeufigkeit := map[string]map[string]int{}
	for _, e := range exemplare {
		if e.Signatur == "" {
			continue
		}
		if haeufigkeit[e.TitelID] == nil {
			haeufigkeit[e.TitelID] = map[string]int{}
		}
		haeufigkeit[e.TitelID][e.Signatur]++
	}

	signaturen = make(map[string]string, len(haeufigkeit))
	for titelID, zaehler := range haeufigkeit {
		if len(zaehler) > 1 {
			abweichend = append(abweichend, titelID)
		}
		beste, besteZahl := "", -1
		for sig, n := range zaehler {
			// Bei Gleichstand entscheidet der alphabetisch kleinere Wert — irgendeine
			// feste Regel muss es geben, sonst ist das Ergebnis lauf-abhängig.
			if n > besteZahl || (n == besteZahl && sig < beste) {
				beste, besteZahl = sig, n
			}
		}
		signaturen[titelID] = beste
	}
	return signaturen, abweichend
}

// eigeneSignatur ist die Signatur eines Exemplars, wenn sein Titel eine andere bekam (signaturJeTitel),
// sonst leer: Dann trägt es die des Titels und folgt ihr.
func eigeneSignatur(e Exemplar, desTitels string) string {
	if e.Signatur == desTitels {
		return ""
	}
	return e.Signatur
}
