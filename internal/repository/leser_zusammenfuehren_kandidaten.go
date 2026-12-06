package repository

import (
	"context"

	"bibliothek/internal/db"
)

// ZusammenfuehrenKandidat ist ein Treffer der Kandidatensuche: bewusst auch Abgänger und
// Gesperrte, denn genau die sucht man beim Zusammenführen — die Aktivliste der
// Schülerdatei blendet sie aus.
type ZusammenfuehrenKandidat struct {
	ID           string  `json:"id"`
	BarcodeID    string  `json:"barcode_id"`
	Vorname      string  `json:"vorname"`
	Nachname     string  `json:"nachname"`
	Klasse       string  `json:"klasse"`
	Geburtsdatum *string `json:"geburtsdatum,omitempty"`
	IstAbgaenger bool    `json:"ist_abgaenger"`
	IstGesperrt  bool    `json:"ist_gesperrt"`
	// Art und Sperre von Hand braucht der Vermerk „gesperrt“: Er folgt derselben Regel wie die
	// Theke (sperrStatus.ausleiheGesperrt), die einen Kollegen nie sperrt.
	Art                string `json:"art"`
	IstVonHandGesperrt bool   `json:"is_manually_blocked"`
	OffeneAusleihen    int64  `json:"offene_buecher"`
}

// FindeZusammenfuehrenKandidaten sucht mit denselben Bausteinen wie Theke und
// Schülerdatei (suchnorm, Tokens) über alle nicht gelöschten, nicht anonymisierten
// Schüler — außer dem Datensatz, von dem aus gesucht wird.
func FindeZusammenfuehrenKandidaten(ctx context.Context, pool db.Pool, ausserID, suche string, limit int) ([]ZusammenfuehrenKandidat, error) {
	tokens := suchTokens(suche)
	if len(tokens) == 0 {
		return []ZusammenfuehrenKandidat{}, nil
	}
	// Die Spalten (kandidatSpalten) laufen auf `leser` statt auf der Sicht `schueler`; warum
	// COALESCE dort Pflicht ist, steht an ihnen.
	//
	// Der Seitenvergleich unten hält dieselbe Grenze wie FuehreLeserZusammen: Wer von einem
	// Schüler aus sucht, bekommt Schüler; wer von einem Kollegen aus sucht, Kollegen. Sonst
	// böte die Liste an, was das Zusammenführen danach ablehnt.
	rows, err := pool.Query(ctx, leserSuchCTE+`
		SELECT `+kandidatSpalten+`
		FROM leser s
		WHERE s.deleted_at IS NULL AND s.anonymized_at IS NULL AND s.id <> $4
		  AND (s.art = 'schueler') = ((SELECT art FROM leser WHERE id = $4) = 'schueler')
		  AND `+leserSuchBedingung(true)+`
		ORDER BY `+leserSuchRang+`, `+sqlNamenfolge+`
		LIMIT $3`, tokens, tokens[0], limit, ausserID)
	return scanneKandidaten(rows, err)
}
