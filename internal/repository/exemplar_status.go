package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/altetikett"
	"bibliothek/internal/pkg/schulzeit"
)

// errAufdruckVergeben meldet eine Nummer, die auf dem alten Etikett eines anderen Exemplars gedruckt ist.
var errAufdruckVergeben = errors.New("nummer steht auf dem etikett eines anderen exemplars")

// SetzeExemplarBarcode ändert die Barcode-Zuordnung eines Exemplars. Eine Nummer, die auf einem Etikett aus
// der bisherigen Bibliothekssoftware gedruckt ist, gehört dessen Buch: Dort bleibt der Barcode, wie er ist,
// und ein anderes Exemplar bekommt sie nicht, auch nicht den Strichcode zu einer Nummer, unter der ein
// anderes steht. Sonst führten Scannen und Tippen desselben Etiketts zu zwei Büchern.
func (a *KatalogAbfragen) SetzeExemplarBarcode(ctx context.Context, id string, barcode string) error {
	strichcodes, err := a.FindeStrichcodesMitAufdruck(ctx, barcode)
	if err != nil {
		return err
	}
	if len(strichcodes) > 0 {
		return a.pruefeAufdruckAmExemplar(ctx, id, strichcodes)
	}
	if nummer, istEtikett := altetikett.Dekodiere(barcode); istEtikett {
		exemplar, err := a.FindeExemplar(ctx, nummer)
		if err != nil {
			return err
		}
		if exemplar != nil && exemplar.ID != id {
			return errAufdruckVergeben
		}
	}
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

// pruefeAufdruckAmExemplar liefert nil, wenn das Exemplar selbst einen der Strichcodes trägt.
func (a *KatalogAbfragen) pruefeAufdruckAmExemplar(ctx context.Context, id string, strichcodes []string) error {
	var barcode string
	err := a.db.QueryRow(ctx, `SELECT barcode_id FROM buecher_exemplare WHERE id = $1`, id).Scan(&barcode)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrExemplarNichtGefunden
	case err != nil:
		return err
	case !slices.Contains(strichcodes, barcode):
		return errAufdruckVergeben
	}
	return nil
}

// ExemplarStatusStand ist der Status eines Exemplars, wie ihn der Dialog der Buchakte zeigt:
// ausleihbar, gesperrt (beides falsch) oder ausgesondert.
type ExemplarStatusStand struct {
	IstAusleihbar   bool
	IstAusgesondert bool
}

// ExemplarStatusAenderung ist, was der Dialog „Status ändern" der Buchakte speichert.
type ExemplarStatusAenderung struct {
	// Bisher ist der Status, den der Dialog beim Öffnen gezeigt hat; nil prüft nicht.
	Bisher       *ExemplarStatusStand
	Neu          ExemplarStatusStand
	ZustandNotiz string
	// AbwertungProzent und Hinweis sind Zeiger: nil lässt den Beschädigungsgrad und den Hinweis beim
	// Scannen, wie sie sind; 0 setzt den Grad zurück, ein leerer Hinweis nimmt ihn weg.
	AbwertungProzent *int
	Hinweis          *string
	BearbeiterID     string
}

