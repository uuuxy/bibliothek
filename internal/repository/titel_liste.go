package repository

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
)

// buchWerkSpalten: das Buch, zu dem ein Titel als Auflage gehört, und sein
// Rang darin — 1 ist die neueste nach sqlNeuesteAuflageZuerst, gezählt über alle
// Auflagen des Buchs, auch die ohne Exemplar. Ohne Werk "" und 0; die Unterabfrage läuft nur
// für Titel mit Werk. Der Medienkatalog fasst damit die Auflagen zu einer Kachel zusammen.
// Eine Stelle für beide SELECTs, damit scanBuchZeilen passt.
var buchWerkSpalten = `,
		COALESCE(bt.werk_id::text, '') AS werk_id,
		CASE WHEN bt.werk_id IS NULL THEN 0 ELSE (
			SELECT x.rang FROM (
				SELECT w.id, row_number() OVER (ORDER BY ` + sqlNeuesteAuflageZuerst("w") + `) AS rang
				FROM buecher_titel w WHERE w.werk_id = bt.werk_id) x
			WHERE x.id = bt.id) END AS werk_rang`

// buchListenSelect ist der gemeinsame SELECT für Buchlisten und Einzel-Reads:
// Stammdaten (inkl. Signatur) plus Verfügbarkeits-/Bestandszählung über die
// Exemplare. Verwender hängen WHERE an; buchListenGroupBy muss folgen.
var buchListenSelect = `
	SELECT
		bt.id, COALESCE(bt.isbn, '') AS isbn, bt.titel AS title, COALESCE(bt.autor, '') AS author,
		COALESCE(bt.signatur, '') AS signatur,
		COALESCE(bt.cover_url, '') AS cover_url, COALESCE(bt.subject, '') AS subject,
		COALESCE(bt.track, '') AS track, bt.ist_lernmittel,
		` + sqlFilterVerfuegbar + ` AS verfuegbar,
		COUNT(e.id) FILTER (WHERE ` + SQLExemplarImBestand + `) AS gesamt,
		` + sqlFilterVerliehen + ` AS verliehen,
		` + sqlFilterImZulauf + ` AS im_zulauf,
		TO_CHAR(bt.last_counted, 'YYYY-MM-DD') as last_counted, bt.sort_order, COALESCE(bt.medientyp, 'Buch') AS medientyp,
		COALESCE(bt.jahrgang_von, 0) AS jahrgang_von, COALESCE(bt.jahrgang_bis, 0) AS jahrgang_bis,
		COALESCE(bt.untertitel, '') AS untertitel, COALESCE(bt.verlag, '') AS verlag,
		COALESCE(bt.erscheinungsjahr, 0) AS erscheinungsjahr,
		bt.erweiterte_eigenschaften, COALESCE(bt.auflage, '') AS auflage, bt.listenpreis, bt.mehrjahresband,
		COALESCE(bt.reihe, '') AS reihe, COALESCE(bt.sprache, '') AS sprache` + buchWerkSpalten + `
	FROM buecher_titel bt
	LEFT JOIN buecher_exemplare e ON e.titel_id = bt.id
	LEFT JOIN ausleihen a ON a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
`

const buchListenGroupBy = `
	GROUP BY bt.id, bt.titel, bt.autor, bt.isbn, bt.signatur, bt.cover_url, bt.subject, bt.track, bt.ist_lernmittel, bt.last_counted, bt.sort_order, bt.medientyp, bt.jahrgang_von, bt.jahrgang_bis, bt.untertitel, bt.verlag, bt.erscheinungsjahr, bt.erweiterte_eigenschaften, bt.auflage, bt.listenpreis, bt.mehrjahresband, bt.reihe, bt.sprache, bt.werk_id
`

