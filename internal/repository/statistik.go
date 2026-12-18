package repository

import (
	"context"
	"fmt"
	"time"

	"bibliothek/internal/pkg/schulzeit"
)

// Renner ist ein Eintrag der „Renner"-Liste inkl. Drill-Down-Feldern
// (Fachbereich/Systematik/Erscheinungsjahr) für Frontend-Filter.
type Renner struct {
	ID    string `json:"id"`
	Titel string `json:"titel"`
	Autor string `json:"autor"`
	// ISBN: Ein Cover von außen geht nur über den Bild-Proxy, und der braucht sie als Schlüssel
	// (coverSrc.js); ohne sie zeigt die Liste den Platzhalter.
	ISBN             string `json:"isbn"`
	CoverURL         string `json:"cover_url"`
	Fachbereich      string `json:"fachbereich,omitempty"`
	Systematik       string `json:"systematik,omitempty"`
	Erscheinungsjahr int    `json:"erscheinungsjahr,omitempty"`
	Anzahl           int    `json:"count"`
}

// Ladenhueter ist ein Eintrag der „Ladenhüter"-Liste inkl. Drill-Down-Feldern.
type Ladenhueter struct {
	// ID ist Pflicht, auch wenn die Liste sie nicht anzeigt: Sie ist der einzige
	// eindeutige Schlüssel. Zwei Titel dürfen legitim gleich heissen und beide keine
	// ISBN haben (etwa zwei Ausgaben desselben Werks) — ohne ID kollidierten sie im
	// Frontend zu einem doppelten each-Key und rissen die Statistik-Ansicht ab.
	ID    string `json:"id"`
	Titel string `json:"titel"`
	Autor string `json:"autor"`
	ISBN  string `json:"isbn"`
	// CoverURL: Die Zeile zeigt das gespeicherte Cover wie die der Renner (Statistik, Detailseite).
	CoverURL         string `json:"cover_url"`
	LetzteAusleihe   string `json:"letzte_aus"`
	Fachbereich      string `json:"fachbereich,omitempty"`
	Systematik       string `json:"systematik,omitempty"`
	Erscheinungsjahr int    `json:"erscheinungsjahr,omitempty"`
}

// BestandKennzahlen bündelt alle aggregierten Zahlen aus einem Scan über buecher_exemplare und
// einem über geloeschte_exemplare (statt mehrerer Subselects pro Kennzahl).
type BestandKennzahlen struct {
	GesamtBestand    int
	AktiverBestand   int // physisch vorhanden = nicht ausgesondert
	AktuellVerliehen int
	// VerloreneExemplare: nur echte Abgänge (aussonderung_grund VERLUST oder
	// BESCHAEDIGUNG), auch endgültig gelöschte. Bewusst Aussortiertes und Bestandskorrekturen
	// zählen nicht.
	VerloreneExemplare int
	// Wiederbeschaffungswert: Summe der Einkaufspreise der echten Verluste
	// (VERLUST/BESCHAEDIGUNG) — also der Bücher, die tatsächlich nachgekauft werden
	// müssen. Kuratiert Aussortiertes und Bestandskorrekturen bleiben aussen vor.
	WiederbeschaffungswertDefekt float64
	VerlustQuote                 float64 // echte Verluste / alles, was im Bestand war, auch Gelöschtes
	Zirkulationsquote            float64 // verliehen / aktiver Bestand
}

// BestandsFilterBedingung mappt den ?type=-Parameter auf ein serverkontrolliertes
// SQL-Fragment. Lernmittel sind an buecher_titel.ist_lernmittel erkennbar (Migration
// 093) — dieselbe Spalte wie im Ausleih-Limit, im OPAC und in der Löschfrist.
func BestandsFilterBedingung(typ string) (fragment string, normalform string) {
	switch typ {
	case "lmf":
		return "AND t.ist_lernmittel", "lmf"
	case "freihand":
		return "AND NOT t.ist_lernmittel", "freihand"
	default:
		return "", "alle"
	}
}

