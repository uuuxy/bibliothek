package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// ErrSachgruppeVorhanden meldet, dass es das Fach schon gibt, auch in anderer Groß- und
// Kleinschreibung.
var ErrSachgruppeVorhanden = errors.New("fach gibt es schon")

// LegeSachgruppeAn legt eine Sachgruppe an und liefert ihre Kennung.
func LegeSachgruppeAn(ctx context.Context, db Datenbank, bezeichnung string) (string, error) {
	neu, err := registriereFach(ctx, db, bezeichnung)
	if err != nil {
		return "", err
	}
	if !neu {
		return "", ErrSachgruppeVorhanden
	}
	var id string
	err = db.QueryRow(ctx,
		`SELECT id::text FROM systematik_kategorien WHERE bezeichnung = $1`, bezeichnung).Scan(&id)
	return id, err
}

// LadeSachgruppenBezeichnung liest die Bezeichnung einer Sachgruppe; pgx.ErrNoRows, wenn es die
// Kennung nicht gibt.
func LadeSachgruppenBezeichnung(ctx context.Context, db Datenbank, id string) (string, error) {
	var bezeichnung string
	err := db.QueryRow(ctx,
		`SELECT bezeichnung FROM systematik_kategorien WHERE id = $1::uuid`, id).Scan(&bezeichnung)
	return bezeichnung, err
}

// ZaehleTitelDerSachgruppe zählt die Titel, deren Fach genau so heißt: die Zeilen, die der
// Fremdschlüssel beim Umbenennen der Sachgruppe mitzieht.
func ZaehleTitelDerSachgruppe(ctx context.Context, db Datenbank, bezeichnung string) (int64, error) {
	var anzahl int64
	err := db.QueryRow(ctx,
		`SELECT count(*) FROM buecher_titel WHERE subject = $1`, bezeichnung).Scan(&anzahl)
	return anzahl, err
}

// ZaehleTitelMitFach zählt die Titel, deren Fach ohne Leerraum am Rand so heißt: die Prüfung,
// ob eine Sachgruppe noch an Büchern hängt.
func ZaehleTitelMitFach(ctx context.Context, db Datenbank, bezeichnung string) (int, error) {
	var anzahl int
	err := db.QueryRow(ctx,
		`SELECT count(*) FROM buecher_titel WHERE btrim(COALESCE(subject, '')) = btrim($1)`,
		bezeichnung).Scan(&anzahl)
	return anzahl, err
}

// BenenneSachgruppeUm setzt die Bezeichnung einer Sachgruppe; pgx.ErrNoRows, wenn es die Kennung
// nicht gibt. Die Titel zieht der Fremdschlüssel mit; eine Bezeichnung, die es schon gibt, lehnt
// die Datenbank ab.
func BenenneSachgruppeUm(ctx context.Context, db Datenbank, id, bezeichnung string) error {
	tag, err := db.Exec(ctx,
		`UPDATE systematik_kategorien SET bezeichnung = $2 WHERE id = $1::uuid`, id, bezeichnung)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// SetzeSachgruppenFarbe setzt die Farbe der Signaturetiketten eines Fachs; leer nimmt sie weg.
// Eine unbekannte Kennung liefert pgx.ErrNoRows.
func SetzeSachgruppenFarbe(ctx context.Context, db Datenbank, id, farbe string) error {
	tag, err := db.Exec(ctx,
		`UPDATE systematik_kategorien SET etikett_farbe = NULLIF($2, '') WHERE id = $1::uuid`, id, farbe)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// BenenneFachOffenerInventurenUm stellt die laufenden Inventuren mit Filter auf ein Fach auf
// dessen neuen Namen um; der Filter ist Text und folgt keinem Fremdschlüssel. Abgeschlossene
// Inventuren bleiben stehen.
func BenenneFachOffenerInventurenUm(ctx context.Context, db Datenbank, alt, neu string) error {
	_, err := db.Exec(ctx, `
			UPDATE inventur_sessions SET scope_subject = $2
			WHERE abgeschlossen_am IS NULL AND scope_subject = $1
		`, alt, neu)
	return err
}

// LoescheSachgruppe löscht eine Sachgruppe. Hängt ein Titel an ihr, lehnt der Fremdschlüssel
// ab.
func LoescheSachgruppe(ctx context.Context, db Datenbank, id string) error {
	_, err := db.Exec(ctx,
		`DELETE FROM systematik_kategorien WHERE id = $1::uuid`, id)
	return err
}
