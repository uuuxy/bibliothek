package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// KatalogTreffer ist ein Titel in der Trefferliste eines Katalogs für Leser: Titelangaben,
// Zählwerte und der nächste Rückgabetag, keine Personendaten.
type KatalogTreffer struct {
	ID, Titel, Autor, ISBN, CoverURL string
	Reihe                            string
	// Sprache ist leer, wenn das Buch nur deutsch ist oder die Sprache unbekannt.
	Sprache                      string
	Verfuegbar, Gesamt, ImZulauf int
	Verliehen                    int
	// Erwartbar zählt die Exemplare, auf die sich warten lässt (sqlExemplarErwartbar).
	Erwartbar int
	// ZurueckBis ist der nächste Rückgabetag eines verliehenen Exemplars (sqlFilterZurueckBis).
	ZurueckBis *time.Time
}

// KatalogSuche ist eine Anfrage an FindeImKatalog.
type KatalogSuche struct {
	// Sichtbar ist das Prädikat über buecher_titel als `bt`, das festlegt, welche Titel der
	// Katalog zeigt: OeffentlichSichtbar("bt") ohne Anmeldung, SQLKollegiumSichtbar("bt") in
	// „Mein Portal".
	Sichtbar     string
	Suchtext     string
	SchlagwortID string
	// TitelIDs beschränkt auf diese Titel und ordnet sie in ihrer Reihenfolge.
	TitelIDs []string
	Grenze   int
}

// SQLKollegiumSichtbar ist das Prädikat des Katalogs in „Mein Portal": jeder Titel mit einem
// Exemplar, das nicht ausgesondert ist — im Regal, verliehen oder bestellt. Lernmittel
// gehören dazu: Das Kollegium reserviert dort die Klassensätze, und ohne sie fände die
// Suche das Biologiebuch der 8 nicht, das im Bestand steht.
func SQLKollegiumSichtbar(titelAlias string) string {
	return sqlTitelHatExemplar(titelAlias)
}

