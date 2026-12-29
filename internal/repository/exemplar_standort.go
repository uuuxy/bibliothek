package repository

import (
	"context"
	"fmt"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/betrag"
)

// Der Standort eines Exemplars: wo es steht, wenn nicht an seinem Platz nach der Signatur. Die
// Übernahme aus der bisherigen Bibliothekssoftware schreibt ihn beim Anlegen (internal/altsoftware);
// wie er danach gesetzt, geerbt und protokolliert wird, steht in exemplar_freitext.go. Von Hand wird er
// geändert wie das Eigentum: Exemplare eines Titels markieren, einen Wert für alle setzen. Ein einzelnes
// Exemplar ist eine Liste mit einem Eintrag.
//
// Der Standort wirkt auf keine Rechnung und kein Papier. Einen Grund verlangt die Tür deshalb nicht.

// exemplarStandortListeMax begrenzt eine Änderung wie exemplarEigentumListeMax: Beide ändern,
// was die Buchakte markiert.
const exemplarStandortListeMax = exemplarEigentumListeMax

// exemplarStandorteMax kappt die Vorschlagsliste: Freitext kann sie wachsen lassen, und die
// seltensten Werte fallen dann zuerst heraus.
const exemplarStandorteMax = 1000

// StandortAenderung ist eine Änderung für mehrere Exemplare.
type StandortAenderung struct {
	ExemplarIDs []string
	// Standort leer nimmt die Angabe weg: Das Exemplar steht dann wieder nach der Signatur.
	Standort     string
	BearbeiterID string
}

// StandortZahl ist ein Standort mit der Zahl der Exemplare im Bestand, die ihn tragen.
type StandortZahl struct {
	Standort string `json:"standort"`
	Anzahl   int    `json:"anzahl"`
}

// SetzeExemplarStandort setzt den Standort der genannten Exemplare und liefert, wie viele sich
// geändert haben und wo alle jetzt stehen. Alle oder keins: Fehlt eine Kennung, ändert sich nichts
// (ErrExemplarNichtGefunden). Ein Exemplar, das schon so steht, wird nicht noch einmal
// geschrieben und nicht protokolliert.
func SetzeExemplarStandort(ctx context.Context, q Datenbank, a StandortAenderung) (ExemplarStellen, error) {
	if err := pruefeStandortAenderung(a); err != nil {
		return ExemplarStellen{}, err
	}

	tx, err := q.Begin(ctx)
	if err != nil {
		return ExemplarStellen{}, fmt.Errorf("standort: transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	// Wie viele verschiedene Exemplare gewählt sind, zählt die Datenbank — sie liest Groß-
	// und Kleinschreibung einer Kennung als dieselbe (wie SetzeExemplarEigentum).
	var gewaehlt int
	if err := tx.QueryRow(ctx, `SELECT count(DISTINCT k)::int FROM unnest($1::uuid[]) k`, a.ExemplarIDs).
		Scan(&gewaehlt); err != nil {
		return ExemplarStellen{}, fmt.Errorf("standort: kennungen zählen: %w", err)
	}
	gefunden, geaendert, err := standortText.setze(ctx, tx, a.ExemplarIDs, a.Standort, a.BearbeiterID)
	if err != nil {
		return ExemplarStellen{}, err
	}
	if gefunden != gewaehlt {
		return ExemplarStellen{}, ErrExemplarNichtGefunden
	}
	return schliesseStellenAb(ctx, tx, a.ExemplarIDs, geaendert)
}

// pruefeStandortAenderung prüft die Auswahl, bevor die Datenbank gefragt wird; den Wert und die
// Person prüft exemplarFreitext.setze.
func pruefeStandortAenderung(a StandortAenderung) error {
	switch {
	case len(a.ExemplarIDs) == 0:
		return regelVerletzt(ErrStandortUngueltig, "kein Exemplar gewählt")
	case len(a.ExemplarIDs) > exemplarStandortListeMax:
		return regelVerletzt(ErrStandortUngueltig, "höchstens %s Exemplare auf einmal", betrag.Ganzzahl(exemplarStandortListeMax))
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
