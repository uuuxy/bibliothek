package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Die Zeilensperren einer Buchung an der Theke. Scan und Nachbuchen nehmen sie in derselben
// Reihenfolge: den Leser, die offene Ausleihe des Exemplars (AusleihAbfragen.SperreOffene), das
// Exemplar. In verschiedener Reihenfolge könnten zwei Buchungen aufeinander warten, bis die
// Datenbank eine abbricht. Die Funktionen nehmen eine Transaktion und keinen Pool: Am Pool
// endete die Sperre mit der Anweisung.

// SperreLeserzeile sperrt die Zeile des Lesers bis zum Ende der Transaktion und liefert, was
// darunter an ihm steht. Zwei Buchungen für denselben Leser laufen so nacheinander, und das
// Ausleihlimit zählt keine Ausleihe, die eine andere Transaktion gerade schreibt. Wer auf die
// Sperre gewartet hat, hat den Leser vorher gelesen; Löschen, Sperren und Anonymisieren halten
// dieselbe Zeile, und erst der Stand hier zeigt, was sie geschrieben haben.
// ErrLeserNichtGefunden heißt: Er liegt im Papierkorb.
func SperreLeserzeile(ctx context.Context, tx pgx.Tx, leserID string) (LeserSperrStand, error) {
	st, err := SperreLeserZeileMitStand(ctx, tx, leserID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && st.Geloescht) {
		return st, ErrLeserNichtGefunden
	}
	return st, err
}

// SperreLeserzeilen sperrt die Zeilen mehrerer Leser in der Reihenfolge ihrer Kennungen.
func SperreLeserzeilen(ctx context.Context, tx pgx.Tx, leserIDs []string) error {
	_, err := tx.Exec(ctx, "SELECT id FROM leser WHERE id = ANY($1::uuid[]) ORDER BY id FOR UPDATE", leserIDs)
	return err
}

// ExemplarStand ist der Stand eines Exemplars, den Scan und Nachbuchen unter der Sperre lesen.
type ExemplarStand struct {
	Ausleihbar   bool
	Ausgesondert bool
	// LetzteBewegung fehlt an einem Exemplar, das sich noch nie bewegt hat.
	LetzteBewegung *time.Time
}

// SperreExemplarzeile sperrt die Zeile des Exemplars bis zum Ende der Transaktion und liefert
// seinen Stand. ErrExemplarNichtGefunden heißt: Ein anderer Platz hat den Titel seit dem Lesen
// gelöscht.
func SperreExemplarzeile(ctx context.Context, tx pgx.Tx, exemplarID string) (ExemplarStand, error) {
	var s ExemplarStand
	err := tx.QueryRow(ctx, `SELECT ist_ausleihbar, ist_ausgesondert, letzte_bewegung_am
		FROM buecher_exemplare WHERE id = $1 FOR UPDATE`, exemplarID).Scan(&s.Ausleihbar, &s.Ausgesondert, &s.LetzteBewegung)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrExemplarNichtGefunden
	}
	return s, err
}

// GeraetStand ist der Stand eines Geräts, den Ausleihe und Schadensmeldung unter der Sperre lesen.
type GeraetStand struct {
	Ausleihbar   bool
	Ausgesondert bool
}

// SperreGeraetezeile sperrt die Zeile des Geräts bis zum Ende der Transaktion und liefert seinen
// Stand, wie SperreExemplarzeile beim Buch, in derselben Reihenfolge nach der Ausleihe.
func SperreGeraetezeile(ctx context.Context, tx pgx.Tx, geraetID string) (GeraetStand, error) {
	var s GeraetStand
	err := tx.QueryRow(ctx, `SELECT ist_ausleihbar, ist_ausgesondert FROM geraete WHERE id = $1 FOR UPDATE`,
		geraetID).Scan(&s.Ausleihbar, &s.Ausgesondert)
	return s, err
}
