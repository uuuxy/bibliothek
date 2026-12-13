package katalog

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/katalogdienste"
	"bibliothek/internal/repository"
)

// CoverAktualisieren ist die Tür POST /api/books/{id}/refresh-cover: Sie lädt das Cover eines
// Titels neu von den Katalogdiensten.
func (t *Tueren) CoverAktualisieren() http.HandlerFunc {
	return t.holeCoverNeu
}

// holeCoverNeu ist der Rumpf von CoverAktualisieren. Er steht auf der obersten Ebene, weil eine
// Closure für die Komplexitätsmessung als eigene Ebene zählt.
func (t *Tueren) holeCoverNeu(w http.ResponseWriter, r *http.Request) {
	id, ok := titelKennungAusPfad(w, r)
	if !ok {
		return
	}

	eintrag, err := t.titelAbfragen().LadeTitel(r.Context(), id)
	if errors.Is(err, repository.ErrTitelNichtGefunden) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Titel nicht gefunden", nil)
		return
	}
	if err != nil {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusInternalServerError, "buch konnte nicht geladen werden", fmt.Errorf("cover neu holen, titel laden: %w", err))
		return
	}

	nachschlagen, err := t.katalogdienste().SucheNachISBN(r.Context(), eintrag.ISBN)
	if err != nil || nachschlagen == nil {
		antworteOhneTitel(w, err)
		return
	}

	// Nur das Cover. Schriebe die Tür auch Titel und Autor aus der Suche zurück, überschriebe der
	// Knopf „Cover neu holen" in der Titel-Akte unbemerkt Korrekturen von Hand: Wer „Mathe 7,
	// Ausgabe Hessen" eingetippt hat, bekäme den Titel aus dem Katalog zurück, ohne es zu sehen.
	// Der Knopf verspricht ein Bild, also ändert die Tür nur das Bild.
	coverURL := strings.TrimSpace(nachschlagen.CoverURL)
	if coverURL == "" {
		antworteOhneCover(w, nachschlagen.CoverHindernis)
		return
	}

	err = t.titelAbfragen().ErsetzeCover(r.Context(), id, coverURL)
	if errors.Is(err, repository.ErrTitelNichtGefunden) {
		// Die Suche bei den Diensten dauert Sekunden; in der Zeit kann der Titel gelöscht sein.
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Titel nicht gefunden", nil)
		return
	}
	if err != nil {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusInternalServerError, "cover konnte nicht gespeichert werden", fmt.Errorf("cover neu holen, speichern: %w", err))
		return
	}

	eintrag.CoverURL = coverURL
	tuer.AntworteJSON(w, http.StatusOK, eintrag)
}

// antworteOhneTitel sagt, warum die Suche keinen Titel fand. Keiner ist es nur, wenn jede Quelle
// geantwortet hat; war eine nicht erreichbar, ist offen, ob es ein Cover gibt, wie im Abgleich
// (service.verarbeiteCover vermerkt dann FAILED).
func antworteOhneTitel(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, katalogdienste.ErrKatalogdiensteNichtErreichbar):
		// Netzausfall ist kein Nicht-Treffer — sonst sieht „Cover neu laden" bei
		// WLAN-Störung so aus, als gäbe es schlicht kein besseres Cover.
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadGateway, meldungKatalogdiensteNichtErreichbar, err)
	case err == nil, errors.Is(err, katalogdienste.ErrISBNUnbekannt), errors.Is(err, katalogdienste.ErrUngueltigeISBN):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Kein Cover: Zu dieser ISBN kennen DNB, Google Books und OpenLibrary keinen Titel", nil)
	default:
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadGateway, "Kein Cover: Nicht jede Quelle war vom Server aus erreichbar", err)
	}
}

// meldungCoverNichtGespeichert antwortet „Cover neu holen“ und „Cover ändern“, wenn das Bild
// ankam, der Server es aber nicht ablegen durfte oder konnte.
const meldungCoverNichtGespeichert = "Das Cover kam an, ließ sich auf dem Server aber nicht speichern"

// antworteOhneCover sagt, warum kein Cover kam. Hat keine Quelle eins, ist es ein Nicht-Treffer.
// Kam eins nicht an, ist offen, ob es eins gibt: Die Meldung nennt die Quelle, damit ein Filter
// im Netz nicht aussieht wie ein Buch ohne Cover.
func antworteOhneCover(w http.ResponseWriter, hindernis error) {
	var ausfall *katalogdienste.CoverAusfallFehler
	switch {
	case errors.Is(hindernis, katalogdienste.ErrCoverNichtGespeichert):
		// Die Ursache steht schon im Log (katalogdienste); ein 500 nähme die Meldung.
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldungCoverNichtGespeichert, nil)
	case errors.As(hindernis, &ausfall) && ausfall.Unerreichbar:
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadGateway, fmt.Sprintf("Das Cover kam nicht an: %s war vom Server aus nicht erreichbar", ausfall.Quelle), hindernis)
	case errors.As(hindernis, &ausfall):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadGateway, fmt.Sprintf("Das Cover kam nicht an: %s hat statt des Bildes etwas anderes geschickt", ausfall.Quelle), hindernis)
	default:
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Bei DNB, Google Books und OpenLibrary gibt es kein Cover zu dieser ISBN", nil)
	}
}
