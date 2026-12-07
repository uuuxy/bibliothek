package api

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
)

// liefereOberflaeche liefert die Dateien der gebauten Oberfläche aus oberflaeche und fällt für
// unbekannte Pfade auf die App-Shell (index.html) zurück. os.OpenRoot bindet jeden Dateizugriff
// im Betriebssystem an dist/ (gegen Path-Traversal, gosec G304).
func liefereOberflaeche(oberflaeche *os.Root) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Ein unbekannter /api/-Pfad ist ein Fehler, keine Seite: Bekäme er die App-Shell,
		// antwortete ein vertippter, umbenannter oder mit der falschen Methode gerufener
		// Endpunkt mit "200 text/html", und der Aufrufer scheiterte erst beim Lesen des JSON,
		// mit einer Meldung, die nichts mit der Ursache zu tun hat. Das gilt für jede Methode:
		// Ein POST an einen umbenannten Endpunkt ist kein Fehler der Methode.
		//
		// Die App-Shell bleibt für alles andere richtig: /schuelerdatei, /bestellungen und jede
		// andere Route der Oberfläche gibt es nur im Browser.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, fmt.Sprintf("Unbekannter Endpunkt: %s %s", r.Method, maskiereToken(r.URL.Path)), nil)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusMethodNotAllowed, "Diese Methode ist hier nicht erlaubt", nil)
			return
		}
		if oberflaeche == nil {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusServiceUnavailable, "Die Oberfläche ist auf dem Server nicht vorhanden", nil)
			return
		}
		if liefereVorhandeneDatei(w, r, oberflaeche, strings.TrimPrefix(r.URL.Path, "/")) {
			return
		}

		// Alle übrigen Pfade bekommen die App-Shell.
		liefereOhneDatum(w, r, oberflaeche, "index.html")
	}
}

// liefereVorhandeneDatei liefert die Datei der Oberfläche unter relativ; false, wenn es keine
// gibt. Unter assets/ trägt jeder Name einen Prüfwert: Ein anderer Bau nennt andere Dateien. Der
// Browser behält sie deshalb ein Jahr, und der Vergleich nach Datum ist dort harmlos.
func liefereVorhandeneDatei(w http.ResponseWriter, r *http.Request, oberflaeche *os.Root, relativ string) bool {
	if relativ == "" {
		return false
	}
	if angabe, err := oberflaeche.Stat(relativ); err != nil || angabe.IsDir() {
		return false
	}
	if strings.HasPrefix(relativ, "assets/") {
		w.Header().Set(tuer.HeaderCacheControl, tuer.CacheControlUnveraenderlich)
		http.ServeFileFS(w, r, oberflaeche.FS(), relativ)
		return true
	}
	liefereOhneDatum(w, r, oberflaeche, relativ)
	return true
}

// liefereOhneDatum liefert eine Datei ohne Prüfwert im Namen (index.html, sw.js, das Manifest)
// bei jedem Aufruf neu, ohne Vergleich nach Datum: Nach einem Rückbau ist sie älter als die im
// Browser, und If-Modified-Since bekäme 304. Mit Service Worker erkennt der Browser einen
// anderen Bau nur an sw.js; die App-Shell nimmt er dann aus dessen Speicher.
func liefereOhneDatum(w http.ResponseWriter, r *http.Request, oberflaeche *os.Root, name string) {
	inhalt, err := fs.ReadFile(oberflaeche.FS(), name)
	if errors.Is(err, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set(tuer.HeaderCacheControl, "no-cache")
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(inhalt))
}
