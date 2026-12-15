package druck

import (
	"context"
	"log/slog"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pdf"
	"bibliothek/internal/repository"
)

// Etikettenboegen liefert je Etikettenformat den Stand des angefangenen Bogens: das Feld, auf dem
// der nächste Druck beginnt, und die zuletzt gedruckte Schriftgröße der Signatur. Druck-Center und
// Schülerdatei setzen damit die Startposition.
// GET /api/print/etikettenboegen
func (t *Tueren) Etikettenboegen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		boegen, err := repository.LadeEtikettenboegen(r.Context(), t.DB.Pool)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		tuer.AntworteJSON(w, http.StatusOK, boegen)
	}
}

// schreibeBogenstand hält nach einem Druck fest, auf welchem Feld des Bogens der nächste beginnt,
// und mit schrift über 0 die Schriftgröße der Signatur. Scheitert das, gilt der Druck trotzdem: Das
// PDF ist fertig, und die Startposition lässt sich von Hand setzen.
func (t *Tueren) schreibeBogenstand(ctx context.Context, formatID string, start, belegt int, schrift float64) {
	stand := repository.Etikettenbogen{NaechstesFeld: naechstesFeld(formatID, start, belegt), SignaturSchrift: schrift}
	if err := repository.SchreibeEtikettenbogen(ctx, t.DB.Pool, formatID, stand); err != nil {
		slog.Error("Etikettenbogen: Das nächste freie Feld ist nicht gespeichert",
			"format", formatID, "naechstes_feld", stand.NaechstesFeld, "fehler", err)
	}
}

// naechstesFeld ist das Feld hinter dem letzten belegten, wenn der Druck auf start begann; nach
// einem vollen Bogen ist es wieder das erste. Das Format hat pruefeBogenParameter geprüft.
func naechstesFeld(formatID string, start, belegt int) int {
	format, _ := pdf.FindeEtikettFormat(formatID)
	return (start-1+belegt)%(format.Spalten*format.Zeilen) + 1
}
