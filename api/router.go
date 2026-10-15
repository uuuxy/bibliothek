/*
 * Dieses Programm ist freie Software: Sie können es unter den Bedingungen
 * der European Union Public Licence (EUPL), Version 1.2 (oder jeder späteren
 * Version, die von der Europäischen Kommission veröffentlicht wird),
 * weitergeben und/oder modifizieren.
 * * Dieses Programm wird in der Hoffnung vertrieben, dass es nützlich sein wird,
 * jedoch OHNE JEDE GARANTIE; auch ohne die implizite Garantie der
 * MARKTGÄNGIGKEIT oder der EIGNUNG FÜR EINEN BESTIMMTEN ZWECK.
 * Weitere Details finden Sie in der vollständigen EUPL 1.2.
 * * Eine Kopie der EUPL 1.2 sollte in diesem Repository unter der Datei LICENSE
 * verfügbar sein. Andernfalls siehe: https://joinup.ec.europa.eu/collection/eupl/eupl-text-eupl-12
 */

// Package api ist die HTTP-Schicht des Servers: der Router mit den Routenlisten und den Zugängen
// zu den Themen, die Middleware, CSRF, die Bremse je Adresse und die Abmeldung. Die Türen stehen
// je Thema in einem Paket darunter (docs/ARCHITEKTUR.md 5.2.2).
package api

// router.go: der Server, sein Router und die Zugänge zu den Themen. Die Middleware steht in
// middleware.go, jede Route mit ihrem Recht in routen_*.go. Die Türen stehen je Thema in einem
// Paket unter api/ (docs/ARCHITEKTUR.md 5.2.2).

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"bibliothek/api/benutzer"
	"bibliothek/api/bestellung"
	"bibliothek/api/druck"
	"bibliothek/api/inventurlauf"
	"bibliothek/api/katalog"
	"bibliothek/api/lernmittel"
	"bibliothek/api/leser"
	"bibliothek/api/mahnwesen"
	"bibliothek/api/portal"
	"bibliothek/api/schaden"
	"bibliothek/api/system"
	"bibliothek/api/theke"
	"bibliothek/api/tuer"
	"bibliothek/apierrors"
	"bibliothek/auth"
	"bibliothek/db"
	_ "bibliothek/docs"
	"bibliothek/internal/middleware"
	"bibliothek/internal/service"
	"bibliothek/inventur"
	"bibliothek/mailservice"
	"bibliothek/pkg/httpresp"
	"bibliothek/repository"
	"bibliothek/sse"

	sentryhttp "github.com/getsentry/sentry-go/http"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Server wraps the core application dependencies: database, auth, and real-time streaming.
type Server struct {
	tuer.Basis
	nurHTTPS bool
}

// NewServer constructs and returns a new Server instance.
func NewServer(datenbank *db.Database, authenticator *auth.Authenticator, broker *sse.Broker, nurHTTPS bool) *Server {
	// Ab hier liest jeder Mailversand die in der Oberfläche gespeicherte
	// SMTP-Konfiguration statt der Umgebungsvariablen des Containers. Vorher benutzte
	// der Test-Knopf die eine und jeder echte Versand die andere Quelle.
	mailservice.BindeSMTPKonfigAnDatenbank(datenbank.Pool)

	return &Server{
		Basis:    tuer.Basis{DB: datenbank, Auth: authenticator, Broker: broker},
		nurHTTPS: nurHTTPS,
	}
}

// lernmittel ist der Zugang zu den Türen des LMF-Plans. Ein Thema bekommt die Basis des Servers
// als Zeiger, keine Kopie: Was am Server gesetzt wird, gilt auch für seine Türen.
func (s *Server) lernmittel() *lernmittel.Tueren {
	return &lernmittel.Tueren{Basis: &s.Basis}
}

// inventurlauf ist der Zugang zu den Türen der Inventur.
func (s *Server) inventurlauf() *inventurlauf.Tueren {
	return &inventurlauf.Tueren{Basis: &s.Basis}
}

// benutzer ist der Zugang zu den Türen zu Benutzer & Rechte.
func (s *Server) benutzer() *benutzer.Tueren {
	return &benutzer.Tueren{Basis: &s.Basis}
}

