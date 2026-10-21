package inventur

import (
	"context"
	"encoding/json"
	"fmt"

	"bibliothek/repository"
)

// Schulbücher je Fach für das Portal des Kollegiums: Die Fachsprecher wollen wissen, wie viele
// Mathebücher die Schule hat. Grundlage ist allein der Schalter der Lernmittel
// (buecher_titel.ist_lernmittel) und das Fach (buecher_titel.subject, Fremdschlüssel auf
// systematik_kategorien). Gezählt wird wie bei den Klassensätzen (ladeKlassensatzGruppen): gesamt
// = nicht ausgesondert und nicht nur bestellt; verliehen = offene Ausleihe; verfügbar =
// ausleihbar, nicht ausgesondert, nicht verliehen.

// fachBestand ist eine Fach-Kachel: Titel und Exemplare eines Fachs. Fach "" = ohne Fach.
type fachBestand struct {
	Fach       string `json:"fach"`
	Titel      int    `json:"titel"`
	Gesamt     int    `json:"gesamt"`
	Verliehen  int    `json:"verliehen"`
	Verfuegbar int    `json:"verfuegbar"`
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
// in der Aufschlüsselung des Bestellbedarfs (repository.BestellbedarfAuflage): Die Oberfläche schreibt
// beide mit derselben Funktion (auflagenAufschluesselung).
type AuflageImBestand struct {
	ID               string `json:"id"`
	Auflage          string `json:"auflage"`
	Erscheinungsjahr int    `json:"erscheinungsjahr"`
	Gesamt           int    `json:"gesamt_bestand"`
}

// lernmittelFilter sind die drei Einschränkungen des Portal-Reiters. Nullwerte heißen
// „alles": Jahrgang 0, Zweig "" (zweigOhne = nur Bücher ohne Zweig), Suche "".
type lernmittelFilter struct {
	Jahrgang int
	Zweig    string
	Suche    string
}

// zweigOhne ist der Filterwert für „kein Schulzweig gesetzt" — ein Zeichen, das als
// Zweigname nicht vorkommt, damit es keinen echten Wert verdeckt.
const zweigOhne = "-"

// lernmittelFilterSQL: $1 Jahrgang (0 = alle; ein Atlas 5–10 zählt bei Jahrgang 7 mit), $2 Zweig,
// $3 Suchtext über Titel, ISBN, Autor und Fach.
//
// Zum Zweig: Ein leerer track heißt „gilt für alle Zweige"; so sagt es die Maske („leer heißt
// gilt für alle"), und so ist der Altbestand: Altsoftware hat den Zweig nie geliefert, 470 von 578
// Schulbüchern tragen keinen. Ein Filter auf „Gymnasium", der nur `track = 'Gymnasium'` prüft,
// versteckte deshalb fünf Sechstel des Bestands vor dem Fachsprecher. Gesucht wird darum
// „dieser Zweig oder für alle"; zweigOhne ist die Gegenrichtung, nur die ohne Angabe.
var lernmittelFilterSQL = `
	AND ($1 = 0 OR (b.jahrgang_von <= $1 AND b.jahrgang_bis >= $1))
	AND ($2 = '' OR ($2 = '` + zweigOhne + `' AND COALESCE(b.track, '') = '')
	     OR ($2 <> '` + zweigOhne + `' AND (COALESCE(b.track, '') = '' OR b.track = $2)))
	AND ($3 = '' OR b.titel ILIKE '%' || $3 || '%' OR regexp_replace(coalesce(b.isbn, ''), '[- ]', '', 'g') ILIKE '%' || regexp_replace($3, '[- ]', '', 'g') || '%'
	     OR COALESCE(b.autor, '') ILIKE '%' || $3 || '%' OR COALESCE(b.subject, '') ILIKE '%' || $3 || '%'
	     OR ` + repository.SQLSuchtextIstISBN("b", "$3") + `)`

const lernmittelZaehlung = `
	COUNT(e.id) FILTER (WHERE e.ist_ausgesondert = false AND e.bestellstatus IS NULL) AS gesamt,
	COUNT(e.id) FILTER (WHERE e.ist_ausgesondert = false AND a.id IS NOT NULL) AS verliehen,
	COUNT(e.id) FILTER (WHERE e.ist_ausleihbar = true AND e.ist_ausgesondert = false AND a.id IS NULL) AS verfuegbar`

const lernmittelJoins = `
	FROM buecher_titel b
	LEFT JOIN buecher_exemplare e ON e.titel_id = b.id
	LEFT JOIN ausleihen a ON a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
	WHERE b.ist_lernmittel`

// lernmittelJeBuchSQL liefert eine Zeile je Buch: ein Treffer mit der Gesamtzahl und darunter
// die Aufschlüsselung je Auflage. Die Filter ($1–$3) wählen die Bücher: Trifft eine Auflage,
// gehört das Buch dazu. Gezählt wird über alle Auflagen des Buchs, die Schulbücher sind, und
// oben steht die neueste getroffene, nach einer ISBN also genau diese. Ein Titel ohne Werk ist
// über COALESCE(werk_id, id) sein eigenes Buch: Für ihn ändert sich nichts. Liste, Zahlen je
// Fach und PDF lesen dieselben Zeilen.
func lernmittelJeBuchSQL() string {
	neueste := repository.SQLNeuesteAuflageZuerst("t")
	return `
		WITH titel AS (
			SELECT b.id, COALESCE(b.werk_id, b.id) AS buch, b.titel, COALESCE(b.autor, '') AS autor,
			       COALESCE(b.subject, '') AS subject, COALESCE(b.cover_url, '') AS cover_url,
			       COALESCE(b.isbn, '') AS isbn, COALESCE(b.jahrgang_von, 0) AS jahrgang_von,
			       COALESCE(b.jahrgang_bis, 0) AS jahrgang_bis, COALESCE(b.track, '') AS track,
			       COALESCE(TO_CHAR(b.last_counted, 'DD.MM.YYYY'), '') AS gezaehlt,
			       b.auflage, b.erscheinungsjahr, b.erstellt_am,` + lernmittelZaehlung + `,
			       (true ` + lernmittelFilterSQL + `) AS getroffen` + lernmittelJoins + `
			GROUP BY b.id
		),
		buch AS (
			SELECT t.buch, sum(t.gesamt)::int AS gesamt, sum(t.verliehen)::int AS verliehen,
			       sum(t.verfuegbar)::int AS verfuegbar, count(*) AS anzahl,
			       json_agg(json_build_object('id', t.id, 'auflage', coalesce(t.auflage, ''),
			           'erscheinungsjahr', coalesce(t.erscheinungsjahr, 0), 'gesamt_bestand', t.gesamt)
			           ORDER BY ` + neueste + `) AS auflagen
			FROM titel t
			GROUP BY t.buch
			HAVING bool_or(t.getroffen)
		),
		vertreter AS (
			SELECT DISTINCT ON (t.buch) t.* FROM titel t WHERE t.getroffen ORDER BY t.buch, ` + neueste + `
		)
		SELECT v.id, v.titel, v.autor, v.subject, v.cover_url, v.isbn, v.jahrgang_von, v.jahrgang_bis,
		       v.track, v.gezaehlt, b.gesamt, b.verliehen, b.verfuegbar,
		       CASE WHEN b.anzahl > 1 THEN b.auflagen END AS auflagen
		FROM buch b
		JOIN vertreter v ON v.buch = b.buch`
}

// ladeLernmittelFaecher liefert je Fach die Zahlen; Titel ohne Fach als eigene Zeile
// (Fach ""), am Ende sortiert. Gezählt wird über dieselben Zeilen wie die Liste darunter
// (lernmittelJeBuchSQL): „Titel" sind Bücher, ein Buch in drei Auflagen zählt einmal.
func (a *TitelAbfragen) ladeLernmittelFaecher(ctx context.Context, f lernmittelFilter) ([]fachBestand, error) {
	zeilen, err := a.pool.Query(ctx, `
		SELECT subject, COUNT(*) AS titel, SUM(gesamt)::int, SUM(verliehen)::int, SUM(verfuegbar)::int
		FROM (`+lernmittelJeBuchSQL()+`) zeilen
		GROUP BY subject
		ORDER BY (subject = ''), subject COLLATE deutsch`, f.Jahrgang, f.Zweig, f.Suche)
	if err != nil {
		return nil, fmt.Errorf("lernmittel je fach: %w", err)
	}
	defer zeilen.Close()
	ausgabe := []fachBestand{}
	for zeilen.Next() {
		var f fachBestand
		if err := zeilen.Scan(&f.Fach, &f.Titel, &f.Gesamt, &f.Verliehen, &f.Verfuegbar); err != nil {
			return nil, err
		}
		ausgabe = append(ausgabe, f)
	}
	return ausgabe, zeilen.Err()
}

// ladeLernmittelTitel liefert die Schulbücher eines Fachs (fach "" = ohne Fach); mit
// alleFaecher=true alle Lernmittel, nach Fach und Titel sortiert.
func (a *TitelAbfragen) ladeLernmittelTitel(ctx context.Context, fach string, alleFaecher bool, f lernmittelFilter) ([]LernmittelTitel, error) {
	zeilen, err := a.pool.Query(ctx, lernmittelJeBuchSQL()+`
		WHERE ($4 OR v.subject = $5)
		ORDER BY (v.subject = ''), v.subject COLLATE deutsch, NULLIF(v.jahrgang_von, 0) NULLS LAST, v.titel COLLATE deutsch`,
		f.Jahrgang, f.Zweig, f.Suche, alleFaecher, fach)
	if err != nil {
		return nil, fmt.Errorf("lernmittel eines fachs: %w", err)
	}
	defer zeilen.Close()
	ausgabe := []LernmittelTitel{}
	for zeilen.Next() {
		var t LernmittelTitel
		var auflagen []byte
		if err := zeilen.Scan(&t.ID, &t.Titel, &t.Autor, &t.Fach, &t.CoverURL, &t.ISBN, &t.JahrgangVon, &t.JahrgangBis, &t.Zweig, &t.Gezaehlt, &t.Gesamt, &t.Verliehen, &t.Verfuegbar, &auflagen); err != nil {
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
