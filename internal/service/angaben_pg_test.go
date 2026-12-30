package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"bibliothek/internal/katalogdienste"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Der Abgleich der Angaben fragt je Titel nur die DNB und trägt Autor, Verlag, Jahr, Reihe und Sprache in
// leere Felder ein. Echte Datenbank, nachgestellte DNB.

// dnbSatz ist die Antwort der DNB mit einem Satz zur ISBN.
func dnbSatz(autor, verlag, jahr string) string {
	return fmt.Sprintf(`<searchRetrieveResponse xmlns="http://www.loc.gov/zing/srw/">
  <numberOfRecords>1</numberOfRecords>
  <records><record><recordData>
    <record xmlns="http://www.loc.gov/MARC21/slim">
      <datafield tag="245" ind1="1" ind2="0"><subfield code="a">Angaben-Probe</subfield></datafield>
      <datafield tag="100" ind1="1" ind2=" "><subfield code="a">%s</subfield></datafield>
      <datafield tag="264" ind1=" " ind2="1"><subfield code="a">Musterstadt</subfield><subfield code="b">%s</subfield><subfield code="c">%s</subfield></datafield>
    </record>
  </recordData></record></records>
</searchRetrieveResponse>`, autor, verlag, jahr)
}

// dnbAttrappe stellt die DNB nach: dieselbe Antwort auf jede Anfrage, oder ausfall für ein Netz
// ohne DNB. Sie zählt die Anfragen; eine an eine andere Adresse als die DNB ist ein Fehler.
type dnbAttrappe struct {
	t        *testing.T
	status   int
	rumpf    string
	ausfall  bool
	anfragen atomic.Int32
	// danach läuft nach jeder Anfrage, etwa um den Server mitten im Lauf enden zu lassen.
	danach func()
}

func (a *dnbAttrappe) client() *katalogdienste.MetadatenClient {
	c := katalogdienste.NewMetadatenClient()
	c.SetzeHTTPClientFuerTest(&http.Client{Transport: &dnbTransportAttrappe{antwort: a.antworte}})
	return c
}

func (a *dnbAttrappe) antworte(req *http.Request) (*http.Response, error) {
	if req.URL.Host != "services.dnb.de" {
		a.t.Errorf("gefragt: %s — der Abgleich der Angaben fragt nur die DNB", req.URL.Host)
	}
	a.anfragen.Add(1)
	if a.danach != nil {
		a.danach()
	}
	if a.ausfall {
		return nil, errors.New("testnetz: DNB nicht erreichbar")
	}
	return &http.Response{StatusCode: a.status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(a.rumpf)), Request: req}, nil
}