// portal ist der Zugang zu den Türen des Portals.
func (s *Server) portal() *portal.Tueren {
	return &portal.Tueren{Basis: &s.Basis}
}

// system ist der Zugang zu den Türen der Systempflege.
func (s *Server) system() *system.Tueren {
	return &system.Tueren{Basis: &s.Basis}
}

// BereitschaftsAlarm prüft die Betriebsbereitschaft und mailt kritische Befunde an die Admins.
// Der Start ruft ihn einmal am Tag (main.go). Die Prüfung steht bei den Türen der Systempflege,
// weil die Seite „Betriebsbereitschaft" dieselbe Lage sammelt.
func (s *Server) BereitschaftsAlarm(ctx context.Context) {
	s.system().BereitschaftsAlarm(ctx)
}

// mahnwesen ist der Zugang zu den Türen des Mahnwesens und der Abgänger.
func (s *Server) mahnwesen() *mahnwesen.Tueren {
	return &mahnwesen.Tueren{Basis: &s.Basis}
}

// schaden ist der Zugang zu den Türen zu Schaden und Ersatz.
func (s *Server) schaden() *schaden.Tueren {
	return &schaden.Tueren{Basis: &s.Basis}
}

// katalog ist der Zugang zu den Türen des Medienkatalogs zu einem Titel und seinen Exemplaren.
func (s *Server) katalog() *katalog.Tueren {
	return &katalog.Tueren{Basis: &s.Basis}
}

// druck ist der Zugang zu den Türen des Druck-Centers.
func (s *Server) druck() *druck.Tueren {
	return &druck.Tueren{Basis: &s.Basis}
}

// bestellung ist der Zugang zu den Türen des Bestellwesens.
func (s *Server) bestellung() *bestellung.Tueren {
	return &bestellung.Tueren{Basis: &s.Basis}
}

// leser ist der Zugang zu den Türen der Leserdatei.
func (s *Server) leser() *leser.Tueren {
	return &leser.Tueren{Basis: &s.Basis}
}

// theke ist der Zugang zu den Türen der Theke.
func (s *Server) theke() *theke.Tueren {
	return &theke.Tueren{Basis: &s.Basis}
}

// Routes configures the HTTP multiplexer using modern Go (1.22+) enhanced routing patterns.
// Maps endpoints to their handlers and wraps protected endpoints in RBAC middleware.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// Instantiate repositories for database queries
	leserAbfragen := repository.NewLeserAbfragen(s.DB.Pool)
	katalogAbfragen := repository.NewKatalogAbfragen(s.DB.Pool)
	ausleihAbfragen := repository.NewAusleihAbfragen(s.DB.Pool)
	protokollAbfragen := repository.NewProtokollAbfragen(s.DB.Pool)
	mahnAbfragen := repository.NewMahnwesenAbfragen(s.DB.Pool)
	kontoAbfragen := repository.NewKontoAbfragen(s.DB.Pool)

	ausleihDienst := service.NewAusleihDienst(s.DB.Pool, leserAbfragen, katalogAbfragen, ausleihAbfragen, protokollAbfragen)
	geraeteDienst := service.NewGeraeteDienst(s.DB.Pool, leserAbfragen, ausleihAbfragen, protokollAbfragen)
	omniboxDienst := service.NewOmniboxDienst(s.DB.Pool, leserAbfragen, katalogAbfragen, ausleihAbfragen, ausleihDienst, geraeteDienst)
	nachbuchDienst := service.NewNachbuchDienst(s.DB.Pool, leserAbfragen, katalogAbfragen, ausleihAbfragen, protokollAbfragen)
	bestellDienst := service.NewBestellDienst(s.DB, katalogAbfragen)

	s.registriereInventurRouten(mux)
	s.registriereAnmeldeRouten(mux)

	// Delegate to domain-specific routers
	s.registriereOeffentlicheRouten(mux)
	s.registriereThekenUndInventurRouten(mux, leserAbfragen, katalogAbfragen, omniboxDienst, nachbuchDienst)
	s.registriereLeserRouten(mux, leserAbfragen, mahnAbfragen, protokollAbfragen)
	s.registriereKatalogRouten(mux, katalogAbfragen, protokollAbfragen)
	s.registriereSystemRouten(mux, protokollAbfragen, kontoAbfragen, s.DB.Pool)
	s.registriereBestellRouten(mux, bestellDienst)

	s.registriereImportRouten(mux)
	s.registriereSwaggerRouten(mux)
	s.registriereOberflaechenRouten(mux)

	return s.baueKette(mux)
}

