package jobs

import (
	"context"
	"os"
	"testing"

	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Befristung der Lesehistorie an Postgres. Geprüft wird die Paarung aus Frist und Klasse
// des Mediums, genau das, was eine Attrappe nur nachspielen würde: die Klasse aus dem Eigentum
// (repository.ExemplarTopfSQL), make_interval, der Wächter für Schadensfälle, die Geräte ohne
// Exemplar, die Ausleihe einer Lehrkraft und der Schalter zum Abschalten (0 Tage).
//
// Erwartung je Ausleihe nach dem Lauf mit den Vorgaben (1 / 730 Tage):
//
//	F-ALT   Freihand, vor 100 Tagen zurück            → getrennt
//	F-GESTERN Freihand, vor 2 Tagen zurück            → getrennt
//	F-JUNG  Freihand, heute zurück                    → bleibt
//	F-SCHAD Freihand, vor 100 Tagen, offener Schaden  → bleibt
//	F-OFFEN Freihand, noch ausgeliehen                → bleibt
//	F-LEHR  Freihand, Kollege, vor 800 Tagen zurück   → getrennt
//	G-ALT   Gerät, vor 100 Tagen zurück               → getrennt (kurze Frist)
//	L-MITTEL Lernmittel, vor 100 Tagen zurück         → bleibt (lange Frist)
//	L-ALT   Lernmittel, vor 800 Tagen zurück          → getrennt
func TestLesehistorieBefristung_TrenntNachFristUndKlasse(t *testing.T) {
	adminDSN := os.Getenv(datenbankVariable)
	if adminDSN == "" {
		t.Skipf("%s nicht gesetzt — Test übersprungen", datenbankVariable)
	}
	_, dsn := legeProbeDatenbankAn(t, adminDSN, "lesehist")
	befuelleQuelle(t, dsn)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("Pool: %v", err)
	}
	t.Cleanup(pool.Close)

	muss := func(sql string, argumente ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, argumente...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	var schuelerID, lehrerID, freihandTitel, lmfTitel, geraetID string
	if err := pool.QueryRow(ctx, `SELECT id FROM schueler WHERE barcode_id = 'S-DRILL-1'`).Scan(&schuelerID); err != nil {
		t.Fatalf("Probeschüler: %v", err)
	}
	lehrerID = testdaten.LegeKontoAn(t, pool, "Hanna", "Lehr", "lehr@example.org", "kollegium", true)
	freihandTitel = testdaten.LegeTitelMitSignaturAn(t, pool, "Der Roman", "Ro Mus")
	// Lernmittel über ist_lernmittel am Titel: Ohne Eigentum am Exemplar und ohne Bestellung gilt
	// diese Faustregel (repository.ExemplarTopfSQL).
	if err := pool.QueryRow(ctx, `INSERT INTO buecher_titel (titel, signatur, ist_lernmittel) VALUES ('Deutschbuch 7', 'LMF-Deutsch 7', true) RETURNING id`).Scan(&lmfTitel); err != nil {
		t.Fatalf("LMF-Titel: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO geraete (modellname, barcode_id) VALUES ('Laptop', 'G-HIST') RETURNING id`).Scan(&geraetID); err != nil {
		t.Fatalf("Gerät: %v", err)
	}

	exemplar := func(titel, barcode string) string {
		t.Helper()
		id := testdaten.LegeExemplarAn(t, pool, titel, barcode, true, "")
		return id
	}
	// leihe legt eine Schüler-Ausleihe an; tageZurueck < 0 = noch offen.
	leihe := func(name, exemplarID string, tageZurueck int) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
			VALUES ($1, $2, NOW() - make_interval(days => $3 + 30), NOW() - make_interval(days => $3 + 9),
			        CASE WHEN $3 < 0 THEN NULL ELSE NOW() - make_interval(days => $3) END)
			RETURNING id`, exemplarID, schuelerID, tageZurueck).Scan(&id); err != nil {
			t.Fatalf("Ausleihe %s: %v", name, err)
		}
		return id
	}
	ids := map[string]string{}
	ids["F-ALT"] = leihe("F-ALT", exemplar(freihandTitel, "B-F1"), 100)
	ids["F-GESTERN"] = leihe("F-GESTERN", exemplar(freihandTitel, "B-F7"), 2)
	ids["F-JUNG"] = leihe("F-JUNG", exemplar(freihandTitel, "B-F2"), 0)
	ids["F-SCHAD"] = leihe("F-SCHAD", exemplar(freihandTitel, "B-F3"), 100)
	ids["F-OFFEN"] = leihe("F-OFFEN", exemplar(freihandTitel, "B-F4"), -1)
	ids["L-MITTEL"] = leihe("L-MITTEL", exemplar(lmfTitel, "B-L1"), 100)
	ids["L-ALT"] = leihe("L-ALT", exemplar(lmfTitel, "B-L2"), 800)
	muss(`INSERT INTO schadensfaelle (exemplar_id, ausleihe_id, schueler_id, beschreibung, betrag, ist_bezahlt)
	      SELECT exemplar_id, id, schueler_id, 'Einband gerissen', 12.50, false FROM ausleihen WHERE id = $1`, ids["F-SCHAD"])
	// Die Ausleihe einer Lehrkraft hängt an ihrer Leserzeile und steht in derselben Spalte wie die
	// eines Schülers. Sie ist als Dauerleihe gekennzeichnet; die Befristung trifft sie trotzdem,
	// sobald sie zurückgegeben ist, denn es gilt eine Regel für jeden Leser. Solange sie läuft, ist
	// sie unberührt, weil die Frist mit der Rückgabe beginnt; das prüft F-OFFEN.
	if err := pool.QueryRow(ctx, `
		INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am, ist_handapparat)
		VALUES ($1, (SELECT leser_id FROM benutzer WHERE id = $2), NOW() - interval '830 days', NOW() - interval '809 days', NOW() - interval '800 days', true) RETURNING id`,
		exemplar(freihandTitel, "B-F5"), lehrerID).Scan(new(string)); err != nil {
		t.Fatalf("Lehrer-Ausleihe: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO ausleihen (geraet_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		VALUES ($1, $2, NOW() - interval '130 days', NOW() - interval '109 days', NOW() - interval '100 days') RETURNING id`,
		geraetID, schuelerID).Scan(new(string)); err != nil {
		t.Fatalf("Geräte-Ausleihe: %v", err)
	}
	var geraetAusleihe string
	if err := pool.QueryRow(ctx, `SELECT id FROM ausleihen WHERE geraet_id = $1`, geraetID).Scan(&geraetAusleihe); err != nil {
		t.Fatalf("Geräte-Ausleihe lesen: %v", err)
	}
	ids["G-ALT"] = geraetAusleihe

	// Das Protokoll der Ausleihe (audit_log CHECKOUT/RETURN, Details mit schueler_id) trüge die
	// Lesehistorie sonst weiter, nachdem die Ausleihe längst getrennt ist, bis zum Ende der
	// Aufbewahrung des Protokolls (24 Monate). Dieselbe Frist gilt deshalb auch dort.
	exemplarVon := func(ausleiheID string) string {
		t.Helper()
		var e string
		if err := pool.QueryRow(ctx, `SELECT exemplar_id FROM ausleihen WHERE id = $1`, ausleiheID).Scan(&e); err != nil {
			t.Fatalf("Exemplar lesen: %v", err)
		}
		return e
	}
	for name, tage := range map[string]int{"F-ALT": 100, "F-GESTERN": 2, "F-JUNG": 0, "L-MITTEL": 100, "L-ALT": 800} {
		muss(`INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details, timestamp)
		      VALUES ('ausleihen', 'RETURN', $1::uuid, 'USER',
		              jsonb_build_object('exemplar_id', $1::text, 'schueler_id', $2::text),
		              NOW() - make_interval(days => $3))`, exemplarVon(ids[name]), schuelerID, tage)
	}

	z := NewZeitplan(pool, repository.NewProtokollAbfragen(pool))
	z.fuehreLesehistorieBefristungAus(ctx)

	auditTraegtSchueler := func(name string) bool {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tabelle='ausleihen' AND datensatz_id = $1 AND details ? 'schueler_id'`, exemplarVon(ids[name])).Scan(&n); err != nil {
			t.Fatalf("audit_log lesen: %v", err)
		}
		return n > 0
	}
	for name, bleibt := range map[string]bool{"F-ALT": false, "F-GESTERN": false, "F-JUNG": true, "L-MITTEL": true, "L-ALT": false} {
		if got := auditTraegtSchueler(name); got != bleibt {
			t.Errorf("audit_log %s: schueler_id vorhanden = %v, erwartet %v", name, got, bleibt)
		}
	}

	hatSchueler := func(id string) bool {
		t.Helper()
		var hat bool
		if err := pool.QueryRow(ctx, `SELECT schueler_id IS NOT NULL FROM ausleihen WHERE id = $1`, id).Scan(&hat); err != nil {
			t.Fatalf("Ausleihe %s lesen: %v", id, err)
		}
		return hat
	}
	erwartung := map[string]bool{ // true = Schüler bleibt zugeordnet
		"F-ALT": false, "F-GESTERN": false, "F-JUNG": true, "F-SCHAD": true, "F-OFFEN": true,
		"G-ALT": false, "L-MITTEL": true, "L-ALT": false,
	}
	for name, bleibt := range erwartung {
		if got := hatSchueler(ids[name]); got != bleibt {
			t.Errorf("%s: Schüler zugeordnet = %v, erwartet %v", name, got, bleibt)
		}
	}
	// Die zurückgegebene Ausleihe des Kollegen wird getrennt wie die eines Schülers.
	// Gezählt wird über die Leserzeile, nicht über das Konto — beim Trennen fällt der
	// Bezug, und ein JOIN darauf fände die Zeile danach nicht mehr.
	var kollegeGetrennt bool
	if err := pool.QueryRow(ctx, `
		SELECT count(*) = 0 FROM ausleihen a
		WHERE a.schueler_id = (SELECT leser_id FROM benutzer WHERE id = $1)`, lehrerID).Scan(&kollegeGetrennt); err != nil {
		t.Fatalf("Ausleihe des Kollegen lesen: %v", err)
	}
	if !kollegeGetrennt {
		t.Error("die zurückgegebene Ausleihe des Kollegen blieb ihm zugeordnet")
	}

	// Der Lauf protokolliert sich als Aktion des Systems, mit den Zahlen beider Klassen.
	var auditZeilen int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tabelle = 'ausleihen' AND aktion = 'ANONYMIZE'
		AND details->>'schuelerbuecherei_getrennt' = '4' AND details->>'lernmittel_getrennt' = '1'`).Scan(&auditZeilen); err != nil {
		t.Fatalf("audit_log: %v", err)
	}
	if auditZeilen != 1 {
		t.Errorf("Audit-Einträge mit 4/1 Trennungen = %d, erwartet genau 1", auditZeilen)
	}

	// Abgeschaltet: 0 Tage für die Schülerbücherei trennt nichts mehr, die Lernmittel laufen weiter.
	muss(`INSERT INTO system_einstellungen (schluessel, wert) VALUES ('lesehistorie_tage', '0')
	      ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`)
	fAus := leihe("F-AUS", exemplar(freihandTitel, "B-F6"), 100)
	lAus := leihe("L-AUS", exemplar(lmfTitel, "B-L3"), 800)
	ids["F-AUS"] = fAus
	// Abgeschaltet ist die Befristung ganz: Auch die Protokollzeile der Ausleihe und die Spur
	// einer gelöschten Vormerkung behalten den Leser.
	muss(`INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details, timestamp)
	      VALUES ('ausleihen', 'RETURN', $1::uuid, 'USER',
	              jsonb_build_object('exemplar_id', $1::text, 'schueler_id', $2::text),
	              NOW() - interval '100 days')`, exemplarVon(fAus), schuelerID)
	var spurAus string
	if err := pool.QueryRow(ctx, `INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details, timestamp)
	      VALUES ('vormerkungen', 'DELETE', gen_random_uuid(), 'USER',
	              jsonb_build_object('schueler_id', $1::text, 'betrifft', 'Probe Schüler', 'titel', 'Der Roman'),
	              NOW() - interval '100 days') RETURNING id`, schuelerID).Scan(&spurAus); err != nil {
		t.Fatalf("Spur einer Vormerkung: %v", err)
	}
	z.fuehreLesehistorieBefristungAus(ctx)
	if !hatSchueler(fAus) {
		t.Errorf("F-AUS: bei lesehistorie_tage=0 darf die Schülerbücherei NICHT getrennt werden")
	}
	if !auditTraegtSchueler("F-AUS") {
		t.Errorf("F-AUS: bei lesehistorie_tage=0 darf die Protokollzeile den Leser nicht verlieren")
	}
	var spurTraegtLeser bool
	if err := pool.QueryRow(ctx, `SELECT details ? 'schueler_id' AND details ? 'betrifft' FROM audit_log WHERE id = $1`,
		spurAus).Scan(&spurTraegtLeser); err != nil {
		t.Fatalf("Spur einer Vormerkung lesen: %v", err)
	}
	if !spurTraegtLeser {
		t.Errorf("bei lesehistorie_tage=0 darf die Spur einer gelöschten Vormerkung den Leser nicht verlieren")
	}
	if hatSchueler(lAus) {
		t.Errorf("L-AUS: Lernmittel-Frist muss unabhängig vom Schülerbücherei-Schalter weiterlaufen")
	}
}