// AendereExemplarStatus ändert den Verleihstatus, den Zustand und den Hinweis eines Exemplars.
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
// (protokolliereAussonderung), in derselben Transaktion wie der Wechsel; ohne BearbeiterID
// lehnt es mit ErrAussonderungOhneBearbeiter ab. Wer ein schon
// ausgesondertes Exemplar noch einmal speichert, etwa mit geänderter Notiz, schreibt keinen
// zweiten Eintrag.
//
// Weicht der heutige Status von Bisher ab, lehnt es mit ErrExemplarInzwischenGeaendert ab. Sonst
// schriebe ein Dialog, der seit einer Schadensmeldung an einem anderen Platz offen stand, den alten
// Status zurück, und das ausgesonderte Buch stünde wieder im Bestand, während die Forderung bleibt.
//
// Kommt ein ausgesondertes Exemplar so in den Bestand zurück, endet seine Forderung wie an der
// Theke (verbucheRueckkehr); der Befund nennt, was storniert ist. Wird ein Exemplar ausleihbar,
// das es nicht war, bekommt es der nächste Wartende; der Befund nennt ihn in AbholfachFuer. Geht es
// aus dem Umlauf, während es für einen Wartenden im Abholfach liegt, sagt es AbholfachGeraeumt.
func (a *KatalogAbfragen) AendereExemplarStatus(ctx context.Context, id string, aenderung ExemplarStatusAenderung) (RueckkehrBefund, error) {
	var befund RueckkehrBefund
	neu := aenderung.Neu
	if neu.IstAusgesondert && aenderung.BearbeiterID == "" {
		return befund, ErrAussonderungOhneBearbeiter
	}
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return befund, fmt.Errorf("status: transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	// Der Stand vor dem Wechsel, unter Sperre: Zwei Plätze, die dasselbe Exemplar zugleich
	// aussondern, schrieben sonst beide einen Eintrag.
	vorher, titelID, err := sperreExemplarStatus(ctx, tx, id, aenderung.Bisher)
	if err != nil {
		return befund, err
	}
	abholbereite := 0
	if !neu.IstAusleihbar || neu.IstAusgesondert {
		if abholbereite, err = zaehleAbholbereite(ctx, tx, []string{id}); err != nil {
			return befund, fmt.Errorf("status: abholfach: %w", err)
		}
	}

	query := `
		UPDATE buecher_exemplare
		SET ist_ausleihbar = $1,
		    ist_ausgesondert = $2,
		    aussonderung_grund = CASE
		        WHEN $2 THEN COALESCE(aussonderung_grund, 'VERLUST')
		        ELSE NULL
		    END,
		    -- Die Notiz eines schon verfügbaren Exemplars nennt keinen Grund einer Sperre; der Dialog
		    -- zeigt sie dort nicht, also löscht er sie auch nicht.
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
	tag, err := tx.Exec(ctx, query, neu.IstAusleihbar, neu.IstAusgesondert, aenderung.ZustandNotiz, id, aenderung.AbwertungProzent)
	if err != nil {
		return befund, err
	}
	if tag.RowsAffected() == 0 {
		if neu.IstAusgesondert {
			return befund, deuteAussonderungsHindernis(ctx, tx, id)
		}
		return befund, ErrExemplarNichtGefunden
	}
	if err := hinweisText.setzeWennGenannt(ctx, tx, id, aenderung.Hinweis, aenderung.BearbeiterID); err != nil {
		return befund, err
	}
	if befund, err = folgenDesStatuswechsels(ctx, tx, id, titelID, vorher, neu, aenderung.BearbeiterID); err != nil {
		return RueckkehrBefund{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return RueckkehrBefund{}, fmt.Errorf("status: commit: %w", err)
	}
	befund.AbholfachGeraeumt = abholbereite > 0
	return befund, nil
}

// folgenDesStatuswechsels schreibt, was ein Wechsel nach sich zieht: Wird ein Exemplar
// ausgesondert, steht es mit der Person im Protokoll. Kommt ein ausgesondertes in den Bestand
// zurück, ist es zurück wie an der Theke, und die Forderung für das nicht zurückgegebene Buch
// endet (verbucheRueckkehr). Wird ein gesperrtes, bestelltes oder ausgesondertes ausleihbar,
// bekommt es der nächste Wartende wie bei einer Rückgabe (bedieneWartendenMitEingang).
func folgenDesStatuswechsels(ctx context.Context, tx pgx.Tx, id, titelID string, vorher, neu ExemplarStatusStand, bearbeiterID string) (RueckkehrBefund, error) {
	var befund RueckkehrBefund
	var err error
	switch {
	case neu.IstAusgesondert && !vorher.IstAusgesondert:
		return befund, protokolliereAussonderung(ctx, tx, []string{id}, bearbeiterID, AussonderungsWegStatus, nil)
	case vorher.IstAusgesondert && !neu.IstAusgesondert:
		if befund, err = verbucheRueckkehr(ctx, tx, id, bearbeiterID); err != nil {
			return RueckkehrBefund{}, err
		}
	}
	// Ein bestelltes Exemplar ist nie ausleihbar (chk_exemplar_bestellstatus_nur_im_zulauf).
	warAusleihbar := vorher.IstAusleihbar && !vorher.IstAusgesondert
	if neu.IstAusleihbar && !neu.IstAusgesondert && !warAusleihbar {
		if befund.AbholfachFuer, err = bedieneWartendenMitEingang(ctx, tx, id, titelID, schulzeit.Jetzt()); err != nil {
			return RueckkehrBefund{}, err
		}
	}
	return befund, nil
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
// Stand beim Öffnen des Dialogs (nil vergleicht nicht) und liefert ihn mit dem Titel des
// Exemplars.
func sperreExemplarStatus(ctx context.Context, tx pgx.Tx, id string, bisher *ExemplarStatusStand) (ExemplarStatusStand, string, error) {
	var vorher ExemplarStatusStand
	var titelID string
	err := tx.QueryRow(ctx, `SELECT ist_ausleihbar, ist_ausgesondert, titel_id FROM buecher_exemplare WHERE id = $1 FOR UPDATE`, id).
		Scan(&vorher.IstAusleihbar, &vorher.IstAusgesondert, &titelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return vorher, "", ErrExemplarNichtGefunden
	}
	if err != nil {
		return vorher, "", fmt.Errorf("status: alten stand lesen: %w", err)
	}
	if bisher != nil && *bisher != vorher {
		return vorher, "", ErrExemplarInzwischenGeaendert
	}
	return vorher, titelID, nil
}
