package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// NichtAbgeholtesExemplar ist ein Buch, das niemand abgeholt hat: Es liegt noch im Abholfach, und die
// Bibliothek stellt es zurück ins Regal.
type NichtAbgeholtesExemplar struct {
	ID string `json:"id"`
	// Barcode nennt das Exemplar im Fenster „Ins Abholfach legen“; die Liste zeigt ihn nicht.
	Barcode  string `json:"barcode_id"`
	Titel    string `json:"titel"`
	ISBN     string `json:"isbn,omitempty"`
	CoverURL string `json:"cover_url,omitempty"`
	// Signatur und Standort sagen, wohin es gehört, wie bei VormerkungImRegal.
	Signatur string `json:"signatur,omitempty"`
	Standort string `json:"standort,omitempty"`
}

// sqlNichtAbgeholt sind die Exemplare, die zurück ins Regal müssen, aus den Bereichen des Kontos in $1.
var sqlNichtAbgeholt = `
	FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id
	WHERE ` + sqlExemplarNochImAbholfach + ` AND ` + sqlKontoSiehtTitel("t", "$1")

// LadeNichtAbgeholte liefert die nicht abgeholten Bücher, die noch im Abholfach liegen, das am längsten
// freie zuerst, aus den Bereichen des Kontos kontoID wie LadeImRegal.
func (a *VormerkungsAbfragen) LadeNichtAbgeholte(ctx context.Context, kontoID string) ([]NichtAbgeholtesExemplar, error) {
	rows, err := a.db.Query(ctx, `
		SELECT e.id, e.barcode_id, t.titel, COALESCE(t.isbn, ''), COALESCE(t.cover_url, ''),
		       COALESCE(`+sqlExemplarSignatur("e", "t")+`, ''), COALESCE(e.standort, '')`+sqlNichtAbgeholt+`
		ORDER BY e.abholfach_freigegeben_am, e.id`, kontoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[NichtAbgeholtesExemplar])
}

// ZaehleNichtAbgeholte zählt, was LadeNichtAbgeholte dem Konto liefert, für die Zahl am Menüpunkt.
func (a *VormerkungsAbfragen) ZaehleNichtAbgeholte(ctx context.Context, kontoID string) (int, error) {
	var anzahl int
	err := a.db.QueryRow(ctx, `SELECT count(*)`+sqlNichtAbgeholt, kontoID).Scan(&anzahl)
	return anzahl, err
}

// StelleZurueckInsRegal hält fest, dass ein nicht abgeholtes Exemplar wieder im Regal steht. Hat es
// inzwischen jemand vorgemerkt oder darf ein Wartender es jetzt abholen, bleibt es im Abholfach: Dann nennt
// fuer ihn mit Klasse. Liegt es aus einem anderen Grund nicht mehr dort, ist nichts zu tun.
//
// Gesperrt wird vor dem Nachsehen: Merkt es im selben Augenblick jemand vor, stünde es sonst im Regal,
// und niemand erführe, dass er darauf wartet.
func (a *VormerkungsAbfragen) StelleZurueckInsRegal(ctx context.Context, exemplarID string) (fuer string, err error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer db.Verwerfe(ctx, tx)
	_, err = SperreExemplarzeile(ctx, tx, exemplarID)
	if errors.Is(err, ErrExemplarNichtGefunden) {
		return "", nil // eben gelöscht
	}
	if err != nil {
		return "", err
	}
	zurueck, err := NimmAusDemAbholfach(ctx, tx, exemplarID)
	if err != nil {
		return "", err
	}
	if zurueck {
		// Gefragt wird wie beim Scan an der Theke (AusleihDienst.verarbeiteFreiesExemplar).
		titelID, err := ersteZeile[string](ctx, tx, `SELECT titel_id::text FROM buecher_exemplare WHERE id = $1`, exemplarID)
		if err != nil {
			return "", err
		}
		if fuer, err = bedieneWartendenMitEingang(ctx, tx, exemplarID, titelID, a.uhr()); err != nil {
			return "", err
		}
		return fuer, tx.Commit(ctx)
	}
	liegt, bereit, err := FindeVormerkungAmExemplar(ctx, tx, exemplarID)
	if err != nil || !bereit {
		return "", err
	}
	return NameMitKlasse(liegt.Vorname, liegt.Nachname, liegt.Klasse), nil
}

// NimmAusDemAbholfach nimmt ein nicht abgeholtes Exemplar aus dem Abholfach, das der Rufer gesperrt hat.
// false heißt, es liegt nicht als solches dort. Es geht jetzt ins Regal, eine Bewegung (docs/invarianten.md
// 1): Ohne den Stempel suchte eine laufende Inventur es dort, auch wenn das Regal schon gezählt ist.
func NimmAusDemAbholfach(ctx context.Context, q SpurenDatenbank, exemplarID string) (bool, error) {
	tag, err := q.Exec(ctx, `UPDATE buecher_exemplare e
		SET abholfach_freigegeben_am = NULL, letzte_bewegung_am = `+sqlStempelJetzt+`
		WHERE e.id = $1 AND `+sqlExemplarNochImAbholfach, exemplarID)
	if err != nil {
		return false, fmt.Errorf("exemplar aus dem abholfach nehmen: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// teileAusDemAbholfachZu gibt nicht abgeholte Exemplare, die noch im Abholfach liegen, den nächsten
// Wartenden ihres Titels: Sonst wanderte das Buch ins Regal und gleich wieder zurück. titelID nil heißt:
// von allen Titeln. Geliefert wird, wie viele Wartende bedient sind.
//
// Ein Exemplar, das ein anderer Platz gerade bucht oder ins Regal stellt, bleibt aus (SKIP LOCKED). Steht es
// danach im Regal, nennt es die Liste „Für Schüler zurücklegen“ (LadeImRegal).
func teileAusDemAbholfachZu(ctx context.Context, tx pgx.Tx, titelID *string, jetzt time.Time) (int, error) {
	rows, err := tx.Query(ctx, `
		SELECT e.id::text, e.titel_id::text FROM buecher_exemplare e
		WHERE ($1::uuid IS NULL OR e.titel_id = $1) AND `+sqlExemplarNochImAbholfach+`
		ORDER BY e.abholfach_freigegeben_am, e.id
		FOR UPDATE OF e SKIP LOCKED`, titelID)
	if err != nil {
		return 0, err
	}
	liegende, err := sammleFreigaben(rows)
	if err != nil {
		return 0, err
	}
	bediente := 0
	for _, f := range liegende {
		fuer, _, err := bedieneWartendenMitNamen(ctx, tx, *f.exemplarID, *f.titelID, jetzt)
		if err != nil {
			return 0, err
		}
		if fuer != "" {
			bediente++
		}
	}
	return bediente, nil
}
