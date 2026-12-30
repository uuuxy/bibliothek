package portal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Öffentliche Sichtbarkeit: Katalog und Flur-Monitor urteilen über denselben Titel gleich.
//
// Beide Seiten ohne Anmeldung nehmen dasselbe Prädikat (repository.OeffentlichSichtbar): Mit
// je eigener Regel wäre auf einem Schulserver, dessen Bestand zum größten Teil aus
// Schulbüchern besteht, das Mathebuch der 7 „Buch des Monats" (docs/sweeps.md,
// Geschwister-Asymmetrie).
//
// Der Test legt je Ausschlussgrund einen Titel an und fragt beide echten Türen, nicht eine
// nachgebaute Abfrage, die einen Rückschritt in der Tür nie sähe. Jeder ausgeschlossene
// Titel bekommt jeden Weg auf den Monitor, den es gibt (Leser in den letzten Tagen, Cover,
// jüngstes Anlagedatum); alle müssen zu sein.
func TestOeffentlicheSichtbarkeit_KatalogUndMonitorUrteilenGleich(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	leser := []string{
		testdaten.LegeSchuelerAn(t, pool, "S-MON-1", "Mia", "5a"),
		testdaten.LegeSchuelerAn(t, pool, "S-MON-2", "Ben", "5a"),
	}

	// Schulbuch, dessen Kennzeichen nur in der Signatur steht — die manuelle Neuanlage
	// schreibt es dorthin, der Sammelimport in den Titel (internal/pkg/lmf kennt beide Wege).
	lmf := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Mathematik Neue Wege 7", "LMF Mathe 7", true, 0)
	for i, sid := range leser {
		testdaten.LegeAusleiheVorZweiTagenAn(t, pool, testdaten.LegeExemplarAn(t, pool, lmf, fmt.Sprintf("MON-LMF-%d", i), true, ""), sid)
	}

	// Freihand-Roman: das Einzige, was beide Seiten zeigen dürfen.
	tschick := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Tschick", "Jug Her", true, 10)
	testdaten.LegeAusleiheVorZweiTagenAn(t, pool, testdaten.LegeExemplarAn(t, pool, tschick, "MON-TSCHICK-1", true, ""), leser[0])

	// Komplett ausgesondert — mit Leser, Cover und jüngstem Datum.
	ausgesondert := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Ausgesonderter Roman", "Jug Aus", true, 0)
	testdaten.LegeAusleiheVorZweiTagenAn(t, pool, legeAusgesondertesExemplarAn(t, pool, ausgesondert, "MON-AUS-1"), leser[1])

	// Nur bestellt, noch nicht im Haus — als jüngster Titel wäre er „Neu eingetroffen".
	bestellt := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Bestellter Roman", "Jug Bes", true, 0)
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, bestellstatus)
		VALUES ($1, 'MON-BES-1', false, 'bestellt')`, bestellt); err != nil {
		t.Fatalf("bestelltes Exemplar anlegen: %v", err)
	}

	aufMonitor := leseMonitorAntwort(t, pool).alleTitel()
	for titel, sichtbar := range map[string]bool{
		"Mathematik Neue Wege 7": false,
		"Tschick":                true,
		"Ausgesonderter Roman":   false,
		"Bestellter Roman":       false,
	} {
		imKatalog := opacGesamt(t, pool, titel) > 0
		if imKatalog != sichtbar {
			t.Errorf("Katalog: %q sichtbar=%v, erwartet %v", titel, imKatalog, sichtbar)
		}
		if aufMonitor[titel] != sichtbar {
			t.Errorf("Monitor: %q sichtbar=%v, erwartet %v — Katalog und Monitor urteilen verschieden",
				titel, aufMonitor[titel], sichtbar)
		}
	}
}

// „Beliebt" heißt oft ausgeliehen, nicht viele Exemplare in einer Hand.
//
// Lehrer-Ausleihen sind je Exemplar eine Zeile in ausleihen (internal/repository/ausleihe.go): Ein
// Klassensatz „Die Welle" ×30 an eine Lehrkraft wären 30 Ausleihen — er hätte „Beliebt
// diese Woche" und „Buch des Monats" beherrscht, obwohl ihn kein einziger Schüler
// freiwillig gelesen hat. Die Dauerleihe zählt deshalb nicht; jede andere Ausleihe zählt, auch
// eine, die von ihrem Leser schon getrennt ist.
func TestMonitor_ZaehltLeserNichtExemplare(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	leser := []string{
		testdaten.LegeSchuelerAn(t, pool, "S-LES-1", "Mia", "5a"),
		testdaten.LegeSchuelerAn(t, pool, "S-LES-2", "Ben", "5a"),
		testdaten.LegeSchuelerAn(t, pool, "S-LES-3", "Lea", "5a"),
	}
	lehrkraft := legeLehrkraftAn(t, pool)

	// Klassensatz: 30 Exemplare an die Lehrkraft, dazu ein Schüler und eine Ausleihe, die von
	// ihrem Leser schon getrennt ist — 32 Zeilen, zwei zählen.
	welle := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Die Welle", "Jug Rho", true, 20)
	for i := range 30 {
		legeAusleiheDerLehrkraftAn(t, pool, testdaten.LegeExemplarAn(t, pool, welle, fmt.Sprintf("LES-WELLE-%d", i), true, ""), lehrkraft)
	}
	testdaten.LegeAusleiheVorZweiTagenAn(t, pool, testdaten.LegeExemplarAn(t, pool, welle, "LES-WELLE-S", true, ""), leser[2])
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO ausleihen (exemplar_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		SELECT id, NOW() - interval '2 days', NOW() + interval '21 days', NOW() - interval '1 day'
		FROM buecher_exemplare WHERE barcode_id = 'LES-WELLE-S'`); err != nil {
		t.Fatalf("anonymisierte Ausleihe anlegen: %v", err)
	}

	// Drei Ausleihen: Mia leiht Tschick zweimal (erst zurückgeben, dann noch einmal — zwei
	// offene Ausleihen auf einem Exemplar verbietet die Datenbank), Ben einmal.
	tschick := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Tschick", "Jug Her", true, 10)
	tschick1 := testdaten.LegeExemplarAn(t, pool, tschick, "LES-TSCHICK-1", true, "")
	legeZurueckgegebeneAusleiheAn(t, pool, tschick1, leser[0])
	testdaten.LegeAusleiheVorZweiTagenAn(t, pool, tschick1, leser[0])
	testdaten.LegeAusleiheVorZweiTagenAn(t, pool, testdaten.LegeExemplarAn(t, pool, tschick, "LES-TSCHICK-2", true, ""), leser[1])

	// Drei Ausleihen nacheinander, aber kein Cover: führt „Beliebt" an (bei Gleichstand nach
	// dem Titel), ist aber kein „Buch des Monats".
	ohneCover := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Roman ohne Cover", "Jug Ohn", false, 5)
	ohneCover1 := testdaten.LegeExemplarAn(t, pool, ohneCover, "LES-OHNE-1", true, "")
	legeZurueckgegebeneAusleiheAn(t, pool, ohneCover1, leser[0])
	legeZurueckgegebeneAusleiheAn(t, pool, ohneCover1, leser[1])
	testdaten.LegeAusleiheVorZweiTagenAn(t, pool, ohneCover1, leser[2])

	antwort := leseMonitorAntwort(t, pool)
	if antwort.BuchDesMonats == nil || antwort.BuchDesMonats.Titel != "Tschick" {
		t.Errorf("Buch des Monats = %+v, erwartet Tschick (drei Ausleihen, Cover) — zählt der Monitor den Klassensatz mit?", antwort.BuchDesMonats)
	}
	var beliebt []string
	for _, b := range antwort.Beliebt {
		beliebt = append(beliebt, b.Titel)
	}
	if erwartet := []string{"Roman ohne Cover", "Tschick", "Die Welle"}; fmt.Sprint(beliebt) != fmt.Sprint(erwartet) {
		t.Errorf("Beliebt = %v, erwartet %v (nach Ausleihen: 3, 3, 2)", beliebt, erwartet)
	}
}

