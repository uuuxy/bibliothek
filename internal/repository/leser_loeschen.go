package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/leserart"

	"github.com/jackc/pgx/v5"
)

// LegeLeserInPapierkorb legt einen Leser in den Papierkorb: deleted_at wird gesetzt, der Leser
// gesperrt, und was für ihn im Abholfach liegt, bekommt der Nächste. Seine Daten bleiben, damit
// sich ein versehentliches Löschen zurücknehmen lässt; endgültig löscht LoescheLeserEndgueltig.
//
// Die Tür ruft es mit der ID des Bearbeiters; ohne ID nennt der Eintrag SYSTEM.
//
// pruefeKonto entscheidet über jedes Konto, das mit der Zeile fiele; sein Fehler bricht ab, ohne
// dass etwas bleibt, und kommt unverändert zurück. nil prüft nicht.
func (a *LeserAbfragen) LegeLeserInPapierkorb(ctx context.Context, leserID string, bearbeiterID string, grund string, pruefeKonto func(KontoDerLeserzeile) error) error {
	_, err := a.legeInPapierkorb(ctx, leserID, bearbeiterID, grund, pruefeKonto, false)
	return err
}

// LegeEhemaligenMitVerlustInPapierkorb ist LegeLeserInPapierkorb für einen Ehemaligen, der noch
// Bücher oder Geräte hat: Jede offene Ausleihe wird in derselben Transaktion als Verlust gebucht,
// ohne Forderung. Für jeden anderen Leser gilt die Regel von LegeLeserInPapierkorb, und die offene
// Ausleihe hält das Löschen auf; eine unbezahlte Forderung hält es immer auf, und dann ist auch
// kein Verlust gebucht. Geliefert wird die Zahl der gebuchten Verluste.
func (a *LeserAbfragen) LegeEhemaligenMitVerlustInPapierkorb(ctx context.Context, leserID string, bearbeiterID string, grund string, pruefeKonto func(KontoDerLeserzeile) error) (int, error) {
	return a.legeInPapierkorb(ctx, leserID, bearbeiterID, grund, pruefeKonto, true)
}

