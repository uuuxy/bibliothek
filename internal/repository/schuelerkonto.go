package repository

import (
	"context"
	"errors"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// Was das Schülerkonto im Katalog liest und schreibt: den Schüler zu einer Anmeldung am
// Verzeichnisdienst der Schule und seine eigenen Vormerkungen.

// sqlSchuelerAktiv gilt für einen Schüler, der an der Schule ist: nicht im Papierkorb, nicht
// ehemalig, nicht anonymisiert.
const sqlSchuelerAktiv = `deleted_at IS NULL AND COALESCE(ist_abgaenger, false) = false AND anonymized_at IS NULL`

// AktiverSchueler ist ein Schüler, der an der Schule ist, mit Name und Klasse.
type AktiverSchueler struct {
	ID, Vorname, Nachname, Klasse string
}

// FindeAktiveSchueler sucht die aktiven Schüler mit dem Nachnamen, verglichen wie in der Suche:
// „Al-Sayed" findet „Al Sayed" (sqlNameKompakt).
func FindeAktiveSchueler(ctx context.Context, q Datenbank, nachname string) ([]AktiverSchueler, error) {
	rows, err := q.Query(ctx, `
		SELECT id::text, vorname, nachname, COALESCE(klasse, '') FROM schueler s
		WHERE `+sqlNameKompakt("s.nachname")+` = `+sqlNameKompakt("$1::text")+` AND `+sqlSchuelerAktiv, nachname)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AktiverSchueler])
}

// LadeAktivenSchueler lädt einen Schüler, der an der Schule ist; sonst pgx.ErrNoRows.
func LadeAktivenSchueler(ctx context.Context, q Datenbank, id string) (AktiverSchueler, error) {
	s := AktiverSchueler{ID: id}
	err := q.QueryRow(ctx, `
		SELECT vorname, nachname, COALESCE(klasse, '') FROM schueler WHERE id = $1 AND `+sqlSchuelerAktiv,
		id).Scan(&s.Vorname, &s.Nachname, &s.Klasse)
	return s, err
}

// ErrZuVieleVormerkungen meldet, dass ein Schüler sich so viele Bücher vorgemerkt hat, wie er
// darf. Die Tür antwortet mit 409.
var ErrZuVieleVormerkungen = errors.New("schüler hat die höchstzahl an vormerkungen")

// ErrTitelNichtAusleihbar meldet einen Titel, von dem kein Exemplar in den Verleih zurückkommt, weil
// alle gesperrt sind. Die Tür antwortet mit 409.
var ErrTitelNichtAusleihbar = errors.New("kein exemplar des titels wird verliehen")

// LegeEigeneAn legt die Vormerkung an, die ein Schüler im Schülerkonto selbst setzt. Zu den Regeln
// der Theke (LegeAn) kommen drei: Der Titel steht im öffentlichen Katalog, sonst ist er
// ErrTitelNichtGefunden. Auf ein Exemplar lässt sich warten (ErrTitelNichtAusleihbar); an der Theke
// sieht das Personal, dass alle gesperrt sind. Und der Schüler hat weniger als hoechstens
// Vormerkungen (ErrZuVieleVormerkungen).
func (a *VormerkungsAbfragen) LegeEigeneAn(ctx context.Context, titelID, schuelerID string, hoechstens int) (string, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer db.Verwerfe(ctx, tx)
	// Zwei Anfragen desselben Schülers zählen nacheinander, sonst kämen beide unter die Grenze.
	if err := SperreLeserzeilen(ctx, tx, []string{schuelerID}); err != nil {
		return "", err
	}
	var sichtbar, erwartbar bool
	var vorhanden int
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM buecher_titel bt WHERE bt.id = $1 AND `+OeffentlichSichtbar("bt")+`),
		       EXISTS (SELECT 1 FROM buecher_exemplare e WHERE e.titel_id = $1 AND `+sqlExemplarErwartbar+`),
		       (SELECT COUNT(*) FROM vormerkungen WHERE schueler_id = $2)`,
		titelID, schuelerID).Scan(&sichtbar, &erwartbar, &vorhanden); err != nil {
		return "", err
	}
	if !sichtbar {
		return "", ErrTitelNichtGefunden
	}
	if !erwartbar {
		return "", ErrTitelNichtAusleihbar
	}
	if vorhanden >= hoechstens {
		return "", ErrZuVieleVormerkungen
	}
	id, err := schreibeVormerkung(ctx, tx, titelID, "", schuelerID, a.uhr())
	if err != nil {
		return "", err
	}
	return id, tx.Commit(ctx)
}

// LoescheEigene löscht eine Vormerkung nur, wenn sie dem Schüler gehört; sonst ist sie
// ErrVormerkungNichtGefunden. Was danach geschieht, steht an Loesche.
func (a *VormerkungsAbfragen) LoescheEigene(ctx context.Context, id, schuelerID string) (string, error) {
	return a.loesche(ctx, id, schuelerID)
}