// Die Lesehistorie trennt eine Ausleihe der Schülerbücherei einen Tag nach der Rückgabe von
// ihrem Leser (repository.LesehistorieTageVorgabe). Der Monitor zählte verschiedene Leser und
// sah deshalb fast nur, was gerade noch ausgeliehen war: Der Roman, den fünfzehn Kinder gelesen
// und zurückgebracht hatten, stand hinter dem, der bei dreien zu Hause lag, oder kam gar nicht vor.
func TestMonitor_ZaehltAuchVomLeserGetrennteAusleihen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	// Fünfzehnmal gelesen und zurückgebracht, die Zuordnung zum Leser ist gelöst.
	renner := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Der Renner", "Jug Ren", true, 20)
	rennerExemplar := testdaten.LegeExemplarAn(t, pool, renner, "GETRENNT-RENNER-1", true, "")
	for i := range 15 {
		if _, err := pool.Exec(ctx, `
			INSERT INTO ausleihen (exemplar_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
			VALUES ($1, NOW() - make_interval(hours => 60 + $2::int), NOW() + interval '21 days', NOW() - make_interval(hours => 50 + $2::int))`,
			rennerExemplar, i); err != nil {
			t.Fatalf("getrennte Ausleihe anlegen: %v", err)
		}
	}
	// Liegt bei drei Kindern zu Hause.
	lieger := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Der Lieger", "Jug Lie", true, 10)
	for i, name := range []string{"Mia", "Ben", "Lea"} {
		kind := testdaten.LegeSchuelerAn(t, pool, fmt.Sprintf("S-GETRENNT-%d", i), name, "5a")
		testdaten.LegeAusleiheVorZweiTagenAn(t, pool, testdaten.LegeExemplarAn(t, pool, lieger, fmt.Sprintf("GETRENNT-LIEGER-%d", i), true, ""), kind)
	}

	antwort := leseMonitorAntwort(t, pool)
	if antwort.BuchDesMonats == nil || antwort.BuchDesMonats.Titel != "Der Renner" {
		t.Errorf("Buch des Monats = %+v, erwartet Der Renner (15 Ausleihen gegen 3)", antwort.BuchDesMonats)
	}
	var beliebt []string
	for _, b := range antwort.Beliebt {
		beliebt = append(beliebt, b.Titel)
	}
	if erwartet := []string{"Der Renner", "Der Lieger"}; fmt.Sprint(beliebt) != fmt.Sprint(erwartet) {
		t.Errorf("Beliebt = %v, erwartet %v", beliebt, erwartet)
	}
}

