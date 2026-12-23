package repository

import (
	"context"
	"encoding/json"
	"fmt"
)

// Schulbücher je Fach für das Portal des Kollegiums: Die Fachsprecher wollen wissen, wie viele
// Mathebücher die Schule hat. Grundlage ist der Schalter der Lernmittel
// (buecher_titel.ist_lernmittel) und das Fach (buecher_titel.subject, Fremdschlüssel auf
// systematik_kategorien). Gezählt wird wie bei den Klassensätzen (LadeKlassensatzGruppen): gesamt
// = nicht ausgesondert und nicht nur bestellt; verliehen = offene Ausleihe; verfügbar =
// ausleihbar, nicht ausgesondert, nicht verliehen.

// FachBestand ist eine Fach-Kachel: Titel und Exemplare eines Fachs. Fach "" = ohne Fach.
type FachBestand struct {
	Fach       string `json:"fach"`
	Titel      int    `json:"titel"`
	Gesamt     int    `json:"gesamt"`
	Verliehen  int    `json:"verliehen"`
	Verfuegbar int    `json:"verfuegbar"`
	// ImZulauf zählt wie LernmittelTitel.ImZulauf. Die Karte nennt es, wenn vom Fach noch nichts
	// da ist.
	ImZulauf int `json:"imZulauf"`
}

// LernmittelTitel ist ein Schulbuch in der Liste eines Fachs, mit denselben Schlüsseln in JSON
// wie klassensatzTitel, damit die Kachel des Klassensatzes (KlassenBuchKachel) es unverändert
// zeigt.
type LernmittelTitel struct {
	ID         string `json:"id"`
	Titel      string `json:"title"`
	Autor      string `json:"autor"`
	Fach       string `json:"subject"`
	CoverURL   string `json:"coverUrl"`
	ISBN       string `json:"isbn"`
	Gesamt     int    `json:"gesamt"`
	Verliehen  int    `json:"verliehen"`
	Verfuegbar int    `json:"verfuegbar"`
	// ImZulauf zählt die bestellten, noch nicht eingetroffenen Exemplare aller Auflagen
	// (sqlFilterImZulauf). Das Seitenblatt im Portal nennt sie „bestellt“, damit der Fachsprecher
	// nicht nachbestellt, was schon unterwegs ist.
	ImZulauf int `json:"imZulauf"`
	// Jahrgang aus Signatur, Import oder Maske; 0 und 0 heißt „unbekannt".
	JahrgangVon int `json:"jahrgangVon"`
	JahrgangBis int `json:"jahrgangBis"`
	// Schulzweig (buecher_titel.track): am Schulbuch gepflegt, in der Maske einstellbar. Leer heißt
	// „gilt für alle Zweige", nicht „unbekannt".
	Zweig string `json:"track"`
	// Gezaehlt ist das Datum der letzten Zählung (buecher_titel.last_counted) als „TT.MM.JJJJ";
	// leer heißt „noch nie gezählt". Eine Bestandszahl ohne Datum sagt nicht, wie alt sie ist; im
	// Ausdruck stünde sie sonst so da, als wäre sie von heute.
	Gezaehlt string `json:"gezaehlt"`
	// AuflagenBestand: Steht die Zeile für ein Buch in mehreren Auflagen, sind die Zahlen oben die
	// Summe, und hier steht, woraus sie besteht, die neueste Auflage zuerst. Sonst fehlt das Feld.
	// Nicht „auflagen": Unter diesem Namen trägt dieselbe Kachel im Klassensatz die Kinder je Auflage
	// (klassensatzTitel.Auflagen).
	AuflagenBestand []AuflageImBestand `json:"auflagenBestand,omitempty"`
}

// AuflageImBestand ist eine Auflage eines Schulbuchs mit ihrem Bestand. gesamt_bestand wie
// in der Aufschlüsselung des Bestellbedarfs (BestellbedarfAuflage): Die Oberfläche schreibt
// beide mit derselben Funktion (auflagenAufschluesselung).
type AuflageImBestand struct {
	ID               string `json:"id"`
	Auflage          string `json:"auflage"`
	Erscheinungsjahr int    `json:"erscheinungsjahr"`
	Gesamt           int    `json:"gesamt_bestand"`
}

// LernmittelFilter sind die drei Einschränkungen des Portal-Reiters. Nullwerte heißen
// „alles": Jahrgang 0, Zweig "" (zweigOhne = nur Bücher ohne Zweig), Suche "".
type LernmittelFilter struct {
	Jahrgang int
	Zweig    string
	Suche    string
}

