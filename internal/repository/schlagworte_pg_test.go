package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Schlagworte am Titel gegen echtes Postgres: Die Regeln — vorhandene
// Schreibweise gewinnt, die Menge wird ersetzt, leer heißt leer — leben im SQL
// (lower()-Index, ON CONFLICT, DELETE … USING). pgxmock sähe davon nichts.

func resetSchlagworte(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	resetInventurDaten(t, pool)
	if _, err := pool.Exec(context.Background(), `TRUNCATE schlagworte CASCADE`); err != nil {
		t.Fatalf("Schlagworte leeren: %v", err)
	}
}

func legeSchlagwortTitelAn(t *testing.T, pool *pgxpool.Pool, titel string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO buecher_titel (titel) VALUES ($1) RETURNING id`, titel).Scan(&id); err != nil {
		t.Fatalf("Titel %q anlegen: %v", titel, err)
	}
	return id
}

func TestSetzeSchlagworte_VorhandeneSchreibweiseGewinnt(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()

	erster := legeSchlagwortTitelAn(t, pool, "Tintenherz")
	zweiter := legeSchlagwortTitelAn(t, pool, "Woodwalkers")

	if _, err := SetzeSchlagworte(ctx, pool, erster, []string{"Fantasy"}); err != nil {
		t.Fatalf("erster Titel: %v", err)
	}
	gespeichert, err := SetzeSchlagworte(ctx, pool, zweiter, []string{"fantasy", "  Magische \t Tiere  "})
	if err != nil {
		t.Fatalf("zweiter Titel: %v", err)
	}

	if want := []string{"Fantasy", "Magische Tiere"}; !slices.Equal(gespeichert, want) {
		t.Errorf("gespeichert = %q, erwartet %q — „fantasy“ muss das vorhandene „Fantasy“ treffen", gespeichert, want)
	}
	var anzahl int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schlagworte WHERE lower(wort) = 'fantasy'`).Scan(&anzahl); err != nil {
		t.Fatal(err)
	}
	if anzahl != 1 {
		t.Errorf("%d Zeilen für „fantasy“, erwartet 1 — eine zweite Schreibweise ist entstanden", anzahl)
	}
}

// Zwei Plätze speichern zugleich an zwei Titeln dieselben neuen Wörter, der eine in umgekehrter
// Folge. Ohne feste Folge beim Anlegen bricht Postgres etwa jede zweite Runde einen ab (40P01).
func TestSetzeSchlagworte_ZweiPlaetzeVerklemmenSichNicht(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()
	erster := legeSchlagwortTitelAn(t, pool, "Tintenherz")
	zweiter := legeSchlagwortTitelAn(t, pool, "Woodwalkers")

	for runde := range 20 {
		woerter := make([]string, 0, 6)
		for i := range 6 {
			woerter = append(woerter, fmt.Sprintf("Wort %d-%d", runde, i))
		}
		rueckwaerts := slices.Clone(woerter)
		slices.Reverse(rueckwaerts)

		var wg sync.WaitGroup
		for _, platz := range []struct {
			titelID string
			woerter []string
		}{{erster, woerter}, {zweiter, rueckwaerts}} {
			wg.Go(func() {
				if _, err := SetzeSchlagworte(ctx, pool, platz.titelID, platz.woerter); err != nil {
					t.Errorf("Runde %d: %v", runde, err)
				}
			})
		}
		wg.Wait()
	}
}

func TestSetzeSchlagworte_ErsetztDieMengeUndLeerEntferntAlle(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()
	id := legeSchlagwortTitelAn(t, pool, "Die drei ???")

	schritte := []struct {
		eingabe []string
		want    []string
	}{
		{[]string{"Krimi", "Pferde"}, []string{"Krimi", "Pferde"}},
		{[]string{"Pferde", "Freundschaft"}, []string{"Freundschaft", "Pferde"}},
		{[]string{}, []string{}},
	}
	for i, s := range schritte {
		gespeichert, err := SetzeSchlagworte(ctx, pool, id, s.eingabe)
		if err != nil {
			t.Fatalf("Schritt %d: %v", i+1, err)
		}
		gelesen, err := LadeSchlagworteDesTitels(ctx, pool, id)
		if err != nil {
			t.Fatalf("Schritt %d lesen: %v", i+1, err)
		}
		if !slices.Equal(gespeichert, s.want) || !slices.Equal(gelesen, s.want) {
			t.Errorf("Schritt %d: gespeichert %q, gelesen %q, erwartet %q", i+1, gespeichert, gelesen, s.want)
		}
		if gelesen == nil {
			t.Errorf("Schritt %d: nil statt leerer Liste — das Formular schickte „nichts gesagt“ zurück", i+1)
		}
	}
}