func (a *LeserAbfragen) legeInPapierkorb(ctx context.Context, leserID string, bearbeiterID string, grund string, pruefeKonto func(KontoDerLeserzeile) error, mitVerlust bool) (int, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer db.Verwerfe(ctx, tx)

	// Was der Eintrag nennt, wird vorher gelesen, aus der Tabelle leser und nicht aus der Sicht
	// schueler: Die zeigt nur Schüler, und für einen Kollegen liefe der Weg ins Leere.
	//
	// FOR UPDATE und die Prüfung danach in derselben Transaktion: Eine Ausleihe an der Theke
	// sperrt dieselbe Zeile (SperreLeserzeile). Ohne Sperre käme eine Ausleihe zwischen der
	// Vorprüfung der Tür und diesem Schritt durch, und der Leser läge mit dem Buch im Papierkorb.
	z, err := leseZeileZumLoeschen(ctx, tx, leserID)
	if err != nil {
		return 0, err
	}
	// Die Verluste vor der Prüfung: Danach hat der Ehemalige keine offene Ausleihe mehr, und eine
	// unbezahlte Forderung nimmt mit dem Abbruch auch die Verluste zurück.
	verluste := 0
	if mitVerlust {
		if verluste, err = bucheVerlusteDesEhemaligen(ctx, tx, z, leserID, bearbeiterID); err != nil {
			return 0, err
		}
	}
	if err := pruefeKeineOffenenVorgaenge(ctx, tx, leserID); err != nil {
		return 0, err
	}

	// Ein bestehender Grund der Sperre bleibt stehen (COALESCE über NULLIF), wie in
	// SperreAbgaenger: Überschriebe das Löschen ihn, hielte das Zurückholen die Zeile für bloß
	// durch das Löschen gesperrt, nähme die Sperre zurück und verletzte
	// chk_schueler_block_reason; ein von Hand gesperrter Leser ließe sich nicht zurückholen,
	// und sein Grund wäre weg.
	//
	// COALESCE auch auf deleted_at: Liegt die Zeile schon im Papierkorb, bleibt der erste
	// Zeitpunkt. Er ist die Uhr der Anonymisierung (PraedikatAnonymisierung); ein zweites
	// Löschen schöbe sie sonst nach hinten.
	//
	// Eine anonymisierte Zeile trägt keine Person mehr und gilt als nicht gefunden. Aus einem alten
	// Tab gelöscht, läge sie sonst unwiederbringlich im Papierkorb, und der Löschlauf der
	// Abgänger nähme sie erst 180 Tage später.
	tag, err := tx.Exec(ctx, `UPDATE leser
		SET deleted_at = COALESCE(deleted_at, CURRENT_TIMESTAMP),
		    ist_gesperrt = true,
		    block_reason = COALESCE(NULLIF(btrim(block_reason), ''), 'Systematisch gelöscht')
		WHERE id = $1 AND anonymized_at IS NULL`, leserID)
	if err != nil {
		return 0, fmt.Errorf("soft-deleting student: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return 0, fmt.Errorf("%w: %s", ErrLeserNichtGefunden, leserID)
	}

	// Nach der Sperre: So ist der Nächste, der das Exemplar bekommt, nie der Leser selbst.
	if err := gibAbholfachFrei(ctx, tx, leserID); err != nil {
		return 0, fmt.Errorf("abholfach freigeben: %w", err)
	}

	// Beim Kollegium geht das Konto mit. Es bleibt nicht abgeschaltet stehen, weil die Adresse
	// der Schlüssel der Anmeldung ist: Ein Konto im Papierkorb hielte sie besetzt, und wer die
	// Person neu anlegt, bekäme „Unter … steht bereits ein Zugang" über einen Eintrag, der
	// nirgends zu sehen ist. Die Spuren bleiben: Jeder Fremdschlüssel auf benutzer steht auf ON
	// DELETE SET NULL, die Einträge verlieren nur den Verweis.
	//
	// Aus dem Papierkorb kommt die Leserzeile ohne Zugang zurück. Den legt man an, indem man in
	// der Akte die Schul-E-Mail nachträgt (internal/api/leser/leser_schul_email.go).
	var kontenGeloescht int64
	if !leserart.IstSchueler(z.art) {
		if kontenGeloescht, err = loescheKontenDerLeserzeile(ctx, tx, leserID, bearbeiterID, pruefeKonto); err != nil {
			return 0, err
		}
	}

	// Ohne Bearbeiter nennt der Eintrag SYSTEM.
	var akteur string
	var bearbeiterPtr *string
	if bearbeiterID != "" {
		akteur = "USER"
		bearbeiterPtr = &bearbeiterID
	} else {
		akteur = "SYSTEM"
	}

	kontext := "Soft-Delete Routine"

	if err = schreibeProtokollEintrag(ctx, tx, protokollEintrag{
		Tabelle: "schueler", Aktion: "UPDATE", DatensatzID: leserID,
		BearbeiterID: bearbeiterPtr, Akteur: akteur, Kontext: &kontext,
		Details: map[string]any{
			"vorname":        z.vorname,
			"nachname":       z.nachname,
			"klasse":         z.klasse,
			"barcode_id":     z.barcodeID,
			"abgaenger_jahr": z.abgaengerJahr,
			"grund":          grund,
			"geloescht_am":   time.Now().UTC().Format(time.RFC3339),
			"action":         "soft_delete",
			"art":            z.art,
			// Wie viele Zugänge dabei erloschen sind: Ohne diese Zahl ließe sich später nicht
			// mehr sagen, ob die Person je einen hatte.
			"konten_geloescht": kontenGeloescht,
		},
	}); err != nil {
		return 0, fmt.Errorf("writing audit log: %w", err)
	}

	return verluste, tx.Commit(ctx)
}

// zeileZumLoeschen ist, was der Eintrag im Protokoll nennt, und ob der Leser ein Ehemaliger ist.
type zeileZumLoeschen struct {
	vorname, nachname, klasse, barcodeID, art string
	abgaengerJahr                             int
	ehemalig                                  bool
}

// leseZeileZumLoeschen liest und sperrt die Zeile des Lesers. Fehlt sie, bleibt alles leer, und das
// Löschen endet danach mit ErrLeserNichtGefunden.
func leseZeileZumLoeschen(ctx context.Context, tx pgx.Tx, leserID string) (zeileZumLoeschen, error) {
	var z zeileZumLoeschen
	err := tx.QueryRow(ctx,
		`SELECT coalesce(vorname,''), coalesce(nachname,''), coalesce(klasse,''),
		        coalesce(barcode_id,''), coalesce(abgaenger_jahr, 0), art,
		        ist_abgaenger AND anonymized_at IS NULL
		 FROM leser WHERE id = $1 FOR UPDATE`,
		leserID,
	).Scan(&z.vorname, &z.nachname, &z.klasse, &z.barcodeID, &z.abgaengerJahr, &z.art, &z.ehemalig)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return z, fmt.Errorf("failed to snapshot student for audit: %w", err)
	}
	return z, nil
}

