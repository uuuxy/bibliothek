package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// Ein gesuchtes Buch (Migration 205): Der Leser sagt, er habe es zurückgegeben, aber es ist weder
// zurückgebucht noch im Regal. Die Ausleihe bleibt bestehen, und es entsteht keine Forderung. Sie
// wird nicht gemahnt (sqlAusleiheNichtGesucht), und unter „Meldungen“ steht das Buch, bis es
// zurückgebucht oder als verloren gemeldet ist; beides beendet die Ausleihe.

// sqlAusleiheNichtGesucht ist die Bedingung jedes Mahnwegs: Eine gesuchte Ausleihe mahnt das
// Programm nicht, weder in der Liste und der Mail an die Klassenleitung noch im Brief, in den Zahlen
// des Mahnwesens oder im Bescheid. Der Alias der Ausleihe ist a.
const sqlAusleiheNichtGesucht = `a.gesucht_seit IS NULL`

// gesuchtGrundMaxZeichen begrenzt die Notiz zur Suche.
const gesuchtGrundMaxZeichen = 500

// ErrGesuchtGrundUngueltig heißt: Die Notiz fehlt oder ist zu lang.
var ErrGesuchtGrundUngueltig = errors.New("notiz zur suche ungültig")

// MeldeGesucht meldet eine offene Ausleihe eines Buchs als gesucht und liefert den Leser. Eine zweite
// Meldung ersetzt die Notiz und lässt den Tag der ersten stehen. Der Eintrag im Protokoll hängt wie
// Ausleihe und Rückgabe am Exemplar, damit ihn die Befristung der Lesehistorie erreicht; sie und die
// Tilgung nehmen die Notiz mit dem Leser heraus.
//
// ErrAusleiheWeg: Die Ausleihe gibt es nicht mehr oder sie hat keinen Leser mehr.
// ErrAusleiheInzwischenZurueck: Das Buch ist inzwischen zurückgebucht.
// ErrAusleiheOhneBuch: Ein Gerät wird nicht gesucht.
func MeldeGesucht(ctx context.Context, q Datenbank, ausleiheID, bearbeiterID, grund string) (string, error) {
	grund = strings.TrimSpace(grund)
	switch {
	case grund == "":
		return "", regelVerletzt(ErrGesuchtGrundUngueltig, "Bitte den Grund eintragen")
	case utf8.RuneCountInString(grund) > gesuchtGrundMaxZeichen:
		return "", regelVerletzt(ErrGesuchtGrundUngueltig, "höchstens %d Zeichen", gesuchtGrundMaxZeichen)
	}
	tx, err := q.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("gesucht: transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	var leserID, exemplarID *string
	var zurueck bool
	err = tx.QueryRow(ctx, `
		SELECT schueler_id::text, exemplar_id::text, rueckgabe_am IS NOT NULL
		FROM ausleihen WHERE id = $1 FOR UPDATE`, ausleiheID).Scan(&leserID, &exemplarID, &zurueck)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "", ErrAusleiheWeg
	case err != nil:
		return "", fmt.Errorf("gesucht: ausleihe lesen: %w", err)
	case zurueck:
		return "", ErrAusleiheInzwischenZurueck
	case leserID == nil:
		return "", ErrAusleiheWeg
	case exemplarID == nil:
		return "", ErrAusleiheOhneBuch
	}
	tag, err := tx.Exec(ctx, `
		UPDATE ausleihen SET gesucht_seit = COALESCE(gesucht_seit, now()), gesucht_grund = $2
		WHERE id = $1`, ausleiheID, grund)
	if err != nil {
		return "", fmt.Errorf("gesucht: ausleihe schreiben: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return "", ErrAusleiheWeg
	}
	kontext := "Als gesucht gemeldet"
	if err := schreibeProtokollEintrag(ctx, tx, protokollEintrag{
		Tabelle: "ausleihen", Aktion: "UPDATE", DatensatzID: *exemplarID,
		BearbeiterID: &bearbeiterID, Akteur: "USER", Kontext: &kontext,
		Details: map[string]any{"schueler_id": *leserID, "exemplar_id": *exemplarID, "grund": grund},
	}); err != nil {
		return "", fmt.Errorf("gesucht: protokoll: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("gesucht: commit: %w", err)
	}
	return *leserID, nil
}

// ladeGesuchteAlsMeldungen liest die offenen gesuchten Ausleihen aus den Bereichen des Kontos als
// Zeilen der Liste „Meldungen“ (Art „gesucht“): Kennung ist die der Ausleihe, erstellt die Meldung,
// Kommentar ihre Notiz. Name und Klasse des Lesers stehen dabei; die Tür gibt sie nur Konten mit
// view_students.
func ladeGesuchteAlsMeldungen(ctx context.Context, q Datenbank, kontoID string) ([]Anliegen, error) {
	rows, err := q.Query(ctx, `
		SELECT a.id::text, t.titel, t.id::text, COALESCE(t.isbn, ''), COALESCE(t.cover_url, ''),
		       COALESCE(l.klasse, ''), COALESCE(a.gesucht_grund, ''), a.gesucht_seit,
		       l.id::text, btrim(l.vorname || ' ' || l.nachname), l.art, COALESCE(e.barcode_id, ''), e.id::text
		FROM ausleihen a
		JOIN buecher_exemplare e ON e.id = a.exemplar_id
		JOIN buecher_titel t ON t.id = e.titel_id
		JOIN leser l ON l.id = a.schueler_id
		WHERE a.gesucht_seit IS NOT NULL AND a.rueckgabe_am IS NULL AND `+sqlKontoSiehtTitel("t", "$1")+`
		ORDER BY a.gesucht_seit, a.id`, kontoID)
	if err != nil {
		return nil, fmt.Errorf("gesuchte lesen: %w", err)
	}
	return pgx.CollectRows(rows, func(z pgx.CollectableRow) (Anliegen, error) {
		m := Anliegen{Art: "gesucht"}
		err := z.Scan(&m.ID, &m.TitelText, &m.TitelID, &m.ISBN, &m.CoverURL, &m.Klasse, &m.Kommentar,
			&m.ErstelltAm, &m.LeserID, &m.LeserName, &m.LeserArt, &m.BarcodeID, &m.ExemplarID)
		return m, err
	})
}

// zaehleGesuchte zählt die offenen gesuchten Ausleihen aus den Bereichen des Kontos.
func zaehleGesuchte(ctx context.Context, q Datenbank, kontoID string) (int, error) {
	var n int
	err := q.QueryRow(ctx, `
		SELECT count(*)::int FROM ausleihen a
		JOIN buecher_exemplare e ON e.id = a.exemplar_id
		JOIN buecher_titel t ON t.id = e.titel_id
		WHERE a.gesucht_seit IS NOT NULL AND a.rueckgabe_am IS NULL AND `+sqlKontoSiehtTitel("t", "$1"), kontoID).Scan(&n)
	return n, err
}
