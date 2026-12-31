package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// sqlWartenderDarfAbholen ist die Bedingung an den Schüler einer wartenden Vormerkung (Alias
// s), damit ihm ein Exemplar bereitgestellt wird: nicht gelöscht und nicht gesperrt. Sonst läge
// das Buch für jemanden im Abholfach, der es nicht holen kann, und die Nächsten gingen leer aus.
const sqlWartenderDarfAbholen = `s.deleted_at IS NULL AND s.ist_gesperrt = false AND COALESCE(s.is_manually_blocked, false) = false`

// bedieneNaechstenWartenden teilt ein frei gewordenes Exemplar dem nächsten wartenden Schüler
// desselben Titels zu, der abholen darf (neue Abholfrist ab jetzt, BestimmeAbholfrist), aber
// nur, wenn das Exemplar noch frei ist: nicht ausgeliehen, gesperrt, ausgesondert oder schon für
// jemanden bereitgelegt.
// Verschwindet eine Vormerkung, für die schon ein Exemplar bereitlag, bliebe der Nächste sonst
// für immer wartend, während das Buch im Regal steht. Das Exemplar verlässt dabei das Abholfach
// (stempleFreigabe).
//
// Der Stempel kommt zuerst: Er sperrt das Exemplar und wartet auf eine Ausleihe, die es gerade
// bucht. Die Zuteilung danach sieht sie und lässt das Buch aus; der Wartende ist mit der nächsten
// Rückgabe dran. Von der Schlange ist nur die Vormerkung gesperrt (FOR UPDATE OF v): Eine, die eine
// Rückgabe gerade bedient, wird übergangen; hält eine Ausleihe die Zeile des Schülers, bleibt er
// trotzdem an der Reihe. Liefert true, wenn jemand bedient wurde.
func bedieneNaechstenWartenden(ctx context.Context, db SpurenDatenbank, exemplarID, titelID string, jetzt time.Time) (bool, error) {
	if err := stempleFreigabe(ctx, db, exemplarID, jetzt); err != nil {
		return false, err
	}
	frist, err := BestimmeAbholfrist(ctx, db, jetzt)
	if err != nil {
		return false, err
	}
	tag, err := db.Exec(ctx, `
		UPDATE vormerkungen
		SET status = 'abholbereit', bereitgestellt_exemplar_id = $1,
		    bereitgestellt_bis = $3
		WHERE id = (
			SELECT v.id FROM vormerkungen v JOIN schueler s ON v.schueler_id = s.id
			WHERE v.titel_id = $2 AND v.status = 'wartend'
			  AND `+sqlWartenderDarfAbholen+`
			ORDER BY v.erstellt_am, v.id LIMIT 1
			FOR UPDATE OF v SKIP LOCKED
		)
		AND EXISTS (
			SELECT 1 FROM buecher_exemplare e
			WHERE e.id = $1 AND e.ist_ausleihbar = true AND e.ist_ausgesondert = false
			  AND NOT EXISTS (SELECT 1 FROM ausleihen a WHERE a.exemplar_id = $1 AND a.rueckgabe_am IS NULL)
			  AND NOT EXISTS (SELECT 1 FROM vormerkungen b
			                  WHERE b.bereitgestellt_exemplar_id = $1 AND b.status = 'abholbereit')
		)`, exemplarID, titelID, frist)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// RueckeNachMitExemplar teilt ein Exemplar aus dem Abholfach, das sein Schüler liegen ließ, dem
// nächsten Wartenden desselben Titels zu (bedieneNaechstenWartenden). fuer nennt ihn mit Klasse,
// wie die Theke ihn bei einer Rückgabe nennt; leer heißt: Niemand wartet, und das Exemplar gehört
// ins Regal. Gefragt wird zuerst, ob jemand wartet: Ohne Wartenden bleibt es bei einer Abfrage.
func RueckeNachMitExemplar(ctx context.Context, db SpurenDatenbank, exemplarID, titelID string, jetzt time.Time) (fuer string, err error) {
	fuer, wartet, err := bedieneWartendenMitNamen(ctx, db, exemplarID, titelID, jetzt)
	if err != nil || wartet {
		return fuer, err
	}
	return "", stempleFreigabe(ctx, db, exemplarID, jetzt)
}

// bedieneWartendenMitEingang teilt ein Exemplar, das ohne Rückgabe in den Bestand eingeht, dem
// nächsten Wartenden desselben Titels zu wie eine Rückgabe: aus dem Zulauf (BucheZulaufEin, ein
// bestellter Titel lässt sich vormerken), aus einer Sperre oder als Fund eines Verlusts
// (HoleExemplarZurueck, AendereExemplarStatus). fuer nennt ihn mit Klasse; leer heißt: Niemand
// wartet, und das Exemplar gehört ins Regal.
func bedieneWartendenMitEingang(ctx context.Context, db SpurenDatenbank, exemplarID, titelID string, jetzt time.Time) (fuer string, err error) {
	fuer, wartet, err := bedieneWartendenMitNamen(ctx, db, exemplarID, titelID, jetzt)
	if err != nil || fuer != "" || !wartet {
		return fuer, err
	}
	// Den Wartenden bedient gerade ein anderer Platz. Der Stempel davor (stempleFreigabe) sagt, das Exemplar
	// liege noch im Abholfach; dort war es nie.
	_, err = NimmAusDemAbholfach(ctx, db, exemplarID)
	return "", err
}

// bedieneWartendenMitNamen fragt, ob jemand auf den Titel wartet, teilt ihm dann das Exemplar zu
// und nennt ihn mit Klasse. wartet ist false, wenn niemand wartet; fuer bleibt leer, wenn
// niemand bedient wurde.
func bedieneWartendenMitNamen(ctx context.Context, db SpurenDatenbank, exemplarID, titelID string, jetzt time.Time) (fuer string, wartet bool, err error) {
	wartet, err = ersteZeile[bool](ctx, db, `SELECT EXISTS (
		SELECT 1 FROM vormerkungen v JOIN schueler s ON v.schueler_id = s.id
		WHERE v.titel_id = $1 AND v.status = 'wartend' AND `+sqlWartenderDarfAbholen+`)`, titelID)
	if err != nil || !wartet {
		return "", wartet, err
	}
	bedient, err := bedieneNaechstenWartenden(ctx, db, exemplarID, titelID, jetzt)
	if err != nil || !bedient {
		return "", true, err
	}
	fuer, err = ersteZeile[string](ctx, db, `SELECT s.vorname || ' ' || s.nachname
		       || CASE WHEN coalesce(s.klasse, '') <> '' THEN ', ' || s.klasse ELSE '' END
		FROM vormerkungen v JOIN schueler s ON v.schueler_id = s.id
		WHERE v.bereitgestellt_exemplar_id = $1 AND v.status = 'abholbereit'`, exemplarID)
	return fuer, true, err
}

// ersteZeile liest den einen Wert der ersten Zeile; eine leere Antwort ist pgx.ErrNoRows.
func ersteZeile[T any](ctx context.Context, db SpurenDatenbank, sql string, args ...any) (T, error) {
	zeilen, err := db.Query(ctx, sql, args...)
	if err != nil {
		var leer T
		return leer, err
	}
	return pgx.CollectOneRow(zeilen, pgx.RowTo[T])
}

// stempleFreigabe stempelt ein Exemplar, das im Abholfach frei wird, ohne verliehen zu werden: Es geht
// ins Regal oder an den Nächsten in der Warteschlange, eine Bewegung (docs/invarianten.md 1).
// Ohne den Stempel erwartete eine laufende Inventur es im Regal und buchte es als Verlust, wenn das
// Regal schon gezählt war (InventurBereich.bedingung).
//
// abholfach_freigegeben_am bekommt denselben Wert: Bis zur nächsten Bewegung liegt es noch dort
// (sqlExemplarNochImAbholfach).
func stempleFreigabe(ctx context.Context, db SpurenDatenbank, exemplarID string, jetzt time.Time) error {
	_, err := db.Exec(ctx, `UPDATE buecher_exemplare SET letzte_bewegung_am = `+sqlStempelVor(`$2`)+`,
			abholfach_freigegeben_am = `+sqlStempelVor(`$2`)+`
		WHERE id = $1`, exemplarID, jetzt)
	if err != nil {
		return fmt.Errorf("freigabe aus dem abholfach stempeln: %w", err)
	}
	return nil
}

// sperreAbholfach sperrt die Exemplare, die eine der Vormerkungen im Abholfach hat, bevor der
// Aufrufer die Vormerkungen anfasst. Die Abholung an der Theke sperrt erst das Exemplar, dann die
// Vormerkung; wer umgekehrt sperrt, verklemmt sich mit ihr. welche ist fester SQL-Text.
func sperreAbholfach(ctx context.Context, db SpurenDatenbank, welche string, args ...any) error {
	_, err := db.Exec(ctx, `SELECT FROM buecher_exemplare
		WHERE id IN (SELECT bereitgestellt_exemplar_id FROM vormerkungen WHERE `+welche+`)
		ORDER BY id FOR UPDATE`, args...)
	if err != nil {
		return fmt.Errorf("exemplare im abholfach sperren: %w", err)
	}
	return nil
}

// LoescheVormerkungenUndRueckeNach löscht alle Vormerkungen der genannten Schüler und lässt für
// jedes dabei frei werdende Exemplar die Warteschlange nachrücken. Zwei Anlässe: der Abgang, im
// LUSD-Import wie beim Schuljahreswechsel (wer die Schule verlässt, holt kein vorgemerktes Buch
// mehr ab), und die Tilgung der Spuren (die Notiz ist personenbezogen). Geliefert wird die Zahl
// der gelöschten Zeilen; der nächtliche Lauf weist sie als bereinigt aus.
//
// Erst löschen, dann bedienen: So ist der nächste Wartende nie ein Kind, dessen Vormerkung
// gerade fällt (der Lauf für Abgänger löscht Schüler, die nicht im Papierkorb liegen; sie kämen
// als wartend sonst selbst infrage).
//
// Die Abholfrist des Nachrückenden zählt ab jetzt: Die Tilgung ist ein Schritt der Liste
// spurTilgungen und hat keine eigene Uhr.
func LoescheVormerkungenUndRueckeNach(ctx context.Context, db SpurenDatenbank, schuelerIDs []string) (int64, error) {
	if err := sperreAbholfach(ctx, db, `schueler_id = ANY($1::uuid[])`, schuelerIDs); err != nil {
		return 0, err
	}
	rows, err := db.Query(ctx, `
		DELETE FROM vormerkungen WHERE schueler_id = ANY($1::uuid[])
		RETURNING bereitgestellt_exemplar_id, titel_id`, schuelerIDs)
	if err != nil {
		return 0, err
	}
	freigaben, err := sammleFreigaben(rows)
	if err != nil {
		return 0, err
	}
	// Erst nach dem Schließen von rows weiterschreiben; solange es offen ist, ist die
	// Verbindung belegt.
	return int64(len(freigaben)), rueckeNach(ctx, db, freigaben, time.Now())
}

// gibAbholfachFrei nimmt dem Leser, was für ihn im Abholfach liegt, und lässt den Nächsten
// nachrücken. Seine Vormerkung geht zurück auf wartend und behält ihren Platz in der Schlange.
// Gesperrt werden alle seine Vormerkungen: Eine, der eine Rückgabe gerade ein Exemplar zuteilt,
// sähe sonst noch wartend aus.
func gibAbholfachFrei(ctx context.Context, db SpurenDatenbank, leserID string) error {
	if err := sperreAbholfach(ctx, db, `schueler_id = $1`, leserID); err != nil {
		return err
	}
	rows, err := db.Query(ctx, `
		WITH seine AS (
			SELECT id, bereitgestellt_exemplar_id, titel_id FROM vormerkungen
			WHERE schueler_id = $1
			FOR UPDATE)
		UPDATE vormerkungen v
		SET status = 'wartend', bereitgestellt_exemplar_id = NULL, bereitgestellt_bis = NULL
		FROM seine WHERE v.id = seine.id
		RETURNING seine.bereitgestellt_exemplar_id, seine.titel_id`, leserID)
	if err != nil {
		return err
	}
	freigaben, err := sammleFreigaben(rows)
	if err != nil {
		return err
	}
	return rueckeNach(ctx, db, freigaben, time.Now())
}

// rueckeNach teilt jedes frei gewordene Exemplar dem Nächsten in der Warteschlange seines Titels
// zu (bedieneNaechstenWartenden). Eine Freigabe ohne Exemplar hatte nichts im Abholfach.
func rueckeNach(ctx context.Context, db SpurenDatenbank, freigaben []freigewordenesExemplar, jetzt time.Time) error {
	for _, f := range freigaben {
		if f.exemplarID == nil || f.titelID == nil {
			continue
		}
		if _, err := bedieneNaechstenWartenden(ctx, db, *f.exemplarID, *f.titelID, jetzt); err != nil {
			return fmt.Errorf("nächsten wartenden bedienen: %w", err)
		}
	}
	return nil
}

// loescheDoppelteVormerkungen sortiert beim Zusammenführen die doppelten Vormerkungen aus: sql
// ist ein DELETE … RETURNING mit Kennung, dem Exemplar im Abholfach und dem Titel. Geliefert
// werden die Kennungen für den Eintrag im Protokoll und die Freigaben; für sie rückt der Nächste
// nach (rueckeNach), sobald alle Vormerkungen umgehängt sind und jeder Wartende in der Schlange
// steht.
func loescheDoppelteVormerkungen(ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]string, []freigewordenesExemplar, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	ids := []string{}
	var freigaben []freigewordenesExemplar
	for rows.Next() {
		var id string
		var f freigewordenesExemplar
		if err := rows.Scan(&id, &f.exemplarID, &f.titelID); err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
		freigaben = append(freigaben, f)
	}
	return ids, freigaben, rows.Err()
}