// verlustNotizEhemaliger steht am ausgebuchten Exemplar oder Gerät. Sie nennt niemanden: Die Notiz
// bleibt, wenn der Leser längst anonymisiert ist.
const verlustNotizEhemaliger = "Nicht zurückgegeben, als Verlust gebucht, als der Ehemalige gelöscht wurde"

// bucheVerlusteDesEhemaligen bucht jede offene Ausleihe eines Ehemaligen als Verlust ohne
// Forderung, Buch wie Gerät, über denselben Weg wie „Verlust oder Schaden melden“. Bei jedem
// anderen Leser bucht sie nichts. Nach Kennung geordnet, damit zwei Läufe die Ausleihen in
// derselben Folge sperren.
func bucheVerlusteDesEhemaligen(ctx context.Context, tx pgx.Tx, z zeileZumLoeschen, leserID, bearbeiterID string) (int, error) {
	if !z.ehemalig || !leserart.IstSchueler(z.art) {
		return 0, nil
	}
	zeilen, err := tx.Query(ctx,
		`SELECT id::text FROM ausleihen WHERE schueler_id = $1 AND rueckgabe_am IS NULL ORDER BY id`, leserID)
	if err != nil {
		return 0, fmt.Errorf("offene ausleihen lesen: %w", err)
	}
	ausleihen, err := pgx.CollectRows(zeilen, pgx.RowTo[string])
	if err != nil {
		return 0, fmt.Errorf("offene ausleihen lesen: %w", err)
	}
	for _, ausleiheID := range ausleihen {
		if _, _, err := meldeSchaden(ctx, tx, schadensMeldung{
			ausleiheID:    ausleiheID,
			bearbeiterID:  bearbeiterID,
			beschreibung:  verlustNotizEhemaliger,
			art:           SchadensArtNichtZurueck,
			weg:           AussonderungsWegEhemaligerGeloescht,
			ohneForderung: true,
		}); err != nil {
			return 0, fmt.Errorf("verlust buchen: %w", err)
		}
	}
	return len(ausleihen), nil
}

// pruefeKeineOffenenVorgaenge lehnt das Löschen ab, solange ein Buch draußen oder
// eine Forderung unbezahlt ist: In beiden Fällen besteht noch ein Grund, die Daten zu behalten.
func pruefeKeineOffenenVorgaenge(ctx context.Context, tx pgx.Tx, leserID string) error {
	var offeneAusleihen int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM ausleihen WHERE schueler_id = $1 AND rueckgabe_am IS NULL`, leserID).Scan(&offeneAusleihen); err != nil {
		return fmt.Errorf("checking open loans: %w", err)
	}
	if offeneAusleihen > 0 {
		return &LoeschenBlockiertFehler{OffeneAusleihen: offeneAusleihen}
	}
	var offeneSchaeden int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM schadensfaelle WHERE schueler_id = $1 AND ist_bezahlt = false`, leserID).Scan(&offeneSchaeden); err != nil {
		return fmt.Errorf("checking unpaid damages: %w", err)
	}
	if offeneSchaeden > 0 {
		return &LoeschenBlockiertFehler{UnbezahlteSchadensfaelle: offeneSchaeden}
	}
	return nil
}