func (s *Server) registriereInventurRouten(mux *http.ServeMux) {
	// Initialize Inventur sub-module handlers
	if err := os.MkdirAll("uploads", 0750); err != nil {
		log.Printf("router: Upload-Verzeichnis konnte nicht angelegt werden: %v", err)
	}
	// Ein Unterordner uploads/fotos entsteht hier nicht: Schülerfotos liegen verschlüsselt
	// in der Datenbank, und /uploads/ ist ohne Anmeldung lesbar. Ausgeliefert wird nur,
	// was direkt in uploads/ liegt (inventur/api_routen.go).
	inventurAbfragen := inventur.NewBookRepository(s.DB.Pool)
	metadaten := inventur.NeuerMetadatenClient()

	inventurTueren := inventur.NewAPIHandler(inventur.APIHandlerConfig{
		Repo:                 inventurAbfragen,
		Metadaten:            metadaten,
		RequireViewBooks:     s.verlangeRecht("view_books"),
		RequireEditBooks:     s.verlangeRecht("edit_books"),
		RequireDeleteBooks:   s.verlangeRecht("delete_books"),
		RequireAuthenticated: s.VerlangeAnmeldung(),
	})

	// Mount Inventur routes
	mux.Handle("/api/books", inventurTueren)
	mux.Handle("/api/books/", inventurTueren)
	mux.Handle("/api/class-books", inventurTueren)
	mux.Handle("/api/portal/", inventurTueren)
	mux.Handle("/api/lookup/", inventurTueren)
	mux.Handle("/api/admin", inventurTueren)
	mux.Handle("/api/admin/", inventurTueren)
	mux.Handle("/uploads/", inventurTueren)
}

func (s *Server) registriereAnmeldeRouten(mux *http.ServeMux) {
	// Public Endpoints
	mux.Handle("POST /login", anmeldeBremse(http.HandlerFunc(auth.LoginHandler(s.DB.Pool, s.Auth, s.nurHTTPS))))

	// Image Caching (Public)
	mux.HandleFunc("GET /api/images/cover", s.katalog().Cover())

	// CSRF token bootstrap (public): lets API clients obtain a token + cookie before any mutation
	mux.HandleFunc("GET /api/csrf-token", s.csrfToken())

	// Token refresh (sliding window) — exempt from CSRF via middleware config
	mux.HandleFunc("POST /api/auth/refresh", auth.RefreshTokenHandler(s.Auth, s.nurHTTPS))

	// Session-Restore für den SPA-Boot: prüft Cookie + DB-Zustand, liefert Login-Shape
	mux.HandleFunc("GET /api/auth/me", auth.MeHandler(s.DB.Pool, s.Auth))

	// Logout — blacklists the current token and clears the session cookie
	mux.HandleFunc("POST /api/auth/logout", s.abmelden())

	// Sperre nach Inaktivität: gilt am Server für die Anmeldung, mit der die Anfrage kommt.
	// Entsperren prüft ein Passwort und hängt deshalb an derselben Bremse wie /login.
	mux.HandleFunc("POST /api/auth/sperren", auth.SperrenHandler(s.Auth))
	mux.Handle("POST /api/auth/entsperren", anmeldeBremse(auth.EntsperrenHandler(s.DB.Pool, s.Auth)))

	mux.HandleFunc("GET /health", s.lebenszeichen())
}

