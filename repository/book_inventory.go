package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"bibliothek/db"
	"bibliothek/pkg/isbnutil"
)

// NormalisiereTitelKey bildet den Schlüssel für das Titel-Matching der Importe: der Titel
// ohne Anführungszeichen, in der Form, in der die Datenbank ihn speichert
// (TiteltextNormalform). Altsoftware-Exporte kodieren Anführungszeichen uneinheitlich
// (PDF-Konvertierung: `""South Africa"""`, XML: `"South Africa"`); käme derselbe Titel mit
// zwei Leerzeichen oder zerlegtem Umlaut aus einer Datei, träfe er den gespeicherten sonst
// nicht, und der Import legte ihn ein zweites Mal an. Nur für Map-Schlüssel verwenden, der
// gespeicherte Titel behält seine Anführungszeichen.
func NormalisiereTitelKey(titel string) string {
	return TiteltextNormalform(strings.ReplaceAll(titel, `"`, ""))
}

// UpdateCopyBarcode ändert die Barcode-Zuordnung eines Exemplars.
func (r *pgBookRepository) UpdateCopyBarcode(ctx context.Context, id string, barcode string) error {
	query := `
		UPDATE buecher_exemplare
		SET barcode_id = $1, aktualisiert_am = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	tag, err := r.db.Exec(ctx, query, barcode, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrExemplarNichtGefunden
	}
	return nil
}

// UpdateCopyStatus ändert den Verleihstatus und Zustand eines Exemplars.
//
// aussonderung_grund muss hier mitgeführt werden (chk_aussonderung_grund, Migration
// 043): ausgesondert verlangt genau einen Grund, im Umlauf verlangt NULL. Der einzige
// Aufrufer ist der Status-Editor, und dort setzt genau EIN Zustand aus — "Verloren".
// Deshalb ist VERLUST der fachliche Default (Betreiber-Entscheidung 19.08.2026): "Verloren"
// in der Oberfläche muss in der Verlustquote zählen (statistik.go: VERLUST/BESCHAEDIGUNG),
// nicht als AUSSORTIERT verschwinden. Ein bereits gesetzter, spezifischerer Grund — etwa
// BESCHAEDIGUNG aus der Schadensmeldung — bleibt via COALESCE beim blossen Bearbeiten der
// Notiz erhalten. Beim Reaktivieren wird der Grund gelöscht, sonst lehnt der CHECK ab.
// Guard seit 31.08.2026: „Ausgesondert" hatte DREI Türen, aber nur das Ausbuchen
// (audit_books.DeleteCopy) prüfte die offene Ausleihe. Über die beiden anderen ließ sich
// ein Buch aussondern, das ein Schüler gerade in der Tasche hatte — es verschwand aus
// Katalog, Kiosk und Inventur, während der Schüler in der Mahnstrecke blieb (Bugklasse
// „Zwei Türen zum selben Zustand"). Unbekannte IDs waren zudem stille „Erfolge"
// (RowsAffected prüfte niemand).
//
// Der Beschädigungsgrad (Migration 127) reist mit, weil er im selben Dialog steht — aber
// nur, wenn er mitgeschickt wird: COALESCE($5, alter Wert). Ohne das wäre jeder
// Statuswechsel eine stille 0, und der Ersatzbetrag stiege wieder auf den vollen Zeitwert.
//
// Wird ein Exemplar dabei ausgesondert, steht es mit der Person im Protokoll
// (ProtokolliereAussonderung), in derselben Transaktion wie der Wechsel. Wer ein schon
// ausgesondertes Exemplar noch einmal speichert, etwa mit geänderter Notiz, schreibt keinen
// zweiten Eintrag.
func (r *pgBookRepository) UpdateCopyStatus(ctx context.Context, id string, istAusleihbar bool, istAusgesondert bool, zustandNotiz string, zustandAbwertungProzent *int, bearbeiterID string) error {
	if istAusgesondert && bearbeiterID == "" {
		return ErrAussonderungOhneBearbeiter
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("status: transaktion öffnen: %w", err)
	}
	defer db.SafeRollback(ctx, tx)

	// Der Stand vor dem Wechsel, unter Sperre: Zwei Plätze, die dasselbe Exemplar zugleich
	// aussondern, schrieben sonst beide einen Eintrag.
	var warAusgesondert bool
	err = tx.QueryRow(ctx, `SELECT ist_ausgesondert FROM buecher_exemplare WHERE id = $1 FOR UPDATE`, id).
		Scan(&warAusgesondert)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrExemplarNichtGefunden
	}
	if err != nil {
		return fmt.Errorf("status: alten stand lesen: %w", err)
	}

	query := `
		UPDATE buecher_exemplare
		SET ist_ausleihbar = $1,
		    ist_ausgesondert = $2,
		    aussonderung_grund = CASE
		        WHEN $2 THEN COALESCE(aussonderung_grund, 'VERLUST')
		        ELSE NULL
		    END,
		    zustand_notiz = $3, aktualisiert_am = CURRENT_TIMESTAMP,
		    zustand_abwertung_prozent = COALESCE($5::smallint, zustand_abwertung_prozent),
		    -- Freigeben oder Aussondern ist ein Ausgang aus dem Zulauf wie der Wareneingang:
		    -- bliebe bestellstatus stehen, zählten OPAC, Inventur und Katalog das Exemplar nie.
		    bestellstatus = CASE WHEN $1 OR $2 THEN NULL ELSE bestellstatus END
		WHERE id = $4
		  AND NOT ($2::boolean AND EXISTS (
		      SELECT 1 FROM ausleihen a WHERE a.exemplar_id = $4 AND a.rueckgabe_am IS NULL))
	`
	tag, err := tx.Exec(ctx, query, istAusleihbar, istAusgesondert, zustandNotiz, id, zustandAbwertungProzent)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		if istAusgesondert {
			return deuteAussonderungsHindernis(ctx, tx, id)
		}
		return ErrExemplarNichtGefunden
	}
	if istAusgesondert && !warAusgesondert {
		if err := ProtokolliereAussonderung(ctx, tx, []string{id}, bearbeiterID, AussonderungsWegStatus, nil); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("status: commit: %w", err)
	}
	return nil
}

// ExemplarImBestand sagt, ob ein Exemplar zum Bestand zählt: weder ausgesondert noch
// bestellt. Die Status-Tür nennt den Wert nach dem Speichern, damit die Oberfläche die Regel
// von UpdateCopyStatus nicht nachbaut.
func (r *pgBookRepository) ExemplarImBestand(ctx context.Context, id string) (bool, error) {
	var imBestand bool
	err := r.db.QueryRow(ctx,
		`SELECT (`+SQLExemplarImBestand+`) FROM buecher_exemplare e WHERE e.id = $1`, id).Scan(&imBestand)
	return imBestand, err
}

// deuteAussonderungsHindernis unterscheidet, WARUM der Aussonderungs-Guard nichts traf:
// verliehen (400 mit Auskunft) oder unbekannt (404) — statt eines stillen „Erfolgs".
func deuteAussonderungsHindernis(ctx context.Context, q DBQueryer, id string) error {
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

// GenerateBarcodes erzeugt ein Array von count fortlaufenden Barcodes.
// Die Vergabe selbst steht in barcode_vergabe.go — sie ist die einzige Quelle für
// B-Nummern und liefert nur Nummern, die im Bestand noch nicht vorkommen.
func (r *pgBookRepository) GenerateBarcodes(ctx context.Context, count int) ([]string, error) {
	barcodes, err := ZieheFreieExemplarBarcodes(ctx, r.db, count)
	if err != nil {
		return nil, err
	}
	if len(barcodes) != count {
		return nil, errors.New("barcode sequence generation count mismatch")
	}
	return barcodes, nil
}

// BulkInsertCopiesTx fügt Exemplare im Bulk innerhalb einer Transaktion ein. Den Standort
// erben sie von den Exemplaren ihres Titels im Bestand (SQLGeerbterStandort), gelesen vor dem
// Einfügen: Die neuen Zeilen zählen dabei nicht mit.
func (r *pgBookRepository) BulkInsertCopiesTx(ctx context.Context, tx pgx.Tx, copies []BookCopyInsert) error {
	if len(copies) == 0 {
		return nil
	}

	titelIDs := make([]string, 0, len(copies))
	for _, c := range copies {
		titelIDs = append(titelIDs, c.TitelID)
	}
	standorte, err := geerbteStandorte(ctx, tx, titelIDs)
	if err != nil {
		return err
	}

	var copyRows [][]any
	for _, c := range copies {
		copyRows = append(copyRows, []any{
			c.TitelID, c.BarcodeID, c.ZustandNotiz, c.IstAusleihbar, c.EtikettGedruckt, c.Einkaufspreis,
			bestellungIDOderNull(c.BestellungID), leererStringAlsNull(c.Bestellstatus),
			leererStringAlsNull(standorte[c.TitelID]),
		})
	}

	_, err = tx.CopyFrom(
		ctx,
		pgx.Identifier{"buecher_exemplare"},
		[]string{"titel_id", "barcode_id", "zustand_notiz", "ist_ausleihbar", "etikett_gedruckt", "einkaufspreis", "bestellung_id", "bestellstatus", "standort"},
		pgx.CopyFromRows(copyRows),
	)
	return err
}

// leererStringAlsNull übersetzt den leeren Text in SQL-NULL: Beim Bestellstatus lehnt die
// CHECK-Constraint chk_exemplar_bestellstatus den leeren String ab, im Protokoll der
// Verwaltung (audit_logs) steht ein fehlender Bearbeiter und eine fehlende Adresse als NULL.
func leererStringAlsNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// bestellungIDOderNull übersetzt den leeren String in ein SQL-NULL. Der leere String
// ginge als UUID nicht durch — CopyFrom bricht dann die ganze Bestellung ab, obwohl
// "keine Bestellung" der Normalfall für Handanlage und Import ist.
func bestellungIDOderNull(id string) any {
	if id == "" {
		return nil
	}
	return id
}

// BulkUpsertBookTitles speichert viele Titel in EINEM gepipelineten Batch statt
// je Titel eine eigene Datenbank-Rundreise (der frühere N+1 ließ den MAB2-Import
// mit ~15.000 Titeln gegen eine nicht-lokale DB in Client-Timeouts laufen).
//
// Jeder Titel wird zuerst über die ISBN, dann über den Titel gegen den Bestand
// gematcht. Der Titel-Fallback gilt AUCH für Datensätze mit ISBN: die Bestands-CSV
// legt Titel ohne ISBN an — würde das Katalogisat-XML danach nur über die ISBN
// matchen, entstünde für jeden dieser Titel eine Dublette. Beim Titel-Match wird
// die ISBN nachgetragen (eine bereits gesetzte ISBN bleibt unangetastet). Die
// Signatur wird beim Update nie mit einem leeren Wert überschrieben (das
// Rücken-Etikett gewinnt).
//
// Zurückgegeben wird die Zahl der verarbeiteten (eingefügten oder
// aktualisierten) Titel.
func (r *pgBookRepository) BulkUpsertBookTitles(ctx context.Context, titles []BookTitle) (int, error) {
	if len(titles) == 0 {
		return 0, nil
	}

	// Alles-oder-nichts: entweder der komplette Import landet, oder gar nichts
	// (kein halb importierter Katalog bei einem Fehler in der Mitte).
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }() //nolint:errcheck // No-op nach erfolgreichem Commit.

	// 1. Bestand einmalig vorladen (isbn→id, titel→id).
	isbnToID, titelToID, err := LadeTitelBestand(ctx, tx)
	if err != nil {
		return 0, err
	}
	titles = mitISBNInNormalform(titles)

	// autor/verlag/erscheinungsjahr sind wie signatur/isbn per COALESCE geschützt:
	// eine Quelle ohne diese Angabe (z. B. MAB-Exporte ohne Autor-Feld) darf einen
	// bereits bekannten, besseren Wert nicht stillschweigend leeren.
	//
	// ist_lernmittel wird per OR nur GESETZT, nie gelöscht: Ein Buch, das jemand in der
	// Maske als Lernmittel markiert hat, verliert das nicht durch einen Export, der es
	// nicht kennt. Das Fach füllt nur eine Leerstelle. Die Jahrgangsspanne
	// dagegen folgt der Quelle, sobald sie beide Werte nennt: Altsoftwares Signatur ist für
	// den Altbestand die gepflegte Quelle. Nennt die Quelle keine, bleibt am Titel, was
	// dort steht.
	//
	// Ausgenommen ist ein Mehrjahresband (Migration 134): Den Schalter gibt es nur in
	// der Titel-Verwaltung, und wer ihn setzt, setzt die Spanne mit — sie ist dann
	// gepflegt, und an ihrem „bis" hängt die Frist. Die Signatur nennt oft nur einen
	// Jahrgang („LMF Bio 7"); übernommen, verletzte sie chk_mehrjahresband_spanne, und der
	// ganze Import fiele (Rasterdurchgang 23.09.2026, K1).
	const qUpdate = `
		UPDATE buecher_titel SET
			titel = $2,
			autor = COALESCE(NULLIF($3, ''), autor),
			verlag = COALESCE(NULLIF($4, ''), verlag),
			erscheinungsjahr = COALESCE(NULLIF($5, 0), erscheinungsjahr),
			signatur = COALESCE(NULLIF($6, ''), signatur),
			isbn = COALESCE(isbn, NULLIF($7, '')),
			ist_lernmittel = ist_lernmittel OR $8,
			subject = COALESCE(subject, NULLIF($9, '')),
			jahrgang_von = CASE WHEN $10 > 0 AND $11 > 0 AND NOT mehrjahresband THEN $10 ELSE jahrgang_von END,
			jahrgang_bis = CASE WHEN $10 > 0 AND $11 > 0 AND NOT mehrjahresband THEN $11 ELSE jahrgang_bis END,
			aktualisiert_am = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	// subject ist FK auf die Systematik (Migration 078): unbekannte Fächer vor dem
	// SendBatch in derselben Transaktion registrieren (danach ist die Verbindung bis
	// br.Close() belegt) und jede Zeile auf die kanonische Schreibweise ziehen.
	kanonisch, err := StelleFaecherSicher(ctx, tx, faecherDerTitel(titles))
	if err != nil {
		return 0, err
	}

	// 2. In-Batch-Dedup (letzter Datensatz gewinnt): verhindert, dass derselbe
	//    Titel bzw. dieselbe ISBN innerhalb einer Datei doppelt geschrieben wird.
	c := &titelUpsertContext{
		isbnToID:  isbnToID,
		titelToID: titelToID,
		seenISBN:  make(map[string]bool),
		seenTitel: make(map[string]bool),
	}

	batch := &pgx.Batch{}
	queued := 0
	for _, t := range titles {
		t.Fach = kanonisch[t.Fach]
		if queueTitelUpsert(batch, t, c, qUpdate) {
			queued++
		}
	}

	if queued == 0 {
		return 0, nil
	}

	br := tx.SendBatch(ctx, batch)
	for i := 0; i < queued; i++ {
		if _, err := br.Exec(); err != nil {
			_ = br.Close() //nolint:errcheck
			return 0, err
		}
	}
	if err := br.Close(); err != nil {
		return 0, err
	}
	if err := ergaenzeSchlagworteAusImport(ctx, tx, titles); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return queued, nil
}

