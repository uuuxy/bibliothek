package repository

import (
	"context"
	"errors"
	"fmt"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// ErrTitelNichtGefunden meldet einen Titel, den es unter der genannten Kennung nicht gibt.
var ErrTitelNichtGefunden = errors.New("titel nicht gefunden")

// ErrTitelInzwischenVerliehen meldet ein Exemplar, das zwischen der Rückfrage und dem Löschen
// ausgeliehen wurde. Gelöscht wird nur, was der Mensch gesehen und bestätigt hat.
var ErrTitelInzwischenVerliehen = errors.New("exemplar inzwischen verliehen")

// TitelLoeschauftrag sagt, was beim Löschen von Titeln gilt.
type TitelLoeschauftrag struct {
	TitelIDs []string
	// Grund gilt für jedes Exemplar, das mit dem Löschen aus dem Bestand geht
	// (IstAussonderungsgrund); ein schon ausgesondertes behält seinen.
	Grund string
	// Verliehene sind die verliehenen Exemplare, die der Mensch zum Mitlöschen bestätigt hat.
	Verliehene   []string
	BearbeiterID string
}

// TitelLoeschergebnis nennt die Titel, die gelöscht sind, und die, die bleiben.
type TitelLoeschergebnis struct {
	Geloescht []string `json:"geloescht"`
	// Geblieben sind Titel mit einem verliehenen Exemplar, das nicht bestätigt war. Ihre
	// Exemplare im Haus sind mit dem Grund ausgesondert; der Titel bleibt, bis die verliehenen
	// zurück sind.
	Geblieben []string `json:"geblieben"`
	// LaufendeAusleihen zählt die laufenden Ausleihen, die mit den Titeln fielen.
	LaufendeAusleihen int `json:"-"`
	// Vormerkungen zählt die Vormerkungen, deren Akte sich ändert: alle auf den Titeln, die gehen,
	// und die abholbereiten auf denen, die bleiben, weil ihr Exemplar im Haus ausgesondert wird.
	Vormerkungen int `json:"-"`
}

// HatAktenGeaendert sagt, ob Akten an den übrigen Plätzen einen alten Stand zeigen: Mit den Titeln
// fielen laufende Ausleihen oder Vormerkungen, oder ein Buch im Abholfach wurde ausgesondert.
func (e TitelLoeschergebnis) HatAktenGeaendert() bool {
	return e.LaufendeAusleihen > 0 || e.Vormerkungen > 0
}

// LoescheTitel löscht Titel samt allem, was an ihnen hängt: Schadensfälle, Ausleihen, Exemplare,
// Vormerkungen und Reservierungen. Alles läuft in einer Transaktion; ohne sie hinterließe ein
// Absturz zwischen zwei Schritten Forderungen und Ausleihen gelöscht, Titel und Exemplare aber
// erhalten. Es ist der einzige Weg, auf dem ein Titel mit seinen Exemplaren geht.
//
// Ein verliehenes Exemplar fällt nur, wenn der Mensch es bestätigt hat. Dann liegt das Buch bei
// jemandem zu Hause, und das Programm vergisst es; deshalb steht jede dabei abgeräumte Ausleihe
// einzeln im Protokoll (protokolliereOffeneAusleihen), damit die Rückgabe nachzuschlagen bleibt.
// Der Barcode wird frei, neu vergeben wird er nicht (barcode_seq zählt nur vorwärts). Fehlt die
// Bestätigung für ein verliehenes Exemplar, bleibt sein Titel, und nur seine Exemplare im Haus
// werden mit dem Grund ausgesondert. Jedes Exemplar aus dem Bestand behält seine Zeile in den
// Bestandsbüchern (loescheExemplareMitBuchzeile).
func (a *TitelAbfragen) LoescheTitel(ctx context.Context, auftrag TitelLoeschauftrag) (TitelLoeschergebnis, error) {
	ergebnis := TitelLoeschergebnis{Geloescht: []string{}, Geblieben: []string{}}
	if len(auftrag.TitelIDs) == 0 {
		return ergebnis, nil
	}
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return ergebnis, fmt.Errorf("löschen konnte nicht begonnen werden: %w", err)
	}
	defer db.Verwerfe(ctx, tx)
	// Als erstes die Sperre der Auflagen: Sie kommt vor jeder Zeilensperre, auch vor der des
	// Aussonderns (ladeWerkeDerTitel nimmt sie beim Löschen der Titel noch einmal).
	if err := nimmAuflagenSperre(ctx, tx); err != nil {
		return ergebnis, err
	}
	// Angaben und Exemplare der Titel, bevor die Zeilen fallen, in der Transaktion: Was ein Lesen
	// davor sähe, wäre nicht zwingend das, was fällt.
	titel, err := leseTitelFuersProtokoll(ctx, tx, auftrag.TitelIDs)
	if err != nil {
		return ergebnis, err
	}
	if len(titel) == 0 {
		return ergebnis, ErrTitelNichtGefunden
	}
	ganz, bleiben, err := teileNachBestaetigung(ctx, tx, titel, auftrag.Verliehene)
	if err != nil {
		return ergebnis, err
	}
	ausDemAbholfach, err := sondereExemplareImHausAus(ctx, tx, kennungenDer(bleiben), auftrag.Grund, auftrag.BearbeiterID)
	if err != nil {
		return ergebnis, err
	}
	cover, laufende, gefallen, err := loescheGanzeTitel(ctx, tx, ganz, auftrag)
	if err != nil {
		return ergebnis, err
	}
	if err := tx.Commit(ctx); err != nil {
		return ergebnis, fmt.Errorf("löschen konnte nicht abgeschlossen werden: %w", err)
	}
	// Erst nach dem Commit: Die Cover-Dateien kommen nicht zurück, wenn das Löschen in der
	// Datenbank doch scheitert.
	loescheCoverDateien(cover)
	ergebnis.Geloescht = kennungenDer(ganz)
	ergebnis.Geblieben = kennungenDer(bleiben)
	ergebnis.LaufendeAusleihen = laufende
	ergebnis.Vormerkungen = gefallen + ausDemAbholfach
	return ergebnis, nil
}

