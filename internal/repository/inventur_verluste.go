package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// InventurVerlust ist eine Zeile des Fehlbestandsberichts.
type InventurVerlust struct {
	// ExemplarID ist leer, wenn das Exemplar endgültig gelöscht wurde (ON DELETE SET NULL); die
	// Textspalten bleiben lesbar. „Gefunden" und „endgültig löschen" sind dann nicht mehr
	// möglich.
	ExemplarID string `json:"exemplar_id,omitempty"`
	BarcodeID  string `json:"barcode_id"`
	Titel      string `json:"titel"`
	Autor      string `json:"autor"`
	Signatur   string `json:"signatur"`
	GebuchtAm  string `json:"gebucht_am"`
	// GefundenAm ist gesetzt, sobald das Exemplar zurück ist: über „Gefunden", an der Theke, beim
	// Nachbuchen oder in der Buchakte (trageFundEin).
	GefundenAm string `json:"gefunden_am,omitempty"`
}

// trageFundEin schließt die offenen Zeilen des Exemplars im Fehlbestandsbericht, in jedem Lauf,
// der es als Verlust führt. verbucheRueckkehr ruft es für jeden Weg zurück in den Bestand; sonst
// stünde ein Buch, das an der Theke zurückkam, im Bericht weiter als fehlend, und „Gefunden"
// fände keinen offenen Verlust mehr.
func trageFundEin(ctx context.Context, q Datenbank, exemplarID string) error {
	if _, err := q.Exec(ctx, `
		UPDATE inventur_verluste SET gefunden_am = CURRENT_TIMESTAMP
		WHERE exemplar_id = $1 AND gefunden_am IS NULL
	`, exemplarID); err != nil {
		return fmt.Errorf("fund im fehlbestandsbericht eintragen: %w", err)
	}
	return nil
}

// LadeVerluste liefert den Fehlbestand eines abgeschlossenen Laufs, sortiert nach Signatur und
// Titel: in der Reihenfolge, in der man mit der Liste durchs Regal geht.
func (a *InventurAbfragen) LadeVerluste(ctx context.Context, laufID string) ([]InventurVerlust, error) {
	rows, err := a.db.Query(ctx, `
		SELECT coalesce(exemplar_id::text, ''), barcode_id, titel, autor, signatur,
		       to_char(gebucht_am, 'YYYY-MM-DD"T"HH24:MI:SSOF'),
		       coalesce(to_char(gefunden_am, 'YYYY-MM-DD"T"HH24:MI:SSOF'), '')
		FROM inventur_verluste
		WHERE session_id = $1
		ORDER BY signatur COLLATE deutsch, titel COLLATE deutsch, `+sqlNachGedruckterNummer("barcode_id"), laufID)
	if err != nil {
		return nil, fmt.Errorf("fehlbestand laden fehlgeschlagen: %w", err)
	}
	defer rows.Close()

	// Nie nil: Eine leere Liste kommt bei der Oberfläche als [] an.
	liste := make([]InventurVerlust, 0)
	for rows.Next() {
		var v InventurVerlust
		if err := rows.Scan(&v.ExemplarID, &v.BarcodeID, &v.Titel, &v.Autor, &v.Signatur, &v.GebuchtAm, &v.GefundenAm); err != nil {
			return nil, fmt.Errorf("fehlbestand lesen fehlgeschlagen: %w", err)
		}
		liste = append(liste, v)
	}
	return liste, rows.Err()
}

