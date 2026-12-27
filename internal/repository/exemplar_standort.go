package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/betrag"

	"github.com/jackc/pgx/v5"
)

// Der Standort eines Exemplars: wo es steht, wenn nicht an
// seinem Platz nach der Signatur. Die Übernahme aus der bisherigen Bibliothekssoftware schreibt ihn beim Anlegen
// (internal/altsoftware), jedes andere neue Exemplar erbt ihn von den Exemplaren seines Titels
// (sqlGeerbterStandort); von Hand wird er geändert wie das Eigentum: Exemplare eines Titels
// markieren, einen Wert für alle setzen. Ein einzelnes Exemplar ist eine Liste mit einem
// Eintrag.
//
// Der Standort wirkt auf keine Rechnung und kein Papier. Einen Grund verlangt die Tür deshalb
// nicht; der alte und der neue Wert stehen im Protokoll, damit eine Änderung für viele
// Exemplare zurückzuverfolgen ist.

// ExemplarStandortMaxZeichen ist die Länge, die chk_exemplar_standort zulässt (wie das Feld der bisherigen Bibliothekssoftware).
const ExemplarStandortMaxZeichen = 255

// exemplarStandortListeMax begrenzt eine Änderung wie exemplarEigentumListeMax: Beide ändern,
// was die Buchakte markiert.
const exemplarStandortListeMax = exemplarEigentumListeMax

// exemplarStandorteMax kappt die Vorschlagsliste: Freitext kann sie wachsen lassen, und die
// seltensten Werte fallen dann zuerst heraus.
const exemplarStandorteMax = 1000

// ErrStandortUngueltig ist eine Eingabe, die die Tür nicht annimmt (400).
var ErrStandortUngueltig = errors.New("standort ungültig")

// StandortAenderung ist eine Änderung für mehrere Exemplare.
type StandortAenderung struct {
	ExemplarIDs []string
	// Standort leer nimmt die Angabe weg: Das Exemplar steht dann wieder nach der Signatur.
	Standort     string
	BearbeiterID string
}

// Standortangabe ist, was die Titelmaske zum Standort sagt: ein Wert für alle Exemplare des
// Titels, die nicht ausgesondert sind. Bestellte gehören dazu, damit sie nicht mit einem alten
// Standort eintreffen. Leer nimmt ihn allen weg.
type Standortangabe struct {
	Standort     string
	BearbeiterID string
}

// StandortZahl ist ein Standort mit der Zahl der Exemplare im Bestand, die ihn tragen.
type StandortZahl struct {
	Standort string `json:"standort"`
	Anzahl   int    `json:"anzahl"`
}

// sqlGeerbterStandort ist der Standort, den ein neues Exemplar eines Titels bekommt: der, den
// alle Exemplare des Titels im Bestand tragen. Trägt eines keinen oder einen anderen, oder hat
// der Titel kein Exemplar im Bestand, ist der Ausdruck NULL, und das neue steht nach der
// Signatur. Jeder Weg, der ein Exemplar zu einem Titel anlegt, setzt ihn als Wert der Spalte
// ein; die Übernahme aus der bisherigen Bibliothekssoftware bringt den Standort je Exemplar selbst mit.
//
// titel ist die Kennung des Titels in der umgebenden Anweisung, als Parameter oder Spalte.
// Der Alias e gehört hier den vorhandenen Exemplaren: Eine Spalte über e bände sich an sie.
func sqlGeerbterStandort(titel string) string {
	return `(SELECT min(e.standort) FROM buecher_exemplare e
		WHERE e.titel_id = ` + titel + ` AND ` + SQLExemplarImBestand + `
		HAVING count(*) = count(e.standort) AND count(DISTINCT e.standort) = 1)`
}

