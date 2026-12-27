package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/betrag"

	"github.com/jackc/pgx/v5"
)

// Schlagworte am Titel — frei eintragbar wie in
// der bisherigen Bibliothekssoftware, mit Vorschlägen aus dem Bestand. Diese Datei ist der eine Schreibpfad: Das
// Buchformular (PUT/POST /api/books) und der Bestellkorb
// (PUT /api/buecher/titel/{id}/schlagworte) rufen beide SetzeSchlagworte, die Auswahl in „Suche &
// Filter" ruft es je Titel (SetzeSchlagwortAnTiteln), damit die Regeln — Form, Grenzen, „vorhandene
// Schreibweise gewinnt" — an einer Stelle stehen.

const (
	// SchlagwortMaxZeichen hält die Datenbank selbst (chk_schlagwort_form); hier steht
	// sie, damit ein zu langes Wort als 400 mit Text ankommt statt als 500.
	SchlagwortMaxZeichen = 80
	// SchlagworteJeTitelMax begrenzt die Menge eines Titels. Die bisherige Bibliothekssoftware kennt keine Grenze, und
	// seine Daten brauchen mehr, als eine Eintragung von Hand je braucht: Ein Sachbuch trägt dort
	// Hunderte Schlagworte (Bäume, Algen, Pilze …). Eine Grenze bleibt: Ohne sie wäre ein Fehler im
	// Rufer (ein ganzer Text, am Komma zerlegt) eine Liste von Tausenden Wörtern.
	SchlagworteJeTitelMax = 300
	// schlagwortVorschlaegeMax kappt die Vorschlagsliste, die das Feld beim Öffnen lädt. Die
	// Häufigsten kommen zuerst; wer tippt, bekommt die Treffer über alle Wörter
	// (schlagwortVorschlaegeSucheMax).
	schlagwortVorschlaegeMax = 500
	// schlagwortVorschlaegeSucheMax kappt die Treffer einer Suche beim Tippen. Gesucht wird
	// über alle Wörter: die bisherige Bibliothekssoftware bringt über zehntausend mit, die meisten jenseits der 500
	// häufigsten; sie würden sonst nie angeboten. Wer „Pilz" tippt, sähe das vorhandene „Pilze"
	// nicht und legte ein zweites Wort an.
	schlagwortVorschlaegeSucheMax = 50
	// schlagwortTitelMax begrenzt, wie viele Titel auf einmal ein Schlagwort bekommen, wie
	// exemplarEigentumListeMax die Änderungen an Exemplaren.
	schlagwortTitelMax = 1000
)

// ErrSchlagwortUngueltig meldet eine Eingabe, die eine Grenze verletzt. Die Handler
// antworten mit 400 und reichen den Text weiter.
var ErrSchlagwortUngueltig = errors.New("schlagworte ungültig")

// schlagwortNormalform ist die Form, in der ein Wort gespeichert und verglichen wird: dieselbe
// wie bei den Titeltexten (TiteltextNormalform). Die DNB liefert Umlaute zerlegt; zerlegt und
// zusammengesetzt sehen gleich aus, sind für lower() und den eindeutigen Index aber zwei
// Wörter. Schreibweg, Vorschlag und die Suche der Pflegeseite nehmen diese eine Funktion.
func schlagwortNormalform(roh string) string {
	return TiteltextNormalform(roh)
}

// NormalisiereSchlagworte bringt eine Eingabe in die gespeicherte Form
// (schlagwortNormalform), Leeres fällt, Doppelte (ohne Rücksicht auf Groß- und
// Kleinschreibung) fallen — das erste gewinnt. Liefert nie nil, damit „keine Wörter" als
// leere Liste weitergeht und nicht als „nichts gesagt".
func NormalisiereSchlagworte(roh []string) ([]string, error) {
	woerter := make([]string, 0, len(roh))
	gesehen := make(map[string]bool, len(roh))
	for _, eingabe := range roh {
		wort := schlagwortNormalform(eingabe)
		if wort == "" {
			continue
		}
		if utf8.RuneCountInString(wort) > SchlagwortMaxZeichen {
			return nil, regelVerletzt(ErrSchlagwortUngueltig, "„%s …“ ist länger als %d Zeichen", kuerzeRunen(wort, 30), SchlagwortMaxZeichen)
		}
		schluessel := strings.ToLower(wort)
		if gesehen[schluessel] {
			continue
		}
		gesehen[schluessel] = true
		woerter = append(woerter, wort)
	}
	return woerter, nil
}

