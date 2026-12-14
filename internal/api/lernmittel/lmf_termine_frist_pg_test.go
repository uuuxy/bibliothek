package lernmittel

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5"
)

// Die Kopplung Plan → Frist am echten Postgres, über die Türen des Plans: Ein Rückgabe-Plan
// setzt die Frist der offenen Schulbücher seiner Klassen; ein Umschreiben zieht nach; Klassen,
// die aus dem Plan fallen, kehren zum Stichtag zurück; Verwerfen ebenso. Nicht angefasst:
// Nicht-Lernmittel, von Hand gesperrte Schüler, mehrjährige Ausleihen, andere Klassen,
// Ausgabe-Pläne. Die Sperre der Ehemaligen hält den Plan nicht an
// (TestVerlaengerung_EhemaligeSperreNichtAmSchulbuch_LMFPlan).
func TestLMFPlan_RueckgabeTerminIstDieFristDerKlasse(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM lmf_plaene`); err != nil {
			t.Logf("Aufräumen: %v", err)
		}
	})

	tag := func(d string) time.Time {
		x, err := time.ParseInLocation("2006-01-02", d, schulzeit.Zone())
		if err != nil {
			t.Fatalf("Testdatum %q: %v", d, err)
		}
		return schulzeit.TagesEnde(x)
	}
	stichtag := tag("2027-06-24") // Donnerstag vor den Sommerferien 2027

	anna := testdaten.LegeSchuelerAn(t, pool, "F-1", "Anna", "9H1")
	annaLmf := testdaten.LegeAusleiheAmTagAn(t, pool, anna, "LMF Mathe 9 Anna", ausleihtagImSchuljahr(), stichtag)
	annaRoman := testdaten.LegeAusleiheAmTagAn(t, pool, anna, "Roman Anna", ausleihtagImSchuljahr(), tag("2026-10-01"))
	annaMehrjahr := testdaten.LegeAusleiheAmTagAn(t, pool, anna, "LMF Atlas Anna", ausleihtagImSchuljahr(), tag("2028-07-31"))
	ben := testdaten.LegeSchuelerAn(t, pool, "F-2", "Ben", "09h1") // andere Schreibweise, dieselbe Klasse
	benLmf := testdaten.LegeAusleiheAmTagAn(t, pool, ben, "LMF Mathe 9 Ben", ausleihtagImSchuljahr(), stichtag)
	if _, err := pool.Exec(ctx, `UPDATE schueler SET is_manually_blocked = true, block_reason = 'Test' WHERE id = $1`, ben); err != nil {
		t.Fatal(err)
	}
	emil := testdaten.LegeSchuelerAn(t, pool, "F-3", "Emil", "8G1")
	emilLmf := testdaten.LegeAusleiheAmTagAn(t, pool, emil, "LMF Bio 8 Emil", ausleihtagImSchuljahr(), stichtag)

	frist := func(id string) time.Time { return testdaten.LadeFrist(t, pool, id) }
	erwarte := func(was, id string, soll time.Time) {
		t.Helper()
		if ist := frist(id); !ist.Equal(soll) {
			t.Errorf("%s: Frist %v, erwartet %v", was, ist.In(schulzeit.Zone()), soll)
		}
	}

	// 0. Vorschau schreibt nichts: Plätze kommen, Fristen bleiben.
	rec := lmfPlanAufruf(t, srv, http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-06-28","letzte_stunde":3,"stunden_je_tag":6,"vorschau":true,"zeilen":[{"klassen":["9H1"]}]}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"vorschau":true`) {
		t.Fatalf("Vorschau: %d %s", rec.Code, rec.Body.String())
	}
	erwarte("Annas Schulbuch nach der Vorschau", annaLmf, stichtag)

	// 1. Speichern: Ende Montag 28.06.2027 4. Stunde (Migration 101: der Rückgabe-Plan
	//    fließt vom Ende her), zwei Zeilen → 9H1 in der 3. Stunde. Das ist ein Entwurf
	//    (Migration 100): Plätze kommen, Fristen bleiben — bis zum Veröffentlichen.
	rec = lmfPlanAufruf(t, srv, http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-06-28","letzte_stunde":4,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1"]},{"vermerk":"Bücher setzen"}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("speichern: %d %s", rec.Code, rec.Body.String())
	}
	var antwort lmfPlanSpeicherAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	if antwort.FristenAngepasst != 0 || antwort.Plan.VeroeffentlichtAm != nil {
		t.Errorf("ein Entwurf setzt keine Frist: angepasst=%d stempel=%v", antwort.FristenAngepasst, antwort.Plan.VeroeffentlichtAm)
	}
	if len(antwort.Zeilen) != 2 || antwort.Zeilen[0].Datum != "2027-06-28" || antwort.Zeilen[0].Stunde != 3 {
		t.Errorf("Zeilen der Antwort: %+v", antwort.Zeilen)
	}
	// Der Beginn ist gerechnet und steht am Plan — mit dem Ende, das die Anfrage gab.
	if antwort.Plan.ErsterTag != "2027-06-28" || antwort.Plan.Startstunde != 3 || antwort.Plan.LetzterTag != "2027-06-28" || antwort.Plan.LetzteStunde != 4 {
		t.Errorf("Rahmen der Antwort: %+v", antwort.Plan)
	}
	erwarte("Annas Schulbuch im Entwurf", annaLmf, stichtag)
	rec = lmfPlanAufruf(t, srv, http.MethodPost, "rueckgabe", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("veröffentlichen: %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	if antwort.FristenAngepasst != 1 || antwort.Plan.VeroeffentlichtAm == nil {
		t.Errorf("genau Annas Schulbuch folgt dem Termin beim Veröffentlichen, gemeldet: %d (Stempel %v)", antwort.FristenAngepasst, antwort.Plan.VeroeffentlichtAm)
	}
	// Idempotent: ein zweites Veröffentlichen fasst nichts an.
	if rec = lmfPlanAufruf(t, srv, http.MethodPost, "rueckgabe", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"fristen_angepasst":0`) {
		t.Errorf("zweites Veröffentlichen: %d %s", rec.Code, rec.Body.String())
	}
	erwarte("Annas Schulbuch", annaLmf, tag("2027-06-28"))
	erwarte("Annas Roman (kein Lernmittel)", annaRoman, tag("2026-10-01"))
	erwarte("Annas mehrjähriger Atlas", annaMehrjahr, tag("2028-07-31"))
	erwarte("Bens Schulbuch (von Hand gesperrt)", benLmf, stichtag)
	erwarte("Emils Schulbuch (8G1)", emilLmf, stichtag)

	// 2. Umschreiben mit späterem Ende: der Plan ist veröffentlicht, die Korrektur
	//    gilt sofort — die Frist zieht nach.
	rec = lmfPlanAufruf(t, srv, http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-06-30","letzte_stunde":1,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1"]}]}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"veroeffentlicht_am":"`) {
		t.Fatalf("umschreiben (bleibt veröffentlicht): %d %s", rec.Code, rec.Body.String())
	}
	erwarte("Annas Schulbuch nach Verschiebung", annaLmf, tag("2027-06-30"))

	// 3. Klasse tauschen: 9H1 fällt aus dem Plan (zurück zum Stichtag), 8G1 kommt hinein
	//    — 8G1 in Zeile 7 ist die letzte und liegt auf dem Ende, Donnerstag 01.07. 1. Std.
	rec = lmfPlanAufruf(t, srv, http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-07-01","letzte_stunde":1,"stunden_je_tag":6,"zeilen":[`+
			`{"vermerk":"1"},{"vermerk":"2"},{"vermerk":"3"},{"vermerk":"4"},{"vermerk":"5"},{"vermerk":"6"},{"klassen":["8G1"]}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("Klasse tauschen: %d %s", rec.Code, rec.Body.String())
	}
	erwarte("Annas Schulbuch ohne Termin", annaLmf, stichtag)
	erwarte("Emils Schulbuch mit Termin", emilLmf, tag("2027-07-01"))

	// 4. Ein Ausgabe-Plan setzt keine Frist — auch nicht für 8G1, auch nicht veröffentlicht.
	//    9H1 steht mit im Plan: Annas Mehrjahresband hat seine Frist im Schuljahr der Ausgabe
	//    und wäre die Ausleihe, die ein Ausgabe-Plan als Rückgabe-Plan umschriebe.
	rec = lmfPlanAufruf(t, srv, http.MethodPut, "ausgabe",
		`{"erster_tag":"2027-08-10","startstunde":2,"stunden_je_tag":6,"zeilen":[{"klassen":["8G1"],"vermerk":"neu"},{"klassen":["9H1"]}]}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"fristen_angepasst":0`) {
		t.Fatalf("Ausgabe-Plan: %d %s", rec.Code, rec.Body.String())
	}
	if rec = lmfPlanAufruf(t, srv, http.MethodPost, "ausgabe", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"fristen_angepasst":0`) {
		t.Fatalf("Ausgabe-Plan veröffentlichen: %d %s", rec.Code, rec.Body.String())
	}
	erwarte("Emils Schulbuch nach dem Ausgabe-Plan", emilLmf, tag("2027-07-01"))
	erwarte("Annas Mehrjahresband nach dem Ausgabe-Plan", annaMehrjahr, tag("2028-07-31"))

	// 5. Verwerfen: Rückweg, aber nur für Fristen, die auf dem Termin lagen.
	if _, err := pool.Exec(ctx, `UPDATE ausleihen SET rueckgabe_frist = $1 WHERE id = $2`, tag("2027-05-15"), emilLmf); err != nil {
		t.Fatal(err)
	}
	rec = lmfPlanAufruf(t, srv, http.MethodDelete, "rueckgabe", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("verwerfen: %d %s", rec.Code, rec.Body.String())
	}
	erwarte("Emils von Hand gesetzte Frist überlebt das Verwerfen", emilLmf, tag("2027-05-15"))
	if rec = lmfPlanAufruf(t, srv, http.MethodDelete, "rueckgabe", ""); rec.Code != http.StatusNotFound {
		t.Errorf("zweites Verwerfen: %d", rec.Code)
	}

	// Gegenprobe des Rückwegs: Frist auf dem Termin-Tag → Stichtag, und die Antwort zählt sie.
	rec = lmfPlanAufruf(t, srv, http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-06-28","letzte_stunde":1,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1"]}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("dritter Plan: %d %s", rec.Code, rec.Body.String())
	}
	if rec = lmfPlanAufruf(t, srv, http.MethodPost, "rueckgabe", ""); rec.Code != http.StatusOK {
		t.Fatalf("dritten Plan veröffentlichen: %d %s", rec.Code, rec.Body.String())
	}
	erwarte("Annas Schulbuch am dritten Plan", annaLmf, tag("2027-06-28"))
	if rec = lmfPlanAufruf(t, srv, http.MethodDelete, "rueckgabe", ""); rec.Code != http.StatusOK {
		t.Fatalf("verwerfen: %d %s", rec.Code, rec.Body.String())
	}
	erwarte("Annas Schulbuch nach dem Verwerfen", annaLmf, stichtag)
	if !strings.Contains(rec.Body.String(), `"fristen_angepasst":1`) {
		t.Errorf("Verwerfen nennt die zurückgesetzten Fristen nicht: %s", rec.Body.String())
	}

	// 6. Fachliche Ablehnung: Zeile ohne Klasse und Vermerk, falsche Art, letzte Stunde >
	//    Stunden je Tag, Rückgabe-Plan in der alten Form (nur Beginn) und Ausgabe-Plan ohne Beginn.
	for _, fall := range []struct{ art, body string }{
		{"rueckgabe", `{"letzter_tag":"2027-06-28","letzte_stunde":1,"stunden_je_tag":6,"zeilen":[{"klassen":[],"vermerk":""}]}`},
		{"egal", `{"letzter_tag":"2027-06-28","letzte_stunde":1,"stunden_je_tag":6,"zeilen":[]}`},
		{"rueckgabe", `{"letzter_tag":"2027-06-28","letzte_stunde":7,"stunden_je_tag":6,"zeilen":[]}`},
		{"rueckgabe", `{"erster_tag":"2027-06-28","startstunde":1,"stunden_je_tag":6,"zeilen":[]}`},
		{"ausgabe", `{"letzter_tag":"2027-08-10","letzte_stunde":1,"stunden_je_tag":6,"zeilen":[]}`},
	} {
		if rec = lmfPlanAufruf(t, srv, http.MethodPut, fall.art, fall.body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s: %d, erwartet 400", fall.art, fall.body, rec.Code)
		}
	}
}

