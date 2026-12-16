package repository

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/coverablage"
)

// titelCoverLeser ist, was ladeLokaleCoverNurDieserTitel braucht: eine Transaktion oder der Pool.
type titelCoverLeser interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// ladeLokaleCoverNurDieserTitel liefert die lokal gespeicherten Cover (/uploads/…) der Titel,
// die kein weiterer Titel trägt: die Dateien, die nach dem Löschen dieser Titel niemandem
// mehr gehören. Beide Lösch-Türen eines Titels und das Ersetzen eines Covers fragen hier, vor dem
// Schreiben und in derselben Transaktion; entfernt werden die Dateien erst nach dem Commit
// (loescheCoverDateien).
func ladeLokaleCoverNurDieserTitel(ctx context.Context, q titelCoverLeser, ids []string) ([]string, error) {
	rows, err := q.Query(ctx, `
		SELECT t.cover_url FROM buecher_titel t
		WHERE t.id = ANY($1::uuid[]) AND t.cover_url LIKE '/uploads/%'
		  AND NOT EXISTS (
		      SELECT 1 FROM buecher_titel anderer
		      WHERE anderer.cover_url = t.cover_url AND anderer.id <> ALL($1::uuid[]))`, ids)
	if err != nil {
		return nil, fmt.Errorf("cover-dateien konnten nicht ermittelt werden: %w", err)
	}
	cover, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("cover-pfade konnten nicht gelesen werden: %w", err)
	}
	return cover, nil
}

// loescheCoverDateien entfernt Dateien, die kein Titel mehr zeigt. Erst nach dem Commit aufrufen:
// Eine Datei kommt nicht zurück, wenn die Transaktion doch scheitert. Ein Fehler hält nichts
// auf, in der Datenbank ist das Löschen oder Ersetzen fertig.
func loescheCoverDateien(coverURLs []string) {
	for _, coverURL := range coverURLs {
		if err := coverablage.Loesche(coverURL); err != nil {
			slog.Warn("Cover-Datei nicht entfernt", "url", coverURL, "fehler", err)
		}
	}
}

