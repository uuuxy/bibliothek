package altsoftware

import (
	"context"
	"fmt"
	"slices"
	"time"

	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/uebernahme"
)

// ausgesondertJeAnweisung ist die Zahl der ausgesonderten Bücher je INSERT.
const ausgesondertJeAnweisung = 5000

// AusgesondertBericht ist die Bilanz der ausgesonderten Bücher.
type AusgesondertBericht struct {
	Quell           int
	Geschrieben     int
	NieEingetroffen int // nur bestellt oder als Bedarf erfasst; sie stehen in den Altdaten
	OhneZugang      int // ohne Zugangsdatum; sie stehen nur im Abgangsbuch
	IstBuecher      int
	AbgleichOK      bool
}

const sqlAusgesondertEinfuegen = `
	INSERT INTO geloeschte_exemplare
		(exemplar_id, barcode, titel, signatur, zugang_am, topf_belegt, topf, abgang_am, grund, geloescht_am, ist_lernmittel)
	SELECT gen_random_uuid(), nr, titel, signatur, zugang, belegt, topf, abgang, grund, $10, lernmittel
	FROM unnest($1::text[], $2::text[], $3::text[], $4::date[], $5::text[], $6::text[], $7::timestamptz[], $8::text[], $9::boolean[])
	     AS z(nr, titel, signatur, zugang, belegt, topf, abgang, grund, lernmittel)`

// schreibeAusgesondert überträgt die ausgesonderten Bücher in die Bestandsbücher.
func (s *schreiber) schreibeAusgesondert(ctx context.Context, ab *Altbestand) (AusgesondertBericht, error) {
	b := AusgesondertBericht{Quell: len(ab.Ausgesondert)}
	vorher, err := s.zaehle(ctx, `SELECT count(*) FROM geloeschte_exemplare`)
	if err != nil {
		return b, err
	}
	bibliothek := ab.bibliotheksnummer()
	for teil := range slices.Chunk(ab.Ausgesondert, ausgesondertJeAnweisung) {
		var spalten ausgesondertspalten
		for _, a := range teil {
			if a.NieEingetroffen {
				b.NieEingetroffen++
				continue
			}
			if a.Zugang.IsZero() {
				b.OhneZugang++
			}
			spalten.nimm(a, ab.Vermerke, bibliothek)
		}
		tag, err := s.db.Exec(ctx, sqlAusgesondertEinfuegen, spalten.nummern, spalten.titel, spalten.signaturen, spalten.zugaenge,
			spalten.belegt, spalten.toepfe, spalten.abgaenge, spalten.gruende, spalten.lernmittel, s.opt.Jetzt)
		if err != nil {
			return b, fmt.Errorf("bei den ausgesonderten Büchern: %w", err)
		}
		b.Geschrieben += int(tag.RowsAffected())
	}
	nachher, err := s.zaehle(ctx, `SELECT count(*) FROM geloeschte_exemplare`)
	if err != nil {
		return b, fmt.Errorf("der Abgleich nach der Übernahme schlug fehl: %w", err)
	}
	b.IstBuecher = nachher - vorher
	b.AbgleichOK = b.IstBuecher == b.Geschrieben && b.Geschrieben+b.NieEingetroffen == b.Quell
	return b, nil
}

// ausgesondertspalten sind die Werte eines INSERT, je Spalte eine Liste.
type ausgesondertspalten struct {
	nummern, titel, signaturen, toepfe, gruende []string
	belegt                                      []*string
	zugaenge, abgaenge                          []*time.Time
	lernmittel                                  []bool
}

// nimm hängt ein Buch an. Der Topf folgt der Regel des Programms (repository.ExemplarTopfSQL): der
// Vermerk am Buch, sonst Land für Lernmittel und Schulträger für den Rest.
func (s *ausgesondertspalten) nimm(a Ausgesondert, vermerke Vermerkzuordnung, bibliothek string) {
	nummer := a.Exemplarnummer
	if ean, ok := EtikettBarcode(nummer, bibliothek); ok {
		nummer = ean
	}
	vermerk, _ := vermerke.zuordnung(a.Vermerk)
	topf := vermerk.Eigentum
	if topf == "" {
		topf = mitteltopf.Schultraeger
		if a.IstLernmittel {
			topf = mitteltopf.Land
		}
	}
	s.nummern, s.titel = append(s.nummern, nummer), append(s.titel, a.Titel)
	s.signaturen, s.gruende = append(s.signaturen, a.Signatur), append(s.gruende, a.Grund)
	s.belegt, s.toepfe = append(s.belegt, uebernahme.Nullbar(vermerk.Eigentum)), append(s.toepfe, topf)
	s.zugaenge, s.abgaenge = append(s.zugaenge, zeitOderNil(a.Zugang)), append(s.abgaenge, zeitOderNil(a.Abgang))
	s.lernmittel = append(s.lernmittel, a.IstLernmittel)
}

// bibliotheksnummer ist die Nummer, die jedes Etikett der Bibliothek trägt, leer, wenn die Exemplare
// verschiedene führen. Die Tabelle Abgang kennt sie nicht.
func (ab *Altbestand) bibliotheksnummer() string {
	nummer := ""
	for _, e := range ab.Exemplare {
		if nummer != "" && e.Bibliotheksnummer != nummer {
			return ""
		}
		nummer = e.Bibliotheksnummer
	}
	return nummer
}
