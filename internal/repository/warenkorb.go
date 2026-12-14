package repository

import (
	"context"
	"errors"
	"fmt"

	"bibliothek/internal/pkg/betrag"

	"github.com/jackc/pgx/v5"
)

// HoechsteMengeJePosition begrenzt die Menge einer Bestellposition und damit einer Zeile des
// Warenkorbs, aus der sie wird (service.pruefePositionen).
const HoechsteMengeJePosition = 200

var (
	// ErrWarenkorbTitelUnbekannt meldet, dass es den Titel nicht (mehr) gibt, den jemand in den
	// Warenkorb legen will.
	ErrWarenkorbTitelUnbekannt = errors.New("titel für den warenkorb unbekannt")
	// ErrWarenkorbMengeZuGross meldet, dass die Menge der Zeile mit dem Hineinlegen über
	// HoechsteMengeJePosition stiege; die Zeile bleibt, wie sie war.
	ErrWarenkorbMengeZuGross = errors.New("menge im warenkorb über der grenze einer position")
)

// WarenkorbPosition ist eine Zeile des Warenkorbs der Bücherei, mit den Angaben des Titels, die
// die Oberfläche zeigt. Die JSON-Namen sind die des Warenkorbs der Oberfläche (bestellStore).
type WarenkorbPosition struct {
	TitelID        string      `json:"id"`
	Titel          string      `json:"titel"`
	Autor          string      `json:"autor"`
	ISBN           string      `json:"isbn"`
	Verlag         string      `json:"verlag"`
	CoverURL       string      `json:"cover_url"`
	IstLernmittel  bool        `json:"ist_lernmittel"`
	Menge          int         `json:"menge"`
	Preis          betrag.Cent `json:"preis"`
	PreisVorschlag betrag.Cent `json:"preis_vorschlag"`
	MitEtiketten   bool        `json:"generate_barcodes"`
	Mittel         string      `json:"mittel"`
}

// WarenkorbZugang ist, was beim Hineinlegen in den Warenkorb kommt.
type WarenkorbZugang struct {
	TitelID string
	Menge   int
	// PreisVorschlag ist der DNB-Ladenpreis; er gilt nur, solange die Zeile noch keinen Preis trägt.
	PreisVorschlag betrag.Cent
	// MitEtiketten schaltet die Etiketten einer vorhandenen Zeile nur ein, nie aus.
	MitEtiketten bool
	// Mittel ist der Topf einer neuen Zeile; eine vorhandene behält ihren.
	Mittel string
}

// WarenkorbAenderung ändert nur die genannten Felder einer Zeile; nil heißt unangetastet.
type WarenkorbAenderung struct {
	Menge        *int
	Preis        *betrag.Cent
	MitEtiketten *bool
	Mittel       *string
	// PreisVorschlag gilt nur, solange die Zeile keinen Preis trägt: Wer inzwischen selbst
	// einen getippt hat, kennt den Schulpreis.
	PreisVorschlag *betrag.Cent
}

const sqlWarenkorb = `
	SELECT w.titel_id::text, t.titel, COALESCE(t.autor, ''), COALESCE(t.isbn, ''),
	       COALESCE(t.verlag, ''), COALESCE(t.cover_url, ''), t.ist_lernmittel,
	       w.menge, w.preis, w.preis_vorschlag, w.mit_etiketten, w.mittel
	FROM warenkorb w
	JOIN buecher_titel t ON t.id = w.titel_id
	ORDER BY w.angelegt_am, w.titel_id`