// Neu ist, was zuletzt ins Haus kam, nicht, was zuletzt angelegt wurde: Die Übernahme aus der bisherigen Bibliothekssoftware legt alle
// Titel am selben Tag an, und ein nachgekauftes Exemplar macht einen alten Titel nicht neu.
func TestMonitor_NeuIstWasZuletztInsHausKam(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	titel := func(name string, angelegtVor int, zugangVor ...int) {
		t.Helper()
		id := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, name, "Jug "+name, true, angelegtVor)
		for i, tage := range zugangVor {
			exemplar := testdaten.LegeExemplarAn(t, pool, id, fmt.Sprintf("NEU-%s-%d", name, i), true, "")
			if _, err := pool.Exec(context.Background(),
				`UPDATE buecher_exemplare SET zugang_am = current_date - $2::int WHERE id = $1`, exemplar, tage); err != nil {
				t.Fatal(err)
			}
		}
	}
	titel("Alt", 0, 3000)
	titel("Nachgekauft", 0, 2000, 1)
	titel("Mittel", 0, 400)
	titel("Lange bestellt", 500, 5)
	titel("Am selben Tag spaeter angelegt", 1, 10)
	titel("Am selben Tag", 2, 10)

	var got []string
	for _, n := range leseMonitorAntwort(t, pool).NeuEingetroffen {
		got = append(got, n.Titel)
	}
	want := []string{"Lange bestellt", "Am selben Tag spaeter angelegt", "Am selben Tag", "Mittel", "Nachgekauft", "Alt"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Neu eingetroffen (-erwartet +ist):\n%s", diff)
	}
}