// ErsetzeCover trägt am Titel ein neues Cover ein und entfernt nach dem Commit die Datei eines von
// Hand hochgeladenen alten. Ein geholtes bleibt liegen: Sein Name kommt aus der ISBN und dem Bild.
// Nach einer berichtigten ISBN zeigt es auch der neue Titel mit der alten, und eine Suche, die
// gerade läuft, trägt die Datei wieder ein, ohne sie noch einmal zu schreiben. Das alte Cover liest
// sie unter der Sperre der Zeile; aus einem früheren Lesen bliebe beim zweiten von zwei
// gleichzeitigen Uploads die Datei des ersten liegen. Tragen beide denselben Namen, weil er aus der
// Uhrzeit kommt, ist das alte Cover das neue und bleibt. FOUND hält den Cover-Abgleich fern.
func (a *TitelAbfragen) ErsetzeCover(ctx context.Context, id, coverURL string) error {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("cover eintragen: transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)
	tag, err := tx.Exec(ctx, `SELECT 1 FROM buecher_titel WHERE id = $1::uuid FOR UPDATE`, id)
	if err != nil {
		return fmt.Errorf("cover eintragen: titel sperren: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrTitelNichtGefunden
	}
	alte, err := ladeLokaleCoverNurDieserTitel(ctx, tx, []string{id})
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE buecher_titel SET cover_url = $2, cover_status = 'FOUND' WHERE id = $1::uuid`, id, coverURL); err != nil {
		return fmt.Errorf("cover eintragen: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("cover eintragen: commit: %w", err)
	}
	loescheCoverDateien(slices.DeleteFunc(alte, func(alt string) bool {
		return alt == coverURL || coverablage.IstGeholt(alt)
	}))
	return nil
}

// CoverAbgleichAuswahl wählt die Titel, die der Cover-Abgleich anfasst: noch nie versuchte,
// gescheiterte und solche mit einer Adresse außerhalb der eigenen Ablage; deren Bild holt der
// Abgleich als lokale Datei. Einen Titel mit lokalem Cover wählt sie nie, was auch immer
// cover_status sagt: Ein von Hand hochgeladenes Cover bleibt stehen.
const CoverAbgleichAuswahl = `
		SELECT id, isbn FROM buecher_titel
		WHERE isbn IS NOT NULL AND isbn != ''
		  AND ` + coverNichtLokal + `
		  AND (
		        cover_status IN ('PENDING', 'FAILED')
		     OR COALESCE(cover_url, '') <> ''
		      )`

// coverNichtLokal heißt: Der Titel trägt kein lokal liegendes Cover. Die Bedingung gilt beim
// Auswählen und noch einmal bei jedem Schreiben. Dazwischen liegt die Laufzeit des Abgleichs;
// ein in dieser Zeit von Hand hochgeladenes Cover bleibt mit seinem Stand stehen.
const coverNichtLokal = `COALESCE(cover_url, '') NOT LIKE '/uploads/%'`

// sqlHatCover ist die Bedingung „der Titel hat ein gespeichertes Cover“ für die Spalte cover_url
// unter ihrem Alias. Flur-Monitor und Vorschau am Vorschlagsmenü der Signatur nehmen nur Titel
// mit Bild; eine Regel für beide, damit kein Titel an der einen Stelle als bebildert gilt und an
// der anderen nicht.
func sqlHatCover(spalte string) string {
	return "(" + spalte + " IS NOT NULL AND " + spalte + " <> '')"
}

// TitelMitISBN ist ein Titel, wie die Abgleiche mit den Katalogdiensten ihn brauchen.
type TitelMitISBN struct {
	ID   string
	ISBN string
}

// LadeTitelFuerCoverAbgleich liest die Titel aus CoverAbgleichAuswahl.
func LadeTitelFuerCoverAbgleich(ctx context.Context, db Datenbank) ([]TitelMitISBN, error) {
	return ladeTitelMitISBN(ctx, db, CoverAbgleichAuswahl)
}

// ladeTitelMitISBN liest Kennung und ISBN der Titel, die auswahl wählt. Die Zeilen sind gelesen
// und geschlossen, bevor ein Abgleich je Titel schreibt.
func ladeTitelMitISBN(ctx context.Context, db Datenbank, auswahl string) ([]TitelMitISBN, error) {
	rows, err := db.Query(ctx, auswahl)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var titel []TitelMitISBN
	for rows.Next() {
		var t TitelMitISBN
		if err := rows.Scan(&t.ID, &t.ISBN); err != nil {
			return nil, zeileUnlesbar(err)
		}
		titel = append(titel, t)
	}
	return titel, rows.Err()
}

// SetzeGefundenesCover trägt die Adresse des gefundenen Covers ein, solange der Titel kein
// lokales trägt und noch die ISBN, nach der der Abgleich gefragt hat: Zwischen Auswahl und
// Schreiben liegt die Laufzeit des Abgleichs, und ein Cover der alten ISBN gehört nicht an die
// berichtigte.
func SetzeGefundenesCover(ctx context.Context, db Datenbank, titelID, isbn, coverURL string) error {
	_, err := db.Exec(ctx, `UPDATE buecher_titel SET cover_url = $1, cover_status = 'FOUND' WHERE id = $2 AND isbn = $3 AND `+coverNichtLokal, coverURL, titelID, isbn)
	return err
}

// SetzeCoverStatus merkt das Ergebnis des Abgleichs am Titel, solange er kein lokales Cover
// trägt und noch die ISBN, nach der gefragt wurde (wie SetzeGefundenesCover): Sonst fragte der
// Abgleich eine berichtigte ISBN mit NOT_FOUND nie.
func SetzeCoverStatus(ctx context.Context, db Datenbank, titelID, isbn, status string) error {
	_, err := db.Exec(ctx, `UPDATE buecher_titel SET cover_status = $1 WHERE id = $2 AND isbn = $3 AND `+coverNichtLokal, status, titelID, isbn)
	return err
}
