package schaden

import (
	"context"
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// schadensMeldung bucht einen Verlust oder Schaden an einer Ausleihe und liefert die ID des
// Schadensfalls und den Leser (repository.SchadensAbfragen). Hat sich die Lage geändert, seit die
// Akte offen steht, liefert es repository.ErrExemplarNeuVerliehen,
// repository.ErrAusleiheInzwischenZurueck oder repository.ErrAusleiheWeg.
type schadensMeldung interface {
	Melde(ctx context.Context, ausleiheID, bearbeiterID, beschreibung string, art repository.SchadensArt, hoehe betrag.Cent) (schadensID, leserID string, err error)
}

// SchadenMelden meldet einen Verlust oder Schaden (POST /api/damage/report): Das Exemplar wird
// ausgesondert, die Forderung angelegt (bei 0 € keine) und die Ausleihe beendet.
func (t *Tueren) SchadenMelden(schadensAbfragen schadensMeldung) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			return apierrors.Unauthorized(auth.MeldungNichtAngemeldet, nil)
		}

		var req struct {
			AusleiheID string `json:"loan_id" validate:"required,uuid_oder_leer"`
			// SchuelerID und ExemplarID schickt der Dialog mit; gelesen werden sie nicht.
			// Schuldner und Exemplar stehen an der Ausleihe (repository.meldeSchaden).
			SchuelerID   string `json:"schueler_id" validate:"omitempty,uuid_oder_leer"`
			ExemplarID   string `json:"copy_id" validate:"omitempty,uuid_oder_leer"`
			Beschreibung string `json:"beschreibung"`
			// Art: Fallgruppe des Bescheids, Pflicht und ohne stillen Vorgabewert: Mit der
			// Vorgabe 'beschaedigt' der Spalte nennte der Bescheid ein verlorenes Buch „beschädigt
			// zurückgegeben".
			Art    string      `json:"art"`
			Betrag betrag.Cent `json:"betrag"`
		}
		if !tuer.LeseAnfrage(w, r, &req) {
			return nil
		}
		art := repository.SchadensArt(req.Art)
		if !art.IstGueltig() {
			return apierrors.BadRequest("Bitte angeben, ob das Buch nicht zurückgegeben oder beschädigt zurückgegeben wurde",
				errors.New("art fehlt oder ist ungültig"))
		}
		// 0 € ist erlaubt und heißt keine Forderung (SchadensAbfragen.Melde); ein negativer Betrag
		// scheiterte sonst erst an der Regel der Datenbank, als Serverfehler ohne Grund.
		if req.Betrag < 0 {
			return apierrors.BadRequest("Der Betrag darf nicht negativ sein", errors.New("betrag negativ"))
		}
		if req.Betrag > service.HoechsterEinzelpreis {
			return apierrors.BadRequest("Der Betrag darf höchstens 99.999,99 € betragen", errors.New("betrag zu hoch"))
		}

		schadensID, leserID, err := schadensAbfragen.Melde(r.Context(), req.AusleiheID, claims.KontoID, req.Beschreibung, art, req.Betrag)
		if err != nil {
			// Inzwischen neu verliehen, zurückgegeben oder gelöscht: ein Konflikt (409), kein
			// Serverfehler. Die Akte zeigt einen Stand, den es nicht mehr gibt.
			if meldung, ok := meldungZuGeaenderterLage(err); ok {
				return apierrors.Conflict(meldung, err)
			}
			return apierrors.Internal("Fehler beim Melden des Schadens", err)
		}
		// Leer, wenn die Ausleihe keinen Leser mehr hat oder ein Wartender das Buch im Abholfach verlor.
		t.MeldeAusleihAenderung(leserID)

		tuer.AntworteJSON(w, http.StatusOK, map[string]string{"status": "ok", "schadens_id": schadensID})
		return nil
	})
}
