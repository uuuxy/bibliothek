package theke

import (
	"context"
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/pkg/httpresp"
	"bibliothek/internal/repository"
)

// vormerkungAnfrage ist eine neue Vormerkung (POST /api/vormerkungen).
type vormerkungAnfrage struct {
	TitelID    string `json:"titel_id" validate:"required,uuid_oder_leer"`
	Notiz      string `json:"notiz,omitempty"`
	SchuelerID string `json:"schueler_id,omitempty" validate:"omitempty,uuid_oder_leer"`
}

// vormerkungsListe liefert die Vormerkungen eines Titels oder eines Schülers, die ältesten zuerst
// (repository.VormerkungsAbfragen); ohne beide Filter repository.ErrVormerkungFilterFehlt.
type vormerkungsListe interface {
	LadeListe(ctx context.Context, titelID, schuelerID string) ([]repository.Vormerkung, error)
}

// vormerkungsAnlage legt eine Vormerkung an und liefert ihre Kennung
// (repository.VormerkungsAbfragen). Ein fachlicher Konflikt kommt als
// repository.ErrVormerkungBereitsVorhanden, repository.ErrTitelBereitsAusgeliehen,
// repository.ErrVormerkungNurFuerSchueler oder repository.ErrVormerkungNurFuerAktive zurück.
type vormerkungsAnlage interface {
	LegeAn(ctx context.Context, titelID, notiz, schuelerID string) (string, error)
}

// Vormerkungen liefert die Vormerkungen eines Titels oder eines Schülers
// (GET /api/vormerkungen?titel_id=…&schueler_id=…).
func (t *Tueren) Vormerkungen(vormerkungsAbfragen vormerkungsListe) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		ctx := r.Context()

		titelID, err := tuer.LeseUUIDParameter(r, "titel_id")
		if err != nil {
			return err
		}
		schuelerID, err := tuer.LeseUUIDParameter(r, "schueler_id")
		if err != nil {
			return err
		}

		liste, err := vormerkungsAbfragen.LadeListe(ctx, titelID, schuelerID)
		if err != nil {
			// Ohne Titel- oder Schüler-Filter gibt es bewusst keinen Voll-Abzug aller
			// Namen — das ist ein Bedienfehler (400), kein Serverfehler.
			if errors.Is(err, repository.ErrVormerkungFilterFehlt) {
				return apierrors.BadRequest("Reservierungen brauchen einen Titel- oder Schüler-Filter", err)
			}
			return apierrors.Internal("Fehler beim Abrufen der Reservierungen", err)
		}
		if liste == nil {
			liste = []repository.Vormerkung{}
		}

		tuer.AntworteJSON(w, http.StatusOK, liste)
		return nil
	})
}

// VormerkungenZuruecklegen liefert die Vormerkungen, für die die Bibliothek ein Buch aus dem Regal holt,
// aus den Bereichen des angemeldeten Kontos (GET /api/vormerkungen/zuruecklegen). Mit dem Scan an der
// Theke liegt das Buch im Abholfach, und die Zeile ist weg.
func (t *Tueren) VormerkungenZuruecklegen(vormerkungsAbfragen *repository.VormerkungsAbfragen) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			return apierrors.Unauthorized(auth.MeldungNichtAngemeldet, nil)
		}
		liste, err := vormerkungsAbfragen.LadeImRegal(r.Context(), claims.KontoID)
		if err != nil {
			return apierrors.Internal("Fehler beim Abrufen der Reservierungen", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, liste)
		return nil
	})
}

// VormerkungenZuruecklegenAnzahl zählt sie für die Zahl am Menüpunkt
// (GET /api/vormerkungen/zuruecklegen/anzahl).
func (t *Tueren) VormerkungenZuruecklegenAnzahl(vormerkungsAbfragen *repository.VormerkungsAbfragen) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			return apierrors.Unauthorized(auth.MeldungNichtAngemeldet, nil)
		}
		anzahl, err := vormerkungsAbfragen.ZaehleImRegal(r.Context(), claims.KontoID)
		if err != nil {
			return apierrors.Internal("Fehler beim Zählen der Reservierungen", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, map[string]int{"anzahl": anzahl})
		return nil
	})
}