// buchListenSelectSchlank ist die Listen-Variante: gleiche Spaltenzahl und -reihenfolge
// (scanBuchZeilen bleibt unverändert), aber die schwerste Spalte, erweiterte_eigenschaften
// (JSONB), kommt als leere Konstante statt vom Server, ebenso Reihe und Sprache. Die Listen- und
// Katalogansicht zeigt sie nicht, und ihre Suche im Browser bekommt Reihe und Sprache als
// Suchwörter; das Detail holt alle per Einzel-Read (LadeTitelNachIDs) mit dem vollen
// buchListenSelect nach.
var buchListenSelectSchlank = `
	SELECT
		bt.id, COALESCE(bt.isbn, '') AS isbn, bt.titel AS title, COALESCE(bt.autor, '') AS author,
		COALESCE(bt.signatur, '') AS signatur,
		COALESCE(bt.cover_url, '') AS cover_url, COALESCE(bt.subject, '') AS subject,
		COALESCE(bt.track, '') AS track, bt.ist_lernmittel,
		` + sqlFilterVerfuegbar + ` AS verfuegbar,
		COUNT(e.id) FILTER (WHERE ` + SQLExemplarImBestand + `) AS gesamt,
		` + sqlFilterVerliehen + ` AS verliehen,
		` + sqlFilterImZulauf + ` AS im_zulauf,
		TO_CHAR(bt.last_counted, 'YYYY-MM-DD') as last_counted, bt.sort_order, COALESCE(bt.medientyp, 'Buch') AS medientyp,
		COALESCE(bt.jahrgang_von, 0) AS jahrgang_von, COALESCE(bt.jahrgang_bis, 0) AS jahrgang_bis,
		COALESCE(bt.untertitel, '') AS untertitel, COALESCE(bt.verlag, '') AS verlag,
		COALESCE(bt.erscheinungsjahr, 0) AS erscheinungsjahr,
		'{}'::jsonb AS erweiterte_eigenschaften, COALESCE(bt.auflage, '') AS auflage, bt.listenpreis, bt.mehrjahresband,
		'' AS reihe, '' AS sprache` + buchWerkSpalten + `
	FROM buecher_titel bt
	LEFT JOIN buecher_exemplare e ON e.titel_id = bt.id
	LEFT JOIN ausleihen a ON a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
`

// buchListenGroupBySchlank lässt die Konstanten-Spalte aus der Gruppierung weg: Eine
// Konstante muss nicht gruppiert werden, das spart dem Server das Hashen großer Werte.
const buchListenGroupBySchlank = `
	GROUP BY bt.id, bt.titel, bt.autor, bt.isbn, bt.signatur, bt.cover_url, bt.subject, bt.track, bt.ist_lernmittel, bt.last_counted, bt.sort_order, bt.medientyp, bt.jahrgang_von, bt.jahrgang_bis, bt.untertitel, bt.verlag, bt.erscheinungsjahr, bt.auflage, bt.listenpreis, bt.mehrjahresband, bt.werk_id
`

// titelListeGrenze kappt die Katalogliste als reine Runaway-/Speicher-Bremse.
// Bewusst weit über jedem realistischen Katalog (~14k Titel), damit die clientseitige
// Sofort-Suche (lädt den ganzen gefilterten Satz) im Normalbetrieb nie etwas verliert.
// Wird die Grenze je erreicht, ist das das Signal, auf echte serverseitige Pagination
// umzustellen — und es wird geloggt, statt still Titel zu verschlucken.
const titelListeGrenze = 50000

