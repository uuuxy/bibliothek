package api

import (
	"net/http"

	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

func (s *Server) registriereBestellRouten(mux *http.ServeMux, bestellDienst *service.BestellDienst) {
	// Bestellungen und Lieferanten
	// Anzeige-Regeln des Bestellwesens (z. B. ob mit Preisen gearbeitet wird).
	// view_orders statt manage_users: Wer bestellen darf, muss dafür keine Rechte der
	// Benutzerverwaltung bekommen (internal/api/bestellung/bestellkonfiguration.go).
	mux.Handle("GET /api/bestellungen/konfiguration", s.verlangeRecht("view_orders")(s.bestellung().BestellKonfiguration(
		repository.NewEinstellungsAbfragen(s.DB.Pool), repository.NewLieferantenAbfragen(s.DB.Pool))))
	mux.Handle("GET /api/bestellungen", s.verlangeRecht("view_orders")(s.bestellung().Bestellbedarf()))
	mux.Handle("GET /api/bestellungen/pdf", s.verlangeRecht("view_orders")(s.bestellung().BestellbedarfPDF()))
	mux.Handle("GET /api/bestellhistorie", s.verlangeRecht("view_orders")(s.bestellung().Bestellhistorie()))
	mux.Handle("GET /api/bestellhistorie/uebersicht", s.verlangeRecht("view_orders")(s.bestellung().BestellhistorieUebersicht()))
	mux.Handle("GET /api/bestellhistorie/bericht", s.verlangeRecht("view_orders")(s.bestellung().BestellberichtPDF()))
	// Nach den beiden festen Pfaden eingetragen, gilt aber unabhängig von der
	// Reihenfolge: Der ServeMux von Go 1.22 bevorzugt das genauere Muster, /uebersicht
	// und /bericht gewinnen also gegen {id}.
	mux.Handle("GET /api/bestellhistorie/{id}", s.verlangeRecht("view_orders")(
		s.bestellung().Bestelldetail(repository.NewBestelldetailAbfragen(s.DB.Pool))))
	mux.Handle("GET /api/lieferanten", s.verlangeRecht("view_orders")(s.bestellung().Lieferanten()))
	mux.Handle("POST /api/lieferanten", s.verlangeRecht("manage_suppliers")(s.bestellung().LieferantAnlegen()))
	mux.Handle("PUT /api/lieferanten/{id}", s.verlangeRecht("manage_suppliers")(s.bestellung().LieferantAendern()))
	mux.Handle("DELETE /api/lieferanten/{id}", s.verlangeRecht("manage_suppliers")(s.bestellung().LieferantLoeschen()))
	mux.Handle("POST /api/bestellungen", s.verlangeRecht("create_orders")(s.bestellung().BestellungAnlegen(bestellDienst)))
	// Der Warenkorb der Bücherei, einer für alle, die bestellen dürfen (bestellung/warenkorb.go).
	mux.Handle("GET /api/warenkorb", s.verlangeRecht("create_orders")(s.bestellung().Warenkorb()))
	mux.Handle("POST /api/warenkorb", s.verlangeRecht("create_orders")(s.bestellung().WarenkorbPositionAnlegen()))
	mux.Handle("PATCH /api/warenkorb/{id}", s.verlangeRecht("create_orders")(s.bestellung().WarenkorbPositionAendern()))
	mux.Handle("DELETE /api/warenkorb/{id}", s.verlangeRecht("create_orders")(s.bestellung().WarenkorbPositionLoeschen()))
	mux.Handle("GET /api/bestellungen/zulauf", s.verlangeRecht("view_orders")(s.bestellung().Zulauf()))
	mux.Handle("POST /api/bestellungen/suche", s.verlangeRecht("view_orders")(s.bestellung().BestellSuche()))
	// Einbuchen hat ein eigenes Recht, das aus create_orders hervorging: Wer das Bestellen abgibt,
	// kann das ausgepackte Paket weiter einbuchen.
	mux.Handle("POST /api/bestellungen/bulk-receive", s.verlangeRecht("receive_deliveries")(s.bestellung().WareneingangBuchen()))
	mux.Handle("PUT /api/bestellungen/{id}/bestaetigen", s.verlangeRecht("create_orders")(s.bestellung().BestellungBestaetigen()))
	mux.Handle("PUT /api/bestellungen/{id}/bestaetigungs-link", s.verlangeRecht("create_orders")(s.bestellung().BestaetigungsLinkErneuern()))
	// Erneuter Versand der Bestellmail nach einem gescheiterten Versuch.
	mux.Handle("POST /api/bestellungen/{id}/mail", s.verlangeRecht("create_orders")(s.bestellung().BestellmailErneutSenden()))
	// Derselbe Vermerk ohne Versand: Der Händler hat die Bestellung auf anderem Weg erhalten.
	mux.Handle("DELETE /api/bestellungen/{id}/mail", s.verlangeRecht("create_orders")(s.bestellung().BestellmailVermerkNehmen()))
	// Der Rückweg für den Topf: mit Grund als Pflicht, im Protokoll der Verwaltung.
	mux.Handle("PUT /api/bestellungen/{id}/mittel", s.verlangeRecht("create_orders")(s.bestellung().BestellungMittelKorrigieren()))
	// Den Preis einer Position nachtragen, wie ihn die Rechnung des Händlers nennt; ändert auch
	// den Einkaufspreis der Exemplare und die Summe der Bestellung.
	mux.Handle("PUT /api/bestellungen/{id}/positionen/{position_id}/einzelpreis", s.verlangeRecht("create_orders")(s.bestellung().PositionspreisAendern()))
}
