package portal

import (
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
)

// schulAntwort nennt die Schule, wie sie auf ihren Briefen steht.
type schulAntwort struct {
	Name    string `json:"name"`
	Strasse string `json:"strasse"`
	PLZ     string `json:"plz"`
	Ort     string `json:"ort"`
}

// Schule liefert Name und Anschrift der Schule. Der Katalog und der Monitor tragen den Namen und
// haben keine Anmeldung; beides ist öffentlich bekannt.
func (t *Tueren) Schule() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		schule, err := tuer.LadeSchule(r.Context(), t.DB.Pool)
		if err != nil {
			return apierrors.Internal(tuer.MeldungEinstellungenUnlesbar, err)
		}
		tuer.AntworteJSON(w, http.StatusOK, schulAntwort(schule))
		return nil
	})
}
