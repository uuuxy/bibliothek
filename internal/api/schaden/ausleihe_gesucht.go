package schaden

import (
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"
)

// AusleiheGesucht meldet eine Ausleihe als gesucht (POST /api/ausleihen/{ausleihe_id}/gesucht): Der
// Leser sagt, er habe das Buch zurückgegeben, aber es ist weder zurückgebucht noch im Regal. Die
// Ausleihe bleibt bestehen, und es entsteht keine Forderung, deshalb ist dies keine Schadensmeldung
// (SchadenMelden). Der Dialog ist derselbe; Recht report_damage wie dort.
//
// Körper: {"grund": "…"}, die Notiz zur Suche, Pflicht wie der Grund eines Schadens. Die Kennung in
// der Adresse prüft uuidPfadMiddleware.
func (t *Tueren) AusleiheGesucht() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			return apierrors.Unauthorized(auth.MeldungNichtAngemeldet, nil)
		}
		var req struct {
			Grund string `json:"grund"`
		}
		if !tuer.LeseAnfrage(w, r, &req) {
			return nil
		}

		leserID, err := repository.MeldeGesucht(r.Context(), t.DB.Pool, r.PathValue("ausleihe_id"), claims.KontoID, req.Grund)
		switch {
		case errors.Is(err, repository.ErrGesuchtGrundUngueltig):
			return apierrors.BadRequest(repository.MitGrund("Nicht gemeldet", err), err)
		case errors.Is(err, repository.ErrAusleiheOhneBuch):
			return apierrors.BadRequest("Gesucht werden hier nur Bücher, keine Geräte", err)
		case err != nil:
			// Inzwischen zurückgegeben oder gelöscht: ein Konflikt (409), wie beim Melden eines Schadens.
			if meldung, ok := meldungZuGeaenderterLage(err); ok {
				return apierrors.Conflict(meldung, err)
			}
			return apierrors.Internal("Fehler beim Melden des gesuchten Buchs", err)
		}
		t.MeldeAusleihAenderung(leserID)
		tuer.AntworteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return nil
	})
}
