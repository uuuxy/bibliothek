package repository

import (
	"context"
	"fmt"
)

// Die Felder, die der Abgleich der Angaben ergänzt, gelten als leer nach diesen Bedingungen:
// beim Auswählen und noch einmal beim Schreiben, weil ein Feld dazwischen von Hand gefüllt sein kann.
// Autor und Verlag stehen ohne Leerraum am Rand in der Datenbank (titeltext_normalform); Reihe und
// Sprache sind dort leer NULL.
const (
	sqlAutorLeer   = `COALESCE(autor, '') = ''`
	sqlVerlagLeer  = `COALESCE(verlag, '') = ''`
	sqlJahrLeer    = `COALESCE(erscheinungsjahr, 0) = 0`
	sqlReiheLeer   = `reihe IS NULL`
	sqlSpracheLeer = `sprache IS NULL`
)

// angabenAbgleichAuswahl wählt die Titel, deren Angaben der Abgleich aus der DNB ergänzen kann:
// Autor, Verlag, Jahr oder Sprache fehlt, und zu ihrer ISBN hat die DNB noch nicht geantwortet. Nach
// einer berichtigten ISBN kommt ein Titel so von selbst wieder dran. Eine fehlende Reihe allein ist kein
// Grund zu fragen: Die meisten Titel gehören zu keiner.
const angabenAbgleichAuswahl = `
		SELECT id, isbn FROM buecher_titel
		WHERE isbn IS NOT NULL AND isbn <> ''
		  AND isbn IS DISTINCT FROM angaben_abgleich_isbn
		  AND (` + sqlAutorLeer + ` OR ` + sqlVerlagLeer + ` OR ` + sqlJahrLeer + ` OR ` + sqlSpracheLeer + `)`

// TitelAngaben sind die Angaben der DNB zu einem Titel, die der Abgleich in leere Felder einträgt.
// Leer und nil heißen: Die DNB nennt nichts.
type TitelAngaben struct {
	Autor            string
	Verlag           string
	Erscheinungsjahr *int
	Reihe            string
	Sprache          string
}

// LadeTitelFuerAngabenAbgleich liest die Titel aus angabenAbgleichAuswahl.
func LadeTitelFuerAngabenAbgleich(ctx context.Context, db Datenbank) ([]TitelMitISBN, error) {
	return ladeTitelMitISBN(ctx, db, angabenAbgleichAuswahl)
}

// ErgaenzeLeereAngaben trägt die Angaben der DNB in die leeren Felder des Titels ein und vermerkt,
// dass die DNB zu seiner ISBN geantwortet hat; ein Feld mit eigenem Eintrag bleibt, wie es ist.
// Beides nur, solange der Titel die ISBN trägt, nach der gefragt wurde: Zwischen Auswahl und
// Schreiben liegt die Laufzeit des Abgleichs. true heißt, ein Feld ist ergänzt.
func ErgaenzeLeereAngaben(ctx context.Context, db Datenbank, titelID, isbn string, angaben TitelAngaben) (bool, error) {
	tag, err := db.Exec(ctx, `
		UPDATE buecher_titel SET
		    autor = CASE WHEN `+sqlAutorLeer+` AND $3::text <> '' THEN $3::text ELSE autor END,
		    verlag = CASE WHEN `+sqlVerlagLeer+` AND $4::text <> '' THEN $4::text ELSE verlag END,
		    erscheinungsjahr = CASE WHEN `+sqlJahrLeer+` AND $5::int IS NOT NULL THEN $5::int ELSE erscheinungsjahr END,
		    reihe = CASE WHEN `+sqlReiheLeer+` AND $6::text <> '' THEN $6::text ELSE reihe END,
		    sprache = CASE WHEN `+sqlSpracheLeer+` AND $7::text <> '' THEN $7::text ELSE sprache END,
		    aktualisiert_am = CURRENT_TIMESTAMP
		WHERE id = $1 AND isbn = $2
		  AND (   `+sqlAutorLeer+` AND $3::text <> ''
		       OR `+sqlVerlagLeer+` AND $4::text <> ''
		       OR `+sqlJahrLeer+` AND $5::int IS NOT NULL
		       OR `+sqlReiheLeer+` AND $6::text <> ''
		       OR `+sqlSpracheLeer+` AND $7::text <> '')`,
		titelID, isbn, angaben.Autor, angaben.Verlag, angaben.Erscheinungsjahr, angaben.Reihe, angaben.Sprache)
	if err != nil {
		return false, fmt.Errorf("angaben ergänzen: %w", err)
	}
	return tag.RowsAffected() > 0, VermerkeAngabenAbgleich(ctx, db, titelID, isbn)
}

// VermerkeAngabenAbgleich hält fest, dass die DNB zur ISBN des Titels geantwortet hat, solange er
// sie noch trägt; der Abgleich fragt ihn dann erst nach einer neuen ISBN wieder.
func VermerkeAngabenAbgleich(ctx context.Context, db Datenbank, titelID, isbn string) error {
	if _, err := db.Exec(ctx, `UPDATE buecher_titel SET angaben_abgleich_isbn = isbn WHERE id = $1 AND isbn = $2`, titelID, isbn); err != nil {
		return fmt.Errorf("abgleich der angaben vermerken: %w", err)
	}
	return nil
}
