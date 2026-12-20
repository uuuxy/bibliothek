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

// LadeSignaturGruppen liefert die Regaladressen mit Namen und Umfang: die der Titel, die eigenen der
// Exemplare und die angelegten, die noch kein Buch trägt. Ein Titel zählt unter seiner Signatur und
// unter jeder, die eines seiner Exemplare trägt; ein Exemplar unter seiner (sqlExemplarSignatur).
// Gezählt wird der Bestand, also weder ausgesonderte noch bestellte Exemplare (SQLExemplarImBestand).
// Ein ausgesondertes Exemplar trägt keine Signatur mehr, wie in LadeExemplarStandorte; ein bestelltes
// steht schon unter seiner, wie in der Suche.
func LadeSignaturGruppen(ctx context.Context, db Datenbank) ([]SignaturGruppe, error) {
	rows, err := db.Query(ctx, `
			WITH stellen AS (
				SELECT t.id AS titel_id, NULL::uuid AS exemplar_id, false AS im_bestand,
				       `+sqlSignaturRegaladresse("t.signatur")+` AS signatur
				FROM buecher_titel t
				UNION ALL
				SELECT e.titel_id, e.id, (`+SQLExemplarImBestand+`),
				       `+sqlSignaturRegaladresse(sqlExemplarSignatur("e", "t"))+`
				FROM buecher_exemplare e
				JOIN buecher_titel t ON t.id = e.titel_id
				WHERE e.ist_ausgesondert = false
			), am_buch AS (
				SELECT signatur, count(DISTINCT titel_id) AS titel,
				       count(exemplar_id) FILTER (WHERE im_bestand) AS exemplare
				FROM stellen
				WHERE signatur <> ''
				GROUP BY signatur
			)
			SELECT signatur, COALESCE(n.name, ''), COALESCE(a.titel, 0), COALESCE(a.exemplare, 0)
			FROM am_buch a FULL JOIN signatur_namen n USING (signatur)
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

// regalSpalten sind die Spalten, nach denen die Regalansicht ordnet. Am Server und nicht im
// Browser: Die Liste ist bei 500 Zeilen gekappt, und geordnet wird vor der Kappung. Die beiden
// Zahlen fehlen, weil die Tabelle mit fünf Pfeilen bei 1280 px nicht neben die Liste passt.
var regalSpalten = []sortierSpalte{
	{"signatur", "s.signatur COLLATE deutsch"},
	{"titel", "t.titel COLLATE deutsch"},
	{"autor", "COALESCE(t.autor, '') COLLATE deutsch"},
}

// RegalSortierspalten sind die Spalten, die die Tür der Regalansicht annimmt, als neue Liste je
// Aufruf: So hält das Paket keinen Wert, den ein Rufer ändern könnte.
func RegalSortierspalten() []string { return spaltenNamen(regalSpalten) }

// sqlRegalFolge ist die Vorgabe der Regalansicht: die Reihenfolge, in der die Bücher stehen.
const sqlRegalFolge = "s.signatur COLLATE deutsch, t.titel COLLATE deutsch, t.id"

// LadeTitelUnterSignatur liefert die Titel mit dieser Regaladresse, in der Reihenfolge, in der sie
// stehen, oder nach der gewählten Spalte, und höchstens limit Zeilen. Eine kürzere Adresse nimmt
// die längeren nicht mit: „Eng“ und „Eng 3“ sind zwei Signaturen, die nur gleich anfangen. Ein
// Titel steht hier mit seiner Signatur und mit jeder eigenen seiner Exemplare, die zur Adresse
// gehört, je mit den Exemplaren darunter (sqlExemplarSignatur). nurMitCover lässt Titel ohne
// gespeichertes Cover weg: Die Vorschau am Vorschlagsmenü will zwei Bilder, und ein Drittel der
// Titel hat keins.
func LadeTitelUnterSignatur(ctx context.Context, db Datenbank, signatur string, limit int, nurMitCover bool, sortierung Sortierung) ([]SignaturTitel, error) {
	rows, err := db.Query(ctx, fmt.Sprintf(`
			WITH stellen AS (
				SELECT t.id AS titel_id, btrim(t.signatur) AS signatur, NULL::uuid AS exemplar_id
				FROM buecher_titel t
				WHERE %[2]s = btrim($1)
				UNION ALL
				SELECT e.titel_id, btrim(%[4]s), e.id
				FROM buecher_exemplare e
				JOIN buecher_titel t ON t.id = e.titel_id
				WHERE %[5]s = btrim($1) AND e.ist_ausgesondert = false
			)
			SELECT t.id::text,
			       s.signatur,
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
			FROM stellen s
			JOIN buecher_titel t ON t.id = s.titel_id
			LEFT JOIN buecher_exemplare e ON e.id = s.exemplar_id
			WHERE (NOT $3 OR %[3]s)
			GROUP BY t.id, s.signatur, t.titel, t.autor, t.isbn, t.cover_url
			ORDER BY %[6]s
			LIMIT $2
		`, SQLExemplarImBestand, sqlSignaturRegaladresse("t.signatur"), sqlHatCover("t.cover_url"),
		sqlExemplarSignatur("e", "t"), sqlSignaturRegaladresse(sqlExemplarSignatur("e", "t")),
		sqlOrdnung(sortierung, regalSpalten, sqlRegalFolge)), signatur, limit, nurMitCover)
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
