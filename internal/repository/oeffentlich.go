package repository

// Was eine Seite ohne Anmeldung von einem Titel zeigen darf, steht hier einmal.
//
// Zwei Seiten lesen den Bestand ohne Sitzung: der Katalog (/katalog) und der Flur-Monitor
// (/monitor). Beide setzen dieselbe Bedingung ein; wer die Regel ändert, ändert sie für beide,
// und internal/api/portal/monitor_pg_test.go hält das Paar zusammen. Mit zwei Regeln stünde auf einem
// Schulserver, dessen Bestand zum größten Teil aus Schulbüchern besteht, das Mathebuch der 7
// als „Buch des Monats" auf dem Monitor.

import (
	"context"
	"fmt"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
)

// OeffentlichSichtbar liefert das SQL-Prädikat, unter dem ein Titel (Tabelle
// buecher_titel unter dem Alias titelAlias) auf einer Seite ohne Anmeldung erscheinen darf:
//
//  1. kein Lernmittel (buecher_titel.ist_lernmittel).
//     Schulbücher werden klassensatzweise zugeteilt, niemand recherchiert freiwillig nach
//     dem Biologiebuch der 8. Klasse; im Katalog stehend würden sie die Treffer der
//     eigentlichen Freihand-Bibliothek zuschütten, auf dem Monitor jede Folie gewinnen.
//  2. mindestens ein Exemplar ist im Haus: nicht ausgesondert und nicht nur bestellt.
//     Ein Titel, dessen Exemplare alle abgegangen sind, ist kein „Buch des Monats" mehr;
//     einer, der erst im Zulauf ist, ist noch nicht „Neu eingetroffen".
//
// Den Alias schreibt der Programmcode und nie eine Eingabe; er lässt sich deshalb einsetzen.
func OeffentlichSichtbar(titelAlias string) string {
	return "(NOT " + titelAlias + `.ist_lernmittel
		AND EXISTS (
			SELECT 1 FROM buecher_exemplare oe
			WHERE oe.titel_id = ` + titelAlias + `.id
			  AND oe.ist_ausgesondert = false
			  AND oe.bestellstatus IS NULL
		))`
}

// ── Flur-Monitor ─────────────────────────────────────────────────────────────

// MonitorTitel ist, was der Flur-Monitor von einem Titel zeigt: Angaben zum Titel und nie,
// wer ihn ausgeliehen hat.
type MonitorTitel struct {
	ID       string `json:"id"`
	Titel    string `json:"titel"`
	Autor    string `json:"autor"`
	CoverURL string `json:"cover_url"`
	// ISBN ist der Schlüssel, unter dem der Cover-Proxy (/api/images/cover) das Bild führt.
	// Ohne sie müsste der Monitor die fremde Cover-URL selbst einbinden, und das lässt die
	// Content-Security-Policy nicht zu (img-src ohne https:).
	ISBN string `json:"isbn"`
}

// MonitorFolien ist die ganze Antwort für den Flur-Monitor: drei Folien mit Büchern und an
// einem Tag der Bücherausgabe oder des Büchertauschs die Folie mit dem Plan des Tages.
type MonitorFolien struct {
	BuchDesMonats   *MonitorTitel  `json:"buch_des_monats"`
	NeuEingetroffen []MonitorTitel `json:"neu_eingetroffen"`
	Beliebt         []MonitorTitel `json:"beliebt"`
	// LMFHeute ist nil an jedem Tag ohne Zeile im veröffentlichten Plan.
	LMFHeute *MonitorLMFTag `json:"lmf_heute"`
}

// MonitorLMFTag sind die Zeilen des veröffentlichten LMF-Plans für heute, ohne Kennung: Der
// Monitor zeigt sie nur an.
type MonitorLMFTag struct {
	Art     string             `json:"art"`
	Datum   string             `json:"datum"` // YYYY-MM-DD
	Termine []MonitorLMFTermin `json:"termine"`
}

// MonitorLMFTermin ist eine Zeile des Plans auf dem Monitor: Stunde, Klassen und der Vermerk,
// den die Bibliothek im Planer geschrieben hat.
type MonitorLMFTermin struct {
	Stunde  int      `json:"stunde"`
	Klassen []string `json:"klassen"`
	Vermerk string   `json:"vermerk"`
}

// Fenster und Längen der Folien (docs/FACHKONZEPT.md §16.2).
const (
	monitorBuchDesMonatsTage = 30
	monitorBeliebtTage       = 7
	monitorNeuAnzahl         = 10
	monitorBeliebtAnzahl     = 5
)

// monitorSpalten ist die Auswahl jeder Folie, in der Reihenfolge, in der titelListe sie liest.
const monitorSpalten = `bt.id, bt.titel, COALESCE(bt.autor, ''), COALESCE(bt.cover_url, ''), COALESCE(bt.isbn, '')`

