package repository

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// etikettenStatusBedingung übersetzt den Status der Nachdruck-Liste in sein Prädikat. Vorgabe
// ist „offen" (EtikettOffenBedingung): Die Liste heißt „Fehlende Etiketten". Liste und Zähler
// lesen es hier, damit die Fußzeile der Liste keine Zahl aus einer anderen Menge nennt als die
// Zeilen darüber.
func etikettenStatusBedingung(status string) string {
	switch status {
	case "erledigt":
		return `e.etikett_gedruckt = true AND e.ist_ausgesondert = false`
	case "alle":
		return `e.ist_ausgesondert = false`
	default:
		return EtikettOffenBedingung
	}
}

// EtikettExemplar ist ein Exemplar der Nachdruck-Liste mit dem Tag seines Zugangs (JJJJ-MM-TT;
// für ein Exemplar ohne Zugangsdatum der Tag des Erwerbs) und dem Vermerk „Etikett gedruckt".
type EtikettExemplar struct {
	BarcodeID       string
	Titel           string
	Autor           string
	ZugangAm        string
	EtikettGedruckt bool
}

// EtikettenSuche ist, wonach die Nachdruck-Liste filtert: der Text und die Nummern, die er als Scan
// bedeuten kann (service.ExemplarKandidaten).
type EtikettenSuche struct {
	Text    string
	Nummern []string
	// NurAufdruck gilt für Ziffern, die auf einem alten Etikett gedruckt sein können: Der Text trifft dann
	// keinen Teil eines dreizehnstelligen Strichcodes, die passenden stehen in Nummern.
	NurAufdruck bool
}

// etikettenSuchBedingung filtert Liste und Zähler nach „Titel oder Barcode“: den Titel mit der
// Titelsuche des Programms (sqlTitelTrifft), Barcode und altes LMF-Etikett als Teilstring, einen
// Scan auch über seine Nummern. Der Suchtext ist $1, die weiteren Argumente beginnen bei start.
func etikettenSuchBedingung(suche EtikettenSuche, start int) (string, []any) {
	trifft, args := sqlTitelTrifft("t", suche.Text, start+1)
	muster, nummern := `'%' || `+sqlLikeMuster("$1")+` || '%'`, `ANY($`+strconv.Itoa(start)+`::text[])`
	ohneStrichcodes := ""
	if suche.NurAufdruck {
		ohneStrichcodes = ` AND e.barcode_id !~ '^[0-9]{13}$'`
	}
	return `($1 = '' OR ` + trifft + `
			       OR (e.barcode_id ILIKE ` + muster + ohneStrichcodes + `) OR e.lmf_barcode ILIKE ` + muster + `
			       OR e.barcode_id = ` + nummern + ` OR e.lmf_barcode = ` + nummern + `)`, append([]any{suche.Nummern}, args...)
}

// LadeEtikettenExemplare liefert die Exemplare eines Status (offen, erledigt, alle), die
// neuesten zuerst und höchstens limit Zeilen; suche filtert über Titel, Barcode und ein altes
// LMF-Etikett. Scheitert das Lesen der Zeilen, trägt der Fehler ErrZeileUnlesbar.
func LadeEtikettenExemplare(ctx context.Context, db Datenbank, status string, suche EtikettenSuche, limit int) ([]EtikettExemplar, error) {
	statusBedingung := etikettenStatusBedingung(status)
	suchBedingung, suchArgs := etikettenSuchBedingung(suche, 3)
	rows, err := db.Query(ctx, `
			SELECT e.barcode_id, t.titel, coalesce(t.autor, ''), to_char(COALESCE(e.zugang_am, e.erworben_am), 'YYYY-MM-DD'),
			       e.etikett_gedruckt
			FROM buecher_exemplare e
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE `+statusBedingung+` AND `+suchBedingung+`
			ORDER BY COALESCE(e.zugang_am, e.erworben_am) DESC, e.erstellt_am DESC, `+sqlNachGedruckterNummer("e.barcode_id")+`
			LIMIT $2
		`, append([]any{suche.Text, limit}, suchArgs...)...)
	if err != nil {
		return nil, err
	}
	return sammleEtikettExemplare(rows)
}

// sammleEtikettExemplare liest Barcode, Titel, Autor, Zugang und Vermerk je Zeile. Scheitert eine
// Zeile, trägt der Fehler ErrZeileUnlesbar.
func sammleEtikettExemplare(rows pgx.Rows) ([]EtikettExemplar, error) {
	defer rows.Close()
	liste := make([]EtikettExemplar, 0)
	for rows.Next() {
		var e EtikettExemplar
		if err := rows.Scan(&e.BarcodeID, &e.Titel, &e.Autor, &e.ZugangAm, &e.EtikettGedruckt); err != nil {
			return nil, zeileUnlesbar(err)
		}
		liste = append(liste, e)
	}
	if err := rows.Err(); err != nil {
		return nil, zeileUnlesbar(err)
	}
	return liste, nil
}

// ZaehleEtikettenExemplare zählt die Exemplare eines Status mit denselben Filtern wie die
// Liste. Derselbe JOIN wie in der Liste, er ist verlustfrei: titel_id ist NOT NULL.
func ZaehleEtikettenExemplare(ctx context.Context, db Datenbank, status string, suche EtikettenSuche) (int, error) {
	var anzahl int
	suchBedingung, suchArgs := etikettenSuchBedingung(suche, 2)
	err := db.QueryRow(ctx, `
			SELECT count(*)
			FROM buecher_exemplare e
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE `+etikettenStatusBedingung(status)+` AND `+suchBedingung,
		append([]any{suche.Text}, suchArgs...)...,
	).Scan(&anzahl)
	return anzahl, err
}

// VermerkeEtikettenGedruckt vermerkt die genannten Exemplare als beklebt und liefert die Zahl
// der Zeilen, die vorher keinen Vermerk trugen.
func VermerkeEtikettenGedruckt(ctx context.Context, db Datenbank, barcodes []string) (int64, error) {
	tag, err := db.Exec(ctx, `
			UPDATE buecher_exemplare SET etikett_gedruckt = true, aktualisiert_am = CURRENT_TIMESTAMP
			WHERE barcode_id = ANY($1) AND etikett_gedruckt = false
		`, barcodes)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// NimmEtikettenVermerk nimmt den Vermerk der genannten Exemplare zurück und liefert die Zahl
// der Zeilen. Ausgesonderte bleiben außen vor: Für ein Buch, das nicht mehr im Regal steht,
// wäre ein Etikett immer falsch.
func NimmEtikettenVermerk(ctx context.Context, db Datenbank, barcodes []string) (int64, error) {
	tag, err := db.Exec(ctx, `
			UPDATE buecher_exemplare SET etikett_gedruckt = false, aktualisiert_am = CURRENT_TIMESTAMP
			WHERE barcode_id = ANY($1) AND etikett_gedruckt = true AND ist_ausgesondert = false
		`, barcodes)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
