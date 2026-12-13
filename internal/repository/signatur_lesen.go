package repository

import (
	"context"
	"fmt"
)

// SignaturGruppe ist eine Regaladresse mit ihrem Namen und der Zahl ihrer Titel und Exemplare.
type SignaturGruppe struct {
	Signatur  string
	Name      string // leer, wenn niemand einen eingetragen hat
	Titel     int
	Exemplare int
}

// LadeSignaturGruppen liefert die Regaladressen mit Namen und Umfang: die der Titel und die
// angelegten, die noch kein Titel trägt. Gezählt wird der Bestand, also weder ausgesonderte noch
// bestellte Exemplare (SQLExemplarImBestand).
func LadeSignaturGruppen(ctx context.Context, db Datenbank) ([]SignaturGruppe, error) {
	regal := sqlSignaturRegaladresse("t.signatur")
	rows, err := db.Query(ctx, `
			WITH am_titel AS (
				SELECT `+regal+` AS signatur,
				       count(DISTINCT t.id) AS titel,
				       count(e.id) FILTER (WHERE `+SQLExemplarImBestand+`) AS exemplare
				FROM buecher_titel t
				LEFT JOIN buecher_exemplare e ON e.titel_id = t.id
				WHERE COALESCE(btrim(t.signatur), '') <> ''
				GROUP BY `+regal+`
			)
			SELECT signatur, COALESCE(n.name, ''), COALESCE(a.titel, 0), COALESCE(a.exemplare, 0)
			FROM am_titel a FULL JOIN signatur_namen n USING (signatur)
			ORDER BY signatur COLLATE deutsch
		`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	gruppen := []SignaturGruppe{}
	for rows.Next() {
		var g SignaturGruppe
		if err := rows.Scan(&g.Signatur, &g.Name, &g.Titel, &g.Exemplare); err != nil {
			return nil, zeileUnlesbar(err)
		}
		gruppen = append(gruppen, g)
	}
	return gruppen, rows.Err()
}

// SignaturTitel ist ein Titel der Regalansicht mit der Zahl seiner Exemplare im Bestand und der
// davon verliehenen.
type SignaturTitel struct {
	TitelID   string
	Signatur  string
	Titel     string
	Autor     string
	ISBN      string
	CoverURL  string
	Exemplare int
	Verliehen int
}

// LadeTitelUnterSignatur liefert die Titel mit dieser Regaladresse, in der Reihenfolge, in der sie
// stehen, und höchstens limit Zeilen. Eine kürzere Adresse nimmt die längeren nicht mit: „Eng“ und
// „Eng 3“ sind zwei Signaturen, die nur gleich anfangen. nurMitCover lässt Titel ohne gespeichertes
// Cover weg: Die Vorschau am Vorschlagsmenü will zwei Bilder, und ein Drittel der Titel hat keins.
func LadeTitelUnterSignatur(ctx context.Context, db Datenbank, signatur string, limit int, nurMitCover bool) ([]SignaturTitel, error) {
	rows, err := db.Query(ctx, fmt.Sprintf(`
			SELECT t.id::text,
			       btrim(t.signatur),
			       t.titel,
			       COALESCE(t.autor, ''),
			       COALESCE(t.isbn, ''),
			       COALESCE(t.cover_url, ''),
			       count(e.id) FILTER (WHERE %[1]s) AS exemplare,
			       count(e.id) FILTER (
			           WHERE %[1]s
			             AND EXISTS (SELECT 1 FROM ausleihen a
			                         WHERE a.exemplar_id = e.id AND a.rueckgabe_am IS NULL)
			       ) AS verliehen
			FROM buecher_titel t
			LEFT JOIN buecher_exemplare e ON e.titel_id = t.id
			WHERE %[2]s = btrim($1)
			  AND (NOT $3 OR %[3]s)
			GROUP BY t.id, t.signatur, t.titel, t.autor, t.isbn, t.cover_url
			ORDER BY btrim(t.signatur) COLLATE deutsch, t.titel COLLATE deutsch, t.id
			LIMIT $2
		`, SQLExemplarImBestand, sqlSignaturRegaladresse("t.signatur"), sqlHatCover("t.cover_url")), signatur, limit, nurMitCover)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	buecher := []SignaturTitel{}
	for rows.Next() {
		var b SignaturTitel
		if err := rows.Scan(&b.TitelID, &b.Signatur, &b.Titel, &b.Autor, &b.ISBN, &b.CoverURL, &b.Exemplare, &b.Verliehen); err != nil {
			return nil, zeileUnlesbar(err)
		}
		buecher = append(buecher, b)
	}
	return buecher, rows.Err()
}
