package tuer

import (
	"context"
	"errors"
	"net/http"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
)

// PruefeSitzung liest das Cookie der Sitzung und prüft das Token. Bei einem Fehler liefert sie
// dazu den Status, mit dem die Tür antwortet.
func (b *Basis) PruefeSitzung(r *http.Request) (*auth.Claims, int, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return nil, http.StatusUnauthorized, err
		}
		return nil, http.StatusBadRequest, err
	}
	// PruefeToken prüft neben Signatur und Sperrliste auch, ob das Konto noch aktiv und die
	// Sitzung nach Inaktivität nicht gesperrt ist, beides in der Datenbank; eine zweite Prüfung
	// braucht es hier nicht.
	claims, err := b.Auth.PruefeToken(r.Context(), cookie.Value)
	if errors.Is(err, auth.ErrPruefungGestoert) {
		// Datenbank-Aussetzer: abgelehnt, aber nicht als abgelaufene Sitzung. Eine 401
		// meldet den Arbeitsplatz im Client ab (apiFetch → sitzungAbgelaufen).
		return nil, http.StatusServiceUnavailable, err
	}
	if errors.Is(err, auth.ErrSitzungGesperrt) {
		// Gesperrt nach Inaktivität oder nach der Höchstdauer: Die Anmeldung gilt weiter,
		// antwortet aber nicht, bis das Passwort eingegeben ist. 423 statt 401, damit der Client
		// den Sperrbildschirm zeigt und nicht abmeldet.
		return nil, http.StatusLocked, err
	}
	if err != nil {
		return nil, http.StatusUnauthorized, err
	}

	return claims, 0, nil
}

// IstSitzungGueltig sagt einer Antwort ohne Ende wie der Live-Leitung, ob die Anmeldung noch gilt,
// mit der sie begann: abgemeldet, gesperrt oder ohne aktives Konto heißt nein. Ein Aussetzer der
// Datenbank (503) sagt über die Anmeldung nichts; die Antwort läuft dann weiter. Gilt die Anmeldung,
// trägt r danach die Rolle von jetzt: Nach ihr fragt die Leitung, was das Konto sehen darf.
func (b *Basis) IstSitzungGueltig(r *http.Request) bool {
	frisch, status, err := b.PruefeSitzung(r)
	if err != nil {
		return status == http.StatusServiceUnavailable
	}
	if vomAufbau, ok := auth.ClaimsAusKontext(r.Context()); ok {
		vomAufbau.Rolle = frisch.Rolle
	}
	return true
}

// sendeSitzungsfehler schickt den Fehler aus PruefeSitzung an den Client: einen Satz der
// Anmeldung, die Ursache nur ins Log. Der Text der Prüfung („failed to parse token: …") gehört
// nicht an die Theke.
func sendeSitzungsfehler(w http.ResponseWriter, status int, err error) {
	switch {
	case errors.Is(err, auth.ErrPruefungGestoert):
		apierrors.AntworteFehlerMitMeldung(w, status, auth.MeldungPruefungGestoert, err)
	case errors.Is(err, auth.ErrHoechstdauerErreicht):
		apierrors.AntworteFehlerMitMeldung(w, status, auth.MeldungHoechstdauerErreicht, err)
	case errors.Is(err, auth.ErrSitzungGesperrt):
		apierrors.AntworteFehlerMitMeldung(w, status, auth.MeldungSitzungGesperrt, err)
	default:
		apierrors.AntworteFehlerMitMeldung(w, status, auth.MeldungNichtAngemeldet, err)
	}
}

// erlaubeZugriff legt die Angaben der Sitzung in den Kontext der Anfrage und ruft next.
func erlaubeZugriff(w http.ResponseWriter, r *http.Request, next http.Handler, claims *auth.Claims) {
	ctx := context.WithValue(r.Context(), auth.ClaimsSchluessel, claims)
	next.ServeHTTP(w, r.WithContext(ctx))
}

// VerlangeAnmeldung verlangt eine gültige Sitzung und kein bestimmtes Recht: für Endpunkte, die
// jede angemeldete Rolle öffnet. Welche das sind, hält internal/api/nur_sitzung_liste_test.go fest;
// keiner davon darf Schülerdaten führen. Eine UUID im Pfad prüft sie nicht; eine Route mit
// Kennung im Pfad steht deshalb hinter verlangeRecht (internal/api/uuid_pfadparameter_test.go).
//
// Der erste Fall war der SSE-Stream /events, den die Oberfläche direkt nach der Anmeldung
// aufbaut. Hinge er an einem Fachrecht, bekäme eine Rolle ohne dieses Recht keine Absage,
// sondern eine Schleife neuer Verbindungen und nach 25 s ohne Herzschlag das Offline-Overlay
// aus App.svelte. Der Stream trägt nur Ereignisse der Theke (Art, Kennung des Lesers, Zeit),
// keinen Namen und kein Buch; deshalb genügt hier die Sitzung.
func (b *Basis) VerlangeAnmeldung() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, status, err := b.PruefeSitzung(r)
			if err != nil {
				sendeSitzungsfehler(w, status, err)
				return
			}
			erlaubeZugriff(w, r, next, claims)
		})
	}
}