// loescheErfuellteVormerkungenUndRueckeNach schließt das Zusammenführen zweier Leser oder Titel
// ab. Erst fällt jede Vormerkung, deren Leser jetzt ein Exemplar desselben Titels ausgeliehen hat:
// Sie ist erfüllt wie nach einer Ausleihe (FACHKONZEPT 4.1, Schutz). Dann rückt für jedes frei
// gewordene Exemplar der Nächste nach; in umgekehrter Reihenfolge bekäme ein Leser, dessen
// Vormerkung gleich fällt, das Buch. welche grenzt die Vormerkungen ein (Alias v) und ist fester
// SQL-Text; die Kennungen der gelöschten kommen für das Protokoll zu geloescht.
func loescheErfuellteVormerkungenUndRueckeNach(ctx context.Context, tx pgx.Tx, freigaben []freigewordenesExemplar,
	geloescht *[]string, welche string, args ...any) error {
	ids, frei, err := loescheDoppelteVormerkungen(ctx, tx, `
		DELETE FROM vormerkungen v
		WHERE `+welche+` AND EXISTS (
			SELECT 1 FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
			WHERE a.schueler_id = v.schueler_id AND e.titel_id = v.titel_id AND a.rueckgabe_am IS NULL)
		RETURNING v.id::text, CASE WHEN v.status = 'abholbereit' THEN v.bereitgestellt_exemplar_id::text END,
		          v.titel_id::text`, args...)
	if err != nil {
		return fmt.Errorf("erfüllte vormerkungen: %w", err)
	}
	*geloescht = append(*geloescht, ids...)
	return rueckeNach(ctx, tx, append(freigaben, frei...), time.Now())
}