// leseTitelZeilen liest alle Zeilen eines buchListenSelect-Ergebnisses ein.
func leseTitelZeilen(zeilen pgx.Rows) ([]KatalogTitel, error) {
	eintraege := make([]KatalogTitel, 0)
	for zeilen.Next() {
		var eintrag KatalogTitel
		err := zeilen.Scan(
			&eintrag.ID,
			&eintrag.ISBN,
			&eintrag.Titel,
			&eintrag.Autor,
			&eintrag.Signatur,
			&eintrag.CoverURL,
			&eintrag.Fach,
			&eintrag.Zweig,
			&eintrag.IstLernmittel,
			&eintrag.Verfuegbar,
			&eintrag.Gesamt,
			&eintrag.Verliehen,
			&eintrag.ImZulauf,
			&eintrag.ZuletztGezaehlt,
			&eintrag.Reihenfolge,
			&eintrag.Medientyp,
			&eintrag.JahrgangVon,
			&eintrag.JahrgangBis,
			&eintrag.Untertitel,
			&eintrag.Verlag,
			&eintrag.Erscheinungsjahr,
			&eintrag.ErweiterteEigenschaften,
			&eintrag.Auflage,
			&eintrag.Listenpreis,
			&eintrag.Mehrjahresband,
			&eintrag.Reihe,
			&eintrag.Sprache,
			&eintrag.WerkID,
			&eintrag.WerkRang,
		)
		if err != nil {
			return nil, fmt.Errorf("daten konnten nicht gelesen werden: %w", err)
		}
		eintrag.Bestand = eintrag.Gesamt
		eintraege = append(eintraege, eintrag)
	}
	if err := zeilen.Err(); err != nil {
		return nil, fmt.Errorf("fehler beim iterieren: %w", err)
	}
	return eintraege, nil
}

