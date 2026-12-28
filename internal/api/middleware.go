package api

// Die Glieder der Middleware-Kette ohne eigene Datei; baueKette in router.go legt sie um den Router.

import (
	"log/slog"
	"net/http"
	"os"
	"path"
	"runtime/debug"
	"strings"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/kennung"
)

// panikMiddleware fängt einen Panic in einer Anfrage, schreibt ihn ins Log und antwortet mit 500.
func panikMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// maskiereToken auch hier: Der Bestätigungs-Token steht im Pfad, und ein Panic
				// auf der Seite für Lieferanten schreibt genau diesen Pfad ins Log. Ohne die
				// Maskierung enthielte ein weitergereichtes Logfile funktionierende Links, und
				// die Speicherung als Hash in der Datenbank wäre entwertet.
				slog.Error("PANIC RECOVERED", "methode", r.Method, "pfad", maskiereToken(r.URL.Path), "fehler", err, "stack", string(debug.Stack()))
				// Ohne Ursache: Die Zeile darüber nennt sie samt Stack, eine zweite zählte den Fehler doppelt.
				apierrors.AntworteFehler(w, http.StatusInternalServerError, nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// httpsMiddleware leitet unverschlüsselte Anfragen auf HTTPS um.
func (s *Server) httpsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Ohne Umleitung (APP_ENV local, development, test und der Nullwert in Tests) geht jede
		// Anfrage durch.
		if !s.umleitungAufHTTPS {
			next.ServeHTTP(w, r)
			return
		}

		// /health wird nie umgeleitet.
		//
		// Die Sonde kommt aus dem Container selbst (Docker HEALTHCHECK, wget gegen 127.0.0.1) und
		// damit ohne TLS und ohne X-Forwarded-Proto. Mit Umleitung bekäme sie eine 301 auf
		// https://127.0.0.1:PORT, versuchte dort einen TLS-Handshake gegen den Klartext-Port und
		// scheiterte mit "wrong version number", im Betrieb also immer. Der Container gälte dauerhaft
		// als unhealthy, und alles, was daran hängt (Neustart-Regeln, depends_on: service_healthy,
		// das Deploy-Skript), entschiede nach einer falschen Anzeige.
		//
		// Unbedenklich: Die Antwort ist {"status":"healthy"}, kein Geheimnis, keine Sitzung, kein
		// Cookie. Eine Verbindung im Klartext gibt hier nichts preis.
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}

		istHTTPS := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
		if istHTTPS {
			next.ServeHTTP(w, r)
			return
		}

		erlaubterUrsprung := os.Getenv("ALLOWED_ORIGIN")
		var zielHost string

		if erlaubterUrsprung != "" {
			// Der eingestellte Ursprung verhindert Open Redirect und eine Einschleusung über
			// den Kopf Host.
			zielHost = strings.TrimPrefix(erlaubterUrsprung, "https://")
			zielHost = strings.TrimPrefix(zielHost, "http://")
		} else {
			// Ohne Einstellung gilt r.Host, für den Betrieb unter mehreren Domains.
			zielHost = r.Host
			if strings.ContainsAny(zielHost, "\r\n\t") {
				http.Error(w, "Bad Request", http.StatusBadRequest)
				return
			}
		}

		ziel := "https://" + zielHost + r.URL.RequestURI()
		http.Redirect(w, r, ziel, http.StatusMovedPermanently) // #nosec G710
	})
}

// rumpfGrenzeMiddleware begrenzt, wie viel vom Rumpf einer Anfrage gelesen werden darf.
func rumpfGrenzeMiddleware(grenze int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, grenze)
			next.ServeHTTP(w, r)
		})
	}
}

