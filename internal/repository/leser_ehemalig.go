package repository

import (
	"context"
	"errors"
	"fmt"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/leserart"

	"github.com/jackc/pgx/v5"
)

// ErrSchuelerNichtVonHandEhemalig weist einen Schüler ab: Unter „Ehemalige“ setzen ihn der
// LUSD-Import und die Versetzung, mit Sperre und Karenz.
var ErrSchuelerNichtVonHandEhemalig = errors.New("ein schüler wird nicht von hand als ehemalig markiert")

// EhemaligAenderung markiert einen Kollegen als ehemalig oder setzt ihn wieder aktiv.
type EhemaligAenderung struct {
	LeserID  string
	Ehemalig bool
	// Abgangsjahr gilt nur beim Markieren; wer wieder aktiv ist, hat keins.
	Abgangsjahr int
	// PruefeKonto entscheidet über das Konto an der Zeile wie beim Löschen
	// (LegeLeserInPapierkorb). Sein Fehler bricht ab, ohne etwas zu ändern.
	PruefeKonto func(KontoDerLeserzeile) error
}

// EhemaligErgebnis ist der Stand des Lesers nach SetzeEhemalig.
type EhemaligErgebnis struct {
	// Geaendert ist falsch, wenn der Leser schon so stand; dann ist nichts geschrieben.
	Geaendert bool
	// Abgangsjahr ist 0, wenn der Leser aktiv ist.
	Abgangsjahr int
	// Konto ist das Konto, das mitgegangen ist; nil heißt, keins hat gewechselt.
	Konto *GeschaltetesKonto
}

// GeschaltetesKonto ist ein Konto, das der Abgang seiner Person geschlossen oder ihre Rückkehr
// wieder geöffnet hat.
type GeschaltetesKonto struct {
	ID    string
	Stand KontoStand
}

// SetzeEhemalig markiert einen Kollegen in der Transaktion des Rufers als ehemalig oder setzt ihn
// wieder aktiv; sein Konto folgt (schalteKontoMitAbgang). Steht der Leser schon so, ändert es
// nichts: Eine Akte, die an einem zweiten Platz noch offen ist, überschriebe sonst das berichtigte
// Abgangsjahr.
func SetzeEhemalig(ctx context.Context, tx pgx.Tx, a EhemaligAenderung) (EhemaligErgebnis, error) {
	var erg EhemaligErgebnis
	var art string
	var ehemalig bool
	err := tx.QueryRow(ctx, `
		SELECT art, ist_abgaenger, coalesce(abgaenger_jahr, 0)
		FROM leser WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, a.LeserID,
	).Scan(&art, &ehemalig, &erg.Abgangsjahr)
	if errors.Is(err, pgx.ErrNoRows) {
		return erg, ErrLeserNichtGefunden
	}
	if err != nil {
		return erg, fmt.Errorf("leser zum markieren lesen: %w", err)
	}
	if leserart.IstSchueler(art) {
		return erg, ErrSchuelerNichtVonHandEhemalig
	}
	if ehemalig == a.Ehemalig {
		return erg, nil
	}
	if err := pruefeKontenDerLeserzeilen(ctx, tx, a.PruefeKonto, a.LeserID); err != nil {
		return erg, err
	}

	if err := tx.QueryRow(ctx, `
		UPDATE leser
		SET ist_abgaenger = $2,
		    abgaenger_jahr = CASE WHEN $2 THEN $3::integer END,
		    abgaenger_seit = CASE WHEN $2 THEN CURRENT_TIMESTAMP END,
		    aktualisiert_am = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING coalesce(abgaenger_jahr, 0)`, a.LeserID, a.Ehemalig, a.Abgangsjahr,
	).Scan(&erg.Abgangsjahr); err != nil {
		return erg, fmt.Errorf("leser als ehemalig markieren: %w", err)
	}
	erg.Geaendert = true
	erg.Konto, err = schalteKontoMitAbgang(ctx, tx, a.LeserID, a.Ehemalig)
	return erg, err
}

// schalteKontoMitAbgang lässt das Konto einer Leserzeile dem Abgang folgen: Wer geht, meldet sich
// nicht mehr an, und seine offenen Sitzungen enden. Wer zurück ist, kommt wieder hinein, wenn der
// Abgang das Konto geschlossen hatte (benutzer.mit_abgang_deaktiviert); eines, das schon vorher
// inaktiv war, bleibt zu. nil heißt, kein Konto hat gewechselt; an einer Leserzeile hängt höchstens
// eines (uniq_benutzer_leser).
func schalteKontoMitAbgang(ctx context.Context, tx pgx.Tx, leserID string, ehemalig bool) (*GeschaltetesKonto, error) {
	var kontoID string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM benutzer
		WHERE leser_id = $1 AND CASE WHEN $2 THEN aktiv ELSE mit_abgang_deaktiviert END
		FOR UPDATE`, leserID, ehemalig).Scan(&kontoID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("konto der leserzeile lesen: %w", err)
	}
	aktiv := !ehemalig
	stand, err := aendereKonto(ctx, tx, KontoAenderung{ID: kontoID, Aktiv: &aktiv, MitAbgang: true})
	if err != nil {
		return nil, fmt.Errorf("konto mit dem abgang umschalten: %w", err)
	}
	return &GeschaltetesKonto{ID: kontoID, Stand: stand}, nil
}

// IstLeserEhemalig sagt, ob ein Leser die Schule verlassen hat; ErrLeserNichtGefunden, wenn es ihn
// nicht gibt.
func IstLeserEhemalig(ctx context.Context, pool db.Pool, leserID string) (bool, error) {
	var ehemalig bool
	err := pool.QueryRow(ctx, `SELECT ist_abgaenger FROM leser WHERE id = $1`, leserID).Scan(&ehemalig)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrLeserNichtGefunden
	}
	return ehemalig, err
}
