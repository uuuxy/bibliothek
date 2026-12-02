package auth

import (
	"errors"
	"net/http"
	"time"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/httpresp"
)

// SitzungVerlaengern liefert die Tür, die eine gültige Sitzung still verlängert: Ist das Token
// gültig und nicht widerrufen, kommt ein neues mit frischer Laufzeit. Das alte kommt nicht auf
// die Sperrliste, weil gleichzeitige Anfragen es noch benutzen. So muss sich niemand mitten in
// einer Schicht neu anmelden.
//
// Erneuert wird nur ein Token mit einer Zeile in sitzungen; das neue trägt dieselbe Kennung, eine
// Sperre nach Inaktivität bleibt also bestehen. Ein Token ohne Zeile läuft aus: Es ließe sich
// sonst beliebig lange halten, ohne je sperrbar zu sein.
func SitzungVerlaengern(anmeldung *Anmeldung) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, MeldungNichtAngemeldet, nil)
				return
			}
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, apierrors.MeldungAnfrageUnlesbar, err)
			return
		}

		// Eine gesperrte Anmeldung wird verlängert wie jede andere: Sie läuft weiter, bis jemand
		// aufschließt.
		claims, err := anmeldung.PruefeTokenTrotzSperre(r.Context(), cookie.Value)
		if errors.Is(err, ErrPruefungGestoert) {
			// Ein Aussetzer der Datenbank ist keine abgelaufene Sitzung: 503 statt 401, sonst
			// meldet die Oberfläche ab. Die Ursache bleibt im Log.
			apierrors.AntworteFehlerMitMeldung(w, http.StatusServiceUnavailable, MeldungPruefungGestoert, err)
			return
		}
		if err != nil {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, MeldungNichtAngemeldet, err)
			return
		}
		erneuereSitzung(w, r, anmeldung, claims)
	}
}

// erneuereSitzung stellt für eine geprüfte Sitzung ein neues Token aus, wenn weniger als die
// halbe Laufzeit übrig ist und die Zeile in sitzungen sich verlängern lässt; sonst bleibt es beim
// alten.
func erneuereSitzung(w http.ResponseWriter, r *http.Request, anmeldung *Anmeldung, claims *Claims) {
	// Erst ab der halben Laufzeit, sonst entstünde bei häufigen Anfragen ein Token nach dem
	// anderen.
	if claims.ExpiresAt != nil {
		rest := time.Until(claims.ExpiresAt.Time)
		if rest > anmeldung.laufzeit/2 {
			w.Header().Set(headerContentType, contentTypeJSON)
			httpresp.SchreibeJSON(w, map[string]string{"status": "ok", "refresh": "skipped"})
			return
		}
	}

	// claims.Rolle ist hier schon die aktuelle Rolle aus der Datenbank: PruefeToken ersetzt die im
	// alten Token signierte. Schriebe die Verlängerung die alte fort, bliebe ein entzogenes Recht
	// unbegrenzt erhalten.
	verlaengert, err := anmeldung.Sitzungen.verlaengere(r.Context(), claims.SitzungID, time.Now().Add(anmeldung.laufzeit))
	if err != nil {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusServiceUnavailable, MeldungPruefungGestoert, err)
		return
	}
	if !verlaengert {
		w.Header().Set(headerContentType, contentTypeJSON)
		httpresp.SchreibeJSON(w, map[string]string{"status": "ok", "refresh": "skipped"})
		return
	}

	neuesToken, err := anmeldung.ErzeugeToken(claims.KontoID, claims.Rolle, claims.SitzungID)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    neuesToken,
		Path:     "/",
		Expires:  time.Now().Add(anmeldung.laufzeit),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})

	w.Header().Set(headerContentType, contentTypeJSON)
	httpresp.SchreibeJSON(w, map[string]string{"status": "ok", "refresh": "renewed"})
}
