package lusd

import (
	"bibliothek/internal/pkg/csvutil"
	"bibliothek/internal/pkg/xlsxgrenze"
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

// Die Quelle des LUSD-Imports: CSV oder Excel. Was die Schule wirklich bekommt, ist
// nicht verlässlich bekannt — der LANIS-Klassenlisten-Export ist eine Semikolon-CSV
// (`Nachname;Vorname;Klasse;…`, UTF-8 mit BOM), LUSD-Berichte kommen als .xlsx mit
// Titelzeilen über der Kopfzeile. Deshalb: beide Formate, Kopfzeile wird gesucht,
// nicht vorausgesetzt.

// maxKopfzeilenSuche begrenzt, wie viele Zeilen vor der Kopfzeile stehen dürfen
// (Titel, Schuljahr, Leerzeilen). LUSD-Berichte brauchen 1–3.
const maxKopfzeilenSuche = 10

var (
	xlsxSignatur = []byte("PK\x03\x04")
	xlsSignatur  = []byte{0xD0, 0xCF, 0x11, 0xE0}
)

// tabellenZeile ist eine Zeile der Quelle. nr kennt sie in der ganzen Datei (siehe Zeile.Nr),
// fundstelle nennt sie für Meldungen: Das Sekretariat muss die Zeile in seiner Datei finden können.
type tabellenZeile struct {
	nr         int
	fundstelle Fundstelle
	zellen     []string
}

// Fundstelle nennt eine Zeile so, wie das Sekretariat sie in seiner Datei findet: die Zeile, wie
// Editor oder Excel sie zählen (CSV: Dateizeile samt übersprungener Leerzeilen), und in einer
// Mappe mit mehreren Blättern das Blatt.
type Fundstelle struct {
	Blatt string
	Zeile int
}

// text ist die Fundstelle im Fehlertext für das Log.
func (f Fundstelle) text() string {
	if f.Blatt == "" {
		return fmt.Sprintf("zeile %d", f.Zeile)
	}
	return fmt.Sprintf("blatt %q, zeile %d", f.Blatt, f.Zeile)
}

// ErrAltesExcel meldet eine Datei im alten Binärformat von Excel (.xls), das der Import nicht
// liest. Die Tür sagt, wie daraus eine lesbare Datei wird.
var ErrAltesExcel = errors.New("altes Excel-Binärformat (.xls)")

// Benannte Fehler beim Lesen der Datei. Die Tür erkennt sie am Wert und setzt den Satz; die Zeile
// eines Fehlers nennt ZeileFehler.
var (
	ErrDateiLeer         = errors.New("die Datei ist leer")
	ErrKeinBlatt         = errors.New("die Excel-Datei enthält kein Blatt mit Daten")
	ErrExcelUnlesbar     = errors.New("die Excel-Datei ist nicht lesbar")
	errZeileUnlesbar     = errors.New("die Zeile ist nicht lesbar")
	ErrPflichtfeldLeer   = errors.New("leeres Pflichtfeld (Vorname, Nachname oder Klasse)")
	ErrGeburtsdatumFehlt = errors.New("geburtsdatum fehlt oder ist unlesbar")
	// ErrNameMitErsatzzeichen meldet ein Fragezeichen oder U+FFFD im Namen: An dieser Stelle
	// stand ein Buchstabe, den ein Programm beim Speichern nicht kannte.
	ErrNameMitErsatzzeichen = errors.New("name enthält ein Ersatzzeichen statt eines Buchstabens")
)

// ZeileFehler nennt die Zeile der Datei, an der das Lesen scheiterte: Das Sekretariat muss sie in
// seiner Datei finden. Weitere sind die übrigen Zeilen mit demselben Fehler, damit ein Durchgang
// genügt. Art ist einer der benannten Fehler, Ursache der Fehler darunter oder nil.
// Einen Namen trägt er nicht, weil der Fehler auch ins Log des Servers geht.
type ZeileFehler struct {
	Fundstelle
	Weitere []Fundstelle
	Art     error
	Ursache error
}

func (e *ZeileFehler) Error() string {
	stelle := e.text()
	if n := len(e.Weitere); n > 0 {
		stelle = fmt.Sprintf("%s und %d weitere", stelle, n)
	}
	if e.Ursache != nil {
		return fmt.Sprintf("%s: %v: %v", stelle, e.Art, e.Ursache)
	}
	return fmt.Sprintf("%s: %v", stelle, e.Art)
}

// sammleZeile nimmt eine Zeile in den Fehler auf, die erste legt ihn an. Zeilen mit einem anderen
// Fehler als dem der ersten bleiben draußen, damit eine Meldung eine Sache nennt.
func sammleZeile(fehler *ZeileFehler, f Fundstelle, art error) *ZeileFehler {
	if fehler == nil {
		return &ZeileFehler{Fundstelle: f, Art: art}
	}
	if errors.Is(art, fehler.Art) {
		fehler.Weitere = append(fehler.Weitere, f)
	}
	return fehler
}

// Unwrap gibt Art und Ursache frei, damit errors.Is beide findet.
func (e *ZeileFehler) Unwrap() []error {
	if e.Ursache == nil {
		return []error{e.Art}
	}
	return []error{e.Art, e.Ursache}
}

// PflichtspalteFehler meldet eine Datei, deren Kopfzeile eine Pflichtspalte nicht nennt; meist ist
// es nicht der Export aus LUSD. Spalte ist der Name der fehlenden Spalte.
type PflichtspalteFehler struct{ Spalte string }

func (e *PflichtspalteFehler) Error() string {
	return fmt.Sprintf("pflichtspalte %q fehlt in der kopfzeile", e.Spalte)
}

// leseTabelle liest die Datei als Zeilenraster — Excel (.xlsx, am Zip-Kopf erkannt,
// nicht am Dateinamen) oder CSV. Altes Binär-Excel (.xls) wird mit Anleitung abgewiesen.
func leseTabelle(inhalt []byte) ([]tabellenZeile, error) {
	switch {
	case bytes.HasPrefix(inhalt, xlsxSignatur):
		return leseXLSXZeilen(inhalt)
	case bytes.HasPrefix(inhalt, xlsSignatur):
		return nil, ErrAltesExcel
	default:
		return leseCSVZeilen(inhalt)
	}
}

// leseCSVZeilen liest eine CSV mit automatischer Trennzeichen-Erkennung. Die Zeilen
// dürfen unterschiedlich lang sein (FieldsPerRecord -1): Titelzeilen über der
// Kopfzeile haben weniger Felder, und spaltenWert fängt kurze Zeilen ab.
func leseCSVZeilen(inhalt []byte) ([]tabellenZeile, error) {
	csvLeser, err := csvutil.BaueLeser(inhalt, csvutil.HaeufigererTrenner)
	if err != nil {
		return nil, err
	}
	csvLeser.FieldsPerRecord = -1

	var tabelle []tabellenZeile
	for gelesen := 1; ; gelesen++ {
		zellen, err := csvLeser.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, &ZeileFehler{Fundstelle: Fundstelle{Zeile: gelesen}, Art: errZeileUnlesbar, Ursache: err}
		}
		// Dieselbe Grenze wie csvutil.LeseZeilen, das die Zeile in der Datei nicht nennt.
		if len(tabelle) > csvutil.HoechstensZeilen {
			return nil, &csvutil.ZuVieleZeilen{Hoechstens: csvutil.HoechstensZeilen}
		}
		// FieldPos liefert die Dateizeile — der Reader überspringt Leerzeilen still,
		// ein eigener Zähler läge danach daneben.
		nr, _ := csvLeser.FieldPos(0)
		tabelle = append(tabelle, tabellenZeile{nr: nr, fundstelle: Fundstelle{Zeile: nr}, zellen: zellen})
	}
	if len(tabelle) == 0 {
		return nil, ErrDateiLeer
	}
	return tabelle, nil
}