// ladeGeerbteStandorte liest sqlGeerbterStandort je Titel für den Weg, der seine Zeilen ohne
// SQL-Ausdruck schreibt (CopyFrom der Bestellung). Der Schlüssel ist die Kennung, wie der
// Aufrufer sie schreibt; ein Titel ohne Erbe fehlt in der Antwort.
func ladeGeerbteStandorte(ctx context.Context, q Datenbank, titelIDs []string) (map[string]string, error) {
	rows, err := q.Query(ctx, `
		SELECT roh, standort
		FROM (SELECT u.roh, `+sqlGeerbterStandort("u.roh::uuid")+` AS standort
		      FROM (SELECT DISTINCT unnest($1::text[]) AS roh) u) erbe
		WHERE standort IS NOT NULL`, titelIDs)
	if err != nil {
		return nil, fmt.Errorf("geerbte standorte lesen: %w", err)
	}
	defer rows.Close()
	jeTitel := make(map[string]string)
	for rows.Next() {
		var titelID, standort string
		if err := rows.Scan(&titelID, &standort); err != nil {
			return nil, fmt.Errorf("geerbte standorte lesen: %w", err)
		}
		jeTitel[titelID] = standort
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("geerbte standorte lesen: %w", err)
	}
	return jeTitel, nil
}

// SetzeExemplarStandort setzt den Standort der genannten Exemplare und liefert, wie viele sich
// geändert haben. Alle oder keins: Fehlt eine Kennung, ändert sich nichts
// (ErrExemplarNichtGefunden). Ein Exemplar, das schon so steht, wird nicht noch einmal
// geschrieben und nicht protokolliert.
func SetzeExemplarStandort(ctx context.Context, q Datenbank, a StandortAenderung) (int, error) {
	// Die Datenbank lässt Leerraum am Rand eines Werts zu; ohne das Kürzen stünde derselbe
	// Standort zweimal in der Vorschlagsliste.
	a.Standort = strings.TrimSpace(a.Standort)
	if err := pruefeStandortAenderung(a); err != nil {
		return 0, err
	}

	tx, err := q.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("standort: transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	// Wie viele verschiedene Exemplare gewählt sind, zählt die Datenbank — sie liest Groß-
	// und Kleinschreibung einer Kennung als dieselbe (wie SetzeExemplarEigentum).
	var gewaehlt int
	if err := tx.QueryRow(ctx, `SELECT count(DISTINCT k)::int FROM unnest($1::uuid[]) k`, a.ExemplarIDs).
		Scan(&gewaehlt); err != nil {
		return 0, fmt.Errorf("standort: kennungen zählen: %w", err)
	}
	alle, err := sperreStandortStand(ctx, tx, a.ExemplarIDs)
	if err != nil {
		return 0, err
	}
	if len(alle) != gewaehlt {
		return 0, ErrExemplarNichtGefunden
	}

	geaendert, err := schreibeStandorte(ctx, tx, alle, a)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("standort: commit: %w", err)
	}
	return geaendert, nil
}

// setzeStandortDesTitels gibt in der Transaktion der Titelmaske allen Exemplaren des Titels,
// die nicht ausgesondert sind, den Standort der Angabe. Hat der Titel keins, gäbe es keinen Ort
// für den Wert: Statt ihn still zu verwerfen, lehnt die Tür ab.
func setzeStandortDesTitels(ctx context.Context, tx pgx.Tx, titelID string, angabe Standortangabe) error {
	a := StandortAenderung{Standort: strings.TrimSpace(angabe.Standort), BearbeiterID: angabe.BearbeiterID}
	if a.BearbeiterID == "" {
		return regelVerletzt(ErrStandortUngueltig, "ohne Bearbeiter")
	}
	if err := pruefeStandortWert(a.Standort); err != nil {
		return err
	}
	var ids []string
	if err := tx.QueryRow(ctx, `
		SELECT coalesce(array_agg(id::text), '{}') FROM buecher_exemplare
		WHERE titel_id = $1 AND NOT ist_ausgesondert`, titelID).Scan(&ids); err != nil {
		return fmt.Errorf("standort des titels: exemplare lesen: %w", err)
	}
	if len(ids) == 0 {
		if a.Standort == "" {
			return nil
		}
		return standortOhneExemplar()
	}
	alle, err := sperreStandortStand(ctx, tx, ids)
	if err != nil {
		return err
	}
	_, err = schreibeStandorte(ctx, tx, alle, a)
	return err
}

