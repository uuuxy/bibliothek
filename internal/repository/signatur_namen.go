package repository

import (
	"context"
	"errors"
)

// ErrSignaturVorhanden meldet, dass es die Signatur schon gibt, auch in anderer Groß- und
// Kleinschreibung: Am Buchrücken wären beide dieselbe.
var ErrSignaturVorhanden = errors.New("signatur gibt es schon")

// ErrSignaturNichtGefunden meldet eine Signatur, die kein Titel trägt und niemand angelegt hat.
var ErrSignaturNichtGefunden = errors.New("signatur nicht gefunden")

// ErrSignaturAnTiteln meldet, dass noch Titel oder Exemplare die Signatur tragen; eine solche
// verschwindet erst mit ihrer Aufschrift an den Büchern.
var ErrSignaturAnTiteln = errors.New("titel tragen die signatur")

// sqlAlleSignaturen liefert jede Signatur einmal: die der Titel, die eigenen der Exemplare und die
// angelegten. Eine Tabelle aller Signaturen gibt es nicht; sie kennte die der Bücher nicht
// (signatur_namen trägt Namen). Ein ausgesondertes Exemplar trägt keine mehr (LadeSignaturGruppen).
func sqlAlleSignaturen() string {
	return `SELECT ` + sqlSignaturRegaladresse("t.signatur") + ` AS signatur
		FROM buecher_titel t WHERE COALESCE(btrim(t.signatur), '') <> ''
		UNION SELECT ` + sqlSignaturRegaladresse("e.signatur") + ` FROM buecher_exemplare e
		WHERE e.signatur IS NOT NULL AND e.ist_ausgesondert = false
		UNION SELECT signatur FROM signatur_namen`
}

// gibtEsSignatur sagt, ob es die Signatur gibt: an einem Titel oder angelegt.
func gibtEsSignatur(ctx context.Context, db Datenbank, signatur string) (bool, error) {
	var da bool
	err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM (`+sqlAlleSignaturen()+`) s WHERE s.signatur = btrim($1))`,
		signatur).Scan(&da)
	return da, err
}

// LegeSignaturAn legt eine Signatur mit ihrem Namen an, bevor das erste Buch sie trägt.
func LegeSignaturAn(ctx context.Context, db Datenbank, signatur, name string) error {
	tag, err := db.Exec(ctx, `
		INSERT INTO signatur_namen (signatur, name)
		SELECT $1, $2
		WHERE NOT EXISTS (SELECT 1 FROM (`+sqlAlleSignaturen()+`) s WHERE lower(s.signatur) = lower($1))
		ON CONFLICT (signatur) DO NOTHING`, signatur, name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSignaturVorhanden
	}
	return nil
}

// BenenneSignatur gibt einer Signatur ihren Namen oder einen neuen. Die Signatur selbst bleibt: Sie
// klebt als Etikett an den Büchern.
func BenenneSignatur(ctx context.Context, db Datenbank, signatur, name string) error {
	tag, err := db.Exec(ctx, `
		INSERT INTO signatur_namen (signatur, name)
		SELECT $1, $2
		WHERE EXISTS (SELECT 1 FROM (`+sqlAlleSignaturen()+`) s WHERE s.signatur = $1)
		ON CONFLICT (signatur) DO UPDATE SET name = excluded.name`, signatur, name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSignaturNichtGefunden
	}
	return nil
}

// LoescheSignatur nimmt eine angelegte Signatur weg, die kein Titel und kein Exemplar trägt.
func LoescheSignatur(ctx context.Context, db Datenbank, signatur string) error {
	anTiteln := `(EXISTS (SELECT 1 FROM buecher_titel t WHERE ` + sqlSignaturRegaladresse("t.signatur") + ` = $1)
		OR EXISTS (SELECT 1 FROM buecher_exemplare e WHERE e.signatur IS NOT NULL AND e.ist_ausgesondert = false
		           AND ` + sqlSignaturRegaladresse("e.signatur") + ` = $1))`
	tag, err := db.Exec(ctx, `DELETE FROM signatur_namen WHERE signatur = $1 AND NOT `+anTiteln, signatur)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	var traegt bool
	if err := db.QueryRow(ctx, `SELECT `+anTiteln, signatur).Scan(&traegt); err != nil {
		return err
	}
	if traegt {
		return ErrSignaturAnTiteln
	}
	return ErrSignaturNichtGefunden
}
