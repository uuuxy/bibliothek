package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/db"
)

// SetzeExemplarBarcode ändert die Barcode-Zuordnung eines Exemplars.
func (a *KatalogAbfragen) SetzeExemplarBarcode(ctx context.Context, id string, barcode string) error {
	query := `
		UPDATE buecher_exemplare
		SET barcode_id = $1, aktualisiert_am = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	tag, err := a.db.Exec(ctx, query, barcode, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrExemplarNichtGefunden
	}
	return nil
}

// ExemplarStatusStand ist der Status eines Exemplars, wie ihn der Dialog der Buchakte zeigt:
// ausleihbar, gesperrt (beides falsch) oder ausgesondert.
type ExemplarStatusStand struct {
	IstAusleihbar   bool
	IstAusgesondert bool
}

// AendereExemplarStatus ändert den Verleihstatus und den Zustand eines Exemplars.
//
// aussonderung_grund wird mitgeführt (chk_aussonderung_grund): Ausgesondert verlangt genau
// einen Grund, im Umlauf verlangt NULL. Der einzige Rufer ist der Status-Editor, und dort
// sondert genau ein Zustand aus, „Verloren". Deshalb ist VERLUST die Vorgabe: „Verloren" in der
// Oberfläche zählt in der Verlustquote (statistik.go: VERLUST/BESCHAEDIGUNG) und verschwindet
// nicht als AUSSORTIERT. Ein schon gesetzter, genauerer Grund, etwa BESCHAEDIGUNG aus der
// Schadensmeldung, bleibt über COALESCE erhalten, wenn nur die Notiz bearbeitet wird. Beim
// Reaktivieren wird der Grund gelöscht, sonst lehnt der CHECK ab.
//
// Ein verliehenes Exemplar lässt sich nicht aussondern, wie beim Ausbuchen
// (KatalogAbfragen.SondereExemplarAus): Es verschwände aus Katalog, Kiosk und Inventur,
// während der Schüler in der Mahnstrecke bliebe. Eine unbekannte Kennung ist ein Fehler, kein
// stiller Erfolg.
//
// Der Beschädigungsgrad reist mit, weil er im selben Dialog steht, aber nur, wenn er
// mitgeschickt wird: COALESCE($5, alter Wert). Ohne das wäre jeder Statuswechsel eine stille 0,
// und der Ersatzbetrag stiege wieder auf den vollen Zeitwert.
//
// Wird ein Exemplar dabei ausgesondert, steht es mit der Person im Protokoll
// (protokolliereAussonderung), in derselben Transaktion wie der Wechsel; ohne bearbeiterID
// lehnt es mit ErrAussonderungOhneBearbeiter ab. Wer ein schon
// ausgesondertes Exemplar noch einmal speichert, etwa mit geänderter Notiz, schreibt keinen
// zweiten Eintrag.
//
// neu ist der Status, den der Dialog setzt. bisher ist der, den er beim Öffnen gezeigt hat;
// weicht er vom heutigen ab, lehnt es mit ErrExemplarInzwischenGeaendert ab. Sonst schriebe ein
// Dialog, der seit einer Schadensmeldung an einem anderen Platz offen stand, den alten Status
// zurück, und das ausgesonderte Buch stünde wieder im Bestand, während die Forderung bleibt. nil
// prüft nicht.
//
// Kommt ein ausgesondertes Exemplar so in den Bestand zurück, endet seine Forderung wie an der
// Theke (verbucheRueckkehr); der Befund nennt, was storniert ist.
func (a *KatalogAbfragen) AendereExemplarStatus(ctx context.Context, id string, bisher *ExemplarStatusStand, neu ExemplarStatusStand, zustandNotiz string, zustandAbwertungProzent *int, bearbeiterID string) (RueckkehrBefund, error) {
	var befund RueckkehrBefund
	if neu.IstAusgesondert && bearbeiterID == "" {
		return befund, ErrAussonderungOhneBearbeiter
	}
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return befund, fmt.Errorf("status: transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	// Der Stand vor dem Wechsel, unter Sperre: Zwei Plätze, die dasselbe Exemplar zugleich
	// aussondern, schrieben sonst beide einen Eintrag.
	warAusgesondert, err := sperreExemplarStatus(ctx, tx, id, bisher)
	if err != nil {
		return befund, err
	}

	query := `
		UPDATE buecher_exemplare
		SET ist_ausleihbar = $1,
		    ist_ausgesondert = $2,
		    aussonderung_grund = CASE
		        WHEN $2 THEN COALESCE(aussonderung_grund, 'VERLUST')
		        ELSE NULL
		    END,
		    -- Die Notiz eines schon verfügbaren Exemplars nennt keinen Grund einer Sperre, sondern einen
		    -- Hinweis („1 CD“); der Dialog zeigt sie dort nicht, also löscht er sie auch nicht.
		    zustand_notiz = CASE WHEN $1 AND ist_ausleihbar AND NOT ist_ausgesondert THEN zustand_notiz ELSE $3 END,
		    aktualisiert_am = CURRENT_TIMESTAMP,
		    zustand_abwertung_prozent = COALESCE($5::smallint, zustand_abwertung_prozent),
		    -- Freigeben oder Aussondern ist ein Ausgang aus dem Zulauf wie der Wareneingang:
		    -- bliebe bestellstatus stehen, zählten OPAC, Inventur und Katalog das Exemplar nie.
		    bestellstatus = CASE WHEN $1 OR $2 THEN NULL ELSE bestellstatus END
		WHERE id = $4
		  AND NOT ($2::boolean AND EXISTS (
		      SELECT 1 FROM ausleihen a WHERE a.exemplar_id = $4 AND a.rueckgabe_am IS NULL))
	`
	tag, err := tx.Exec(ctx, query, neu.IstAusleihbar, neu.IstAusgesondert, zustandNotiz, id, zustandAbwertungProzent)
	if err != nil {
		return befund, err
	}
	if tag.RowsAffected() == 0 {
		if neu.IstAusgesondert {
			return befund, deuteAussonderungsHindernis(ctx, tx, id)
		}
		return befund, ErrExemplarNichtGefunden
	}
	if befund, err = folgenDesStatuswechsels(ctx, tx, id, warAusgesondert, neu, bearbeiterID); err != nil {
		return RueckkehrBefund{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return RueckkehrBefund{}, fmt.Errorf("status: commit: %w", err)
	}
	return befund, nil
}

// folgenDesStatuswechsels schreibt, was ein Wechsel nach sich zieht: Wird ein Exemplar
// ausgesondert, steht es mit der Person im Protokoll. Kommt ein ausgesondertes in den Bestand
// zurück, ist es zurück wie an der Theke, und die Forderung für das nicht zurückgegebene Buch
// endet (verbucheRueckkehr).
func folgenDesStatuswechsels(ctx context.Context, tx pgx.Tx, id string, warAusgesondert bool, neu ExemplarStatusStand, bearbeiterID string) (RueckkehrBefund, error) {
	switch {
	case neu.IstAusgesondert && !warAusgesondert:
		return RueckkehrBefund{}, protokolliereAussonderung(ctx, tx, []string{id}, bearbeiterID, AussonderungsWegStatus, nil)
	case warAusgesondert && !neu.IstAusgesondert:
		return verbucheRueckkehr(ctx, tx, id, bearbeiterID)
	}
	return RueckkehrBefund{}, nil
}

// IstExemplarImBestand sagt, ob ein Exemplar zum Bestand zählt: weder ausgesondert noch
// bestellt (SQLExemplarImBestand). Die Status-Tür nennt den Wert nach dem Speichern, damit die Oberfläche die Regel
// von AendereExemplarStatus nicht nachbaut.
func (a *KatalogAbfragen) IstExemplarImBestand(ctx context.Context, id string) (bool, error) {
	var imBestand bool
	err := a.db.QueryRow(ctx,
		`SELECT (`+SQLExemplarImBestand+`) FROM buecher_exemplare e WHERE e.id = $1`, id).Scan(&imBestand)
	return imBestand, err
}

// deuteAussonderungsHindernis unterscheidet, warum der Aussonderungs-Guard nichts traf:
// verliehen (400 mit Auskunft) oder unbekannt (404) — statt eines stillen „Erfolgs".
func deuteAussonderungsHindernis(ctx context.Context, q Datenbank, id string) error {
	var verliehen bool
	if err := q.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM ausleihen WHERE exemplar_id = $1 AND rueckgabe_am IS NULL)`,
		id).Scan(&verliehen); err != nil {
		return err
	}
	if verliehen {
		return ErrExemplarNochVerliehen
	}
	return ErrExemplarNichtGefunden
}

// sperreExemplarStatus liest den Status vor dem Wechsel unter Sperre, vergleicht ihn mit dem
// Stand beim Öffnen des Dialogs (nil vergleicht nicht) und meldet, ob das Exemplar schon
// ausgesondert war.
func sperreExemplarStatus(ctx context.Context, tx pgx.Tx, id string, bisher *ExemplarStatusStand) (bool, error) {
	var vorher ExemplarStatusStand
	err := tx.QueryRow(ctx, `SELECT ist_ausleihbar, ist_ausgesondert FROM buecher_exemplare WHERE id = $1 FOR UPDATE`, id).
		Scan(&vorher.IstAusleihbar, &vorher.IstAusgesondert)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrExemplarNichtGefunden
	}
	if err != nil {
		return false, fmt.Errorf("status: alten stand lesen: %w", err)
	}
	if bisher != nil && *bisher != vorher {
		return false, ErrExemplarInzwischenGeaendert
	}
	return vorher.IstAusgesondert, nil
}
