package api

import (
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/pkg/clientip"
	"bibliothek/internal/pkg/ratelimit"
)

// meldungZuVieleAnfragen steht an der Oberfläche, wenn die Bremse eine Anfrage abweist.
const meldungZuVieleAnfragen = "Zu viele Anfragen in kurzer Zeit. Bitte einen Moment warten."

// anmeldungenJeAdresse sagt, wie viele voll ausgeschöpfte Anmeldungen eine Adresse zusammen
// trägt. Das Zehnfache von 50 lässt einer Schule Luft: Der Lasttest mit 25 Theken kam auf rund
// 29 Anfragen und 56 Katalogsuchen je Sekunde (ARCHITEKTUR 10.3). Es hält aber auf, wer sich viele
// Anmeldungen holt, um die Grenze je Anmeldung zu vervielfachen.
const anmeldungenJeAdresse = 10

// anfrageBremse lässt je Anmeldung höchstens jeSekunde Anfragen in der Sekunde durch, ohne gültige
// Anmeldung je Adresse, und je Adresse zusammen das anmeldungenJeAdresse-fache. Je Adresse allein
// gezählt, teilten sich alle Geräte hinter dem Router einer Schule einen Vorrat, sobald der Server
// außerhalb des Schulnetzes steht: Theken, Lehrerzimmer und das Portal im WLAN. Eine Klasse im
// Portal hielte dann einen Scan an der Theke auf.
// Ausgenommen sind Pfade, bei denen ein einzelner Seitenaufruf Dutzende Anfragen erzeugt; die
// Begründung steht an der Ausnahmeliste.
func anfrageBremse(jeSekunde int, anmeldung *auth.Anmeldung) func(http.Handler) http.Handler {
	jeAbsender := ratelimit.New(jeSekunde)
	jeAdresse := ratelimit.New(jeSekunde * anmeldungenJeAdresse)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Bilder und Uploads sind ausgenommen, weil ein Seitenaufruf oft Dutzende Bilder
			// gleichzeitig lädt. /api/barcode gehört in dieselbe Klasse: Der Stapeldruck der
			// Ausweise einer Klasse (designer/Druckvorschau.svelte, je Leser eine Kartenseite) ruft
			// je Karte ein <img src="/api/barcode…"> fast gleichzeitig ab; mit Bremse käme ein Teil
			// davon als 429 zurück. Der Browser legt die Bilder nicht ab
			// (internal/middleware/sicherheitskopfzeilen.go), jeder Seitenaufruf holt sie neu.
			// Der Pfad muss genau passen, damit /api/barcode/next (JSON) gebremst bleibt.
			// /assets/ sind die Programmdateien der Oberfläche (Programmteile, Schriften, Bilder der
			// Hilfe): Ein Browser ohne sie holt beim ersten Öffnen Dutzende auf einmal, gemessen 45 der
			// 51 Anfragen der Anmeldeseite. Sie kommen von der Platte, ohne Datenbank.
			// Der Aufbau der Live-Leitung (/events) zählt mit: Jeder prüft die Anmeldung in der
			// Datenbank, und die Oberfläche baut eine abgebrochene Leitung mit wachsender
			// Wartezeit wieder auf (liveEvents.js), nimmt also kaum vom Kontingent.
			if strings.HasPrefix(r.URL.Path, "/api/images/cover") || strings.HasPrefix(r.URL.Path, "/uploads/") || strings.HasPrefix(r.URL.Path, "/assets/") || r.URL.Path == "/api/barcode" {
				next.ServeHTTP(w, r)
				return
			}

			adresse := clientip.AusAnfrage(r)
			// Erst der Vorrat des Absenders, dann der seiner Adresse: Ein Gerät, das außer Takt
			// gerät, nimmt vom gemeinsamen Vorrat nur, was es selbst durchlassen darf.
			if !jeAbsender.LaesstDurch(absender(r, anmeldung, adresse)) || !jeAdresse.LaesstDurch(adresse) {
				// Nach einer Sekunde ist der Vorrat wieder voll. Die Oberfläche schickt eine Anfrage mit dieser
				// Angabe still noch einmal (frontend/src/lib/utils/anfrageBremse.js); bearbeitet hat der
				// Server sie nicht.
				w.Header().Set("Retry-After", "1")
				apierrors.AntworteFehlerMitMeldung(w, http.StatusTooManyRequests, meldungZuVieleAnfragen, nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// absender nennt, wessen Vorrat eine Anfrage nimmt: den ihrer Anmeldung, wenn das Cookie echt
// signiert ist, sonst den ihrer Adresse. Ein gefälschtes oder abgelaufenes Token holt sich so
// keinen frischen Vorrat.
func absender(r *http.Request, anmeldung *auth.Anmeldung, adresse string) string {
	if cookie, err := r.Cookie("session_token"); err == nil {
		if sitzung := anmeldung.SignierteSitzung(cookie.Value); sitzung != "" {
			return "anmeldung " + sitzung
		}
	}
	return "adresse " + adresse
}

// anfragenJeSekundeAusUmgebung liefert, wie viele Anfragen je Adresse und Sekunde durchgehen.
//
// Die Vorgabe ist 50, der Wert des Betriebs. RATE_LIMIT setzt einen anderen nur für die
// E2E-Suite: Ein Browser an einer Adresse läuft dort ohne menschliche Pausen durch alle
// Abläufe, und jeder Seitenaufruf löst mehrere Anfragen aus. Der Wert macht den Testlauf
// verlässlich, statt ihn an einem Zufall scheitern zu lassen.
//
// Nicht an APP_ENV gekoppelt: Eine Grenze, die sich je nach Umgebung selbst verstellt, ist in
// dem Moment weg, in dem jemand APP_ENV falsch setzt. So steht der abweichende Wert sichtbar
// in docker-compose.local.yml und nirgends sonst.
func anfragenJeSekundeAusUmgebung() int {
	roh := os.Getenv("RATE_LIMIT")
	if roh == "" {
		return 50
	}
	n, err := strconv.Atoi(roh)
	if err != nil || n <= 0 {
		slog.Warn("RATE_LIMIT ist keine positive Zahl — es gilt die Vorgabe 50", "wert", roh)
		return 50
	}
	return n
}