// Steht eine Klasse zweimal im Plan (möglich, wenn für eine Klasse ein Termin nachgeschoben
// wird), müssen beide Wege dieselbe Frist nennen: Der Ausleihdienst nimmt den nächsten Termin
// der Klasse (LadeRueckgabeTerminLage = MIN), der Plan-Abgleich muss dieselbe Zeile treffen.
// Gewönne beim Speichern die letzte Zeile, bekäme das schon draußen liegende Buch den späteren
// Termin, das am selben Tag ausgeliehene den früheren: zwei Regeln für dieselbe Frage.
func TestLMFPlan_KlasseZweimalImPlan_FruehesterTerminGilt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM lmf_plaene`); err != nil {
			t.Logf("Aufräumen: %v", err)
		}
	})
	tag := func(d string) time.Time {
		x, err := time.ParseInLocation("2006-01-02", d, schulzeit.Zone())
		if err != nil {
			t.Fatalf("Testdatum %q: %v", d, err)
		}
		return schulzeit.TagesEnde(x)
	}
	anna := testdaten.LegeSchuelerAn(t, pool, "Z-1", "Anna", "9H1")
	annaLmf := testdaten.LegeAusleiheAmTagAn(t, pool, anna, "LMF Mathe 9 Zwei", ausleihtagImSchuljahr(), tag("2027-07-31"))

	// Zeile 1 (Mo 28.06., 1. Std.) und Zeile 7 (Di 29.06., 1. Std., das Ende) nennen dieselbe
	// Klasse.
	rec := lmfPlanAufruf(t, srv, http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-06-29","letzte_stunde":1,"stunden_je_tag":6,"zeilen":[`+
			`{"klassen":["9H1"]},{"vermerk":"2"},{"vermerk":"3"},{"vermerk":"4"},{"vermerk":"5"},{"vermerk":"6"},`+
			`{"klassen":["9H1"],"vermerk":"zweiter Termin"}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("speichern: %d %s", rec.Code, rec.Body.String())
	}
	if rec = lmfPlanAufruf(t, srv, http.MethodPost, "rueckgabe", ""); rec.Code != http.StatusOK {
		t.Fatalf("veröffentlichen: %d %s", rec.Code, rec.Body.String())
	}

	// Was der Ausleihdienst beim nächsten Schulbuch sagen würde …
	repo := repository.NewLMFAbfragen(pool)
	lage, err := repo.LadeRueckgabeTerminLage(ctx, "9H1", tag("2027-06-01"))
	if err != nil || !lage.Bevorstehend {
		t.Fatalf("Termin für 9H1: bevorstehend=%v err=%v", lage.Bevorstehend, err)
	}
	// … muss dasselbe sein wie das, was am schon ausgeliehenen Buch steht.
	ist := testdaten.LadeFrist(t, pool, annaLmf)
	soll := schulzeit.TagesEnde(lage.Naechster)
	if !ist.Equal(soll) {
		t.Errorf("Frist des offenen Buchs %v, der Ausleihdienst nennt %v — zwei Regeln für dieselbe Klasse",
			ist.In(schulzeit.Zone()), soll.In(schulzeit.Zone()))
	}
	if !ist.Equal(tag("2027-06-28")) {
		t.Errorf("ist.In(schulzeit.Zone()) = %v, erwartet der frühere Termin 28.06.2027", ist.In(schulzeit.Zone()))
	}
}

// Der Vorschlag für einen neuen Plan: ohne Vorjahr aus der Regel (Abschluss zuerst,
// Oberstufe ausgelassen); mit vorbeigegangenem Vorjahr dessen Reihenfolge plus neue Klassen.
func TestLMFPlan_VorschlagAusVorjahrOderRegel(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM lmf_plaene`); err != nil {
			t.Logf("Aufräumen: %v", err)
		}
	})
	testdaten.LegeSchuelerAn(t, pool, "V-1", "A", "8G1")
	testdaten.LegeSchuelerAn(t, pool, "V-2", "B", "9H1")
	testdaten.LegeSchuelerAn(t, pool, "V-3", "C", "Q1")
	testdaten.LegeSchuelerAn(t, pool, "V-4", "D", "12T1")

	// Die Uhr steht auf dem 06.09.2026: Die nächsten Sommerferien sind 2027 (28.06.–06.08.).
	srv.Uhr = func() time.Time { return time.Date(2026, 9, 6, 10, 0, 0, 0, schulzeit.Zone()) }
	lies := func() lmfPlanStandAntwort {
		t.Helper()
		rec := lmfPlanAufruf(t, srv, http.MethodGet, "rueckgabe", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("lesen: %d %s", rec.Code, rec.Body.String())
		}
		var a lmfPlanStandAntwort
		if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
			t.Fatal(err)
		}
		return a
	}
	a := lies()
	if a.Plan != nil || a.Vorschlag == nil || a.Vorschlag.Quelle != "regel" {
		t.Fatalf("ohne Plan: %+v", a)
	}
	// Der Rahmen-Vorschlag: Donnerstag vor den Sommerferien 2027, 4. Stunde.
	if r := a.Vorschlag.Rahmen; r.LetzterTag != "2027-06-24" || r.LetzteStunde != 4 || r.StundenJeTag != 6 || r.ErsterTag != "" {
		t.Errorf("Rahmen-Vorgabe Rückgabe: %+v", r)
	}
	if f := a.Sommerferien; f.Jahr != 2027 || !f.Bekannt || f.Von != "2027-06-28" || f.Bis != "2027-08-06" {
		t.Errorf("Sommerferien: %+v", f)
	}
	// Das Vokabular zeigt Klassen in seiner Anzeigeform (Migration 087: „09H1"). Am Ende
	// stehen die zwei Zeilen ohne Klasse, mit denen dem Excel der Schule endet (ab67484a).
	if klassenFolge(a.Vorschlag.Zeilen) != "09H1,08G1,," {
		t.Errorf("Regel-Reihenfolge (Abschluss zuerst): %+v", a.Vorschlag.Zeilen)
	}
	if s := schlusszeilen(a.Vorschlag.Zeilen); s != "Nachzügler|Aufräumen" {
		t.Errorf("Regel-Vorschlag endet wie das Excel: %q", s)
	}
	if strings.Join(a.Vorschlag.Ausgelassen, ",") != "Q1,12T1" {
		t.Errorf("Oberstufe ausgelassen (Jahrgang absteigend, ohne Ziffer zuerst): %v", a.Vorschlag.Ausgelassen)
	}

	// Ein Plan in der Vergangenheit (2020): vorbei → Vorschlag aus dem Vorjahr, in dessen
	// Reihenfolge (8G1 vor 9H1), ergänzt um die neue Klasse 7R1 am Ende.
	rec := lmfPlanAufruf(t, srv, http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2020-06-15","letzte_stunde":2,"stunden_je_tag":6,"ausgelassen":["Q1","12T1"],"zeilen":[{"klassen":["8G1"]},{"klassen":["9H1"],"vermerk":"bis 11. eingesammelt"}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("Vorjahresplan: %d %s", rec.Code, rec.Body.String())
	}
	testdaten.LegeSchuelerAn(t, pool, "V-5", "E", "7R1")
	a = lies()
	if a.Plan == nil || !a.Vorbei || a.Vorschlag == nil || a.Vorschlag.Quelle != "vorjahr" {
		t.Fatalf("mit vergangenem Plan: plan=%v vorbei=%v vorschlag=%+v", a.Plan != nil, a.Vorbei, a.Vorschlag)
	}
	z := a.Vorschlag.Zeilen
	if klassenFolge(z) != "08G1,09H1,07R1" || z[1].Vermerk != "nur Rückgabe · bis 11. eingesammelt" {
		t.Errorf("Vorjahres-Reihenfolge plus neue Klasse: %+v", z)
	}
	if strings.Join(a.Vorschlag.Ausgelassen, ",") != "12T1,Q1" {
		t.Errorf("Auslassungen übernommen (aus dem Plan, nach Normschlüssel): %v", a.Vorschlag.Ausgelassen)
	}
	if len(a.Klassen) != 5 {
		t.Errorf("Klassen des Vokabulars: %v", a.Klassen)
	}
	// „Nur Rückgabe" vor den Ferien steht als Vorbelegung im Vermerk:
	// 9H1 ist Abschlussklasse und trägt es zusätzlich zum Vorjahres-Vermerk; 8G1 und 7R1
	// tauschen (Vorgabe der Eingangsjahrgänge 5 und 7: erst die 6er geben nur ab).
	if z[1].Vermerk != "nur Rückgabe · bis 11. eingesammelt" || z[0].Vermerk != "" || z[2].Vermerk != "" ||
		len(a.Eingangsjahrgaenge) != 2 || a.Eingangsjahrgaenge[0] != 5 || a.Eingangsjahrgaenge[1] != 7 {
		t.Errorf("Vermerke %q/%q/%q, Eingangsjahrgänge %v", z[0].Vermerk, z[1].Vermerk, z[2].Vermerk, a.Eingangsjahrgaenge)
	}
	testdaten.LegeSchuelerAn(t, pool, "V-6", "F", "6F1")
	testdaten.LegeSchuelerAn(t, pool, "V-7", "G", "5F2")
	a = lies()
	vermerke := map[string]string{}
	for _, zeile := range a.Vorschlag.Zeilen {
		vermerke[strings.Join(zeile.Klassen, "/")] = zeile.Vermerk
	}
	if vermerke["06F1"] != "nur Rückgabe" || vermerke["05F2"] != "" || vermerke["07R1"] != "" {
		t.Errorf("die 6er werden neu gebildet und geben nur ab, die 5er nicht: %v", vermerke)
	}

	// Der Ausgabe-Plan nach den Ferien schlägt nur die Eingangsjahrgänge vor (5er, 7er);
	// alle anderen Klassen liegen unter „Nicht im Plan", ohne Vorbelegung „nur Rückgabe".
	rec = lmfPlanAufruf(t, srv, http.MethodGet, "ausgabe", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("Ausgabe lesen: %d %s", rec.Code, rec.Body.String())
	}
	var ausgabe lmfPlanStandAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &ausgabe); err != nil {
		t.Fatal(err)
	}
	if ausgabe.Vorschlag == nil || klassenFolge(ausgabe.Vorschlag.Zeilen) != "07R1,05F2,," {
		t.Errorf("Ausgabe-Vorschlag (nur Eingangsjahrgänge, Jahrgang absteigend): %+v", ausgabe.Vorschlag)
	}
	if s := schlusszeilen(ausgabe.Vorschlag.Zeilen); s != "Nachzügler|Aufräumen" {
		t.Errorf("Ausgabe-Vorschlag endet wie das Excel: %q", s)
	}
	// Der Ausgabe-Plan beginnt am ersten Schultag nach den Ferien 2027 (Montag 09.08.) in
	// der 2. Stunde — wie der Plan 2026 der Schule (Mo 10.08., 2. Std.).
	if ausgabe.Vorschlag != nil {
		if r := ausgabe.Vorschlag.Rahmen; r.ErsterTag != "2027-08-09" || r.Startstunde != 2 || r.LetzterTag != "" {
			t.Errorf("Rahmen-Vorgabe Ausgabe: %+v", r)
		}
	}
	// Jenseits der Tabelle: das Jahr kommt, die Tage nicht — der Planer bittet um den Termin.
	srv.Uhr = func() time.Time { return time.Date(2031, 3, 1, 10, 0, 0, 0, schulzeit.Zone()) }
	if a = lies(); a.Sommerferien.Bekannt || a.Sommerferien.Jahr != 2031 || a.Vorschlag == nil || a.Vorschlag.Rahmen.LetzterTag != "" || a.Vorschlag.Rahmen.LetzteStunde != 4 {
		t.Errorf("ohne hinterlegte Ferien: %+v / %+v", a.Sommerferien, a.Vorschlag)
	}
	// Reihenfolge wie LMFAbfragen.LadeKlassenMitSchuelern: Abschluss zuerst, dann Jahrgang
	// absteigend (ohne Ziffer = 99).
	if ausgabe.Vorschlag != nil && strings.Join(ausgabe.Vorschlag.Ausgelassen, ",") != "09H1,Q1,12T1,08G1,06F1" {
		t.Errorf("Ausgabe: alle anderen ausgelassen: %v", ausgabe.Vorschlag.Ausgelassen)
	}
	// Kein Vermerk „nur Rückgabe" — die Vorbelegung gehört zum Büchertausch, nicht zur
	// Ausgabe. Geprüft wird der Vermerk der Zeilen mit Klassen; die zwei Schlusszeilen ohne
	// Klasse tragen ihren eigenen Text und stehen eine Zeile höher.
	for _, zeile := range ausgabe.Vorschlag.Zeilen {
		if len(zeile.Klassen) > 0 && zeile.Vermerk != "" {
			t.Errorf("Ausgabe-Plan kennt kein „nur Rückgabe“: %v %q", zeile.Klassen, zeile.Vermerk)
		}
	}
}

