package altsoftware

import (
	"io"
	"regexp"
	"strings"
	"time"

	"bibliothek/internal/pkg/lmf"
	"bibliothek/internal/repository"
)

// Die ausgesonderten Bücher stehen in der Tabelle Abgang der bisherigen Bibliothekssoftware: je Buch Nummer, Titel, Systematik, Tag und
// Begründung. Sie kommen in die Bestandsbücher (geloeschte_exemplare), wo auch steht, was im Programm
// gelöscht wurde.

// Ausgesondert ist ein Buch, das nicht mehr im Bestand ist.
type Ausgesondert struct {
	ID             string // Buchungsnummer
	Exemplarnummer string
	Titel          string
	Signatur       string
	Vermerk        string // Eigentumsvermerk
	Grund          string // einer der vier Gründe des Programms (abgangsgrund)
	// Zugang und Abgang sind leer, wo die bisherige Bibliothekssoftware sie nicht kennt.
	Zugang, Abgang time.Time
	// NieEingetroffen heißt: in der bisherigen Bibliothekssoftware nur bestellt oder als Bedarf erfasst und wieder gelöscht. So ein
	// Buch steht in keinem der Bestandsbücher.
	NieEingetroffen bool
	IstLernmittel   bool
}

// leseAusgesondert liest die Tabelle Abgang.
func leseAusgesondert(r io.Reader) ([]Ausgesondert, error) {
	zeilen, err := leseTabelle(r)
	if err != nil {
		return nil, err
	}
	if err := spaltenDa(zeilen, "Buchungsnummer", "Exemplarnummer", "Abgangsdatum", "Loeschbegruendung",
		"Systematik", "Haupttitel", "Eigentumsvermerk", "Status", "Zugangsdatum"); err != nil {
		return nil, err
	}
	liste := make([]Ausgesondert, 0, len(zeilen))
	for _, z := range zeilen {
		a := Ausgesondert{
			ID:             strings.TrimSpace(z["Buchungsnummer"]),
			Exemplarnummer: strings.TrimSpace(z["Exemplarnummer"]),
			Titel:          repository.TiteltextNormalform(freitext(z["Haupttitel"])),
			Signatur:       bereinigeSignaturteil(z["Systematik"]),
			Vermerk:        strings.TrimSpace(z["Eigentumsvermerk"]),
			Grund:          abgangsgrund(z["Loeschbegruendung"]),
		}
		a.Zugang, _ = datumAus(z["Zugangsdatum"])
		a.Abgang, _ = datumAus(z["Abgangsdatum"])
		_, a.IstLernmittel = lmf.Zerlege(a.Signatur)
		status := strings.TrimSpace(z["Status"])
		a.NieEingetroffen = zustandAus(status, false).Bestellt || status == statusBedarfErfasst
		if a.Titel == "" {
			a.Titel = "[ohne Titel, die bisherige Bibliothekssoftware " + a.ID + "]"
		}
		liste = append(liste, a)
	}
	return liste, nil
}

// Die vier Gründe, aus denen ein Exemplar abgeht (chk_geloeschte_exemplare_grund).
const (
	grundVerlust           = "VERLUST"
	grundBeschaedigung     = "BESCHAEDIGUNG"
	grundAussortiert       = "AUSSORTIERT"
	grundBestandskorrektur = "BESTANDSKORREKTUR"
)

// Die Begründung ist in der bisherigen Bibliothekssoftware Freitext. Was sie sagt, entscheidet, ob das Buch in der Statistik als
// Verlust zählt; der Wortlaut steht in den Altdaten (Tabelle Abgang).
var (
	begruendungVerlust    = regexp.MustCompile(`(?i)verlust|verloren|fehlbestand|nicht auffindbar|gestohlen`)
	begruendungSchaden    = regexp.MustCompile(`(?i)beschädigt|schaden|kaputt|zerstört|schimmel|fehlen|auseinander|unbrauchbar`)
	begruendungKeinAbgang = regexp.MustCompile(`(?i)falsch|doppelt|fehlexemplar|umbuchung|umzug|ersetzt|lieferbar|vergriffen|^fachbereich`)
)

// abgangsgrund ordnet die Begründung einem der vier Gründe zu. Eine leere und jede andere ist eine
// bewusste Aussonderung.
func abgangsgrund(begruendung string) string {
	b := strings.TrimSpace(begruendung)
	switch {
	case begruendungVerlust.MatchString(b):
		return grundVerlust
	case begruendungSchaden.MatchString(b):
		return grundBeschaedigung
	case begruendungKeinAbgang.MatchString(b):
		return grundBestandskorrektur
	}
	return grundAussortiert
}
