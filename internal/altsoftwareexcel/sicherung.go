package altsoftwareexcel

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
)

// kopfLaenge ist der feste Kopf der Sicherung; sein XML nennt, wo das Verzeichnis steht.
const kopfLaenge = 0x1000

// sicherung ist der Behälter des Datenmodells: ein Verzeichnis mit Ort und Größe jeder
// gespeicherten Datei und ein Protokoll, das jeder den Pfad im Modell zuordnet.
type sicherung struct {
	daten       []byte
	gespeichert map[string]dateiort
	dateien     map[string]modelldatei // Pfad im Modell, ab dem Ordner der Datenbank
}

type dateiort struct{ Ort, Groesse int }

type modelldatei struct {
	Speicherpfad string
	Groesse      int // entpackt
}

type verzeichnisXML struct {
	Dateien []struct {
		Pfad    string `xml:"Path"`
		Groesse int    `xml:"Size"`
		Ort     int    `xml:"m_cbOffsetHeader"`
	} `xml:"BackupFile"`
}

// kopfXML hat die Felder von dateiort, in derselben Reihenfolge.
type kopfXML struct {
	Ort     int `xml:"m_cbOffsetHeader"`
	Groesse int `xml:"DataSize"`
}

func oeffneSicherung(daten []byte) (*sicherung, error) {
	if len(daten) < kopfLaenge {
		return nil, errors.New("die datei ist zu kurz")
	}
	// Vor dem XML steht ein Zeichen, dahinter füllen Nullen den Kopf.
	text := leseUTF16(daten[2:kopfLaenge])
	text, _, _ = strings.Cut(text, "\x00")
	anfang := strings.Index(text, "<BackupLog>")
	if anfang < 0 {
		return nil, errors.New("der kopf nennt kein verzeichnis")
	}
	var kopf kopfXML
	if err := xml.Unmarshal([]byte(text[anfang:]), &kopf); err != nil {
		return nil, fmt.Errorf("kopf: %w", err)
	}
	s := &sicherung{daten: daten, gespeichert: map[string]dateiort{}, dateien: map[string]modelldatei{}}
	roh, err := s.stueck(dateiort(kopf))
	if err != nil {
		return nil, fmt.Errorf("verzeichnis: %w", err)
	}
	var verzeichnis verzeichnisXML
	if err := xml.Unmarshal([]byte(leseUTF16(roh)), &verzeichnis); err != nil {
		return nil, fmt.Errorf("verzeichnis: %w", err)
	}
	for _, d := range verzeichnis.Dateien {
		s.gespeichert[d.Pfad] = dateiort{d.Ort, d.Groesse}
	}
	return s, s.leseProtokoll()
}

// leseProtokoll liest das Protokoll der Sicherung: Es ordnet jeder Datei des Modells den Namen zu,
// unter dem sie gespeichert ist.
func (s *sicherung) leseProtokoll() error {
	ort, ok := s.gespeichert["LOG"]
	if !ok {
		return errors.New("das protokoll der sicherung fehlt")
	}
	roh, err := s.stueck(ort)
	if err != nil {
		return fmt.Errorf("protokoll: %w", err)
	}
	const ende = "</BackupLog>"
	text := strings.TrimPrefix(leseUTF16(roh), string(rune(0xFEFF)))
	letzte := strings.LastIndex(text, ende)
	if letzte < 0 {
		return errors.New("das protokoll der sicherung endet nicht")
	}
	entziffert := xml.NewDecoder(strings.NewReader(text[:letzte+len(ende)]))
	for {
		marke, err := entziffert.Token()
		if err != nil {
			break // Ende des Protokolls; ein Lesefehler davor fällt an der fehlenden Datei auf
		}
		anfang, ok := marke.(xml.StartElement)
		if !ok || anfang.Name.Local != "BackupFile" {
			continue
		}
		var d struct {
			Pfad         string `xml:"Path"`
			Speicherpfad string `xml:"StoragePath"`
			Groesse      int    `xml:"Size"`
		}
		if err := entziffert.DecodeElement(&d, &anfang); err != nil {
			return fmt.Errorf("protokoll: %w", err)
		}
		// Der Pfad im Modell beginnt hinter dem Ordner der Datenbank („….0.db\“).
		pfad := d.Pfad
		if i := strings.Index(pfad, `.0.db\`); i >= 0 {
			pfad = pfad[i+len(`.0.db\`):]
		}
		s.dateien[pfad] = modelldatei{d.Speicherpfad, d.Groesse}
	}
	if len(s.dateien) == 0 {
		return errors.New("das protokoll der sicherung nennt keine datei")
	}
	return nil
}

// stueck ist ein Ausschnitt der Sicherung.
func (s *sicherung) stueck(o dateiort) ([]byte, error) {
	if o.Ort < 0 || o.Groesse < 0 || o.Ort > len(s.daten)-o.Groesse {
		return nil, fmt.Errorf("stelle %d mit %d Byte liegt außerhalb der datei", o.Ort, o.Groesse)
	}
	return s.daten[o.Ort : o.Ort+o.Groesse], nil
}

// lese liest eine Datei des Modells und entpackt sie.
func (s *sicherung) lese(pfad string) ([]byte, error) {
	d, ok := s.dateien[pfad]
	if !ok {
		return nil, fmt.Errorf("%s fehlt in der sicherung", pfad)
	}
	ort, ok := s.gespeichert[d.Speicherpfad]
	if !ok {
		return nil, fmt.Errorf("%s ist nicht gespeichert", pfad)
	}
	roh, err := s.stueck(ort)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", pfad, err)
	}
	klar, err := entpacke(roh, d.Groesse)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", pfad, err)
	}
	return klar, nil
}

// leseUTF16 liest Text in UTF-16 Little Endian; ein einzelnes letztes Byte fällt weg.
func leseUTF16(daten []byte) string {
	zeichen := make([]uint16, len(daten)/2)
	if err := binary.Read(bytes.NewReader(daten), binary.LittleEndian, zeichen); err != nil {
		return ""
	}
	return string(utf16.Decode(zeichen))
}
