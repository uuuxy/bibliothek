package katalog

import (
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"
)

// exemplarSignaturAnfrage ist der Körper von PUT /api/exemplare/signatur.
type exemplarSignaturAnfrage struct {
	// Jede Kennung wird an der Tür geprüft (400 statt 22P02/500), leer ist keine Auswahl.
	ExemplarIDs []string `json:"exemplar_ids" validate:"required,dive,required,uuid_oder_leer"`
	// Signatur: die Aufschrift des Buchrückens, bis 255 Zeichen. Leer gibt den Exemplaren die ihres
	// Titels zurück. Zeiger, weil ein fehlendes Feld kein Auftrag dazu ist.
	Signatur *string `json:"signatur" validate:"required"`
	// Kuerzel: je Kennung, was nach der Signatur auf dem Buchrücken steht. Der Bücherstapel nennt es, wenn
	// Exemplare verschiedener Titel das Regal wechseln; ohne gilt für alle dieselbe Aufschrift.
	Kuerzel map[string]string `json:"kuerzel"`
}

// ExemplarSignaturSetzen gibt markierten Exemplaren eine eigene Signatur oder die ihres Titels zurück und
// antwortet damit, wo sie jetzt stehen. „Signatur ändern" ruft die Tür, in der Buchakte im Reiter
// „Exemplare" und im Bücherstapel.
//
// Recht edit_copies wie Standort und Eigentum desselben Exemplars. Jede Änderung steht mit altem und
// neuem Wert im Protokoll (repository.SetzeExemplarSignatur).
func (t *Tueren) ExemplarSignaturSetzen() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		var req exemplarSignaturAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return nil
		}
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			return apierrors.Unauthorized(auth.MeldungNichtAngemeldet, errors.New("keine Sitzung"))
		}

		stellen, err := repository.SetzeExemplarSignatur(r.Context(), t.DB.Pool, repository.SignaturAenderung{
			ExemplarIDs: req.ExemplarIDs, Signatur: *req.Signatur, Kuerzel: req.Kuerzel, BearbeiterID: claims.KontoID,
		})
		switch {
		case errors.Is(err, repository.ErrSignaturUngueltig):
			return apierrors.BadRequest(repository.MitGrund(meldungSignaturNichtGeaendert, err), err)
		case errors.Is(err, repository.ErrExemplarNichtGefunden):
			// Alle oder keins: Der Satz sagt, dass auch die übrigen unverändert sind.
			return apierrors.NotFound("Ein gewähltes Exemplar gibt es nicht mehr, geändert wurde nichts. Bitte die Seite neu laden.", err)
		case err != nil:
			return apierrors.Internal("Die Signatur konnte nicht gespeichert werden", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, stellen)
		return nil
	})
}