// mitISBNInNormalform bringt die ISBN jedes Datensatzes in die Form, in der die Datenbank
// speichert: Die Zuordnung vergleicht Zeichen für Zeichen. Zehnstellig aus der Datei träfe sie
// den Titel mit der dreizehnstelligen sonst nicht, und der INSERT scheiterte am UNIQUE-Index.
// Auf einer Kopie; die Liste des Aufrufers bleibt, wie sie ist.
func mitISBNInNormalform(titles []BookTitle) []BookTitle {
	titles = slices.Clone(titles)
	for i := range titles {
		titles[i].ISBN = isbnutil.Normalform(titles[i].ISBN)
	}
	return titles
}

// faecherDerTitel sammelt die Fächer, die die Titel nennen.
func faecherDerTitel(titles []BookTitle) []string {
	faecher := make([]string, 0, len(titles))
	for _, t := range titles {
		if t.Fach != "" {
			faecher = append(faecher, t.Fach)
		}
	}
	return faecher
}

// ergaenzeSchlagworteAusImport schreibt die Schlagworte des Katalogisats an die Titel, die noch
// keine tragen (docs/OFFEN.md 4.20, Stufe 3) — über SetzeSchlagworte, den Pfad des
// Buchformulars, aufbereitet wie in der Übernahme aus der Sicherung (SchlagworteAusFremddaten).
// Wer schon Schlagworte trägt, behält seine: Ein erneuter Import überschreibt keine Pflege —
// dieselbe Regel wie beim Fach, das nur Leerstellen füllt. Nennen zwei Datensätze denselben
// Titel, gilt der erste, der Schlagworte trägt.
//
// Die Titel werden nach dem Batch über dieselbe Zuordnung gefunden wie im Upsert
// (queueTitelUpsert): zuerst die ISBN, sonst der Titel. Neu angelegte stehen dann schon in der
// Tabelle, der Batch gibt ihre Kennungen nicht zurück. Gefragt wird für JEDEN Datensatz der
// Datei, auch für die, die der Upsert als Dublette übergangen hat: Im Katalogisat vom Juni 2026
// steht mancher Titel zweimal, der erste Eintrag ohne Schlagworte, der zweite mit. Nur mit den
// eingereihten Datensätzen brachte erst ein zweiter Lauf deren Schlagworte (gemessen am
// 30.09.2026: 253 Zuordnungen mehr); so bringt sie der erste. Ein zweiter Lauf derselben Datei
// ergänzt danach höchstens Titel, die der Upsert selbst erst beim zweiten Mal zuordnet (am
// Katalogisat vom Juni 2026: einer), und ersetzt nie vorhandene Schlagworte.
func ergaenzeSchlagworteAusImport(ctx context.Context, tx pgx.Tx, titel []BookTitle) error {
	if !slices.ContainsFunc(titel, func(t BookTitle) bool { return len(t.Schlagworte) > 0 }) {
		return nil
	}
	isbnToID, titelToID, err := LadeTitelBestand(ctx, tx)
	if err != nil {
		return err
	}
	ohne, err := titelOhneSchlagworte(ctx, tx)
	if err != nil {
		return err
	}
	for _, t := range titel {
		woerter, _ := SchlagworteAusFremddaten(t.Schlagworte)
		if len(woerter) == 0 {
			continue
		}
		id, bekannt := isbnToID[t.ISBN]
		if !bekannt {
			id = titelToID[NormalisiereTitelKey(t.Titel)]
		}
		if !ohne[id] {
			continue // trägt schon Schlagworte, oder der Titel ist nicht zu finden
		}
		if _, err := SetzeSchlagworte(ctx, tx, id, woerter); err != nil {
			return fmt.Errorf("schlagworte für %q: %w", t.Titel, err)
		}
		ohne[id] = false
	}
	return nil
}

