package bestellung

import (
	"context"
	"errors"
	"net/http"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/bestelllink"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"

	"github.com/jackc/pgx/v5"
)

// BestaetigungsLinkErneuern erzeugt den Bestätigungs-Link einer Bestellung neu
// (PUT /api/bestellungen/{id}/bestaetigungs-link).
//
// Zwei Anlässe: Die Mail ging an die falsche Adresse und der alte Link soll sterben —
// oder es gab nie einen, weil beim Bestellen noch keine öffentliche Adresse hinterlegt
// war. Der alte Token wird dabei überschrieben und ist sofort tot; das ist der Zweck.
//
// Ein „Link nochmal anzeigen" kann es nicht geben: In der Datenbank liegt nur der Hash.
// Das ist keine Lücke, sondern der Preis dafür, dass ein Datenbank-Auszug keine
// benutzbaren Links enthält.
func (t *Tueren) BestaetigungsLinkErneuern() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung der Bestellung fehlt", nil)
			return
		}

		ctx := r.Context()

		bietet, err := t.bestellungImBestaetigungsweg(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Bestellung nicht gefunden", nil)
			return
		}
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		if !bietet {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Diese Bestellung hat keinen Bestätigungsschritt", nil)
			return
		}

		basis := t.oeffentlicheAdresse(ctx)
		if basis == "" {
			// 400 statt 500: Der Sanitizer ersetzt jede 500-Meldung durch „interner
			// Datenbankfehler" — die Anleitung, was zu tun ist, erreichte den Bildschirm
			// dann nie. Das hier ist kein Fehler, sondern eine fehlende Einstellung.
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "In den Einstellungen ist keine öffentliche Adresse hinterlegt. Ohne sie lässt sich kein Link erzeugen.", nil)
			return
		}

		token, gueltigBis, err := t.erneuereBestaetigungsToken(ctx, id)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		t.MeldeBestellstand()

		tuer.AntworteJSON(w, http.StatusOK, map[string]any{
			"link":        bestelllink.Adresse(basis, token),
			"gueltig_bis": gueltigBis,
		})
	}
}

// erneuereBestaetigungsToken gibt der Bestellung einen neuen Bestätigungs-Link mit neuer
// Frist und liefert seinen Klartext. Ein früherer Link ist damit ungültig: Gespeichert ist
// immer nur der Hash des einen gültigen. „Neuen Link erzeugen" und der erneute Versand der
// Bestellmail gehen beide hier durch.
func (t *Tueren) erneuereBestaetigungsToken(ctx context.Context, bestellungID string) (token string, gueltigBis time.Time, err error) {
	token, hash, err := bestelllink.ErzeugeToken()
	if err != nil {
		return "", time.Time{}, err
	}
	gueltigBis = bestelllink.GueltigBis(schulzeit.Jetzt(), service.LadeBestelllinkTage(ctx, t.DB.Pool))
	if err := repository.ErneuereBestaetigungsToken(ctx, t.DB.Pool, bestellungID, hash, gueltigBis); err != nil {
		return "", time.Time{}, err
	}
	return token, gueltigBis, nil
}

// oeffentlicheAdresse liest die Adresse, unter der Dritte das System erreichen. Leer =
// nicht hinterlegt; dann verschickt das System keine Links, statt kaputte zu erzeugen.
func (t *Tueren) oeffentlicheAdresse(ctx context.Context) string {
	einstellungen, err := repository.NewEinstellungsAbfragen(t.DB.Pool).Lade(ctx)
	if err != nil {
		return ""
	}
	return einstellungen.AdresseFuerLinks()
}
