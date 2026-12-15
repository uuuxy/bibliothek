package katalog

import (
	"fmt"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/repository"
)

// Systematik liefert alle Sachgruppen der Systematik (Tabelle systematik_kategorien).
func (t *Tueren) Systematik() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		kategorien, err := repository.LadeSystematikKategorien(ctx, t.DB.Pool)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("systematik laden: %w", err))
			return
		}

		type sachgruppe struct {
			ID          string `json:"id"`
			Bezeichnung string `json:"bezeichnung"`
			// Leer heißt: Die Signaturetiketten des Fachs bleiben ohne Farbe.
			EtikettFarbe string `json:"etikett_farbe"`
		}
		var sachgruppen []sachgruppe
		for _, k := range kategorien {
			sachgruppen = append(sachgruppen, sachgruppe(k))
		}

		tuer.AntworteJSON(w, http.StatusOK, sachgruppen)
	}
}

// Faecher liefert die Fächer, die an Titeln vorkommen (buecher_titel.subject), für die Auswahl
// des Fachs, wenn eine Inventur nur einen Bereich zählt („nur Mathe, Klasse 5").
func (t *Tueren) Faecher() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		faecher, err := repository.LadeFaecher(ctx, t.DB.Pool)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("fächer laden: %w", err))
			return
		}
		tuer.AntworteJSON(w, http.StatusOK, faecher)
	}
}
