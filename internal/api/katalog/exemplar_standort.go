package katalog

import (
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"
)

// exemplarStandortAnfrage ist der Körper von PUT /api/exemplare/standort.
type exemplarStandortAnfrage struct {
	// Jede Kennung wird an der Tür geprüft (400 statt 22P02/500), leer ist keine Auswahl.
	ExemplarIDs []string `json:"exemplar_ids" validate:"required,dive,required,uuid_oder_leer"`
	// Standort: Freitext bis 255 Zeichen. Leer nimmt die Angabe weg, das Exemplar steht dann
	// wieder nach der Signatur. Zeiger, weil ein fehlendes Feld kein Auftrag zum Entfernen ist.
	Standort *string `json:"standort" validate:"required"`
}

// ExemplarStandortSetzen setzt den Standort markierter Exemplare und antwortet damit, wo sie jetzt
// stehen. „Standort ändern" ruft die Tür, in der Buchakte im Reiter „Exemplare" und im Bücherstapel.
//
// Recht edit_copies wie Barcode, Status und Eigentum desselben Exemplars. Jede Änderung steht
// mit altem und neuem Wert im Protokoll (repository.SetzeExemplarStandort).
func (t *Tueren) ExemplarStandortSetzen() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		var req exemplarStandortAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return nil
		}
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			return apierrors.Unauthorized(auth.MeldungNichtAngemeldet, errors.New("keine Sitzung"))
		}

		stellen, err := repository.SetzeExemplarStandort(r.Context(), t.DB.Pool, repository.StandortAenderung{
			ExemplarIDs: req.ExemplarIDs, Standort: *req.Standort, BearbeiterID: claims.KontoID,
		})
		switch {
		case errors.Is(err, repository.ErrStandortUngueltig):
			return apierrors.BadRequest(repository.MitGrund(meldungStandortNichtGeaendert, err), err)
		case errors.Is(err, repository.ErrExemplarNichtGefunden):
			// Alle oder keins: Der Satz sagt, dass auch die übrigen unverändert sind.
			return apierrors.NotFound("Ein gewähltes Exemplar gibt es nicht mehr, geändert wurde nichts. Bitte die Seite neu laden.", err)
		case err != nil:
			return apierrors.Internal("Der Standort konnte nicht gespeichert werden", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, stellen)
		return nil
	})
}

// ExemplarStandorte liefert die Standorte, die an Exemplaren im Bestand vorkommen, mit ihrer
// Zahl: die Vorschläge des Dialogs „Standort ändern". Wer aus ihnen wählt, schreibt keinen
// zweiten Namen für dasselbe Regal.
func (t *Tueren) ExemplarStandorte() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		liste, err := repository.LadeExemplarStandorte(r.Context(), t.DB.Pool)
		if err != nil {
			return apierrors.Internal("Die Standorte konnten nicht geladen werden", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, liste)
		return nil
	})
}