// angabenTitel legt einen Titel mit ISBN an; leer und 0 heißen, die Angabe fehlt.
func angabenTitel(t *testing.T, pool *pgxpool.Pool, isbn, autor, verlag string, jahr int) repository.TitelMitISBN {
	t.Helper()
	var titel repository.TitelMitISBN
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO buecher_titel (titel, isbn, autor, verlag, erscheinungsjahr)
		VALUES ('Angaben-Probe ' || $1, $1, NULLIF($2, ''), NULLIF($3, ''), NULLIF($4::int, 0))
		RETURNING id, isbn`, isbn, autor, verlag, jahr).Scan(&titel.ID, &titel.ISBN); err != nil {
		t.Fatalf("Titel %s anlegen: %v", isbn, err)
	}
	return titel
}

type angabenAmTitel struct {
	autor, verlag, gefragt string
	jahr                   int
}

func angabenVon(t *testing.T, pool *pgxpool.Pool, id string) angabenAmTitel {
	t.Helper()
	var a angabenAmTitel
	if err := pool.QueryRow(context.Background(), `
		SELECT COALESCE(autor, ''), COALESCE(verlag, ''), COALESCE(erscheinungsjahr, 0), COALESCE(angaben_abgleich_isbn, '')
		FROM buecher_titel WHERE id = $1`, id).Scan(&a.autor, &a.verlag, &a.jahr, &a.gefragt); err != nil {
		t.Fatal(err)
	}
	return a
}

// inDerAngabenAuswahl sagt, ob der nächste Lauf den Titel wieder fragt.
func inDerAngabenAuswahl(t *testing.T, pool *pgxpool.Pool, id string) bool {
	t.Helper()
	auswahl, err := repository.LadeTitelFuerAngabenAbgleich(context.Background(), pool)
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(auswahl, func(titel repository.TitelMitISBN) bool { return titel.ID == id })
}

func verarbeiteMit(pool *pgxpool.Pool, dnb *dnbAttrappe, titel repository.TitelMitISBN) angabenStand {
	var stand angabenStand
	NewAngabenDienst(pool).verarbeiteAngaben(context.Background(), dnb.client(), titel, &stand)
	return stand
}

func TestVerarbeiteAngaben_ErgaenztNurLeereFelder(t *testing.T) {
	pool := pgtest.Pool(t)
	dnb := &dnbAttrappe{t: t, status: http.StatusOK, rumpf: dnbSatz("Muster, Erika", "Musterverlag", "[2021]")}

	faelle := []struct {
		name          string
		isbn          string
		autor, verlag string
		jahr          int
		erwartet      angabenAmTitel
		ergaenzt      bool
	}{
		{"alles leer", "9789991942019", "", "", 0,
			angabenAmTitel{"Muster, Erika", "Musterverlag", "9789991942019", 2021}, true},
		{"Autor von Hand bleibt", "9789991942026", "Eigener Autor", "", 0,
			angabenAmTitel{"Eigener Autor", "Musterverlag", "9789991942026", 2021}, true},
		{"Verlag und Jahr von Hand bleiben", "9789991942057", "", "Eigener Verlag", 1999,
			angabenAmTitel{"Muster, Erika", "Eigener Verlag", "9789991942057", 1999}, true},
		{"nichts leer, nichts geändert", "9789991942033", "Eigener Autor", "Eigener Verlag", 1999,
			angabenAmTitel{"Eigener Autor", "Eigener Verlag", "9789991942033", 1999}, false},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			titel := angabenTitel(t, pool, f.isbn, f.autor, f.verlag, f.jahr)

			stand := verarbeiteMit(pool, dnb, titel)

			if got := angabenVon(t, pool, titel.ID); got != f.erwartet {
				t.Errorf("am Titel %+v, erwartet %+v", got, f.erwartet)
			}
			if got := stand.ergaenzt == 1; got != f.ergaenzt {
				t.Errorf("als ergänzt gezählt: %v, erwartet %v (Stand %+v)", got, f.ergaenzt, stand)
			}
			if inDerAngabenAuswahl(t, pool, titel.ID) {
				t.Error("der Titel bleibt in der Auswahl, obwohl die DNB zu seiner ISBN geantwortet hat")
			}
		})
	}
}

// spaltenbreite ist die Breite der Spalten autor, verlag, reihe und sprache (schema.sql).
const spaltenbreite = 255

// Eine Angabe breiter als die Spalte bleibt draußen, statt das Schreiben der übrigen scheitern zu
// lassen; gemessen in der Form, in der die Datenbank sie speichert, mit Leerraum in Folge als einem
// Zeichen. Ein Jahr, das keins sein kann, bleibt auch draußen.
func TestVerarbeiteAngaben_NimmtNurWasPasst(t *testing.T) {
	pool := pgtest.Pool(t)
	breit := strings.Repeat("ü", spaltenbreite-5) + strings.Repeat(" ", 10) + "x"
	dnb := &dnbAttrappe{t: t, status: http.StatusOK, rumpf: dnbSatz(breit, strings.Repeat("Ä", spaltenbreite+1), "c2021")}
	titel := angabenTitel(t, pool, "9789991942040", "", "", 0)

	stand := verarbeiteMit(pool, dnb, titel)

	erwartet := angabenAmTitel{strings.Repeat("ü", spaltenbreite-5) + " x", "", "9789991942040", 0}
	if got := angabenVon(t, pool, titel.ID); got != erwartet || stand.ergaenzt != 1 {
		t.Errorf("am Titel %+v, Stand %+v — erwartet %+v und ergänzt", got, stand, erwartet)
	}
}

// Kennt die DNB die ISBN nicht, ist der Titel gefragt: Ein neuer Lauf fände dasselbe. Ist sie nicht
// erreichbar oder weist sie ab, hat sie nichts über den Titel gesagt; er bleibt in der Auswahl.
func TestVerarbeiteAngaben_VermerktNurEineAntwortDerDNB(t *testing.T) {
	pool := pgtest.Pool(t)
	ohneSatz := `<searchRetrieveResponse xmlns="http://www.loc.gov/zing/srw/"><numberOfRecords>0</numberOfRecords></searchRetrieveResponse>`

	faelle := []struct {
		name      string
		dnb       *dnbAttrappe
		gefragt   bool
		abbruch   bool
		unbekannt int
	}{
		{"kennt die ISBN nicht", &dnbAttrappe{t: t, status: http.StatusOK, rumpf: ohneSatz}, true, false, 1},
		{"nicht erreichbar", &dnbAttrappe{t: t, ausfall: true}, false, false, 0},
		{"weist ab", &dnbAttrappe{t: t, status: http.StatusTooManyRequests}, false, true, 0},
	}
	for i, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			titel := angabenTitel(t, pool, fmt.Sprintf("97899919421%d0", i), "", "", 0)

			stand := verarbeiteMit(pool, f.dnb, titel)

			if got := angabenVon(t, pool, titel.ID).gefragt != ""; got != f.gefragt {
				t.Errorf("als gefragt vermerkt: %v, erwartet %v", got, f.gefragt)
			}
			if got := inDerAngabenAuswahl(t, pool, titel.ID); got == f.gefragt {
				t.Errorf("in der Auswahl: %v, erwartet %v", got, !f.gefragt)
			}
			if got := stand.abbruch != nil; got != f.abbruch || stand.unbekannt != f.unbekannt {
				t.Errorf("Stand %+v, erwartet Abbruch %v und unbekannt %d", stand, f.abbruch, f.unbekannt)
			}
		})
	}
}

// Zwischen Auswahl und Schreiben liegt die Laufzeit des Abgleichs. Die Angaben der alten ISBN
// gehören nicht an die berichtigte, und die neue ISBN muss der nächste Lauf fragen.
func TestVerarbeiteAngaben_ISBNWaehrendDesLaufsBerichtigt(t *testing.T) {
	pool := pgtest.Pool(t)
	dnb := &dnbAttrappe{t: t, status: http.StatusOK, rumpf: dnbSatz("Muster, Erika", "Musterverlag", "2021")}
	titel := angabenTitel(t, pool, "9789991942064", "", "", 0)
	if _, err := pool.Exec(context.Background(), `UPDATE buecher_titel SET isbn = '9789991942071' WHERE id = $1`, titel.ID); err != nil {
		t.Fatal(err)
	}

	verarbeiteMit(pool, dnb, titel)

	if got := angabenVon(t, pool, titel.ID); got != (angabenAmTitel{}) {
		t.Errorf("am Titel %+v — die Angaben der alten ISBN stehen an der berichtigten", got)
	}
	if !inDerAngabenAuswahl(t, pool, titel.ID) {
		t.Error("die berichtigte ISBN fragt kein Lauf mehr")
	}
}

// Eine neue ISBN holt einen schon gefragten Titel von selbst wieder in die Auswahl.
func TestAngabenAbgleichAuswahl_NeueISBNFragtWieder(t *testing.T) {
	pool := pgtest.Pool(t)
	titel := angabenTitel(t, pool, "9789991942088", "", "", 0)
	if err := repository.VermerkeAngabenAbgleich(context.Background(), pool, titel.ID, titel.ISBN); err != nil {
		t.Fatal(err)
	}
	if inDerAngabenAuswahl(t, pool, titel.ID) {
		t.Fatal("der gefragte Titel steht noch in der Auswahl")
	}
	if _, err := pool.Exec(context.Background(), `UPDATE buecher_titel SET isbn = '9789991942095' WHERE id = $1`, titel.ID); err != nil {
		t.Fatal(err)
	}
	if !inDerAngabenAuswahl(t, pool, titel.ID) {
		t.Error("nach der neuen ISBN fehlt der Titel in der Auswahl")
	}
}

func TestErgaenzeFehlendeAngaben_EinLaufUeberDieAuswahl(t *testing.T) {
	pool := pgtest.Pool(t)
	leer := angabenTitel(t, pool, "9789991942101", "", "", 0)
	voll := angabenTitel(t, pool, "9789991942118", "Eigener Autor", "Eigener Verlag", 1999)
	if _, err := pool.Exec(context.Background(), `UPDATE buecher_titel SET sprache = 'Deutsch' WHERE id = $1`, voll.ID); err != nil {
		t.Fatal(err)
	}
	dnb := &dnbAttrappe{t: t, status: http.StatusOK, rumpf: dnbSatz("Muster, Erika", "Musterverlag", "2021")}

	svc := NewAngabenDienst(pool)
	svc.katalog, svc.takt = dnb.client, time.Millisecond
	svc.ErgaenzeFehlendeAngaben(t.Context())

	if got := angabenVon(t, pool, leer.ID); got != (angabenAmTitel{"Muster, Erika", "Musterverlag", leer.ISBN, 2021}) {
		t.Errorf("Titel ohne Angaben: %+v", got)
	}
	if got := angabenVon(t, pool, voll.ID); got.gefragt != "" {
		t.Errorf("Titel mit allen Angaben: %+v — der Lauf hat ihn gefragt", got)
	}
	if svc.laeuft.Load() {
		t.Error("nach dem Lauf steht der Merker noch: Jeder weitere Lauf würde übersprungen")
	}
}

// Weist die DNB ab, hört der Lauf beim ersten Titel auf; ist sie nicht erreichbar, nach dem dritten
// in Folge. Die übrigen fragt der nächste Lauf.
func TestErgaenzeFehlendeAngaben_HoertBeiAusfallAuf(t *testing.T) {
	faelle := []struct {
		name     string
		dnb      *dnbAttrappe
		anfragen int32
	}{
		{"weist ab", &dnbAttrappe{t: t, status: http.StatusTooManyRequests}, 1},
		{"nicht erreichbar", &dnbAttrappe{t: t, ausfall: true}, angabenAusfallGrenze},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			pool := pgtest.Pool(t)
			for i := range 5 {
				angabenTitel(t, pool, fmt.Sprintf("97899919422%d0", i), "", "", 0)
			}

			svc := NewAngabenDienst(pool)
			svc.katalog, svc.takt = f.dnb.client, time.Millisecond
			svc.ErgaenzeFehlendeAngaben(t.Context())

			if got := f.dnb.anfragen.Load(); got != f.anfragen {
				t.Errorf("%d Anfragen an die DNB, erwartet %d", got, f.anfragen)
			}
		})
	}
}

// Fährt der Server mitten im Lauf herunter, fragt der Lauf keinen weiteren Titel; der nächste
// fragt sie. Beginnt er mit beendetem Kontext, fragt er gar nicht.
func TestErgaenzeFehlendeAngaben_EndetMitDemServer(t *testing.T) {
	faelle := []struct {
		name         string
		vorDemLauf   bool
		anfragen     int32
		inDerAuswahl int
	}{
		{"mitten im Lauf", false, 1, 3},
		{"vor dem Lauf", true, 0, 3},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			pool := pgtest.Pool(t)
			var titel []repository.TitelMitISBN
			for i := range 3 {
				titel = append(titel, angabenTitel(t, pool, fmt.Sprintf("97899919423%d0", i), "", "", 0))
			}
			ctx, beende := context.WithCancel(t.Context())
			dnb := &dnbAttrappe{t: t, status: http.StatusOK, rumpf: dnbSatz("Muster, Erika", "Musterverlag", "2021"), danach: beende}
			if f.vorDemLauf {
				beende()
			}

			// Jede Zeile der Stufe WARN oder ERROR zählt der Fehlerstand, und sein Wächter mailt sie.
			var protokoll bytes.Buffer
			vorher := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&protokoll, nil)))
			t.Cleanup(func() { slog.SetDefault(vorher) })

			svc := NewAngabenDienst(pool)
			svc.katalog, svc.takt = dnb.client, time.Millisecond
			svc.ErgaenzeFehlendeAngaben(ctx)

			if got := dnb.anfragen.Load(); got != f.anfragen {
				t.Errorf("%d Anfragen an die DNB, erwartet %d", got, f.anfragen)
			}
			if log := protokoll.String(); strings.Contains(log, `"level":"WARN"`) || strings.Contains(log, `"level":"ERROR"`) {
				t.Errorf("das Ende des Servers steht als Fehler im Log:\n%s", log)
			}
			offen := 0
			for _, ti := range titel {
				if inDerAngabenAuswahl(t, pool, ti.ID) {
					offen++
				}
			}
			if offen != f.inDerAuswahl || svc.laeuft.Load() {
				t.Errorf("%d Titel in der Auswahl, erwartet %d; Merker %v", offen, f.inDerAuswahl, svc.laeuft.Load())
			}
		})
	}
}

// Start und Zeitplan teilen sich einen Dienst. Ein zweiter Lauf, während einer läuft, tut nichts
// und lässt den Merker stehen.
func TestErgaenzeFehlendeAngaben_ZweiterLaufWirdUebersprungen(t *testing.T) {
	pool := pgtest.Pool(t)
	titel := angabenTitel(t, pool, "9789991942255", "", "", 0)

	svc := NewAngabenDienst(pool)
	svc.laeuft.Store(true)
	svc.katalog = func() *katalogdienste.MetadatenClient {
		t.Error("der übersprungene Lauf fragt die DNB")
		return katalogdienste.NewMetadatenClient()
	}
	svc.ErgaenzeFehlendeAngaben(t.Context())

	if !inDerAngabenAuswahl(t, pool, titel.ID) {
		t.Error("der übersprungene Lauf hat den Titel angefasst")
	}
	if !svc.laeuft.Load() {
		t.Error("der übersprungene Lauf hat den Merker des laufenden zurückgesetzt")
	}
}

// Eine Panik im Lauf reißt den Prozess nicht mit und setzt den Merker zurück, sonst übersprängen
// alle künftigen Läufe.
func TestErgaenzeFehlendeAngaben_UeberlebtPanik(t *testing.T) {
	svc := &AngabenDienst{pool: panikDatenbank{}, takt: time.Millisecond}
	svc.ErgaenzeFehlendeAngaben(t.Context())

	if svc.laeuft.Load() {
		t.Error("laeuft blieb true nach der Panik — künftige Läufe überspringen still für immer")
	}
}
