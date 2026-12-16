package repository

import (
	"context"
	"regexp"
)

// ExemplarNummernBereich sind die Exemplarnummern einer Art von Von bis Bis: Vorsatz „B-“ für die
// Nummern des Programms, leer für die Mediennummern aus der bisherigen Bibliothekssoftware.
type ExemplarNummernBereich struct {
	Vorsatz string
	Von     int64
	Bis     int64
}

// LadeEtikettenDesFachs liefert die Exemplare eines Fachs, die im Bestand stehen
// (SQLExemplarImBestand), in der Reihenfolge des Regals wie die Liste der Inventur: nach Signatur,
// Titel und Nummer. Höchstens limit Zeilen; ErrZeileUnlesbar wie LadeEtikettenExemplare.
func LadeEtikettenDesFachs(ctx context.Context, db Datenbank, fach string, limit int) ([]EtikettExemplar, error) {
	return ladeEtikettenAuswahl(ctx, db, `t.subject = $2`,
		`coalesce(`+sqlExemplarSignatur("e", "t")+`, '') COLLATE deutsch, t.titel COLLATE deutsch, e.barcode_id`,
		limit, fach)
}

// LadeEtikettenImBereich liefert die Exemplare im Bestand, deren Nummer im Bereich liegt, nach der
// Zahl geordnet. Verglichen wird die Zahl hinter dem Vorsatz: „B-100“ trifft B-00100.
func LadeEtikettenImBereich(ctx context.Context, db Datenbank, bereich ExemplarNummernBereich, limit int) ([]EtikettExemplar, error) {
	// CASE statt AND: Die Datenbank wertet die Bedingungen in beliebiger Reihenfolge aus, und der
	// Zahlwert einer Nummer anderer Art bräche die Abfrage ab.
	zahl := `(CASE WHEN e.barcode_id ~ $2 THEN substr(e.barcode_id, $3)::numeric END)`
	return ladeEtikettenAuswahl(ctx, db, zahl+` BETWEEN $4 AND $5`, zahl+`, e.barcode_id`, limit,
		`^`+regexp.QuoteMeta(bereich.Vorsatz)+`[0-9]+$`, len(bereich.Vorsatz)+1, bereich.Von, bereich.Bis)
}

// ladeEtikettenAuswahl liest die Exemplare im Bestand, die bedingung trifft, in der Ordnung
// ordnung. Das Limit ist $1, die Argumente beginnen bei $2.
func ladeEtikettenAuswahl(ctx context.Context, db Datenbank, bedingung, ordnung string, limit int, args ...any) ([]EtikettExemplar, error) {
	rows, err := db.Query(ctx, `
		SELECT e.barcode_id, t.titel, coalesce(t.autor, ''), to_char(COALESCE(e.zugang_am, e.erworben_am), 'YYYY-MM-DD'),
		       e.etikett_gedruckt
		FROM buecher_exemplare e
		JOIN buecher_titel t ON t.id = e.titel_id
		WHERE `+SQLExemplarImBestand+` AND `+bedingung+`
		ORDER BY `+ordnung+`
		LIMIT $1`, append([]any{limit}, args...)...)
	if err != nil {
		return nil, err
	}
	return sammleEtikettExemplare(rows)
}
