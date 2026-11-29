package altsoftware

import (
	"context"
	"fmt"
	"slices"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/uebernahme"
)

// BestellungBericht ist die Bilanz der Bestellungen.
type BestellungBericht struct {
	Quell       int
	Geschrieben int
	Positionen  int
	Exemplare   int // Exemplare, die ihre Bestellung tragen
	Ist         int
	AbgleichOK  bool
}

const (
	sqlBestellungEinfuegen = `
	INSERT INTO bestellungen_verlauf
		(lieferant_name, lieferant_email, bestelldatum, gesamtbetrag, anzahl_exemplare, herkunft)
	VALUES ($1, '', $2, $3, $4, 'altsoftware')
	RETURNING id`

	sqlBestellpositionEinfuegen = `
	INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, isbn, menge, einzelpreis)
	VALUES ($1, $2, $3, $4, $5, $6)`
)

// schreibeBestellungen überträgt die Bestellungen in die Bestellhistorie und hängt die Exemplare an ihre
// Bestellung; von dort liest das Zugangsbuch den Lieferanten. Ein Token tragen sie nicht: Auf eine
// Bestätigung wartet niemand, und eine Mail geht nicht hinaus.
func (s *schreiber) schreibeBestellungen(ctx context.Context, ab *Altbestand, bestand BestandBericht) (BestellungBericht, error) {
	b := BestellungBericht{Quell: len(ab.Bestellungen)}
	vorher, err := s.zaehle(ctx, `SELECT count(*) FROM bestellungen_verlauf`)
	if err != nil {
		return b, err
	}
	lauf := bestelllauf{s: s, bestand: bestand, bericht: &b, jeNummer: map[string]Exemplar{}, jeBestellung: map[string][]Exemplar{}, titel: ab.Titel}
	for _, e := range ab.Exemplare {
		lauf.jeNummer[e.Exemplarnummer] = e
		lauf.jeBestellung[e.BestellungNr] = append(lauf.jeBestellung[e.BestellungNr], e)
	}
	for _, bestellung := range ab.Bestellungen {
		if err := lauf.schreibe(ctx, bestellung); err != nil {
			return b, fmt.Errorf("bei der Bestellung %s: %w", bestellung.ID, err)
		}
	}
	nachher, err := s.zaehle(ctx, `SELECT count(*) FROM bestellungen_verlauf`)
	if err != nil {
		return b, fmt.Errorf("der Abgleich nach der Übernahme schlug fehl: %w", err)
	}
	b.Ist = nachher - vorher
	b.AbgleichOK = b.Ist == b.Geschrieben && b.Geschrieben == b.Quell
	return b, nil
}

type bestelllauf struct {
	s            *schreiber
	bestand      BestandBericht
	bericht      *BestellungBericht
	titel        []Titel
	jeNummer     map[string]Exemplar
	jeBestellung map[string][]Exemplar
}

func (l *bestelllauf) schreibe(ctx context.Context, b Bestellung) error {
	positionen := l.positionen(b)
	anzahl, summe := 0, betrag.Cent(0)
	for _, p := range positionen {
		anzahl += p.Menge
		summe += p.Preis.Mal(p.Menge)
	}
	if b.Wert == 0 {
		b.Wert = summe
	}
	var id string
	err := l.s.db.QueryRow(ctx, sqlBestellungEinfuegen, b.Lieferant, b.Bestellt, b.Wert, anzahl).Scan(&id)
	if err != nil {
		return err
	}
	l.bericht.Geschrieben++
	for _, p := range positionen {
		tag, err := l.s.db.Exec(ctx, sqlBestellpositionEinfuegen, id, uebernahme.Nullbar(l.titelDer(p)), p.Titel, p.ISBN, p.Menge, p.Preis)
		if err != nil {
			return err
		}
		l.bericht.Positionen += int(tag.RowsAffected())
	}
	var exemplare []string
	for _, e := range l.jeBestellung[b.ID] {
		if uuid, ok := l.bestand.ExemplarIDs[e.ID]; ok {
			exemplare = append(exemplare, uuid)
		}
	}
	tag, err := l.s.db.Exec(ctx, `UPDATE buecher_exemplare SET bestellung_id = $1 WHERE id = ANY($2::uuid[])`, id, exemplare)
	if err != nil {
		return err
	}
	l.bericht.Exemplare += int(tag.RowsAffected())
	return nil
}

// positionen sind die Zeilen der Bestellung. Was an Exemplaren zu ihr gehört und in keiner Zeile steht
// (leseDokument), bekommt eine Zeile je Titel; eine Zeile ohne lesbare Menge zählt ihre Exemplare.
func (l *bestelllauf) positionen(b Bestellung) []Bestellposition {
	genannt := map[string]bool{}
	var positionen []Bestellposition
	for _, p := range b.Positionen {
		for _, nummer := range p.Exemplare {
			genannt[nummer] = true
		}
		if p.Menge < 1 {
			p.Menge = len(p.Exemplare)
		}
		if p.Titel == "" {
			p.Titel = "[ohne Titel]"
		}
		if p.Menge >= 1 {
			positionen = append(positionen, p)
		}
	}
	stelle := map[string]int{}
	for _, e := range l.jeBestellung[b.ID] {
		if genannt[e.Exemplarnummer] {
			continue
		}
		i, da := stelle[e.TitelID]
		if !da {
			i = len(positionen)
			stelle[e.TitelID] = i
			positionen = append(positionen, Bestellposition{Titel: l.titelname(e.TitelID), Preis: e.Preis})
		}
		positionen[i].Menge++
		positionen[i].Exemplare = append(positionen[i].Exemplare, e.Exemplarnummer)
	}
	return positionen
}

func (l *bestelllauf) titelname(id string) string {
	i := slices.IndexFunc(l.titel, func(t Titel) bool { return t.ID == id })
	if i < 0 || l.titel[i].Haupttitel == "" {
		return "[ohne Titel, Altsoftware " + id + "]"
	}
	return l.titel[i].Haupttitel
}

// titelDer ist der übernommene Titel einer Position, gefunden über eines ihrer Exemplare; leer, wenn
// keines mehr im Bestand ist.
func (l *bestelllauf) titelDer(p Bestellposition) string {
	for _, nummer := range p.Exemplare {
		if e, ok := l.jeNummer[nummer]; ok {
			return l.bestand.TitelIDs[e.TitelID]
		}
	}
	return ""
}