func TestSetzeSchlagworte_UnbekannterTitel(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()
	const unbekannt = "00000000-0000-0000-0000-000000000138"

	for _, eingabe := range [][]string{{"Fantasy"}, {}} {
		if _, err := SetzeSchlagworte(ctx, pool, unbekannt, eingabe); !errors.Is(err, ErrTitelNichtGefunden) {
			t.Errorf("Eingabe %q: Fehler %v, erwartet ErrTitelNichtGefunden", eingabe, err)
		}
	}
	// Lesen ebenso: „keine Schlagworte" wäre für eine falsche Kennung ein Scheinerfolg.
	if woerter, err := LadeSchlagworteDesTitels(ctx, pool, unbekannt); !errors.Is(err, ErrTitelNichtGefunden) {
		t.Errorf("Lesen: %q, Fehler %v, erwartet ErrTitelNichtGefunden", woerter, err)
	}
	var angelegt int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schlagworte`).Scan(&angelegt); err != nil {
		t.Fatal(err)
	}
	if angelegt != 0 {
		t.Errorf("%d Wörter angelegt, obwohl der Titel fehlt", angelegt)
	}
}

func TestSetzeSchlagworte_Grenzen(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()
	id := legeSchlagwortTitelAn(t, pool, "Grenzfall")

	zuViele := make([]string, SchlagworteJeTitelMax+1)
	for i := range zuViele {
		zuViele[i] = fmt.Sprintf("Wort %d", i)
	}
	if _, err := SetzeSchlagworte(ctx, pool, id, zuViele); !errors.Is(err, ErrSchlagwortUngueltig) {
		t.Errorf("%d Wörter: Fehler %v, erwartet ErrSchlagwortUngueltig", len(zuViele), err)
	}
	zuLang := strings.Repeat("ä", SchlagwortMaxZeichen+1)
	if _, err := SetzeSchlagworte(ctx, pool, id, []string{zuLang}); !errors.Is(err, ErrSchlagwortUngueltig) {
		t.Errorf("%d Zeichen: Fehler %v, erwartet ErrSchlagwortUngueltig", SchlagwortMaxZeichen+1, err)
	}
	// Genau an der Grenze: Die Datenbank zählt Zeichen, nicht Bytes — ein Umlaut ist eins.
	if _, err := SetzeSchlagworte(ctx, pool, id, []string{strings.Repeat("ä", SchlagwortMaxZeichen)}); err != nil {
		t.Errorf("%d Umlaute (an der Grenze): %v", SchlagwortMaxZeichen, err)
	}
	// So viele, wie die bisherige Bibliothekssoftware an einem Titel führen kann.
	altsoftware := make([]string, 282)
	for i := range altsoftware {
		altsoftware[i] = fmt.Sprintf("Pflanze %d", i)
	}
	if got, err := SetzeSchlagworte(ctx, pool, id, altsoftware); err != nil || len(got) != 282 {
		t.Errorf("282 Wörter wie in der bisherigen Bibliothekssoftware: %d gespeichert, Fehler %v", len(got), err)
	}
}

// Beim Zusammenführen zweier Titel kommen ihre Schlagworte zusammen, auch über die Grenze hinaus. Kürzen
// lässt sich die Liste dann Wort für Wort; länger wird sie nicht.
func TestSetzeSchlagworte_UeberDerGrenzeNurKuerzen(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()
	woerter := func(praefix string, n int) []string {
		liste := make([]string, n)
		for i := range liste {
			liste[i] = fmt.Sprintf("%s %03d", praefix, i)
		}
		return liste
	}
	ziel, quelle := legeSchlagwortTitelAn(t, pool, "Pflanzen"), legeSchlagwortTitelAn(t, pool, "Pflanzen")
	for id, liste := range map[string][]string{ziel: woerter("Alge", 200), quelle: woerter("Baum", 150)} {
		if _, err := SetzeSchlagworte(ctx, pool, id, liste); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := FuehreTitelZusammen(ctx, pool, TitelZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatal(err)
	}
	vereint, err := LadeSchlagworteDesTitels(ctx, pool, ziel)
	if err != nil || len(vereint) != 350 {
		t.Fatalf("nach dem Zusammenführen %d Schlagworte (%v), erwartet 350", len(vereint), err)
	}

	// Eins dazu: abgelehnt, und nichts ist verloren.
	if _, err := SetzeSchlagworte(ctx, pool, ziel, append(slices.Clone(vereint), "Pilz")); !errors.Is(err, ErrSchlagwortUngueltig) {
		t.Errorf("351 statt 350 Wörter: Fehler %v, erwartet ErrSchlagwortUngueltig", err)
	}
	if da, err := LadeSchlagworteDesTitels(ctx, pool, ziel); err != nil || !slices.Equal(da, vereint) {
		t.Errorf("nach der Ablehnung %d Schlagworte (%v), erwartet die 350 von vorher", len(da), err)
	}
	// Eins weg: gespeichert.
	if got, err := SetzeSchlagworte(ctx, pool, ziel, vereint[1:]); err != nil || !slices.Equal(got, vereint[1:]) {
		t.Errorf("349 statt 350 Wörter: %d gespeichert, Fehler %v", len(got), err)
	}
	// Die alte Länge ist danach keine mehr.
	if _, err := SetzeSchlagworte(ctx, pool, ziel, vereint); !errors.Is(err, ErrSchlagwortUngueltig) {
		t.Errorf("wieder 350 Wörter: Fehler %v, erwartet ErrSchlagwortUngueltig", err)
	}
}

func TestSchlagwortVorschlaege_HaeufigsteZuerstGekapptOhneWaisen(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()

	haeufig := []string{
		legeSchlagwortTitelAn(t, pool, "A"), legeSchlagwortTitelAn(t, pool, "B"), legeSchlagwortTitelAn(t, pool, "C"),
	}
	for _, id := range haeufig {
		if _, err := SetzeSchlagworte(ctx, pool, id, []string{"Zauberei"}); err != nil {
			t.Fatal(err)
		}
	}
	// Mehr Wörter als die Kappung, je an einem Titel — direkt geschrieben, weil ein
	// Titel über den Schreibpfad höchstens SchlagworteJeTitelMax trägt.
	sammel := legeSchlagwortTitelAn(t, pool, "Sammelband")
	if _, err := pool.Exec(ctx, `
		WITH neu AS (
			INSERT INTO schlagworte (wort)
			SELECT 'Wort ' || lpad(g::text, 4, '0') FROM generate_series(1, $1) g
			RETURNING id)
		INSERT INTO titel_schlagworte (titel_id, schlagwort_id) SELECT $2, id FROM neu`,
		schlagwortVorschlaegeMax+10, sammel); err != nil {
		t.Fatal(err)
	}
	// Eine Waise: angelegt, von keinem Titel getragen.
	if _, err := pool.Exec(ctx, `INSERT INTO schlagworte (wort) VALUES ('Tippfehlr')`); err != nil {
		t.Fatal(err)
	}

	vorschlaege, err := FindeSchlagwortVorschlaege(ctx, pool, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(vorschlaege) != schlagwortVorschlaegeMax {
		t.Fatalf("%d Vorschläge, erwartet die Kappung %d", len(vorschlaege), schlagwortVorschlaegeMax)
	}
	if erster := vorschlaege[0]; erster.Wort != "Zauberei" || erster.Titel != 3 {
		t.Errorf("erster Vorschlag %+v, erwartet Zauberei mit 3 Titeln — die Häufigsten zuerst", erster)
	}
	if zweiter := vorschlaege[1].Wort; zweiter != "Wort 0001" {
		t.Errorf("zweiter Vorschlag %q, erwartet „Wort 0001“ — bei gleicher Zahl alphabetisch", zweiter)
	}
	for _, v := range vorschlaege {
		if v.Wort == "Tippfehlr" {
			t.Error("ein Wort ohne Titel steht in den Vorschlägen")
		}
	}
}

// Wer tippt, bekommt Treffer über alle Wörter. Lüde das Feld nur die 500 Häufigsten, blieben die
// meisten Wörter aus der bisherigen Bibliothekssoftware ungezeigt, und wer „Pilz" tippt, sähe das vorhandene „Zwergpilze"
// nicht. Der Fall hier: ein seltenes Wort jenseits der Kappung, Anfangstreffer zuerst, dann
// die häufigsten; Verweise und Wörter ohne Titel nie; „%" ist Text; zerlegte Umlaute im
// Suchtext treffen; die Treffer einer Suche sind gekappt.
func TestSchlagwortVorschlaege_SucheUeberAlleWoerter(t *testing.T) {
	pool := pgTestPool(t)
	resetSchlagworte(t, pool)
	ctx := context.Background()

	sammel := legeSchlagwortTitelAn(t, pool, "Sammelband")
	if _, err := pool.Exec(ctx, `
		WITH neu AS (
			INSERT INTO schlagworte (wort)
			SELECT 'Wort ' || lpad(g::text, 4, '0') FROM generate_series(1, $1) g
			RETURNING id)
		INSERT INTO titel_schlagworte (titel_id, schlagwort_id) SELECT $2, id FROM neu`,
		schlagwortVorschlaegeMax+10, sammel); err != nil {
		t.Fatal(err)
	}
	for titel, woerter := range map[string][]string{
		"Pilzbuch":   {"Pilze", "Speisepilze", "Zwergpilze", "100% Wald", "V\u00f6gel"},
		"Kochbuch":   {"Speisepilze"},
		"Wanderbuch": {"Wald"},
	} {
		if _, err := SetzeSchlagworte(ctx, pool, legeSchlagwortTitelAn(t, pool, titel), woerter); err != nil {
			t.Fatal(err)
		}
	}
	// Ein Verweis auf „Pilze" und eine Waise: beide ohne Titel.
	if _, err := pool.Exec(ctx, `
		INSERT INTO schlagworte (wort, verweis_auf) SELECT 'Pilzkunde', id FROM schlagworte WHERE wort = 'Pilze';
		INSERT INTO schlagworte (wort) VALUES ('Pilzbefall')`); err != nil {
		t.Fatal(err)
	}

	woerter := func(suche string) []string {
		t.Helper()
		vorschlaege, err := FindeSchlagwortVorschlaege(ctx, pool, suche)
		if err != nil {
			t.Fatalf("Suche %+q: %v", suche, err)
		}
		var aus []string
		for _, v := range vorschlaege {
			aus = append(aus, v.Wort)
		}
		return aus
	}

	if slices.Contains(woerter(""), "Zwergpilze") {
		t.Fatal("Vorbedingung: „Zwergpilze“ steht schon unter den 500 Häufigsten — der Fall prüft dann nichts")
	}
	for _, fall := range []struct {
		suche string
		want  []string
	}{
		{"pilz", []string{"Pilze", "Speisepilze", "Zwergpilze"}},
		{"  PILZE ", []string{"Pilze", "Speisepilze", "Zwergpilze"}},
		{"%", []string{"100% Wald"}},
		{"Vo\u0308g", []string{"V\u00f6gel"}},
		{"gibt es nicht", nil},
	} {
		if got := woerter(fall.suche); !slices.Equal(got, fall.want) {
			t.Errorf("Suche %+q: %+q, erwartet %+q", fall.suche, got, fall.want)
		}
	}
	if n := len(woerter("wort")); n != schlagwortVorschlaegeSucheMax {
		t.Errorf("Suche „wort“: %d Treffer, erwartet die Kappung %d", n, schlagwortVorschlaegeSucheMax)
	}
}