// setzeStandortBeimAnlegen gibt den Exemplaren, die das Anlegen eines Titels eben angelegt hat,
// den Standort der Maske. Wie bei der Übernahme aus der bisherigen Bibliothekssoftware steht er von Anfang an da und ist
// keine Änderung fürs Protokoll.
func setzeStandortBeimAnlegen(ctx context.Context, q Datenbank, titelID, standort string) error {
	standort = strings.TrimSpace(standort)
	if standort == "" {
		return nil
	}
	if err := pruefeStandortWert(standort); err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `UPDATE buecher_exemplare SET standort = $2 WHERE titel_id = $1 AND NOT ist_ausgesondert`,
		titelID, standort)
	if err != nil {
		return fmt.Errorf("standort beim anlegen: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return standortOhneExemplar()
	}
	return nil
}

// standortOhneExemplar lehnt einen Standort für einen Titel ohne Exemplar ab: Es gäbe keinen Ort
// für den Wert, und ein still verworfener sähe gespeichert aus.
func standortOhneExemplar() error {
	return regelVerletzt(ErrStandortUngueltig, "der Titel hat kein Exemplar. Bitte den Bestand eintragen oder das Feld leeren")
}

// schreibeStandorte setzt den Standort an jedem gesperrten Exemplar, das noch anders steht, und
// liefert ihre Zahl.
func schreibeStandorte(ctx context.Context, tx pgx.Tx, alle []standortStand, a StandortAenderung) (int, error) {
	geaendert := 0
	for _, s := range alle {
		if s.standort == a.Standort {
			continue
		}
		if err := schreibeStandort(ctx, tx, s, a); err != nil {
			return 0, err
		}
		geaendert++
	}
	return geaendert, nil
}

// standortStand ist der Standort eines Exemplars vor der Änderung.
type standortStand struct{ id, standort string }

