package katalog

import (
	"errors"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/repository"
)

// signaturAnfrage ist die Eingabe für Anlegen und Benennen einer Signatur.
type signaturAnfrage struct {
	Signatur string `json:"signatur"`
	Name     string `json:"name"`
}

// Grenzen der Eingabe: Das Kürzel steht groß auf dem Rückenetikett, der Name in Listen.
const (
	hoechstensZeichenSignatur = 50
	hoechstensZeichenName     = 100
)

// normalisiere nimmt die Leerzeichen am Rand weg.
func (a *signaturAnfrage) normalisiere() {
	a.Signatur = strings.TrimSpace(a.Signatur)
	a.Name = strings.TrimSpace(a.Name)
}

// pruefe verlangt beide Felder. Das Kürzel trägt keinen Trenner: Was dahinter steht, ist die zweite
// Zeile der Aufschrift und gehört zum einzelnen Buch.
func (a *signaturAnfrage) pruefe() error {
	switch {
	case a.Signatur == "":
		return apierrors.BadRequest("Bitte ein Kürzel eintragen", nil)
	case a.Name == "":
		return apierrors.BadRequest("Bitte einen Namen eintragen", nil)
	case len([]rune(a.Name)) > hoechstensZeichenName:
		return apierrors.BadRequest("Der Name ist zu lang, höchstens 100 Zeichen", nil)
	case strings.Contains(a.Signatur, repository.SignaturTrenner):
		return apierrors.BadRequest("Das Kürzel darf keinen Schrägstrich zwischen Leerzeichen enthalten", nil)
	}
	return nil
}

// SignaturAnlegen legt eine Signatur mit ihrem Namen an, bevor das erste Buch sie trägt.
func (t *Tueren) SignaturAnlegen() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		var req signaturAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return nil
		}
		req.normalisiere()
		if err := req.pruefe(); err != nil {
			return err
		}
		// Nur hier: Ein Kürzel aus der bisherigen Bibliothekssoftware ist manchmal länger und bekommt seinen Namen trotzdem.
		if len([]rune(req.Signatur)) > hoechstensZeichenSignatur {
			return apierrors.BadRequest("Das Kürzel ist zu lang, höchstens 50 Zeichen", nil)
		}
		if err := repository.LegeSignaturAn(r.Context(), t.DB.Pool, req.Signatur, req.Name); err != nil {
			if errors.Is(err, repository.ErrSignaturVorhanden) {
				return apierrors.Conflict("Diese Signatur gibt es schon", err)
			}
			return apierrors.Internal("Signatur konnte nicht angelegt werden", err)
		}
		tuer.AntworteJSON(w, http.StatusCreated, req)
		return nil
	})
}

// SignaturBenennen gibt einer vorhandenen Signatur ihren Namen.
func (t *Tueren) SignaturBenennen() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		var req signaturAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return nil
		}
		req.normalisiere()
		if err := req.pruefe(); err != nil {
			return err
		}
		if err := repository.BenenneSignatur(r.Context(), t.DB.Pool, req.Signatur, req.Name); err != nil {
			if errors.Is(err, repository.ErrSignaturNichtGefunden) {
				return apierrors.NotFound(meldungSignaturNichtGefunden, err)
			}
			return apierrors.Internal("Name der Signatur konnte nicht gespeichert werden", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, req)
		return nil
	})
}

// meldungSignaturNichtGefunden nennt eine Signatur, die ein anderer Platz gerade gelöscht hat.
const meldungSignaturNichtGefunden = "Diese Signatur gibt es nicht mehr"

// SignaturLoeschen nimmt eine angelegte Signatur weg, die kein Buch trägt. Die Signatur steht in der
// Adresse als ?signatur=, weil sie Schrägstriche und Fragezeichen tragen kann.
func (t *Tueren) SignaturLoeschen() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		signatur := strings.TrimSpace(r.URL.Query().Get("signatur"))
		if signatur == "" {
			return apierrors.BadRequest("Bitte eine Signatur angeben", errors.New("leere signatur"))
		}
		err := repository.LoescheSignatur(r.Context(), t.DB.Pool, signatur)
		switch {
		case errors.Is(err, repository.ErrSignaturAnTiteln):
			return apierrors.Conflict("Diese Signatur steht noch an Büchern und kann nicht gelöscht werden", err)
		case errors.Is(err, repository.ErrSignaturNichtGefunden):
			return apierrors.NotFound(meldungSignaturNichtGefunden, err)
		case err != nil:
			return apierrors.Internal("Signatur konnte nicht gelöscht werden", err)
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	})
}
