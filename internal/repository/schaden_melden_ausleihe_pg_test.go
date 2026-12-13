package repository

import (
	"bibliothek/internal/db"
	"bibliothek/internal/testdaten"
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Bleibt das Formular der Schadensmeldung offen, während das Buch zurückgegeben und neu
// ausgeliehen wird, sondert „Melden" das jetzt verliehene Exemplar nicht aus.
func TestSchadenMelden_InzwischenNeuVerliehen(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewSchadensAbfragen(pool)

	ex := legeSignaturMitExemplarenAn(t, pool, "RaceTest", 1)
	copyID := ex[0]
	schuelerA := legeSchuelerAn(t, pool, "RACE-A", "Anna", "7a")
	schuelerB := legeSchuelerAn(t, pool, "RACE-B", "Ben", "7b")
	bearbeiter := legeBearbeiterAn(t, pool)

	// Ausleihe 1 an Schüler A (die im Schadensformular referenzierte).
	alteLoan := legeAusleiheAn(t, pool, copyID, schuelerA, bearbeiter)
	// A gibt zurück, B leiht neu aus (die Ausleihe, die es zu schützen gilt).
	bucheRueckgabe(t, pool, alteLoan)
	legeAusleiheAn(t, pool, copyID, schuelerB, bearbeiter)

	// Der verspätete Klick auf „Schaden melden" nennt die alte Ausleihe.
	_, _, err := repo.Melde(ctx, alteLoan, bearbeiter, "Kaffeefleck", SchadensArtBeschaedigt, 500)
	if !errors.Is(err, ErrExemplarNeuVerliehen) {
		t.Fatalf("repo.Melde(…) = %v, erwartet ErrExemplarNeuVerliehen", err)
	}

	// Das Exemplar bleibt im Bestand, und die Ausleihe von B läuft weiter.
	if ausgesondert := ausgesonderteZahl(t, pool, []string{copyID}); ausgesondert != 0 {
		t.Error("Exemplar wurde trotz neuer Ausleihe ausgesondert")
	}
	var aktiveLoans int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM ausleihen WHERE exemplar_id = $1 AND rueckgabe_am IS NULL`, copyID).Scan(&aktiveLoans); err != nil {
		t.Fatal(err)
	}
	if aktiveLoans != 1 {
		t.Errorf("B's aktive Ausleihe = %d, erwartet 1", aktiveLoans)
	}
}

// Dieselbe späte Meldung an einem Gerät, das danach bei einem anderen verloren ging: Es bleibt
// verloren. Daran erkennt „Wieder freigeben“, dass dessen Forderung „nicht zurückgegeben“ zu
// stornieren ist; als defekt käme das Gerät zurück, und die Forderung bliebe offen.
func TestSchadenMelden_VerlorenesGeraetBleibtVerloren(t *testing.T) {
	ctx := context.Background()
	tx := beginne(t, pgTestPool(t))
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()
	geraet, _, bearbeiter := geraeteAufbau(t, tx, "verloren-spaet")
	leihe := func(nachname string, zurueck bool) string {
		t.Helper()
		var id string
		if err := tx.QueryRow(ctx, `
			WITH kind AS (INSERT INTO leser (vorname, nachname, art, klasse, barcode_id, abgaenger_jahr)
				VALUES ('Probe', $1, 'schueler', '07F1', $1, 2030) RETURNING id)
			INSERT INTO ausleihen (geraet_id, schueler_id, bearbeiter_id, rueckgabe_frist, rueckgabe_am)
			SELECT $2::uuid, id, $3::uuid, CURRENT_DATE + 14, CASE WHEN $4::boolean THEN CURRENT_TIMESTAMP END FROM kind
			RETURNING id::text`, nachname, geraet, bearbeiter, zurueck).Scan(&id); err != nil {
			t.Fatalf("Ausleihe anlegen: %v", err)
		}
		return id
	}
	melde := func(ausleihe string, art SchadensArt) {
		t.Helper()
		if _, _, err := meldeSchaden(ctx, tx, schadensMeldung{ausleiheID: ausleihe, bearbeiterID: bearbeiter,
			beschreibung: "Probe", art: art, betrag: 500, weg: AussonderungsWegSchaden}); err != nil {
			t.Fatalf("meldeSchaden(%s) = %v", art, err)
		}
	}
	frueher, jetzt := leihe("Frueher", true), leihe("Jetzt", false)
	melde(jetzt, SchadensArtNichtZurueck)
	melde(frueher, SchadensArtBeschaedigt)

	zurueck, befund, err := holeVerlorenesGeraetZurueck(ctx, tx, geraet, bearbeiter)
	if err != nil || !zurueck || befund.StornierteForderungen != 1 {
		t.Errorf("holeVerlorenesGeraetZurueck(…) = %v, %d Forderungen storniert, %v; erwartet true, 1", zurueck, befund.StornierteForderungen, err)
	}
}

// Dasselbe an einem Buch. Nur mit dem Grund VERLUST bringt „Gefunden“ es in den Umlauf zurück und
// storniert die Forderung „nicht zurückgegeben“.
func TestSchadenMelden_VerlorenesBuchBleibtVerloren(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewSchadensAbfragen(pool)

	exemplar := legeSignaturMitExemplarenAn(t, pool, "VerlorenSpaet", 1)[0]
	bearbeiter := legeBearbeiterAn(t, pool)
	frueher := legeAusleiheAn(t, pool, exemplar, legeSchuelerAn(t, pool, "VSP-A", "Anna", "7a"), bearbeiter)
	bucheRueckgabe(t, pool, frueher)
	jetzt := legeAusleiheAn(t, pool, exemplar, legeSchuelerAn(t, pool, "VSP-B", "Ben", "7b"), bearbeiter)

	if _, _, err := repo.Melde(ctx, jetzt, bearbeiter, "nicht abgegeben", SchadensArtNichtZurueck, 1500); err != nil {
		t.Fatalf("Verlust melden: %v", err)
	}
	if _, _, err := repo.Melde(ctx, frueher, bearbeiter, "Kaffeefleck", SchadensArtBeschaedigt, 500); err != nil {
		t.Fatalf("späte Meldung an der früheren Ausleihe: %v", err)
	}
	if grund := aussonderungsGrund(t, pool, exemplar); grund != "VERLUST" {
		t.Errorf("aussonderung_grund = %q, erwartet VERLUST", grund)
	}
	gefunden, befund, err := NewInventurAbfragen(pool).MarkiereVerlustAlsGefunden(ctx, exemplar, bearbeiter)
	if err != nil || !gefunden || befund.StornierteForderungen != 1 {
		t.Errorf("MarkiereVerlustAlsGefunden(…) = %v, %d Forderungen storniert, %v; erwartet true, 1", gefunden, befund.StornierteForderungen, err)
	}
}

// Schadensmeldung und Ausleihe im selben Augenblick: Die Theke hat das zurückgegebene Buch oder
// Gerät unter der Sperre seiner Zeile neu verliehen und noch nicht abgeschlossen, als die Meldung
// an der alten Ausleihe kommt. Die Meldung wartet auf die Zeile und findet danach die neue
// Ausleihe. Zählte sie vorher, sähe sie keine und stellte nach dem Abschluss der Theke ein
// verliehenes Exemplar still.
func TestSchadenMelden_GleichzeitigeAusleiheGehtVor(t *testing.T) {
	for _, fall := range []struct{ name, tabelle, spalte string }{
		{"Buch", "buecher_exemplare", "exemplar_id"},
		{"Gerät", "geraete", "geraet_id"},
	} {
		t.Run(fall.name, func(t *testing.T) {
			pool := pgTestPool(t)
			resetInventurDaten(t, pool)
			ctx := context.Background()
			repo := NewSchadensAbfragen(pool)
			schuelerA := legeSchuelerAn(t, pool, "GLZ-A", "Anna", "7a")
			schuelerB := legeSchuelerAn(t, pool, "GLZ-B", "Ben", "7b")
			bearbeiter := legeBearbeiterAn(t, pool)

			var gegenstand string
			if fall.tabelle == "geraete" {
				if err := pool.QueryRow(ctx, `INSERT INTO geraete (modellname, barcode_id) VALUES ('Tablet', 'G-GLZ') RETURNING id`).Scan(&gegenstand); err != nil {
					t.Fatalf("Gerät anlegen: %v", err)
				}
				t.Cleanup(func() {
					for _, sql := range []string{
						`DELETE FROM schadensfaelle WHERE geraet_id = $1`,
						`DELETE FROM ausleihen WHERE geraet_id = $1`,
						`DELETE FROM geraete WHERE id = $1`,
					} {
						if _, err := pool.Exec(context.Background(), sql, gegenstand); err != nil {
							t.Errorf("Gerät aufräumen (%s): %v", sql, err)
						}
					}
				})
			} else {
				gegenstand = legeSignaturMitExemplarenAn(t, pool, "Gleichzeitig", 1)[0]
			}
			var alte string
			if err := pool.QueryRow(ctx, `INSERT INTO ausleihen (`+fall.spalte+`, schueler_id, rueckgabe_frist, rueckgabe_am)
				VALUES ($1, $2, CURRENT_DATE + 14, now()) RETURNING id`, gegenstand, schuelerA).Scan(&alte); err != nil {
				t.Fatalf("zurückgegebene Ausleihe: %v", err)
			}

			theke := beginne(t, pool)
			defer db.Verwerfe(ctx, theke)
			if _, err := theke.Exec(ctx, `SELECT 1 FROM `+fall.tabelle+` WHERE id = $1 FOR UPDATE`, gegenstand); err != nil {
				t.Fatalf("Zeile sperren: %v", err)
			}
			if _, err := theke.Exec(ctx, `INSERT INTO ausleihen (`+fall.spalte+`, schueler_id, rueckgabe_frist)
				VALUES ($1, $2, CURRENT_DATE + 14)`, gegenstand, schuelerB); err != nil {
				t.Fatalf("neue Ausleihe: %v", err)
			}

			fertig := make(chan error, 1)
			go func() {
				_, _, err := repo.Melde(ctx, alte, bearbeiter, "Riss im Einband", SchadensArtBeschaedigt, 500)
				fertig <- err
			}()
			ueberschneidung(t, pool, theke, fertig)
			if err := theke.Commit(ctx); err != nil {
				t.Fatalf("Theke abschließen: %v", err)
			}
			if err := <-fertig; !errors.Is(err, ErrExemplarNeuVerliehen) {
				t.Errorf("Meldung: Fehler %v, erwartet ErrExemplarNeuVerliehen", err)
			}
			var stillgelegt bool
			if err := pool.QueryRow(ctx, `SELECT ist_ausgesondert OR NOT ist_ausleihbar FROM `+fall.tabelle+` WHERE id = $1`,
				gegenstand).Scan(&stillgelegt); err != nil {
				t.Fatalf("Stand lesen: %v", err)
			}
			if stillgelegt {
				t.Error("verliehen und stillgelegt zugleich")
			}
		})
	}
}

// Die Prüfung auf eine neue Ausleihe hält den gewöhnlichen Fall nicht auf: Ein Schaden an der
// eigenen, noch laufenden Ausleihe geht durch.
func TestSchadenMelden_Normalfall(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewSchadensAbfragen(pool)

	ex := legeSignaturMitExemplarenAn(t, pool, "NormalTest", 1)
	copyID := ex[0]
	schueler := legeSchuelerAn(t, pool, "NORM-A", "Cora", "8a")
	bearbeiter := legeBearbeiterAn(t, pool)
	loan := legeAusleiheAn(t, pool, copyID, schueler, bearbeiter)

	schadensID, _, err := repo.Melde(ctx, loan, bearbeiter, "Riss im Einband", SchadensArtBeschaedigt, 300)
	if err != nil {
		t.Fatalf("regulärer Schaden abgelehnt: %v", err)
	}
	if schadensID == "" {
		t.Error("keine Schadens-ID zurückgegeben")
	}
	if ausgesondert := ausgesonderteZahl(t, pool, []string{copyID}); ausgesondert != 1 {
		t.Error("Exemplar wurde nicht ausgesondert")
	}
	if grund := aussonderungsGrund(t, pool, copyID); grund != "BESCHAEDIGUNG" {
		t.Errorf("aussonderung_grund = %q, erwartet BESCHAEDIGUNG", grund)
	}
}

// Endet die Karenz eines Ehemaligen, während seine Akte offen steht, entsteht keine Forderung mehr:
// Niemand könnte sie ihm zustellen, und unbezahlt hielte sie den anonymisierten Datensatz fest.
func TestSchadenMelden_AnonymisierterSchuldner(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	exemplar := legeSignaturMitExemplarenAn(t, pool, "AnonymTest", 1)[0]
	schueler := legeSchuelerAn(t, pool, "ANON-A", "Cora", "10a")
	bearbeiter := legeBearbeiterAn(t, pool)
	ausleihe := legeAusleiheAn(t, pool, exemplar, schueler, bearbeiter)
	for _, sql := range []string{
		`UPDATE ausleihen SET rueckgabe_am = now() - interval '200 days', ausgeliehen_am = now() - interval '230 days' WHERE schueler_id = $1`,
		`UPDATE leser SET ist_abgaenger = true, abgaenger_seit = now() - interval '200 days' WHERE id = $1`,
	} {
		if _, err := pool.Exec(ctx, sql, schueler); err != nil {
			t.Fatalf("Ehemaligen vorbereiten: %v", err)
		}
	}
	if n, err := AnonymisiereSchueler(ctx, pool, 90); err != nil || n == 0 {
		t.Fatalf("AnonymisiereSchueler = %d, %v, erwartet mindestens einen", n, err)
	}

	if _, _, err := NewSchadensAbfragen(pool).Melde(ctx, ausleihe, bearbeiter, "Wasserschaden", SchadensArtBeschaedigt, 500); !errors.Is(err, ErrSchuldnerAnonymisiert) {
		t.Errorf("Melde = %v, erwartet ErrSchuldnerAnonymisiert", err)
	}
	if n := ausgesonderteZahl(t, pool, []string{exemplar}); n != 0 {
		t.Errorf("%d Exemplare ausgesondert, erwartet 0: Die Meldung ist abgelehnt", n)
	}
}

// Trennt der Nachtlauf die Person von der Ausleihe, während ihre Akte offen steht, entsteht keine
// Forderung ohne Person: Sie stünde in keiner Akte und käme auf keinen Bescheid.
func TestSchadenMelden_PersonVonDerAusleiheGetrennt(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	exemplar := legeSignaturMitExemplarenAn(t, pool, "GetrenntTest", 1)[0]
	bearbeiter := legeBearbeiterAn(t, pool)
	ausleihe := legeAusleiheAn(t, pool, exemplar, legeSchuelerAn(t, pool, "GETR-A", "Cora", "8a"), bearbeiter)
	if _, err := pool.Exec(ctx, `
		UPDATE ausleihen SET rueckgabe_am = now() - interval '100 days', ausgeliehen_am = now() - interval '130 days'
		WHERE id = $1`, ausleihe); err != nil {
		t.Fatalf("alte Ausleihe vorbereiten: %v", err)
	}
	if n, err := TrenneAusleihenVomLeser(ctx, pool, false, 90); err != nil || n != 1 {
		t.Fatalf("TrenneAusleihenVomLeser = %d, %v, erwartet 1", n, err)
	}

	if _, _, err := NewSchadensAbfragen(pool).Melde(ctx, ausleihe, bearbeiter, "Wasserschaden", SchadensArtBeschaedigt, 500); !errors.Is(err, ErrAusleiheWeg) {
		t.Errorf("Melde = %v, erwartet ErrAusleiheWeg", err)
	}
	if n := ausgesonderteZahl(t, pool, []string{exemplar}); n != 0 {
		t.Errorf("%d Exemplare ausgesondert, erwartet 0: Die Meldung ist abgelehnt", n)
	}
}

// Ein doppelt abgeschickter Klick auf „Schaden melden" mit derselben Ausleihe belastet den
// Schüler nicht zweimal: Der zweite Aufruf liefert den vorhandenen Schadensfall, und es
// entsteht genau einer. Die Sperre auf der Zeile der Ausleihe (FOR UPDATE) reiht auch zwei
// gleichzeitige Transaktionen hintereinander.
func TestSchadenMelden_Idempotent(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewSchadensAbfragen(pool)

	ex := legeSignaturMitExemplarenAn(t, pool, "IdemTest", 1)
	copyID := ex[0]
	schueler := legeSchuelerAn(t, pool, "IDEM-A", "Dora", "9a")
	bearbeiter := legeBearbeiterAn(t, pool)
	loan := legeAusleiheAn(t, pool, copyID, schueler, bearbeiter)

	id1, _, err := repo.Melde(ctx, loan, bearbeiter, "Wasserschaden", SchadensArtBeschaedigt, 750)
	if err != nil {
		t.Fatalf("erster Report abgelehnt: %v", err)
	}
	id2, _, err := repo.Melde(ctx, loan, bearbeiter, "Wasserschaden", SchadensArtBeschaedigt, 750)
	if err != nil {
		t.Fatalf("zweiter Report (Doppelklick) abgelehnt: %v", err)
	}
	if id1 != id2 {
		t.Errorf("Doppelklick erzeugte einen zweiten Schadensfall: %q vs %q", id1, id2)
	}

	var anzahl int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM schadensfaelle WHERE ausleihe_id = $1`, loan).Scan(&anzahl); err != nil {
		t.Fatal(err)
	}
	if anzahl != 1 {
		t.Errorf("anzahl = %d, erwartet genau 1 Schadensfall für die Ausleihe (Doppelbelastung des Schülers)", anzahl)
	}
}