// LadeWarenkorb liest den Warenkorb der Bücherei in der Reihenfolge, in der er gefüllt wurde. Er
// hat höchstens eine Zeile je Titel.
func LadeWarenkorb(ctx context.Context, q Datenbank) ([]WarenkorbPosition, error) {
	rows, err := q.Query(ctx, sqlWarenkorb)
	if err != nil {
		return nil, fmt.Errorf("warenkorb laden: %w", err)
	}
	positionen, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (WarenkorbPosition, error) {
		var p WarenkorbPosition
		err := row.Scan(&p.TitelID, &p.Titel, &p.Autor, &p.ISBN, &p.Verlag, &p.CoverURL, &p.IstLernmittel,
			&p.Menge, &p.Preis, &p.PreisVorschlag, &p.MitEtiketten, &p.Mittel)
		return p, err
	})
	if err != nil {
		return nil, fmt.Errorf("warenkorb lesen: %w", err)
	}
	return positionen, nil
}

// Liegt der Titel schon im Warenkorb, kommt die Menge dazu, und der Topf bleibt: Wer eine Zeile von
// Hand verschoben hat, verliert das nicht durch ein zweites Hineinlegen. Ein getippter Preis bleibt.
//
// Erst die Sperre des Titels, dann die Zeile: Das Zusammenführen sperrt beide Titel und legt
// danach ihre Zeilen zusammen. Legte dies die Zeile zuerst an, wartete es in der Prüfung des
// Fremdschlüssels auf das Zusammenführen und das Zusammenführen an der Zeile auf dies (40P01).
const sqlInWarenkorbLegen = `
	WITH titel AS MATERIALIZED (SELECT id FROM buecher_titel WHERE id = $1 FOR KEY SHARE),
	gelegt AS (
		INSERT INTO warenkorb (titel_id, menge, preis, preis_vorschlag, mit_etiketten, mittel)
		SELECT id, $2, $3, $3, $4, $5 FROM titel
		ON CONFLICT (titel_id) DO UPDATE SET
			menge = warenkorb.menge + EXCLUDED.menge,
			mit_etiketten = warenkorb.mit_etiketten OR EXCLUDED.mit_etiketten,
			preis = CASE WHEN warenkorb.preis = 0 AND EXCLUDED.preis > 0 THEN EXCLUDED.preis
			             ELSE warenkorb.preis END,
			preis_vorschlag = CASE WHEN warenkorb.preis = 0 AND EXCLUDED.preis_vorschlag > 0
			                       THEN EXCLUDED.preis_vorschlag ELSE warenkorb.preis_vorschlag END
		WHERE warenkorb.menge + EXCLUDED.menge <= $6
		RETURNING 1)
	SELECT EXISTS (SELECT 1 FROM titel), EXISTS (SELECT 1 FROM gelegt)`

// LegeInWarenkorb legt einen Titel in den Warenkorb oder erhöht seine Menge. Ohne den Titel
// meldet es ErrWarenkorbTitelUnbekannt, über der Grenze einer Position ErrWarenkorbMengeZuGross.
func LegeInWarenkorb(ctx context.Context, q Datenbank, z WarenkorbZugang) error {
	var titelDa, gelegt bool
	err := q.QueryRow(ctx, sqlInWarenkorbLegen, z.TitelID, z.Menge, z.PreisVorschlag, z.MitEtiketten, z.Mittel,
		HoechsteMengeJePosition).Scan(&titelDa, &gelegt)
	switch {
	case err != nil:
		return fmt.Errorf("in den warenkorb legen: %w", err)
	case !titelDa:
		return ErrWarenkorbTitelUnbekannt
	case !gelegt:
		return ErrWarenkorbMengeZuGross
	}
	return nil
}

const sqlWarenkorbPositionAendern = `
	UPDATE warenkorb SET
		menge = COALESCE($2, menge),
		preis = CASE WHEN $3::numeric IS NOT NULL THEN $3
		             WHEN $6::numeric > 0 AND preis = 0 THEN $6
		             ELSE preis END,
		preis_vorschlag = CASE WHEN $3::numeric IS NULL AND $6::numeric > 0 AND preis = 0 THEN $6
		                       ELSE preis_vorschlag END,
		mit_etiketten = COALESCE($4, mit_etiketten),
		mittel = COALESCE($5, mittel)
	WHERE titel_id = $1`