// freigewordenesExemplar ist eine Vormerkung, die gerade verschwunden ist, samt dem
// Exemplar, das sie bereitliegen hatte. Ist exemplarID nil, hing kein Buch daran.
type freigewordenesExemplar struct {
	exemplarID *string
	titelID    *string
}

// sammleFreigaben liest das RETURNING einer Löschung von Vormerkungen ganz aus und schließt
// rows, damit die Verbindung danach wieder schreiben kann.
func sammleFreigaben(rows pgx.Rows) ([]freigewordenesExemplar, error) {
	defer rows.Close()
	var freigaben []freigewordenesExemplar
	for rows.Next() {
		var f freigewordenesExemplar
		if err := rows.Scan(&f.exemplarID, &f.titelID); err != nil {
			return nil, err
		}
		freigaben = append(freigaben, f)
	}
	return freigaben, rows.Err()
}

// zaehleAbholbereite zählt die Vormerkungen, für die eines der Exemplare im Abholfach liegt. Geht
// es aus dem Umlauf, setzt trg_exemplar_aus_dem_umlauf die Vormerkung zurück auf wartend
// (Migration 112). Wer vorher zählt, weiß, dass sich die Akte eines Wartenden ändert.
func zaehleAbholbereite(ctx context.Context, q Datenbank, exemplarIDs []string) (int, error) {
	var anzahl int
	err := q.QueryRow(ctx, `SELECT count(*) FROM vormerkungen
		WHERE status = 'abholbereit' AND bereitgestellt_exemplar_id = ANY($1::uuid[])`, exemplarIDs).Scan(&anzahl)
	return anzahl, err
}
