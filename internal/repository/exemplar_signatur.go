package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/betrag"

	"github.com/jackc/pgx/v5"
)

// Die eigene Signatur eines Exemplars (Migration 204): Es steht nicht unter der seines Titels, etwa
// fünf von dreißig im Klassensatz-Regal. Geändert wird sie wie der Standort: Exemplare eines Titels
// markieren, einen Wert für alle setzen. Leer, oder gleich der des Titels, nimmt sie wieder weg; das
// Exemplar folgt dann der Signatur des Titels, auch wenn die Titelmaske sie ändert. Gelesen wird
// sie überall über sqlExemplarSignatur.

// ErrSignaturUngueltig ist eine Eingabe, die die Tür nicht annimmt (400).
var ErrSignaturUngueltig = errors.New("signatur ungültig")

// exemplarSignaturMaxZeichen ist die Länge, die chk_exemplar_signatur zulässt, wie die Spalte des
// Titels.
const exemplarSignaturMaxZeichen = 255

// SignaturAenderung ist eine Signatur für mehrere Exemplare. Leer gibt ihnen die ihres Titels zurück.
type SignaturAenderung struct {
	ExemplarIDs []string
	Signatur    string
	// Kuerzel nennt je Kennung, was nach der Signatur auf dem Buchrücken steht: Exemplare verschiedener
	// Titel wechseln so zusammen das Regal, und jedes behält sein Kürzel. nil: Signatur gilt, wie sie ist.
	Kuerzel      map[string]string
	BearbeiterID string
}

// fuer ist die Aufschrift, die das Exemplar bekommt: „Nat / Bei“ aus der Signatur und seinem Kürzel.
func (a SignaturAenderung) fuer(exemplarID string) string {
	kuerzel := strings.TrimSpace(a.Kuerzel[exemplarID])
	if a.Signatur == "" || kuerzel == "" {
		return a.Signatur
	}
	return a.Signatur + SignaturTrenner + kuerzel
}

