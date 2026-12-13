package repository

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Nach „Zuletzt geliehen“ wird ausgesondert. Mit einem endgültig gelöschten Exemplar fallen seine
// Ausleihen; der Tag der letzten bleibt am Titel (buecher_titel.letzte_ausleihe_geloeschter), sonst
// hieße ein gefragter Titel danach „Nie“.

// verlorenesMitAusleiheAn legt an einem Titel ein als Verlust gebuchtes Exemplar an, zurückgegebene
// Ausleihen zu den genannten Zeitpunkten inbegriffen.
func verlorenesMitAusleiheAn(t *testing.T, pool *pgxpool.Pool, titelID, barcode, leserID string, zeitpunkte ...string) string {
	t.Helper()
	id := testdaten.LegeExemplarAn(t, pool, titelID, barcode, true, "")
	fuegeAusleihenEin(t, pool, id, leserID, zeitpunkte...)
	if _, err := pool.Exec(context.Background(), `UPDATE buecher_exemplare SET ist_ausgesondert = true,
		ist_ausleihbar = false, aussonderung_grund = 'VERLUST' WHERE id = $1`, id); err != nil {
		t.Fatalf("Exemplar %s als Verlust buchen: %v", barcode, err)
	}
	return id
}

func fuegeAusleihenEin(t *testing.T, pool *pgxpool.Pool, exemplarID, leserID string, zeitpunkte ...string) {
	t.Helper()
	for _, z := range zeitpunkte {
		if _, err := pool.Exec(context.Background(), `
			INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
			VALUES ($1, $2, $3::timestamptz, $3::timestamptz + interval '14 days', $3::timestamptz + interval '7 days')`,
			exemplarID, leserID, z); err != nil {
			t.Fatalf("Ausleihe vom %s: %v", z, err)
		}
	}
}

// letzteAusleihen liefert je Titel, was der Einzelabruf nennt: {letzte Ausleihe, ältester Zugang}.
func letzteAusleihen(t *testing.T, pool *pgxpool.Pool, namen map[string]string) map[string][2]string {
	t.Helper()
	ids := make([]string, 0, len(namen))
	for id := range namen {
		ids = append(ids, id)
	}
	eintraege, err := NewTitelAbfragen(pool).LadeTitelNachIDs(context.Background(), ids)
	if err != nil {
		t.Fatalf("LadeTitelNachIDs: %v", err)
	}
	ist := make(map[string][2]string, len(eintraege))
	for _, e := range eintraege {
		ist[namen[e.ID]] = [2]string{wert(e.LetzteAusleihe), wert(e.AeltesterZugang)}
	}
	return ist
}

