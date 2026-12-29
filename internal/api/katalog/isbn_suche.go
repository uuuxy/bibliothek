package katalog

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/katalogdienste"
	"bibliothek/internal/pkg/isbnutil"
)

// ISBNSuche ist die Tür GET /api/lookup/{isbn}: Sie fragt die Katalogdienste nach den Angaben
// zu einer ISBN.
func (t *Tueren) ISBNSuche() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		isbn := strings.TrimSpace(r.PathValue("isbn"))
		if isbn == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die ISBN fehlt", nil)
			return
		}

		if !isbnutil.HatForm(isbn) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die ISBN ist ungültig", nil)
			return
		}

		ergebnis, err := t.katalogdienste().SucheNachISBN(r.Context(), isbn)
		if err != nil {
			if errors.Is(err, katalogdienste.ErrKatalogdiensteNichtErreichbar) {
				// Netzausfall ist kein Nicht-Treffer: Bei 404 katalogisiert die Theke
				// während einer WLAN-Störung Bücher von Hand, die längst in der DNB stehen.
				slog.Warn("isbn-lookup: Katalogdienste nicht erreichbar", "isbn", isbn, "fehler", err)
				apierrors.AntworteFehlerMitMeldung(w, http.StatusBadGateway, meldungKatalogdiensteNichtErreichbar, nil)
				return
			}
			slog.Info("isbn-lookup: keine Angaben gefunden", "isbn", isbn, "fehler", err)
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Keine Angaben zu dieser ISBN gefunden", nil)
			return
		}

		// Der Preis ist der Ladenpreis der DNB und ein Vorschlag für den Listenpreis; 0 heißt,
		// es ließ sich keiner ermitteln. Die Maske zeigt ihn, bevor gespeichert wird. Die
		// Jahrgangsspanne kommt aus dem Titel; 0 und 0 heißt, er nennt keine. Führt die DNB das
		// Buch als Schulbuch, wählt die Maske bei einem neuen Titel „Lernmittel" vor.
		tuer.AntworteJSON(w, http.StatusOK, map[string]any{
			"title":               ergebnis.Titel,
			"subtitle":            ergebnis.Untertitel,
			"author":              ergebnis.Autor,
			"coverUrl":            ergebnis.CoverURL,
			"subject":             ergebnis.Fach,
			"jahrgangVon":         ergebnis.JahrgangVon,
			"jahrgangBis":         ergebnis.JahrgangBis,
			"verlag":              ergebnis.Verlag,
			"jahr":                ergebnis.Jahr,
			"reihe":               ergebnis.Reihe,
			"sprache":             ergebnis.Sprache,
			"zielgruppe":          ergebnis.Zielgruppe,
			"preis":               ergebnis.Preis,
			"lernmittelVorschlag": ergebnis.IstSchulbuch,
		})

	}
}