// sperreStandortStand sperrt die Exemplare in fester Reihenfolge, damit sich zwei Änderungen
// mit überlappender Auswahl nicht verklemmen, und liest dabei den alten Wert fürs Protokoll.
func sperreStandortStand(ctx context.Context, tx pgx.Tx, exemplarIDs []string) ([]standortStand, error) {
	rows, err := tx.Query(ctx, `
		SELECT id::text, coalesce(standort, '')
		FROM buecher_exemplare WHERE id = ANY($1::uuid[]) ORDER BY id FOR UPDATE`, exemplarIDs)
	if err != nil {
		return nil, fmt.Errorf("standort: sperren: %w", err)
	}
	var alle []standortStand
	for rows.Next() {
		var s standortStand
		if err := rows.Scan(&s.id, &s.standort); err != nil {
			rows.Close()
			return nil, fmt.Errorf("standort: alten stand lesen: %w", err)
		}
		alle = append(alle, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("standort: alten stand lesen: %w", err)
	}
	return alle, nil
}

// schreibeStandort setzt den Standort eines Exemplars und schreibt den Eintrag mit altem und
// neuem Wert ins Protokoll.
func schreibeStandort(ctx context.Context, tx pgx.Tx, s standortStand, a StandortAenderung) error {
	tag, err := tx.Exec(ctx, `UPDATE buecher_exemplare SET standort = NULLIF($2, '') WHERE id = $1`,
		s.id, a.Standort)
	if err != nil {
		return fmt.Errorf("standort: exemplar %s: %w", s.id, err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("standort: exemplar %s: %d zeilen statt 1", s.id, tag.RowsAffected())
	}
	kontext := "Standort geändert"
	if err := schreibeProtokollEintrag(ctx, tx, protokollEintrag{
		Tabelle: "buecher_exemplare", Aktion: "UPDATE", DatensatzID: s.id,
		BearbeiterID: &a.BearbeiterID, Akteur: "USER", Kontext: &kontext,
		Details: map[string]any{"standort_alt": s.standort, "standort_neu": a.Standort},
	}); err != nil {
		return fmt.Errorf("standort: protokoll: %w", err)
	}
	return nil
}

// pruefeStandortAenderung prüft die Eingabe, bevor die Datenbank gefragt wird.
func pruefeStandortAenderung(a StandortAenderung) error {
	switch {
	case len(a.ExemplarIDs) == 0:
		return regelVerletzt(ErrStandortUngueltig, "kein Exemplar gewählt")
	case len(a.ExemplarIDs) > exemplarStandortListeMax:
		return regelVerletzt(ErrStandortUngueltig, "höchstens %s Exemplare auf einmal", betrag.Ganzzahl(exemplarStandortListeMax))
	case a.BearbeiterID == "":
		return regelVerletzt(ErrStandortUngueltig, "ohne Bearbeiter")
	}
	return pruefeStandortWert(a.Standort)
}

// pruefeStandortWert prüft die Länge eines Standorts, auf jedem Weg, der ihn schreibt. Sie zählt
// in Zeichen wie char_length in chk_exemplar_standort.
func pruefeStandortWert(standort string) error {
	if utf8.RuneCountInString(standort) > ExemplarStandortMaxZeichen {
		return regelVerletzt(ErrStandortUngueltig, "höchstens %d Zeichen", ExemplarStandortMaxZeichen)
	}
	return nil
}

// LadeExemplarStandorte nennt die Standorte, die an Exemplaren im Bestand vorkommen, den
// häufigsten zuerst — die Vorschläge des Dialogs „Standort ändern". Ein Wert, den nur noch
// ausgesonderte Exemplare tragen, wird nicht mehr vorgeschlagen.
func LadeExemplarStandorte(ctx context.Context, q Datenbank) ([]StandortZahl, error) {
	rows, err := q.Query(ctx, `
		SELECT e.standort, count(*)::int
		FROM buecher_exemplare e
		WHERE e.standort IS NOT NULL AND `+SQLExemplarImBestand+`
		GROUP BY e.standort
		ORDER BY count(*) DESC, e.standort COLLATE deutsch
		LIMIT $1`, exemplarStandorteMax)
	if err != nil {
		return nil, fmt.Errorf("standorte lesen: %w", err)
	}
	defer rows.Close()
	liste := []StandortZahl{}
	for rows.Next() {
		var z StandortZahl
		if err := rows.Scan(&z.Standort, &z.Anzahl); err != nil {
			return nil, fmt.Errorf("standorte lesen: %w", err)
		}
		liste = append(liste, z)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("standorte lesen: %w", err)
	}
	return liste, nil
}

// ladeStandorteDerTitel zählt je Titel die Standorte seiner Exemplare im Bestand, für die Spalte
// „Standort" der Titel-Verwaltung. Dieselbe Grenze wie die Zahl „Bestand" daneben
// (SQLExemplarImBestand): Die Zahlen einer Zeile sind höchstens so groß wie ihr Bestand. Ein
// Titel ohne Standort steht nicht in der Antwort.
func ladeStandorteDerTitel(ctx context.Context, q Datenbank, titelIDs []string) (map[string][]StandortZahl, error) {
	jeTitel := make(map[string][]StandortZahl)
	if len(titelIDs) == 0 {
		return jeTitel, nil
	}
	rows, err := q.Query(ctx, `
		SELECT e.titel_id::text, e.standort, count(*)::int
		FROM buecher_exemplare e
		WHERE e.titel_id = ANY($1::uuid[]) AND e.standort IS NOT NULL AND `+SQLExemplarImBestand+`
		GROUP BY e.titel_id, e.standort
		ORDER BY e.titel_id, count(*) DESC, e.standort COLLATE deutsch`, titelIDs)
	if err != nil {
		return nil, fmt.Errorf("standorte der titel lesen: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var titelID string
		var z StandortZahl
		if err := rows.Scan(&titelID, &z.Standort, &z.Anzahl); err != nil {
			return nil, fmt.Errorf("standorte der titel lesen: %w", err)
		}
		jeTitel[titelID] = append(jeTitel[titelID], z)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("standorte der titel lesen: %w", err)
	}
	return jeTitel, nil
}
