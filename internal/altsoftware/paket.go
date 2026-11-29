package altsoftware

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"bibliothek/internal/backupkrypto"
	"bibliothek/internal/pkg/closeutil"
)

// Das Paket ist die eine Datei, mit der Altsoftware an die Schule kommt: die Tabellen als CSV, die
// Fotos und was für den Lauf entschieden ist, gepackt und mit einem Passwort verschlüsselt
// (backupkrypto, dasselbe Format wie die Sicherungen). Gebaut wird es am Arbeitsrechner
// (cmd/altsoftware-paket), gelesen nur im Speicher: Am Server liegt nichts davon im Klartext.

// PaketEndung ist die Endung der Paketdatei.
const PaketEndung = ".altsoftware"

const (
	paketTabellen = "tabellen"
	paketFotos    = "fotos"
	paketAngaben  = "paket.json"
	paketFassung  = 1
)

// ErrKeinPaket heißt: Die Datei ist kein Paket der Übernahme.
var ErrKeinPaket = errors.New("die datei ist kein paket der übernahme")

// ErrPaketPasswort heißt: Das Passwort passt nicht zur Datei, oder die Datei ist beschädigt. Das
// Verschlüsselungsverfahren unterscheidet beides nicht.
var ErrPaketPasswort = errors.New("das passwort passt nicht zum paket")

// ErrPaketUnlesbar heißt: Das Paket ließ sich öffnen, aber seine Tabellen passen nicht zu dem, was
// die Übernahme liest.
var ErrPaketUnlesbar = errors.New("die tabellen des pakets sind unlesbar")

// PaketAngaben stehen im Paket: wann es entstand und was beim Bauen entschieden wurde.
type PaketAngaben struct {
	Fassung  int       `json:"fassung"`
	Erstellt time.Time `json:"erstellt"`
	// KeinStandort, Gruppen und Vermerke sind die Entscheidungen des Laufs (entscheidungen); wer
	// das Paket einspielt, trifft keine mehr.
	KeinStandort []string         `json:"kein_standort,omitempty"`
	Gruppen      Gruppenzuordnung `json:"gruppen,omitempty"`
	Vermerke     Vermerkzuordnung `json:"vermerke,omitempty"`
	// Spenden sind die Erwerbungsarten, die eine Spende sind, nach Altsoftwares Nummer.
	Spenden []string `json:"spenden,omitempty"`
	// Hinweise nimmt die Hinweise am Exemplar mit, KeinHinweis davon jeden aus, der eine dieser
	// Textstellen enthält.
	Hinweise    bool     `json:"hinweise,omitempty"`
	KeinHinweis []string `json:"kein_hinweis,omitempty"`
	// Kuerzel, SchuelerMail und Telefon nehmen mit, was nur auf ausdrückliche Angabe mitkommt
	// (leserregel).
	Kuerzel      bool `json:"kuerzel,omitempty"`
	SchuelerMail bool `json:"schueler_mail,omitempty"`
	Telefon      bool `json:"telefon,omitempty"`
	// Fotos ist die Zahl der Fotos im Paket.
	Fotos int `json:"fotos"`
}

// Pruefe lehnt Entscheidungen ab, die anders wirkten, als sie dastehen: Eine leere Textstelle steht in
// jedem Hinweis, eine leere Erwerbungsart an jedem Exemplar, das keine führt.
func (a PaketAngaben) Pruefe() error {
	for _, nummer := range a.Spenden {
		if _, err := strconv.Atoi(nummer); err != nil {
			return fmt.Errorf("-spende %q: erwartet die Nummer einer Erwerbungsart", nummer)
		}
	}
	if len(a.KeinHinweis) > 0 && !a.Hinweise {
		return errors.New("-kein-hinweis braucht -hinweise")
	}
	for _, stelle := range a.KeinHinweis {
		if strings.TrimSpace(stelle) == "" {
			return errors.New("-kein-hinweis: die Textstelle ist leer")
		}
	}
	return nil
}

func (a PaketAngaben) entscheidungen() entscheidungen {
	regel := standortregel{KeinStandort: make(map[string]bool, len(a.KeinStandort))}
	for _, wert := range a.KeinStandort {
		regel.KeinStandort[wert] = true
	}
	spenden := make(map[string]bool, len(a.Spenden))
	for _, nummer := range a.Spenden {
		spenden[nummer] = true
	}
	return entscheidungen{Standorte: regel, Gruppen: a.Gruppen, Vermerke: a.Vermerke, Spenden: spenden,
		Hinweise: hinweisregel{Mitnehmen: a.Hinweise, Ausgenommen: a.KeinHinweis},
		Leser:    leserregel{Kuerzel: a.Kuerzel, SchuelerMail: a.SchuelerMail, Telefon: a.Telefon}}
}

