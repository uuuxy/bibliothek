package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Standort und Hinweis beim Scannen sind Freitext am Exemplar, und beide gehen dieselben Wege: Die
// Titelmaske setzt sie für alle Exemplare eines Titels, die Buchakte an einem oder mehreren
// markierten, und jedes neue Exemplar erbt sie von den vorhandenen seines Titels. Der alte und der
// neue Wert stehen im Protokoll, damit eine Änderung für viele Exemplare zurückzuverfolgen ist.

// ExemplarFreitextMaxZeichen ist die Länge, die chk_exemplar_standort und chk_exemplar_hinweis zulassen.
const ExemplarFreitextMaxZeichen = 255

// ErrStandortUngueltig und ErrHinweisUngueltig sind Eingaben, die die Tür nicht annimmt (400).
var (
	ErrStandortUngueltig = errors.New("standort ungültig")
	ErrHinweisUngueltig  = errors.New("hinweis ungültig")
)

// exemplarFreitext ist eine dieser Spalten von buecher_exemplare.
type exemplarFreitext struct {
	// spalte heißt im Protokoll <spalte>_alt und <spalte>_neu.
	spalte string
	// kontext ist der Satz, unter dem eine Änderung im Protokoll steht.
	kontext string
	// fehler ist die Ablehnung einer Eingabe, an der die Tür ihren Satz erkennt.
	fehler error
}

var (
	// standortText: wo das Exemplar steht, wenn nicht an seinem Platz nach der Signatur.
	standortText = exemplarFreitext{"standort", "Standort geändert", ErrStandortUngueltig}
	// hinweisText: was die Theke zeigt, sobald das Exemplar gescannt wird.
	hinweisText = exemplarFreitext{"hinweis", "Hinweis beim Scannen geändert", ErrHinweisUngueltig}
)

// HinweisZahl ist ein Hinweis beim Scannen mit der Zahl der Exemplare im Bestand, die ihn tragen.
type HinweisZahl struct {
	Hinweis string `json:"hinweis"`
	Anzahl  int    `json:"anzahl"`
}

// Exemplarangabe ist, was die Titelmaske zu allen Exemplaren des Titels sagt, die nicht ausgesondert
// sind. Bestellte gehören dazu, damit sie nicht mit einem alten Wert eintreffen. nil sagt zu dem Feld
// nichts und lässt es, wie es ist; leer nimmt es allen weg.
type Exemplarangabe struct {
	Standort     *string
	Hinweis      *string
	BearbeiterID string
}

// sqlGeerbt ist der Wert, den ein neues Exemplar eines Titels bekommt: der, den alle Exemplare des
// Titels im Bestand tragen. Trägt eines keinen oder einen anderen, oder hat der Titel kein Exemplar
// im Bestand, ist der Ausdruck NULL.
//
// titel ist die Kennung des Titels in der umgebenden Anweisung, als Parameter oder Spalte.
// Der Alias e gehört hier den vorhandenen Exemplaren: Eine Spalte über e bände sich an sie.
func (f exemplarFreitext) sqlGeerbt(titel string) string {
	return `(SELECT min(e.` + f.spalte + `) FROM buecher_exemplare e
		WHERE e.titel_id = ` + titel + ` AND ` + SQLExemplarImBestand + `
		HAVING count(*) = count(e.` + f.spalte + `) AND count(DISTINCT e.` + f.spalte + `) = 1)`
}

// sqlGeerbteTexte sind Standort und Hinweis eines neuen Exemplars (sqlGeerbt), in dieser Reihenfolge.
// Jeder Weg, der ein Exemplar zu einem Titel anlegt, setzt sie als Werte der beiden Spalten ein; die
// Übernahme aus der bisherigen Bibliothekssoftware bringt sie je Exemplar selbst mit.
func sqlGeerbteTexte(titel string) string {
	return standortText.sqlGeerbt(titel) + ", " + hinweisText.sqlGeerbt(titel)
}

// geerbteTexte sind Standort und Hinweis, die ein neues Exemplar erbt, leer ohne Erbe.
type geerbteTexte struct{ standort, hinweis string }

// ladeGeerbteTexte liest sqlGeerbteTexte je Titel für den Weg, der seine Zeilen ohne SQL-Ausdruck
// schreibt (CopyFrom der Bestellung). Der Schlüssel ist die Kennung, wie der Aufrufer sie schreibt.
func ladeGeerbteTexte(ctx context.Context, q Datenbank, titelIDs []string) (map[string]geerbteTexte, error) {
	rows, err := q.Query(ctx, `
		SELECT roh, coalesce(standort, ''), coalesce(hinweis, '')
		FROM (SELECT DISTINCT unnest($1::text[]) AS roh) u
		CROSS JOIN LATERAL (SELECT `+sqlGeerbteTexte("u.roh::uuid")+`) erbe(standort, hinweis)`, titelIDs)
	if err != nil {
		return nil, fmt.Errorf("geerbte texte lesen: %w", err)
	}
	defer rows.Close()
	jeTitel := make(map[string]geerbteTexte)
	for rows.Next() {
		var titelID string
		var erbe geerbteTexte
		if err := rows.Scan(&titelID, &erbe.standort, &erbe.hinweis); err != nil {
			return nil, fmt.Errorf("geerbte texte lesen: %w", err)
		}
		jeTitel[titelID] = erbe
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("geerbte texte lesen: %w", err)
	}
	return jeTitel, nil
}

