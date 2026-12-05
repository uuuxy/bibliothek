package leser

import (
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pkg/kennung"
	"bibliothek/internal/repository"
)

// „Vielleicht doppelt“ in der Leserdatei: die Vorschläge (internal/lusd/doppelt.go) und das Nein
// dazu. Zusammengeführt wird über die vorhandene Tür (leser_zusammenfuehren.go).

// VielleichtDoppelt bedient GET /api/schueler/vielleicht-doppelt.
func (t *Tueren) VielleichtDoppelt() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		paare, err := lusd.LadeDoppelte(r.Context(), t.DB.Pool)
		if err != nil {
			return apierrors.Internal("Doppelte Leser nicht geladen", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, paare)
		return nil
	})
}

type nichtDoppeltAnfrage struct {
	LeserIDs []string `json:"leser_ids"`
}

// NichtDoppelt bedient POST /api/schueler/nicht-doppelt: Die beiden Leser sind zwei Menschen, und
// das Paar kommt nicht wieder.
func (t *Tueren) NichtDoppelt() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		var rumpf nichtDoppeltAnfrage
		if err := tuer.DekodiereRumpf(w, r, &rumpf); err != nil {
			tuer.AntworteUnlesbar(w, err)
			return nil
		}
		if len(rumpf.LeserIDs) != 2 || !kennung.IstUUID(rumpf.LeserIDs[0]) || !kennung.IstUUID(rumpf.LeserIDs[1]) {
			return apierrors.BadRequest("Erwartet sind die Kennungen zweier Leser", nil)
		}
		a, b := repository.NichtDoppeltSchluessel(rumpf.LeserIDs[0], rumpf.LeserIDs[1])
		if a == b {
			return apierrors.BadRequest("Ein Leser ist immer derselbe Mensch", nil)
		}
		err := repository.MerkeNichtDoppelt(r.Context(), t.DB.Pool, a, b)
		if errors.Is(err, repository.ErrNichtDoppeltUnbekannt) {
			return apierrors.NotFound("Einer der beiden Leser wurde nicht gefunden", err)
		}
		if err != nil {
			return apierrors.Internal("„Nicht doppelt“ nicht gespeichert", err)
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	})
}