func (s *Server) registriereImportRouten(mux *http.ServeMux) {
	// ALTSOFTWARE CSV Import (Accessible by Admin)
	mux.Handle("POST /api/import/altsoftware", s.verlangeRecht("manage_inventory")(s.system().AltsoftwareImport()))
	mux.Handle("POST /api/admin/import-bestand", s.verlangeRecht("manage_inventory")(http.HandlerFunc(s.system().BestandImport)))
	mux.Handle("POST /api/admin/sync-covers", s.verlangeRecht("manage_inventory")(s.katalog().CoverAbgleichen()))
}

func (s *Server) registriereSwaggerRouten(mux *http.ServeMux) {
	// Swagger interactive documentation (Only accessible in local/development mode)
	if os.Getenv("APP_ENV") == "local" || os.Getenv("APP_ENV") == "development" {
		mux.Handle("GET /swagger/", httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		))
		mux.HandleFunc("GET /swagger", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
		})
	}
}

func (s *Server) registriereOberflaechenRouten(mux *http.ServeMux) {
	// Intercept missing favicon.ico to prevent fallback to index.html and 404 errors
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	// Serve Svelte frontend static assets from build directory.
	// os.OpenRoot bindet alle Datei-Zugriffe OS-seitig an dist/ — der frühere
	// os.Stat auf den konkatenierten Pfad war als Existenz-Orakel außerhalb
	// des Verzeichnisses nutzbar (gosec G304, Projekt-Learning in .jules/sentinel.md).
	oberflaeche, oberflaecheFehler := os.OpenRoot("./frontend/dist")
	if oberflaecheFehler != nil {
		log.Printf("router: frontend/dist nicht verfügbar (%v) — SPA-Auslieferung deaktiviert", oberflaecheFehler)
	}
	mux.HandleFunc("/", liefereOberflaeche(oberflaeche))
}

func (s *Server) baueKette(mux http.Handler) http.Handler {
	// Wrap mux in logging, rate limiting, HTTPS redirect, body size limit and RBAC blocking middlewares
	// 100 MB — bewusst großzügig und bewusst global.
	//
	// Die Zahl klingt nach Speicherrisiko, ist aber keins: rumpfGrenzeMiddleware setzt
	// http.MaxBytesReader, und der BEGRENZT nur, wie viel ein Handler lesen darf. Er
	// puffert nichts. Wer 100 MB schickt, ohne dass ein Handler sie liest, belegt keinen
	// Speicher; wer mehr schickt, bekommt einen Lesefehler.
	//
	// Kleiner setzen wäre riskanter als es aussieht: Über diesen einen Wert laufen auch
	// der Altsoftware-Import, der Bestands-Import und der Excel-Katalogimport. Ein zu enger
	// Wert bricht sie mitten im Lauf, und zwar mit einer Meldung, die nicht nach
	// "Datei zu groß" klingt. Eine getrennte, kleinere Grenze für alles außer den
	// Import-Routen wäre der saubere Weg — dafür muss aber jede Upload-Route einzeln
	// belegt sein, sonst bricht genau die eine, die man übersehen hat.
	rumpfGrenze := rumpfGrenzeMiddleware(100 * 1024 * 1024)
	bremse := anfrageBremse(anfragenJeSekundeAusUmgebung())
	frist := fristMiddleware(bearbeitungsfristVorgabe)

	// Chain: PanicRecovery -> Sentry -> SecurityHeaders -> CORS -> Logging -> HTTPSRedirect -> Lesefrist -> BodyLimiter -> TimeoutLimiter -> RateLimiter -> CSRF -> Kompression -> Mux
	//
	// Kompression sitzt innen am Mux: Gepackt wird, was ein Handler liefert. Hinter CORS,
	// weil CORS den Vary-Kopf setzt statt ergänzt und Accept-Encoding sonst daraus fiele.
	//
	// erweitereLesefristFuerLangeUploads steht VOR dem BodyLimiter und damit vor jedem
	// Lesen des Rumpfes — danach gesetzt käme die Frist zu spät. Sie hebt die strenge
	// serverweite ReadTimeout (main.go) für die Import-Endpunkte an.
	// Hinweis: Die frühere RBACBlockMiddleware (hartkodierte Pfad-Allowlist für LEHRER/HELFER)
	// wurde entfernt. Sie überstimmte das konfigurierbare role_permissions-System und sorgte dafür,
	// dass z. B. ein LEHRER seine im PermissionManager gewährten Rechte (view_students etc.) nicht
	// nutzen konnte. Autorisierung erfolgt nun einheitlich über verlangeRecht/RequireRoles.
	sentry := sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle
	// uuidPfadMiddleware steht hier NICHT mehr: Von außen um den Mux gelegt
	// las sie r.PathValue("id"), bevor die Route aufgelöst war — der Wert ist dort immer
	// leer, die Prüfung lief also nie (Audit-Befund 01.08.2026). Sie sitzt jetzt in
	// verlangeRecht, also hinter dem Routing, wo PathValue gefüllt ist.
	kette := panikMiddleware(sentry(middleware.Sicherheitskopfzeilen(corsMiddleware(logMiddleware(s.httpsMiddleware(erweitereLesefristFuerLangeUploads(rumpfGrenze(frist(bremse(s.csrfMiddleware(kompressionMiddleware(mux))))))))))))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log incoming request without exposing IP addresses (.RemoteAddr stripped for DSGVO)
		//
		// maskiereToken: Der Bestätigungs-Link an den Lieferanten trägt sein Geheimnis IM
		// Pfad. Ohne die Maskierung stünde jeder verschickte Link im Klartext in dieser
		// Zeile — und damit in einem Logfile, das weitergereicht und in Tickets gehängt
		// wird. Das hätte die Hash-Speicherung in der Datenbank wieder entwertet.
		// #nosec G706
		log.Printf("Incoming Request: %s %s", r.Method, maskiereToken(r.URL.Path))
		kette.ServeHTTP(w, r)
	})
}