// setzeExemplarangabe schreibt in der Transaktion der Titelmaske, was die Angabe nennt.
func setzeExemplarangabe(ctx context.Context, tx pgx.Tx, titelID string, angabe Exemplarangabe) error {
	if angabe.Standort != nil {
		if err := standortText.setzeAmTitel(ctx, tx, titelID, *angabe.Standort, angabe.BearbeiterID); err != nil {
			return err
		}
	}
	if angabe.Hinweis != nil {
		return hinweisText.setzeAmTitel(ctx, tx, titelID, *angabe.Hinweis, angabe.BearbeiterID)
	}
	return nil
}

// setzeAmTitel gibt allen Exemplaren des Titels, die nicht ausgesondert sind, den Wert. Hat der Titel
// keins, gäbe es keinen Ort dafür: Statt ihn still zu verwerfen, lehnt die Tür ab.
func (f exemplarFreitext) setzeAmTitel(ctx context.Context, tx pgx.Tx, titelID, wert, bearbeiterID string) error {
	var ids []string
	if err := tx.QueryRow(ctx, `
		SELECT coalesce(array_agg(id::text), '{}') FROM buecher_exemplare
		WHERE titel_id = $1 AND NOT ist_ausgesondert`, titelID).Scan(&ids); err != nil {
		return fmt.Errorf("%s des titels: exemplare lesen: %w", f.spalte, err)
	}
	if len(ids) == 0 {
		if strings.TrimSpace(wert) == "" {
			return nil
		}
		return f.ohneExemplar()
	}
	_, _, err := f.setze(ctx, tx, ids, wert, bearbeiterID)
	return err
}

// setzeBeimAnlegen gibt den Exemplaren, die das Anlegen eines Titels eben angelegt hat, den Wert der
// Maske. Wie bei der Übernahme aus der bisherigen Bibliothekssoftware steht er von Anfang an da und
// ist keine Änderung fürs Protokoll.
func (f exemplarFreitext) setzeBeimAnlegen(ctx context.Context, q Datenbank, titelID, wert string) error {
	wert = strings.TrimSpace(wert)
	if wert == "" {
		return nil
	}
	if err := f.pruefe(wert); err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `UPDATE buecher_exemplare SET `+f.spalte+` = $2 WHERE titel_id = $1 AND NOT ist_ausgesondert`,
		titelID, wert)
	if err != nil {
		return fmt.Errorf("%s beim anlegen: %w", f.spalte, err)
	}
	if tag.RowsAffected() == 0 {
		return f.ohneExemplar()
	}
	return nil
}

// ohneExemplar lehnt einen Wert für einen Titel ohne Exemplar ab: Es gäbe keinen Ort dafür, und ein
// still verworfener sähe gespeichert aus.
func (f exemplarFreitext) ohneExemplar() error {
	return regelVerletzt(f.fehler, "der Titel hat kein Exemplar. Bitte den Bestand eintragen oder das Feld leeren")
}

// pruefe prüft die Länge eines Werts, auf jedem Weg, der ihn schreibt. Sie zählt in Zeichen wie
// char_length in der CHECK-Regel der Spalte.
func (f exemplarFreitext) pruefe(wert string) error {
	if utf8.RuneCountInString(wert) > ExemplarFreitextMaxZeichen {
		return regelVerletzt(f.fehler, "höchstens %d Zeichen", ExemplarFreitextMaxZeichen)
	}
	return nil
}

// setze gibt den genannten Exemplaren den Wert, leer nimmt ihn weg. Es liefert, wie viele Exemplare es
// zu den Kennungen gibt und wie viele sich geändert haben: Eines, das den Wert schon trägt, wird nicht
// noch einmal geschrieben und nicht protokolliert.
func (f exemplarFreitext) setze(ctx context.Context, tx pgx.Tx, exemplarIDs []string, wert, bearbeiterID string) (gefunden, geaendert int, err error) {
	// Die Datenbank lässt Leerraum am Rand eines Werts zu; ohne das Kürzen stünde derselbe Wert zweimal
	// in der Vorschlagsliste.
	wert = strings.TrimSpace(wert)
	if bearbeiterID == "" {
		return 0, 0, regelVerletzt(f.fehler, "ohne Bearbeiter")
	}
	if err := f.pruefe(wert); err != nil {
		return 0, 0, err
	}
	alle, err := f.sperreStand(ctx, tx, exemplarIDs)
	if err != nil {
		return 0, 0, err
	}
	for _, s := range alle {
		if s.wert == wert {
			continue
		}
		if err := f.schreibe(ctx, tx, s, wert, bearbeiterID); err != nil {
			return 0, 0, err
		}
		geaendert++
	}
	return len(alle), geaendert, nil
}