// PaketInhalt ist, was BauePaket verpackt: die Tabellen nach Dateiname, die Fotos nach der
// Buchungsnummer des Lesers, schon in der Form, in der das Programm sie führt (WebP).
type PaketInhalt struct {
	Angaben  PaketAngaben
	Tabellen map[string][]byte
	Fotos    map[string][]byte
}

// BauePaket verpackt und verschlüsselt den Inhalt.
func BauePaket(inhalt PaketInhalt, passwort string) ([]byte, error) {
	if err := inhalt.Angaben.Pruefe(); err != nil {
		return nil, err
	}
	inhalt.Angaben.Fassung, inhalt.Angaben.Fotos = paketFassung, len(inhalt.Fotos)
	angaben, err := json.Marshal(inhalt.Angaben)
	if err != nil {
		return nil, fmt.Errorf("angaben des pakets: %w", err)
	}
	var puffer bytes.Buffer
	archiv := zip.NewWriter(&puffer)
	lege := func(name string, daten []byte, verfahren uint16) error {
		w, err := archiv.CreateHeader(&zip.FileHeader{Name: name, Method: verfahren, Modified: inhalt.Angaben.Erstellt})
		if err != nil {
			return fmt.Errorf("%s verpacken: %w", name, err)
		}
		if _, err := w.Write(daten); err != nil {
			return fmt.Errorf("%s verpacken: %w", name, err)
		}
		return nil
	}
	if err := lege(paketAngaben, angaben, zip.Deflate); err != nil {
		return nil, err
	}
	for _, name := range sortierteNamen(inhalt.Tabellen) {
		if err := lege(paketTabellen+"/"+name, inhalt.Tabellen[name], zip.Deflate); err != nil {
			return nil, err
		}
	}
	// Ein WebP ist schon gepackt.
	for _, nummer := range sortierteNamen(inhalt.Fotos) {
		if err := lege(paketFotos+"/"+nummer+fotoEndung, inhalt.Fotos[nummer], zip.Store); err != nil {
			return nil, err
		}
	}
	if err := archiv.Close(); err != nil {
		return nil, fmt.Errorf("paket abschließen: %w", err)
	}
	return backupkrypto.Verschluessele(passwort, puffer.Bytes())
}

func sortierteNamen(m map[string][]byte) []string {
	namen := make([]string, 0, len(m))
	for name := range m {
		namen = append(namen, name)
	}
	sort.Strings(namen)
	return namen
}

// Paket ist ein geöffnetes Paket.
type Paket struct {
	Angaben PaketAngaben
	inhalt  fs.FS
}

// OeffnePaket entschlüsselt ein Paket im Speicher und liest seine Angaben.
func OeffnePaket(daten []byte, passwort string) (*Paket, error) {
	if !backupkrypto.IstScryptFormat(daten) {
		return nil, ErrKeinPaket
	}
	klar, err := backupkrypto.Entschluessele(passwort, daten)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPaketPasswort, err)
	}
	// Das Passwort passte; was jetzt nicht passt, ist eine andere verschlüsselte Datei, etwa eine
	// Sicherung der Datenbank.
	archiv, err := zip.NewReader(bytes.NewReader(klar), int64(len(klar)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKeinPaket, err)
	}
	angaben, err := leseAngaben(archiv)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKeinPaket, err)
	}
	if angaben.Fassung != paketFassung {
		return nil, fmt.Errorf("%w: fassung %d, erwartet %d", ErrKeinPaket, angaben.Fassung, paketFassung)
	}
	return &Paket{Angaben: angaben, inhalt: archiv}, nil
}

func leseAngaben(inhalt fs.FS) (PaketAngaben, error) {
	var angaben PaketAngaben
	datei, err := inhalt.Open(paketAngaben)
	if err != nil {
		return angaben, err
	}
	defer closeutil.Schliesse(datei, "angaben des pakets")
	return angaben, json.NewDecoder(datei).Decode(&angaben)
}

// Altbestand liest die Tabellen des Pakets, mit den Entscheidungen, die es trägt.
func (p *Paket) Altbestand() (*Altbestand, error) {
	tabellen, err := fs.Sub(p.inhalt, paketTabellen)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPaketUnlesbar, err)
	}
	ab, err := leseAltbestandMit(tabellen, p.Angaben.entscheidungen())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPaketUnlesbar, err)
	}
	if p.Angaben.Fotos == 0 {
		return ab, nil
	}
	if ab.Fotos, err = fs.Sub(p.inhalt, paketFotos); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPaketUnlesbar, err)
	}
	return ab, nil
}