// schlusszeilen nennt die Vermerke der abschließenden Zeilen ohne Klasse, mit | getrennt.
func schlusszeilen(zeilen []repository.LMFPlanZeile) string {
	var teile []string
	for _, z := range zeilen {
		if len(z.Klassen) == 0 {
			teile = append(teile, z.Vermerk)
		}
	}
	return strings.Join(teile, "|")
}

// klassenFolge nennt die erste Klasse jeder Zeile, kommagetrennt.
func klassenFolge(zeilen []repository.LMFPlanZeile) string {
	var teile []string
	for _, z := range zeilen {
		teile = append(teile, strings.Join(z.Klassen, "/"))
	}
	return strings.Join(teile, ",")
}

// Verliert eine Klasse ihren Termin, kehrt die Frist zum Stichtag ihres Jahrgangs zurück: bis
// Jahrgang 10 zum Donnerstag vor den Sommerferien, in der Oberstufe zum 31. Juli. Beide Klassen
// teilen sich eine Zeile und verlieren ihren Termin zusammen, der Rückweg muss sie trotzdem
// trennen.
func TestLMFPlan_OhneTerminGiltDerStichtagDesJahrgangs(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM lmf_plaene`); err != nil {
			t.Logf("Aufräumen: %v", err)
		}
	})
	tagesEnde := func(jahr int, monat time.Month, tag int) time.Time {
		return schulzeit.TagesEnde(time.Date(jahr, monat, tag, 0, 0, 0, 0, schulzeit.Zone()))
	}

	anna := testdaten.LegeSchuelerAn(t, pool, "ST-1", "Anna", "9H1")
	annaLmf := testdaten.LegeAusleiheAmTagAn(t, pool, anna, "LMF Mathe 9 Anna", ausleihtagImSchuljahr(), tagesEnde(2027, time.June, 24))
	zoe := testdaten.LegeSchuelerAn(t, pool, "ST-2", "Zoe", "12T")
	zoeLmf := testdaten.LegeAusleiheAmTagAn(t, pool, zoe, "LMF Physik Q1 Zoe", ausleihtagImSchuljahr(), tagesEnde(2027, time.July, 31))

	if rec := lmfPlanAufruf(t, srv, http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-06-21","letzte_stunde":3,"stunden_je_tag":6,"zeilen":[{"klassen":["9H1","12T"]}]}`); rec.Code != http.StatusOK {
		t.Fatalf("Plan anlegen: %d %s", rec.Code, rec.Body.String())
	}
	if rec := lmfPlanAufruf(t, srv, http.MethodPost, "rueckgabe", ""); rec.Code != http.StatusOK {
		t.Fatalf("veröffentlichen: %d %s", rec.Code, rec.Body.String())
	}
	for _, id := range []string{annaLmf, zoeLmf} {
		if ist := testdaten.LadeFrist(t, pool, id); !ist.Equal(tagesEnde(2027, time.June, 21)) {
			t.Fatalf("Aufbau: Frist %v folgt dem Termin am 21.06.2027 nicht", ist.In(schulzeit.Zone()))
		}
	}

	// Beide Klassen fallen aus dem Plan.
	if rec := lmfPlanAufruf(t, srv, http.MethodPut, "rueckgabe",
		`{"letzter_tag":"2027-06-21","letzte_stunde":3,"stunden_je_tag":6,"zeilen":[{"vermerk":"Bücher setzen"}]}`); rec.Code != http.StatusOK {
		t.Fatalf("Klassen aus dem Plan nehmen: %d %s", rec.Code, rec.Body.String())
	}
	if ist, will := testdaten.LadeFrist(t, pool, annaLmf), tagesEnde(2027, time.June, 24); !ist.Equal(will) {
		t.Errorf("Annas Frist ohne Termin: %v, erwartet den Donnerstag vor den Sommerferien %v", ist.In(schulzeit.Zone()), will)
	}
	if ist, will := testdaten.LadeFrist(t, pool, zoeLmf), tagesEnde(2027, time.July, 31); !ist.Equal(will) {
		t.Errorf("Zoes Frist ohne Termin: %v, erwartet in der Oberstufe den %v", ist.In(schulzeit.Zone()), will)
	}
}

