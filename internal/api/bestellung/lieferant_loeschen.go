package bestellung

import (
	"context"
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// meldungHauptlieferantLoeschen ist die Antwort, wenn das Löschen den Hauptlieferanten träfe.
const meldungHauptlieferantLoeschen = "Dieser Händler ist der Hauptlieferant, über ihn läuft die Bestellung. " +
	"Erst einen anderen zum Hauptlieferanten machen oder den Schalter abwählen, dann löschen."

// antworteLieferantNichtGeloescht erklärt ein Löschen, das keine Zeile traf: Inzwischen ist der
// Händler Hauptlieferant oder nicht mehr da. Die Frage wählt nur die Meldung, gelöscht ist nichts.
func (t *Tueren) antworteLieferantNichtGeloescht(ctx context.Context, w http.ResponseWriter, id string) {
	if istHaupt, _, err := repository.LadeLieferantHauptUndName(ctx, t.DB.Pool, id); err == nil && istHaupt {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldungHauptlieferantLoeschen, nil)
		return
	}
	apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungLieferantNichtGefunden, nil)
}

// LieferantLoeschen löscht einen Lieferanten, den Hauptlieferanten nicht.
func (t *Tueren) LieferantLoeschen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung des Lieferanten fehlt", nil)
			return
		}

		ctx := r.Context()

		// Den Hauptlieferanten nicht einfach wegnehmen.
		//
		// Der Fremdschlüssel `bestellungen_verlauf.lieferant_id -> lieferanten` ist harmlos:
		// Die Bestellung hält Name und E-Mail als eigene Abschrift, SET NULL nimmt ihr nichts.
		// Gefährlich wäre der Löschweg daneben: „Löschen" in der Lieferantenverwaltung fragt
		// nicht nach, und getroffen werden könnte auch der eine Händler, an dem der ganze
		// Bestellweg hängt: Bestellmail, Bestätigungs-Link (bestellbestaetigung.go) und die
		// Etiketten-Entscheidung „der Händler beklebt selbst" (bestellmail_anhaenge.go). Danach
		// gäbe es keinen Hauptlieferanten mehr, und niemand erführe davon; die Oberfläche zeigte
		// nur einen Händler weniger.
		//
		// Kein Sonderfall in der Oberfläche, sondern hier: Die Verwaltung ist nicht die
		// einzige Tür, und ein Hinweis, den nur ein Formular kennt, ist keine Regel. Der
		// Weg bleibt offen — erst einen anderen zum Hauptlieferanten machen (oder den
		// Schalter abwählen), dann löschen.
		istHaupt, name, err := repository.LadeLieferantHauptUndName(ctx, t.DB.Pool, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungLieferantNichtGefunden, nil)
				return
			}
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		if istHaupt {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldungHauptlieferantLoeschen, nil)
			return
		}

		geloescht, err := repository.LoescheLieferant(ctx, t.DB.Pool, id)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		if geloescht == 0 {
			t.antworteLieferantNichtGeloescht(ctx, w, id)
			return
		}
		t.ProtokolliereVerwaltung(ctx, tuer.AktionLieferantGeloescht,
			map[string]any{"lieferant_id": id, "name": name})

		w.WriteHeader(http.StatusNoContent)
	}
}
