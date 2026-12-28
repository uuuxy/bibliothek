package portal

import (
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
)

// schulAntwort nennt die Schule, wie sie auf ihren Briefen steht, und ob der Katalog das
// Schülerkonto anbietet.
type schulAntwort struct {
	Name          string `json:"name"`
	Strasse       string `json:"strasse"`
	PLZ           string `json:"plz"`
	Ort           string `json:"ort"`
	Schuelerkonto bool   `json:"schuelerkonto"`
}

// Schule liefert, was Katalog und Monitor ohne Anmeldung über die Schule wissen müssen: Name und
// Anschrift, beides öffentlich bekannt, und ob es das Schülerkonto gibt.
func (t *Tueren) Schule() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		schule, err := tuer.LadeSchule(r.Context(), t.DB.Pool)
		if err != nil {
			return apierrors.Internal(tuer.MeldungEinstellungenUnlesbar, err)
		}
		schuelerkonto, err := t.IstSchuelerkontoOffen(r.Context())
		if err != nil {
			return apierrors.Internal(tuer.MeldungEinstellungenUnlesbar, err)
		}
		tuer.AntworteJSON(w, http.StatusOK, schulAntwort{
			Name: schule.Name, Strasse: schule.Strasse, PLZ: schule.PLZ, Ort: schule.Ort,
			Schuelerkonto: schuelerkonto,
		})
		return nil
	})
}