// leseXLSXZeilen liefert die Zeilen aller Blätter, die eine Kopfzeile tragen, als eine
// Tabelle im Spaltenbild des ersten Blatts mit Kopfzeile. Eine Klassenliste hat je Klasse ein
// Blatt; wer nur das erste läse, machte im Nur-Name-Modus aus den übrigen Klassen Abgänger.
//
// Blätter ohne Kopfzeile (Deckblatt) werden übersprungen. Spätere Blätter dürfen die Spalten
// in anderer Reihenfolge tragen und werden umsortiert. Gelesen werden Rohwerte: Datumszellen
// kommen als Excel-Serienzahl und werden in leseDatum zurückgerechnet.
func leseXLSXZeilen(inhalt []byte) ([]tabellenZeile, error) {
	// Nur das Lesen der Blätter liegt hinter der Schranke; die Kopfzeilen-Suche darunter
	// arbeitet auf fertigen Zeichenketten und darf keinen eigenen Fehler an sie verlieren.
	blaetter, err := xlsxgrenze.LeseMappe(bytes.NewReader(inhalt), func(f *excelize.File) ([][]tabellenZeile, error) {
		var alle [][]tabellenZeile
		for _, blatt := range f.GetSheetList() {
			tabelle, err := leseXLSXBlatt(f, blatt)
			if err != nil {
				return nil, err
			}
			alle = append(alle, tabelle)
		}
		return alle, nil
	})
	if err != nil {
		if xlsxgrenze.IstUnlesbar(err) {
			return nil, fmt.Errorf("%w: %w", ErrExcelUnlesbar, err)
		}
		return nil, err
	}

	return fuegeBlaetterZusammen(blaetter)
}