// tilgeSpurenUndLoescheLeser ist das endgültige Löschen für beide Wege, aus dem Papierkorb und
// für Abgänger: Die zurückgegebenen Ausleihen verlieren ihren Leser, die erledigten Schadensfälle
// werden gelöscht, die Spuren in den Nebentabellen getilgt (TilgeSchuelerSpuren, dabei fallen auch die
// Vormerkungen), die Zeile des Lesers entfernt und das Löschen ohne Personenbezug
// protokolliert.
func tilgeSpurenUndLoescheLeser(ctx context.Context, tx pgx.Tx, leserID, bearbeiterID, kontextText string) error {
	// Eine offene Ausleihe behält ihren Leser, und der Fremdschlüssel hält das Löschen auf. Die
	// Rufer prüfen vorher (pruefeKeineOffenenVorgaenge); dies ist die letzte Sicherung, falls eine
	// Ausleihe dazwischen entsteht.
	// Die Notiz einer Suche (Migration 205) kann über das Kind erzählen; sie geht mit ihm.
	if _, err := tx.Exec(ctx, `UPDATE ausleihen SET schueler_id = NULL, gesucht_grund = NULL WHERE schueler_id = $1 AND rueckgabe_am IS NOT NULL`, leserID); err != nil {
		return fmt.Errorf("anonymizing loans: %w", err)
	}
	// Eine unbezahlte Forderung bleibt wie eine offene Ausleihe stehen, und ihr Fremdschlüssel hält
	// das Löschen auf: Entsteht sie nach der Prüfung, verschwände sonst eine Schuld ohne Spur.
	if _, err := tx.Exec(ctx, `DELETE FROM schadensfaelle WHERE schueler_id = $1 AND ist_bezahlt`, leserID); err != nil {
		return fmt.Errorf("deleting damages: %w", err)
	}
	if err := TilgeSchuelerSpuren(ctx, tx, leserID, "DSGVO-Löschung"); err != nil {
		return err
	}
	// Aus leser und nicht aus der Sicht schueler: Sonst bliebe die Zeile eines Kollegen stehen,
	// ohne Vorgänge, aber mit Namen.
	tag, err := tx.Exec(ctx, `DELETE FROM leser WHERE id = $1`, leserID)
	if err != nil {
		return fmt.Errorf("deleting student: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s", ErrLeserNichtGefunden, leserID)
	}

	var bearbeiterPtr *string
	akteur := "SYSTEM"
	if bearbeiterID != "" {
		akteur = "USER"
		bearbeiterPtr = &bearbeiterID
	}
	if err := schreibeProtokollEintrag(ctx, tx, protokollEintrag{
		Tabelle: "schueler", Aktion: "DELETE", DatensatzID: leserID,
		BearbeiterID: bearbeiterPtr, Akteur: akteur, Kontext: &kontextText,
		Details: map[string]any{"action": "purge", "geloescht_am": time.Now().UTC().Format(time.RFC3339)},
	}); err != nil {
		return fmt.Errorf("writing purge audit log: %w", err)
	}
	return nil
}

// LoeschenBlockiertFehler meldet, dass das endgültige Löschen nicht möglich ist, weil noch etwas
// offen ist (eine Ausleihe, ein unbezahlter Schaden) oder die Zeile nicht im Papierkorb liegt.
// Genau einer der Gründe ist gesetzt. Die Tür braucht den Unterschied zu jedem anderen Fehler:
// Ein Abbruch der Verbindung, der sich als Konflikt ausgibt, schickt die Bibliothek los, ein
// Problem zu suchen, das es nicht gibt.
type LoeschenBlockiertFehler struct {
	NichtImPapierkorb        bool
	OffeneAusleihen          int
	UnbezahlteSchadensfaelle int
}

func (e *LoeschenBlockiertFehler) Error() string {
	switch {
	case e.NichtImPapierkorb:
		return "endgültiges löschen blockiert: nicht im papierkorb"
	case e.OffeneAusleihen > 0:
		return fmt.Sprintf("löschen blockiert: %d offene ausleihen", e.OffeneAusleihen)
	}
	return fmt.Sprintf("löschen blockiert: %d unbezahlte schadensfälle", e.UnbezahlteSchadensfaelle)
}

