package lernmittel

import (
	"context"
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/db"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"

	"github.com/jackc/pgx/v5"
)

// LMFPlanVerwerfen verwirft den Plan, den der Planer zeigt (?stand= ist sein Stempel); die Fristen
// seiner Klassen gehen an den Stichtag zurück (nur die, die auf den Terminen lagen).
func (t *Tueren) LMFPlanVerwerfen() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		angepasst, err := t.verwerfeLMFPlan(r)
		if err != nil {
			return err
		}
		t.MeldeLMFPlanAenderung(angepasst)
		tuer.AntworteJSON(w, http.StatusOK, map[string]int64{"fristen_angepasst": angepasst})
		return nil
	})
}

// sperreUndLadeNeuestenPlan nimmt die Sperre des Speicherns (SperreNeuestenPlan) und liest danach
// den neuesten Plan der Art. Gelesen wird am Pool: Wer ihn vorher geändert hat, hat die Sperre erst
// mit seinem Abschluss freigegeben.
func sperreUndLadeNeuestenPlan(ctx context.Context, abfragen *repository.LMFAbfragen, tx pgx.Tx, art string) (repository.LMFPlanStand, error) {
	if _, err := abfragen.SperreNeuestenPlan(ctx, tx, art); err != nil {
		return repository.LMFPlanStand{}, apierrors.Internal("LMF-Plan sperren", err)
	}
	stand, err := abfragen.LadeNeuestenPlan(ctx, art)
	if errors.Is(err, pgx.ErrNoRows) {
		return stand, apierrors.NotFound("Kein Plan vorhanden", pgx.ErrNoRows)
	}
	if err != nil {
		return stand, apierrors.Internal("LMF-Plan laden", err)
	}
	return stand, nil
}

// verwerfeLMFPlan löscht den neuesten Plan der Art, bringt die Fristen seiner Klassen
// zurück und nennt, wie viele Ausleihen das traf.
func (t *Tueren) verwerfeLMFPlan(r *http.Request) (int64, error) {
	art, err := leseLMFPlanArt(r)
	if err != nil {
		return 0, err
	}
	abfragen := repository.NewLMFAbfragen(t.DB.Pool)
	// Löschen und Rückkehr der Fristen stehen in einer Transaktion, wie beim Speichern, und wie
	// dort erst gesperrt, dann gelesen (SperreNeuestenPlan): Ein Veröffentlichen zugleich ist
	// danach fertig, und der Stand hier sieht es. Gelesen vor der Sperre, hielte das Verwerfen
	// einen eben veröffentlichten Plan für einen Entwurf, und seine Fristen blieben stehen.
	tx, err := t.DB.Pool.Begin(r.Context())
	if err != nil {
		return 0, apierrors.Internal("Transaktion", err)
	}
	defer db.Verwerfe(r.Context(), tx)
	stand, err := sperreUndLadeNeuestenPlan(r.Context(), abfragen, tx, art)
	if err != nil {
		return 0, err
	}
	// Hat ein anderer Platz den gezeigten Plan schon verworfen, ist der neueste der Art der des
	// Vorjahres; den hat hier niemand gemeint.
	if stand.Plan.AktualisiertAm != r.URL.Query().Get("stand") {
		return 0, apierrors.Conflict("Der Plan wurde inzwischen an einem anderen Platz geändert. Nichts verworfen.", nil)
	}
	if _, err := abfragen.LoeschePlan(r.Context(), tx, stand.Plan.ID); err != nil {
		return 0, apierrors.Internal("LMF-Plan löschen", err)
	}
	// Nur ein veröffentlichter Plan hat Fristen gesetzt, die zurückkehren müssen.
	var angepasst int64
	if stand.Plan.VeroeffentlichtAm != nil {
		if angepasst, err = service.KoppleLMFPlanFristen(r.Context(), abfragen, tx, art, stand.Zeilen, nil); err != nil {
			return 0, apierrors.Internal("Fristen koppeln", err)
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		return 0, apierrors.Internal("LMF-Plan löschen", err)
	}
	// Auch das Verwerfen eines Entwurfs wird protokolliert: Es löscht einen Plan, den
	// jemand gebaut hat, und die Antwort nennt nur eine Zahl.
	t.protokolliereLMFPlan(r, aktionLMFPlanVerworfen, art, stand.Plan.ID, angepasst)
	return angepasst, nil
}
