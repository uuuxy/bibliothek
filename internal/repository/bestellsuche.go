package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// BestellsucheTreffer ist ein Titel des eigenen Katalogs in der Bestellsuche.
type BestellsucheTreffer struct {
	ID            string
	Titel         string
	Autor         string
	ISBN          string
	Verlag        string
	CoverURL      string
	Signatur      string
	IstLernmittel bool
	// Bestand zählt die Exemplare, die nicht ausgesondert sind, auch die bestellten.
	Bestand int
	// NieBestellt: Der Titel hat kein Exemplar, auch kein ausgesondertes, und liegt nicht im Warenkorb.
	// Ob er ein Lernmittel ist, hat dann noch niemand entschieden.
	NieBestellt bool
}

// FindeTitelZumBestellen durchsucht den eigenen Katalog mit der Titelsuche des Programms
// (sqlTitelTrifft) und liefert höchstens 50 Treffer; vorn steht, was der Volltext am besten
// trifft, bei gleichem Rang wie in jeder Trefferliste, wessen Titel mit den Wörtern beginnt
// (sqlTitelanfangZuerst). Anders als die Suche der Theke nennt sie auch einen Titel ohne
// Exemplar: Der lässt sich bestellen.
func FindeTitelZumBestellen(ctx context.Context, db Datenbank, suchtext string) ([]BestellsucheTreffer, error) {
	// $1 trägt den Suchtext für den Rang des Volltexts, $2 die Wörter für den Titelanfang, die
	// Bedingung folgt ab $3.
	woerterSQL, ordnung := sqlTitelanfangZuerst("t", "$2")
	_, ordnungMT := sqlTitelanfangZuerst("mt", "$2")
	trifft, args := sqlTitelTrifft("t", suchtext, 3)
	rows, err := db.Query(ctx, `
		WITH `+woerterSQL+`, matched_titels AS (
			SELECT t.id, t.titel, t.autor, t.isbn, t.verlag, t.cover_url, t.signatur, t.ist_lernmittel, t.search_vector, t.suchtext
			FROM buecher_titel t
			WHERE `+trifft+`
			ORDER BY ts_rank(t.search_vector, plainto_tsquery('german', $1)) DESC, `+ordnung+`
			LIMIT 50
		)
		SELECT mt.id, mt.titel, coalesce(mt.autor, ''), coalesce(mt.isbn, ''), coalesce(mt.verlag, ''),
		       `+sqlCoverOderDNB("mt")+`,
		       coalesce(mt.signatur, ''), mt.ist_lernmittel,
		       COALESCE(e.current_stock, 0),
		       NOT EXISTS (SELECT 1 FROM buecher_exemplare x WHERE x.titel_id = mt.id)
		         AND NOT EXISTS (SELECT 1 FROM warenkorb w WHERE w.titel_id = mt.id)
		FROM matched_titels mt
		LEFT JOIN LATERAL (
			SELECT COUNT(id)::int AS current_stock
			FROM buecher_exemplare
			WHERE titel_id = mt.id AND ist_ausgesondert = false
		) e ON true
		ORDER BY ts_rank(mt.search_vector, plainto_tsquery('german', $1)) DESC, `+ordnungMT+`
	`, append([]any{TiteltextNormalform(suchtext), suchwoerter(suchtext)}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var treffer []BestellsucheTreffer
	for rows.Next() {
		var t BestellsucheTreffer
		if err := rows.Scan(&t.ID, &t.Titel, &t.Autor, &t.ISBN, &t.Verlag, &t.CoverURL, &t.Signatur, &t.IstLernmittel, &t.Bestand, &t.NieBestellt); err != nil {
			return nil, err
		}
		treffer = append(treffer, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return treffer, nil
}

// FindeISBNsImKatalog liefert von den genannten ISBNs die, die ein Titel trägt. Beide Seiten stehen
// in der Normalform: Der Aufrufer reicht sie so (isbnutil.Normalform), die Spalte geht durch
// isbn_normalform, weil eine Altzeile ihre ISBN noch in anderer Schreibweise tragen kann.
func FindeISBNsImKatalog(ctx context.Context, db Datenbank, isbns []string) (map[string]struct{}, error) {
	vorhanden := make(map[string]struct{})
	if len(isbns) == 0 {
		return vorhanden, nil
	}
	rows, err := db.Query(ctx, "SELECT isbn_normalform(isbn) FROM buecher_titel WHERE isbn_normalform(isbn) = ANY($1)", isbns)
	if err != nil {
		return nil, err
	}
	gefunden, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	for _, isbn := range gefunden {
		vorhanden[isbn] = struct{}{}
	}
	return vorhanden, nil
}