// MarkiereVerlustAlsGefunden bringt ein als Verlust gebuchtes Exemplar zurück in den Umlauf und
// trägt den Fund im Fehlbestandsbericht ein. false ohne Fehler heißt: kein offener Verlust mit
// dieser ID (falsche ID oder schon endgültig gelöscht).
//
// Mit dem Fund endet auch die Forderung „nicht zurückgegeben", die das Buch abgerechnet hat
// (verbucheRueckkehr, dieselbe Regel wie an der Theke); sonst stünde das Buch wieder im Regal,
// und das Kind bliebe gesperrt. Der Befund sagt, was storniert wurde und ob ein Bescheid schon
// bei der Schulaufsicht liegt. Die Transaktion gehört dem Rufer, damit Umlauf, Bericht und
// Eintrag zusammen gelten.
func (a *InventurAbfragen) MarkiereVerlustAlsGefunden(ctx context.Context, exemplarID, bearbeiterID string) (bool, RueckkehrBefund, error) {
	// FOR UPDATE: HoleExemplarZurueck prüft den Stand nicht mehr. Ändert ein anderer Platz das
	// Exemplar zugleich (gesperrt in der Buchakte, ein zweiter Klick auf „Gefunden"), wartet die
	// Abfrage und prüft die Bedingung danach an der neuen Zeile.
	var barcode, titel string
	err := a.db.QueryRow(ctx,
		`SELECT e.barcode_id, t.titel FROM buecher_exemplare e
		 JOIN buecher_titel t ON t.id = e.titel_id
		 WHERE e.id = $1 AND e.ist_ausgesondert = true AND e.aussonderung_grund = 'VERLUST'
		 FOR UPDATE OF e`,
		exemplarID,
	).Scan(&barcode, &titel)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, RueckkehrBefund{}, nil
	}
	if err != nil {
		return false, RueckkehrBefund{}, fmt.Errorf("exemplar für Fund-Meldung lesen fehlgeschlagen: %w", err)
	}

	// Derselbe Weg wie an der Theke (HoleExemplarZurueck): Umlauf, Bericht, Forderung und der
	// nächste Wartende in der Transaktion der Tür.
	befund, err := HoleExemplarZurueck(ctx, a.db, exemplarID, bearbeiterID)
	if err != nil {
		return false, RueckkehrBefund{}, err
	}

	if err := schreibeProtokollEintrag(ctx, a.db, protokollEintrag{
		Tabelle: "buecher_exemplare", Aktion: "UPDATE", DatensatzID: exemplarID,
		BearbeiterID: &bearbeiterID, Akteur: "USER",
		Kontext: zeigerAuf("Als Verlust gebuchtes Exemplar beim Nachsuchen gefunden"),
		Details: map[string]any{"barcode_id": barcode, "titel": titel, "action": "verlust_gefunden"},
	}); err != nil {
		return false, RueckkehrBefund{}, err
	}
	return true, befund, nil
}

// sperreTitelDerExemplare sperrt die Titel, an denen das endgültige Löschen schreibt, bevor es die
// Exemplare sperrt: dieselbe Reihenfolge wie beim Löschen und beim Zusammenführen von Titeln, sonst
// warten beide aufeinander (40P01). Die Sperre ist die des UPDATE; eine Vormerkung wartet nicht auf sie.
func (a *InventurAbfragen) sperreTitelDerExemplare(ctx context.Context, exemplarIDs []string) error {
	if _, err := a.db.Exec(ctx, `
		SELECT FROM buecher_titel WHERE id IN (SELECT titel_id FROM buecher_exemplare WHERE id = ANY($1))
		ORDER BY id FOR NO KEY UPDATE`, exemplarIDs); err != nil {
		return fmt.Errorf("titel der verlust-exemplare sperren: %w", err)
	}
	return nil
}

// verlustExemplar ist ein als Verlust gebuchtes Exemplar, wie es vor dem endgültigen Löschen steht.
type verlustExemplar struct {
	id, barcode, lmfBarcode, titel string
	warImBestand                   bool
}

// sperreVerlustExemplare sperrt die als Verlust gebuchten unter den genannten Exemplaren und liefert sie.
// Kommt eines zugleich an der Theke zurück, wartet die Abfrage und prüft danach neu; ohne Sperre
// löschte LoescheVerlusteEndgueltig das gerade zurückgeholte Buch mit.
func (a *InventurAbfragen) sperreVerlustExemplare(ctx context.Context, exemplarIDs []string) ([]verlustExemplar, error) {
	rows, err := a.db.Query(ctx, `
		SELECT e.id, e.barcode_id, coalesce(e.lmf_barcode, ''), t.titel, `+sqlWarImBestand+`
		FROM buecher_exemplare e
		JOIN buecher_titel t ON t.id = e.titel_id
		WHERE e.id = ANY($1) AND e.ist_ausgesondert = true AND e.aussonderung_grund = 'VERLUST'
		FOR UPDATE OF e
	`, exemplarIDs)
	if err != nil {
		return nil, fmt.Errorf("zu löschende Verlust-Exemplare lesen fehlgeschlagen: %w", err)
	}
	verluste, err := pgx.CollectRows(rows, func(zeile pgx.CollectableRow) (verlustExemplar, error) {
		var v verlustExemplar
		err := zeile.Scan(&v.id, &v.barcode, &v.lmfBarcode, &v.titel, &v.warImBestand)
		return v, err
	})
	if err != nil {
		return nil, fmt.Errorf("zu löschende Verlust-Exemplare lesen fehlgeschlagen: %w", err)
	}
	return verluste, nil
}

