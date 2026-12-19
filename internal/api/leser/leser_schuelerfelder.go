package leser

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/leserart"
	"bibliothek/internal/repository"
)

// meldungNurSchuelerHatAnschrift weist Anschrift und Eltern-E-Mail an einem Kollegen ab.
const meldungNurSchuelerHatAnschrift = "Nur ein Schüler hat eine Anschrift und eine Eltern-E-Mail. Für das Kollegium führt das Programm keine."

// pruefeSchuelerfelder weist Klasse, LUSD-ID, Anschrift und Eltern-E-Mail an einem Leser ab, der
// kein Schüler ist; die Anlage tut es für die Klasse ebenso. Mit einer Klasse stünde ein Kollege in
// Klassenlisten; eine LUSD-ID verletzte chk_leser_lusd_anonymisierung_nur_schueler und eine Anschrift
// chk_leser_anschrift_nur_schueler, beide kämen als 500 zurück. Das Abgangsjahr hat seine eigene
// Regel (pruefeAbgangsjahrAmKollegen). „Stammdaten bearbeiten“ schickt die Felder bei einem Kollegen
// nicht mit (schulfelder in useLeserakteFormular.svelte.js). Gelesen wird die Art aus der Datenbank:
// Über die Grenze zum Schüler wechselt sie nicht (pruefeUndSetzeArt).
func (t *Tueren) pruefeSchuelerfelder(ctx context.Context, w http.ResponseWriter, id string, req *leserAendernAnfrage) bool {
	anschrift := req.Strasse != nil || req.Hausnummer != nil || req.Plz != nil || req.Ort != nil ||
		req.ElternEmail != nil
	if req.Klasse == nil && req.AbgaengerJahr == nil && req.LUSDID == nil && !anschrift {
		return true
	}
	art, err := repository.LadeLeserArt(ctx, t.DB.Pool, id)
	if err != nil {
		if errors.Is(err, repository.ErrLeserNichtGefunden) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungLeserNichtGefunden, nil)
			return false
		}
		apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("art des lesers laden: %w", err))
		return false
	}
	if !leserart.IstKollegium(art) {
		return true
	}
	meldung := meldungNurSchuelerHatKlasse
	switch {
	case req.Klasse != nil:
	case req.LUSDID != nil:
		meldung = "Nur ein Schüler hat eine LUSD-ID."
	case anschrift:
		meldung = meldungNurSchuelerHatAnschrift
	default:
		return t.pruefeAbgangsjahrAmKollegen(ctx, w, id)
	}
	apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldung, nil)
	return false
}

// pruefeAbgangsjahrAmKollegen lässt ein Abgangsjahr nur an einem Kollegen zu, der als ehemalig
// markiert ist: Dort berichtigt die Akte das Jahr, das das Markieren gesetzt hat.
func (t *Tueren) pruefeAbgangsjahrAmKollegen(ctx context.Context, w http.ResponseWriter, id string) bool {
	ehemalig, err := repository.IstLeserEhemalig(ctx, t.DB.Pool, id)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("abgang des lesers laden: %w", err))
		return false
	}
	if !ehemalig {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest,
			"Ein Abgangsjahr hat ein Kollege erst, wenn er als ehemalig markiert ist", nil)
	}
	return ehemalig
}