// pruefeSchlagwortzahl hält SchlagworteJeTitelMax an einem Titel, dessen Zeile der Rufer gesperrt hat.
// Das Zusammenführen zweier Titel legt ihre Schlagworte zusammen, auch über die Grenze hinaus; ein
// solcher Titel lässt sich kürzen, länger wird er nicht.
func pruefeSchlagwortzahl(ctx context.Context, tx pgx.Tx, titelID string, zahl int) error {
	if zahl <= SchlagworteJeTitelMax {
		return nil
	}
	var vorhanden int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM titel_schlagworte WHERE titel_id = $1`, titelID).Scan(&vorhanden); err != nil {
		return fmt.Errorf("schlagworte des titels zählen: %w", err)
	}
	if zahl > vorhanden {
		return regelVerletzt(ErrSchlagwortUngueltig, "höchstens %d Schlagworte je Titel, genannt waren %d", SchlagworteJeTitelMax, zahl)
	}
	return nil
}

// SchlagwortAufbereitung sagt, was SchlagworteAusFremddaten weggelassen hat.
type SchlagwortAufbereitung struct {
	Leer, ZuLang int  // weggelassene Wörter
	Gekuerzt     bool // mehr als SchlagworteJeTitelMax, die ersten sind geblieben
}

// SchlagworteAusFremddaten bringt die Schlagworte eines Titels aus der Übernahme in die
// Form, die SetzeSchlagworte annimmt — Wort für Wort, damit ein einzelnes leeres oder zu langes Wort nicht
// die ganze Liste kostet, wie es bei der Eingabe in der Maske richtig ist. Doppelte fallen ohne
// Rücksicht auf Groß- und Kleinschreibung, das erste gewinnt; über SchlagworteJeTitelMax bleiben
// die ersten. Die Form jedes Worts kommt aus NormalisiereSchlagworte — eine Regel für alle Türen.
func SchlagworteAusFremddaten(roh []string) ([]string, SchlagwortAufbereitung) {
	var auf SchlagwortAufbereitung
	woerter := make([]string, 0, len(roh))
	gesehen := make(map[string]bool, len(roh))
	for _, eingabe := range roh {
		norm, err := NormalisiereSchlagworte([]string{eingabe})
		switch {
		case err != nil:
			auf.ZuLang++
			continue
		case len(norm) == 0:
			auf.Leer++
			continue
		}
		if schluessel := strings.ToLower(norm[0]); !gesehen[schluessel] {
			gesehen[schluessel] = true
			woerter = append(woerter, norm[0])
		}
	}
	if len(woerter) > SchlagworteJeTitelMax {
		auf.Gekuerzt = true
		woerter = woerter[:SchlagworteJeTitelMax]
	}
	return woerter, auf
}

// SetzeSchlagworte ersetzt die Schlagworte eines Titels durch die genannten und liefert
// sie in der gespeicherten Schreibweise zurück. Eine leere Liste entfernt alle; wer
// nichts ändern will, ruft die Funktion nicht auf (die Aufrufer unterscheiden „nicht
// mitgeschickt" von „leer", siehe KatalogTitel.Schlagworte).
//
// Unbekannte Wörter werden angelegt. Ein Wort, das es in anderer Groß- und
// Kleinschreibung schon gibt, wird nicht neu angelegt: Wer „fantasy" tippt, bekommt das
// vorhandene „Fantasy". Sonst stünden nach einem Jahr drei Schreibweisen nebeneinander,
// und die Suche fände jeweils nur einen Teil.
//
// q ist der Pool oder eine laufende Transaktion; die Funktion öffnet ihre eigene (auf
// einer Transaktion ist das ein Savepoint). Der Titel wird gesperrt, damit zwei
// gleichzeitige Speichervorgänge nacheinander ersetzen statt sich zu vermischen.
func SetzeSchlagworte(ctx context.Context, q Datenbank, titelID string, roh []string) ([]string, error) {
	woerter, err := NormalisiereSchlagworte(roh)
	if err != nil {
		return nil, err
	}

	tx, err := q.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("schlagworte: transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	var gesperrt int
	err = tx.QueryRow(ctx, `SELECT 1 FROM buecher_titel WHERE id = $1 FOR UPDATE`, titelID).Scan(&gesperrt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTitelNichtGefunden
	}
	if err != nil {
		return nil, fmt.Errorf("schlagworte: titel sperren: %w", err)
	}
	if err := pruefeSchlagwortzahl(ctx, tx, titelID, len(woerter)); err != nil {
		return nil, err
	}

	// Anlegen, was es noch nicht gibt. Der Konflikt auf lower(wort) ist genau der Fall
	// „gibt es schon in anderer Schreibweise" — dann bleibt die vorhandene Zeile stehen.
	// In fester Folge: Zwei Plätze, die dieselben neuen Wörter in anderer Folge anlegen,
	// warteten sonst aufeinander, und Postgres bräche einen ab (40P01).
	geordnet := slices.Clone(woerter)
	slices.SortFunc(geordnet, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	if _, err := tx.Exec(ctx, `
		INSERT INTO schlagworte (wort)
		SELECT unnest($1::text[])
		ON CONFLICT (lower(wort)) DO NOTHING`, geordnet); err != nil {
		return nil, fmt.Errorf("schlagworte anlegen: %w", err)
	}

	// Die Menge des Titels ersetzen: Was nicht mehr genannt ist, fällt; was neu ist,
	// kommt dazu. Zwei Anweisungen statt einer schreibenden CTE — ein INSERT in einer CTE
	// ist für die übrige Anweisung unsichtbar, die neuen Wörter fehlten dann hier.
	//
	// Ein genanntes Wort kann ein Verweis sein („Tierfantasy" →
	// „Fantasy"): Am Titel hängt dann sein Ziel. COALESCE(verweis_auf, id) ist die eine
	// Stelle, an der das aufgelöst wird — in beiden Anweisungen gleich.
	if _, err := tx.Exec(ctx, `
		DELETE FROM titel_schlagworte ts
		WHERE ts.titel_id = $1
		  AND ts.schlagwort_id NOT IN (
		      SELECT coalesce(s.verweis_auf, s.id) FROM schlagworte s
		      WHERE lower(s.wort) = ANY (SELECT lower(w) FROM unnest($2::text[]) AS w))`,
		titelID, woerter); err != nil {
		return nil, fmt.Errorf("schlagworte entfernen: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO titel_schlagworte (titel_id, schlagwort_id)
		SELECT DISTINCT $1::uuid, coalesce(s.verweis_auf, s.id)
		FROM schlagworte s
		WHERE lower(s.wort) = ANY (SELECT lower(w) FROM unnest($2::text[]) AS w)
		ON CONFLICT DO NOTHING`,
		titelID, woerter); err != nil {
		return nil, fmt.Errorf("schlagworte verbinden: %w", err)
	}

	gespeichert, err := LadeSchlagworteDesTitels(ctx, tx, titelID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("schlagworte: commit: %w", err)
	}
	return gespeichert, nil
}

