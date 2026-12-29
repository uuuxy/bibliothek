package api

import (
	"net/http"
)

func (s *Server) registriereOeffentlicheRouten(mux *http.ServeMux) {
	// ── Ohne Anmeldung ──
	mux.HandleFunc("GET /api/public/opac/suche", s.portal().OPACSuche())
	mux.HandleFunc("GET /api/public/opac/neu", s.portal().OPACNeu())
	mux.HandleFunc("GET /api/monitor/slides", s.portal().MonitorFolien())
	// Name und Anschrift der Schule: Katalog und Monitor tragen den Namen, die gedruckte Quittung
	// der Leserakte beides. Dazu, ob der Katalog das Schülerkonto anbietet.
	mux.HandleFunc("GET /api/public/schule", s.portal().Schule())

	// Der Bestätigungs-Link an den Lieferanten. Keine Anmeldung: Der Token aus dem Link ist der
	// Ausweis und öffnet nur diese eine Bestellung. Das Bestätigen ist die einzige Route, die ohne
	// Anmeldung etwas ändert; Zuschnitt und Obergrenze des Schadens stehen in
	// internal/api/bestellung/bestellbestaetigung_oeffentlich.go.
	mux.HandleFunc("GET /api/public/bestellung/{token}", s.bestellung().OeffentlicheBestellung())
	mux.HandleFunc("GET /api/public/bestellung/{token}/etiketten/{groesse}", s.bestellung().OeffentlicheEtiketten())
	mux.HandleFunc("POST /api/public/bestellung/{token}/bestaetigen", s.bestellung().OeffentlichBestaetigen())

	// ── Schülerkonto im Katalog ──
	// Die Anmeldung zählt ihre Fehlversuche in einer eigenen Bremse: Sonst sperrten Schüler, die
	// ihr Passwort vergessen haben, hinter derselben Adresse das Personal aus.
	mux.Handle("POST /api/public/schuelerkonto/anmelden", s.schuelerBremse.schuetze(s.portal().SchuelerAnmelden()))
	mux.Handle("GET /api/public/schuelerkonto", s.verlangeSchueler(s.portal().Schuelerkonto()))
	mux.Handle("POST /api/public/schuelerkonto/ausleihen/{ausleihe_id}/verlaengern", s.verlangeSchueler(s.portal().EigeneAusleiheVerlaengern()))
	mux.Handle("POST /api/public/schuelerkonto/vormerkungen", s.verlangeSchueler(s.portal().EigeneVormerkungAnlegen()))
	mux.Handle("DELETE /api/public/schuelerkonto/vormerkungen/{id}", s.verlangeSchueler(s.portal().EigeneVormerkungLoeschen()))
}
