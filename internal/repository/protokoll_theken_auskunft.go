package repository

// Die Abfragen der Theken-Auskunft (internal/api/system/theken_auskunft.go): der eine Leseweg in
// die Details des Protokolls, an einen Zweck gebunden. Es sind Funktionen über Datenbank und
// keine Methoden an ProtokollAbfragen: Die Schnittstelle trägt die Schreibwege, und für das
// Lesen müsste sonst jede Attrappe wachsen.

import (
	"context"
	"time"

	"bibliothek/internal/pkg/altetikett"
)

// ThekenExemplarZeile ist ein Exemplar, das ein Barcode heute oder früher bezeichnete. Status
// ist „im_bestand", „bestellt" (die Nummer klebt schon, im Bestand ist es noch nicht; dieselbe
// Grenze wie SQLExemplarImBestand), „ausgesondert" oder „geloescht"; im letzten Fall gibt es die
// Zeile in buecher_exemplare nicht mehr, nur ihre Spur im Protokoll.
type ThekenExemplarZeile struct {
	ExemplarID string
	Barcode    string
	Titel      string
	Status     string
}

// ThekenEreignisZeile ist ein Eintrag zu Ausleihe oder Rückgabe mit den Namen der Beteiligten.
// Ein leerer Name heißt: Der Personenbezug ist getilgt oder die Person gelöscht; wie das zu
// lesen ist, entscheidet die Tür.
//
// LeserName und LeserArt nennen den Entleiher aus details->>'schueler_id', Schüler wie
// Kollegium. KontoName füllen nur alte Einträge, die einen Kollegen als Konto unter benutzer_id
// trugen; heute schreibt das kein Rufer mehr.
type ThekenEreignisZeile struct {
	Zeitpunkt      time.Time
	Aktion         string
	LeserName      string
	LeserKlasse    string
	LeserArt       string // Art des Lesers (chk_leser_art); leer ohne Treffer
	KontoName      string
	BearbeiterName string
}

// FindeThekenExemplare nennt die Exemplare zu einem Barcode: zuerst den Bestand (auch ein
// ausgesondertes Exemplar trägt seinen Barcode noch, und ein altes LMF-Etikett führt zu seinem
// Exemplar wie bei FindeExemplar), dann aus dem Protokoll die Exemplare, deren Zeile es nicht
// mehr gibt, auch über ihr altes LMF-Etikett (ProtokollDetailLMFBarcode); der jüngste Eintrag
// nennt den Titel. Ein Barcode kann
// mehrfach treffen: Nach dem endgültigen Löschen ist die Nummer frei und kann an einem neuen
// Exemplar kleben.
func FindeThekenExemplare(ctx context.Context, db Datenbank, barcode string) ([]ThekenExemplarZeile, error) {
	return findeThekenExemplareImBereich(ctx, db, barcode, barcode, func(string) bool { return true })
}

// FindeThekenExemplareMitAufdruck nennt die Exemplare, auf deren Etikett aus der bisherigen
// Bibliothekssoftware diese Nummer gedruckt ist, auch die gelöschten.
func FindeThekenExemplareMitAufdruck(ctx context.Context, db Datenbank, nummer string) ([]ThekenExemplarZeile, error) {
	von, bis, ok := altetikett.Bereich(nummer)
	if !ok {
		return nil, nil
	}
	return findeThekenExemplareImBereich(ctx, db, von, bis, func(barcode string) bool { return altetikett.Aufdruck(barcode) == nummer })
}

// findeThekenExemplareImBereich nennt höchstens zwanzig Exemplare zwischen von und bis, deren Barcode passt.
func findeThekenExemplareImBereich(ctx context.Context, db Datenbank, von, bis string, passt func(barcode string) bool) ([]ThekenExemplarZeile, error) {
	const q = `
		SELECT e.id::text, e.barcode_id, t.titel,
		       CASE WHEN e.ist_ausgesondert THEN 'ausgesondert'
		            WHEN NOT (` + SQLExemplarImBestand + `) THEN 'bestellt' ELSE 'im_bestand' END
		FROM buecher_exemplare e
		JOIN buecher_titel t ON t.id = e.titel_id
		WHERE e.barcode_id BETWEEN $1 AND $2 OR e.lmf_barcode BETWEEN $1 AND $2
		UNION ALL
		SELECT * FROM (
			SELECT DISTINCT ON (l.datensatz_id)
			       l.datensatz_id::text, COALESCE(l.details->>'barcode_id', ''), COALESCE(l.details->>'titel', ''), 'geloescht'
			FROM audit_log l
			WHERE l.tabelle = 'buecher_exemplare'
			  AND (l.details->>'barcode_id' BETWEEN $1 AND $2 OR l.details->>'lmf_barcode' BETWEEN $1 AND $2)
			  AND NOT EXISTS (SELECT 1 FROM buecher_exemplare e2 WHERE e2.id = l.datensatz_id)
			ORDER BY l.datensatz_id, l.timestamp DESC
		) geloeschte`
	rows, err := db.Query(ctx, q, von, bis)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	zeilen := []ThekenExemplarZeile{}
	for rows.Next() {
		var z ThekenExemplarZeile
		if err := rows.Scan(&z.ExemplarID, &z.Barcode, &z.Titel, &z.Status); err != nil {
			return nil, err
		}
		if passt(z.Barcode) && len(zeilen) < 20 {
			zeilen = append(zeilen, z)
		}
	}
	return zeilen, rows.Err()
}