// LadeBestandKennzahlen liefert Verlust-, Finanz- und Zirkulationszahlen in
// einem einzigen aggregierten Statement.
func LadeBestandKennzahlen(ctx context.Context, db Datenbank, typFilter string) (*BestandKennzahlen, error) {
	// Als "Verlust" zählen ausschliesslich unfreiwillige Abgänge: VERLUST (nicht
	// auffindbar) und BESCHAEDIGUNG (Schadensfall). Bewusst nicht enthalten sind
	// AUSSORTIERT (veraltet/verschlissen, kuratierte Entfernung) und Bestandskorrektur
	// (Import-/Sync-Anpassung, "kein echter Abgang") — sie würden
	// Verlustquote und Wiederbeschaffungswert künstlich aufblähen. aussonderung_grund
	// ist per chk_aussonderung_grund nur bei ist_ausgesondert gesetzt.
	// Die Grenze ist die des Abgangsbuchs: Ein bestelltes Exemplar, das nie eintraf und
	// als verloren ausgebucht wurde, war nie im Bestand und ist kein Verlust.
	const istVerlust = sqlIstAbgang + " AND e.aussonderung_grund IN ('VERLUST', 'BESCHAEDIGUNG')"
	const geloeschtIstVerlust = "t.grund IN ('VERLUST', 'BESCHAEDIGUNG')"

	// Die offenen Ausleihen stehen als CTE mit DISTINCT vor der Abfrage: So wählt der Planer
	// bei wachsendem Bestand einen Hash-Join statt einer verschachtelten Schleife, und ein
	// Exemplar mit zwei offenen Ausleihen verdoppelt keine Zeile.
	//
	// Endgültig gelöschte Exemplare zählen bei den Verlusten weiter, wie im Abgangsbuch
	// (geloeschte_exemplare, nur Exemplare aus dem Bestand); die Quote teilt durch alles, was im
	// Bestand war. Der Gesamtbestand bleibt bei den Exemplaren im System. Die Zeile eines
	// gelöschten Exemplars trägt die Art ihres Titels; der Alias t lässt den Filter des Bestands
	// (BestandsFilterBedingung) auch dort greifen.
	q := fmt.Sprintf(`
		WITH aktive_ausleihen AS (
			SELECT DISTINCT exemplar_id FROM ausleihen WHERE rueckgabe_am IS NULL
		), bestand AS (
			SELECT
				COUNT(*)::int AS gesamt,
				COUNT(*) FILTER (WHERE NOT e.ist_ausgesondert)::int AS aktiv,
				COUNT(*) FILTER (WHERE al.exemplar_id IS NOT NULL AND NOT e.ist_ausgesondert)::int AS verliehen,
				COUNT(*) FILTER (WHERE %[1]s)::int AS verlorene,
				COALESCE(SUM(e.einkaufspreis) FILTER (WHERE %[1]s), 0) AS wiederbeschaffung
			FROM buecher_exemplare e
			JOIN buecher_titel t ON t.id = e.titel_id
			LEFT JOIN aktive_ausleihen al ON al.exemplar_id = e.id
			-- Gezählt wird, was im Bestand ist oder war; ein bestelltes Exemplar zählt ab dem Eintreffen.
			WHERE %[3]s %[2]s
		), geloescht AS (
			SELECT
				COUNT(*)::int AS gesamt,
				COUNT(*) FILTER (WHERE %[4]s)::int AS verlorene,
				COALESCE(SUM(t.einkaufspreis) FILTER (WHERE %[4]s), 0) AS wiederbeschaffung
			FROM geloeschte_exemplare t
			WHERE TRUE %[2]s
		)
		SELECT
			b.gesamt, b.aktiv, b.verliehen,
			b.verlorene + g.verlorene,
			(b.wiederbeschaffung + g.wiederbeschaffung)::float8 AS wiederbeschaffung,
			CASE WHEN b.gesamt + g.gesamt = 0 THEN 0.0
				 ELSE ROUND((b.verlorene + g.verlorene) * 100.0 / (b.gesamt + g.gesamt), 2)
			END::float8 AS verlust_quote,
			CASE WHEN b.aktiv = 0 THEN 0.0
				 ELSE ROUND(b.verliehen * 100.0 / b.aktiv, 2)
			END::float8 AS zirkulationsquote
		FROM bestand b, geloescht g
	`, istVerlust, typFilter, sqlWarImBestand, geloeschtIstVerlust)

	k := &BestandKennzahlen{}
	err := db.QueryRow(ctx, q).Scan(
		&k.GesamtBestand, &k.AktiverBestand, &k.AktuellVerliehen, &k.VerloreneExemplare,
		&k.WiederbeschaffungswertDefekt, &k.VerlustQuote, &k.Zirkulationsquote,
	)
	if err != nil {
		return nil, err
	}
	return k, nil
}

// sqlSchulzone ist die Zeitzone der Schule als SQL-Literal.
const sqlSchulzone = `'` + schulzeit.ZonenName + `'`