// teileNachBestaetigung trennt die Titel, die ganz gehen, von denen, die bleiben: Ein Titel
// bleibt, solange eines seiner verliehenen Exemplare nicht bestätigt ist.
func teileNachBestaetigung(ctx context.Context, tx pgx.Tx, titel []titelVorDemLoeschen, bestaetigt []string) (ganz, bleiben []titelVorDemLoeschen, err error) {
	zeilen, err := tx.Query(ctx, `
		SELECT e.titel_id::text, e.id::text FROM buecher_exemplare e
		WHERE e.titel_id = ANY($1::uuid[]) AND `+sqlIstVerliehen, kennungenDer(titel))
	if err != nil {
		return nil, nil, fmt.Errorf("verliehene exemplare lesen: %w", err)
	}
	defer zeilen.Close()
	ja := make(map[string]bool, len(bestaetigt))
	for _, id := range bestaetigt {
		ja[id] = true
	}
	offen := map[string]bool{}
	for zeilen.Next() {
		var titelID, exemplarID string
		if err := zeilen.Scan(&titelID, &exemplarID); err != nil {
			return nil, nil, fmt.Errorf("verliehene exemplare lesen: %w", zeileUnlesbar(err))
		}
		if !ja[exemplarID] {
			offen[titelID] = true
		}
	}
	// Bräche die Iteration ab, sähe ein Titel mit verliehenem Exemplar aus wie einer ohne.
	if err := zeilen.Err(); err != nil {
		return nil, nil, fmt.Errorf("verliehene exemplare lesen: %w", err)
	}
	for _, t := range titel {
		if offen[t.id] {
			bleiben = append(bleiben, t)
		} else {
			ganz = append(ganz, t)
		}
	}
	return ganz, bleiben, nil
}