// LoescheLeserEndgueltig entfernt einen Leser, der im Papierkorb liegt, endgültig; was dabei
// geschieht, steht an tilgeSpurenUndLoescheLeser. Offene Ausleihen und unbezahlte Forderungen
// verhindern es.
func (a *LeserAbfragen) LoescheLeserEndgueltig(ctx context.Context, leserID string, bearbeiterID string) error {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer db.Verwerfe(ctx, tx)

	// Endgültig gelöscht wird nur aus dem Papierkorb. Die Frage sperrt die Zeile bis zum Löschen:
	// Ein Wiederherstellen dazwischen sähe sie sonst nicht, und gelöscht würde der aktive Leser.
	var imPapierkorb bool
	err = tx.QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM leser WHERE id = $1 FOR UPDATE`, leserID).Scan(&imPapierkorb)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %s", ErrLeserNichtGefunden, leserID)
	}
	if err != nil {
		return fmt.Errorf("checking trash state: %w", err)
	}
	if !imPapierkorb {
		return &LoeschenBlockiertFehler{NichtImPapierkorb: true}
	}

	if err = pruefeKeineOffenenVorgaenge(ctx, tx, leserID); err != nil {
		return err
	}
	if err = tilgeSpurenUndLoescheLeser(ctx, tx, leserID, bearbeiterID, "DSGVO-Löschung aus dem Papierkorb"); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// LoescheAusDemPapierkorb entfernt für den nächtlichen Lauf einen Leser aus dem Papierkorb, wenn
// er beim Löschen noch löschreif ist (praedikatPapierkorbLoeschung, dieselbe Bedingung wie die
// Liste des Laufs). Wer dazwischen wiederhergestellt und neu gelöscht wurde, verlöre sonst seine
// 180 Tage. false heißt: nicht mehr löschreif, nichts geändert.
func (a *LeserAbfragen) LoescheAusDemPapierkorb(ctx context.Context, leserID string) (bool, error) {
	return a.loescheWennLoeschreif(ctx, "leser", praedikatPapierkorbLoeschung(KulanzJob), leserID,
		"DSGVO-Löschung aus dem Papierkorb")
}

// LoescheAbgaengerEndgueltig entfernt für den nächtlichen Lauf einen Abgänger endgültig, wenn er
// beim Löschen noch löschreif ist (praedikatAbgaengerLoeschung mit demselben Zeitpunkt wie die
// Liste des Laufs). Der Abgänger liegt nicht im Papierkorb; ein Buch, eine Forderung oder ein
// Zurückholen nach der Auswahl lässt ihn stehen. false heißt: nicht mehr löschreif, nichts
// geändert.
func (a *LeserAbfragen) LoescheAbgaengerEndgueltig(ctx context.Context, leserID string, jetzt time.Time) (bool, error) {
	return a.loescheWennLoeschreif(ctx, "schueler", praedikatAbgaengerLoeschung(jetzt), leserID,
		"DSGVO-Löschung nach dem Abgang")
}

// loescheWennLoeschreif stellt die Frage, mit der ein nächtlicher Lauf seine Liste gelesen hat, für
// einen Leser ein zweites Mal und löscht ihn nur, wenn sie noch gilt. Die Frage sperrt die Zeile
// des Lesers zuerst und bis zum Löschen (Sperrreihenfolge Leser → Ausleihe → Exemplar); quelle ist
// die Tabelle oder Sicht, über die die Bedingung spricht.
func (a *LeserAbfragen) loescheWennLoeschreif(ctx context.Context, quelle string, bedingung Loeschbedingung, leserID, kontext string) (bool, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer db.Verwerfe(ctx, tx)

	argumente := append(bedingung.Args, leserID)
	var loeschreif int
	err = tx.QueryRow(ctx, fmt.Sprintf(`SELECT 1 FROM %s WHERE id = $%d AND %s FOR UPDATE`,
		quelle, len(argumente), bedingung.Where), argumente...).Scan(&loeschreif)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err = tilgeSpurenUndLoescheLeser(ctx, tx, leserID, "", kontext); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}