// ausleihtagImSchuljahr ist der Ausleihtag der Bücher in den Tests des Plans: im Schuljahr 2026/27
// und vor dem Tausch jedes Plans hier. Mit dem heutigen Tag gälte ein Schulbuch ab dem Tauschbeginn
// im Juni 2027 als im Tausch ausgegeben, und seine Frist ginge ins nächste Schuljahr (F51).
func ausleihtagImSchuljahr() time.Time {
	return time.Date(2026, time.September, 1, 10, 0, 0, 0, schulzeit.Zone())
}

// lmfPlanAufruf ruft die Plan-Handler wie der Router: {art} im Pfad. Speichern und Verwerfen tragen
// den Stand, den der Planer jetzt laden würde (geladenerStand).
func lmfPlanAufruf(t *testing.T, srv *Tueren, methode, art, body string) *httptest.ResponseRecorder {
	t.Helper()
	switch methode {
	case http.MethodPut:
		body = mitGeladenemStand(t, srv.DB.Pool, art, body)
	case http.MethodDelete:
		return verwirfLMFPlan(srv, art, geladenerStand(t, srv.DB.Pool, art))
	}
	req := httptest.NewRequest(methode, "/api/lmf-plan/"+art, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("art", art)
	rec := httptest.NewRecorder()
	switch methode {
	case http.MethodGet:
		srv.LMFPlan()(rec, req)
	case http.MethodPut:
		srv.LMFPlanSchreiben()(rec, req)
	case http.MethodPost:
		srv.LMFPlanVeroeffentlichen()(rec, req)
	default:
		t.Fatalf("keine Tür für %s", methode)
	}
	return rec
}

// verwirfLMFPlan ruft das Verwerfen mit dem Stand, den der Planer geladen hat.
func verwirfLMFPlan(srv *Tueren, art, stand string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodDelete, "/api/lmf-plan/"+art+"?stand="+url.QueryEscape(stand), http.NoBody)
	req.SetPathValue("art", art)
	rec := httptest.NewRecorder()
	srv.LMFPlanVerwerfen()(rec, req)
	return rec
}

