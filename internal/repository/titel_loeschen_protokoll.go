package repository

// Die Einträge, die das Löschen von Titeln und Exemplaren im Protokoll hinterlässt. Ein gelöschtes
// Exemplar fällt aus jeder Abfrage über buecher_exemplare; Abgangsbuch und Auskunft an der Theke
// finden es nur noch über sie.

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// titelVorDemLoeschen hält fest, was nach dem Löschen nicht mehr zu lesen ist: die Angaben
// des Titels und die Barcodes seiner Exemplare, für das Protokoll.
type titelVorDemLoeschen struct {
	id, titel, autor, isbn string
	exemplare              []titelExemplar
}

type titelExemplar struct {
	id, barcode, lmfBarcode string
	warImBestand            bool
}

// leseTitelFuersProtokoll liest Angaben und Exemplare der Titel, bevor sie fallen; daraus
// schreibt das Löschen die Einträge (protokolliereTitelLoeschung). Eine unbekannte
// Kennung fehlt in der Antwort. Die Theken-Auskunft findet gelöschte Exemplare nur über
// Protokollzeilen mit tabelle='buecher_exemplare' und details->>'barcode_id'
// (FindeThekenExemplare); ohne sie hieße ein später gescanntes Buch „nie gesehen" statt
// „gelöscht am …". Es sperrt die Titel bis zum Commit, vor ihren Exemplaren wie TitelAendern:
// Eine Vormerkung, die jetzt angelegt wird, wartet an ihrem Fremdschlüssel, und das Löschen
// zählt genau die Vormerkungen, die mit dem Titel fallen (loescheGanzeTitel).
func leseTitelFuersProtokoll(ctx context.Context, tx pgx.Tx, ids []string) ([]titelVorDemLoeschen, error) {
	rows, err := tx.Query(ctx,
		`SELECT id::text, coalesce(titel,''), coalesce(autor,''), coalesce(isbn,'')
		 FROM buecher_titel WHERE id = ANY($1::uuid[]) ORDER BY id FOR UPDATE`, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to snapshot titles for audit: %w", err)
	}
	var titel []titelVorDemLoeschen
	for rows.Next() {
		var v titelVorDemLoeschen
		if err := rows.Scan(&v.id, &v.titel, &v.autor, &v.isbn); err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan title snapshot: %w", zeileUnlesbar(err))
		}
		titel = append(titel, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read title snapshots: %w", err)
	}

	stelle := make(map[string]int, len(titel))
	for i, v := range titel {
		stelle[v.id] = i
	}
	rows, err = tx.Query(ctx,
		`SELECT e.titel_id::text, e.id::text, e.barcode_id, coalesce(e.lmf_barcode, ''), `+sqlWarImBestand+`
		 FROM buecher_exemplare e WHERE e.titel_id = ANY($1::uuid[]) ORDER BY e.barcode_id`, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to snapshot copies for audit: %w", err)
	}
	for rows.Next() {
		var titelID string
		var ex titelExemplar
		if err := rows.Scan(&titelID, &ex.id, &ex.barcode, &ex.lmfBarcode, &ex.warImBestand); err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan copy snapshot: %w", zeileUnlesbar(err))
		}
		if i, ok := stelle[titelID]; ok {
			titel[i].exemplare = append(titel[i].exemplare, ex)
		}
	}
	rows.Close()
	// Bricht die Iteration vorzeitig ab, fehlten Einträge still.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read copy snapshots: %w", err)
	}
	return titel, nil
}

// protokolliereTitelLoeschung schreibt den Eintrag zum Titel und je Exemplar den
// Barcode-Eintrag in der Form der Geschwister-Pfade (SondereExemplarAus, Verlust-Löschen), in der
// Transaktion des Löschens: entweder Löschung und Spur oder keins von beiden.
func protokolliereTitelLoeschung(ctx context.Context, tx pgx.Tx, vorher titelVorDemLoeschen, bearbeiterID string) error {
	if err := schreibeProtokollEintrag(ctx, tx, protokollEintrag{
		Tabelle: "buecher_titel", Aktion: "DELETE", DatensatzID: vorher.id,
		BearbeiterID: &bearbeiterID, Akteur: "USER",
		Details: map[string]any{"titel": vorher.titel, "autor": vorher.autor, "isbn": vorher.isbn},
	}); err != nil {
		return err
	}
	kontext := "Titel gelöscht, Exemplar mit entfernt"
	for _, ex := range vorher.exemplare {
		details := map[string]any{
			"barcode_id": ex.barcode, "titel": vorher.titel, "titel_id": vorher.id,
			"action": ProtokollAktionTitelGeloescht, ProtokollDetailWarImBestand: ex.warImBestand,
		}
		merkeLMFBarcode(details, ex.lmfBarcode)
		if err := schreibeProtokollEintrag(ctx, tx, protokollEintrag{
			Tabelle: "buecher_exemplare", Aktion: "DELETE", DatensatzID: ex.id,
			BearbeiterID: &bearbeiterID, Akteur: "USER", Kontext: &kontext,
			Details: details,
		}); err != nil {
			return err
		}
	}
	return nil
}

// Die Marken im Protokoll der Türen, die ein Exemplar körperlich entfernen. Konstanten und kein
// getippter Text an jeder Tür, weil das Abgangsbuch sie liest (abgangsbuch.go): Ein gelöschtes
// Exemplar fällt aus jeder Abfrage über buecher_exemplare, der Nachweis zählt es nur über diese
// Spur. Wer den Text an einer Tür ändert, ohne die Abfrage zu kennen, senkt die Zahl auf 0, und
// ein Nachweis, der schweigt, sieht aus wie ein vollständiger.
const (
	// ProtokollAktionTitelGeloescht: Das Exemplar ging mit seinem Titel.
	ProtokollAktionTitelGeloescht = "titel_geloescht"
	// ProtokollAktionVerlustEndgueltigGeloescht: Ein als Verlust gebuchtes Exemplar wurde in
	// der Inventur endgültig entfernt (internal/api/inventurlauf/inventur_verlust_aktionen.go).
	ProtokollAktionVerlustEndgueltigGeloescht = "verlust_endgueltig_geloescht"
	// ProtokollDetailWarImBestand steht an jeder dieser Spuren: ob das Exemplar ein Zugangsdatum
	// trug. Ein bestelltes, nie eingetroffenes Exemplar zählt das Abgangsbuch damit nicht.
	ProtokollDetailWarImBestand = "war_im_bestand"
	// ProtokollDetailLMFBarcode nennt das alte LMF-Etikett des Exemplars (lmf_barcode), wenn es
	// eins hatte; die Theken-Auskunft findet das gelöschte Exemplar auch darüber.
	ProtokollDetailLMFBarcode = "lmf_barcode"
)

// merkeLMFBarcode trägt das alte LMF-Etikett in die Spur eines gelöschten Exemplars ein, wenn es
// eins hatte (ProtokollDetailLMFBarcode).
func merkeLMFBarcode(details map[string]any, lmfBarcode string) {
	if lmfBarcode != "" {
		details[ProtokollDetailLMFBarcode] = lmfBarcode
	}
}