// Ein Gerät hat kein Exemplar: Sein Protokoll trägt das Gerät als datensatz_id. Solange es beim
// Schüler ist oder ein offener Schaden daran hängt, behält das Protokoll den Schüler, wie bei
// einem Buch. Ein zurückgegebenes Gerät ohne Schaden verliert ihn nach der kurzen Frist, auch wenn es
// längst der Nächste hat oder ein Schaden daran dem Nächsten gehört.
func TestLesehistorieBefristung_OffenesGeraetBehaeltSeinProtokoll(t *testing.T) {
	adminDSN := os.Getenv(datenbankVariable)
	if adminDSN == "" {
		t.Skipf("%s nicht gesetzt — Test übersprungen", datenbankVariable)
	}
	_, dsn := legeProbeDatenbankAn(t, adminDSN, "lesehistgeraet")
	befuelleQuelle(t, dsn)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("Pool: %v", err)
	}
	t.Cleanup(pool.Close)

	var schuelerID string
	if err := pool.QueryRow(ctx, `SELECT id FROM schueler WHERE barcode_id = 'S-DRILL-1'`).Scan(&schuelerID); err != nil {
		t.Fatalf("Probeschüler: %v", err)
	}
	// geraet legt ein Gerät mit einer Ausleihe an, die vor 100 Tagen begann, und mit ihrem
	// Protokoll von damals; zurueck sagt, ob sie vor 100 Tagen endete.
	geraet := func(barcode string, zurueck bool) (geraetID, ausleiheID string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `INSERT INTO geraete (modellname, barcode_id) VALUES ('Tablet', $1) RETURNING id`,
			barcode).Scan(&geraetID); err != nil {
			t.Fatalf("Gerät %s: %v", barcode, err)
		}
		if err := pool.QueryRow(ctx, `
			INSERT INTO ausleihen (geraet_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
			VALUES ($1, $2, NOW() - interval '101 days', NOW() + interval '10 days',
			        CASE WHEN $3 THEN NOW() - interval '100 days' END)
			RETURNING id`, geraetID, schuelerID, zurueck).Scan(&ausleiheID); err != nil {
			t.Fatalf("Ausleihe %s: %v", barcode, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details, timestamp)
			VALUES ('ausleihen', 'CHECKOUT', $1::uuid, 'USER', jsonb_build_object('schueler_id', $2::text),
			        NOW() - interval '101 days')`, geraetID, schuelerID); err != nil {
			t.Fatalf("Protokoll %s: %v", barcode, err)
		}
		return geraetID, ausleiheID
	}
	offen, _ := geraet("G-OFFEN", false)
	mitSchaden, ausleiheMitSchaden := geraet("G-SCHADEN", true)
	if _, err := pool.Exec(ctx, `INSERT INTO schadensfaelle (geraet_id, ausleihe_id, schueler_id, beschreibung, betrag, ist_bezahlt)
		VALUES ($1, $2, $3, 'Display gesprungen', 80.00, false)`, mitSchaden, ausleiheMitSchaden, schuelerID); err != nil {
		t.Fatalf("Schaden am Gerät: %v", err)
	}
	zurueck, _ := geraet("G-ZURUECK", true)
	naechster := testdaten.LegeSchuelerAn(t, pool, "S-NAECHSTER", "Nele", "7b")
	weitergegeben, _ := geraet("G-WEITER", true)
	beschaedigt, _ := geraet("G-WEITER-SCHADEN", true)
	if _, err := pool.Exec(ctx, `INSERT INTO ausleihen (geraet_id, schueler_id, rueckgabe_frist)
		VALUES ($1, $2, NOW() + interval '10 days')`, weitergegeben, naechster); err != nil {
		t.Fatalf("Ausleihe des Nächsten: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO schadensfaelle (geraet_id, schueler_id, beschreibung, betrag, ist_bezahlt)
		VALUES ($1, $2, 'Hülle fehlt', 15.00, false)`, beschaedigt, naechster); err != nil {
		t.Fatalf("Schaden des Nächsten: %v", err)
	}

	NewZeitplan(pool, repository.NewProtokollAbfragen(pool)).fuehreLesehistorieBefristungAus(ctx)

	for name, fall := range map[string]struct {
		geraetID string
		bleibt   bool
	}{
		"noch ausgeliehen":            {offen, true},
		"zurück, mit offenem Schaden": {mitSchaden, true},
		"zurück, ohne Schaden":        {zurueck, false},
		"zurück, jetzt beim Nächsten": {weitergegeben, false},
		"zurück, Schaden am Nächsten": {beschaedigt, false},
	} {
		var traegt bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit_log
			WHERE tabelle = 'ausleihen' AND datensatz_id = $1 AND details ? 'schueler_id')`, fall.geraetID).Scan(&traegt); err != nil {
			t.Fatalf("Protokoll %s lesen: %v", name, err)
		}
		if traegt != fall.bleibt {
			t.Errorf("Gerät %s: Protokoll trägt den Schüler = %v, erwartet %v", name, traegt, fall.bleibt)
		}
	}
}