// „Neu eingetroffen“ sind Bücher der Bücherei. Aus Mitteln der Lernmittelfreiheit kommen auch Titel, die nicht als
// Lernmittel gekennzeichnet sind, ein Satz Lektüren etwa oder eine neue Auflage: Ihre Exemplare zählen nicht mit.
func TestMonitor_NeuOhneBuecherAusLernmittelfreiheit(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	// Woher das Geld kam, steht am Exemplar (eigentum) oder an seiner Bestellung.
	type exemplar struct {
		eigentum, bestelltAus  string
		tage                   int
		ausgesondert, bestellt bool
	}
	nummer := 0
	titel := func(name string, exemplare ...exemplar) {
		t.Helper()
		id := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, name, "Jug "+name, true, 0)
		for _, e := range exemplare {
			nummer++
			var bestellung any
			if e.bestelltAus != "" {
				bestellung = testdaten.LegeBestellungAn(t, e.bestelltAus)
			}
			kennung := testdaten.LegeExemplarAn(t, pool, id, fmt.Sprintf("TOPF-%d", nummer), !e.bestellt, "")
			if _, err := pool.Exec(ctx, `
				UPDATE buecher_exemplare SET bestellung_id = $3,
				       zugang_am = CASE WHEN NOT $6 THEN current_date - $2::int END, bestellstatus = CASE WHEN $6 THEN 'bestellt' END,
				       eigentum = NULLIF($4, ''), eigentum_quelle = CASE WHEN $4 <> '' THEN 'hand' END,
				       ist_ausgesondert = $5, aussonderung_grund = CASE WHEN $5 THEN 'AUSSORTIERT' END
				WHERE id = $1`, kennung, e.tage, bestellung, e.eigentum, e.ausgesondert, e.bestellt); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
	}
	titel("Lektüre des Landes", exemplar{eigentum: "land", tage: 1}, exemplar{eigentum: "land", tage: 1})
	titel("Neue Auflage aus LMF bestellt", exemplar{bestelltAus: "land", tage: 1})
	titel("Nur noch der Satz des Landes da", exemplar{tage: 2, ausgesondert: true}, exemplar{eigentum: "land", tage: 1})
	titel("Für die Bücherei erst bestellt", exemplar{bestelltAus: "schultraeger", bestellt: true}, exemplar{eigentum: "land", tage: 1})
	titel("Roman und Klassensatz", exemplar{tage: 40}, exemplar{eigentum: "land", tage: 900}, exemplar{eigentum: "land", tage: 1})
	titel("Vom Schulträger", exemplar{bestelltAus: "schultraeger", tage: 30})
	titel("Gespendet", exemplar{bestelltAus: "spende", tage: 20})
	titel("Am Buch berichtigt", exemplar{eigentum: "schultraeger", bestelltAus: "land", tage: 10})

	var got []string
	for _, n := range leseMonitorAntwort(t, pool).NeuEingetroffen {
		got = append(got, n.Titel)
	}
	want := []string{"Am Buch berichtigt", "Gespendet", "Vom Schulträger", "Roman und Klassensatz"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Neu eingetroffen (-erwartet +ist):\n%s", diff)
	}
}