// FindeImKatalog liefert die Titel eines Katalogs in der Ordnung der Ausleihe
// (sqlTitelanfangZuerst), höchstens s.Grenze, und die Zahl aller Treffer vor der Kappung. Ohne
// Suchtext, ohne Schlagwort und ohne Titel ist die Antwort leer.
//
// Der öffentliche Katalog und der des Kollegiums suchen über diese eine Abfrage und
// unterscheiden sich allein in s.Sichtbar. Von den Ausleihen liest sie nur, ob eine läuft und bis
// wann; kein Leser erreicht die Antwort.
//
// Der Suchtext geht durch die Titelsuche des Programms (sqlTitelTrifft).
func FindeImKatalog(ctx context.Context, q Datenbank, s KatalogSuche) ([]KatalogTreffer, int, error) {
	s.Suchtext = strings.TrimSpace(s.Suchtext)
	if s.Suchtext == "" && s.SchlagwortID == "" && len(s.TitelIDs) == 0 {
		return []KatalogTreffer{}, 0, nil
	}
	bedingungen := []string{s.Sichtbar}
	// $1 trägt die Wörter für die Ordnung. Ohne Suchtext, nur mit einem Schlagwort, sind es keine,
	// und es bleibt die Ordnung nach dem Titel.
	args := []any{suchwoerter(s.Suchtext)}
	woerterSQL, ordnung := sqlTitelanfangZuerst("bt", "$1")
	if s.Suchtext != "" {
		trifft, suchArgs := sqlTitelTrifft("bt", s.Suchtext, 2)
		args = append(args, suchArgs...)
		bedingungen = append(bedingungen, trifft)
	}
	if s.SchlagwortID != "" {
		args = append(args, s.SchlagwortID)
		bedingungen = append(bedingungen, sqlTitelMitSchlagwort("bt", fmt.Sprintf("$%d", len(args))))
	}
	if len(s.TitelIDs) > 0 {
		args = append(args, s.TitelIDs)
		bedingungen = append(bedingungen, fmt.Sprintf("bt.id = ANY($%d::uuid[])", len(args)))
		ordnung = fmt.Sprintf("array_position($%d::uuid[], bt.id)", len(args))
	}

	// Die Bausteine gehen über %s hinein: Ein '%' darin wäre als Formatstring ein Verb.
	rows, err := q.Query(ctx, fmt.Sprintf(`
		WITH %s
		SELECT bt.id, bt.titel, COALESCE(bt.autor, ''), COALESCE(bt.isbn, ''),
		       COALESCE(bt.cover_url, ''), COALESCE(bt.reihe, ''),
		       CASE WHEN fremdsprachen(bt.sprache) <> '' THEN bt.sprache ELSE '' END,
		       `+sqlFilterVerfuegbar+` AS verfuegbar,
		       COUNT(e.id) FILTER (WHERE %s) AS gesamt,
		       %s AS im_zulauf,
		       `+sqlFilterVerliehen+` AS verliehen,
		       COUNT(e.id) FILTER (WHERE `+sqlExemplarErwartbar+`) AS erwartbar,
		       `+sqlFilterZurueckBis+` AS zurueck_bis,
		       count(*) OVER () AS treffer
		FROM buecher_titel bt
		LEFT JOIN buecher_exemplare e ON e.titel_id = bt.id
		LEFT JOIN ausleihen a ON a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
		WHERE %s
		GROUP BY bt.id, bt.titel, bt.autor, bt.isbn, bt.cover_url, bt.reihe, bt.sprache
		ORDER BY %s
		LIMIT %d`,
		woerterSQL, SQLExemplarImBestand, sqlFilterImZulauf, strings.Join(bedingungen, " AND "), ordnung, s.Grenze), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("katalog durchsuchen: %w", err)
	}
	defer rows.Close()

	treffer := make([]KatalogTreffer, 0)
	gesamt := 0
	for rows.Next() {
		var t KatalogTreffer
		if err := rows.Scan(&t.ID, &t.Titel, &t.Autor, &t.ISBN, &t.CoverURL, &t.Reihe, &t.Sprache,
			&t.Verfuegbar, &t.Gesamt, &t.ImZulauf, &t.Verliehen, &t.Erwartbar, &t.ZurueckBis, &gesamt); err != nil {
			return nil, 0, fmt.Errorf("katalogtreffer lesen: %w", err)
		}
		treffer = append(treffer, t)
	}
	// Ein Abbruch mitten in der Liste ist ein Fehler: Ein Teil der Treffer sähe aus wie alle.
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("katalogtreffer lesen: %w", err)
	}
	return treffer, gesamt, nil
}

// LadeSchlagwortFilterImKatalog liefert die Wörter, die die Pflegeseite als Filter markiert hat
// (ist_filter), alphabetisch — aber nur die, zu denen der Katalog mit dem Prädikat sichtbar
// (über buecher_titel als `bt`) mindestens einen Titel zeigt. Ein Filter, der nichts
// findet, stünde sonst als Sackgasse über der Suche.
//
// Die Abfrage geht vom Wort zu seinen Titeln, nicht umgekehrt: Eine Bedingung je Wort über
// alle Titel lief an 13.000 Titeln und 20 Filterwörtern 353 ms, diese Form 4 ms.
func LadeSchlagwortFilterImKatalog(ctx context.Context, q Datenbank, sichtbar string) ([]SchlagwortFilter, error) {
	rows, err := q.Query(ctx, `
		SELECT f.id::text, f.wort
		FROM schlagworte f
		WHERE f.id IN (
		      SELECT sw.id FROM `+sqlWortZumTitel+`
		      JOIN buecher_titel bt ON bt.id = tsw.titel_id
		      WHERE sw.ist_filter AND `+sichtbar+`)
		ORDER BY lower(f.wort) COLLATE deutsch`)
	if err != nil {
		return nil, fmt.Errorf("schlagwort-filter lesen: %w", err)
	}
	filter, err := pgx.CollectRows(rows, pgx.RowToStructByPos[SchlagwortFilter])
	if err != nil {
		return nil, fmt.Errorf("schlagwort-filter lesen: %w", err)
	}
	return filter, nil
}
