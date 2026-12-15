package repository

// nachtlauf.go — die Anweisungen der nächtlichen Löschroutinen (internal/jobs/). Wo eine Frist aus
// loeschfristen.go gilt, setzt die Funktion deren Bedingung selbst ein, mit der Kulanz des
// Laufs: Der Wächter in loeschrueckstand.go zählt mit derselben Bedingung, und kein Aufrufer
// kann einer Tabelle eine fremde Bedingung reichen.

import (
	"context"
	"time"
)

// AnonymisiereBearbeiterAlterAusleihen nimmt Ausleihen, die praedikatBearbeiterKennung trifft,
// die Kennungen der Bearbeiter von Ausgabe und Rückgabe, und liefert die Zahl der Zeilen.
func AnonymisiereBearbeiterAlterAusleihen(ctx context.Context, db Datenbank) (int64, error) {
	bedingung := praedikatBearbeiterKennung(KulanzJob)
	tag, err := db.Exec(ctx, `
		UPDATE ausleihen
		SET bearbeiter_id = NULL,
		    rueckgabe_bearbeiter_id = NULL
		WHERE `+bedingung.Where, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// sqlAnonymisierung sind die Zuweisungen, die einen Schüler unkenntlich machen, und das Setzen
// von anonymized_at. barcode_id und block_reason bekommen feste Ersatzwerte: Ein Schüler braucht
// eine Ausweisnummer, die unter den Lesern einmalig ist, ein gesperrter einen Grund, und ein
// alter Freitext könnte selbst eine Person nennen. Der nächtliche Lauf und der Abgleich mit der
// LUSD schreiben beide diese eine Liste; eine Spalte, die eine Person erkennbar macht, gehört
// hierher.
const sqlAnonymisierung = `vorname = left(md5(random()::text), 8),
		    nachname = 'Anonym',
		    klasse = '',
		    barcode_id = 'ANON-' || id::text,
		    geburtsdatum = NULL,
		    schul_eintritt_am = NULL,
		    lusd_id = NULL,
		    strasse = NULL,
		    hausnummer = NULL,
		    plz = NULL,
		    ort = NULL,
		    eltern_email = NULL,
		    telefon = NULL,
		    bemerkung = NULL,
		    altdaten = NULL,
		    block_reason = 'Anonymisiert (DSGVO)',
		    anonymized_at = NOW(),
		    aktualisiert_am = NOW()`

// AnonymisiereSchueler macht jeden Schüler unkenntlich, den PraedikatAnonymisierung trifft
// (sqlAnonymisierung).
func AnonymisiereSchueler(ctx context.Context, db Datenbank, karenzTage int) (int64, error) {
	bedingung := PraedikatAnonymisierung(karenzTage, KulanzJob)
	tag, err := db.Exec(ctx, `
		UPDATE schueler
		SET `+sqlAnonymisierung+`
		WHERE `+bedingung.Where, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// LoescheFotosAnonymisierterSchueler entfernt die Passfotos aller anonymisierten Schüler. Die
// Anweisung fragt nach anonymized_at und nicht nach dem Lauf dieser Nacht: So fällt auch ein
// Foto, dessen Löschen in einer früheren Nacht gescheitert ist.
func LoescheFotosAnonymisierterSchueler(ctx context.Context, db Datenbank) error {
	_, err := db.Exec(ctx,
		"DELETE FROM schueler_fotos WHERE schueler_id IN (SELECT id FROM schueler WHERE anonymized_at IS NOT NULL)",
	)
	return err
}

// LadeAnonymisierteSchuelerIDs nennt die Kennungen aller anonymisierten Schüler; für sie tilgt
// der Nachtlauf die Spuren in den Nebentabellen (SpurTilgungen).
func LadeAnonymisierteSchuelerIDs(ctx context.Context, db Datenbank) ([]string, error) {
	return ladeKennungen(ctx, db, `SELECT id::text FROM schueler WHERE anonymized_at IS NOT NULL`)
}

// ladeKennungen liest eine Spalte von Kennungen ganz und schließt die Zeilen, bevor der
// Aufrufer weitere Anweisungen schickt.
func ladeKennungen(ctx context.Context, db Datenbank, query string, args ...any) ([]string, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// LoeschreiferAbgaenger ist ein Abgänger, den praedikatAbgaengerLoeschung zur endgültigen
// Löschung freigibt.
type LoeschreiferAbgaenger struct {
	ID            string
	Vorname       string
	Nachname      string
	Klasse        string
	BarcodeID     string
	AbgaengerJahr int
}

// LadeLoeschreifeAbgaenger liest die Abgänger, die zum Zeitpunkt jetzt endgültig gelöscht werden
// dürfen. Die Zeilen sind gelesen und geschlossen, bevor der Aufrufer je Abgänger eine eigene
// Transaktion öffnet.
func LadeLoeschreifeAbgaenger(ctx context.Context, db Datenbank, jetzt time.Time) ([]LoeschreiferAbgaenger, error) {
	bedingung := praedikatAbgaengerLoeschung(jetzt)
	query := `
		SELECT id, vorname, nachname, klasse, barcode_id, abgaenger_jahr
		FROM schueler
		WHERE ` + bedingung.Where
	rows, err := db.Query(ctx, query, bedingung.Args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var abgaenger []LoeschreiferAbgaenger
	for rows.Next() {
		var a LoeschreiferAbgaenger
		if err := rows.Scan(&a.ID, &a.Vorname, &a.Nachname, &a.Klasse, &a.BarcodeID, &a.AbgaengerJahr); err != nil {
			return nil, err
		}
		abgaenger = append(abgaenger, a)
	}
	return abgaenger, rows.Err()
}

// LadeLoeschreifeImPapierkorb nennt die Kennungen der Leser, die praedikatPapierkorbLoeschung
// zur endgültigen Löschung freigibt.
func LadeLoeschreifeImPapierkorb(ctx context.Context, db Datenbank) ([]string, error) {
	bedingung := praedikatPapierkorbLoeschung(KulanzJob)
	return ladeKennungen(ctx, db, `SELECT id::text FROM leser WHERE `+bedingung.Where, bedingung.Args...)
}

// TrenneAusleihenVomLeser nimmt abgeschlossenen Ausleihen den Leser und die Notiz einer Suche
// (Migration 205), wenn die Rückgabe länger als tage zurückliegt; land wählt die Bücher des Landes
// oder alles andere. Eine Frist von 0 schaltet die Befristung ab: Die Anweisung läuft dann nicht.
func TrenneAusleihenVomLeser(ctx context.Context, db Datenbank, land bool, tage int) (int64, error) {
	if tage <= 0 {
		return 0, nil
	}
	bedingung := praedikatLesehistorieAusleihen(land, tage, KulanzJob)
	query := `
		UPDATE ausleihen a
		SET schueler_id = NULL, gesucht_grund = NULL
		WHERE ` + bedingung.Where
	tag, err := db.Exec(ctx, query, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// TilgeLeserImAusleihProtokoll nimmt den Protokolleinträgen zu Ausleihe und Rückgabe nach
// derselben Frist die Kennung und den Namen des Lesers, dazu die Notiz einer Suche. Bliebe eines
// davon stehen, trüge das Protokoll die Lesehistorie weiter, die der Ausleihe genommen ist. Eine
// Frist von 0 schaltet die Befristung ab.
func TilgeLeserImAusleihProtokoll(ctx context.Context, db Datenbank, land bool, tage int) (int64, error) {
	if tage <= 0 {
		return 0, nil
	}
	bedingung := praedikatLesehistorieProtokoll(land, tage, KulanzJob)
	query := `
		UPDATE audit_log al
		SET details = al.details - 'schueler_id' - 'entleiher' - 'grund'
		WHERE ` + bedingung.Where
	tag, err := db.Exec(ctx, query, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// TilgeLeserInVormerkSpuren nimmt der Spur einer Vormerkung, die mit ihrem Titel gelöscht
// wurde, Kennung und Name des Lesers; die Zeile bleibt mit Titel, Zeitpunkt und Anlass. Eine
// Frist von 0 schaltet die Befristung ab.
func TilgeLeserInVormerkSpuren(ctx context.Context, db Datenbank, tage int) (int64, error) {
	if tage <= 0 {
		return 0, nil
	}
	bedingung := praedikatLesehistorieVormerkspur(tage, KulanzJob)
	query := `
		UPDATE audit_log al
		SET details = al.details - 'schueler_id' - 'betrifft'
		WHERE ` + bedingung.Where
	tag, err := db.Exec(ctx, query, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// LoescheErledigteAnliegen löscht Anliegen aus dem Portal des Kollegiums, die länger als tage
// erledigt sind. Eine Frist von 0 schaltet die Befristung ab.
func LoescheErledigteAnliegen(ctx context.Context, db Datenbank, tage int) (int64, error) {
	if tage <= 0 {
		return 0, nil
	}
	bedingung := praedikatAnliegen(tage, KulanzJob)
	tag, err := db.Exec(ctx, `DELETE FROM lehrer_anliegen WHERE `+bedingung.Where, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// LoescheErledigteKlassensatzReservierungen löscht Reservierungen eines Klassensatzes, die
// länger als tage erledigt sind. Eine Frist von 0 schaltet die Befristung ab.
func LoescheErledigteKlassensatzReservierungen(ctx context.Context, db Datenbank, tage int) (int64, error) {
	if tage <= 0 {
		return 0, nil
	}
	bedingung := praedikatKlassensatzReservierungen(tage, KulanzJob)
	tag, err := db.Exec(ctx, `DELETE FROM klassensatz_reservierungen WHERE `+bedingung.Where, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// LoescheQuittierteNachbuchMeldungen löscht Meldungen des Nachbuchens, die länger als tage
// quittiert sind.
func LoescheQuittierteNachbuchMeldungen(ctx context.Context, db Datenbank, tage int) (int64, error) {
	bedingung := praedikatNachbuchMeldungen(tage, KulanzJob)
	tag, err := db.Exec(ctx, `DELETE FROM nachbuch_meldungen WHERE `+bedingung.Where, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// LoescheAltesProtokoll löscht aus dem Protokoll der Datensätze, was älter ist als monate.
func LoescheAltesProtokoll(ctx context.Context, db Datenbank, monate int) (int64, error) {
	bedingung := praedikatProtokoll(monate, KulanzJob)
	tag, err := db.Exec(ctx, `DELETE FROM audit_log WHERE `+bedingung.Where, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// LoescheAltesVerwaltungsProtokoll löscht aus dem Protokoll der Verwaltung, was älter ist als monate.
func LoescheAltesVerwaltungsProtokoll(ctx context.Context, db Datenbank, monate int) (int64, error) {
	bedingung := praedikatVerwaltungsProtokoll(monate, KulanzJob)
	tag, err := db.Exec(ctx, `DELETE FROM audit_logs WHERE `+bedingung.Where, bedingung.Args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
