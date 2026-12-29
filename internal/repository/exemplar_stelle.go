package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ExemplarStelle ist, wo ein Exemplar steht: unter welcher Signatur, der eigenen oder der seines
// Titels, und an welchem Standort, leer ohne.
type ExemplarStelle struct {
	ID       string `json:"id"`
	Signatur string `json:"signatur"`
	Standort string `json:"standort"`
}

// ExemplarStellen ist das Ergebnis einer Änderung von Signatur oder Standort: wie viele Exemplare sich
// geändert haben und wo alle gewählten jetzt stehen. Der Bücherstapel zeigt das in seinen Zeilen, ohne
// jedes Buch noch einmal zu holen.
type ExemplarStellen struct {
	Geaendert int              `json:"geaendert"`
	Exemplare []ExemplarStelle `json:"exemplare"`
}

// schliesseStellenAb liest, wo die Exemplare nach der Änderung stehen, und schließt sie ab. In dieser
// Reihenfolge: Scheitert das Lesen, ist nichts geändert, statt dass die gespeicherte Änderung als
// Fehler ankommt.
func schliesseStellenAb(ctx context.Context, tx pgx.Tx, exemplarIDs []string, geaendert int) (ExemplarStellen, error) {
	rows, err := tx.Query(ctx, `
		SELECT e.id::text, coalesce(btrim(`+sqlExemplarSignatur("e", "t")+`), ''), coalesce(e.standort, '')
		FROM buecher_exemplare e
		JOIN buecher_titel t ON t.id = e.titel_id
		WHERE e.id = ANY($1::uuid[]) ORDER BY e.id`, exemplarIDs)
	if err != nil {
		return ExemplarStellen{}, fmt.Errorf("stellen der exemplare lesen: %w", err)
	}
	stellen, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ExemplarStelle])
	if err != nil {
		return ExemplarStellen{}, fmt.Errorf("stellen der exemplare lesen: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return ExemplarStellen{}, fmt.Errorf("stellen der exemplare: commit: %w", err)
	}
	return ExemplarStellen{Geaendert: geaendert, Exemplare: stellen}, nil
}
