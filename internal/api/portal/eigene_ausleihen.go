package portal

import (
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/repository"
)

// EigeneAusleihen liefert der angemeldeten Person, was gerade auf sie ausgeliehen ist, dieselbe
// Liste wie in ihrer Leserakte. Wessen Ausleihen es sind, sagt allein die Sitzung.
// GET /api/ausleihen/eigene, Muster und Recht wie GET /api/anliegen/eigene.
func (t *Tueren) EigeneAusleihen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kontoID, ok := kontoDerSitzung(w, r)
		if !ok {
			return
		}
		leserID, err := repository.LadeLeserIDVonKonto(r.Context(), t.DB.Pool, kontoID)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		// Ein Konto behält seinen Zugang, wenn seine Leserzeile gelöscht wird: Ohne Leser ist
		// nichts ausgeliehen, und die leere Kennung scheiterte in der Abfrage.
		if leserID == "" {
			tuer.AntworteJSON(w, http.StatusOK, []repository.LaufendeAusleihe{})
			return
		}
		ausleihen, err := repository.NewLeserAbfragen(t.DB.Pool).LadeLaufendeAusleihen(r.Context(), leserID)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		tuer.AntworteJSON(w, http.StatusOK, ausleihen)
	}
}