// sondereExemplareImHausAus sondert die Exemplare im Haus der Titel aus, die bleiben, mit dem
// Grund des Auftrags und dem Eintrag dazu. Ein Exemplar, das inzwischen verliehen wurde, bleibt
// unberührt (sqlIstImHaus). Geliefert wird, wie viele Vormerkungen es aus dem Abholfach nahm:
// Deren Exemplar liegt im Haus, und trg_exemplar_aus_dem_umlauf setzt sie zurück auf wartend.
func sondereExemplareImHausAus(ctx context.Context, tx pgx.Tx, titelIDs []string, grund, bearbeiterID string) (int, error) {
	if len(titelIDs) == 0 {
		return 0, nil
	}
	if err := sperreExemplareDerTitel(ctx, tx, titelIDs); err != nil {
		return 0, err
	}
	// Erst nach der Sperre gezählt: Eine Rückgabe, die eines der Exemplare gerade einem
	// Wartenden zuteilt, ist dann durch, und keine legt mehr eines ins Fach.
	var ausDemAbholfach int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM vormerkungen
		WHERE titel_id = ANY($1::uuid[]) AND status = 'abholbereit'`, titelIDs).Scan(&ausDemAbholfach); err != nil {
		return 0, fmt.Errorf("abholbereite vormerkungen zählen: %w", err)
	}
	zeilen, err := tx.Query(ctx, `
		UPDATE buecher_exemplare e SET `+sqlSetzeAusgesondert+`
		WHERE e.titel_id = ANY($1::uuid[]) AND `+sqlIstImHaus+`
		RETURNING e.id::text`, titelIDs, grund)
	if err != nil {
		return 0, fmt.Errorf("exemplare im haus aussondern: %w", err)
	}
	var ids []string
	for zeilen.Next() {
		var id string
		if err := zeilen.Scan(&id); err != nil {
			zeilen.Close()
			return 0, fmt.Errorf("exemplare im haus aussondern: %w", zeileUnlesbar(err))
		}
		ids = append(ids, id)
	}
	zeilen.Close()
	if err := zeilen.Err(); err != nil {
		return 0, fmt.Errorf("exemplare im haus aussondern: %w", err)
	}
	if err := protokolliereAussonderung(ctx, tx, ids, bearbeiterID, AussonderungsWegTitelLoeschen, nil); err != nil {
		return 0, err
	}
	return ausDemAbholfach, nil
}

// loescheGanzeTitel löscht die Titel, deren verliehene Exemplare bestätigt sind, und liefert die
// lokalen Cover, die nach dem Commit von der Platte gehen, und die Zahl der laufenden Ausleihen und
// der Vormerkungen, die dabei fielen.
func loescheGanzeTitel(ctx context.Context, tx pgx.Tx, titel []titelVorDemLoeschen, auftrag TitelLoeschauftrag) (cover []string, laufende, vormerkungen int, err error) {
	if len(titel) == 0 {
		return nil, 0, 0, nil
	}
	ids := kennungenDer(titel)
	// Bücher in mehreren Auflagen: Ihre Werke müssen danach noch stimmen.
	werke, err := ladeWerkeDerTitel(ctx, tx, ids)
	if err != nil {
		return nil, 0, 0, err
	}
	// Vormerkungen, Reservierungen und Zuordnungen von Klassensätzen fallen über ON DELETE CASCADE
	// mit dem Titel; die DDL sagt das, der Code soll es auch sagen. Vorher lesen, danach ist es
	// weg.
	wartende, err := ladeWartendeBezuege(ctx, tx, ids)
	if err != nil {
		return nil, 0, 0, err
	}
	// Die Titel sind gesperrt (leseTitelFuersProtokoll): Es kommt keine Vormerkung mehr dazu, und
	// die gelesenen sind die, die fallen.
	for _, b := range wartende {
		if b.Tabelle == "vormerkungen" {
			vormerkungen++
		}
	}
	cover, err = ladeLokaleCoverNurDieserTitel(ctx, tx, ids)
	if err != nil {
		return nil, 0, 0, err
	}
	// Die Reihenfolge Schadensfall, Ausleihe, Exemplar, Titel erzwingen die RESTRICT-FKs. Die
	// beiden ersten Löschbefehle liefern ihre Spur gleich mit (RETURNING): die unbezahlten
	// Forderungen und die laufenden Ausleihen, genau die Zeilen, die fallen.
	offeneSchaeden, err := loescheSchaedenMitSpur(ctx, tx, ids)
	if err != nil {
		return nil, 0, 0, err
	}
	offene, err := loescheAusleihenMitSpur(ctx, tx, ids)
	if err != nil {
		return nil, 0, 0, err
	}
	if err := pruefeVerlieheneBestaetigt(offene, auftrag.Verliehene); err != nil {
		return nil, 0, 0, err
	}
	// Die Exemplare vor ihren Titeln: Über den CASCADE des Titels fielen sie ohne ihre Zeile in
	// den Bestandsbüchern.
	if _, err := loescheExemplareMitBuchzeile(ctx, tx, exemplareNachTitel, ids, auftrag.Grund); err != nil {
		return nil, 0, 0, err
	}
	geloescht, err := tx.Exec(ctx, `DELETE FROM buecher_titel WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("bücher konnten nicht gelöscht werden: %w", err)
	}
	if geloescht.RowsAffected() == 0 {
		return nil, 0, 0, ErrTitelNichtGefunden
	}
	if err := raeumeWerkeAuf(ctx, tx, werke); err != nil {
		return nil, 0, 0, err
	}
	// In derselben Transaktion: entweder die Löschung und ihre Spur oder keins von beidem.
	if err := protokolliereWasMitDenTitelnFiel(ctx, tx, offeneSchaeden, wartende, offene, titel, auftrag.BearbeiterID); err != nil {
		return nil, 0, 0, err
	}
	return cover, len(offene), vormerkungen, nil
}

// pruefeVerlieheneBestaetigt lehnt ab, wenn das Löschen eine laufende Ausleihe abräumen würde,
// deren Exemplar der Mensch nicht bestätigt hat: Es wurde nach der Rückfrage ausgeliehen.
func pruefeVerlieheneBestaetigt(offene []offeneAusleihe, bestaetigt []string) error {
	ja := make(map[string]bool, len(bestaetigt))
	for _, id := range bestaetigt {
		ja[id] = true
	}
	for _, o := range offene {
		if !ja[o.ExemplarID] {
			return ErrTitelInzwischenVerliehen
		}
	}
	return nil
}

// kennungenDer liefert die Kennungen der Titel in ihrer Reihenfolge.
func kennungenDer(titel []titelVorDemLoeschen) []string {
	ids := make([]string, 0, len(titel))
	for _, t := range titel {
		ids = append(ids, t.id)
	}
	return ids
}