func legeSchuelerAn(t *testing.T, pool *pgxpool.Pool, barcode, vorname, klasse string) string {
	t.Helper()
	id := testdaten.LegeSchuelerAn(t, pool, barcode, vorname, klasse)
	return id
}

func legeBearbeiterAn(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	id := testdaten.LegeKontoAn(t, pool, "Bibliotheks", "Kraft", "dmg@example.org", "mitarbeiter", true)
	return id
}

func legeAusleiheAn(t *testing.T, pool *pgxpool.Pool, copyID, schuelerID, bearbeiterID string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, rueckgabe_frist)
		 VALUES ($1, $2, $3, CURRENT_DATE + 14) RETURNING id`, copyID, schuelerID, bearbeiterID).Scan(&id); err != nil {
		t.Fatalf("Ausleihe anlegen: %v", err)
	}
	return id
}

func bucheRueckgabe(t *testing.T, pool *pgxpool.Pool, ausleiheID string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`UPDATE ausleihen SET rueckgabe_am = CURRENT_TIMESTAMP WHERE id = $1`, ausleiheID); err != nil {
		t.Fatalf("Rückgabe buchen: %v", err)
	}
}

// Der Schadensfall wird dem Schuldner der Ausleihe zugeschrieben. Eine Kennung des Schuldners
// nimmt SchadensAbfragen.Melde nicht entgegen; dass die mitgeschickte schueler_id der Anfrage
// folgenlos bleibt, prüft internal/api/schaden/schaden_schuldner_pg_test.go an der Route.
func TestSchadenMelden_SchuldnerAusAusleihe(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewSchadensAbfragen(pool)

	ex := legeSignaturMitExemplarenAn(t, pool, "BindTest", 1)
	copyID := ex[0]
	echterSchuldner := legeSchuelerAn(t, pool, "BIND-A", "Anna", "7a")
	fremder := legeSchuelerAn(t, pool, "BIND-B", "Ben", "7b")
	bearbeiter := legeBearbeiterAn(t, pool)

	loan := legeAusleiheAn(t, pool, copyID, echterSchuldner, bearbeiter)

	schadensID, _, err := repo.Melde(ctx, loan, bearbeiter, "Riss", SchadensArtBeschaedigt, 400)
	if err != nil {
		t.Fatalf("Melde: %v", err)
	}

	var gebucht string
	if err := pool.QueryRow(ctx,
		`SELECT schueler_id::text FROM schadensfaelle WHERE id = $1`, schadensID).Scan(&gebucht); err != nil {
		t.Fatalf("Schadensfall lesen: %v", err)
	}
	if gebucht != echterSchuldner {
		t.Errorf("Schaden muss dem Ausleiher (%s) angelastet werden, nicht einem anderen Schüler (%s) — war %s",
			echterSchuldner, fremder, gebucht)
	}
}

// Bleibt die Akte offen, während das Buch an einem anderen Platz zurückkommt, steht die
// Ausleihe dort weiter in der Liste. „Nicht zurückgegeben" auf diese Zeile darf das Buch, das
// im Regal steht, nicht aussondern und dem Kind keine Forderung anhängen. Der Weg über den
// Bescheid prüft dasselbe (bucheVerluste). „Beschädigt zurückgegeben" bleibt nach der Rückgabe
// möglich (TestSchadenMelden_SetztAbholbereiteVormerkungZurueck).
func TestSchadenMelden_AusleiheInzwischenZurueck(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	copyID := legeSignaturMitExemplarenAn(t, pool, "ZurueckTest", 1)[0]
	schueler := legeSchuelerAn(t, pool, "ZUR-A", "Eda", "7a")
	bearbeiter := legeBearbeiterAn(t, pool)
	loan := legeAusleiheAn(t, pool, copyID, schueler, bearbeiter)
	bucheRueckgabe(t, pool, loan)

	_, _, err := NewSchadensAbfragen(pool).Melde(ctx, loan, bearbeiter,
		"nicht zurückgegeben", SchadensArtNichtZurueck, 1200)
	if !errors.Is(err, ErrAusleiheInzwischenZurueck) {
		t.Fatalf("NewSchadensAbfragen(pool).Melde(…) = %v, erwartet ErrAusleiheInzwischenZurueck", err)
	}
	if ausgesondert := ausgesonderteZahl(t, pool, []string{copyID}); ausgesondert != 0 {
		t.Error("das zurückgegebene Exemplar wurde ausgesondert")
	}
	var forderungen int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM schadensfaelle WHERE ausleihe_id = $1`, loan).Scan(&forderungen); err != nil {
		t.Fatal(err)
	}
	if forderungen != 0 {
		t.Errorf("%d Forderung(en) für ein zurückgegebenes Buch", forderungen)
	}
}

// Ein Schaden an einem Buch, das schon ausgesondert ist, belastet das Kind trotzdem. Nur beim
// Kollegium, das keine Forderung bekommt, ist das ausgesonderte Exemplar das Zeichen einer früheren
// Meldung.
func TestSchadenMelden_AusgesondertesExemplarBelastetDasKind(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewSchadensAbfragen(pool)

	ex := legeSignaturMitExemplarenAn(t, pool, "AusgesTest", 1)
	schueler := legeSchuelerAn(t, pool, "AUSG-A", "Cora", "8a")
	bearbeiter := legeBearbeiterAn(t, pool)
	loan := legeAusleiheAn(t, pool, ex[0], schueler, bearbeiter)
	bucheRueckgabe(t, pool, loan)
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare
		SET ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'AUSSORTIERT' WHERE id = $1`, ex[0]); err != nil {
		t.Fatalf("aussondern: %v", err)
	}

	schadensID, _, err := repo.Melde(ctx, loan, bearbeiter, "Seiten fehlen", SchadensArtBeschaedigt, 300)
	if err != nil {
		t.Fatalf("Melde: %v", err)
	}
	if schadensID == "" {
		t.Error("keine Forderung entstanden: Die Meldung galt als schon erledigt")
	}
}