// titelOhneSchlagworte liefert die Kennungen der Titel, die kein Schlagwort tragen.
func titelOhneSchlagworte(ctx context.Context, tx pgx.Tx) (map[string]bool, error) {
	rows, err := tx.Query(ctx, `
		SELECT t.id::text FROM buecher_titel t
		WHERE NOT EXISTS (SELECT 1 FROM titel_schlagworte ts WHERE ts.titel_id = t.id)`)
	if err != nil {
		return nil, fmt.Errorf("titel ohne schlagworte lesen: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("titel ohne schlagworte lesen: %w", err)
	}
	ohne := make(map[string]bool, len(ids))
	for _, id := range ids {
		ohne[id] = true
	}
	return ohne, nil
}

// LadeTitelBestand lädt den vorhandenen Titelbestand als isbn→id- und titel→id-Maps; beide
// Importe ordnen damit zu. Der Schlüssel der ISBN ist ihre Normalform, der des Titels
// NormalisiereTitelKey. Tragen zwei Titel dieselbe ISBN in verschiedener Schreibweise (eine
// Dublette, die Migration 140 oder 157 stehen ließ), gilt der, der sie in der Normalform trägt.
func LadeTitelBestand(ctx context.Context, tx pgx.Tx) (isbnToID, titelToID map[string]string, err error) {
	rows, err := tx.Query(ctx, "SELECT id, COALESCE(isbn, ''), titel FROM buecher_titel")
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	isbnToID = make(map[string]string)
	titelToID = make(map[string]string)
	for rows.Next() {
		var id, isbn, titel string
		if err := rows.Scan(&id, &isbn, &titel); err != nil {
			return nil, nil, err
		}
		if schluessel := isbnutil.Normalform(isbn); schluessel != "" {
			if _, belegt := isbnToID[schluessel]; !belegt || isbn == schluessel {
				isbnToID[schluessel] = id
			}
		}
		titelToID[NormalisiereTitelKey(titel)] = id
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return isbnToID, titelToID, nil
}

// titelAusImportAnlegen legt einen Titel an, wie ein Import ihn liefert. Lernmittel, Fach und
// Jahrgang liest der Import aus Altsoftwares Signatur „LMF Bio 7", den Schlagwörtern und der
// Zielgruppe (pkg/lmf); ohne Angabe bleibt der Jahrgang leer, das heißt unbekannt.
const titelAusImportAnlegen = `
		INSERT INTO buecher_titel (titel, autor, verlag, isbn, erscheinungsjahr, subject, signatur,
		                           ist_lernmittel, jahrgang_von, jahrgang_bis)
		VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, 0), NULLIF($6, ''), NULLIF($7, ''),
		        $8, NULLIF($9, 0), NULLIF($10, 0))
		RETURNING id
	`

// reiheTitelAnlageEin reiht das Anlegen eines Titels in einen Sammelauftrag ein. Katalog-Import
// und Bestands-Import legen neue Titel nur hier an; das Fach muss vorher in der Systematik
// stehen (StelleFaecherSicher).
func reiheTitelAnlageEin(batch *pgx.Batch, t BookTitle) {
	batch.Queue(titelAusImportAnlegen, t.Titel, t.Autor, t.Verlag, t.ISBN, t.Erscheinungsjahr, t.Fach, t.Signatur,
		t.IstLernmittel, t.JahrgangVon, t.JahrgangBis)
}

// titelUpsertContext bündelt die Lookup-Maps (Bestand) und die In-Batch-Dedup-Maps.
type titelUpsertContext struct {
	isbnToID, titelToID map[string]string
	seenISBN, seenTitel map[string]bool
}

// queueTitelUpsert reiht einen Titel als UPDATE (bekannt) oder INSERT (neu) in den Batch
// ein. Das Matching läuft zweistufig: bevorzugt über die ISBN, sonst über den Titel —
// auch für Datensätze MIT ISBN, weil der Bestand denselben Titel bereits ohne ISBN
// enthalten kann (Bestands-CSV). Dedupliziert innerhalb der Datei nach ISBN und Titel.
// Liefert false, wenn der Titel übersprungen wurde (leer oder Dublette).
func queueTitelUpsert(batch *pgx.Batch, t BookTitle, c *titelUpsertContext, qUpdate string) bool {
	if t.Titel == "" {
		return false
	}
	if t.ISBN != "" && c.seenISBN[t.ISBN] {
		return false
	}

	titelKey := NormalisiereTitelKey(t.Titel)
	id, bekannt := c.isbnToID[t.ISBN]
	if !bekannt {
		id, bekannt = c.titelToID[titelKey]
	}
	// Unbekannter Titel, aber bereits in dieser Datei eingereiht: kein zweiter
	// INSERT — sonst legt eine Datei mit ISBN- und ISBN-losen Varianten desselben
	// Titels zwei Zeilen an.
	if !bekannt && c.seenTitel[titelKey] {
		return false
	}
	c.seenTitel[titelKey] = true
	if t.ISBN != "" {
		c.seenISBN[t.ISBN] = true
	}

	if bekannt {
		batch.Queue(qUpdate, id, t.Titel, t.Autor, t.Verlag, t.Erscheinungsjahr, t.Signatur, t.ISBN,
			t.IstLernmittel, t.Fach, t.JahrgangVon, t.JahrgangBis)
	} else {
		reiheTitelAnlageEin(batch, t)
	}
	return true
}
