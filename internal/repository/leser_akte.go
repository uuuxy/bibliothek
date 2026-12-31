package repository

import (
	"context"
	"time"

	"bibliothek/internal/pkg/betrag"
)

// LaufendeAusleihe ist eine Zeile der Ausleihliste in der Akte: das Exemplar, das der Leser
// gerade hat, mit Titel und Frist. ID ist die Kennung des Exemplars.
type LaufendeAusleihe struct {
	ID         string `json:"id"`
	AusleiheID string `json:"ausleihe_id"`
	BarcodeID  string `json:"barcode_id"`
	Titel      string `json:"titel"`
	Autor      string `json:"autor"`
	// ISBN wird nicht angezeigt, sondern gebraucht: Ohne sie kann die Ausleihliste kein
	// Cover nachladen, wenn keins am Titel gespeichert ist (CoverVorschau fragt darüber den
	// Cover-Proxy) — und das ist bei importierten Beständen der Normalfall.
	ISBN     string `json:"isbn,omitempty"`
	CoverURL string `json:"cover_url,omitempty"`
	// IstLernmittel steuert die Marke „Lernmittel" an der Zeile; der Wert kommt aus der Spalte
	// ist_lernmittel des Titels.
	IstLernmittel  bool      `json:"ist_lernmittel"`
	AusgeliehenAm  time.Time `json:"ausgeliehen_am"`
	RueckgabeFrist time.Time `json:"rueckgabe_frist"`
	// IstDauerleihe ist die Ausleihe an jemanden, der kein Schüler ist
	// (`ausleihen.ist_handapparat`, gesetzt in legeAusleiheAn und im Geräte-Pfad).
	//
	// Sie steht hier, weil die Oberfläche sonst eine Frist anzeigt und überschreitet, die es
	// nicht gibt: Kollegen haben keine Frist und werden nie gesperrt. Die Sperr-Automatik zählt
	// nur Ausleihen mit ist_handapparat = false; ohne das Feld rechnete die Akte ihr eigenes
	// „überfällig" aus dem Datum und färbte die Zeile nach einem Jahr rot.
	IstDauerleihe bool `json:"ist_dauerleihe"`
	// IstGeraet heißt: Die Zeile ist ein Gerät; Titel trägt den Modellnamen. Verlust oder Schaden
	// meldet die Geräteverwaltung, nicht die Akte.
	IstGeraet bool `json:"ist_geraet"`
	// GesuchtSeit steht, wenn das Buch als gesucht gemeldet ist (ausleihe_gesucht.go); die Akte
	// zeigt dann „Gesucht“ an der Zeile.
	GesuchtSeit *time.Time `json:"gesucht_seit,omitempty"`
	// Verlaengerungen und AndererWartet entscheiden mit, ob ein Schüler selbst verlängern kann
	// (service.LadeEigeneAusleihen): wie oft die Ausleihe schon verlängert wurde, und ob ein anderer
	// Schüler auf den Titel wartet, der ihn abholen darf und für den keins im Regal steht. Die Akte
	// zeigt beides nicht.
	Verlaengerungen int  `json:"-"`
	AndererWartet   bool `json:"-"`
}

// HatFoto sagt, ob zu dem Leser ein verschlüsseltes Foto gespeichert ist.
func (a *LeserAbfragen) HatFoto(ctx context.Context, leserID string) (bool, error) {
	var hatFoto bool
	err := a.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schueler_fotos WHERE schueler_id = $1)", leserID).Scan(&hatFoto)
	return hatFoto, err
}

