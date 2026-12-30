package portal

import (
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
)

// schulAntwort nennt die Schule, wie sie auf ihren Briefen steht, und ob der Katalog das
// Schülerkonto anbietet und zum Vorführen die Schüleransicht (auth.IstSchueleransichtOffen).
type schulAntwort struct {
	Name            string `json:"name"`
	Strasse         string `json:"strasse"`
	PLZ             string `json:"plz"`
	Ort             string `json:"ort"`
	Schuelerkonto   bool   `json:"schuelerkonto"`
	Schueleransicht bool   `json:"schueleransicht"`
}

// Schule liefert, was Katalog und Monitor ohne Anmeldung über die Schule wissen müssen: Name und
// Anschrift, beides öffentlich bekannt, und ob es Schülerkonto und Schüleransicht gibt.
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
			Schuelerkonto: schuelerkonto, Schueleransicht: auth.IstSchueleransichtOffen(),
		})
		return nil
	})
}