// AendereWarenkorbPosition ändert die genannten Felder einer Zeile. false heißt: Die Zeile gibt es
// nicht (mehr), etwa weil sie inzwischen bestellt wurde.
func AendereWarenkorbPosition(ctx context.Context, q Datenbank, titelID string, a WarenkorbAenderung) (bool, error) {
	tag, err := q.Exec(ctx, sqlWarenkorbPositionAendern, titelID, a.Menge, a.Preis, a.MitEtiketten, a.Mittel, a.PreisVorschlag)
	if err != nil {
		return false, fmt.Errorf("warenkorb-position ändern: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// LoescheAusWarenkorb nimmt einen Titel aus dem Warenkorb und sagt, ob er darin lag.
func LoescheAusWarenkorb(ctx context.Context, q Datenbank, titelID string) (bool, error) {
	tag, err := q.Exec(ctx, `DELETE FROM warenkorb WHERE titel_id = $1`, titelID)
	if err != nil {
		return false, fmt.Errorf("aus dem warenkorb nehmen: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// LoescheBestellteAusWarenkorb nimmt die Zeilen einer Bestellung aus dem Warenkorb, in ihrer
// Transaktion, und sagt, wie viele es waren. mengen nennt zu jedem Titel die bestellte Menge. Eine
// Zeile mit anderer Menge oder anderem Topf bleibt liegen: Ein anderer Platz hat sie geändert.
func LoescheBestellteAusWarenkorb(ctx context.Context, tx pgx.Tx, mittel string, titelIDs []string, mengen []int) (int64, error) {
	tag, err := tx.Exec(ctx, `
		DELETE FROM warenkorb w
		USING unnest($1::uuid[], $2::int[]) AS bestellt(titel_id, menge)
		WHERE w.titel_id = bestellt.titel_id AND w.menge = bestellt.menge AND w.mittel = $3`,
		titelIDs, mengen, mittel)
	if err != nil {
		return 0, fmt.Errorf("bestelltes aus dem warenkorb nehmen: %w", err)
	}
	return tag.RowsAffected(), nil
}

// Liegt das Ziel schon im Warenkorb, zählt die Zeile der Quelle wie ein zweites Hineinlegen
// (sqlInWarenkorbLegen), bis zur Grenze einer Position; sonst nimmt das Ziel ihren Platz ein.
const sqlWarenkorbZusammenlegen = `
	INSERT INTO warenkorb (titel_id, menge, preis, preis_vorschlag, mit_etiketten, mittel, angelegt_am)
	SELECT $1, menge, preis, preis_vorschlag, mit_etiketten, mittel, angelegt_am
	FROM warenkorb WHERE titel_id = $2
	ON CONFLICT (titel_id) DO UPDATE SET
		menge = LEAST(warenkorb.menge + EXCLUDED.menge, $3),
		mit_etiketten = warenkorb.mit_etiketten OR EXCLUDED.mit_etiketten,
		preis = CASE WHEN warenkorb.preis = 0 THEN EXCLUDED.preis ELSE warenkorb.preis END,
		preis_vorschlag = CASE WHEN warenkorb.preis = 0 THEN EXCLUDED.preis_vorschlag
		                       ELSE warenkorb.preis_vorschlag END`

// legeWarenkorbZusammen gibt beim Zusammenführen zweier Titel die Zeile der Quelle dem Ziel. Die
// der Quelle fällt danach mit ihr (ON DELETE CASCADE). Es meldet, ob die Quelle im Warenkorb lag;
// null Zeilen sind der Normalfall.
func legeWarenkorbZusammen(ctx context.Context, tx pgx.Tx, ziel, quelle string) (bool, error) {
	tag, err := tx.Exec(ctx, sqlWarenkorbZusammenlegen, ziel, quelle, HoechsteMengeJePosition)
	if err != nil {
		return false, fmt.Errorf("warenkorb zusammenlegen: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}
