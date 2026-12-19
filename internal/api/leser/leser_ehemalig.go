package leser

import (
	"context"
	"errors"
	"net/http"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Ein Kollege, der die Schule verlässt, wird in der Akte von Hand als ehemalig markiert: Durch die
// LUSD kommen nur Schüler, und so sagt dem Programm niemand sonst, wer gegangen ist. Er steht
// danach unter „Ehemalige", meldet sich nicht mehr an und bleibt, bis ihn jemand löscht.

// pruefeEhemalig hält fest, dass niemand sich selbst als ehemalig markiert: Mit dem Markieren
// endet der Zugang, und wer ihn wieder öffnen könnte, käme nicht mehr hinein. Das Löschen hält
// dieselbe Regel (LeserLoeschen).
func (t *Tueren) pruefeEhemalig(ctx context.Context, w http.ResponseWriter, id string, ehemalig *bool) bool {
	claims, ok := auth.ClaimsAusKontext(ctx)
	if ehemalig == nil || !*ehemalig || !ok {
		return true
	}
	eigene, err := repository.LadeLeserIDVonKonto(ctx, t.DB.Pool, claims.KontoID)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return false
	}
	if eigene != "" && eigene == id {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusForbidden,
			"Der eigene Eintrag lässt sich nicht als ehemalig markieren. Damit endete der eigene Zugang.", nil)
		return false
	}
	return true
}

// setzeEhemalig markiert den Kollegen in der Transaktion der Änderung oder setzt ihn wieder aktiv.
// Für sein Konto gilt die Kontoregel des Löschens: Einen Zugang schließt und öffnet nur, wer Konten
// verwaltet, den eines Administrators nur ein Administrator. false heißt: Die Ablehnung ist schon
// beantwortet.
func (t *Tueren) setzeEhemalig(ctx context.Context, w http.ResponseWriter, r *http.Request, tx pgx.Tx, id string, ehemalig bool) (repository.EhemaligErgebnis, bool) {
	claims, ok := auth.ClaimsAusKontext(ctx)
	erg, err := repository.SetzeEhemalig(ctx, tx, repository.EhemaligAenderung{
		LeserID: id, Ehemalig: ehemalig, Abgangsjahr: schulzeit.Jetzt().Year(),
		PruefeKonto: kontoregel(t.HatRecht(r, "manage_users"), ok && claims.Rolle.IstAdmin()),
	})
	if err != nil {
		antworteEhemaligAbgelehnt(w, err)
		return erg, false
	}
	return erg, true
}

// antworteEhemaligAbgelehnt übersetzt das Scheitern des Markierens und des Zurücksetzens.
func antworteEhemaligAbgelehnt(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrLeserNichtGefunden):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungLeserNichtGefunden, nil)
	case errors.Is(err, repository.ErrSchuelerNichtVonHandEhemalig):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest,
			"Schüler stellt der LUSD-Import unter „Ehemalige“. Von Hand geht das nur beim Kollegium.", nil)
	case errors.Is(err, errZugangOhneKontenrecht):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusForbidden,
			"Diese Person hat einen Zugang zu „Mein Portal“. Ihn schließt und öffnet nur, wer „Benutzer & Rechte verwalten“ darf.", err)
	case errors.Is(err, errKontoEinesAdmins):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusForbidden,
			"Das Konto eines Administrators schließt und öffnet nur ein Administrator", err)
	default:
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
	}
}

// protokolliereEhemalig schreibt das Markieren und das Zurücksetzen ins Protokoll. Das Konto, das
// mitgegangen ist, bekommt denselben Eintrag wie eine Änderung in der Benutzerverwaltung.
func (t *Tueren) protokolliereEhemalig(ctx context.Context, id string, ehemalig bool, erg repository.EhemaligErgebnis) {
	if ehemalig {
		t.ProtokolliereVerwaltung(ctx, "LESER_EHEMALIG", map[string]any{"schueler_id": id, "abgaenger_jahr": erg.Abgangsjahr})
	} else {
		t.ProtokolliereVerwaltung(ctx, "LESER_WIEDER_AKTIV", map[string]any{"schueler_id": id})
	}
	if erg.Konto != nil {
		t.ProtokolliereKontoAenderung(ctx, erg.Konto.ID, erg.Konto.Stand)
	}
}

// nenneEhemalig trägt den Stand nach dem Markieren in die Antwort ein. zugang_umgestellt sagt der
// Akte, dass sich die Person jetzt nicht mehr oder wieder anmeldet; ein Konto aus der Übernahme, mit
// dem sich nie jemand anmeldet, zählt nicht.
func nenneEhemalig(antwort map[string]any, ehemalig bool, erg repository.EhemaligErgebnis) {
	antwort["ist_abgaenger"] = ehemalig
	antwort["abgaenger_jahr"] = erg.Abgangsjahr
	antwort["zugang_umgestellt"] = erg.Konto != nil &&
		repository.IstZugangskonto(erg.Konto.Stand.Email, erg.Konto.Stand.LDAPKennung)
}