// SetzeExemplarSignatur setzt die Signatur der genannten Exemplare und liefert, wie viele sich
// geändert haben und wo alle jetzt stehen. Alle oder keins: Fehlt eine Kennung, ändert sich nichts
// (ErrExemplarNichtGefunden). Gleicht die Signatur der des Titels, trägt das Exemplar keine eigene. Ein
// Exemplar, das schon so steht, wird nicht noch einmal geschrieben und nicht protokolliert.
func SetzeExemplarSignatur(ctx context.Context, q Datenbank, a SignaturAenderung) (ExemplarStellen, error) {
	a.Signatur = strings.TrimSpace(a.Signatur)
	if err := pruefeSignaturAenderung(a); err != nil {
		return ExemplarStellen{}, err
	}
	tx, err := q.Begin(ctx)
	if err != nil {
		return ExemplarStellen{}, fmt.Errorf("signatur: transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	// Groß- und Kleinschreibung einer Kennung meinen dasselbe Exemplar (wie SetzeExemplarStandort).
	var gewaehlt int
	if err := tx.QueryRow(ctx, `SELECT count(DISTINCT k)::int FROM unnest($1::uuid[]) k`, a.ExemplarIDs).
		Scan(&gewaehlt); err != nil {
		return ExemplarStellen{}, fmt.Errorf("signatur: kennungen zählen: %w", err)
	}
	alle, err := sperreSignaturStand(ctx, tx, a.ExemplarIDs)
	if err != nil {
		return ExemplarStellen{}, err
	}
	if len(alle) != gewaehlt {
		return ExemplarStellen{}, ErrExemplarNichtGefunden
	}
	geaendert := 0
	for _, s := range alle {
		neu := a.fuer(s.id)
		if neu == s.titel {
			neu = ""
		}
		if neu == s.eigene {
			continue
		}
		if err := schreibeExemplarSignatur(ctx, tx, s, neu, a.BearbeiterID); err != nil {
			return ExemplarStellen{}, err
		}
		geaendert++
	}
	return schliesseStellenAb(ctx, tx, a.ExemplarIDs, geaendert)
}

// signaturStand ist die eigene Signatur eines Exemplars vor der Änderung, leer ohne, und die seines
// Titels.
type signaturStand struct{ id, eigene, titel string }

// sperreSignaturStand sperrt die Exemplare in fester Reihenfolge, damit sich zwei Änderungen mit
// überlappender Auswahl nicht verklemmen, und liest dabei den alten Wert fürs Protokoll.
func sperreSignaturStand(ctx context.Context, tx pgx.Tx, exemplarIDs []string) ([]signaturStand, error) {
	rows, err := tx.Query(ctx, `
		SELECT e.id::text, coalesce(e.signatur, ''), coalesce(btrim(t.signatur), '')
		FROM buecher_exemplare e
		JOIN buecher_titel t ON t.id = e.titel_id
		WHERE e.id = ANY($1::uuid[]) ORDER BY e.id FOR UPDATE OF e`, exemplarIDs)
	if err != nil {
		return nil, fmt.Errorf("signatur: sperren: %w", err)
	}
	alle, err := pgx.CollectRows(rows, func(z pgx.CollectableRow) (signaturStand, error) {
		var s signaturStand
		err := z.Scan(&s.id, &s.eigene, &s.titel)
		return s, err
	})
	if err != nil {
		return nil, fmt.Errorf("signatur: alten stand lesen: %w", err)
	}
	return alle, nil
}

// schreibeExemplarSignatur setzt die eigene Signatur eines Exemplars, leer keine, und schreibt den
// Eintrag mit altem und neuem Wert ins Protokoll.
func schreibeExemplarSignatur(ctx context.Context, tx pgx.Tx, s signaturStand, neu, bearbeiterID string) error {
	tag, err := tx.Exec(ctx, `UPDATE buecher_exemplare SET signatur = NULLIF($2, '') WHERE id = $1`, s.id, neu)
	if err != nil {
		return fmt.Errorf("signatur: exemplar %s: %w", s.id, err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("signatur: exemplar %s: %d zeilen statt 1", s.id, tag.RowsAffected())
	}
	kontext := "Signatur geändert"
	if err := schreibeProtokollEintrag(ctx, tx, protokollEintrag{
		Tabelle: "buecher_exemplare", Aktion: "UPDATE", DatensatzID: s.id,
		BearbeiterID: &bearbeiterID, Akteur: "USER", Kontext: &kontext,
		// Leer heißt: die Signatur des Titels, die daneben steht.
		Details: map[string]any{"signatur_alt": s.eigene, "signatur_neu": neu, "signatur_des_titels": s.titel},
	}); err != nil {
		return fmt.Errorf("signatur: protokoll: %w", err)
	}
	return nil
}

// pruefeSignaturAenderung prüft die Eingabe, bevor die Datenbank gefragt wird.
func pruefeSignaturAenderung(a SignaturAenderung) error {
	switch {
	case len(a.ExemplarIDs) == 0:
		return regelVerletzt(ErrSignaturUngueltig, "kein Exemplar gewählt")
	case len(a.ExemplarIDs) > exemplarEigentumListeMax:
		return regelVerletzt(ErrSignaturUngueltig, "höchstens %s Exemplare auf einmal", betrag.Ganzzahl(exemplarEigentumListeMax))
	case a.BearbeiterID == "":
		return regelVerletzt(ErrSignaturUngueltig, "ohne Bearbeiter")
	}
	for _, id := range a.ExemplarIDs {
		if utf8.RuneCountInString(a.fuer(id)) > exemplarSignaturMaxZeichen {
			return regelVerletzt(ErrSignaturUngueltig, "höchstens %d Zeichen", exemplarSignaturMaxZeichen)
		}
	}
	return nil
}

// SignaturBestand ist eine eigene Signatur von Exemplaren eines Titels mit der Zahl der Exemplare im
// Bestand, die sie tragen, und den freien und verliehenen davon, gezählt wie Verfuegbar und Verliehen
// des Titels. Standorte zählt die Standorte dieser Exemplare wie die des Titels (StandortZahl): Die
// gedruckte Bücherliste nennt sie an der Zeile dieser Signatur, nicht an der des Titels.
type SignaturBestand struct {
	Signatur   string         `json:"signatur"`
	Gesamt     int            `json:"gesamt"`
	Verfuegbar int            `json:"verfuegbar"`
	Verliehen  int            `json:"verliehen"`
	Standorte  []StandortZahl `json:"standorte,omitempty"`
}

// ladeSignaturenDerTitel liest je Titel die eigenen Signaturen seiner Exemplare im Bestand, für die
// Suche im Medienkatalog und die gedruckte Bücherliste: Dort steht das Buch an jeder Signatur, unter
// der Exemplare stehen. Ein Titel, dessen Exemplare alle seine tragen, steht nicht in der Antwort.
// Gezählt wird erst je Signatur und Standort, dann je Signatur: So kommen die Standorte mit.
func ladeSignaturenDerTitel(ctx context.Context, q Datenbank, titelIDs []string) (map[string][]SignaturBestand, error) {
	jeTitel := make(map[string][]SignaturBestand)
	if len(titelIDs) == 0 {
		return jeTitel, nil
	}
	rows, err := q.Query(ctx, `
		WITH je_standort AS (
			SELECT e.titel_id, e.signatur, e.standort, count(*) AS gesamt,
			       `+sqlFilterVerfuegbar+` AS verfuegbar, `+sqlFilterVerliehen+` AS verliehen
			FROM buecher_exemplare e
			LEFT JOIN ausleihen a ON a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
			WHERE e.titel_id = ANY($1::uuid[]) AND e.signatur IS NOT NULL AND `+SQLExemplarImBestand+`
			GROUP BY e.titel_id, e.signatur, e.standort
		)
		SELECT titel_id::text, signatur, sum(gesamt)::int, sum(verfuegbar)::int, sum(verliehen)::int,
		       COALESCE(json_agg(json_build_object('standort', standort, 'anzahl', gesamt)
		                         ORDER BY gesamt DESC, standort COLLATE deutsch)
		                FILTER (WHERE standort IS NOT NULL), '[]')
		FROM je_standort
		GROUP BY titel_id, signatur
		ORDER BY titel_id, sum(gesamt) DESC, signatur COLLATE deutsch`, titelIDs)
	if err != nil {
		return nil, fmt.Errorf("signaturen der titel lesen: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var titelID string
		var s SignaturBestand
		var standorte []byte
		if err := rows.Scan(&titelID, &s.Signatur, &s.Gesamt, &s.Verfuegbar, &s.Verliehen, &standorte); err != nil {
			return nil, fmt.Errorf("signaturen der titel lesen: %w", err)
		}
		if err := json.Unmarshal(standorte, &s.Standorte); err != nil {
			return nil, fmt.Errorf("standorte der signaturen lesen: %w", err)
		}
		jeTitel[titelID] = append(jeTitel[titelID], s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("signaturen der titel lesen: %w", err)
	}
	return jeTitel, nil
}
