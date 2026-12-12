package repository

// Die Spur, die ein gelöschtes verliehenes Buch hinterlässt.
//
// „Titel löschen" löscht auch gerade verliehene Exemplare. Das ist gewollt, aber es erzeugt eine
// Lage, in der ein Buch bei einem Kind zu Hause liegt und im Programm nicht mehr besteht. Bringt
// es das Kind zurück, findet der Scan nichts: keinen Titel, kein Exemplar, keine Ausleihe, keine
// Mahnung.
//
// Genau dagegen steht diese Datei. Bevor die Zeilen fallen, wird jede offene Ausleihe einzeln
// festgehalten: Barcode, Titel und Entleiher. Der Vorgang lässt sich damit nicht rückgängig
// machen, aber nachschlagen: Jemand kann im Protokoll sehen, wer das Buch hatte, und es von Hand
// klären. Ohne diese Spur wäre „alles gelöscht" dasselbe wie „spurlos verschwunden".

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// sqlEntleiherName ist der Name des Lesers l einer Ausleihe; „(unbekannt)" statt eines leeren
// Feldes, wenn die Zuordnung fehlt oder getilgt ist.
const sqlEntleiherName = `coalesce(nullif(trim(coalesce(l.vorname,'') || ' ' || coalesce(l.nachname,'')), ''), '(unbekannt)')`

// offeneAusleihe ist eine laufende Ausleihe, die eine Titel-Löschung mit abräumt.
type offeneAusleihe struct {
	AusleiheID string
	ExemplarID string
	Barcode    string
	Titel      string
	Entleiher  string
	SchuelerID *string // nil, wenn die Ausleihe keinem Leser mehr zugeordnet ist
	Seit       string
}

// loescheAusleihenMitSpur entfernt alle Ausleihen der Titel (die laufenden wie die
// abgeschlossenen, sonst hielte ihr ON DELETE RESTRICT das Exemplar fest) und liefert die
// laufenden als Spur zurück, aus demselben Befehl, der sie entfernt.
//
// Würden die laufenden Ausleihen vor der Transaktion gelesen und erst Befehle später gelöscht,
// fiele eine Ausleihe, die dazwischen zustande kommt, ohne Spur. DELETE … RETURNING schließt das
// Fenster ohne zusätzliche Sperre und ohne die Reihenfolge der Sperren Schüler → Ausleihe →
// Exemplar anzutasten, die eine vorgezogene Sperre des Exemplars gekippt hätte
// (docs/invarianten.md, Abschnitt 1; die Rückgabe hält erst die Ausleihe, dann stempelt sie das
// Exemplar).
//
// Schüler und Kollegium (Handapparat) stehen beide in leser, und ein Buch aus dem Handapparat ist
// genauso weg wie ein Schülerbuch. „(unbekannt)" statt eines leeren Feldes, damit die Zeile im
// Protokoll auch dann etwas aussagt, wenn die Befristung der Lesehistorie die Zuordnung schon
// getrennt hat.
func loescheAusleihenMitSpur(ctx context.Context, tx pgx.Tx, ids []string) ([]offeneAusleihe, error) {
	// Die schreibende CTE sieht sich selbst nicht; die äußere Abfrage liest nur Tabellen,
	// die dieser Befehl nicht anfasst (Exemplare fallen erst mit dem Titel).
	zeilen, err := tx.Query(ctx, `
		WITH weg AS (
			DELETE FROM ausleihen a
			WHERE a.exemplar_id IN (SELECT id FROM buecher_exemplare WHERE titel_id = ANY($1::uuid[]))
			RETURNING a.id, a.exemplar_id, a.schueler_id, a.ausgeliehen_am, a.rueckgabe_am
		)
		SELECT w.id, e.id, e.barcode_id, t.titel,
		       `+sqlEntleiherName+`,
		       w.schueler_id, to_char(w.ausgeliehen_am, 'YYYY-MM-DD')
		FROM weg w
		JOIN buecher_exemplare e ON w.exemplar_id = e.id
		JOIN buecher_titel t     ON e.titel_id = t.id
		LEFT JOIN leser l        ON w.schueler_id = l.id
		WHERE w.rueckgabe_am IS NULL
		ORDER BY e.barcode_id`, ids)
	if err != nil {
		return nil, fmt.Errorf("ausleihen konnten nicht gelöscht werden: %w", err)
	}
	defer zeilen.Close()

	var offene []offeneAusleihe
	for zeilen.Next() {
		var o offeneAusleihe
		if err := zeilen.Scan(&o.AusleiheID, &o.ExemplarID, &o.Barcode, &o.Titel, &o.Entleiher, &o.SchuelerID, &o.Seit); err != nil {
			return nil, fmt.Errorf("spur der laufenden ausleihen konnte nicht gelesen werden: %w", err)
		}
		offene = append(offene, o)
	}
	if err := zeilen.Err(); err != nil {
		return nil, fmt.Errorf("spur der laufenden ausleihen konnte nicht gelesen werden: %w", err)
	}
	return offene, nil
}

