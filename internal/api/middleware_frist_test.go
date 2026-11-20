package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bibliothek/internal/auth"
)

// Nur der Live-Strom läuft ohne Bearbeitungsfrist. Ein Pfad, der /events nur als Teilwort
// trägt, ist eine gewöhnliche Anfrage und bekommt die Frist.
func TestFristMiddleware_NurDerLiveStromBleibtOhneFrist(t *testing.T) {
	var hatFrist bool
	kette := fristMiddleware(bearbeitungsfristVorgabe)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, hatFrist = r.Context().Deadline()
	}))
	for pfad, erwartet := range map[string]bool{
		"/events":               false,
		"/assets/events-abc.js": true,
		"/api/events/export":    true,
		"/api/books":            true,
	} {
		kette.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, pfad, nil))
		if hatFrist != erwartet {
			t.Errorf("GET %s: Frist gesetzt = %v, erwartet %v", pfad, hatFrist, erwartet)
		}
	}
}

// TestAnfrageFrist belegt die Zuordnung der Fristen ohne Aufbau über HTTP.
//
// Liefen alle Pfade außer /events unter derselben Frist von 15 Sekunden, auch der
// Altsoftware-Import, bräche der Server beim echten Altbestand (11.076 Titel, 61.580 Exemplare)
// mitten in der Transaktion ab, während der Browser noch 5 Minuten wartet.
func TestAnfrageFrist(t *testing.T) {
	const standard = 15 * time.Second

	faelle := []struct {
		pfad     string
		erwartet time.Duration
		warum    string
	}{
		{"/api/import/altsoftware", langLaufendeFrist, "Katalogimport dauert Minuten"},
		{"/api/admin/import-bestand", langLaufendeFrist, "Bestandsimport dauert Minuten"},
		// Der Listenimport braucht die lange Frist: Eine Liste mit 200 unbekannten ISBNs
		// braucht bei 10 parallelen Abfragen eine Minute; unter 15 Sekunden bräche der
		// Server am Kontext ab.
		{"/api/books/import", langLaufendeFrist, "Listenimport fragt je ISBN den Katalog"},
		{"/api/admin/sync-covers", langLaufendeFrist, "Cover-Abgleich laeuft ueber den ganzen Bestand"},
		{"/api/lusd/import", langLaufendeFrist, "LUSD-Import umfasst ganze Jahrgaenge"},
		{"/api/lusd/preview", langLaufendeFrist, "Vorschau liest dieselbe Datei"},
		{"/api/admin/mahnungen/bulk-print", langLaufendeFrist, "Sammeldruck ueber alle Klassen"},
		{"/api/admin/settings/adressabgleich/lauf", langLaufendeFrist, "Webmail-Abruf darf zwei Minuten dauern"},
		// Anmelden und Entsperren setzen auth.AnmeldeFrist; die Frist der Mitte darf sie nicht kappen,
		// sonst fände der Weg bei gestörtem Mailserver einen abgelaufenen Kontext vor.
		{"/login", anmeldungsFrist, "Anmeldung wartet bis zu 15 s auf den Mailserver"},
		{"/api/auth/entsperren", anmeldungsFrist, "Entsperren prüft wie die Anmeldung"},

		// Alltagspfade behalten die kurze Frist, sonst hält ein hängender Scan
		// minutenlang eine Verbindung zur Datenbank fest.
		{"/api/buecher", standard, "normale Abfrage"},
		{"/api/inventur/scan", standard, "Scan muss schnell sein"},
		{"/api/schueler", standard, "normale Abfrage"},
		// Grenze des Präfixes: /api/importeur ist kein Import-Pfad.
		{"/api/importeur", standard, "aehnlicher Name, anderer Endpunkt"},
	}

	for _, f := range faelle {
		if got := anfrageFrist(f.pfad, standard); got != f.erwartet {
			t.Errorf("anfrageFrist(%q) = %v, erwartet %v (%s)", f.pfad, got, f.erwartet, f.warum)
		}
	}
}

// TestUUIDPruefungGreiftAmMux: uuidPfadMiddleware liest r.PathValue("id"), und PathValue füllt
// erst der ServeMux beim Treffer. Umschlösse die Middleware den Mux von außen, wäre der Wert zu
// ihrer Laufzeit immer leer, und die Prüfung liefe nie. Der Test fährt beide Anordnungen und
// zeigt den Unterschied am Verhalten, nicht am Code.
func TestUUIDPruefungGreiftAmMux(t *testing.T) {
	ziel := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux := http.NewServeMux()
	mux.Handle("GET /api/dinge/{id}", uuidPfadMiddleware(ziel))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/dinge/kein-uuid", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("ungueltige UUID INNERHALB des Mux = %d, erwartet 400", rec.Code)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/dinge/3f2504e0-4f89-11d3-9a0c-0305e82c3301", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("gueltige UUID = %d, erwartet 200", rec.Code)
	}

	// Und die Gegenprobe: Dieselbe Middleware von außen um einen Mux gelegt, der sie nicht
	// selbst trägt, lässt den ungültigen Wert durch, weil PathValue dort noch leer ist.
	blankerMux := http.NewServeMux()
	blankerMux.Handle("GET /api/dinge/{id}", ziel)
	aussen := uuidPfadMiddleware(blankerMux)

	rec = httptest.NewRecorder()
	aussen.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/dinge/kein-uuid", nil))
	if rec.Code == http.StatusBadRequest {
		t.Error("unerwartet: von aussen umschlossen greift die Pruefung doch — Befund neu bewerten")
	}
}

// Die Frist der Mitte für Anmelden und Entsperren liegt über der Frist der Türen, und die Lesefrist
// der Verbindung bleibt die Vorgabe: Eine verlängerte Lesefrist ließe eine langsam tröpfelnde
// Anmeldung die Verbindung fünf Minuten halten.
func TestAnmeldungsFrist_UeberDerFristDerTuerenOhneLangeLesefrist(t *testing.T) {
	if anmeldungsFrist <= auth.AnmeldeFrist {
		t.Errorf("anmeldungsFrist = %v, erwartet mehr als auth.AnmeldeFrist (%v)", anmeldungsFrist, auth.AnmeldeFrist)
	}
	for _, pfad := range anmeldePfade {
		if istLangLaufend(pfad) {
			t.Errorf("%s gilt als lang laufend und bekäme die lange Lesefrist", pfad)
		}
	}
}