// VormerkungAnlegen legt eine Vormerkung an (POST /api/vormerkungen).
func (t *Tueren) VormerkungAnlegen(vormerkungsAbfragen vormerkungsAnlage) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		var req vormerkungAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return nil
		}

		ctx := r.Context()

		id, err := vormerkungsAbfragen.LegeAn(ctx, req.TitelID, req.Notiz, req.SchuelerID)
		if err != nil {
			if errors.Is(err, repository.ErrTitelNichtGefunden) {
				return apierrors.NotFound(tuer.MeldungTitelNichtGefunden, err)
			}
			// Vier fachliche Konflikte (409), kein Serverfehler: Der Schüler hat den Titel
			// bereits selbst ausgeliehen und darf ihn nicht zusätzlich vormerken, er steht
			// längst auf der Liste (UNIQUE(titel_id, schueler_id)), oder die Id gehört keinem
			// Schüler oder einem Ehemaligen, und die Warteschlange würde sie nie bedienen.
			// Jedes Mal soll die Theke den Satz lesen, der die Lage beschreibt, statt einer
			// Störungsmeldung, nach der unklar bleibt, ob die erste Vormerkung noch gilt.
			if meldung, ok := vormerkungsKonflikt(err); ok {
				return apierrors.Conflict(meldung, err)
			}
			return apierrors.Internal("Fehler beim Anlegen der Reservierung", err)
		}
		// Eine offene Akte des Lesers an einem anderen Platz zeigt die neue Vormerkung.
		t.MeldeAusleihAenderung(req.SchuelerID)

		tuer.AntworteJSON(w, http.StatusCreated, map[string]string{"id": id})
		return nil
	})
}

// VormerkungLoeschen löscht eine Vormerkung (DELETE /api/vormerkungen/{id}).
func (t *Tueren) VormerkungLoeschen(vormerkungsAbfragen *repository.VormerkungsAbfragen) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		id := r.PathValue("id")
		if id == "" {
			return apierrors.BadRequest("ID fehlt", nil)
		}

		ctx := r.Context()

		leserID, err := vormerkungsAbfragen.Loesche(ctx, id)
		if err != nil {
			if errors.Is(err, repository.ErrVormerkungNichtGefunden) {
				return apierrors.NotFound("Reservierung nicht gefunden", err)
			}
			return apierrors.Internal("Fehler beim Löschen der Reservierung", err)
		}
		// Die Akte des Lesers zeigt die Warteliste, die Theke den Hinweis aufs Abholfach: An jedem
		// Platz holen beide auf diese Meldung neu.
		t.MeldeAusleihAenderung(leserID)

		w.Header().Set("Content-Type", "application/json")
		httpresp.Schreibe(w, []byte(`{"status":"gelöscht"}`))
		return nil
	})
}

// vormerkungsKonflikt nennt zu einem fachlichen Konflikt beim Vormerken den Satz, den die Theke
// liest; ok ist false für jeden anderen Fehler.
func vormerkungsKonflikt(err error) (meldung string, ok bool) {
	switch {
	case errors.Is(err, repository.ErrTitelBereitsAusgeliehen):
		return "Buch wird aktuell bereits von diesem Schüler ausgeliehen", true
	case errors.Is(err, repository.ErrVormerkungBereitsVorhanden):
		return "Dieser Schüler hat den Titel bereits reserviert", true
	case errors.Is(err, repository.ErrVormerkungNurFuerSchueler):
		return "Reservieren lässt sich nur für Schüler", true
	case errors.Is(err, repository.ErrVormerkungNurFuerAktive):
		return "Für Ehemalige und Leser im Papierkorb lässt sich nichts reservieren", true
	}
	return "", false
}
