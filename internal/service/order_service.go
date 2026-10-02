package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"bibliothek/db"
	"bibliothek/inventur"
	"bibliothek/pkg/isbnutil"
	"bibliothek/pkg/schulzeit"
	"bibliothek/repository"
)

// ShipmentGroup helps structure the incoming shipments response.
type ShipmentGroup struct {
	ID           string         `json:"id"`
	SupplierName string         `json:"supplierName"`
	Date         string         `json:"date"`
	Timestamp    time.Time      `json:"-"`
	Items        []*GroupedItem `json:"items"`
}

// GroupedItem represents an item within a ShipmentGroup.
type GroupedItem struct {
	TitelID     string   `json:"titel_id"`
	Titel       string   `json:"titel"`
	ISBN        string   `json:"isbn"`
	CoverURL    string   `json:"cover_url"`
	Menge       int      `json:"menge"`
	ExemplarIDs []string `json:"exemplar_ids"`
}

// GetIncomingShipments liefert die bestellten, noch nicht eingetroffenen Exemplare —
// gruppiert nach BESTELLUNG.
//
// Bis zum 21.09.2026 war der Schlüssel „Datum + aus zustand_notiz abgeleiteter
// Lieferant" (OFFEN.md 5.7): Zwei Töpfe am selben Tag beim selben Händler ergaben eine
// Gruppe, eine Bestellung ohne Vorab-Barcode stand als „Unbekannter Lieferant" (ihre Notiz
// heißt seit Migration 071 „Bestellt (ohne Vorab-Barcode) - …", was der Ableiter nicht
// kannte), und das Datum war der Kalendertag des Servers, nicht der Schule. Seit Migration
// 063 trägt jedes bestellte Exemplar seine bestellung_id, und die Bestellung kennt
// Lieferant und Datum — das ist der Schlüssel. Ohne bestellung_id (Altbestand vor 063)
// bleibt der alte Weg über die Notiz.
func GetIncomingShipments(ctx context.Context, pool db.PgxPoolIface) ([]*ShipmentGroup, error) {
	query := `
		SELECT e.id, e.titel_id, e.erstellt_am, COALESCE(e.zustand_notiz, ''), t.titel, COALESCE(t.isbn, ''),
		       COALESCE(NULLIF(t.cover_url, ''), CASE WHEN t.isbn IS NOT NULL AND t.isbn != '' THEN 'https://portal.dnb.de/opac/mvb/cover?isbn=' || replace(t.isbn, '-', '') ELSE '' END),
		       e.bestellung_id::text, b.lieferant_name, b.bestelldatum
		FROM buecher_exemplare e
		JOIN buecher_titel t ON e.titel_id = t.id
		LEFT JOIN bestellungen_verlauf b ON b.id = e.bestellung_id
		WHERE e.ist_ausleihbar = false
		  AND e.bestellstatus IS NOT NULL
		  AND e.ist_ausgesondert = false
		ORDER BY e.erstellt_am DESC
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groupsMap := make(map[string]*ShipmentGroup)

	for rows.Next() {
		var exemplarID, titelID, zustandNotiz, titel, isbn, coverURL string
		var erstelltAm time.Time
		// Die drei Bestellspalten sind NULL bei Altbestand ohne bestellung_id — als Zeiger,
		// sonst bricht der Scan die Iteration ab und die ganze Liste wäre ein 500. Aus
		// demselben Grund COALESCE auf zustand_notiz: Die Spalte ist nullbar, und ein
		// einziges Exemplar ohne Notiz legte bis zum 22.09.2026 den ganzen Wareneingang
		// lahm; es landet jetzt unter „Unbekannter Lieferant" (resolveSupplierName).
		var bestellungID, lieferantName *string
		var bestelldatum *time.Time
		if err := rows.Scan(&exemplarID, &titelID, &erstelltAm, &zustandNotiz, &titel, &isbn, &coverURL,
			&bestellungID, &lieferantName, &bestelldatum); err != nil {
			return nil, err
		}

		// Kalendertag der Schule: Ein Abend-Auftrag um 23:30 gehört zu seinem Tag, nicht
		// zum nächsten in UTC.
		zeitpunkt := erstelltAm
		groupKey := ""
		groupID := ""
		supplierName := ""
		switch {
		case bestellungID != nil && lieferantName != nil && bestelldatum != nil:
			zeitpunkt = *bestelldatum
			groupKey = "bestellung|" + *bestellungID
			groupID = *bestellungID
			supplierName = *lieferantName
		default:
			supplierName = resolveSupplierName(zustandNotiz)
			groupKey = zeitpunkt.In(schulzeit.Zone()).Format("02.01.2006") + "|" + supplierName
			groupID = groupKey
		}
		dateStr := zeitpunkt.In(schulzeit.Zone()).Format("02.01.2006")

		group, exists := groupsMap[groupKey]
		if !exists {
			group = &ShipmentGroup{
				ID:           groupID,
				SupplierName: supplierName,
				Date:         dateStr,
				Timestamp:    zeitpunkt,
				Items:        []*GroupedItem{},
			}
			groupsMap[groupKey] = group
		}

		addExemplarToGroup(group, exemplarZurGruppe{
			TitelID:    titelID,
			Titel:      titel,
			ISBN:       isbn,
			CoverURL:   coverURL,
			ExemplarID: exemplarID,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	groups := make([]*ShipmentGroup, 0)
	for _, g := range groupsMap {
		groups = append(groups, g)
	}

	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Timestamp.After(groups[j].Timestamp)
	})

	return groups, nil
}

// resolveSupplierName leitet den Lieferantennamen aus der Zustandsnotiz eines Exemplars ab —
// nur noch für Altbestand ohne bestellung_id (vor Migration 063); seither kommt der Name
// aus der Bestellung.
func resolveSupplierName(zustandNotiz string) string {
	switch {
	case strings.HasPrefix(zustandNotiz, "Im Zulauf - "):
		return strings.TrimPrefix(zustandNotiz, "Im Zulauf - ")
	case strings.HasPrefix(zustandNotiz, "Bestellt (Lieferanten-Vorab-Barcode)"):
		return "Vorab-Barcode Bestellung"
	case zustandNotiz == "bestellt":
		return "Automatische Nachbestellung"
	default:
		return "Unbekannter Lieferant"
	}
}

// exemplarZurGruppe sind die Angaben eines Exemplars fuer addExemplarToGroup. Als
// Struktur, weil FUENF benachbarte string-Parameter jeden Vertauscher stumm machen:
// titel und isbn nebeneinander verwechselt haette der Compiler nie gemeldet, und in der
// Zulaufliste stuende die ISBN als Titel. Unexportiert wie die Funktion selbst.
type exemplarZurGruppe struct {
	TitelID    string
	Titel      string
	ISBN       string
	CoverURL   string
	ExemplarID string
}

// addExemplarToGroup ordnet ein Exemplar dem passenden GroupedItem (nach Titel) zu oder
// legt einen neuen Item-Eintrag in der Gruppe an.
func addExemplarToGroup(group *ShipmentGroup, e exemplarZurGruppe) {
	for _, item := range group.Items {
		if item.Titel == e.Titel {
			item.Menge++
			item.ExemplarIDs = append(item.ExemplarIDs, e.ExemplarID)
			return
		}
	}
	group.Items = append(group.Items, &GroupedItem{
		TitelID:     e.TitelID,
		Titel:       e.Titel,
		ISBN:        e.ISBN,
		CoverURL:    e.CoverURL,
		Menge:       1,
		ExemplarIDs: []string{e.ExemplarID},
	})
}

// OrderSearchItem ist ein Suchtreffer der Bestellsuche auf Dienstebene. Welche Felder
// gefüllt sind, hängt von der Herkunft ab — die Feldkommentare unten sagen, welche nur
// bei source="local" existieren.
type OrderSearchItem struct {
	ID       string `json:"id,omitempty"`
	Titel    string `json:"titel"`
	Autor    string `json:"autor"`
	ISBN     string `json:"isbn"`
	Verlag   string `json:"verlag,omitempty"`
	CoverURL string `json:"cover_url,omitempty"`
	// Signatur ist nur bei source="local" gesetzt — die Regalsignatur eines bereits
	// katalogisierten Titels. DNB-Treffer haben noch keinen lokalen Titel und damit
	// keine Signatur; die entsteht erst als Vorschlag beim Anlegen über /aus-isbn.
	Signatur     string `json:"signatur,omitempty"`
	Source       string `json:"source"`
	CurrentStock int    `json:"current_stock,omitempty"`
	IsDuplicate  bool   `json:"is_duplicate,omitempty"`
	// PreisVorschlag ist der DNB-Ladenpreis (MARC21 020 $c), 0 = keiner ermittelbar.
	// Ausdruecklich ein VORSCHLAG: Er gilt zum Erscheinungszeitpunkt und ist nicht der
	// Schulpreis. Die Oberflaeche fuellt damit das Preisfeld vor, uebernimmt ihn aber
	// nie ungefragt als erfasste Ausgabe.
	PreisVorschlag float64 `json:"preis_vorschlag,omitempty"`
	// IstLernmittel: nur bei source="local" aussagekräftig — der Vorschlag für den
	// Topf der Bestellung (Lernmittel → Land, sonst Schulträger; Warenkorb, mittel.js).
	// Ein DNB-Treffer ist noch kein Titel und trägt deshalb false; das Staging-Fenster
	// fragt beim Anlegen nach.
	IstLernmittel bool `json:"ist_lernmittel"`
}

// SearchOrders searches local DB and DNB for book orders.
func SearchOrders(ctx context.Context, pool db.PgxPoolIface, metaClient *inventur.MetadatenClient, query string) ([]OrderSearchItem, error) {
	results := searchLocalOrders(ctx, pool, query)
	results = append(results, searchDNBOrders(ctx, pool, metaClient, query)...)
	return results, nil
}

// searchLocalOrders durchsucht den lokalen Bestand (Volltext + ILIKE-Fallbacks).
// Bei einem Query- oder Iterationsfehler wird eine leere/nil-Liste geliefert
// (best-effort; die DNB-Treffer werden ohnehin separat angehängt).
func searchLocalOrders(ctx context.Context, pool db.PgxPoolIface, query string) []OrderSearchItem {
	var results []OrderSearchItem
	localQuery := `
		WITH matched_titels AS (
			SELECT t.id, t.titel, t.autor, t.isbn, t.verlag, t.cover_url, t.signatur, t.ist_lernmittel, t.search_vector
			FROM buecher_titel t
			WHERE
				t.search_vector @@ plainto_tsquery('german', $1)
				OR t.titel ILIKE '%' || $1 || '%'
				OR t.autor ILIKE '%' || $1 || '%'
				OR regexp_replace(coalesce(t.isbn, ''), '[- ]', '', 'g') ILIKE '%' || regexp_replace($1, '[- ]', '', 'g') || '%'
				OR replace(t.isbn, '-', '') = replace($1, '-', '')
			ORDER BY ts_rank(t.search_vector, plainto_tsquery('german', $1)) DESC, t.titel ASC
			LIMIT 50
		)
		SELECT mt.id, mt.titel, coalesce(mt.autor, ''), coalesce(mt.isbn, ''), coalesce(mt.verlag, ''),
		       COALESCE(NULLIF(mt.cover_url, ''), CASE WHEN mt.isbn IS NOT NULL AND mt.isbn != '' THEN 'https://portal.dnb.de/opac/mvb/cover?isbn=' || replace(mt.isbn, '-', '') ELSE '' END),
		       coalesce(mt.signatur, ''), mt.ist_lernmittel,
		       COALESCE(e.current_stock, 0)
		FROM matched_titels mt
		LEFT JOIN LATERAL (
			SELECT COUNT(id)::int AS current_stock
			FROM buecher_exemplare
			WHERE titel_id = mt.id AND ist_ausgesondert = false
		) e ON true
		ORDER BY ts_rank(mt.search_vector, plainto_tsquery('german', $1)) DESC, mt.titel ASC
	`
	rows, err := pool.Query(ctx, localQuery, query)
	if err != nil {
		return results
	}
	defer rows.Close()
	for rows.Next() {
		var item OrderSearchItem
		item.Source = "local"
		if errScan := rows.Scan(&item.ID, &item.Titel, &item.Autor, &item.ISBN, &item.Verlag, &item.CoverURL, &item.Signatur, &item.IstLernmittel, &item.CurrentStock); errScan == nil {
			results = append(results, item)
		}
	}
	// Bei Abbruch mitten in der Iteration lokale Teiltreffer verwerfen; die
	// DNB-Ergebnisse werden anschließend ohnehin separat angehängt.
	if err := rows.Err(); err != nil {
		return nil
	}
	return results
}

// searchDNBOrders fragt die DNB nach Titeln und markiert bereits lokal vorhandene ISBNs.
// Bei einem DNB-Fehler wird nil geliefert (best-effort).
func searchDNBOrders(ctx context.Context, pool db.PgxPoolIface, metaClient *inventur.MetadatenClient, query string) []OrderSearchItem {
	dnbResults, errDNB := metaClient.SucheTextDNB(ctx, query)
	if errDNB != nil {
		return nil
	}

	var isbns []string
	for _, dr := range dnbResults {
		isbns = append(isbns, isbnInBeidenLaengen(dr.ISBN)...)
	}

	existingISBNs := sammleExistierendeISBNs(ctx, pool, isbns)

	var results []OrderSearchItem
	for _, dr := range dnbResults {
		results = append(results, baueDNBSuchItem(dr, existingISBNs))
	}
	return results
}

// isbnInBeidenLaengen nennt eine ISBN so, wie sie im Katalog stehen kann: in ihrer eigenen
// Länge und in der anderen (isbnutil.AndereForm). Die Normalform des Katalogs trennt ISBN-10
// und ISBN-13, und die DNB nennt die dreizehnstellige zu einem Buch, das aus Altsoftware mit der
// zehnstelligen im Katalog steht — der Treffer hieße sonst „Neu".
func isbnInBeidenLaengen(isbn string) []string {
	if isbn == "" {
		return nil
	}
	sauber := isbnutil.CleanISBN(isbn)
	if andere := isbnutil.AndereForm(sauber); andere != "" {
		return []string{sauber, andere}
	}
	return []string{sauber}
}

// sammleExistierendeISBNs prüft per Bulk-Query, welche der (normalisierten) ISBNs bereits im
// Katalog liegen, und liefert sie als Set. Fehler werden nur geloggt und als leeres/teilweises
// Set behandelt — die DNB-Suche soll dadurch nicht scheitern (identisch zum bisherigen Verhalten).
func sammleExistierendeISBNs(ctx context.Context, pool db.PgxPoolIface, isbns []string) map[string]struct{} {
	existing := make(map[string]struct{})
	if len(isbns) == 0 {
		return existing
	}
	rows, err := pool.Query(ctx, "SELECT replace(isbn, '-', '') FROM buecher_titel WHERE replace(isbn, '-', '') = ANY($1)", isbns)
	if err != nil {
		log.Printf("order-service: Bulk ISBN-Existenzprüfung fehlgeschlagen: %v", err)
		return existing
	}
	defer rows.Close()
	for rows.Next() {
		var isbn string
		if err := rows.Scan(&isbn); err == nil {
			existing[isbn] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("order-service: Fehler beim Lesen der Bulk ISBN-Existenzprüfung: %v", err)
	}
	return existing
}

// baueDNBSuchItem mappt ein DNB-Ergebnis auf ein OrderSearchItem: Cover-Fallback auf die
// DNB-Cover-URL und Duplikat-Markierung anhand des bereits vorhandenen ISBN-Sets.
func baueDNBSuchItem(dr inventur.MetadatenErgebnis, existingISBNs map[string]struct{}) OrderSearchItem {
	coverURL := dr.CoverURL
	if coverURL == "" && dr.ISBN != "" {
		coverURL = fmt.Sprintf("https://portal.dnb.de/opac/mvb/cover?isbn=%s", dr.ISBN)
	}

	// „Vorhanden" auch, wenn der Katalog die ISBN in der anderen Länge trägt. Ob es dasselbe
	// Buch ist, fragt danach die Bestelltür (aus-isbn).
	existsLocally := false
	for _, form := range isbnInBeidenLaengen(dr.ISBN) {
		if _, found := existingISBNs[form]; found {
			existsLocally = true
		}
	}

	return OrderSearchItem{
		Titel:          dr.Titel,
		Autor:          dr.Autor,
		ISBN:           dr.ISBN,
		Verlag:         dr.Verlag,
		CoverURL:       coverURL,
		Source:         "dnb",
		IsDuplicate:    existsLocally,
		PreisVorschlag: dr.Preis,
	}
}

// ReceivedItem describes a received exemplar, including whether its
// barcode label still needs printing (drives the print suggestion in the UI).
type ReceivedItem struct {
	BarcodeID       string `json:"barcode_id"`
	Titel           string `json:"titel"`
	Autor           string `json:"autor"`
	EtikettGedruckt bool   `json:"etikett_gedruckt"`
}

// BulkReceiveParams encapsulates the parameters needed to bulk receive orders.
type BulkReceiveParams struct {
	ExemplarIDs []string
	AdminID     string
	IPAddr      string
}

// BulkReceiveOrder marks all pre-allocated items as received.
func BulkReceiveOrder(ctx context.Context, pool db.PgxPoolIface, auditRepo repository.AuditRepository, params BulkReceiveParams) ([]ReceivedItem, error) {
	query := `
		UPDATE buecher_exemplare e
		SET ist_ausleihbar = true, zustand_notiz = '', bestellstatus = NULL
		FROM buecher_titel t
		WHERE e.titel_id = t.id
		  AND e.ist_ausleihbar = false
		  -- Nur echte Zulauf-Exemplare: Ein ausgesondertes (Händler liefert nicht) darf
		  -- „alle einbuchen" nicht wiederbeleben und seine Notiz nicht verlieren.
		  AND e.bestellstatus IS NOT NULL
		  AND e.ist_ausgesondert = false
		  AND e.id = ANY($1)
		RETURNING e.barcode_id, t.titel, coalesce(t.autor, '') AS autor, e.etikett_gedruckt
	`

	rows, err := pool.Query(ctx, query, params.ExemplarIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ReceivedItem, 0)
	for rows.Next() {
		var item ReceivedItem
		if err := rows.Scan(&item.BarcodeID, &item.Titel, &item.Autor, &item.EtikettGedruckt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, errors.New("keine zu aktualisierenden Exemplare gefunden (bereits freigegeben?)")
	}

	logAuditErr("wareneingang-bulk", auditRepo.LogAdminAktion(ctx, params.AdminID, "BULK_RECEIVE_ITEMS", params.IPAddr, map[string]any{
		"received_count": len(items),
		"message":        "Wareneingang gebucht (Massen-Freigabe)",
	}))

	return items, nil
}