// ZweigOhne ist der Filterwert für „kein Schulzweig gesetzt" — ein Zeichen, das als
// Zweigname nicht vorkommt, damit es keinen echten Wert verdeckt.
const ZweigOhne = "-"

// lernmittelFilterSQL: $1 Jahrgang (0 = alle; ein Atlas 5–10 zählt bei Jahrgang 7 mit), $2 Zweig,
// dazu die Titelsuche des Programms (sqlTitelTrifft) mit Argumenten ab $start.
//
// Zum Zweig: Ein leerer track heißt „gilt für alle Zweige"; so sagt es die Maske („leer heißt
// gilt für alle"), und so ist der Altbestand: die bisherige Bibliothekssoftware hat den Zweig nie geliefert, die meisten
// Schulbücher tragen keinen. Ein Filter auf „Gymnasium", der nur `track = 'Gymnasium'` prüft,
// versteckte deshalb den größten Teil des Bestands vor dem Fachsprecher. Gesucht wird darum
// „dieser Zweig oder für alle"; zweigOhne ist die Gegenrichtung, nur die ohne Angabe.
func lernmittelFilterSQL(suche string, start int) (string, []any) {
	bedingung, args := sqlTitelTrifft("b", suche, start)
	return `
	AND ($1 = 0 OR (b.jahrgang_von <= $1 AND b.jahrgang_bis >= $1))
	AND ($2 = '' OR ($2 = '` + ZweigOhne + `' AND COALESCE(b.track, '') = '')
	     OR ($2 <> '` + ZweigOhne + `' AND (COALESCE(b.track, '') = '' OR b.track = $2)))
	AND ` + bedingung, args
}

const lernmittelZaehlung = `
	COUNT(e.id) FILTER (WHERE e.ist_ausgesondert = false AND e.bestellstatus IS NULL) AS gesamt,
	` + sqlFilterVerliehen + ` AS verliehen,
	` + sqlFilterVerfuegbar + ` AS verfuegbar,
	` + sqlFilterImZulauf + ` AS im_zulauf`

const lernmittelJoins = `
	FROM buecher_titel b
	LEFT JOIN buecher_exemplare e ON e.titel_id = b.id
	LEFT JOIN ausleihen a ON a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
	WHERE b.ist_lernmittel`

// lernmittelJeBuchSQL liefert eine Zeile je Buch: ein Treffer mit der Gesamtzahl und darunter
// die Aufschlüsselung je Auflage. Die Filter ($1, $2 und die Suche ab $start) wählen die Bücher: Trifft eine Auflage,
// gehört das Buch dazu. Gezählt wird über alle Auflagen des Buchs, die Schulbücher sind, und
// oben steht die neueste getroffene, nach einer ISBN also genau diese. Ein Titel ohne Werk ist
// über COALESCE(werk_id, id) sein eigenes Buch: Für ihn ändert sich nichts. Ein Buch, von dem
// keine Auflage ein Exemplar hat, fehlt wie in jedem Katalog; bestellt zählt als vorhanden
// (sqlTitelHatExemplar). Liste, Zahlen je Fach und PDF lesen dieselben Zeilen.
func lernmittelJeBuchSQL(suche string, start int) (string, []any) {
	neueste := sqlNeuesteAuflageZuerst("t")
	filter, args := lernmittelFilterSQL(suche, start)
	return `
		WITH titel AS (
			SELECT b.id, COALESCE(b.werk_id, b.id) AS buch, b.titel, COALESCE(b.autor, '') AS autor,
			       COALESCE(b.subject, '') AS subject, COALESCE(b.cover_url, '') AS cover_url,
			       COALESCE(b.isbn, '') AS isbn, COALESCE(b.jahrgang_von, 0) AS jahrgang_von,
			       COALESCE(b.jahrgang_bis, 0) AS jahrgang_bis, COALESCE(b.track, '') AS track,
			       COALESCE(TO_CHAR(b.last_counted, 'DD.MM.YYYY'), '') AS gezaehlt,
			       b.auflage, b.erscheinungsjahr, b.erstellt_am,` + lernmittelZaehlung + `,
			       (true ` + filter + `) AS getroffen,
			       ` + sqlTitelHatExemplar("b") + ` AS hat_exemplar` + lernmittelJoins + `
			GROUP BY b.id
		),
		buch AS (
			SELECT t.buch, sum(t.gesamt)::int AS gesamt, sum(t.verliehen)::int AS verliehen,
			       sum(t.verfuegbar)::int AS verfuegbar, sum(t.im_zulauf)::int AS im_zulauf, count(*) AS anzahl,
			       json_agg(json_build_object('id', t.id, 'auflage', coalesce(t.auflage, ''),
			           'erscheinungsjahr', coalesce(t.erscheinungsjahr, 0), 'gesamt_bestand', t.gesamt)
			           ORDER BY ` + neueste + `) AS auflagen
			FROM titel t
			GROUP BY t.buch
			HAVING bool_or(t.getroffen) AND bool_or(t.hat_exemplar)
		),
		vertreter AS (
			SELECT DISTINCT ON (t.buch) t.* FROM titel t WHERE t.getroffen ORDER BY t.buch, ` + neueste + `
		)
		SELECT v.id, v.titel, v.autor, v.subject, v.cover_url, v.isbn, v.jahrgang_von, v.jahrgang_bis,
		       v.track, v.gezaehlt, b.gesamt, b.verliehen, b.verfuegbar, b.im_zulauf,
		       CASE WHEN b.anzahl > 1 THEN b.auflagen END AS auflagen
		FROM buch b
		JOIN vertreter v ON v.buch = b.buch`, args
}