// lebenszeichen antwortet mit dem DB-Verbindungsstatus (Liveness-/Readiness-Probe).
func (s *Server) lebenszeichen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(tuer.HeaderContentType, tuer.ContentTypeJSON)
		if err := s.DB.Pool.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			httpresp.Schreibe(w, []byte(`{"status":"unhealthy","error":"database unreachable"}`))
			return
		}
		httpresp.Schreibe(w, []byte(`{"status":"healthy"}`))
	}
}

// liefereOberflaeche liefert die statischen Frontend-Assets aus frontendRoot und fällt für
// unbekannte Pfade auf die App-Shell (index.html) zurück. os.OpenRoot bindet alle
// Datei-Zugriffe OS-seitig an dist/ (Schutz gegen Path-Traversal, gosec G304).
func liefereOberflaeche(oberflaeche *os.Root) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			apierrors.SendHTTPError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
			return
		}
		if oberflaeche == nil {
			apierrors.SendHTTPError(w, http.StatusServiceUnavailable, errors.New("frontend assets unavailable"))
			return
		}
		relativ := strings.TrimPrefix(r.URL.Path, "/")
		if relativ != "" {
			if angabe, err := oberflaeche.Stat(relativ); err == nil && !angabe.IsDir() {
				http.ServeFileFS(w, r, oberflaeche.FS(), relativ)
				return
			}
		}

		// Ein unbekannter /api/-Pfad ist ein Fehler, keine Seite.
		//
		// Vorher bekam auch er die App-Shell: Ein vertippter, umbenannter oder mit der
		// falschen Methode aufgerufener Endpunkt antwortete mit "200 text/html", und der
		// Aufrufer scheiterte erst beim JSON-Parsen — mit einer Meldung, die nichts mit der
		// Ursache zu tun hat. Beim Suchen nach dem Berichte-Fehler hat genau das die
		// Diagnose fast in die falsche Richtung geschickt.
		//
		// Die App-Shell bleibt fuer alles andere richtig: /schuelerdatei, /bestellungen und
		// jede andere Route der Oberflaeche existiert nur im Browser.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			apierrors.SendHTTPError(w, http.StatusNotFound, fmt.Errorf("unbekannter Endpunkt: %s %s", r.Method, r.URL.Path))
			return
		}

		// SPA-Fallback: alle unbekannten Pfade auf die App-Shell
		http.ServeFileFS(w, r, oberflaeche.FS(), "index.html")
	}
}
