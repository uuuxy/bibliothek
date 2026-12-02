package theke

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// fristAnfrage ist die Frist, die von Hand gesetzt wird.
type fristAnfrage struct {
	FaelligAm string `json:"faellig_am" validate:"required"` // Zeitstempel nach RFC 3339 oder nur der Tag nach ISO 8601
}

// AusleihFristSetzen setzt die Frist einer laufenden Ausleihe von Hand
// (PATCH /api/admin/ausleihen/{id}/faelligkeit).
func (t *Tueren) AusleihFristSetzen(protokollAbfragen *repository.ProtokollAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t.setzeAusleihFrist(w, r, protokollAbfragen)
	}
}

// setzeAusleihFrist setzt die Frist einer laufenden Ausleihe von Hand.
func (t *Tueren) setzeAusleihFrist(w http.ResponseWriter, r *http.Request, protokollAbfragen *repository.ProtokollAbfragen) {
	claims, ok := auth.ClaimsAusKontext(r.Context())
	if !ok {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, nil)
		return
	}

	ausleiheID := r.PathValue("id")
	if ausleiheID == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung der Ausleihe fehlt", nil)
		return
	}

	var req fristAnfrage
	if !tuer.LeseAnfrage(w, r, &req) {
		return
	}

	neuesDatum, err := leseFaelligAm(req.FaelligAm)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusBadRequest, err)
		return
	}

	ctx := r.Context()
	tx, err := t.DB.Pool.Begin(ctx)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("transaktion der frist-überschreibung beginnen: %w", err))
		return
	}
	defer db.Verwerfe(ctx, tx)

	// Wie bei den beiden Verlängerungen: Eine Frist in der Zukunft machte die Ausleihe eines
	// gesperrten Lesers wieder „nicht überfällig", setzte die Mahnfolge zurück und hebelte so
	// die Sperre aus, die aus überfälligen Ausleihen berechnet wird. Ein vorgezogenes Datum
	// (Rückruf) bleibt auch bei Sperre erlaubt, auch wenn es noch in der Zukunft liegt: Die Frist
	// rückt nur näher und hebt die Sanktion nicht auf.
	if !t.fristTrotzSperreErlaubt(ctx, w, tx, ausleiheID, neuesDatum) {
		return
	}

	leserID, gesetzteFrist, err := repository.SetzeAusleihFrist(ctx, tx, ausleiheID, neuesDatum)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungAusleiheNichtGefunden, nil)
			return
		}
		var vorDerAusleihe *repository.FristVorDerAusleihe
		if errors.As(err, &vorDerAusleihe) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, fmt.Sprintf("Das Rückgabedatum liegt vor dem Tag der Ausleihe, dem %s",
				vorDerAusleihe.Ausgeliehen.In(schulzeit.Zone()).Format(tuer.DatumsformatDE)), err)
			return
		}
		apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("manuelle frist-überschreibung: %w", err))
		return
	}
	if err := tx.Commit(ctx); err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("abschluss der frist-überschreibung: %w", err))
		return
	}

	t.MeldeAusleihAenderung(leserID)

	// Eine von Hand gesetzte Frist ist ein Eingriff in eine Sanktion (Mahnfristen, Sperre durch
	// das Programm); sie gehört ins Protokoll wie das Übergehen beim Ausleihen (OVERRIDE_BLOCK).
	// Der Eingriff gilt auch, wenn das Protokoll klemmt; der Fehlversuch steht dann im Log.
	if protokollFehler := protokollAbfragen.ProtokolliereAdminAktion(ctx, claims.KontoID, "FRIST_OVERRIDE", map[string]any{
		"ausleihe_id": ausleiheID,
		"neue_frist":  gesetzteFrist.Format(time.RFC3339),
	}); protokollFehler != nil {
		slog.Error("Audit für Frist-Überschreibung fehlgeschlagen", "fehler", protokollFehler)
	}

	tuer.AntworteJSON(w, http.StatusOK, map[string]any{
		"success":    true,
		"faellig_am": gesetzteFrist,
	})
}

// leseFaelligAm liest eine Frist von Hand wie leseFristText und weist ein Datum hinter der
// längsten Frist des Programms ab. Die Untergrenze, den Tag der Ausleihe, prüft
// repository.SetzeAusleihFrist.
func leseFaelligAm(text string) (time.Time, error) {
	frist, err := leseFristText(text)
	if err != nil {
		return time.Time{}, err
	}
	if err := tuer.PruefeFristObergrenze(frist, schulzeit.Jetzt()); err != nil {
		return time.Time{}, err
	}
	return frist, nil
}

// fristTrotzSperreErlaubt sagt, ob die Frist von Hand gesetzt werden darf: Ein Datum in der
// Vergangenheit immer, eines in der Zukunft bei einer Sperre nur, wenn es die Frist näher rückt.
// Bei false ist die Anfrage beantwortet.
func (t *Tueren) fristTrotzSperreErlaubt(ctx context.Context, w http.ResponseWriter, tx pgx.Tx, ausleiheID string, neuesDatum time.Time) bool {
	if !neuesDatum.After(time.Now()) {
		return true
	}
	gesperrt, _, geprueft := t.sperreDerAusleihe(ctx, w, tx, ausleiheID, "Frist-Überschreibung")
	if !geprueft {
		return false
	}
	return !gesperrt || t.ziehtFristVor(ctx, w, tx, ausleiheID, neuesDatum)
}

// ziehtFristVor lässt die Frist einer gesperrten Ausleihe nur näher rücken: Ein Datum nach der
// bisherigen Frist lehnt es ab; die Zeile der Ausleihe bleibt bis zum Ende von tx gesperrt. Bei
// false ist die Anfrage beantwortet.
func (t *Tueren) ziehtFristVor(ctx context.Context, w http.ResponseWriter, tx pgx.Tx, ausleiheID string, neuesDatum time.Time) bool {
	alteFrist, err := repository.SperreOffeneAusleiheMitFrist(ctx, tx, ausleiheID)
	if errors.Is(err, pgx.ErrNoRows) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungAusleiheNichtGefunden, nil)
		return false
	}
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("frist der gesperrten ausleihe lesen: %w", err))
		return false
	}
	if neuesDatum.After(alteFrist) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusForbidden, "Die Ausleihe ist gesperrt. Ihre Frist lässt sich nicht verlängern, die Sperre soll zur Rückgabe führen.", nil)
		return false
	}
	return true
}
