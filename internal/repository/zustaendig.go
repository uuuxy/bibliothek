package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// Die Bereiche des Bestands, für die ein Konto zuständig sein kann (benutzer.zustaendig,
// Migration 200). Wie in Googles Admin-Konsole sagt die Rolle, was ein Konto darf, und die
// Zuständigkeit, für welchen Teil: Klassensatz-Reservierungen und Meldungen der Lehrkräfte sieht
// und erledigt ein Konto nur aus seinen Bereichen.
const (
	BereichBuecherei  = "buecherei"  // kein Lernmittel: Bibliotheksbücher
	BereichLernmittel = "lernmittel" // Lernmittel bis Jahrgang 10
	BereichOberstufe  = "oberstufe"  // Lernmittel ab Jahrgang 11
)

// Bereiche nennt alle Bereiche in der Reihenfolge der Maske.
var Bereiche = []string{BereichBuecherei, BereichLernmittel, BereichOberstufe}

// ErrNichtZustaendig meldet einen offenen Eintrag, der außerhalb der Bereiche des Kontos liegt;
// er bleibt offen.
var ErrNichtZustaendig = errors.New("das konto ist für den bestand des eintrags nicht zuständig")

// sqlBereichDesTitels ist der Bereich des Titels mit dem Alias titel, NULL für keinen. Er folgt
// aus dem Titel und nicht aus dem Standort: Der ist Freitext aus der bisherigen Bibliothekssoftware und oft leer. Ein
// Lernmittel ohne Jahrgang und eines über beide Stufen gehört zu keinem Bereich; von und bis
// stehen beide oder keiner (chk_jahrgang_spanne).
func sqlBereichDesTitels(titel string) string {
	grenze := strconv.Itoa(lmfLetzterJahrgangMittelstufe)
	return `CASE WHEN NOT ` + titel + `.ist_lernmittel THEN '` + BereichBuecherei + `'
		WHEN ` + titel + `.jahrgang_von > ` + grenze + ` THEN '` + BereichOberstufe + `'
		WHEN ` + titel + `.jahrgang_bis <= ` + grenze + ` THEN '` + BereichLernmittel + `' END`
}

// sqlKontoSiehtTitel ist die Bedingung, dass das Konto mit der ID im Parameter konto einen
// Eintrag zum Titel mit dem Alias titel sieht. Was zu keinem Bereich gehört, sieht jedes Konto,
// damit nichts liegen bleibt, auch einen Eintrag ohne Titel aus dem Katalog (titel aus einem
// LEFT JOIN ohne Treffer). Ein unbekanntes Konto sieht nur das; NULL kommt nie heraus.
func sqlKontoSiehtTitel(titel, konto string) string {
	bereich := "(" + sqlBereichDesTitels(titel) + ")"
	return "COALESCE(" + bereich + " IS NULL OR " + bereich +
		" = ANY ((SELECT zustaendig FROM benutzer WHERE id = NULLIF(" + konto + ", '')::uuid)::text[]), false)"
}

// setzeZustaendig trägt die Bereiche eines eben angelegten Kontos ein. nil lässt die Vorgabe der
// Spalte stehen: „Für alles zuständig“ steht nur dort, auch für die Selbstanmeldung und die
// Übernahme aus der bisherigen Bibliothekssoftware, die kein Feld dafür kennen.
func setzeZustaendig(ctx context.Context, tx pgx.Tx, kontoID string, bereiche []string) error {
	if bereiche == nil {
		return nil
	}
	tag, err := tx.Exec(ctx, `UPDATE benutzer SET zustaendig = $1 WHERE id = $2`, bereiche, kontoID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("das neue Konto %s fehlt beim Eintragen der Zuständigkeit", kontoID)
	}
	return nil
}