// mitGeladenemStand trägt in den Rumpf eines Speicherns den Stempel des Plans ein, den der
// Planer jetzt laden würde, wie es die Oberfläche tut. Ein Rumpf, der den Stempel selbst nennt,
// bleibt, wie er ist.
func mitGeladenemStand(t *testing.T, pool db.Pool, art, body string) string {
	t.Helper()
	var rumpf map[string]any
	if err := json.Unmarshal([]byte(body), &rumpf); err != nil {
		t.Fatalf("Rumpf %q ist kein JSON-Objekt: %v", body, err)
	}
	if _, genannt := rumpf["aktualisiert_am"]; genannt {
		return body
	}
	rumpf["aktualisiert_am"] = geladenerStand(t, pool, art)
	roh, err := json.Marshal(rumpf)
	if err != nil {
		t.Fatalf("Rumpf schreiben: %v", err)
	}
	return string(roh)
}

// geladenerStand ist der Stempel des Plans, den der Planer jetzt laden würde; leer ohne Plan.
func geladenerStand(t *testing.T, pool db.Pool, art string) string {
	t.Helper()
	stand, err := repository.NewLMFAbfragen(pool).LadeNeuestenPlan(context.Background(), art)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("Plan %s lesen: %v", art, err)
	}
	return stand.Plan.AktualisiertAm
}