// FindeThekenEreignisse liefert Ausleihen und Rückgaben der Exemplare, die jüngsten zuerst, und
// löst die Personen zu Namen auf. Ein Exemplar, das es noch gibt, führt jede seiner Ausleihen in
// ausleihen, auch die aus der bisherigen Bibliothekssoftware übernommenen, die das Protokoll nicht
// kennt. Ein gelöschtes hat dort keine mehr, denn sie fallen vor ihm (ON DELETE RESTRICT); seine
// Vorgänge stehen nur im Protokoll. Je Exemplar gilt so eine Quelle, und kein Vorgang steht
// doppelt. LEFT JOIN, damit ein getilgter Bezug oder eine gelöschte Person den Vorgang nicht
// verschluckt; limit kappt die Liste.
func FindeThekenEreignisse(ctx context.Context, db Datenbank, exemplarIDs []string, limit int) ([]ThekenEreignisZeile, error) {
	const q = `
		SELECT v.zeitpunkt, v.aktion,
		       COALESCE(TRIM(sch.vorname || ' ' || sch.nachname), ''),
		       COALESCE(sch.klasse, ''),
		       COALESCE(sch.art, ''),
		       COALESCE(TRIM(lk.vorname || ' ' || lk.nachname), ''),
		       COALESCE(TRIM(bb.vorname || ' ' || bb.nachname), '')
		FROM (
			SELECT a.ausgeliehen_am AS zeitpunkt, 'CHECKOUT'::text AS aktion, a.ausgeliehen_am AS beginn,
			       a.schueler_id::text AS leser_id, NULL::text AS konto_id, a.bearbeiter_id, a.id::text AS schluessel
			FROM ausleihen a
			WHERE a.exemplar_id = ANY($1::uuid[])
			UNION ALL
			SELECT a.rueckgabe_am, 'RETURN', a.ausgeliehen_am,
			       a.schueler_id::text, NULL, a.rueckgabe_bearbeiter_id, a.id::text
			FROM ausleihen a
			WHERE a.exemplar_id = ANY($1::uuid[]) AND a.rueckgabe_am IS NOT NULL
			UNION ALL
			-- Eine Rückgabe im Protokoll gehört zu einer Ausleihe, die früher begann.
			SELECT l.timestamp, l.aktion::text, CASE WHEN l.aktion = 'CHECKOUT' THEN l.timestamp END,
			       l.details->>'schueler_id', l.details->>'benutzer_id', l.bearbeiter_id, l.id::text
			FROM audit_log l
			WHERE l.tabelle = 'ausleihen'
			  AND l.aktion IN ('CHECKOUT', 'RETURN')
			  AND l.datensatz_id = ANY($1::uuid[])
			  AND NOT EXISTS (SELECT 1 FROM buecher_exemplare e WHERE e.id = l.datensatz_id)
		) v
		-- Die Tabelle leser, nicht die Sicht schueler: Unter schueler_id steht seit
		-- Migration 125 jeder Entleiher, auch ein Kollege. Über die Sicht hieß der
		-- Kollege „Personenbezug getilgt" (TestThekenAuskunftNenntDenKollegen). Ein anonymisierter
		-- Leser ist keine Person mehr: Seine Ausleihen zeigen den getilgten Bezug wie das Protokoll.
		LEFT JOIN leser sch ON sch.id::text = v.leser_id AND sch.anonymized_at IS NULL
		LEFT JOIN benutzer lk ON lk.id::text = v.konto_id
		LEFT JOIN benutzer bb ON bb.id = v.bearbeiter_id
		-- Bei gleicher Zeit steht die später begonnene Ausleihe oben (eine Umbuchung nimmt zurück
		-- und leiht in einem Zug), in einer Ausleihe die Rückgabe über ihrem Beginn. Einträge des
		-- Protokolls stehen damit wie in sqlProtokollJuengsteZuerst.
		ORDER BY v.zeitpunkt DESC, v.beginn DESC NULLS LAST, (v.aktion = 'CHECKOUT'), v.schluessel
		LIMIT $2`
	rows, err := db.Query(ctx, q, exemplarIDs, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	zeilen := []ThekenEreignisZeile{}
	for rows.Next() {
		var z ThekenEreignisZeile
		if err := rows.Scan(&z.Zeitpunkt, &z.Aktion,
			&z.LeserName, &z.LeserKlasse, &z.LeserArt, &z.KontoName, &z.BearbeiterName); err != nil {
			return nil, err
		}
		zeilen = append(zeilen, z)
	}
	return zeilen, rows.Err()
}