// SchlagwortAnTiteln gibt mehreren Titeln ein Schlagwort dazu; Entfernen nimmt es ihnen.
type SchlagwortAnTiteln struct {
	Wort      string
	TitelIDs  []string
	Entfernen bool
}

// SetzeSchlagwortAnTiteln ändert ein Schlagwort an allen genannten Titeln; ihre übrigen bleiben. Es
// liefert das Wort in der gespeicherten Schreibweise und die Titel, an denen sich etwas geändert hat.
// Alle oder keiner: Fehlt ein Titel, ändert sich nichts (ErrTitelNichtGefunden).
//
// SetzeSchlagworte ersetzt die Menge eines Titels. Die Titel sind deshalb gesperrt, bevor ihre Wörter
// gelesen werden: Was ein anderer Platz dazwischen einträgt, ginge sonst verloren.
func SetzeSchlagwortAnTiteln(ctx context.Context, q Datenbank, a SchlagwortAnTiteln) (wort string, geaendert []string, err error) {
	wort, err = einWort(a.Wort)
	if err != nil {
		return "", nil, err
	}
	if len(a.TitelIDs) > schlagwortTitelMax {
		return "", nil, regelVerletzt(ErrSchlagwortUngueltig, "höchstens %s Titel auf einmal, genannt waren %s", betrag.Ganzzahl(schlagwortTitelMax), betrag.Ganzzahl(len(a.TitelIDs)))
	}
	tx, err := q.Begin(ctx)
	if err != nil {
		return "", nil, fmt.Errorf("schlagwort an titeln: transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	titelIDs, err := sperreTitel(ctx, tx, a.TitelIDs)
	if err != nil {
		return "", nil, err
	}
	// Aufgelöst wie in SetzeSchlagworte: Die vorhandene Schreibweise gilt, bei einem Verweis sein Ziel.
	if err := tx.QueryRow(ctx, `
		SELECT coalesce((
			SELECT coalesce(ziel.wort, s.wort)
			FROM schlagworte s LEFT JOIN schlagworte ziel ON ziel.id = s.verweis_auf
			WHERE lower(s.wort) = lower($1)), $1)`, wort).Scan(&wort); err != nil {
		return "", nil, fmt.Errorf("schlagwort an titeln: schreibweise lesen: %w", err)
	}

	geaendert = []string{}
	for _, id := range titelIDs {
		neu, err := aendereSchlagwortAmTitel(ctx, tx, id, wort, a.Entfernen)
		if err != nil {
			return "", nil, err
		}
		if neu {
			geaendert = append(geaendert, id)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", nil, fmt.Errorf("schlagwort an titeln: commit: %w", err)
	}
	return wort, geaendert, nil
}

// aendereSchlagwortAmTitel gibt einem gesperrten Titel das Wort dazu oder nimmt es ihm. Es sagt, ob sich
// etwas geändert hat.
func aendereSchlagwortAmTitel(ctx context.Context, tx pgx.Tx, titelID, wort string, entfernen bool) (bool, error) {
	woerter, err := LadeSchlagworteDesTitels(ctx, tx, titelID)
	if err != nil {
		return false, err
	}
	if slices.Contains(woerter, wort) != entfernen {
		return false, nil
	}
	if entfernen {
		woerter = slices.DeleteFunc(woerter, func(w string) bool { return w == wort })
	} else {
		woerter = append(woerter, wort)
	}
	if _, err := SetzeSchlagworte(ctx, tx, titelID, woerter); err != nil {
		return false, err
	}
	return true, nil
}

// sperreTitel sperrt die Titel in fester Reihenfolge, damit sich zwei Änderungen mit überlappender
// Auswahl nicht verklemmen, und liefert jeden einmal. Fehlt einer, ist es ErrTitelNichtGefunden.
func sperreTitel(ctx context.Context, tx pgx.Tx, ids []string) ([]string, error) {
	var gewaehlt int
	if err := tx.QueryRow(ctx, `SELECT count(DISTINCT k)::int FROM unnest($1::uuid[]) k`, ids).Scan(&gewaehlt); err != nil {
		return nil, fmt.Errorf("titel zählen: %w", err)
	}
	rows, err := tx.Query(ctx, `SELECT id::text FROM buecher_titel WHERE id = ANY($1::uuid[]) ORDER BY id FOR UPDATE`, ids)
	if err != nil {
		return nil, fmt.Errorf("titel sperren: %w", err)
	}
	gesperrt, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("titel sperren: %w", err)
	}
	if len(gesperrt) != gewaehlt {
		return nil, ErrTitelNichtGefunden
	}
	return gesperrt, nil
}

// LadeSchlagworteDesTitels liefert die Schlagworte eines Titels alphabetisch, in der
// gespeicherten Schreibweise. Ohne Wörter eine leere Liste, nie nil: Das Formular
// schickt, was es gelesen hat, zurück — und „leer" muss dort als [] ankommen, nicht als
// „nichts gesagt".
//
// Ein unbekannter Titel ist ErrTitelNichtGefunden, keine leere Liste: Die Abfrage geht
// vom Titel aus, und ohne Titel gibt es keine Zeile. Sonst bekäme ein Aufrufer mit einer
// falschen Kennung „keine Schlagworte" als Erfolg gemeldet.
func LadeSchlagworteDesTitels(ctx context.Context, q Datenbank, titelID string) ([]string, error) {
	var woerter []string
	err := q.QueryRow(ctx, `
		SELECT coalesce(array_agg(s.wort ORDER BY lower(s.wort) COLLATE deutsch) FILTER (WHERE s.id IS NOT NULL), '{}')
		FROM buecher_titel t
		LEFT JOIN titel_schlagworte ts ON ts.titel_id = t.id
		LEFT JOIN schlagworte s ON s.id = ts.schlagwort_id
		WHERE t.id = $1
		GROUP BY t.id`, titelID).Scan(&woerter)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTitelNichtGefunden
	}
	if err != nil {
		return nil, fmt.Errorf("schlagworte des titels lesen: %w", err)
	}
	return woerter, nil
}

// SchlagwortZahl ist ein Vorschlag: das Wort und wie viele Titel es tragen.
type SchlagwortZahl struct {
	Wort  string `json:"wort"`
	Titel int    `json:"titel"`
}

// FindeSchlagwortVorschlaege liefert die Wörter, die mindestens ein Titel trägt. Ohne Suche die
// häufigsten zuerst, gekappt auf schlagwortVorschlaegeMax. Mit Suche die Wörter, die den
// Text enthalten — über alle Wörter, ohne Rücksicht auf Groß- und Kleinschreibung, wie die
// Suche der Pflegeseite (strpos über lower(), kein LIKE-Joker) —, die mit dem Text
// beginnen zuerst, dann die häufigsten, gekappt auf schlagwortVorschlaegeSucheMax.
//
// Ein Wort ohne Titel fehlt mit Absicht: Es entsteht, wenn jemand ein Wort anlegt und
// wieder entfernt — meist ein Tippfehler, der nicht als Vorschlag weiterleben soll.
// Verweise tragen keine Titel und fehlen deshalb ebenso; wer einen tippt, bekommt beim
// Speichern sein Ziel (SetzeSchlagworte).
func FindeSchlagwortVorschlaege(ctx context.Context, q Datenbank, suche string) ([]SchlagwortZahl, error) {
	suche = schlagwortNormalform(suche)
	grenze := schlagwortVorschlaegeMax
	if suche != "" {
		grenze = schlagwortVorschlaegeSucheMax
	}
	rows, err := q.Query(ctx, `
		SELECT s.wort, count(*)::int AS titel
		FROM schlagworte s
		JOIN titel_schlagworte ts ON ts.schlagwort_id = s.id
		WHERE $1 = '' OR strpos(lower(s.wort), lower($1)) > 0
		GROUP BY s.id, s.wort
		ORDER BY strpos(lower(s.wort), lower($1)) = 1 DESC, count(*) DESC, lower(s.wort) COLLATE deutsch
		LIMIT $2`, suche, grenze)
	if err != nil {
		return nil, fmt.Errorf("schlagwort-vorschläge lesen: %w", err)
	}
	vorschlaege, err := pgx.CollectRows(rows, pgx.RowToStructByPos[SchlagwortZahl])
	if err != nil {
		return nil, fmt.Errorf("schlagwort-vorschläge lesen: %w", err)
	}
	return vorschlaege, nil
}