// LadeLernmittelFaecher liefert je Fach die Zahlen; Titel ohne Fach als eigene Zeile
// (Fach ""), am Ende sortiert. Gezählt wird über dieselben Zeilen wie die Liste darunter
// (lernmittelJeBuchSQL): „Titel" sind Bücher, ein Buch in drei Auflagen zählt einmal.
func (a *TitelAbfragen) LadeLernmittelFaecher(ctx context.Context, f LernmittelFilter) ([]FachBestand, error) {
	jeBuch, suchArgs := lernmittelJeBuchSQL(f.Suche, 3)
	zeilen, err := a.pool.Query(ctx, `
		SELECT subject, COUNT(*) AS titel, SUM(gesamt)::int, SUM(verliehen)::int, SUM(verfuegbar)::int,
		       SUM(im_zulauf)::int
		FROM (`+jeBuch+`) zeilen
		GROUP BY subject
		ORDER BY (subject = ''), subject COLLATE deutsch`, append([]any{f.Jahrgang, f.Zweig}, suchArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("lernmittel je fach: %w", err)
	}
	defer zeilen.Close()
	ausgabe := []FachBestand{}
	for zeilen.Next() {
		var f FachBestand
		if err := zeilen.Scan(&f.Fach, &f.Titel, &f.Gesamt, &f.Verliehen, &f.Verfuegbar, &f.ImZulauf); err != nil {
			return nil, err
		}
		ausgabe = append(ausgabe, f)
	}
	return ausgabe, zeilen.Err()
}

// LadeLernmittelTitel liefert die Schulbücher eines Fachs (fach "" = ohne Fach); mit
// alleFaecher=true alle Lernmittel, nach Fach und Titel sortiert.
func (a *TitelAbfragen) LadeLernmittelTitel(ctx context.Context, fach string, alleFaecher bool, f LernmittelFilter) ([]LernmittelTitel, error) {
	jeBuch, suchArgs := lernmittelJeBuchSQL(f.Suche, 5)
	zeilen, err := a.pool.Query(ctx, jeBuch+`
		WHERE ($3 OR v.subject = $4)
		ORDER BY (v.subject = ''), v.subject COLLATE deutsch, NULLIF(v.jahrgang_von, 0) NULLS LAST, v.titel COLLATE deutsch, v.id`,
		append([]any{f.Jahrgang, f.Zweig, alleFaecher, fach}, suchArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("lernmittel eines fachs: %w", err)
	}
	defer zeilen.Close()
	ausgabe := []LernmittelTitel{}
	for zeilen.Next() {
		var t LernmittelTitel
		var auflagen []byte
		if err := zeilen.Scan(&t.ID, &t.Titel, &t.Autor, &t.Fach, &t.CoverURL, &t.ISBN, &t.JahrgangVon, &t.JahrgangBis, &t.Zweig, &t.Gezaehlt, &t.Gesamt, &t.Verliehen, &t.Verfuegbar, &t.ImZulauf, &auflagen); err != nil {
			return nil, err
		}
		if len(auflagen) > 0 {
			if err := json.Unmarshal(auflagen, &t.AuflagenBestand); err != nil {
				return nil, fmt.Errorf("auflagen von %s: %w", t.ID, err)
			}
		}
		ausgabe = append(ausgabe, t)
	}
	return ausgabe, zeilen.Err()
}
