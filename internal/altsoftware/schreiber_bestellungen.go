package altsoftware

import (
	"cmp"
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
	lauf := bestelllauf{s: s, bestand: bestand, bericht: &b, jeBestellung: map[string][]Exemplar{}, titel: ab.Titel}
	for _, e := range ab.Exemplare {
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
	jeBestellung map[string][]Exemplar
}

// bestellzeile ist eine Position, wie sie in die Bestellhistorie kommt.
type bestellzeile struct {
	Bestellposition
	// titelID ist der Titel der Position in der bisherigen Bibliothekssoftware, gefunden über eines ihrer Exemplare; leer, wenn keines
	// mehr im Bestand ist.
	titelID string
	// ergaenzt heißt: Die Zeile steht nicht im Dokument, sie sammelt die Exemplare ihres Titels.
	ergaenzt bool
}

func (l *bestelllauf) schreibe(ctx context.Context, b Bestellung) error {
	positionen := l.positionen(b)
	anzahl := 0
	for _, p := range positionen {
		anzahl += p.Menge
	}
	var id string
	err := l.s.db.QueryRow(ctx, sqlBestellungEinfuegen, b.Lieferant, b.Bestellt, uebernommeneSumme(b, positionen), anzahl).Scan(&id)
	if err != nil {
		return err
	}
	l.bericht.Geschrieben++
	for _, p := range positionen {
		tag, err := l.s.db.Exec(ctx, sqlBestellpositionEinfuegen, id, uebernahme.Nullbar(l.bestand.TitelIDs[p.titelID]), p.Titel, p.ISBN, p.Menge, p.Preis)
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

// hatPlatz sagt, ob ein Exemplar des Titels, das das Dokument nicht nennt, zu der Zeile gehört.
func (z bestellzeile) hatPlatz(titelID string) bool {
	return z.titelID == titelID && (z.ergaenzt || titelID != "" && len(z.Exemplare) < z.Menge)
}

// positionen sind die Zeilen der Bestellung. Eine Zeile ohne lesbare Menge zählt ihre Exemplare.
//
// Die bisherige Bibliothekssoftware vergibt die Nummer eines ausgesonderten Buchs neu. Eine Nummer im Dokument meint deshalb nur ein
// Exemplar, das an dieser Bestellung hängt.
func (l *bestelllauf) positionen(b Bestellung) []bestellzeile {
	titelDer := map[string]string{}
	for _, e := range l.jeBestellung[b.ID] {
		titelDer[e.Exemplarnummer] = e.TitelID
	}
	genannt := map[string]bool{}
	var zeilen []bestellzeile
	for _, p := range b.Positionen {
		z, istZeile := zeileAusDokument(p)
		for _, nummer := range p.Exemplare {
			genannt[nummer] = true
			z.titelID = cmp.Or(z.titelID, titelDer[nummer])
		}
		if istZeile {
			zeilen = append(zeilen, z)
		}
	}
	return l.ergaenze(zeilen, b, genannt)
}

// zeileAusDokument ist eine Position des Dokuments, wie sie in die Bestellhistorie kommt: ohne Titel
// mit Platzhalter, ohne lesbare Menge mit der Zahl ihrer Exemplare. Bleibt die Menge null, ist sie
// keine Zeile.
func zeileAusDokument(p Bestellposition) (bestellzeile, bool) {
	z := bestellzeile{Bestellposition: p}
	z.Titel = cmp.Or(z.Titel, "[ohne Titel]")
	if z.Menge < 1 {
		z.Menge = len(z.Exemplare)
	}
	return z, z.Menge >= 1
}

// uebernommeneSumme ist die Summe, die eine Bestellung aus der Übernahme trägt: die des Dokuments,
// ohne sie die ihrer Zeilen zum Preis nach Rabatt.
func uebernommeneSumme(b Bestellung, zeilen []bestellzeile) betrag.Cent {
	if b.Wert != 0 {
		return b.Wert
	}
	var summe betrag.Cent
	for _, z := range zeilen {
		summe += z.Preis.Mal(z.Menge)
	}
	return summe
}

// ergaenze legt die Exemplare dazu, die zur Bestellung gehören und in keiner Zeile stehen (leseDokument):
// Sie füllen die Zeile ihres Titels bis zu deren Menge, der Rest bekommt eine Zeile je Titel.
func (l *bestelllauf) ergaenze(zeilen []bestellzeile, b Bestellung, genannt map[string]bool) []bestellzeile {
	for _, e := range l.jeBestellung[b.ID] {
		if genannt[e.Exemplarnummer] {
			continue
		}
		i := slices.IndexFunc(zeilen, func(z bestellzeile) bool { return z.hatPlatz(e.TitelID) })
		if i < 0 {
			i = len(zeilen)
			zeilen = append(zeilen, bestellzeile{titelID: e.TitelID, ergaenzt: true,
				Bestellposition: Bestellposition{Titel: l.titelname(e.TitelID), Preis: e.Preis}})
		}
		zeilen[i].Exemplare = append(zeilen[i].Exemplare, e.Exemplarnummer)
		zeilen[i].Menge = max(zeilen[i].Menge, len(zeilen[i].Exemplare))
	}
	return zeilen
}

func (l *bestelllauf) titelname(id string) string {
	i := slices.IndexFunc(l.titel, func(t Titel) bool { return t.ID == id })
	if i < 0 || l.titel[i].Haupttitel == "" {
		return "[ohne Titel, die bisherige Bibliothekssoftware " + id + "]"
	}
	return l.titel[i].Haupttitel
}
