package repository

import (
	"context"
	"errors"
	"fmt"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// InventurExemplar ist, was ein Scan der Inventur vom Exemplar braucht. BarcodeID ist die
// Nummer, die das Exemplar jetzt trägt, auch wenn ein altes Etikett gescannt wurde.
type InventurExemplar struct {
	ExemplarID      string
	BarcodeID       string
	Titel           string
	CoverURL        string
	IstAusgesondert bool
	IstVerliehen    bool
}

// LadeExemplar lädt das Exemplar zu einem Barcode für den Scan der Inventur, auch über ein altes
// LMF-Etikett wie FindeExemplar.
func (a *InventurAbfragen) LadeExemplar(ctx context.Context, barcodeID string) (*InventurExemplar, error) {
	var exemplar InventurExemplar
	query := `
		SELECT e.id, e.barcode_id, t.titel, coalesce(t.cover_url, ''), e.ist_ausgesondert, EXISTS (
			SELECT 1 FROM ausleihen a
			WHERE a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
		) AS is_lent
		FROM buecher_exemplare e
		JOIN buecher_titel t ON e.titel_id = t.id
		WHERE e.barcode_id = $1 OR e.lmf_barcode = $1
		LIMIT 1
	`
	err := a.db.QueryRow(ctx, query, barcodeID).Scan(&exemplar.ExemplarID, &exemplar.BarcodeID, &exemplar.Titel, &exemplar.CoverURL, &exemplar.IstAusgesondert, &exemplar.IstVerliehen)
	if err != nil {
		return nil, fmt.Errorf("exemplar für inventur-scan nicht ladbar: %w", err)
	}
	return &exemplar, nil
}

// ErrInventurAbgeschlossen meldet, dass der Scan ankam, als der Lauf schon abgeschlossen war.
// Die Tür macht daraus 409: Der Scan ist gegenstandslos, aber kein Fehler.
var ErrInventurAbgeschlossen = errors.New("inventur bereits abgeschlossen")

// VerbucheScan verbucht ein Exemplar als in diesem Lauf erfasst und liefert den Stand des Laufs
// danach (ZaehleStand). Ein zweiter Scan desselben Exemplars im selben Lauf ändert nichts
// (Primärschlüssel); gezählt werden Exemplare, nicht Scans.
//
// Scannen mehrere Geräte, stimmt sich der Scan über die Zeile des Laufs mit einem
// gleichzeitigen Abschluss ab: Er hält sie mit FOR SHARE, solange er die Erfassung schreibt.
// Der Abschluss nimmt sie mit FOR UPDATE (SperreLaufFuerAbschluss), wartet also auf den Scan
// und sieht dessen Erfassung sicher. Ist der Lauf schon abgeschlossen, findet der Scan keine
// offene Zeile und wird abgewiesen, statt ein Buch, das vorliegt, als Verlust zurückzulassen.
// ErrExemplarNichtGefunden heißt: Ein anderer Platz hat das Buch seit dem Lesen gelöscht.
func (a *InventurAbfragen) VerbucheScan(ctx context.Context, laufID string, bereich InventurBereich, exemplarID string) (LaufStand, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return LaufStand{}, fmt.Errorf("scan-transaktion konnte nicht gestartet werden: %w", err)
	}
	defer db.Verwerfe(ctx, tx) // nach dem Commit ohne Wirkung

	var id string
	if err := tx.QueryRow(ctx,
		`SELECT id FROM inventur_sessions WHERE id = $1 AND abgeschlossen_am IS NULL FOR SHARE`,
		laufID).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return LaufStand{}, ErrInventurAbgeschlossen
		}
		return LaufStand{}, fmt.Errorf("session für scan sperren fehlgeschlagen: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO inventur_erfassungen (session_id, exemplar_id)
		VALUES ($1, $2)
		ON CONFLICT (session_id, exemplar_id) DO NOTHING
	`, laufID, exemplarID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "inventur_erfassungen_exemplar_id_fkey" {
			return LaufStand{}, ErrExemplarNichtGefunden
		}
		return LaufStand{}, fmt.Errorf("scan verbuchen fehlgeschlagen: %w", err)
	}

	stand, err := NewInventurAbfragen(tx).ZaehleStand(ctx, laufID, bereich)
	if err != nil {
		return LaufStand{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return LaufStand{}, err
	}
	return stand, nil
}

// IstExemplarImBereich prüft, ob ein Exemplar zu Signatur, Fach und Jahrgang eines Laufs
// gehört; ohne Einschränkung gehört jedes dazu. Es dient nur der Warnung beim Scan („gehört
// nicht zum Bereich"), die den Scan nicht aufhält. Ob das Buch verliehen ist, spielt hier keine
// Rolle: Es liegt gescannt in der Hand.
func (a *InventurAbfragen) IstExemplarImBereich(ctx context.Context, exemplarID string, bereich InventurBereich) (bool, error) {
	dimBedingung, dimArgs := bereich.dimensionBedingung(2)
	if dimBedingung == "TRUE" {
		return true, nil
	}
	args := append([]any{exemplarID}, dimArgs...)
	var vorhanden bool
	err := a.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM buecher_exemplare e
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE e.id = $1 AND `+dimBedingung+`
		)
	`, args...).Scan(&vorhanden)
	if err != nil {
		return false, fmt.Errorf("scope-prüfung fehlgeschlagen: %w", err)
	}
	return vorhanden, nil
}
