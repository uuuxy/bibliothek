package theke

import (
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"
)

// VormerkungenNichtAbgeholt liefert die Bücher, die niemand abgeholt hat und die noch im Abholfach liegen,
// aus den Bereichen des angemeldeten Kontos (GET /api/vormerkungen/nicht-abgeholt). Die Bibliothek stellt
// sie zurück ins Regal.
func (t *Tueren) VormerkungenNichtAbgeholt(vormerkungsAbfragen *repository.VormerkungsAbfragen) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			return apierrors.Unauthorized(auth.MeldungNichtAngemeldet, nil)
		}
		liste, err := vormerkungsAbfragen.LadeNichtAbgeholte(r.Context(), claims.KontoID)
		if err != nil {
			return apierrors.Internal("Fehler beim Abrufen der nicht abgeholten Bücher", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, liste)
		return nil
	})
}

// VormerkungenNichtAbgeholtAnzahl zählt sie für die Zahl am Menüpunkt
// (GET /api/vormerkungen/nicht-abgeholt/anzahl).
func (t *Tueren) VormerkungenNichtAbgeholtAnzahl(vormerkungsAbfragen *repository.VormerkungsAbfragen) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			return apierrors.Unauthorized(auth.MeldungNichtAngemeldet, nil)
		}
		anzahl, err := vormerkungsAbfragen.ZaehleNichtAbgeholte(r.Context(), claims.KontoID)
		if err != nil {
			return apierrors.Internal("Fehler beim Zählen der nicht abgeholten Bücher", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, map[string]int{"anzahl": anzahl})
		return nil
	})
}

// zurueckInsRegalAntwort sagt, ob das Buch im Regal bleibt.
type zurueckInsRegalAntwort struct {
	Status string `json:"status"`
	// AbholfachFuer nennt den Schüler, der das Buch inzwischen vorgemerkt hat: Es gehört wieder ins Abholfach.
	AbholfachFuer string `json:"abholfach_fuer,omitempty"`
}

// NichtAbgeholtesZurueckstellen hält fest, dass ein nicht abgeholtes Buch wieder im Regal steht
// (POST /api/vormerkungen/nicht-abgeholt/{id}/zurueckgestellt, id ist das Exemplar). Hat es ein anderer
// Platz schon abgehakt oder ausgeliehen, ist das kein Fehler: Die Zeile ist damit erledigt.
func (t *Tueren) NichtAbgeholtesZurueckstellen(vormerkungsAbfragen *repository.VormerkungsAbfragen) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		id := r.PathValue("id")
		if id == "" {
			return apierrors.BadRequest("Die Kennung des Exemplars fehlt", nil)
		}
		fuer, err := vormerkungsAbfragen.StelleZurueckInsRegal(r.Context(), id)
		if err != nil {
			return apierrors.Internal("Das Buch konnte nicht zurückgestellt werden", err)
		}
		// Die Liste steht auch an anderen Plätzen offen, und sie holt auf diese Meldung neu.
		t.MeldeAusleihAenderung("")
		tuer.AntworteJSON(w, http.StatusOK, zurueckInsRegalAntwort{Status: "ok", AbholfachFuer: fuer})
		return nil
	})
}
