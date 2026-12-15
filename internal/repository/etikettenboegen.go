package repository

import (
	"context"
	"fmt"
)

// Etikettenbogen ist der Stand eines Bogenformats: das Feld, auf dem der nächste Druck beginnt,
// und die zuletzt gedruckte Schriftgröße der Signatur. Eine 0 heißt „noch keiner“. Der Stand liegt
// am Server, damit jeder Arbeitsplatz denselben sieht, auch einer, der den Bogen nicht angefangen
// hat.
type Etikettenbogen struct {
	NaechstesFeld   int     `json:"naechstesFeld,omitempty"`
	SignaturSchrift float64 `json:"signaturSchrift,omitempty"`
}

// LadeEtikettenboegen liest den Stand je Format; ein Format ohne Eintrag fehlt in der Zuordnung.
func LadeEtikettenboegen(ctx context.Context, db Datenbank) (map[string]Etikettenbogen, error) {
	rows, err := db.Query(ctx,
		`SELECT format_id, naechstes_feld, COALESCE(signatur_schrift, 0) FROM etikettenboegen`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	boegen := map[string]Etikettenbogen{}
	for rows.Next() {
		var formatID string
		var bogen Etikettenbogen
		if err := rows.Scan(&formatID, &bogen.NaechstesFeld, &bogen.SignaturSchrift); err != nil {
			return nil, err
		}
		boegen[formatID] = bogen
	}
	return boegen, rows.Err()
}

// SchreibeEtikettenbogen setzt für ein Format das nächste Feld und, wenn bogen eine trägt, die
// Schriftgröße der Signatur; ohne sie bleibt die gespeicherte stehen.
func SchreibeEtikettenbogen(ctx context.Context, db Datenbank, formatID string, bogen Etikettenbogen) error {
	tag, err := db.Exec(ctx, `
		INSERT INTO etikettenboegen (format_id, naechstes_feld, signatur_schrift)
		VALUES ($1, $2, NULLIF($3::float8, 0))
		ON CONFLICT (format_id) DO UPDATE SET
			naechstes_feld = EXCLUDED.naechstes_feld,
			signatur_schrift = COALESCE(EXCLUDED.signatur_schrift, etikettenboegen.signatur_schrift),
			aktualisiert_am = now()`,
		formatID, bogen.NaechstesFeld, bogen.SignaturSchrift)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("etikettenboegen: %d zeilen geschrieben statt einer", tag.RowsAffected())
	}
	return nil
}
