package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Jede Bewegung eines Exemplars stempelt letzte_bewegung_am, jede Ausleihe trägt erfasst_am.
// Der Wächter des Nachbuchens verlässt sich darauf: Ein Scan, der älter ist als die letzte
// Bewegung, wird gemeldet statt gebucht. Fehlt der Stempel an einem Schreiber, hält der Wächter
// dort still und bucht einen alten Scan über einen jüngeren Stand. Geprüft wird deshalb jeder
// Schreiber einzeln, an seiner Anweisung.
func TestBewegungsstempel_JederSchreiberSetztIhn(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	f := stempelAufbau(t, pool)
	loans := NewAusleihAbfragen(pool)

	stempel := func() *time.Time {
		var s *time.Time
		if err := pool.QueryRow(ctx, `SELECT letzte_bewegung_am FROM buecher_exemplare WHERE id = $1`, f.exemplarID).Scan(&s); err != nil {
			t.Fatalf("Stempel lesen: %v", err)
		}
		return s
	}
	if s := stempel(); s != nil {
		t.Fatalf("vor der ersten Bewegung muss der Stempel NULL sein, ist %v", s)
	}

	// Ausleihe: Stempel gesetzt, erfasst_am an der Ausleihe.
	tx := beginne(t, pool)
	loan, err := loans.LegeAn(ctx, tx, f.exemplarID, f.schuelerID, f.bearbeiterID, time.Now().AddDate(0, 0, 14), false)
	if err != nil {
		t.Fatalf("ausleihen: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	nachAusleihe := stempel()
	if nachAusleihe == nil {
		t.Fatal("Ausleihe setzt letzte_bewegung_am nicht")
	}
	var erfasst *time.Time
	if err := pool.QueryRow(ctx, `SELECT erfasst_am FROM ausleihen WHERE id = $1`, loan.ID).Scan(&erfasst); err != nil || erfasst == nil {
		t.Fatalf("erfasst_am an der Ausleihe fehlt: %v", err)
	}

	// Rückgabe: Stempel rückt vor.
	warte(t, pool)
	tx = beginne(t, pool)
	if err := loans.BucheRueckgabe(ctx, tx, loan.ID, f.bearbeiterID, false); err != nil {
		t.Fatalf("zurückgeben: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	nachRueckgabe := stempel()
	if nachRueckgabe == nil || !nachRueckgabe.After(*nachAusleihe) {
		t.Fatalf("Rückgabe rückt den Stempel nicht vor: %v → %v", nachAusleihe, nachRueckgabe)
	}

	// Aussonderung: Der Stempel rückt vor.
	warte(t, pool)
	if _, err := NewKatalogAbfragen(pool).AendereExemplarStatus(ctx, f.exemplarID, ExemplarStatusAenderung{Neu: ExemplarStatusStand{IstAusgesondert: true}, BearbeiterID: f.bearbeiterID}); err != nil {
		t.Fatalf("aussondern: %v", err)
	}
	nachAussonderung := stempel()
	if nachAussonderung == nil || !nachAussonderung.After(*nachRueckgabe) {
		t.Fatalf("Aussonderung rückt den Stempel nicht vor: %v → %v", nachRueckgabe, nachAussonderung)
	}

	// Rückholen: Stempel rückt vor.
	warte(t, pool)
	tx = beginne(t, pool)
	if _, err := HoleExemplarZurueck(ctx, tx, f.exemplarID, f.bearbeiterID); err != nil {
		t.Fatalf("zurückholen: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	nachRueckholen := stempel()
	if nachRueckholen == nil || !nachRueckholen.After(*nachAussonderung) {
		t.Fatalf("Rückholen rückt den Stempel nicht vor: %v → %v", nachAussonderung, nachRueckholen)
	}
}

// Der Stempel läuft nie rückwärts. Der Wächter des Nachbuchens weist Scans ab, die älter sind
// als die letzte Bewegung; setzte ein Schreiber den Stempel auf einen früheren Zeitpunkt
// zurück, gälte jeder Scan zwischen diesem Zeitpunkt und der letzten Bewegung wieder als frisch
// und buchte über den jüngeren Stand. Zwei Wege führen dorthin: ein Schreiber mit übergebenem
// Zeitpunkt (Nachbuchen) und ein Schreiber mit CURRENT_TIMESTAMP in einer Transaktion, die vor
// der letzten Bewegung begonnen hat.
func TestBewegungsstempel_LaeuftNieRueckwaerts(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	f := stempelAufbau(t, pool)
	stempel := stempelLeser(t, pool, f.exemplarID)
	jetzt := time.Now()
	vorDreissig, vorZwanzig, vorZehn := jetzt.Add(-30*time.Minute), jetzt.Add(-20*time.Minute), jetzt.Add(-10*time.Minute)

	tx := beginne(t, pool)
	loan, err := LegeAusleiheAn(ctx, tx, AusleiheNeu{
		ExemplarID:     f.exemplarID,
		LeserID:        f.schuelerID,
		BearbeiterID:   f.bearbeiterID,
		RueckgabeFrist: jetzt.AddDate(0, 0, 14),
		IstDauerleihe:  false,
		Zeitpunkt:      &vorDreissig,
	})
	if err != nil {
		t.Fatalf("ausleihen: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if err := StempleBewegungZum(ctx, pool, f.exemplarID, nil); err != nil {
		t.Fatalf("stempeln: %v", err)
	}
	zuletzt := stempel()

	if err := StempleBewegungZum(ctx, pool, f.exemplarID, &vorZehn); err != nil {
		t.Fatalf("früher stempeln: %v", err)
	}
	if s := stempel(); !s.Equal(zuletzt) {
		t.Errorf("StempleBewegungZum mit früherem Zeitpunkt: %v → %v", zuletzt, s)
	}

	tx = beginne(t, pool)
	if err := BucheRueckgabeZum(ctx, tx, loan.ID, f.bearbeiterID, false, &vorZwanzig); err != nil {
		t.Fatalf("zurückgeben: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if s := stempel(); !s.Equal(zuletzt) {
		t.Errorf("BucheRueckgabeZum mit früherem Zeitpunkt: %v → %v", zuletzt, s)
	}

	tx = beginne(t, pool)
	if _, err := HoleExemplarBeimNachbuchenZurueck(ctx, tx, f.exemplarID, f.bearbeiterID, vorZehn); err != nil {
		t.Fatalf("zurückholen: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if s := stempel(); !s.Equal(zuletzt) {
		t.Errorf("HoleExemplarZurueck mit früherem Zeitpunkt: %v → %v", zuletzt, s)
	}
}

func TestBewegungsstempel_LangeTransaktionSetztIhnNichtZurueck(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	f := stempelAufbau(t, pool)
	stempel := stempelLeser(t, pool, f.exemplarID)

	tx := beginne(t, pool)
	loan, err := LegeAusleiheAn(ctx, tx, AusleiheNeu{
		ExemplarID:     f.exemplarID,
		LeserID:        f.schuelerID,
		BearbeiterID:   f.bearbeiterID,
		RueckgabeFrist: time.Now().AddDate(0, 0, 14),
		IstDauerleihe:  false,
		Zeitpunkt:      nil,
	})
	if err != nil {
		t.Fatalf("ausleihen: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}

	lang := beginne(t, pool)
	defer db.Verwerfe(ctx, lang)
	if _, err := lang.Exec(ctx, `SELECT now()`); err != nil { // legt den Beginn der Transaktion fest
		t.Fatalf("now: %v", err)
	}
	warte(t, pool)
	if err := StempleBewegungZum(ctx, pool, f.exemplarID, nil); err != nil {
		t.Fatalf("stempeln: %v", err)
	}
	zuletzt := stempel()

	if _, _, err := meldeSchaden(ctx, lang, schadensMeldung{
		ausleiheID:   loan.ID,
		bearbeiterID: f.bearbeiterID,
		beschreibung: "Stempel-Test",
		art:          SchadensArtNichtZurueck,
		betrag:       1000,
	}); err != nil {
		t.Fatalf("Schaden melden: %v", err)
	}
	if err := lang.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if s := stempel(); !s.Equal(zuletzt) {
		t.Errorf("Schadensmeldung aus einer früher begonnenen Transaktion: %v → %v", zuletzt, s)
	}
}

// Dasselbe für die Bestandskorrektur der Buchmaske: Ihre Transaktion beginnt beim Speichern und
// wartet an den Zeilen der Exemplare, bis die Theke eine Rückgabe festgeschrieben hat.
func TestBewegungsstempel_BestandskorrekturSetztIhnNichtZurueck(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	f := stempelAufbau(t, pool)
	stempel := stempelLeser(t, pool, f.exemplarID)
	var titelID string
	if err := pool.QueryRow(ctx, `SELECT titel_id FROM buecher_exemplare WHERE id = $1`, f.exemplarID).Scan(&titelID); err != nil {
		t.Fatalf("Titel lesen: %v", err)
	}

	lang := beginne(t, pool)
	defer db.Verwerfe(ctx, lang)
	if _, err := lang.Exec(ctx, `SELECT now()`); err != nil { // legt den Beginn der Transaktion fest
		t.Fatalf("now: %v", err)
	}
	warte(t, pool)
	if err := StempleBewegungZum(ctx, pool, f.exemplarID, nil); err != nil {
		t.Fatalf("stempeln: %v", err)
	}
	zuletzt := stempel()

	if err := NewTitelAbfragen(pool).gleicheExemplareAn(ctx, lang, titelID, 1, 0, f.bearbeiterID); err != nil {
		t.Fatalf("Bestandskorrektur: %v", err)
	}
	if err := lang.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if s := stempel(); !s.Equal(zuletzt) {
		t.Errorf("Bestandskorrektur aus einer früher begonnenen Transaktion: %v → %v", zuletzt, s)
	}
}

// stempelLeser liest letzte_bewegung_am; NULL bricht ab, weil jeder Fall hier schon bewegt ist.
func stempelLeser(t *testing.T, pool *pgxpool.Pool, exemplarID string) func() time.Time {
	t.Helper()
	return func() time.Time {
		t.Helper()
		var s *time.Time
		if err := pool.QueryRow(context.Background(), `SELECT letzte_bewegung_am FROM buecher_exemplare WHERE id = $1`, exemplarID).Scan(&s); err != nil || s == nil {
			t.Fatalf("Stempel lesen: %v %v", s, err)
		}
		return *s
	}
}

// warte lässt die Uhr der Datenbank sichtbar weiterlaufen: CURRENT_TIMESTAMP hat Mikrosekunden,
// zwei Anweisungen in Folge können aber in derselben Auflösung liegen.
func warte(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `SELECT pg_sleep(0.01)`); err != nil {
		t.Fatalf("pg_sleep: %v", err)
	}
}

type stempelFall struct{ exemplarID, schuelerID, bearbeiterID string }

func stempelAufbau(t *testing.T, pool *pgxpool.Pool) stempelFall {
	t.Helper()
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var f stempelFall
	var titelID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Stem', 'Pel', $1, 'mitarbeiter', true) RETURNING id`,
		"stempel-"+suffix+"@schule.invalid").Scan(&f.bearbeiterID); err != nil {
		t.Fatalf("Mitarbeiter anlegen: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
		VALUES ($1, 'Anna', 'Bewegt', '07B', 2031) RETURNING id`, "S-"+suffix).Scan(&f.schuelerID); err != nil {
		t.Fatalf("Schüler anlegen: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO buecher_titel (titel, autor, medientyp, ist_lernmittel)
		VALUES ('Stempel-Testband', 'Prüfer', 'Buch', false) RETURNING id`).Scan(&titelID); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, einkaufspreis)
		VALUES ($1, $2, true, 10.00) RETURNING id`, titelID, "B-ST-"+suffix).Scan(&f.exemplarID); err != nil {
		t.Fatalf("Exemplar anlegen: %v", err)
	}
	return f
}

func beginne(t *testing.T, pool *pgxpool.Pool) pgx.Tx {
	t.Helper()
	tx, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	return tx
}

// Die Regel statt der Auswahl: Die Datenbank stempelt jeden Wechsel von ist_ausgesondert oder
// ist_ausleihbar, den ein Schreiber nicht selbst stempelt. Der Test oben prüft eine feste Liste
// von Schreibern; ein neuer Schreiber ohne Stempel bliebe dort grün. Geprüft wird hier an
// Anweisungen ohne Stempel, wie sie ein Schreiber schickt, der ihn vergisst.
func TestBewegungsstempel_ZustandswechselStempeltAuchOhneSchreiber(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	f := stempelAufbau(t, pool)
	stempel := func() *time.Time {
		var s *time.Time
		if err := pool.QueryRow(ctx, `SELECT letzte_bewegung_am FROM buecher_exemplare WHERE id = $1`, f.exemplarID).Scan(&s); err != nil {
			t.Fatalf("Stempel lesen: %v", err)
		}
		return s
	}
	roh := func(was, sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, f.exemplarID); err != nil {
			t.Fatalf("%s: %v", was, err)
		}
	}

	// „Verloren" (ohne Stempel in der Anweisung): der erste Stempel überhaupt.
	roh("verloren", `UPDATE buecher_exemplare SET ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'VERLUST' WHERE id = $1`)
	nachVerlust := stempel()
	if nachVerlust == nil {
		t.Fatal("Verloren ohne eigenen Stempel: letzte_bewegung_am bleibt NULL, der Wächter des Nachbuchens hält hier still")
	}

	// Reaktivieren (ohne Stempel in der Anweisung): rückt vor.
	warte(t, pool)
	roh("reaktivieren", `UPDATE buecher_exemplare SET ist_ausgesondert = false, ist_ausleihbar = true, aussonderung_grund = NULL WHERE id = $1`)
	nachReaktivierung := stempel()
	if nachReaktivierung == nil || !nachReaktivierung.After(*nachVerlust) {
		t.Fatalf("Reaktivieren rückt den Stempel nicht vor: %v → %v", nachVerlust, nachReaktivierung)
	}

	// Ein Update ohne Zustandswechsel stempelt nicht (Etiketten-Lauf, Notiz, Preis).
	warte(t, pool)
	roh("Etikett", `UPDATE buecher_exemplare SET etikett_gedruckt = true, zustand_notiz = 'Notiz' WHERE id = $1`)
	if s := stempel(); !s.Equal(*nachReaktivierung) {
		t.Fatalf("ein Update ohne Zustandswechsel hat gestempelt: %v → %v", nachReaktivierung, s)
	}

	// Ein Schreiber, der selbst mit der Zeit des Scans stempelt (Rückholen beim Nachbuchen),
	// behält seine Zeit: Die Datenbank überschreibt einen gesetzten Stempel nicht mit „jetzt";
	// sonst gälte jeder spätere Scan ohne Netz desselben Bandes als veraltet.
	warte(t, pool)
	roh("aussondern", `UPDATE buecher_exemplare SET ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'VERLUST' WHERE id = $1`)
	nachAussonderung := stempel()
	scan := nachAussonderung.Add(500 * time.Millisecond)
	tx := beginne(t, pool)
	if _, err := HoleExemplarBeimNachbuchenZurueck(ctx, tx, f.exemplarID, f.bearbeiterID, scan); err != nil {
		t.Fatalf("zurückholen mit Scan-Zeit: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if s := stempel(); !s.Equal(scan) {
		t.Fatalf("Rückholen mit Scan-Zeit: Stempel ist %v, erwartet die Scan-Zeit %v", s, scan)
	}
}