// monitorMitCover hält Titel ohne Cover von „Buch des Monats" und „Neu eingetroffen" fern:
// Eine Folie ohne Bild taugt auf einem Bildschirm im Flur nicht. „Beliebt" zeigt auch Titel
// ohne Cover, mit einem Platzhalter; sonst wäre die Liste nur kürzer.
func monitorMitCover() string { return sqlHatCover("bt.cover_url") }

// MonitorAbfragen liest die drei Folien des Flur-Monitors.
type MonitorAbfragen struct {
	pool db.Pool
}

// NewMonitorAbfragen liefert die Abfragen des Monitors am übergebenen Pool.
func NewMonitorAbfragen(pool db.Pool) *MonitorAbfragen {
	return &MonitorAbfragen{pool: pool}
}

// LadeFolien liefert die Folien zum Zeitpunkt jetzt. Fehlt ein „Buch des Monats", weil im
// Fenster niemand gelesen hat, steht dort der zuletzt eingetroffene Titel mit Cover, derselbe, der
// „Neu eingetroffen" anführt.
func (a *MonitorAbfragen) LadeFolien(ctx context.Context, jetzt time.Time) (MonitorFolien, error) {
	folien := MonitorFolien{NeuEingetroffen: []MonitorTitel{}, Beliebt: []MonitorTitel{}}

	meist, err := a.ladeMeistgelesene(ctx, monitorBuchDesMonatsTage, 1, true)
	if err != nil {
		return folien, fmt.Errorf("folie buch_des_monats: %w", err)
	}
	neu, err := a.ladeNeuEingetroffene(ctx, monitorNeuAnzahl)
	if err != nil {
		return folien, fmt.Errorf("folie neu_eingetroffen: %w", err)
	}
	beliebt, err := a.ladeMeistgelesene(ctx, monitorBeliebtTage, monitorBeliebtAnzahl, false)
	if err != nil {
		return folien, fmt.Errorf("folie beliebt: %w", err)
	}
	lmf, err := a.ladeLMFHeute(ctx, jetzt)
	if err != nil {
		return folien, fmt.Errorf("folie lmf_heute: %w", err)
	}

	switch {
	case len(meist) > 0:
		folien.BuchDesMonats = &meist[0]
	case len(neu) > 0:
		ersatz := neu[0]
		folien.BuchDesMonats = &ersatz
	}
	folien.NeuEingetroffen = neu
	folien.Beliebt = beliebt
	folien.LMFHeute = lmf
	return folien, nil
}

// ladeLMFHeute liefert die Zeilen des veröffentlichten Plans für den Schultag von jetzt, nil an
// jedem anderen Tag. Welcher Plan gilt, entscheidet LadeNaechstenPlan wie im Portal: Hätte ein
// Tag Zeilen aus zwei Plänen, zeigt der Monitor denselben wie das Kollegium.
func (a *MonitorAbfragen) ladeLMFHeute(ctx context.Context, jetzt time.Time) (*MonitorLMFTag, error) {
	termine, err := NewLMFAbfragen(a.pool).LadeNaechstenPlan(ctx, jetzt)
	if err != nil {
		return nil, err
	}
	heute := jetzt.In(schulzeit.Zone()).Format("2006-01-02")
	var tag *MonitorLMFTag
	for _, t := range termine {
		if t.Datum != heute {
			continue
		}
		if tag == nil {
			tag = &MonitorLMFTag{Art: t.Art, Datum: heute, Termine: []MonitorLMFTermin{}}
		}
		tag.Termine = append(tag.Termine, MonitorLMFTermin{Stunde: t.Stunde, Klassen: t.Klassen, Vermerk: t.Vermerk})
	}
	return tag, nil
}

