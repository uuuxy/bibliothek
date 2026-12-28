package api

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"bibliothek/internal/auth"
)

// langLaufendeFrist gilt für Vorgänge, die naturgemäß Minuten dauern: Katalog- und
// Schülerimporte berühren zehntausende Zeilen in einer Transaktion.
//
// 5 Minuten, abgestimmt auf die Grenze für Uploads in der Oberfläche (apiFetch.js) und auf Caddys
// response_header_timeout. Alle drei müssen dieselbe Frist meinen — läuft die kürzeste
// vorne weg, bricht der Vorgang dort ab, wo niemand die Meldung sieht.
const langLaufendeFrist = 5 * time.Minute

// langLaufendePfade sind die Endpunkte, für die langLaufendeFrist gilt.
//
// Mit der Frist eines Barcode-Scans (15 Sekunden) liefe ein Import nicht durch: Der Server bräche
// nach 15 s am Kontext der Datenbank ab, mitten in der Transaktion, während der Browser noch 5
// Minuten wartet.
var langLaufendePfade = []string{
	"/api/import/",          // Paket der Übernahme aus der bisherigen Bibliothekssoftware: bis 100 MB über die Leitung der Schule
	"/api/books/import",     // Listenimport: je unbekannter ISBN eine Abfrage der Katalogdienste, 10 parallel
	"/api/lusd/",            // LUSD-Vorschau und -Import (ganze Jahrgänge)
	"/api/admin/mahnungen/", // Sammeldruck über alle Klassen
	// Sammelversand: je Klasse eine Mail, die Oberfläche wartet FRIST_SAMMELVERSAND_MS.
	"/api/mail/send-bulk-overdue",
	"/api/abgaenger/mail",
	// Adressabgleich von Hand: Anmeldung am Webmail und Abruf des Adressbuchs dürfen zwei Minuten
	// dauern (adressabgleich.gesamtfrist), die Maske wartet 150 Sekunden.
	"/api/admin/settings/adressabgleich/lauf",
}

// LesefristVorgabe ist die Frist, in der eine gewöhnliche Anfrage vollständig
// eingelesen sein muss (Kopf und Rumpf). Sie steht am http.Server als ReadTimeout.
//
// 30 Sekunden sind für jede normale Anfrage dieser Anwendung reichlich — der größte
// gewöhnliche Rumpf ist ein Foto-Upload. Die Import-Endpunkte brauchen mehr und holen
// es sich in erweitereLesefristFuerLangeUploads.
const LesefristVorgabe = 30 * time.Second

// bearbeitungsfristVorgabe ist die Frist der fristMiddleware für einen gewöhnlichen Aufruf
// (Barcode-Scan, Suche, Formular); lang laufende Pfade bekommen langLaufendeFrist. Sie trägt
// einen Namen, weil die Idempotenz der Theke an ihr hängt: Eine Reservierung des Schlüssels
// gilt nach repository.IdempotenzReservierungsfrist als verwaist, und das stimmt nur, wenn jede
// Arbeit vorher abgebrochen und ihre Antwort gespeichert ist (idempotenz_fristen_test.go).
const bearbeitungsfristVorgabe = 15 * time.Second

// anfrageFrist bestimmt die Frist für einen Pfad. Ausgelagert, damit die Zuordnung
// ohne HTTP-Aufbau prüfbar ist — eine Ausnahmeliste, die man nur im Betrieb testen
// kann, ist genau die Sorte Schutz, die man irrtümlich für wirksam hält.
func anfrageFrist(pfad string, vorgabe time.Duration) time.Duration {
	if istLangLaufend(pfad) {
		return langLaufendeFrist
	}
	if slices.Contains(anmeldePfade, pfad) {
		return anmeldungsFrist
	}
	return vorgabe
}

// istLangLaufend sagt, ob der Pfad in langLaufendePfade steht.
func istLangLaufend(pfad string) bool {
	for _, praefix := range langLaufendePfade {
		if strings.HasPrefix(pfad, praefix) {
			return true
		}
	}
	return false
}

// anmeldePfade brauchen mehr als die Frist eines Scans: Die Prüfung am Mailserver oder
// Verzeichnisdienst darf 15 Sekunden dauern, danach kommen Sitzung und Rechte oder, bei gestörtem
// Server, die Prüfung gegen den Prüfwert der Sitzung. Die Türen setzen ihre eigene Frist
// (auth.AnmeldeFrist); eine kürzere hier kappte sie, und genau der Weg für den gestörten Server
// fände einen abgelaufenen Kontext vor. Die Lesefrist der Verbindung bleibt die Vorgabe: Eine
// Anmeldung ist klein.
var anmeldePfade = []string{"/login", "/api/auth/entsperren", "/api/public/schuelerkonto/anmelden"}

// anmeldungsFrist lässt der Frist der Türen Luft für das Schreiben der Antwort.
const anmeldungsFrist = auth.AnmeldeFrist + 5*time.Second

// erweitereLesefristFuerLangeUploads hebt die Lesefrist der Verbindung für genau die
// Endpunkte an, die große Dateien entgegennehmen.
//
// Sie ist die Gegenseite von ReadTimeout am Server: Ohne diese Middleware müsste die
// serverweite Frist so großzügig sein wie der langsamste Import (100 MB Datei aus der bisherigen Bibliothekssoftware über
// die Leitung einer Schule), und damit wäre sie für alle anderen Endpunkte wirkungslos.
// Umgekehrt bräche eine strenge serverweite Frist mitten in den Upload, den niemand abbrechen
// will. Also: streng als Vorgabe, großzügig für die bekannten Pfade, dieselbe Liste wie bei
// der Bearbeitungsfrist (langLaufendePfade).
//
// Schlägt das Setzen der Frist fehl (ResponseWriter ohne SetReadDeadline, etwa in manchen
// Testaufbauten), läuft die Anfrage weiter, und die serverweite Frist gilt unverändert. Ein
// Upload, der daran scheitert, ist ein sichtbarer Fehler; eine Anfrage, abgewiesen wegen einer
// fehlenden freiwilligen Schnittstelle, wäre ein Rätsel.
func erweitereLesefristFuerLangeUploads(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if istLangLaufend(r.URL.Path) {
			if err := http.NewResponseController(w).SetReadDeadline(time.Now().Add(langLaufendeFrist)); err != nil {
				slog.Warn("Lesefrist nicht verlängerbar, es gilt die Vorgabe", "pfad", r.URL.Path, "fehler", err)
			}
		}
		next.ServeHTTP(w, r)
	})
}

// istLiveStrom erkennt den SSE-Strom. Er bleibt offen und schickt jedes Ereignis einzeln;
// Bearbeitungsfrist und Kompression gelten für ihn nicht. Der genaue Pfad, nicht das
// Teilwort: Eine Datei der Oberfläche darf events-….js heißen.
func istLiveStrom(pfad string) bool {
	return pfad == "/events"
}

// fristMiddleware gibt jeder Anfrage eine Frist im Kontext (anfrageFrist).
//
// Der Live-Strom bleibt ohne Frist, er ist immer offen. Alles andere bekommt eine, auch die
// langen Vorgänge: Eine Anfrage ganz ohne Frist hinge im Zweifel für immer und hielte eine
// Verbindung zur Datenbank fest.
func fristMiddleware(frist time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if istLiveStrom(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), anfrageFrist(r.URL.Path, frist))
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