// ZaehleOffeneSchaeden zählt die unbezahlten Forderungen eines Lesers aus jedem Topf und nennt ihre
// Summe. Ein Storno setzt ist_bezahlt mit, die eine Bedingung deckt beides. Die Akte und der
// Hinweis an der Theke (service.pruefeHinweise) fragen beide hier, damit sie dieselbe Zahl nennen.
// ohneBescheid zählt davon, was eine Ersatzforderung druckt (LadeOffeneForderungenOhneBescheid).
func ZaehleOffeneSchaeden(ctx context.Context, q Datenbank, leserID string) (anzahl, ohneBescheid int, summe betrag.Cent, err error) {
	err = q.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE bescheid_id IS NULL), COALESCE(SUM(betrag), 0)
		  FROM schadensfaelle WHERE schueler_id = $1 AND ist_bezahlt = false`,
		leserID).Scan(&anzahl, &ohneBescheid, &summe)
	return anzahl, ohneBescheid, summe, err
}

// ZaehleOffeneSchaeden zählt die unbezahlten Forderungen des Lesers, davon die auf keinem Bescheid,
// und nennt ihre Summe.
func (a *LeserAbfragen) ZaehleOffeneSchaeden(ctx context.Context, leserID string) (anzahl, ohneBescheid int, summe betrag.Cent, err error) {
	return ZaehleOffeneSchaeden(ctx, a.db, leserID)
}

// LadeLaufendeAusleihen liest die offenen Ausleihen des Lesers, wie die Funktion gleichen Namens.
func (a *LeserAbfragen) LadeLaufendeAusleihen(ctx context.Context, leserID string) ([]LaufendeAusleihe, error) {
	return LadeLaufendeAusleihen(ctx, a.db, leserID)
}

// LadeLaufendeAusleihen liest die offenen Ausleihen des Lesers mit Exemplar und Titel oder mit
// dem Gerät, die jüngste zuerst, am selben Tag nach Titel.
func LadeLaufendeAusleihen(ctx context.Context, q Datenbank, leserID string) ([]LaufendeAusleihe, error) {
	query := `
		SELECT
			COALESCE(e.id, g.id),
			a.id AS ausleihe_id,
			COALESCE(e.barcode_id, g.barcode_id, ''),
			COALESCE(t.titel, g.modellname, ''),
			coalesce(t.autor, ''),
			coalesce(t.isbn, ''),
			coalesce(t.cover_url, ''),
			coalesce(t.ist_lernmittel, false),
			a.ausgeliehen_am,
			a.rueckgabe_frist,
			a.ist_handapparat,
			a.geraet_id IS NOT NULL,
			a.gesucht_seit,
			a.verlaengerungen,
			EXISTS (SELECT 1 FROM vormerkungen v JOIN schueler s ON s.id = v.schueler_id
				WHERE v.titel_id = e.titel_id AND v.status = 'wartend' AND v.schueler_id <> a.schueler_id
				  AND ` + sqlWartenderDarfAbholen + `
				  AND v.id NOT IN (SELECT vm.vormerkung_id FROM (` + sqlVorgemerktImRegal + `) vm))
		FROM ausleihen a
		LEFT JOIN buecher_exemplare e ON a.exemplar_id = e.id
		LEFT JOIN buecher_titel t ON e.titel_id = t.id
		LEFT JOIN geraete g ON a.geraet_id = g.id
		WHERE a.schueler_id = $1 AND a.rueckgabe_am IS NULL
		ORDER BY a.ausgeliehen_am DESC, COALESCE(t.titel, g.modellname, '') COLLATE deutsch, ` + sqlNachGedruckterNummer("COALESCE(e.barcode_id, g.barcode_id)")
	rows, err := q.Query(ctx, query, leserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ausleihen []LaufendeAusleihe
	for rows.Next() {
		var b LaufendeAusleihe
		if err := rows.Scan(
			&b.ID,
			&b.AusleiheID,
			&b.BarcodeID,
			&b.Titel,
			&b.Autor,
			&b.ISBN,
			&b.CoverURL,
			&b.IstLernmittel,
			&b.AusgeliehenAm,
			&b.RueckgabeFrist,
			&b.IstDauerleihe,
			&b.IstGeraet,
			&b.GesuchtSeit,
			&b.Verlaengerungen,
			&b.AndererWartet,
		); err != nil {
			return nil, err
		}
		ausleihen = append(ausleihen, b)
	}
	return ausleihen, rows.Err()
}