// setzeWennGenannt gibt einem Exemplar den Wert, wenn der Aufrufer das Feld nennt; nil lässt es, wie es
// ist.
func (f exemplarFreitext) setzeWennGenannt(ctx context.Context, tx pgx.Tx, exemplarID string, wert *string, bearbeiterID string) error {
	if wert == nil {
		return nil
	}
	_, _, err := f.setze(ctx, tx, []string{exemplarID}, *wert, bearbeiterID)
	return err
}

// freitextStand ist der Wert eines Exemplars vor der Änderung.
type freitextStand struct{ id, wert string }

// sperreStand sperrt die Exemplare in fester Reihenfolge, damit sich zwei Änderungen mit
// überlappender Auswahl nicht verklemmen, und liest dabei den alten Wert fürs Protokoll.
func (f exemplarFreitext) sperreStand(ctx context.Context, tx pgx.Tx, exemplarIDs []string) ([]freitextStand, error) {
	rows, err := tx.Query(ctx, `
		SELECT id::text, coalesce(`+f.spalte+`, '')
		FROM buecher_exemplare WHERE id = ANY($1::uuid[]) ORDER BY id FOR UPDATE`, exemplarIDs)
	if err != nil {
		return nil, fmt.Errorf("%s: sperren: %w", f.spalte, err)
	}
	defer rows.Close()
	var alle []freitextStand
	for rows.Next() {
		var s freitextStand
		if err := rows.Scan(&s.id, &s.wert); err != nil {
			return nil, fmt.Errorf("%s: alten stand lesen: %w", f.spalte, err)
		}
		alle = append(alle, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: alten stand lesen: %w", f.spalte, err)
	}
	return alle, nil
}

// schreibe setzt den Wert eines Exemplars und schreibt den Eintrag mit altem und neuem Wert ins
// Protokoll.
func (f exemplarFreitext) schreibe(ctx context.Context, tx pgx.Tx, s freitextStand, wert, bearbeiterID string) error {
	tag, err := tx.Exec(ctx, `UPDATE buecher_exemplare SET `+f.spalte+` = NULLIF($2, '') WHERE id = $1`, s.id, wert)
	if err != nil {
		return fmt.Errorf("%s: exemplar %s: %w", f.spalte, s.id, err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("%s: exemplar %s: %d zeilen statt 1", f.spalte, s.id, tag.RowsAffected())
	}
	if err := schreibeProtokollEintrag(ctx, tx, protokollEintrag{
		Tabelle: "buecher_exemplare", Aktion: "UPDATE", DatensatzID: s.id,
		BearbeiterID: &bearbeiterID, Akteur: "USER", Kontext: &f.kontext,
		Details: map[string]any{f.spalte + "_alt": s.wert, f.spalte + "_neu": wert},
	}); err != nil {
		return fmt.Errorf("%s: protokoll: %w", f.spalte, err)
	}
	return nil
}

// zaehleFreitext zählt je Titel die Werte seiner Exemplare im Bestand, den häufigsten zuerst; baue macht
// aus Wert und Zahl die Form der Antwort. Dieselbe Grenze wie die Zahl „Bestand" des Titels
// (SQLExemplarImBestand): Die Zahlen sind zusammen höchstens so groß wie sie. Ein Titel ohne Wert steht
// nicht in der Antwort.
func zaehleFreitext[Z any](ctx context.Context, q Datenbank, f exemplarFreitext, titelIDs []string, baue func(wert string, anzahl int) Z) (map[string][]Z, error) {
	jeTitel := make(map[string][]Z)
	if len(titelIDs) == 0 {
		return jeTitel, nil
	}
	rows, err := q.Query(ctx, `
		SELECT e.titel_id::text, e.`+f.spalte+`, count(*)::int
		FROM buecher_exemplare e
		WHERE e.titel_id = ANY($1::uuid[]) AND e.`+f.spalte+` IS NOT NULL AND `+SQLExemplarImBestand+`
		GROUP BY e.titel_id, e.`+f.spalte+`
		ORDER BY e.titel_id, count(*) DESC, e.`+f.spalte+` COLLATE deutsch`, titelIDs)
	if err != nil {
		return nil, fmt.Errorf("%s der titel lesen: %w", f.spalte, err)
	}
	defer rows.Close()
	for rows.Next() {
		var titelID, wert string
		var anzahl int
		if err := rows.Scan(&titelID, &wert, &anzahl); err != nil {
			return nil, fmt.Errorf("%s der titel lesen: %w", f.spalte, err)
		}
		jeTitel[titelID] = append(jeTitel[titelID], baue(wert, anzahl))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s der titel lesen: %w", f.spalte, err)
	}
	return jeTitel, nil
}
