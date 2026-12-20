package bestellung

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/mailservice"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"

	"github.com/jackc/pgx/v5"
)

// Die kurze Mail an den Händler beim Topfwechsel, auf Wunsch aus „Topf ändern“. Der Topf ist
// geändert, bevor die Mail hinausgeht: Scheitert sie, bleibt die Änderung, und die Antwort sagt,
// dass der Händler nichts erfahren hat.

// meldungNichtPerMail sagt, warum es zu dieser Bestellung keine Mail an den Händler gibt.
const meldungNichtPerMail = "Diese Bestellung ist nicht per Mail beim Händler, etwa aus der Übernahme oder weil " +
	"ihre Mail nicht hinausging. Eine Mail zur Änderung gibt es deshalb nicht."

// anschriftFuerTopfmail liest, wohin die Mail geht, und antwortet selbst, wenn die Bestellung
// fehlt oder nicht per Mail beim Händler ist.
func (t *Tueren) anschriftFuerTopfmail(w http.ResponseWriter, r *http.Request, id string) (repository.TopfmailAnschrift, bool) {
	a, err := repository.LadeTopfmailAnschrift(r.Context(), t.DB.Pool, id)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Bestellung nicht gefunden", nil)
		return a, false
	case err != nil:
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return a, false
	case !a.PerMailHinaus:
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungNichtPerMail, nil)
		return a, false
	}
	return a, true
}

// informiereHaendler verschickt die Mail zum Topfwechsel; false, wenn sie nicht hinausging. Ein
// Fehler steht im Server-Log mit der Bestellung.
func (t *Tueren) informiereHaendler(ctx context.Context, id string, a repository.TopfmailAnschrift, k repository.TopfKorrektur, mittel, vorher string) bool {
	if !t.Post().IstKonfiguriert(ctx) {
		slog.Error("Topfwechsel: Mail an den Händler nicht versendet, kein Mailserver eingetragen", "bestellung", id)
		return false
	}
	// Die Mail zum Topfwechsel trägt keinen Link: Den Bestätigungs-Link hat der Händler mit der
	// Bestellung bekommen.
	betreff, text, html, err := service.TopfwechselMail(service.BestellMailWerte{
		Kundennummer: k.Kundennummer, AnzahlTitel: a.Titel, AnzahlExemplare: a.Exemplare,
		Link: "", GueltigBis: nil, Mittel: mittel, Nachlass: k.Nachlass, Bestelldatum: a.Bestelldatum,
	}, vorher)
	if err == nil {
		err = t.Post().Sende(ctx, mailservice.Nachricht{
			An: a.Empfaenger, Betreff: betreff, Text: text, HTML: html, Art: mailservice.MailartBestellung,
		})
	}
	if err != nil {
		slog.Error("Topfwechsel: Mail an den Händler nicht versendet", "bestellung", id, "fehler", err)
		return false
	}
	return true
}
