package repository

import (
	"context"
	"errors"

	"bibliothek/internal/pkg/betrag"

	"github.com/jackc/pgx/v5"
)

// schadensMeldung trägt die Angaben einer Schadensmeldung. Eine Struktur, weil Ausleihe,
// Bearbeiter und Beschreibung nebeneinander Texte sind: In der Reihenfolge vertauscht, liefe die
// Meldung ohne Fehler auf die falsche Ausleihe. Ein Exemplar trägt sie nicht, es steht an der
// Ausleihe (ladeSchadensAusleihe).
type schadensMeldung struct {
	ausleiheID   string
	bearbeiterID string
	beschreibung string
	art          SchadensArt
	betrag       betrag.Cent
	// weg nennt im Protokoll, wo gebucht wurde: AussonderungsWegSchaden,
	// AussonderungsWegBescheid oder AussonderungsWegEhemaligerGeloescht.
	weg string
	// ohneForderung bucht nur den Bestand, wie beim Kollegium: Wer einen Ehemaligen samt Büchern
	// löscht, schreibt die Bücher ab, statt sie zu fordern, und eine Meldung über 0 € ebenso.
	ohneForderung bool
}

// meldeSchaden bucht einen Verlust oder Schaden an einer Ausleihe: Exemplar aussondern und
// protokollieren, Forderung anlegen, Ausleihe beenden, Abholfach lösen. Geliefert werden der
// Schadensfall und ob das Buch für einen Wartenden im Abholfach lag (zaehleAbholbereite). Die
// Transaktion gehört dem Rufer, weil der Schadensersatz-Bescheid Verluste zusammen mit Nummer
// und Brief bucht: Sonst gäbe es einen Brief über ein Buch, dessen Ausleihe weiterläuft, oder
// eine beendete Ausleihe ohne Brief.
//
// Der Grund der Aussonderung folgt der Fallgruppe: „nicht zurückgegeben" ist VERLUST,
// „beschädigt" BESCHAEDIGUNG. Der Fund im Fehlbestandsbericht und das endgültige Löschen dort
// kennen nur VERLUST (inventur_verluste.go); die Verlustquote (statistik.go) zählt
// beide. Ein verlorenes Buch bleibt deshalb VERLUST, auch wenn danach ein Schaden an einer
// früheren Ausleihe gemeldet wird.
func meldeSchaden(ctx context.Context, tx pgx.Tx, meldung schadensMeldung) (string, bool, error) {
	ausleihe, err := ladeSchadensAusleihe(ctx, tx, meldung)
	if err != nil {
		return "", false, err
	}
	if err := sperreSchadensGegenstand(ctx, tx, ausleihe); err != nil {
		return "", false, err
	}
	vorhanden, erledigt, err := pruefeSchadensmeldung(ctx, tx, meldung, ausleihe)
	if err != nil || erledigt {
		return vorhanden, false, err
	}
	schuldnerID, exemplarID, ohneForderung := ausleihe.schuelerID, ausleihe.exemplarID, ausleihe.ohneForderung

	grund := "BESCHAEDIGUNG"
	if meldung.art == SchadensArtNichtZurueck {
		grund = "VERLUST"
	}
	if ausleihe.geraetID != "" {
		// Ein Gerät liegt in keinem Abholfach.
		id, err := meldeGeraeteSchaden(ctx, tx, meldung, ausleihe, grund)
		return id, false, err
	}
	// Lag das Buch schon für den Nächsten im Abholfach, nimmt das Aussondern es dort heraus.
	abholbereite, err := zaehleAbholbereite(ctx, tx, []string{exemplarID})
	if err != nil {
		return "", false, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE buecher_exemplare
		SET ist_ausgesondert = true, ist_ausleihbar = false,
		    aussonderung_grund = CASE WHEN ist_ausgesondert AND aussonderung_grund = 'VERLUST'
		                              THEN aussonderung_grund ELSE $1 END,
		    zustand_notiz = $2, aktualisiert_am = CURRENT_TIMESTAMP,
		    letzte_bewegung_am = `+sqlStempelJetzt+`
		WHERE id = $3
	`, grund, meldung.beschreibung, exemplarID); err != nil {
		return "", false, err
	}

	// Wurde das Exemplar bei der Rückgabe gerade einem Wartenden als abholbereit zugewiesen,
	// zeigte dessen Profil nach der Aussonderung ein Buch zum Abholen, das es nicht mehr gibt.
	// Die Vormerkung geht zurück auf wartend und verliert das Exemplar; der Leser rückt für das
	// nächste freie Exemplar wieder in die Warteschlange.
	if _, err := tx.Exec(ctx, `
		UPDATE vormerkungen
		SET status = 'wartend', bereitgestellt_exemplar_id = NULL, bereitgestellt_bis = NULL
		WHERE bereitgestellt_exemplar_id = $1 AND status = 'abholbereit'
	`, exemplarID); err != nil {
		return "", false, err
	}

	var schadensID string
	if !ohneForderung {
		if err := tx.QueryRow(ctx, `
			INSERT INTO schadensfaelle (exemplar_id, ausleihe_id, schueler_id, beschreibung, betrag, art)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`, exemplarID, meldung.ausleiheID, schuldnerID, meldung.beschreibung, meldung.betrag, string(meldung.art)).Scan(&schadensID); err != nil {
			return "", false, err
		}
	}

	// Die Person steht im Protokoll, weil die Ausleihe sie nicht hält: Dort fällt sie
	// BearbeiterKennungTage nach der Rückgabe weg, und nach einer Rückgabe an der Theke steht
	// dort die Theke.
	var zusatz map[string]any
	if schadensID != "" {
		zusatz = map[string]any{"schadensfall_id": schadensID}
	}
	if err := protokolliereAussonderung(ctx, tx, []string{exemplarID}, meldung.bearbeiterID, meldung.weg, zusatz); err != nil {
		return "", false, err
	}

	if err := beendeGemeldeteAusleihe(ctx, tx, meldung); err != nil {
		return "", false, err
	}
	// Ohne Forderung ist die Kennung leer: Es gibt keinen Schadensfall, auf den sie zeigen
	// könnte. Der Bescheid (bescheid_verlust.go) kommt hier nie mit einem Kollegen an, seine
	// Liste liest die Sicht schueler.
	return schadensID, abholbereite > 0, nil
}

// beendeGemeldeteAusleihe beendet die Ausleihe einer Meldung. Die Bedingung rueckgabe_am IS
// NULL: Ohne Forderung gibt es keine Zeile, an der ein zweiter Klick zu erkennen wäre, und er
// verschöbe das Rückgabedatum auf jetzt. Mit Forderung ändert die Bedingung nichts; dort bremst
// schon der Schadensfall.
func beendeGemeldeteAusleihe(ctx context.Context, tx pgx.Tx, meldung schadensMeldung) error {
	_, err := tx.Exec(ctx, `
		UPDATE ausleihen
		SET rueckgabe_am = `+sqlRueckgabeJetzt+`, rueckgabe_bearbeiter_id = NULLIF($1, '')::uuid
		WHERE id = $2 AND rueckgabe_am IS NULL
	`, meldung.bearbeiterID, meldung.ausleiheID)
	return err
}

// schadensAusleihe ist, was eine Meldung von der gesperrten Ausleihe liest.
type schadensAusleihe struct {
	schuelerID string
	exemplarID string
	zurueck    bool
	// geraetID ist bei einer Geräteausleihe gesetzt, exemplarID dann leer.
	geraetID string
	// stillgelegt heißt: Das Exemplar ist ausgesondert, das Gerät nicht mehr ausleihbar (defekt
	// oder verloren). Daran erkennt ein zweiter Klick ohne Forderung die erste Meldung.
	stillgelegt   bool
	ohneForderung bool
}

// ladeSchadensAusleihe sperrt die Ausleihe und liest Schuldner und Exemplar von ihr. Die
// Sperre reiht zwei Klicks auf dieselbe Ausleihe hintereinander: Der zweite findet den
// Schadensfall des ersten. Schuldner und Exemplar stehen an der Ausleihe, nicht in der
// Anfrage; mit einer fremden Kennung träfe die Forderung sonst ein unbeteiligtes Kind und die
// Aussonderung ein Exemplar, das nie verliehen war. Eine Ausleihe ohne Buch ist eine
// Geräteausleihe und bekommt ErrAusleiheOhneBuch. ErrAusleiheWeg heißt, dass ein anderer Platz
// den Titel samt Ausleihe gelöscht oder der Nachtlauf die Person von ihr getrennt hat, während der
// Dialog offen stand. Eine Forderung ohne Person stünde in keiner Akte und käme auf keinen Bescheid.
//
// Ein Kollege bekommt keine Forderung: Der Bescheid ist ein Schreiben an
// Erziehungsberechtigte, und über den Ersatz einer Lehrkraft entscheidet die Schulleitung.
// Gebucht wird trotzdem, was den Bestand angeht.
func ladeSchadensAusleihe(ctx context.Context, tx pgx.Tx, meldung schadensMeldung) (schadensAusleihe, error) {
	a := schadensAusleihe{ohneForderung: meldung.ohneForderung}
	var schuelerID, exemplarID, geraetID *string
	err := tx.QueryRow(ctx, `
		SELECT a.schueler_id, a.exemplar_id::text, a.geraet_id::text, a.rueckgabe_am IS NOT NULL,
		       COALESCE(e.ist_ausgesondert, NOT g.ist_ausleihbar, false)
		FROM ausleihen a
		LEFT JOIN buecher_exemplare e ON e.id = a.exemplar_id
		LEFT JOIN geraete g ON g.id = a.geraet_id
		WHERE a.id = $1 FOR UPDATE OF a`, meldung.ausleiheID,
	).Scan(&schuelerID, &exemplarID, &geraetID, &a.zurueck, &a.stillgelegt)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrAusleiheWeg
	}
	if err != nil {
		return a, err
	}
	if schuelerID == nil {
		return a, ErrAusleiheWeg
	}
	a.schuelerID = *schuelerID
	switch {
	case exemplarID != nil:
		a.exemplarID = *exemplarID
	case geraetID != nil:
		a.geraetID = *geraetID
	default:
		return a, ErrAusleiheOhneBuch
	}
	// FOR KEY SHARE ist die Sperre, die der Fremdschlüssel der Forderung ohnehin nimmt, nur früher:
	// Legt ein anderer Platz den Leser gerade in den Papierkorb, wartet die Meldung und sieht ihn
	// dort; kommt sie zuerst, findet das Löschen ihre Forderung und lehnt ab.
	var kollegium, anonymisiert, imPapierkorb bool
	if err := tx.QueryRow(ctx,
		`SELECT art <> 'schueler', anonymized_at IS NOT NULL, deleted_at IS NOT NULL
		 FROM leser WHERE id = $1 FOR KEY SHARE`, a.schuelerID,
	).Scan(&kollegium, &anonymisiert, &imPapierkorb); err != nil {
		return a, err
	}
	// Die Akte stand offen, als die Karenz des Ehemaligen endete. Eine Forderung an ihn könnte
	// niemand zustellen, und unbezahlt hielte sie den Datensatz vor der Löschung fest.
	if anonymisiert {
		return a, ErrSchuldnerAnonymisiert
	}
	// In den Papierkorb kommt nur, wer nichts offen hat (pruefeKeineOffenenVorgaenge). Eine
	// Forderung dort zählte kein Wächter, und sie hielte den Leser auf Dauer im Papierkorb.
	if imPapierkorb {
		return a, ErrSchuldnerImPapierkorb
	}
	a.ohneForderung = a.ohneForderung || kollegium
	return a, nil
}

// sperreSchadensGegenstand sperrt die Zeile des Exemplars oder Geräts, nach der Ausleihe wie an
// der Theke. Eine gleichzeitige Ausleihe wartet dann bis zum Commit und findet das Exemplar
// ausgesondert; eine, die vorher committet hat, zählt pruefeSchadensmeldung als fremde aktive
// Ausleihe. Ohne die Sperre zählte die Meldung vor dem Commit der Theke keine und stellte danach
// ein verliehenes Exemplar still.
func sperreSchadensGegenstand(ctx context.Context, tx pgx.Tx, a schadensAusleihe) error {
	if a.geraetID != "" {
		_, err := SperreGeraetezeile(ctx, tx, a.geraetID)
		return err
	}
	_, err := SperreExemplarzeile(ctx, tx, a.exemplarID)
	return err
}

// pruefeSchadensmeldung sagt, ob die Meldung noch etwas zu buchen hat. erledigt mit der
// Kennung des vorhandenen Schadensfalls: Die Ausleihe ist schon gemeldet, nichts wird doppelt
// gebucht.
func pruefeSchadensmeldung(ctx context.Context, tx pgx.Tx, meldung schadensMeldung, a schadensAusleihe) (vorhanden string, erledigt bool, err error) {
	err = tx.QueryRow(ctx,
		`SELECT id FROM schadensfaelle WHERE ausleihe_id = $1 AND storniert_am IS NULL LIMIT 1`,
		meldung.ausleiheID,
	).Scan(&vorhanden)
	if err == nil {
		return vorhanden, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", false, err
	}

	// Blieb der Dialog offen, während das Buch zurückkam und neu verliehen wurde, träfe die
	// Aussonderung die Ausleihe eines anderen.
	// Dasselbe für ein Gerät; die Spalte ist einer von zwei festen Namen.
	spalte, gegenstand := "exemplar_id", a.exemplarID
	if a.geraetID != "" {
		spalte, gegenstand = "geraet_id", a.geraetID
	}
	var fremdeAktive int
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FROM ausleihen
		WHERE `+spalte+` = $1 AND rueckgabe_am IS NULL AND id <> $2
	`, gegenstand, meldung.ausleiheID).Scan(&fremdeAktive); err != nil {
		return "", false, err
	}
	if fremdeAktive > 0 {
		return "", false, ErrExemplarNeuVerliehen
	}

	// Ohne Forderung (Kollegium, 0 €) gibt es keine Zeile, an der die eigene frühere Meldung zu erkennen wäre;
	// dort zeigt sie das stillgelegte Exemplar oder Gerät an der beendeten Ausleihe, und der zweite
	// Klick ändert nichts, in beiden Fallgruppen.
	if a.zurueck && a.ohneForderung && a.stillgelegt {
		return "", true, nil
	}
	// „Nicht zurückgegeben" für eine beendete Ausleihe ohne Schadensfall: Das Buch kam an einem
	// anderen Platz zurück, während die Akte offen stand, und steht im Regal. „Beschädigt
	// zurückgegeben" bleibt nach der Rückgabe möglich.
	if a.zurueck && meldung.art == SchadensArtNichtZurueck {
		return "", false, ErrAusleiheInzwischenZurueck
	}
	return "", false, nil
}