// legeZurueckgegebeneAusleiheAn bucht eine abgeschlossene Schüler-Ausleihe (vor vier Tagen
// geliehen, vor drei zurück) — im Fenster, aber das Exemplar ist wieder frei.
func legeZurueckgegebeneAusleiheAn(t *testing.T, pool *pgxpool.Pool, exemplarID, schuelerID string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		VALUES ($1, $2, NOW() - interval '4 days', NOW() + interval '21 days', NOW() - interval '3 days')`,
		exemplarID, schuelerID); err != nil {
		t.Fatalf("zurückgegebene Ausleihe anlegen: %v", err)
	}
}

// legeLehrkraftAn legt ein Kollegiums-Konto an, an das Klassensätze ausgeliehen werden.
func legeLehrkraftAn(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	id := testdaten.LegeKontoAn(t, pool, "Lehr", "Kraft", "lehrkraft-monitor@test.invalid", "kollegium", true)
	return id
}

// legeAusleiheDerLehrkraftAn bucht eine Ausleihe an eine Lehrkraft (Handapparat/Klassensatz) —
// je Exemplar eine Zeile, genau wie internal/repository/ausleihe.go es tut.
func legeAusleiheDerLehrkraftAn(t *testing.T, pool *pgxpool.Pool, exemplarID, benutzerID string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, ist_handapparat)
		VALUES ($1, (SELECT leser_id FROM benutzer WHERE id = $2), NOW() - interval '2 days', NOW() + interval '180 days', true)`,
		exemplarID, benutzerID); err != nil {
		t.Fatalf("Lehrer-Ausleihe anlegen: %v", err)
	}
}

// monitorTitelAntwort und monitorAntwort spiegeln nur die Felder der JSON-Antwort, die
// die Tests lesen, nicht der Antworttyp der Tür, damit der Test auch gegen einen älteren
// Stand übersetzt (Rot-Probe am Rückbau).
type monitorTitelAntwort struct {
	Titel string `json:"titel"`
}

type monitorAntwort struct {
	BuchDesMonats   *monitorTitelAntwort  `json:"buch_des_monats"`
	NeuEingetroffen []monitorTitelAntwort `json:"neu_eingetroffen"`
	Beliebt         []monitorTitelAntwort `json:"beliebt"`
}

// alleTitel liefert jeden Titel, der auf irgendeiner der drei Folien steht.
func (a monitorAntwort) alleTitel() map[string]bool {
	titel := map[string]bool{}
	if a.BuchDesMonats != nil {
		titel[a.BuchDesMonats.Titel] = true
	}
	for _, liste := range [][]monitorTitelAntwort{a.NeuEingetroffen, a.Beliebt} {
		for _, t := range liste {
			titel[t.Titel] = true
		}
	}
	return titel
}

// leseMonitorAntwort fragt den öffentlichen Monitor über die echte Tür ab.
func leseMonitorAntwort(t *testing.T, pool *pgxpool.Pool) monitorAntwort {
	t.Helper()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	req := httptest.NewRequest(http.MethodGet, "/api/monitor/slides", nil)
	rec := httptest.NewRecorder()
	srv.MonitorFolien()(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Monitor: HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var antwort monitorAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Monitor-Antwort unlesbar: %v / %s", err, rec.Body.String())
	}
	return antwort
}

// legeAusgesondertesExemplarAn legt ein ausgesondertes Exemplar an (Grund ist Pflicht,
// chk_aussonderung_grund).
func legeAusgesondertesExemplarAn(t *testing.T, pool *pgxpool.Pool, titelID, barcode string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, ist_ausgesondert, aussonderung_grund)
		VALUES ($1, $2, false, true, 'AUSSORTIERT') RETURNING id`, titelID, barcode).Scan(&id); err != nil {
		t.Fatalf("ausgesondertes Exemplar %q anlegen: %v", barcode, err)
	}
	return id
}