// LoescheVerlusteEndgueltig entfernt als Verlust gebuchte Exemplare aus dem Katalog. Der
// Fehlbestandsbericht bleibt lesbar (ON DELETE SET NULL, die Textspalten sind eine Abschrift).
// Die Transaktion gehört dem Rufer.
//
// Nur für ausgesonderte Exemplare mit dem Grund VERLUST: Das ist nicht der allgemeine Weg, ein
// Exemplar aus dem Bestand zu nehmen (dafür SondereExemplarAus), sondern räumt auf, was der
// Bericht schon als verloren führt. Geliefert werden die IDs der gelöschten Exemplare; was
// schon weg war oder nicht VERLUST ist, bleibt aus.
func (a *InventurAbfragen) LoescheVerlusteEndgueltig(ctx context.Context, exemplarIDs []string, bearbeiterID string) ([]string, error) {
	if len(exemplarIDs) == 0 {
		return nil, nil
	}

	if err := a.sperreTitelDerExemplare(ctx, exemplarIDs); err != nil {
		return nil, err
	}
	treffer, err := a.sperreVerlustExemplare(ctx, exemplarIDs)
	if err != nil {
		return nil, err
	}
	if len(treffer) == 0 {
		return nil, nil
	}

	ids := make([]string, len(treffer))
	barcodeVon := make(map[string]string, len(treffer))
	for i, s := range treffer {
		ids[i] = s.id
		barcodeVon[s.id] = s.barcode
	}

	if err := a.pruefeVerlusteLoeschbar(ctx, ids, barcodeVon); err != nil {
		return nil, err
	}

	// Die abhängigen Zeilen zuerst: ausleihen.exemplar_id und schadensfaelle.exemplar_id stehen
	// auf ON DELETE RESTRICT. Reihenfolge wie beim Löschen eines Titels
	// (internal/repository/titel_loeschen.go): Schadensfälle, Ausleihen, dann das Exemplar. Was hier
	// fällt, ist erledigt; offene Vorgänge hat pruefeVerlusteLoeschbar abgewiesen. Der
	// Fehlbestandsbericht behält seine Abschrift, und der Barcode wird wieder frei:
	// buecher_exemplare.barcode_id ist ohne Teilindex eindeutig, eine stehengebliebene Zeile
	// hielte den Aufkleber für immer besetzt. ist_bezahlt in der Bedingung wie beim Löschen
	// eines Lesers: Stünde doch eine offene Forderung da, hielte der Fremdschlüssel das
	// Exemplar fest, statt dass sie still mitginge.
	if _, err := a.db.Exec(ctx,
		`DELETE FROM schadensfaelle WHERE exemplar_id = ANY($1) AND ist_bezahlt`, ids,
	); err != nil {
		return nil, fmt.Errorf("erledigte schadensfälle der verlust-exemplare löschen fehlgeschlagen: %w", err)
	}
	// Der Tag der letzten Ausleihe bleibt am Titel (sqlLetzteAusleihe), sonst hieße ein gefragter
	// Titel danach „nie ausgeliehen“ und stünde vorn bei den Ladenhütern.
	if _, err := a.db.Exec(ctx, `
		WITH weg AS (
			DELETE FROM ausleihen WHERE exemplar_id = ANY($1) AND rueckgabe_am IS NOT NULL
			RETURNING exemplar_id, ausgeliehen_am
		), juengste AS (
			SELECT e.titel_id, max(w.ausgeliehen_am) AS ausgeliehen_am
			FROM weg w JOIN buecher_exemplare e ON e.id = w.exemplar_id
			GROUP BY e.titel_id
		)
		UPDATE buecher_titel t
		SET letzte_ausleihe_geloeschter = greatest(t.letzte_ausleihe_geloeschter, j.ausgeliehen_am)
		FROM juengste j WHERE t.id = j.titel_id`, ids,
	); err != nil {
		return nil, fmt.Errorf("ausleihhistorie der verlust-exemplare löschen fehlgeschlagen: %w", err)
	}
	// Die Exemplare sind als Verlust ausgesondert; ihre Zeile in den Bestandsbüchern behält Tag
	// und Grund der Aussonderung.
	if _, err := loescheExemplareMitBuchzeile(ctx, a.db, exemplareNachKennung, ids, grundVerlust); err != nil {
		return nil, fmt.Errorf("verlust-exemplare endgültig löschen fehlgeschlagen: %w", err)
	}

	for _, s := range treffer {
		details := map[string]any{
			"barcode_id": s.barcode, "titel": s.titel,
			"action": ProtokollAktionVerlustEndgueltigGeloescht, ProtokollDetailWarImBestand: s.warImBestand,
		}
		merkeLMFBarcode(details, s.lmfBarcode)
		if err := schreibeProtokollEintrag(ctx, a.db, protokollEintrag{
			Tabelle: "buecher_exemplare", Aktion: "DELETE", DatensatzID: s.id,
			BearbeiterID: &bearbeiterID, Akteur: "USER",
			Kontext: zeigerAuf("Als Verlust gebuchtes Exemplar endgültig gelöscht"),
			Details: details,
		}); err != nil {
			return nil, err
		}
	}
	// Die IDs und nicht nur ihre Zahl: Die Oberfläche nimmt genau diese Zeilen aus ihrer Liste.
	// Waren von fünf gewählten zwei inzwischen als gefunden markiert, bleiben sie dort stehen.
	return ids, nil
}