func TestLetzteAusleihe_UeberlebtDasEndgueltigeLoeschen(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)
	bearbeiter := legeBearbeiterAn(t, pool)
	leser := testdaten.LegeSchuelerMitNamenAn(t, pool, "A-LA-1", "Vorname", "Nachname", "06C", 2032)

	const (
		alt    = "2019-03-01 10:00+01"
		neu    = "2021-05-10 23:30+00" // in der Schule schon der 11.05.
		neuTag = "2021-05-11"
	)
	namen := map[string]string{}
	titel := func(name string) string {
		t.Helper()
		id := testdaten.LegeTitelAn(t, pool, name)
		namen[id] = name
		return id
	}
	// Jeder Titel bekommt ein verlorenes Exemplar; imRegal legt das zweite an, seit 2012 im Haus.
	imRegal := func(titelID, barcode string, zeitpunkte ...string) {
		t.Helper()
		id := testdaten.LegeExemplarAn(t, pool, titelID, barcode, true, "")
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET zugang_am = '2012-02-03' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		fuegeAusleihenEin(t, pool, id, leser, zeitpunkte...)
	}

	nurVerlorenes := titel("nur das verlorene war geliehen")
	imRegal(nurVerlorenes, "LA-11")
	verlorenesJuenger := titel("das verlorene war später geliehen")
	imRegal(verlorenesJuenger, "LA-21", alt)
	imRegalJuenger := titel("das im Regal war später geliehen")
	imRegal(imRegalJuenger, "LA-31", neu)
	nie := titel("keines war je geliehen")
	imRegal(nie, "LA-41")
	ohneExemplar := titel("danach ohne Exemplar")
	zweimal := titel("zwei nacheinander gelöscht")
	imRegal(zweimal, "LA-61")
	frisch := titel("vor kurzem geliehen")
	imRegal(frisch, "LA-71")
	vorKurzem := time.Now().AddDate(0, 0, -40)

	erste := []string{
		verlorenesMitAusleiheAn(t, pool, nurVerlorenes, "LA-12", leser, alt, neu),
		verlorenesMitAusleiheAn(t, pool, verlorenesJuenger, "LA-22", leser, neu),
		verlorenesMitAusleiheAn(t, pool, imRegalJuenger, "LA-32", leser, alt),
		verlorenesMitAusleiheAn(t, pool, nie, "LA-42", leser),
		verlorenesMitAusleiheAn(t, pool, ohneExemplar, "LA-52", leser, neu),
		verlorenesMitAusleiheAn(t, pool, zweimal, "LA-62", leser, neu),
		verlorenesMitAusleiheAn(t, pool, frisch, "LA-72", leser, vorKurzem.Format(time.RFC3339)),
	}
	zweite := verlorenesMitAusleiheAn(t, pool, zweimal, "LA-63", leser, alt)

	// Vor und nach dem Löschen steht dasselbe da: {letzte Ausleihe, ältester Zugang}.
	want := map[string][2]string{
		"nur das verlorene war geliehen":    {neuTag, ""},
		"das verlorene war später geliehen": {neuTag, ""},
		"das im Regal war später geliehen":  {neuTag, ""},
		"keines war je geliehen":            {"", "2012-02-03"},
		"danach ohne Exemplar":              {neuTag, ""},
		"zwei nacheinander gelöscht":        {neuTag, ""},
		"vor kurzem geliehen":               {tagInDerSchule(t, pool, vorKurzem), ""},
	}
	if diff := cmp.Diff(want, letzteAusleihen(t, pool, namen)); diff != "" {
		t.Fatalf("vor dem Löschen (-erwartet +ist):\n%s", diff)
	}
	for _, stapel := range [][]string{erste, {zweite}} {
		geloescht, err := repo.LoescheVerlusteEndgueltig(ctx, stapel, bearbeiter)
		if err != nil || len(geloescht) != len(stapel) {
			t.Fatalf("LoescheVerlusteEndgueltig: %d von %d gelöscht, %v", len(geloescht), len(stapel), err)
		}
		if diff := cmp.Diff(want, letzteAusleihen(t, pool, namen)); diff != "" {
			t.Errorf("nach dem Löschen von %d (-erwartet +ist):\n%s", len(stapel), diff)
		}
	}

	// Die Titelliste nimmt denselben Weg, auch für den Titel, der kein Exemplar mehr hat.
	ohne, err := NewTitelAbfragen(pool).LadeTitelListe(ctx, "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(ohne) != 1 || wert(ohne[0].LetzteAusleihe) != neuTag {
		t.Errorf("Titel ohne Exemplare: %+v, erwartet einen mit %s", ohne, neuTag)
	}

	// Die Ladenhüter der Statistik: Ein vor kurzem geliehener Titel ist keiner, und „Nie ausgeliehen“
	// steht nur an dem, der es war.
	liste, err := LadeLadenhueter(ctx, pool, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, l := range liste {
		got[l.Titel] = l.LetzteAusleihe
	}
	wantLadenhueter := map[string]string{
		"nur das verlorene war geliehen":    "11.05.2021",
		"das verlorene war später geliehen": "11.05.2021",
		"das im Regal war später geliehen":  "11.05.2021",
		"keines war je geliehen":            "Nie ausgeliehen",
		"zwei nacheinander gelöscht":        "11.05.2021",
	}
	if diff := cmp.Diff(wantLadenhueter, got); diff != "" {
		t.Errorf("Ladenhüter (-erwartet +ist):\n%s", diff)
	}
}

// tagInDerSchule ist der Kalendertag eines Zeitpunkts in der Zeitzone der Schule.
func tagInDerSchule(t *testing.T, pool *pgxpool.Pool, zeitpunkt time.Time) string {
	t.Helper()
	var tag string
	if err := pool.QueryRow(context.Background(), `SELECT to_char($1::timestamptz AT TIME ZONE `+sqlSchulzone+`, 'YYYY-MM-DD')`,
		zeitpunkt).Scan(&tag); err != nil {
		t.Fatal(err)
	}
	return tag
}

