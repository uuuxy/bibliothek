package api

import (
	"context"
	"errors"
	"net/http"

	"bibliothek/apierrors"

	"github.com/jackc/pgx/v5"
)

// BestaetigenRequest ist der Body von PUT /api/bestellungen/{id}/bestaetigen.
type BestaetigenRequest struct {
	// EtikettenGroesse: welche Etikettengröße der Lieferant (laut externer Rückmeldung,
	// z. B. per Musterbuch-Link) letztlich gewählt/gedruckt hat.
	EtikettenGroesse string `json:"etiketten_groesse"`
	// EtikettenFormat: bei 'klein' zusätzlich das Bogenraster (siehe LabelFormatAuswahl).
	// Optional — wer nachträgt, weiß es nicht immer.
	EtikettenFormat string `json:"etiketten_format"`
}

// bestellungImBestaetigungsweg beantwortet für BEIDE Bestätigungs-Handler dieselbe Frage:
// Gehört diese Bestellung überhaupt zum Bestätigungs-Weg?
//
// Zwei Wege führen dorthin, und beide zählen:
//
//   - Die Bestellung IST mit einem Link rausgegangen (Token vorhanden). Daran ändert ein
//     späterer Wechsel des Hauptlieferanten nichts — sie wartet weiter auf Bestätigung.
//     Über das heutige Merkmal des Lieferanten gefragt, verlöre sie ihren Bestätigen-
//     Schritt in dem Moment, in dem jemand anderes Hauptlieferant wird.
//   - Ihr Lieferant ist der heutige Hauptlieferant, die Bestellung hat aber noch keinen
//     Link — der Fall, für den es NeuerBestaetigungsLinkHandler gibt (beim Bestellen war
//     noch keine öffentliche Adresse hinterlegt).
//
// COALESCE gegen lieferant_id IS NULL (ON DELETE SET NULL, Migration 037): Eine Bestellung
// überlebt den gelöschten Lieferanten als Beleg, ein NULL-Scan in bool würde das sonst mit
// einem 500 abbrechen (Bugklasse NULL-Scan, docs/sweeps.md).
func (s *Server) bestellungImBestaetigungsweg(ctx context.Context, id string) (bool, error) {
	var ok bool
	err := s.DB.Pool.QueryRow(ctx, `
		SELECT b.bestaetigungs_token_hash IS NOT NULL OR coalesce(l.ist_hauptlieferant, false)
		FROM bestellungen_verlauf b
		LEFT JOIN lieferanten l ON l.id = b.lieferant_id
		WHERE b.id = $1
	`, id).Scan(&ok)
	return ok, err
}

// BestaetigenBestellungHandler trägt einen rein externen Vorgang nach: Lieferanten wie
// Musterbuch wählen über ihren eigenen Link die Etikettengröße und bestätigen die
// Bestellung selbst — Bibliosys bekommt davon keine automatische Rückmeldung. Dieser
// Endpunkt lässt jemanden aus der Bibliothek diesen Status manuell nachtragen, damit er
// in der Bestellhistorie sichtbar ist.
func (s *Server) BestaetigenBestellungHandler() http.HandlerFunc {
	return s.bestaetigenBestellung
}

// bestaetigenBestellung steht auf der obersten Ebene und nicht als Closure in
// BestaetigenBestellungHandler.
//
// Das ist keine Stilfrage: Für die Cognitive-Complexity-Messung zählt eine Closure als
// eigene Verschachtelungsebene, und dadurch wiegt jedes `if` in diesem Rumpf eins mehr.
// Als Closure kam die Funktion auf 18 und riss die Schwelle von 15 — obwohl sie nichts
// weiter tut als sechs Vorbedingungen der Reihe nach abzuräumen. Verschoben, nicht
// zerschnitten: Die Abfolge bleibt am Stück lesbar (vgl. die übrigen Handler).
func (s *Server) bestaetigenBestellung(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		apierrors.SendHTTPError(w, http.StatusBadRequest, errors.New("missing bestellung id"))
		return
	}

	var req BestaetigenRequest
	if !DecodeAndValidate(w, r, &req) {
		return
	}
	if req.EtikettenGroesse != "klein" && req.EtikettenGroesse != "gross" {
		apierrors.SendHTTPError(w, http.StatusBadRequest, errors.New("etiketten_groesse muss 'klein' oder 'gross' sein"))
		return
	}
	if !istBekanntesEtikettFormat(req.EtikettenFormat) {
		apierrors.SendHTTPError(w, http.StatusBadRequest, errors.New("unbekanntes etiketten_format"))
		return
	}

	ctx := r.Context()

	imBestaetigungsweg, err := s.bestellungImBestaetigungsweg(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			apierrors.SendHTTPError(w, http.StatusNotFound, errors.New("bestellung not found"))
			return
		}
		apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
		return
	}

	if !imBestaetigungsweg {
		apierrors.SendHTTPError(w, http.StatusBadRequest, errors.New("diese bestellung hat keinen bestaetigungsschritt"))
		return
	}

	// 'bibliothek' hält fest, dass hier jemand aus dem Haus nachgetragen hat. Über den
	// Link bestätigt der Lieferant selbst und die Spalte trägt 'lieferant' — dieselbe
	// Statuszeile, aber eine andere Aussage.
	bereits, err := s.bestaetigeBestellung(ctx, id, req.EtikettenGroesse, req.EtikettenFormat, "bibliothek")
	if err != nil {
		apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
		return
	}
	if bereits {
		apierrors.SendHTTPError(w, http.StatusConflict, errors.New("bestellung ist bereits bestaetigt"))
		return
	}

	RespondJSON(w, http.StatusOK, map[string]any{
		"status":            "success",
		"etiketten_groesse": req.EtikettenGroesse,
	})
}

// bestaetigeBestellung trägt die Bestätigung ein und meldet über bereits=true, dass sie
// schon vorlag. Beide Wege — Link und manueller Nachtrag — laufen hier durch, damit es
// nur EINE Stelle gibt, an der der Zustand kippt.
//
// bestaetigt_am IS NULL macht das atomar: Bestätigen der Lieferant und die Bibliothek
// gleichzeitig (oder zwei Arbeitsplätze im Multi-PC-Betrieb), gewinnt genau einer — der
// andere bekommt 409, statt den Eintrag still zu überschreiben. Eine getrennte
// Vorab-Prüfung hätte zwischen SELECT und UPDATE ein Wettlauf-Fenster.
//
// groesse darf leer sein: Über den Link ist die Etikettengröße nur eine Notiz, kein
// Pflichtfeld. NULLIF hält die Spalte dann auf NULL, wie es der CHECK verlangt.
func (s *Server) bestaetigeBestellung(ctx context.Context, bestellungID, groesse, format, durch string) (bereits bool, err error) {
	tag, err := s.DB.Pool.Exec(ctx, `
		UPDATE bestellungen_verlauf
		SET bestaetigt_am = now(), etiketten_groesse = NULLIF($1, ''),
		    etiketten_format = NULLIF($2, ''), bestaetigt_durch = $3
		WHERE id = $4 AND bestaetigt_am IS NULL
	`, groesse, format, durch, bestellungID)
	if err != nil {
		return false, err
	}
	// Kein Löschpfad für bestellungen_verlauf existiert — 0 betroffene Zeilen nach der
	// Existenzprüfung des Aufrufers heißt daher immer: schon bestätigt.
	return tag.RowsAffected() == 0, nil
}
