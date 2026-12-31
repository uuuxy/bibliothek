package repository

import (
	"context"
	"regexp"

	"github.com/jackc/pgx/v5"
)

// ExemplarNummernBereich sind die Exemplarnummern einer Art von Von bis Bis: Vorsatz „B-“ für die
// Nummern des Programms, leer für die Mediennummern aus der bisherigen Bibliothekssoftware.
type ExemplarNummernBereich struct {
	Vorsatz string
	Von     int64
	Bis     int64
	// Aufgedruckt sind die übernommenen Exemplare im Bereich: der Strichcode ihres alten Etiketts,
	// wie er gespeichert ist, und die Nummer, die darauf gedruckt ist. Zurückrechnen kann sie nur
	// der Aufrufer (altetikett.Dekodiere).
	Aufgedruckt map[string]int64
}

// LadeEtikettenDesFachs liefert die Exemplare eines Fachs, die im Bestand stehen
// (SQLExemplarImBestand), in der Reihenfolge des Regals wie die Liste der Inventur: nach Signatur,
// Titel und Nummer. Höchstens limit Zeilen; ErrZeileUnlesbar wie LadeEtikettenExemplare.
func LadeEtikettenDesFachs(ctx context.Context, db Datenbank, fach string, limit int) ([]EtikettExemplar, error) {
	return ladeEtikettenAuswahl(ctx, db, "", `t.subject = $2`,
		`coalesce(`+sqlExemplarSignatur("e", "t")+`, '') COLLATE deutsch, t.titel COLLATE deutsch, `+sqlNachGedruckterNummer("e.barcode_id"),
		limit, fach)
}

// LadeEtikettenImBereich liefert die Exemplare im Bestand, deren Nummer im Bereich liegt, nach der
// Zahl geordnet. Verglichen wird die Zahl hinter dem Vorsatz: „B-100“ trifft B-00100. Für ein
// übernommenes Exemplar gilt die aufgedruckte Nummer aus bereich.Aufgedruckt, nicht sein Strichcode.
func LadeEtikettenImBereich(ctx context.Context, db Datenbank, bereich ExemplarNummernBereich, limit int) ([]EtikettExemplar, error) {
	strichcodes := make([]string, 0, len(bereich.Aufgedruckt))
	nummern := make([]int64, 0, len(bereich.Aufgedruckt))
	for strichcode, nummer := range bereich.Aufgedruckt {
		strichcodes = append(strichcodes, strichcode)
		nummern = append(nummern, nummer)
	}
	// CASE statt AND: Die Datenbank wertet die Bedingungen in beliebiger Reihenfolge aus, und der
	// Zahlwert einer Nummer anderer Art bräche die Abfrage ab.
	zahl := `coalesce(alt.nummer, CASE WHEN e.barcode_id ~ $2 THEN substr(e.barcode_id, $3)::numeric END)`
	return ladeEtikettenAuswahl(ctx, db,
		`LEFT JOIN unnest($6::text[], $7::bigint[]) AS alt(strichcode, nummer) ON alt.strichcode = e.barcode_id`,
		zahl+` BETWEEN $4 AND $5`, zahl+`, e.barcode_id`, limit,
		`^`+regexp.QuoteMeta(bereich.Vorsatz)+`[0-9]+$`, len(bereich.Vorsatz)+1, bereich.Von, bereich.Bis,
		strichcodes, nummern)
}

// LadeAltsoftwareEtiketten liefert die Nummern der Exemplare, die der Strichcode eines Etiketts aus der
// bisherigen Bibliothekssoftware sein können: dreizehn Ziffern, wie die Übernahme sie schreibt. Ob einer
// es ist, entscheidet der Aufrufer. Ohne die ausgesonderten, die keine Etikettenliste nennt.
func LadeAltsoftwareEtiketten(ctx context.Context, db Datenbank) ([]string, error) {
	rows, err := db.Query(ctx, `SELECT barcode_id FROM buecher_exemplare
		WHERE ist_ausgesondert = false AND barcode_id ~ '^[0-9]{13}$'`)
	if err != nil {
		return nil, err
	}
	strichcodes, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, zeileUnlesbar(err)
	}
	return strichcodes, nil
}

// ladeEtikettenAuswahl liest die Exemplare im Bestand, die bedingung trifft, in der Ordnung
// ordnung; verbund bindet für beide eine weitere Quelle an. Das Limit ist $1, die Argumente
// beginnen bei $2.
func ladeEtikettenAuswahl(ctx context.Context, db Datenbank, verbund, bedingung, ordnung string, limit int, args ...any) ([]EtikettExemplar, error) {
	rows, err := db.Query(ctx, `
		SELECT e.barcode_id, t.titel, coalesce(t.autor, ''), to_char(COALESCE(e.zugang_am, e.erworben_am), 'YYYY-MM-DD'),
		       e.etikett_gedruckt
		FROM buecher_exemplare e
		JOIN buecher_titel t ON t.id = e.titel_id
		`+verbund+`
		WHERE `+SQLExemplarImBestand+` AND `+bedingung+`
		ORDER BY `+ordnung+`
		LIMIT $1`, append([]any{limit}, args...)...)
	if err != nil {
		return nil, err
	}
	return sammleEtikettExemplare(rows)
}