// corsMiddleware lässt Anfragen anderer Ursprünge nur von der eingestellten Domain der Schule zu
// (ALLOWED_ORIGIN, etwa https://bibliothek.schule.de). Ohne Einstellung gilt nur der eigene
// Ursprung.
func corsMiddleware(next http.Handler) http.Handler {
	erlaubterUrsprung := os.Getenv("ALLOWED_ORIGIN")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ursprung := r.Header.Get("Origin")
		if ursprung == "" {
			// Anfrage vom eigenen Ursprung (ohne Kopf Origin): immer erlaubt.
			next.ServeHTTP(w, r)
			return
		}
		// Nur der eingestellte Ursprung, sonst nichts.
		if erlaubterUrsprung != "" && ursprung == erlaubterUrsprung {
			w.Header().Set("Access-Control-Allow-Origin", erlaubterUrsprung)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			// X-CSRF-Token gehört zwingend dazu: Ohne den Header in dieser Liste
			// scheitert bei gesetztem ALLOWED_ORIGIN jede ändernde Anfrage eines anderen Ursprungs
			// schon am Preflight: Der Schutz gegen CSRF sperrte die Oberfläche aus statt
			// Angreifer. Im Same-Origin-Betrieb hinter Caddy fällt das nicht auf, weil
			// es dort gar keinen Preflight gibt.
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// uuidPfadParameter nennt die Pfad-Parameter, deren Wert immer eine UUID ist, namentlich und
// abschließend, nicht nach einem Namensmuster.
//
// Ein Muster wie „alles, was auf _id endet" wäre hier gefährlich: {barcode_id} endet genauso
// auf _id, trägt aber einen Barcode (VARCHAR(100), etwa "S-abg1-ms3p73…"). Hieße die Route des
// Fotos {id}, wiese die Prüfung jeden Barcode mit 400 ab, bevor die Tür läuft, und kein Foto
// käme je an. Deshalb steht hier eine Liste, die man nur erweitert, wenn die Spalte dahinter
// nachweislich eine UUID ist.
//
// In schema.sql sind leser.id, ausleihen.id und bestellungen_positionen.id UUID. {klasse} ist ein
// Klassenname und gehört nicht dazu.
var uuidPfadParameter = []string{"id", "schueler_id", "ausleihe_id", "position_id"}

// uuidPfadMiddleware weist Anfragen ab, deren UUID-Pfadparameter keine UUID
// sind, bevor sie die Datenbank erreichen. Geprüft wird nur, was in
// uuidPfadParameter steht; die Begründung für diese Liste steht dort.
func uuidPfadMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, name := range uuidPfadParameter {
			wert := r.PathValue(name)
			if wert != "" && !kennung.IstUUID(wert) {
				apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung in der Adresse ist ungültig", nil)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// verlangeRecht lässt eine Anfrage nur durch, wenn das angemeldete Konto das Recht hat oder eines
// der weiteren (tuer.Basis.PruefeRecht, nach der Tabelle der Rechte je Rolle). Mehr als eines
// nennt eine Route, die mehreren Aufgaben dient, etwa die Einstellungen der Schule und der Technik.
func (s *Server) verlangeRecht(recht string, oder ...string) func(http.Handler) http.Handler {
	rechte := append([]string{recht}, oder...)
	return func(next http.Handler) http.Handler {
		// Die Prüfung der UUID sitzt hier und nicht um den ganzen Mux: Dort läse sie
		// r.PathValue("id"), bevor der ServeMux die Route aufgelöst hat, der Wert wäre immer leer,
		// und die Prüfung liefe nie (TestUUIDPruefungGreiftAmMux). Hier ist die Route getroffen und
		// PathValue gefüllt.
		return uuidPfadMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s.PruefeRecht(w, r, next, rechte...)
		}))
	}
}

// verlangeSchueler lässt eine Anfrage nur mit dem Token des Schülerkontos durch
// (tuer.Basis.PruefeSchueler). Eine Sitzung des Personals öffnet diese Türen nicht, das Token
// keine anderen.
func (s *Server) verlangeSchueler(next http.Handler) http.Handler {
	return uuidPfadMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.PruefeSchueler(w, r, next)
	}))
}

// tokenPfade sind die einzigen Pfade, die ein Geheimnis tragen: Im Bestätigungs-Link an
// den Lieferanten steht der Token in der Adresse, sowohl beim Aufruf der Seite selbst
// als auch bei ihren API-Aufrufen. Die längere Variante steht zuerst, damit sie greift.
var tokenPfade = []string{"/api/public/bestellung/", "/bestellung/"}

// maskiereToken schneidet den Bestätigungs-Token aus einem Pfad, bevor er ins Log geht.
//
// Ein Logfile wird weitergereicht, in Tickets gehängt und selten so geschützt wie die
// Datenbank. Ein Token darin wäre ein funktionierender Link — genau das, was die
// Hash-Speicherung in der Datenbank verhindern soll.
func maskiereToken(pfad string) string {
	// Der Router führt „//bestellung/…" zur selben Seite; geprüft wird deshalb der bereinigte Pfad.
	sauber := path.Clean("/" + pfad)
	for _, praefix := range tokenPfade {
		if !strings.HasPrefix(sauber, praefix) {
			continue
		}
		rest := strings.TrimPrefix(sauber, praefix)
		if i := strings.Index(rest, "/"); i >= 0 {
			return praefix + "***" + rest[i:]
		}
		return praefix + "***"
	}
	// Ein „..“ nimmt den Token beim Bereinigen mit; im Pfad, wie er kam, steht er noch, aber nicht
	// sicher im ersten Abschnitt („//“, „./“). Deshalb fällt dort alles hinter dem Präfix weg.
	for _, praefix := range tokenPfade {
		if i := strings.Index(pfad, praefix); i >= 0 {
			return pfad[:i+len(praefix)] + "***"
		}
	}
	return pfad
}