// Gehen zwei Titel ineinander auf, bleibt der jüngere Tag, gleich an welchem er stand.
func TestLetzteAusleihe_BleibtBeimZusammenfuehren(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	const alt, neu = "2019-03-01 10:00+01", "2021-05-10 12:00+02"

	for _, fall := range []struct{ name, ziel, quelle, want string }{
		{"nur an der Quelle", "", neu, "2021-05-10"},
		{"nur am Ziel", neu, "", "2021-05-10"},
		{"an der Quelle jünger", alt, neu, "2021-05-10"},
		{"am Ziel jünger", neu, alt, "2021-05-10"},
	} {
		t.Run(fall.name, func(t *testing.T) {
			resetInventurDaten(t, pool)
			bearbeiter := legeBearbeiterAn(t, pool)
			leser := testdaten.LegeSchuelerMitNamenAn(t, pool, "A-LA-2", "Vorname", "Nachname", "06C", 2032)
			ziel := testdaten.LegeTitelAn(t, pool, "Ziel")
			quelle := testdaten.LegeTitelAn(t, pool, "Quelle")
			testdaten.LegeExemplarAn(t, pool, ziel, "LZ-1", true, "")
			var verloren []string
			for barcode, seite := range map[string][2]string{"LZ-2": {ziel, fall.ziel}, "LZ-3": {quelle, fall.quelle}} {
				if seite[1] != "" {
					verloren = append(verloren, verlorenesMitAusleiheAn(t, pool, seite[0], barcode, leser, seite[1]))
				}
			}
			if _, err := NewInventurAbfragen(pool).LoescheVerlusteEndgueltig(ctx, verloren, bearbeiter); err != nil {
				t.Fatal(err)
			}
			if _, err := FuehreTitelZusammen(ctx, pool, TitelZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle, BearbeiterID: bearbeiter}); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(map[string][2]string{"Ziel": {fall.want, ""}}, letzteAusleihen(t, pool, map[string]string{ziel: "Ziel"})); diff != "" {
				t.Errorf("letzte Ausleihe am Ziel (-erwartet +ist):\n%s", diff)
			}
			// Der Rückweg von Hand braucht beide Werte: Am Ziel steht danach nur noch der jüngere.
			var imProtokoll int
			if err := pool.QueryRow(ctx, `
				SELECT (details->'ziel_vorher' ? 'letzte_ausleihe_geloeschter')::int
				     + (details->'quelle' ? 'letzte_ausleihe_geloeschter')::int
				FROM audit_log WHERE datensatz_id = $1 AND details->>'action' = 'titel_zusammengefuehrt'`, ziel).Scan(&imProtokoll); err != nil {
				t.Fatal(err)
			}
			if imProtokoll != len(verloren) {
				t.Errorf("im Protokoll %d Werte, erwartet %d", imProtokoll, len(verloren))
			}
		})
	}
}

// Das endgültige Löschen schreibt an den Titel und sperrt ihn deshalb vor den Exemplaren, wie das
// Zusammenführen und das Löschen eines Titels. Sperrte es ihn erst zum Schreiben, warteten beide
// aufeinander, und die Datenbank bräche eines ab (40P01).
func TestLoescheVerlusteEndgueltig_VerklemmtSichNichtMitDemZusammenfuehren(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	bearbeiter := legeBearbeiterAn(t, pool)
	leser := testdaten.LegeSchuelerMitNamenAn(t, pool, "A-LA-3", "Vorname", "Nachname", "06C", 2032)
	ziel := testdaten.LegeTitelAn(t, pool, "Ziel")
	quelle := testdaten.LegeTitelAn(t, pool, "Quelle")
	verloren := verlorenesMitAusleiheAn(t, pool, quelle, "LV-1", leser, "2021-05-10 12:00+02")

	zusammen := beginne(t, pool)
	defer db.Verwerfe(ctx, zusammen)
	if _, err := sperreAuflagen(ctx, zusammen, ziel, quelle); err != nil {
		t.Fatal(err)
	}
	fertig := make(chan error, 1)
	go func() {
		tx, err := pool.Begin(ctx)
		if err != nil {
			fertig <- err
			return
		}
		defer db.Verwerfe(ctx, tx)
		if _, err = NewInventurAbfragen(tx).LoescheVerlusteEndgueltig(ctx, []string{verloren}, bearbeiter); err == nil {
			err = tx.Commit(ctx)
		}
		fertig <- err
	}()
	ueberschneidung(t, pool, zusammen, fertig)
	if _, err := verschiebeTitelZeilen(ctx, zusammen, ziel, quelle); err != nil {
		t.Fatalf("das Zusammenführen: %v", err)
	}
	if err := loescheQuelle(ctx, zusammen, ziel, quelle); err != nil {
		t.Fatalf("das Zusammenführen: %v", err)
	}
	if err := zusammen.Commit(ctx); err != nil {
		t.Fatalf("das Zusammenführen: %v", err)
	}
	if err := wartet(t, fertig); err != nil {
		t.Fatalf("das endgültige Löschen: %v", err)
	}
	// Das Exemplar hing inzwischen am Ziel: Dort steht der Tag.
	if diff := cmp.Diff(map[string][2]string{"Ziel": {"2021-05-10", ""}}, letzteAusleihen(t, pool, map[string]string{ziel: "Ziel"})); diff != "" {
		t.Errorf("letzte Ausleihe am Ziel (-erwartet +ist):\n%s", diff)
	}
}
