package bestellung

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/buchetikett"
	"bibliothek/internal/mailservice"
	"bibliothek/internal/pdf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"

	"github.com/jackc/pgx/v5"
)

// Die kurze Mail an den Händler beim Topfwechsel, auf Wunsch aus „Topf ändern“. Der Topf ist
// geändert, bevor die Mail hinausgeht: Scheitert sie, bleibt die Änderung, und die Antwort sagt,
// dass der Händler nichts erfahren hat. Ändert der Wechsel den Eigentumsvermerk auf den
// Aufklebern, nennt die Mail die neuen, damit der Händler nicht die alten klebt.

// meldungNichtPerMail sagt, warum es zu dieser Bestellung keine Mail an den Händler gibt.
const meldungNichtPerMail = "Diese Bestellung ist nicht per Mail beim Händler, etwa aus der Übernahme oder weil " +
	"ihre Mail nicht hinausging. Eine Mail zur Änderung gibt es deshalb nicht."

// topfmail ist, was die Mail zum Topfwechsel vor der Änderung liest: wohin sie geht und welche
// Etiketten der Händler zu dieser Bestellung schon hat.
type topfmail struct {
	repository.TopfmailAnschrift
	etikettenVorher []buchetikett.Etikett
}

// ladeTopfmail liest Anschrift und Etiketten vor der Änderung und antwortet selbst, wenn die
// Bestellung fehlt oder nicht per Mail beim Händler ist.
func (t *Tueren) ladeTopfmail(w http.ResponseWriter, r *http.Request, id string) (topfmail, bool) {
	a, err := repository.LadeTopfmailAnschrift(r.Context(), t.DB.Pool, id)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Bestellung nicht gefunden", nil)
		return topfmail{}, false
	case err != nil:
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return topfmail{}, false
	case !a.PerMailHinaus:
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungNichtPerMail, nil)
		return topfmail{}, false
	}
	etiketten, err := buchetikett.LadeDerBestellung(r.Context(), t.DB.Pool, id)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return topfmail{}, false
	}
	return topfmail{TopfmailAnschrift: a, etikettenVorher: etiketten}, true
}

// ladeNeueEtiketten entscheidet, was die Mail zum Topfwechsel über die Aufkleber sagt. Ändert der
// Wechsel keinen, sagt sie nichts. Wartet die Bestellung auf die Bestätigung über ihren Link, zeigt
// der Link die neuen schon, und der Bogen bleibt dort, aus demselben Grund wie in der Bestellmail
// (bestellAnhaenge). Sonst hängen die neuen Bögen an der Mail, in den Formaten der Bestellmail.
func (t *Tueren) ladeNeueEtiketten(ctx context.Context, id string, m topfmail, einstellungen *repository.SystemEinstellungen) (pdf.EtikettenWeg, []mailservice.Anhang, error) {
	if len(m.etikettenVorher) == 0 {
		return pdf.OhneEtiketten, nil, nil
	}
	nachher, err := buchetikett.LadeDerBestellung(ctx, t.DB.Pool, id)
	if err != nil {
		return pdf.OhneEtiketten, nil, err
	}
	kopf := buchetikett.KopfAus(einstellungen)
	if slices.Equal(buchetikett.PDFEtiketten(m.etikettenVorher, kopf), buchetikett.PDFEtiketten(nachher, kopf)) {
		return pdf.OhneEtiketten, nil, nil
	}
	// Ohne öffentliche Adresse ging die Bestellmail ohne Link hinaus (sendeBestellmail).
	if m.LinkWartet && einstellungen.AdresseFuerLinks() != "" {
		return pdf.BogenHinterLink, nil, nil
	}
	hauptlieferant, err := t.bestellungImBestaetigungsweg(ctx, id)
	if err != nil {
		return pdf.OhneEtiketten, nil, err
	}
	boegen, err := etikettenboegen(nachher, kopf, hauptlieferant, m.Bestelldatum)
	return pdf.BogenLiegtBei, boegen, err
}

// baueTopfmail baut die Mail zum Topfwechsel mit den neuen Etiketten. Sie trägt keinen Link: Den
// Bestätigungs-Link hat der Händler schon, und gespeichert ist nur sein Hash.
func (t *Tueren) baueTopfmail(ctx context.Context, id string, m topfmail, k repository.TopfKorrektur, mittel, vorher string) (mailservice.Nachricht, error) {
	einstellungen, err := repository.NewEinstellungsAbfragen(t.DB.Pool).Lade(ctx)
	if err != nil {
		return mailservice.Nachricht{}, fmt.Errorf("einstellungen lesen: %w", err)
	}
	weg, anhaenge, err := t.ladeNeueEtiketten(ctx, id, m, einstellungen)
	if err != nil {
		return mailservice.Nachricht{}, err
	}
	betreff, text, html, err := service.TopfwechselMail(service.BestellMailWerte{
		Kundennummer: k.Kundennummer, AnzahlTitel: m.Titel, AnzahlExemplare: m.Exemplare,
		Link: "", GueltigBis: nil, Mittel: mittel, Nachlass: k.Nachlass, Bestelldatum: m.Bestelldatum,
		Schule: tuer.SchuleAus(einstellungen), EtikettenWeg: weg,
	}, vorher)
	if err != nil {
		return mailservice.Nachricht{}, err
	}
	return mailservice.Nachricht{
		An: m.Empfaenger, Betreff: betreff, Text: text, HTML: html, Anhaenge: anhaenge, Art: mailservice.MailartBestellung,
	}, nil
}

// informiereHaendler verschickt die Mail zum Topfwechsel; false, wenn sie nicht hinausging. Ein
// Fehler steht im Server-Log mit der Bestellung.
func (t *Tueren) informiereHaendler(ctx context.Context, id string, m topfmail, k repository.TopfKorrektur, mittel, vorher string) bool {
	if !t.Post().IstKonfiguriert(ctx) {
		slog.Error("Topfwechsel: Mail an den Händler nicht versendet, kein Mailserver eingetragen", "bestellung", id)
		return false
	}
	nachricht, err := t.baueTopfmail(ctx, id, m, k, mittel, vorher)
	if err == nil {
		err = t.Post().Sende(ctx, nachricht)
	}
	if err != nil {
		slog.Error("Topfwechsel: Mail an den Händler nicht versendet", "bestellung", id, "fehler", err)
		return false
	}
	return true
}