// protokolliereOffeneAusleihen schreibt je eine SYSTEM-Zeile ins Audit-Log. Läuft in der
// Transaktion der Löschung: Entweder beides oder nichts.
//
// datensatz_id ist das Exemplar — so sucht man später, wenn das Buch auf der Theke liegt
// und der Scan ins Leere geht. akteur 'SYSTEM' ohne bearbeiter_id: Wer gelöscht hat, steht am
// Eintrag des Titels (protokolliereTitelLoeschung), was dabei verschwand, steht hier.
func protokolliereOffeneAusleihen(ctx context.Context, tx pgx.Tx, offene []offeneAusleihe) error {
	for _, o := range offene {
		inhalt := map[string]any{
			"barcode_id":     o.Barcode,
			"titel":          o.Titel,
			"entleiher":      o.Entleiher,
			"ausgeliehen_am": o.Seit,
			"ausleihe_id":    o.AusleiheID,
			"action":         ProtokollAktionTitelMitAusleihe,
		}
		// schueler_id ist nicht nur Information, sondern der Schlüssel, an dem die
		// Lesehistorie-Befristung diese Zeile überhaupt findet: Ihr Prädikat verlangt
		// `details ? 'schueler_id'` (internal/repository/loeschfristen.go). Ohne ihn stünde der
		// Klarname 24 Monate hier (bis zur Audit-Aufbewahrung) statt 90 Tage wie jede
		// andere Ausleihspur — eine PII-Kopie, die länger lebt als das, was sie ersetzt.
		if o.SchuelerID != nil {
			inhalt["schueler_id"] = *o.SchuelerID
		}
		details, err := json.Marshal(inhalt)
		if err != nil {
			return fmt.Errorf("protokoll der laufenden ausleihe: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, kontext, details)
			VALUES ('ausleihen', 'DELETE', $1, 'SYSTEM', $2, $3::jsonb)`,
			o.ExemplarID,
			"Titel gelöscht, Buch war zu diesem Zeitpunkt verliehen",
			string(details)); err != nil {
			return fmt.Errorf("protokoll der laufenden ausleihe: %w", err)
		}
	}
	return nil
}

// offenerSchaden ist eine unbezahlte Forderung, die eine Titel-Löschung mit abräumt.
type offenerSchaden struct {
	ID         string
	ExemplarID string
	Barcode    string
	Titel      string
	Schuldner  string
	SchuelerID *string
	Betrag     string
	Grund      string
	Seit       string
}

// sperreAusleihenUndExemplare sperrt, was mit den Titeln fällt, in der Reihenfolge der Theke: erst
// die Ausleihen, dann die Exemplare. Eine Schadensmeldung im selben Augenblick ist danach durch, und
// loescheSchaedenMitSpur nimmt ihre Forderung mit; sonst hielte sie das Exemplar fest.
func sperreAusleihenUndExemplare(ctx context.Context, tx pgx.Tx, ids []string) error {
	if _, err := tx.Exec(ctx, `SELECT a.id FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
		WHERE e.titel_id = ANY($1::uuid[]) ORDER BY a.id FOR UPDATE OF a`, ids); err != nil {
		return fmt.Errorf("ausleihen sperren: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT id FROM buecher_exemplare
		WHERE titel_id = ANY($1::uuid[]) ORDER BY id FOR UPDATE`, ids); err != nil {
		return fmt.Errorf("exemplare sperren: %w", err)
	}
	return nil
}

// loescheSchaedenMitSpur entfernt alle Schadensfälle der Titel und liefert die unbezahlten, nicht
// stornierten als Spur zurück, aus demselben Befehl wie bei den Ausleihen.
//
// Warum das eine eigene Spur braucht: Das Löschen eines Titels räumt `schadensfaelle` ohne
// Rücksicht auf `ist_bezahlt` ab. Ein unbezahlter Schadensfall ist aber Geld, das ein Schüler
// der Schule schuldet, und er steuert sechs Entscheidungen: Anzeige des Kontos, Sperre der
// Löschung, Zusammenführen, Wächter der Abgänger, Bremse der Anonymisierung beim Abgleich mit der
// LUSD und die Bedingung der Löschung nach DSGVO. Mit dem Titel verschwände die Forderung samt
// allen sechs Wirkungen, und niemand könnte es später sehen.
func loescheSchaedenMitSpur(ctx context.Context, tx pgx.Tx, ids []string) ([]offenerSchaden, error) {
	if err := sperreAusleihenUndExemplare(ctx, tx, ids); err != nil {
		return nil, err
	}
	zeilen, err := tx.Query(ctx, `
		WITH weg AS (
			DELETE FROM schadensfaelle sf
			WHERE sf.exemplar_id IN (SELECT id FROM buecher_exemplare WHERE titel_id = ANY($1::uuid[]))
			RETURNING sf.id, sf.exemplar_id, sf.schueler_id, sf.betrag, sf.beschreibung,
			          sf.erstellt_am, sf.ist_bezahlt, sf.storniert_am
		)
		SELECT w.id, e.id, e.barcode_id, t.titel,
		       coalesce(nullif(trim(coalesce(l.vorname,'') || ' ' || coalesce(l.nachname,'')), ''),
		                '(unbekannt)'),
		       w.schueler_id, to_char(w.betrag, 'FM9999990.00'), w.beschreibung,
		       to_char(w.erstellt_am, 'YYYY-MM-DD')
		FROM weg w
		JOIN buecher_exemplare e ON w.exemplar_id = e.id
		JOIN buecher_titel t     ON e.titel_id = t.id
		LEFT JOIN leser l        ON w.schueler_id = l.id
		WHERE w.ist_bezahlt = false AND w.storniert_am IS NULL
		ORDER BY e.barcode_id`, ids)
	if err != nil {
		return nil, fmt.Errorf("schadensfälle konnten nicht gelöscht werden: %w", err)
	}
	defer zeilen.Close()
	var alle []offenerSchaden
	for zeilen.Next() {
		var o offenerSchaden
		if err := zeilen.Scan(&o.ID, &o.ExemplarID, &o.Barcode, &o.Titel, &o.Schuldner,
			&o.SchuelerID, &o.Betrag, &o.Grund, &o.Seit); err != nil {
			return nil, fmt.Errorf("spur der offenen schadensfälle konnte nicht gelesen werden: %w", err)
		}
		alle = append(alle, o)
	}
	if err := zeilen.Err(); err != nil {
		return nil, fmt.Errorf("spur der offenen schadensfälle konnte nicht gelesen werden: %w", err)
	}
	return alle, nil
}

// protokolliereOffeneSchaeden hält jede offene Forderung fest, bevor sie mit dem Titel
// fällt: Wer schuldet wie viel, wofür, seit wann. `schueler_id` ist nicht nur Information,
// sondern der Schlüssel, an dem die Tilgung die Zeile findet — beim Anonymisieren fallen
// schuldner und beschreibung (spurTilgungen). Anders als bei den offenen
// Ausleihen erreicht die Lesehistorie-Befristung diese Zeile nicht; sie arbeitet nur auf
// tabelle = 'ausleihen'.
func protokolliereOffeneSchaeden(ctx context.Context, tx pgx.Tx, offene []offenerSchaden) error {
	for _, o := range offene {
		inhalt := map[string]any{
			"schadensfall_id": o.ID,
			"barcode_id":      o.Barcode,
			"titel":           o.Titel,
			"schuldner":       o.Schuldner,
			"betrag":          o.Betrag,
			"beschreibung":    o.Grund,
			"erstellt_am":     o.Seit,
			"action":          ProtokollAktionTitelMitForderung,
		}
		if o.SchuelerID != nil {
			inhalt["schueler_id"] = *o.SchuelerID
		}
		details, err := json.Marshal(inhalt)
		if err != nil {
			return fmt.Errorf("protokoll der offenen forderung: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, kontext, details)
			VALUES ('schadensfaelle', 'DELETE', $1, 'SYSTEM', $2, $3::jsonb)`,
			o.ExemplarID,
			"Titel gelöscht, es stand noch eine unbezahlte Forderung offen",
			string(details)); err != nil {
			return fmt.Errorf("protokoll der offenen forderung: %w", err)
		}
	}
	return nil
}

// Die Merker der Spuren, die eine Titel-Löschung zu einer Person hinterlässt. Konstanten aus
// demselben Grund: Das Auskunftsblatt nennt den Vorgang über sie in Worten
// (internal/auskunft/blatt_protokoll.go), bei einem anderen Text stünde dort „DELETE (ausleihen)".
const (
	// ProtokollAktionTitelMitAusleihe: Der Titel ging, während ein Exemplar verliehen war.
	ProtokollAktionTitelMitAusleihe = "titel_geloescht_mit_offener_ausleihe"
	// ProtokollAktionTitelMitForderung: Der Titel ging, während eine Forderung offen stand.
	ProtokollAktionTitelMitForderung = "titel_geloescht_mit_offener_forderung"
	// ProtokollAktionTitelMitBezug: Der Titel ging, während eine Vormerkung oder Reservierung
	// wartete oder ein Klassensatz ihn führte (ProtokolliereWartendeBezuege).
	ProtokollAktionTitelMitBezug = "titel_geloescht_mit_offenem_bezug"
)

// protokolliereWasMitDenTitelnFiel schreibt fest, was das Löschen mitgenommen hat: unbezahlte
// Forderungen, Wartende und laufende Ausleihen, dann je Titel den Eintrag mit dem Bearbeiter und
// die Barcodes seiner Exemplare, wie beim Löschen eines einzelnen Titels.
func protokolliereWasMitDenTitelnFiel(ctx context.Context, tx pgx.Tx, schaeden []offenerSchaden, wartende []WartenderBezug, ausleihen []offeneAusleihe, titel []titelVorDemLoeschen, bearbeiterID string) error {
	if err := protokolliereOffeneSchaeden(ctx, tx, schaeden); err != nil {
		return err
	}
	if err := ProtokolliereWartendeBezuege(ctx, tx, wartende); err != nil {
		return err
	}
	if err := protokolliereOffeneAusleihen(ctx, tx, ausleihen); err != nil {
		return err
	}
	for _, vorher := range titel {
		if err := protokolliereTitelLoeschung(ctx, tx, vorher, bearbeiterID); err != nil {
			return err
		}
	}
	return nil
}