// LadeTitelListe liefert die Titel zu Fach und Suchtext.
//
// Sie nimmt die schlanke Fassung der Liste (ohne erweiterte_eigenschaften) und eine Kappung gegen
// grenzenloses Wachstum (buchListenSelectSchlank, titelListeGrenze).
//
// nurOhneExemplare wählt die Sicht: false ist der Katalog (nur Titel mit mindestens einem nicht
// ausgesonderten Exemplar, sqlTitelHatExemplar), true die Sicht zum Aufräumen in der
// Verwaltung mit genau den Titeln, die der Katalog nicht zeigt. Beide Sichten sind dieselbe
// Bedingung mit und ohne NOT; eine dritte Zahl über denselben Titel gibt es nicht.
//
// Der Suchtext geht durch die Titelsuche des Programms (sqlTitelTrifft), und jeder Titel bringt
// seine Suchwörter mit: „Suche & Filter", die
// Titel-Verwaltung und der Klassensatz-Dialog laden die ganze Liste und suchen im Browser; ohne
// die Wörter fänden sie über ein Schlagwort nichts. Mit Suchtext fragen die Dialoge „Andere
// Auflage zuordnen" und „Titel zusammenführen".
//
// Die Reihenfolge der Abfrage hält die Kappung und gleiche Titel fest; nach dem Titel ordnet der
// Aufrufer (sortiereBuecherNachTitel), weil die Datenbank keine deutsche Sortierregel hat.
func (a *TitelAbfragen) LadeTitelListe(ctx context.Context, fach string, suchanfrage string, nurOhneExemplare bool) ([]KatalogTitel, error) {
	sicht := sqlTitelHatExemplar("bt")
	suche, suchArgs := sqlTitelTrifft("bt", suchanfrage, 3)
	if nurOhneExemplare {
		sicht = "NOT " + sicht
	}
	abfrage := buchListenSelectSchlank + `
		WHERE ` + sicht + `
		  AND ($1 = '' OR bt.subject = $1)
		  AND ` + suche + `
	` + buchListenGroupBySchlank + `
		ORDER BY bt.titel COLLATE deutsch ASC, bt.id ASC
		LIMIT $2`

	zeilen, err := a.pool.Query(ctx, abfrage, append([]any{fach, titelListeGrenze}, suchArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("bücher konnten nicht geladen werden: %w", err)
	}
	defer zeilen.Close()

	eintraege, err := leseTitelZeilen(zeilen)
	if err != nil {
		return nil, err
	}
	if len(eintraege) >= titelListeGrenze {
		slog.Error("/api/books hat die Sicherheits-Kappung erreicht — die Katalogliste ist unvollständig. Jetzt auf serverseitige Pagination umstellen.", "grenze", titelListeGrenze)
	}

	ids := make([]string, len(eintraege))
	for i := range eintraege {
		ids[i] = eintraege[i].ID
	}
	suchwoerter, err := ladeSuchwoerterDerTitel(ctx, a.pool, ids)
	if err != nil {
		return nil, err
	}
	for i := range eintraege {
		eintraege[i].Suchwoerter = suchwoerter[eintraege[i].ID]
	}
	if err := a.ergaenzeExemplarangaben(ctx, eintraege, ids); err != nil {
		return nil, err
	}
	return eintraege, nil
}

// ergaenzeExemplarangaben ergänzt, was die Liste und der Einzelabruf aus den Exemplaren der Titel zeigen:
// die Standorte, die eigenen Signaturen und wann zuletzt eines ausgeliehen wurde. Beide nehmen denselben Weg, weil die Zeile
// der Titelliste nach dem Speichern die Antwort des Einzelabrufs übernimmt.
func (a *TitelAbfragen) ergaenzeExemplarangaben(ctx context.Context, eintraege []KatalogTitel, ids []string) error {
	standorte, err := zaehleFreitext(ctx, a.pool, standortText, ids, func(wert string, anzahl int) StandortZahl {
		return StandortZahl{Standort: wert, Anzahl: anzahl}
	})
	if err != nil {
		return err
	}
	signaturen, err := ladeSignaturenDerTitel(ctx, a.pool, ids)
	if err != nil {
		return err
	}
	ausleihstaende, err := ladeAusleihstandDerTitel(ctx, a.pool, ids)
	if err != nil {
		return err
	}
	for i := range eintraege {
		id := eintraege[i].ID
		eintraege[i].Standorte = standorte[id]
		eintraege[i].Signaturen = signaturen[id]
		eintraege[i].LetzteAusleihe = ausleihstaende[id].letzteAusleihe
		eintraege[i].AeltesterZugang = ausleihstaende[id].aeltesterZugang
	}
	return nil
}

// ausleihstand sagt, wann ein Titel zuletzt ausgeliehen wurde; ohne Ausleihe, seit wann er im Haus ist.
type ausleihstand struct {
	letzteAusleihe, aeltesterZugang *string
}

// ladeAusleihstandDerTitel liest je Titel den Tag der letzten Ausleihe, für einen nie ausgeliehenen
// den ältesten Zugang. Gezählt wird wie bei den Ladenhütern (sqlLetzteAusleihe), und der Tag ist der
// in der Zeitzone der Schule.
func ladeAusleihstandDerTitel(ctx context.Context, q Datenbank, titelIDs []string) (map[string]ausleihstand, error) {
	jeTitel := make(map[string]ausleihstand, len(titelIDs))
	if len(titelIDs) == 0 {
		return jeTitel, nil
	}
	zeilen, err := q.Query(ctx, `
		SELECT t.id::text,
		       to_char(`+sqlLetzteAusleihe+` AT TIME ZONE `+sqlSchulzone+`, 'YYYY-MM-DD') AS letzte_ausleihe,
		       CASE WHEN `+sqlLetzteAusleihe+` IS NULL THEN to_char(min(e.zugang_am), 'YYYY-MM-DD') END AS aeltester_zugang
		FROM buecher_titel t
		LEFT JOIN buecher_exemplare e ON e.titel_id = t.id
		LEFT JOIN ausleihen a ON a.exemplar_id = e.id
		WHERE t.id = ANY($1::uuid[])
		GROUP BY t.id`, titelIDs)
	if err != nil {
		return nil, fmt.Errorf("ausleihstand der titel lesen: %w", err)
	}
	defer zeilen.Close()
	for zeilen.Next() {
		var titelID string
		var stand ausleihstand
		if err := zeilen.Scan(&titelID, &stand.letzteAusleihe, &stand.aeltesterZugang); err != nil {
			return nil, fmt.Errorf("ausleihstand der titel lesen: %w", err)
		}
		jeTitel[titelID] = stand
	}
	if err := zeilen.Err(); err != nil {
		return nil, fmt.Errorf("ausleihstand der titel lesen: %w", err)
	}
	return jeTitel, nil
}

// LadeTitelMitFremdemCover liefert bis zu grenze Titel, deren Cover noch auf einer fremden
// Adresse (http…) liegt.
func (a *TitelAbfragen) LadeTitelMitFremdemCover(ctx context.Context, grenze int) ([]KatalogTitel, error) {
	if grenze <= 0 {
		grenze = 100
	}

	abfrage := `
		SELECT id, COALESCE(isbn, '') AS isbn, titel AS title, COALESCE(cover_url, '') AS cover_url
		FROM buecher_titel
		WHERE cover_url LIKE 'http%'
		ORDER BY id ASC
		LIMIT $1`

	zeilen, err := a.pool.Query(ctx, abfrage, grenze)
	if err != nil {
		return nil, fmt.Errorf("bücher mit externen covern konnten nicht geladen werden: %w", err)
	}
	defer zeilen.Close()

	eintraege := make([]KatalogTitel, 0)
	for zeilen.Next() {
		var eintrag KatalogTitel
		if leseFehler := zeilen.Scan(&eintrag.ID, &eintrag.ISBN, &eintrag.Titel, &eintrag.CoverURL); leseFehler != nil {
			return nil, fmt.Errorf("bücher mit externen covern konnten nicht gelesen werden: %w", leseFehler)
		}
		eintraege = append(eintraege, eintrag)
	}
	if zeilenFehler := zeilen.Err(); zeilenFehler != nil {
		return nil, fmt.Errorf("fehler beim iterieren externer cover-bücher: %w", zeilenFehler)
	}

	return eintraege, nil
}

// LadeSchlagworte lädt die Schlagworte eines Titels für den
// Einzel-Read. Nicht in buchListenSelect: Die Katalogliste bleibt schlank, und ein Feld,
// das dort als nil steht, sagt „nicht geladen" — Speichern lässt es dann unangetastet.
func (a *TitelAbfragen) LadeSchlagworte(ctx context.Context, id string) ([]string, error) {
	return LadeSchlagworteDesTitels(ctx, a.pool, id)
}

// LadeTitelNachIDs liefert die Titel zu den Kennungen, mit dem vollen Datensatz samt Signatur
// und Bestandszählung: Daran hängt GET /api/books/{id} (Titel-Akte, „Titel bearbeiten"). Ohne
// Signatur und Zahlen der Exemplare erschienen sie in der Oberfläche leer. Standorte und Hinweise
// brauchen die Felder der Maske, den Ausleihstand die Zeile der Titelliste nach dem Speichern.
func (a *TitelAbfragen) LadeTitelNachIDs(ctx context.Context, ids []string) ([]KatalogTitel, error) {
	if len(ids) == 0 {
		return []KatalogTitel{}, nil
	}

	abfrage := buchListenSelect + `
		WHERE bt.id = ANY($1::uuid[])
	` + buchListenGroupBy + `
		ORDER BY bt.id ASC`

	zeilen, err := a.pool.Query(ctx, abfrage, ids)
	if err != nil {
		return nil, fmt.Errorf("bücher nach ids konnten nicht geladen werden: %w", err)
	}
	eintraege, err := leseTitelZeilen(zeilen)
	zeilen.Close()
	if err != nil {
		return nil, err
	}
	if err := a.ergaenzeExemplarangaben(ctx, eintraege, ids); err != nil {
		return nil, err
	}
	hinweise, err := zaehleFreitext(ctx, a.pool, hinweisText, ids, func(wert string, anzahl int) HinweisZahl {
		return HinweisZahl{Hinweis: wert, Anzahl: anzahl}
	})
	if err != nil {
		return nil, err
	}
	for i := range eintraege {
		eintraege[i].Hinweise = hinweise[eintraege[i].ID]
	}
	return eintraege, nil
}
