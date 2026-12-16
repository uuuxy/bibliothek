package altsoftwareexcel

import (
	"encoding/xml"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Das Modell beschreibt jede Tabelle in einer XML-Datei (Kompatibilität 1103): verschachtelte
// Objekte mit Eigenschaften, benannten Mitgliedern und Sammlungen.

type xmObjekt struct {
	Klasse        string `xml:"class,attr"`
	Name          string `xml:"name,attr"`
	Eigenschaften struct {
		Felder []xmFeld `xml:",any"`
	} `xml:"Properties"`
	Mitglieder []struct {
		Name   string   `xml:"Name"`
		Objekt xmObjekt `xml:"XMObject"`
	} `xml:"Members>Member"`
	Sammlungen []struct {
		Name    string     `xml:"Name"`
		Objekte []xmObjekt `xml:"XMObject"`
	} `xml:"Collections>Collection"`
	Daten []struct {
		Objekt xmObjekt `xml:"XMObject"`
	} `xml:"DataObjects>DataObject"`
}

type xmFeld struct {
	XMLName xml.Name
	Wert    string `xml:",chardata"`
}

func (o *xmObjekt) eigenschaft(name string) string {
	if o == nil {
		return ""
	}
	for _, f := range o.Eigenschaften.Felder {
		if f.XMLName.Local == name {
			return f.Wert
		}
	}
	return ""
}

func (o *xmObjekt) mitglied(name string) *xmObjekt {
	if o == nil {
		return nil
	}
	for i := range o.Mitglieder {
		if o.Mitglieder[i].Name == name {
			return &o.Mitglieder[i].Objekt
		}
	}
	return nil
}

func (o *xmObjekt) sammlung(name string) []xmObjekt {
	for i := range o.Sammlungen {
		if o.Sammlungen[i].Name == name {
			return o.Sammlungen[i].Objekte
		}
	}
	return nil
}

// tabellenort sagt, wo eine Tabelle im Modell liegt.
type tabellenort struct {
	ordner       string
	beschreibung string // Pfad ihrer XML-Datei
}

var (
	tabellenmuster = regexp.MustCompile(`^(.+)\.0\.dim\\(.+)\.\d+\.tbl\.xml$`)
	kennungAmEnde  = regexp.MustCompile(`_[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// findeTabellen bildet den Namen jeder Tabelle auf ihren Ort ab. Der Ordner heißt wie die Tabelle,
// dahinter steht eine Kennung des Modells.
func findeTabellen(s *sicherung) map[string]tabellenort {
	orte := map[string]tabellenort{}
	for pfad := range s.dateien {
		m := tabellenmuster.FindStringSubmatch(pfad)
		if m == nil || m[1] != m[2] {
			continue // die Beschreibung einer Hilfstabelle, etwa einer Beziehung
		}
		orte[kennungAmEnde.ReplaceAllString(m[1], "")] = tabellenort{ordner: m[1] + `.0.dim\`, beschreibung: pfad}
	}
	return orte
}

// spalte beschreibt eine Spalte: wie ihre Werte kodiert sind und in welchen Dateien sie liegen.
type spalte struct {
	name  string
	typ   string // Datentyp nach OLE DB („130“ Text, „7“ Datum …)
	werte string // Datei mit den Nummern der Werte je Zeile

	woerterbuch string // Datei mit den Werten; leer bei gerechneten Werten und leeren Spalten
	gehasht     bool   // die Werte stehen im Wörterbuch; sonst folgen sie aus basis und teiler
	ganzzahlig  bool
	basis       int64
	teiler      float64
	segmente    []segment
}

// segment ist ein Abschnitt der Spalte; jeder ist für sich gepackt.
type segment struct {
	zeilen     int
	minimum    uint32
	bits       uint // Breite eines Werts im gepackten Teil
	fortlaufen bool // der gepackte Teil zählt fort, statt Werte zu tragen
}

// zeilenHoechstens begrenzt einen Abschnitt; Excel teilt Spalten nach einer Million Zeilen.
const zeilenHoechstens = 1 << 24

var bitsMuster = regexp.MustCompile(`XMRENoSplitCompressionInfo<(\d+)>`)

func (m *Mappe) leseSpalten(ort tabellenort) ([]spalte, error) {
	roh, err := m.sicherung.lese(ort.beschreibung)
	if err != nil {
		return nil, err
	}
	var wurzel xmObjekt
	if err := xml.Unmarshal(roh, &wurzel); err != nil {
		return nil, fmt.Errorf("beschreibung: %w", err)
	}
	var spalten []spalte
	for _, o := range wurzel.sammlung("Columns") {
		if o.Klasse != "XMRawColumn" {
			continue
		}
		s, err := leseSpalte(&o)
		if err != nil {
			return nil, fmt.Errorf("spalte %s: %w", o.Name, err)
		}
		spalten = append(spalten, s)
	}
	if len(spalten) == 0 {
		return nil, errors.New("die beschreibung nennt keine spalte")
	}
	return spalten, nil
}

func leseSpalte(o *xmObjekt) (spalte, error) {
	s := spalte{name: o.Name, typ: o.mitglied("ColumnStats").eigenschaft("DBType")}
	for _, d := range o.Daten {
		switch {
		case strings.Contains(d.Objekt.Klasse, "Dictionary"):
			if err := s.setzeWoerterbuch(&d.Objekt); err != nil {
				return s, err
			}
		case d.Objekt.Klasse == "XMRawColumnPartitionDataObject":
			s.werte = d.Objekt.Name
		}
	}
	if s.werte == "" {
		return s, errors.New("die datei mit den werten fehlt")
	}
	for _, g := range o.sammlung("Segments") {
		sg, err := leseSegment(&g)
		if err != nil {
			return s, err
		}
		s.segmente = append(s.segmente, sg)
	}
	return s, nil
}

// setzeWoerterbuch nimmt auf, wie aus der Nummer eines Werts der Wert wird: über ein Wörterbuch
// oder gerechnet aus Basis und Teiler.
func (s *spalte) setzeWoerterbuch(o *xmObjekt) error {
	if strings.Contains(o.Klasse, "Hash") {
		s.gehasht, s.woerterbuch = true, o.Name
		return nil
	}
	var err error
	if s.basis, err = strconv.ParseInt(o.eigenschaft("BaseId"), 10, 64); err != nil {
		return fmt.Errorf("basis: %w", err)
	}
	if s.teiler, err = strconv.ParseFloat(o.eigenschaft("Magnitude"), 64); err != nil {
		return fmt.Errorf("teiler: %w", err)
	}
	s.ganzzahlig = strings.Contains(o.Klasse, "XM_Long") && s.teiler == 1
	return nil
}

func leseSegment(o *xmObjekt) (segment, error) {
	var sg segment
	var err error
	if sg.zeilen, err = strconv.Atoi(o.eigenschaft("Records")); err != nil || sg.zeilen < 0 || sg.zeilen > zeilenHoechstens {
		return sg, fmt.Errorf("zeilen eines abschnitts: %q", o.eigenschaft("Records"))
	}
	unter := o.mitglied("CompressionInfo").mitglied("SubCompression")
	if unter == nil {
		return sg, errors.New("die kompression eines abschnitts fehlt")
	}
	minimum, err := strconv.ParseUint(unter.eigenschaft("Min"), 10, 32)
	if err != nil {
		return sg, fmt.Errorf("kleinster wert eines abschnitts: %w", err)
	}
	sg.minimum = uint32(minimum)
	if t := bitsMuster.FindStringSubmatch(unter.Klasse); t != nil {
		bits, err := strconv.ParseUint(t[1], 10, 8)
		if err != nil || bits == 0 || bits > 32 {
			return sg, fmt.Errorf("breite eines abschnitts: %q", t[1])
		}
		sg.bits = uint(bits)
		return sg, nil
	}
	if strings.Contains(unter.Klasse, "XM123CompressionInfo") {
		sg.fortlaufen = true
		return sg, nil
	}
	return sg, fmt.Errorf("unbekannte kompression %q", unter.Klasse)
}