// AusleihZeitraumBedingung bildet den Parameter ?zeitraum= auf ein SQL-Stück für die Rangliste
// der Renner ab; die Werte bestimmt der Server, nie die Anfrage.
//
// Das Schuljahr wird in Go in der Zeitzone der Schule bestimmt (schulzeit), nicht per
// CURRENT_DATE in der Zeitzone der Sitzung (UTC): Am 1. August und am 1. Januar zwischen 0 und
// 1 Uhr Berliner Zeit läge der Stichtag sonst ein Jahr daneben. Das Datum wird als ISO-Literal
// eingesetzt und ist kein Wert der Anfrage. Beide Grenzen beginnen um Mitternacht der Schule.
func AusleihZeitraumBedingung(zeitraum string) string {
	switch zeitraum {
	case "schuljahr":
		return "AND a.ausgeliehen_am >= ('" + schulzeit.SchuljahrBeginn(schulzeit.Jetzt()).Format("2006-01-02") +
			"'::timestamp AT TIME ZONE " + sqlSchulzone + ")"
	case "monat":
		return "AND a.ausgeliehen_am >= ((" + schulzeit.SQLHeute + " - 30)::timestamp AT TIME ZONE " + sqlSchulzone + ")"
	default:
		return ""
	}
}

// LadeRenner liefert die meistausgeliehenen Titel.
func LadeRenner(ctx context.Context, db Datenbank, ausleihenFilter, typFilter string, limit int) ([]Renner, error) {
	renner := []Renner{}
	q := fmt.Sprintf(`
		SELECT t.id, t.titel, coalesce(t.autor, ''), coalesce(t.isbn, ''), coalesce(t.cover_url, ''),
		       coalesce(t.subject, ''), coalesce(t.signatur, ''), coalesce(t.erscheinungsjahr, 0),
		       COUNT(a.id) AS count
		FROM buecher_titel t
		JOIN buecher_exemplare e ON t.id = e.titel_id
		JOIN ausleihen a ON e.id = a.exemplar_id
		WHERE 1=1 %s %s
		GROUP BY t.id, t.titel, t.autor, t.isbn, t.cover_url, t.subject, t.signatur, t.erscheinungsjahr
		ORDER BY count DESC, t.titel COLLATE deutsch ASC, t.id
		LIMIT %d
	`, ausleihenFilter, typFilter, limit)
	rows, err := db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Renner
		if err := rows.Scan(&p.ID, &p.Titel, &p.Autor, &p.ISBN, &p.CoverURL, &p.Fachbereich, &p.Systematik, &p.Erscheinungsjahr, &p.Anzahl); err != nil {
			return nil, zeileUnlesbar(err)
		}
		renner = append(renner, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return renner, nil
}

// LadeLadenhueter liefert die Ladenhüter: entweder seit >2 Jahren nicht mehr
// ausgeliehen, oder noch nie ausgeliehen und bereits seit >2 Jahren im Bestand. Das Alter
// (MIN(e.zugang_am)) verhindert, dass frisch gekaufte Neuzugänge
// — nie ausgeliehen, weil brandneu — sofort auf der Aussonderungsliste landen und
// versehentlich entsorgt werden. Ein Titel ohne Exemplar im Bestand ist schon ausgesondert, und
// einer mit offener Ausleihe ist in Gebrauch, auch wenn sie älter als zwei Jahre ist
// (Mehrjahresband): Beide stehen nicht auf der Liste.
func LadeLadenhueter(ctx context.Context, db Datenbank, typFilter string, limit int) ([]Ladenhueter, error) {
	ladenhueter := []Ladenhueter{}
	// t.id mitliefern: Es wird ohnehin danach gruppiert (eine Zeile je Titel), war aber
	// nicht Teil der Projektion — dem Client fehlte damit der eindeutige Schlüssel.
	q := fmt.Sprintf(`
		SELECT t.id, t.titel, coalesce(t.autor, ''), coalesce(t.isbn, ''), coalesce(t.cover_url, ''),
		       coalesce(t.subject, ''), coalesce(t.signatur, ''), coalesce(t.erscheinungsjahr, 0),
		       `+sqlLetzteAusleihe+` AS last_loan
		FROM buecher_titel t
		LEFT JOIN buecher_exemplare e ON t.id = e.titel_id
		LEFT JOIN ausleihen a ON e.id = a.exemplar_id
		WHERE 1=1 %s
		GROUP BY t.id, t.titel, t.autor, t.isbn, t.cover_url, t.subject, t.signatur, t.erscheinungsjahr
		HAVING count(e.id) FILTER (WHERE %s) > 0
		   AND NOT coalesce(bool_or(a.id IS NOT NULL AND a.rueckgabe_am IS NULL), false)
		   AND (`+sqlLetzteAusleihe+` < NOW() - INTERVAL '2 years'
		        OR (`+sqlLetzteAusleihe+` IS NULL AND MIN(e.zugang_am) < %s - INTERVAL '2 years'))
		ORDER BY last_loan ASC NULLS FIRST, MIN(e.zugang_am) ASC, t.titel COLLATE deutsch ASC, t.id
		LIMIT %d
	`, typFilter, SQLExemplarImBestand, schulzeit.SQLHeute, limit)
	rows, err := db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var l Ladenhueter
		var letzteAusleihe *time.Time
		if err := rows.Scan(&l.ID, &l.Titel, &l.Autor, &l.ISBN, &l.CoverURL, &l.Fachbereich, &l.Systematik, &l.Erscheinungsjahr, &letzteAusleihe); err != nil {
			return nil, zeileUnlesbar(err)
		}
		l.LetzteAusleihe = "Nie ausgeliehen"
		if letzteAusleihe != nil {
			l.LetzteAusleihe = letzteAusleihe.In(schulzeit.Zone()).Format(datumsformat)
		}
		ladenhueter = append(ladenhueter, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ladenhueter, nil
}

// MonatsTrendPunkt ist ein Monat der Aktivitäts-Zeitreihe: wie viele Ausleihen
// getätigt und wie viele Rückgaben verbucht wurden, dazu die Ausleihen desselben Monats ein
// Jahr davor. Alle Serien haben dieselbe Einheit (Vorgänge/Monat) → eine gemeinsame Y-Achse im
// Frontend, kein Dual-Axis.
type MonatsTrendPunkt struct {
	Monat            string `json:"monat"` // "2026-07"
	Ausleihen        int    `json:"ausleihen"`
	Rueckgaben       int    `json:"rueckgaben"`
	AusleihenVorjahr int    `json:"ausleihen_vorjahr"`
}

// LadeMonatsTrend liefert die letzten 12 Monate Ausleih-/Rückgabe-Aktivität als
// lückenlose (zero-gefüllte) Zeitreihe. Ausleihen zählen nach ausgeliehen_am, Rückgaben
// nach rueckgabe_am — dieselbe Ausleihe kann also in unterschiedlichen Monaten in beide
// Serien fallen. Die Ausleihen des Vorjahrs zählen wie die Ausleihen, nur ein Jahr früher; die
// übernommenen früheren Ausleihen der bisherigen Bibliothekssoftware zählen mit. Der typeFilter
// (LMF/Freihand) bindet an t.titel. Bewusst anonym: keine Schülerdaten.
func LadeMonatsTrend(ctx context.Context, db Datenbank, typFilter string) ([]MonatsTrendPunkt, error) {
	trend := []MonatsTrendPunkt{}
	// Die Monate sind Kalendermonate der Schule, als Ortszeit ohne Zone gerechnet. In der Zone
	// der Sitzung (im Image UTC) fiele eine Ausleihe am Monatsersten bis 2 Uhr in den Vormonat.
	// %[2]s ist der Beginn des laufenden Monats, %[3]s die Zone der Schule.
	q := fmt.Sprintf(`
		WITH monate AS (
			SELECT m AS monat_start
			FROM generate_series(%[2]s - INTERVAL '11 months', %[2]s, INTERVAL '1 month') AS m
		),
		ausl AS (
			SELECT date_trunc('month', a.ausgeliehen_am AT TIME ZONE %[3]s) AS monat, COUNT(*) AS n
			FROM ausleihen a
			JOIN buecher_exemplare e ON e.id = a.exemplar_id
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE a.ausgeliehen_am >= (%[2]s - INTERVAL '23 months') AT TIME ZONE %[3]s %[1]s
			GROUP BY 1
		),
		rueck AS (
			SELECT date_trunc('month', a.rueckgabe_am AT TIME ZONE %[3]s) AS monat, COUNT(*) AS n
			FROM ausleihen a
			JOIN buecher_exemplare e ON e.id = a.exemplar_id
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE a.rueckgabe_am IS NOT NULL
			  AND a.rueckgabe_am >= (%[2]s - INTERVAL '11 months') AT TIME ZONE %[3]s %[1]s
			GROUP BY 1
		)
		SELECT to_char(m.monat_start, 'YYYY-MM'),
		       COALESCE(al.n, 0)::int,
		       COALESCE(r.n, 0)::int,
		       COALESCE(av.n, 0)::int
		FROM monate m
		LEFT JOIN ausl al ON al.monat = m.monat_start
		LEFT JOIN rueck r ON r.monat = m.monat_start
		LEFT JOIN ausl av ON av.monat = m.monat_start - INTERVAL '1 year'
		ORDER BY m.monat_start
	`, typFilter, `date_trunc('month', now() AT TIME ZONE `+sqlSchulzone+`)`, sqlSchulzone)
	rows, err := db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p MonatsTrendPunkt
		if err := rows.Scan(&p.Monat, &p.Ausleihen, &p.Rueckgaben, &p.AusleihenVorjahr); err != nil {
			return nil, zeileUnlesbar(err)
		}
		trend = append(trend, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return trend, nil
}
