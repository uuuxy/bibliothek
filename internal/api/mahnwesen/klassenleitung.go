package mahnwesen

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// klassenleitung ordnet einer Klasse die Adresse ihrer Klassenleitung zu.
type klassenleitung struct {
	Klasse      string `json:"klasse"`
	LehrerEmail string `json:"lehrer_email"`
	ErstelltAm  string `json:"erstellt_am,omitempty"`
}

// Klassenleitungen liefert alle Klassen mit der Adresse ihrer Klassenleitung. Ist sie als ehemalig
// markiert, fehlt die Klasse wie in der Mahnliste und im Versand.
// GET /api/klassen-mapping
func (t *Tueren) Klassenleitungen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		zeilen, err := repository.LadeKlassenleitungen(ctx, t.DB.Pool)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		liste := []klassenleitung{}
		for _, z := range zeilen {
			if z.Ehemalig {
				continue
			}
			liste = append(liste, klassenleitung{
				Klasse: z.Klasse, LehrerEmail: z.LehrerEmail, ErstelltAm: z.ErstelltAm.In(schulzeit.Zone()).Format("2006-01-02"),
			})
		}

		tuer.AntworteJSON(w, http.StatusOK, liste)
	}
}

// KlassenleitungSetzen trägt die Adresse der Klassenleitung einer Klasse ein oder ändert sie.
// POST /api/klassen-mapping  { "klasse": "5b", "lehrer_email": "..." }
func (t *Tueren) KlassenleitungSetzen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := t.leseKlassenleitung(w, r)
		if !ok {
			return
		}
		ctx := r.Context()

		// Der Stand davor entscheidet über den Protokolleintrag: neu eingetragen, geändert
		// oder dieselbe Adresse noch einmal gespeichert.
		neu, unveraendert, err := repository.SetzeKlassenleitung(ctx, t.DB.Pool, req.Klasse, req.LehrerEmail)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		// An diese Adresse gehen die Mahnlisten der Klasse mit Namen und Titeln. Der Eintrag
		// nennt die Klasse, nicht die Adresse.
		if !unveraendert {
			art := "geaendert"
			if neu {
				art = "eingetragen"
			}
			t.ProtokolliereVerwaltung(ctx, tuer.AktionKlassenleitungGeaendert,
				map[string]any{"klasse": req.Klasse, "art": art})
		}

		tuer.AntworteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

// leseKlassenleitung liest und prüft den Eintrag. Bei false steht die Absage schon in der Antwort.
func (t *Tueren) leseKlassenleitung(w http.ResponseWriter, r *http.Request) (klassenleitung, bool) {
	var req klassenleitung
	if !tuer.LeseAnfrage(w, r, &req) {
		return req, false
	}
	// Getrimmt speichern: Ein aus der Zwischenablage mitgeschlepptes Leerzeichen ist
	// unsichtbar, macht das Kürzel aber zu einem anderen — die Klasse bliebe ohne
	// Adresse, ohne dass jemand sieht warum.
	req.Klasse = strings.TrimSpace(req.Klasse)
	req.LehrerEmail = strings.TrimSpace(req.LehrerEmail)

	if req.Klasse == "" || req.LehrerEmail == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Bitte Klasse und E-Mail-Adresse der Lehrkraft angeben", nil)
		return req, false
	}
	// Beim Speichern prüfen wie den Absender (mail_einstellungen.go): Eine Adresse mit
	// Tippfehler fiele sonst erst beim Versand der Mahnliste auf.
	adresse, err := mail.ParseAddress(req.LehrerEmail)
	if err != nil {
		// Ohne Ursache: Der Text von ParseAddress trägt manchmal den Rest der Adresse ins Log.
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die E-Mail-Adresse der Lehrkraft ist ungültig", nil)
		return req, false
	}
	req.LehrerEmail = adresse.Address

	// Gespeichert stünde der Eintrag in keiner Liste, und die Klasse bekäme weiter keine Mail.
	ehemalig, err := repository.IstAdresseEinesEhemaligen(r.Context(), t.DB.Pool, req.LehrerEmail)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return req, false
	}
	if ehemalig {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict,
			"Diese Person ist als ehemalig markiert und bekommt keine Mahnlisten. Bitte die neue Klassenleitung eintragen.", nil)
		return req, false
	}
	return req, true
}

// KlassenleitungLoeschen nimmt die Adresse der Klassenleitung einer Klasse heraus.
// DELETE /api/klassen-mapping/{klasse}
func (t *Tueren) KlassenleitungLoeschen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		klasse := r.PathValue("klasse")
		if klasse == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Bitte eine Klasse angeben", nil)
			return
		}

		ctx := r.Context()

		getroffen, err := repository.LoescheKlassenleitung(ctx, t.DB.Pool, klasse)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		// 204 für etwas, das nie existierte, wäre ein Erfolg, den es nicht gab.
		if getroffen == 0 {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Kein Eintrag für diese Klasse", nil)
			return
		}
		t.ProtokolliereVerwaltung(ctx, tuer.AktionKlassenleitungEntfernt, map[string]any{"klasse": klasse})
		w.WriteHeader(http.StatusNoContent)
	}
}

// leseVersandAnfrage liest die Auswahl eines Versands an Klassen (leseKlassenVersandAnfrage) und weist
// dazu eine Umleitung an die Adresse eines Ehemaligen ab, wie KlassenleitungSetzen den Eintrag: Die
// Listen nennen Schüler mit ihren Büchern.
func (t *Tueren) leseVersandAnfrage(w http.ResponseWriter, r *http.Request) (klassenVersandAnfrage, bool) {
	req, ok := leseKlassenVersandAnfrage(w, r)
	if !ok || req.Umleitung == "" {
		return req, ok
	}
	adresse, err := mail.ParseAddress(req.Umleitung)
	if err != nil {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "„"+req.Umleitung+"“ ist keine E-Mail-Adresse",
			errors.New("umleitung ist keine e-mail-adresse"))
		return req, false
	}
	ehemalig, err := repository.IstAdresseEinesEhemaligen(r.Context(), t.DB.Pool, adresse.Address)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return req, false
	}
	if ehemalig {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict,
			"Diese Person ist als ehemalig markiert und bekommt keine Listen mit Schülern. Bitte eine andere Adresse eintragen.", nil)
		return req, false
	}
	return req, true
}
