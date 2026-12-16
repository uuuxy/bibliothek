package altsoftware

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"bibliothek/internal/repository"
)

// SignaturBericht ist die Bilanz der Namen der Signaturen.
type SignaturBericht struct {
	Namen       int // Signaturen mit Namen
	Geschrieben int // davon in der Datenbank
	AbgleichOK  bool
}

// signaturname ist eine Untergruppe aus der Systematik der bisherigen Bibliothekssoftware: ein Kürzel, der erste Teil der
// Aufschrift (Sig1), und was es bedeutet.
type signaturname struct{ signatur, name string }

// signaturNamenAus liest die Untergruppen. Ohne Kürzel oder Namen sagt ein Eintrag nichts, und ein
// Trenner gehört in keine Regaladresse.
func signaturNamenAus(untergruppen []map[string]string) []signaturname {
	var namen []signaturname
	for _, u := range untergruppen {
		n := signaturname{strings.TrimSpace(u["KurzBez"]), strings.TrimSpace(u["Untergruppe"])}
		if n.signatur != "" && n.name != "" && !strings.Contains(n.signatur, repository.SignaturTrenner) {
			namen = append(namen, n)
		}
	}
	return namen
}

// ordneSignaturNamen legt jeder Signatur ihren Namen bei. Trägt ein Kürzel zwei Namen, gilt der erste
// Eintrag. Steht es an den Büchern nur in anderer Groß- und Kleinschreibung, gilt die der Bücher; sonst
// stünde dieselbe Signatur zweimal in der Liste.
func ordneSignaturNamen(namen []signaturname, anBuechern []string) map[string]string {
	genau := make(map[string]bool, len(anBuechern))
	klein := make(map[string]string, len(anBuechern))
	for _, s := range slices.Sorted(slices.Values(anBuechern)) {
		genau[s] = true
		klein[strings.ToLower(s)] = cmp.Or(klein[strings.ToLower(s)], s)
	}
	geordnet := map[string]string{}
	nimm := func(signatur, name string) { geordnet[signatur] = cmp.Or(geordnet[signatur], name) }
	// Erst die Kürzel, die genau so an Büchern stehen: Ein anders geschriebenes verdrängt sie nicht.
	for _, n := range namen {
		if genau[n.signatur] {
			nimm(n.signatur, n.name)
		}
	}
	for _, n := range namen {
		if !genau[n.signatur] {
			nimm(cmp.Or(klein[strings.ToLower(n.signatur)], n.signatur), n.name)
		}
	}
	return geordnet
}

// schreibeSignaturNamen überträgt die Namen der Signaturen. Ein Paket ohne die Systematik der bisherigen Bibliothekssoftware hat keine.
func (s *schreiber) schreibeSignaturNamen(ctx context.Context, ab *Altbestand) (SignaturBericht, error) {
	b := SignaturBericht{AbgleichOK: true}
	const datei = "systematik_ug.csv"
	if ab.quelle == nil || !istVorhanden(ab.quelle, datei) {
		return b, nil
	}
	quelle, err := ab.quelle.Open(datei)
	if err != nil {
		return b, fmt.Errorf("konnte die Systematik nicht lesen: %w", err)
	}
	defer func() { _ = quelle.Close() }() //nolint:errcheck
	untergruppen, err := leseTabelle(quelle)
	if err != nil {
		return b, fmt.Errorf("konnte die Systematik nicht lesen: %w", err)
	}
	anBuechern := make([]string, 0, len(ab.Signaturen))
	for _, signatur := range ab.Signaturen {
		anBuechern = append(anBuechern, repository.SignaturZeilen(signatur)[0])
	}
	namen := ordneSignaturNamen(signaturNamenAus(untergruppen), anBuechern)
	b.Namen = len(namen)
	for _, signatur := range slices.Sorted(maps.Keys(namen)) {
		tag, err := s.db.Exec(ctx, `INSERT INTO signatur_namen (signatur, name) VALUES ($1, $2)
			ON CONFLICT (signatur) DO UPDATE SET name = excluded.name`, signatur, namen[signatur])
		if err != nil {
			return b, fmt.Errorf("name der Signatur %q: %w", signatur, err)
		}
		b.Geschrieben += int(tag.RowsAffected())
	}
	b.AbgleichOK = b.Geschrieben == b.Namen
	return b, nil
}