// fuegeBlaetterZusammen sammelt aus den Blättern die mit Kopfzeile zu einer Tabelle; ohne
// ein solches Blatt kommen die Zeilen des ersten nicht leeren zurück, damit die
// Kopfzeilen-Meldung dort entsteht. Den Namen des Blatts behält die Fundstelle nur, wenn mehr
// als ein Blatt beiträgt: Bei einem Blatt genügt die Zeile.
func fuegeBlaetterZusammen(blaetter [][]tabellenZeile) ([]tabellenZeile, error) {
	var ersteZeilen []tabellenZeile
	var gesamt xlsxTabelle
	for _, tabelle := range blaetter {
		if len(tabelle) == 0 {
			continue
		}
		if ersteZeilen == nil {
			ersteZeilen = tabelle
		}
		kopfNr, kopf, err := findeKopfzeile(tabelle)
		if err != nil || kopfNr < 0 {
			continue
		}
		gesamt.nimm(tabelle, kopfNr, kopf)
	}
	if gesamt.zeilen != nil {
		if gesamt.blaetter == 1 {
			for i := range gesamt.zeilen {
				gesamt.zeilen[i].fundstelle.Blatt = ""
			}
		}
		return gesamt.zeilen, nil
	}
	if ersteZeilen == nil {
		return nil, ErrKeinBlatt
	}
	return ersteZeilen, nil // die Kopfzeilen-Meldung formuliert findeKopfzeile am ersten Blatt
}

// leseXLSXBlatt liest ein Blatt als Rohwerte und nummeriert seine Zeilen ab 1, wie Excel.
func leseXLSXBlatt(f *excelize.File, blatt string) ([]tabellenZeile, error) {
	roh, err := f.GetRows(blatt, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("%w: blatt %q: %w", ErrExcelUnlesbar, blatt, err)
	}
	tabelle := make([]tabellenZeile, len(roh))
	for i, zellen := range roh {
		tabelle[i] = tabellenZeile{nr: i + 1, fundstelle: Fundstelle{Blatt: blatt, Zeile: i + 1}, zellen: zellen}
	}
	return tabelle, nil
}

// xlsxTabelle fügt die Blätter mit Kopfzeile zu einer Tabelle zusammen. Das erste gibt das
// Spaltenbild vor, an dem der Parser seine Indizes abliest.
type xlsxTabelle struct {
	zeilen   []tabellenZeile
	kopf     map[string]int
	breite   int
	blaetter int
}

// nimm übernimmt das erste Blatt ganz und von jedem weiteren die Zeilen hinter der Kopfzeile,
// umsortiert auf das Spaltenbild des ersten. Ein weiteres Blatt zählt hinter der höchsten Nummer
// weiter: Jedes Blatt beginnt in Excel bei Zeile 1, die Nummer muss aber in der Datei eindeutig
// sein.
func (t *xlsxTabelle) nimm(tabelle []tabellenZeile, kopfNr int, kopf map[string]int) {
	t.blaetter++
	if t.zeilen == nil {
		t.zeilen, t.kopf, t.breite = tabelle, kopf, len(tabelle[kopfNr].zellen)
		return
	}
	hoechste := t.zeilen[len(t.zeilen)-1].nr
	for _, z := range tabelle[kopfNr+1:] {
		t.zeilen = append(t.zeilen, tabellenZeile{
			nr:         hoechste + z.nr,
			fundstelle: z.fundstelle,
			zellen:     umsortiert(z.zellen, kopf, t.kopf, t.breite),
		})
	}
}

// umsortiert legt die Zellen eines späteren Blatts in das Spaltenbild des ersten:
// Für jede erkannte Spalte des ersten Blatts steht der Wert an dessen Index. Spalten,
// die der Parser nicht kennt, fallen weg — er liest ohnehin nur über die Kopfzeile.
func umsortiert(zellen []string, kopf, ersterKopf map[string]int, breite int) []string {
	ergebnis := make([]string, breite)
	for spalte, ziel := range ersterKopf {
		if quelle, ok := kopf[spalte]; ok && quelle < len(zellen) && ziel < breite {
			ergebnis[ziel] = zellen[quelle]
		}
	}
	return ergebnis
}

// findeKopfzeile sucht in den ersten Zeilen die Kopfzeile: die erste, die Vor- und
// Nachname-Spalte trägt. Findet sich keine, wird die Pflichtspalten-Prüfung auf die
// erste Zeile losgelassen — so bleibt die Meldung konkret („Pflichtspalte 'vorname'
// fehlt …") statt eines vagen „Kopfzeile nicht gefunden".
func findeKopfzeile(tabelle []tabellenZeile) (int, map[string]int, error) {
	for i := 0; i < len(tabelle) && i < maxKopfzeilenSuche; i++ {
		if !istKopfzeile(tabelle[i].zellen) {
			continue
		}
		spalten, err := ordneSpaltenZu(tabelle[i].zellen)
		if err != nil {
			return i, nil, err
		}
		return i, spalten, nil
	}
	_, err := ordneSpaltenZu(tabelle[0].zellen)
	if err == nil {
		err = &PflichtspalteFehler{Spalte: spalteVorname}
	}
	return -1, nil, err
}

func istKopfzeile(zellen []string) bool {
	hatVorname, hatNachname := false, false
	for _, zelle := range zellen {
		switch spalteZuKopf[normiereKopf(zelle)] {
		case spalteVorname:
			hatVorname = true
		case spalteNachname:
			hatNachname = true
		}
	}
	return hatVorname && hatNachname
}