// ladeMeistgelesene liefert die Titel, die in den letzten tage Tagen am häufigsten ausgeliehen
// wurden.
//
// Gezählt werden Ausleihen, nicht Leser: Die Lesehistorie trennt eine Ausleihe der
// Schülerbücherei einen Tag nach der Rückgabe von ihrem Leser (LesehistorieTageVorgabe). Eine
// Zählung nach Lesern sähe im Fenster fast nur, was gerade noch ausgeliehen ist, und ein Roman,
// den fünfzehn Kinder gelesen und zurückgebracht haben, stünde hinter einem, der bei dreien zu
// Hause liegt. Ein Klassensatz an eine Lehrkraft bleibt draußen: Er ist eine Dauerleihe.
func (a *MonitorAbfragen) ladeMeistgelesene(ctx context.Context, tage, anzahl int, nurMitCover bool) ([]MonitorTitel, error) {
	cover := "TRUE"
	if nurMitCover {
		cover = monitorMitCover()
	}
	return a.ladeTitelListe(ctx, `
		SELECT `+monitorSpalten+`
		FROM ausleihen a
		JOIN buecher_exemplare e ON e.id = a.exemplar_id
		JOIN buecher_titel bt ON bt.id = e.titel_id
		WHERE a.ausgeliehen_am >= NOW() - make_interval(days => $1::int)
		  -- Dauerleihen zählen nicht: Ein Klassensatz ist ein Vorgang, keine 30 Leser.
		  -- Bis Migration 125 fiel er von selbst heraus — er stand in einer anderen
		  -- Spalte, und die Zählung sah nur schueler_id. Seit alle Leser in einer Tabelle
		  -- stehen, muss die Regel dastehen, sonst führte das Klassenbuch der 7 den
		  -- Flur-Monitor an. Ein Kollege, der sich einen Roman mitnimmt, zählt weiter mit:
		  -- Er ist ein Leser wie jeder andere.
		  AND NOT a.ist_handapparat
		  AND `+cover+`
		  AND `+OeffentlichSichtbar("bt")+`
		GROUP BY bt.id, bt.titel, bt.autor, bt.cover_url, bt.isbn
		ORDER BY COUNT(*) DESC, bt.titel COLLATE deutsch ASC, bt.id
		LIMIT $2::int`, tage, anzahl)
}

// ladeNeuEingetroffene liefert die Titel mit Cover, deren erstes Exemplar der Bücherei zuletzt ins Haus kam. Der
// Tag, an dem ein Titel angelegt wurde, sagt das nicht: Die Übernahme aus der bisherigen Bibliothekssoftware legt alle am selben Tag an.
//
// Exemplare des Landes zählen nicht. Aus Mitteln der Lernmittelfreiheit kommen auch Lektüren und Bücher, deren
// Titel nicht als Lernmittel gekennzeichnet ist (ExemplarTopfSQL); neu im Regal der Bücherei ist davon keins.
// Gruppiert statt je Titel abgefragt: Bei 20.000 Titeln braucht das 40 ms statt 600.
func (a *MonitorAbfragen) ladeNeuEingetroffene(ctx context.Context, anzahl int) ([]MonitorTitel, error) {
	return a.ladeTitelListe(ctx, `
		SELECT `+monitorSpalten+`
		FROM buecher_titel bt
		JOIN (
			SELECT e.titel_id, MIN(e.zugang_am) AS am
			FROM buecher_exemplare e
			`+ExemplarTopfJoin+`
			WHERE `+exemplarTopfBelegtSQL+` IS DISTINCT FROM '`+mitteltopf.Land+`'
			GROUP BY e.titel_id
			HAVING bool_or(NOT e.ist_ausgesondert AND e.bestellstatus IS NULL)
		) buecherei ON buecherei.titel_id = bt.id
		WHERE `+monitorMitCover()+`
		  AND `+OeffentlichSichtbar("bt")+`
		ORDER BY buecherei.am DESC, bt.erstellt_am DESC, bt.titel COLLATE deutsch ASC, bt.id
		LIMIT $1::int`, anzahl)
}

// LadeNeueImKatalog liefert die Titel der Folie „Neu eingetroffen“ mit den Angaben, die der
// öffentliche Katalog zu einem Treffer zeigt, in der Reihenfolge der Folie. Damit öffnet der Katalog.
func (a *MonitorAbfragen) LadeNeueImKatalog(ctx context.Context) ([]KatalogTreffer, error) {
	neu, err := a.ladeNeuEingetroffene(ctx, monitorNeuAnzahl)
	if err != nil {
		return nil, fmt.Errorf("neu eingetroffene titel: %w", err)
	}
	ids := make([]string, 0, len(neu))
	for _, t := range neu {
		ids = append(ids, t.ID)
	}
	treffer, _, err := FindeImKatalog(ctx, a.pool, KatalogSuche{
		Sichtbar: OeffentlichSichtbar("bt"),
		TitelIDs: ids,
		Grenze:   monitorNeuAnzahl,
	})
	return treffer, err
}

// ladeTitelListe führt die Abfrage einer Folie aus und liest die monitorSpalten.
func (a *MonitorAbfragen) ladeTitelListe(ctx context.Context, query string, args ...any) ([]MonitorTitel, error) {
	rows, err := a.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	liste := []MonitorTitel{}
	for rows.Next() {
		var t MonitorTitel
		if err := rows.Scan(&t.ID, &t.Titel, &t.Autor, &t.CoverURL, &t.ISBN); err != nil {
			return nil, err
		}
		liste = append(liste, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return liste, nil
}
