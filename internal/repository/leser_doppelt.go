package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// „Vielleicht doppelt“ in der Leserdatei: die Paare, die jemand mit „Nicht doppelt“ als zwei
// Menschen bestätigt hat, und die Angaben der Karten. Die Erkennung steht in
// internal/lusd/doppelt.go bei den Signalen der Umbenennungs-Paarung.

// ErrNichtDoppeltUnbekannt meldet, dass einer der beiden Leser nicht (mehr) existiert.
var ErrNichtDoppeltUnbekannt = errors.New("leser für „nicht doppelt“ nicht gefunden")

// NichtDoppeltSchluessel bringt ein Paar in die Schreibweise der Tabelle: die kleinere Kennung
// vorn (chk_leser_nicht_doppelt_reihenfolge). Kleingeschrieben ordnet der Text einer UUID wie
// ihre Bytes, also wie Postgres.
func NichtDoppeltSchluessel(a, b string) (string, string) {
	a, b = strings.ToLower(a), strings.ToLower(b)
	if b < a {
		return b, a
	}
	return a, b
}

// LadeNichtDoppelt liest die bestätigten Paare als Menge mit den Schlüsseln „a|b“ in der
// Schreibweise von NichtDoppeltSchluessel.
func LadeNichtDoppelt(ctx context.Context, q Datenbank) (map[string]bool, error) {
	rows, err := q.Query(ctx, `SELECT leser_id::text, anderer_leser_id::text FROM leser_nicht_doppelt`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	paare := map[string]bool{}
	for rows.Next() {
		var a, b string
		if err := rows.Scan(&a, &b); err != nil {
			return nil, err
		}
		paare[a+"|"+b] = true
	}
	return paare, rows.Err()
}

// MerkeNichtDoppelt hält fest, dass zwei Leser zwei Menschen sind. Ein zweites Mal ändert nichts:
// Zwei Fenster mit derselben Karte schreiben dasselbe Paar.
func MerkeNichtDoppelt(ctx context.Context, q Datenbank, a, b string) error {
	a, b = NichtDoppeltSchluessel(a, b)
	_, err := q.Exec(ctx, `
		INSERT INTO leser_nicht_doppelt (leser_id, anderer_leser_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING`, a, b)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrNichtDoppeltUnbekannt
	}
	return err
}

// kandidatSpalten und scanneKandidaten lesen einen ZusammenfuehrenKandidat, für die Suche im
// Dialog wie für die Karten unter „Vielleicht doppelt“: Beide zeigen dieselbe Zeile
// (ZusammenfuehrenKandidat.svelte). COALESCE auf barcode_id und klasse, weil die Abfragen auf
// `leser` laufen und ein Kollege beides nicht hat; die Felder sind `string`.
const kandidatSpalten = `s.id, COALESCE(s.barcode_id, ''), s.vorname, s.nachname, COALESCE(s.klasse, ''),
		       TO_CHAR(s.geburtsdatum, 'YYYY-MM-DD'),
		       s.ist_abgaenger, s.ist_gesperrt, s.art, COALESCE(s.is_manually_blocked, false),
		       (SELECT count(*) FROM ausleihen a WHERE a.schueler_id = s.id AND a.rueckgabe_am IS NULL)`

func scanneKandidaten(rows pgx.Rows, err error) ([]ZusammenfuehrenKandidat, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ZusammenfuehrenKandidat{}
	for rows.Next() {
		var k ZusammenfuehrenKandidat
		if err := rows.Scan(&k.ID, &k.BarcodeID, &k.Vorname, &k.Nachname, &k.Klasse, &k.Geburtsdatum,
			&k.IstAbgaenger, &k.IstGesperrt, &k.Art, &k.IstVonHandGesperrt, &k.OffeneAusleihen); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// LadeDoppeltKandidaten liest die Angaben der Karten zu den genannten Lesern, die ältesten
// zuerst: Wer länger im Programm steht, hat den Ausweis, den das Kind in der Hand hält, und
// bleibt beim Zusammenführen vorbelegt. Gelöschte und Anonymisierte fehlen.
func LadeDoppeltKandidaten(ctx context.Context, q Datenbank, ids []string) ([]ZusammenfuehrenKandidat, error) {
	rows, err := q.Query(ctx, `SELECT `+kandidatSpalten+`
		FROM leser s
		WHERE s.id = ANY($1::uuid[]) AND s.deleted_at IS NULL AND s.anonymized_at IS NULL
		ORDER BY s.erstellt_am, s.id`, ids)
	return scanneKandidaten(rows, err)
}
