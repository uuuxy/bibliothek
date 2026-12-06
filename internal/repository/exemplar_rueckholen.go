package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/pkg/schulzeit"
)

// HoleExemplarZurueck bringt ein ausgesondertes, gesperrtes oder bestelltes Exemplar zurück in
// den Umlauf, beendet die Forderung, die seine Abwesenheit abgerechnet hat, und teilt es dem
// nächsten Wartenden seines Titels zu wie eine Rückgabe (bedieneWartendenMitEingang); der Befund
// nennt ihn in AbholfachFuer. So holen der Scan an der Theke (OmniboxDienst.holeExemplarZurueck)
// und der Fund im Fehlbestandsbericht (MarkiereVerlustAlsGefunden) ein Buch zurück, in der
// Transaktion des Rufers.
//
// 0 Zeilen heißt: Das Exemplar ist zwischen Nachschlagen und Ändern verschwunden; dann darf
// niemand „reaktiviert" melden.
func HoleExemplarZurueck(ctx context.Context, q Datenbank, exemplarID, bearbeiterID string) (RueckkehrBefund, error) {
	befund, titelID, err := holeZurueck(ctx, q, exemplarID, bearbeiterID, nil)
	if err != nil {
		return RueckkehrBefund{}, err
	}
	if befund.AbholfachFuer, err = bedieneWartendenMitEingang(ctx, q, exemplarID, titelID, schulzeit.Jetzt()); err != nil {
		return RueckkehrBefund{}, err
	}
	return befund, nil
}

// HoleExemplarBeimNachbuchenZurueck holt ein Exemplar zurück wie HoleExemplarZurueck, zum
// Zeitpunkt des Scans ohne Netz und ohne es einem Wartenden zuzuteilen: Das Nachbuchen bucht im
// selben Schritt, was der Scan an der Theke getan hat, Ausleihe oder Rückgabe. Wer dort stand,
// sah keinen Hinweis auf einen Wartenden; das Buch ist verliehen oder steht im Regal.
//
// Die Transaktion gehört dem Rufer, weil Rückkehr und Buchung zusammen gelingen oder zusammen
// scheitern müssen. Getrennt wäre eines von beiden möglich: das Buch zurück im Regal und die
// Forderung weiter offen (das Kind bliebe gesperrt), oder die Forderung storniert, ohne dass das
// Buch wieder ausleihbar ist.
func HoleExemplarBeimNachbuchenZurueck(ctx context.Context, q Datenbank, exemplarID, bearbeiterID string, gescannt time.Time) (RueckkehrBefund, error) {
	befund, _, err := holeZurueck(ctx, q, exemplarID, bearbeiterID, &gescannt)
	return befund, err
}

// holeZurueck schreibt die Rückkehr: ausleihbar, ohne Grund, Notiz und Bestellstatus, gestempelt
// mit bewegtAm (nil heißt jetzt), dazu die Folgen für die Forderung (verbucheRueckkehr). Er
// liefert den Titel des Exemplars.
func holeZurueck(ctx context.Context, q Datenbank, exemplarID, bearbeiterID string, bewegtAm *time.Time) (RueckkehrBefund, string, error) {
	var titelID string
	err := q.QueryRow(ctx, `
		UPDATE buecher_exemplare
		SET ist_ausleihbar = true, ist_ausgesondert = false, aussonderung_grund = NULL,
		    zustand_notiz = '', bestellstatus = NULL, aktualisiert_am = CURRENT_TIMESTAMP,
		    letzte_bewegung_am = `+sqlStempelVor(`$2`)+`
		WHERE id = $1
		RETURNING titel_id`, exemplarID, bewegtAm).Scan(&titelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return RueckkehrBefund{}, "", ErrExemplarNichtGefunden
	}
	if err != nil {
		return RueckkehrBefund{}, "", fmt.Errorf("exemplar zurückholen: %w", err)
	}
	befund, err := verbucheRueckkehr(ctx, q, exemplarID, bearbeiterID)
	return befund, titelID, err
}
