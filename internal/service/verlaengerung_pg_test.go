package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Mittwoch, der 5. Februar 2031. Zwei, drei und vier Wochen nach dem 12. Februar liegen Mittwoche fern
// von Ferien und Feiertagen.
var verlaengernJetzt = time.Date(2031, time.February, 5, 10, 0, 0, 0, schulzeit.Zone())

// verlaengernFall ist Mia (7a) mit den zwei Einstellungen des Verlängerns.
type verlaengernFall struct {
	pool     *pgxpool.Pool
	mia, tom string
}

func legeVerlaengernFallAn(t *testing.T, hoechstens, tage string) verlaengernFall {
	t.Helper()
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	setzeEinstellungenFuerTest(t, pool, map[string]*string{
		"max_verlaengerungen_schueler": &hoechstens,
		"frist_verlaengerung_tage":     &tage,
		"sommerferien":                 strPtr(sommerferien2031),
	})
	return verlaengernFall{
		pool: pool,
		mia:  testdaten.LegeSchuelerAn(t, pool, "SV-MIA", "Mia", "07A"),
		tom:  testdaten.LegeSchuelerAn(t, pool, "SV-TOM", "Tom", "07A"),
	}
}

func (f verlaengernFall) aendere(t *testing.T, sql string, args ...any) {
	t.Helper()
	ergebnis, err := f.pool.Exec(t.Context(), sql, args...)
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	if ergebnis.RowsAffected() == 0 {
		t.Fatalf("%s: keine Zeile getroffen", sql)
	}
}

// merkeVor legt dem Schüler eine Vormerkung auf den Titel der Ausleihe an.
func (f verlaengernFall) merkeVor(t *testing.T, ausleiheID, schuelerID, status string) {
	t.Helper()
	f.aendere(t, `INSERT INTO vormerkungen (titel_id, schueler_id, status)
		SELECT e.titel_id, $2, $3 FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id WHERE a.id = $1`,
		ausleiheID, schuelerID, status)
}

type urteil struct {
	Verlaengerbarkeit Verlaengerbarkeit
	Noch              int
}

func (f verlaengernFall) urteile(t *testing.T, jetzt time.Time) map[string]urteil {
	t.Helper()
	ausleihen, err := LadeEigeneAusleihen(t.Context(), f.pool, f.mia, jetzt)
	if err != nil {
		t.Fatalf("Ausleihen lesen: %v", err)
	}
	urteile := map[string]urteil{}
	for _, a := range ausleihen {
		urteile[a.Titel] = urteil{a.Verlaengerbarkeit, a.NochVerlaengerbar}
	}
	return urteile
}

func (f verlaengernFall) zaehleVerlaengerungen(t *testing.T, ausleiheID string) (n int) {
	t.Helper()
	if err := f.pool.QueryRow(t.Context(), `SELECT verlaengerungen FROM ausleihen WHERE id = $1`, ausleiheID).Scan(&n); err != nil {
		t.Fatalf("Verlängerungen lesen: %v", err)
	}
	return n
}

// Zu jeder Ausleihe steht, ob das Kind sie selbst verlängern kann, und sonst der Grund. Auf eine
// Vormerkung, die niemand abholen darf, und auf die eigene wartet kein anderes Kind; wessen Buch schon
// im Abholfach liegt, wartet nicht mehr. Eine Sperre hält alles an und bleibt ungenannt.
func TestLadeEigeneAusleihen_NenntDenGrund(t *testing.T) {
	f := legeVerlaengernFallAn(t, "2", "21")
	frist := testdaten.FristEnde(2031, time.February, 12)
	lege := func(titel string, frist time.Time) string {
		t.Helper()
		return testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, titel, frist)
	}
	lege("frei", frist)
	f.aendere(t, `UPDATE ausleihen SET verlaengerungen = 1 WHERE id = $1`, lege("einmal verlängert", frist))
	f.aendere(t, `UPDATE ausleihen SET verlaengerungen = 2 WHERE id = $1`, lege("zweimal verlängert", frist))
	f.aendere(t, `UPDATE ausleihen SET verlaengerungen = 5 WHERE id = $1`, lege("fünfmal an der Theke", frist))
	f.aendere(t, `UPDATE ausleihen SET gesucht_seit = now() WHERE id = $1`, lege("gesucht", frist))
	f.aendere(t, `UPDATE ausleihen SET gesucht_seit = now() WHERE id = $1`,
		lege("gesucht, Frist vorbei", testdaten.FristEnde(2031, time.February, 4)))
	f.aendere(t, `UPDATE buecher_titel SET ist_lernmittel = true WHERE titel = 'Schulbuch' AND $1 <> ''`, lege("Schulbuch", frist))
	lege("überfällig", testdaten.FristEnde(2031, time.February, 4))
	lege("heute fällig", testdaten.FristEnde(2031, time.February, 5))

	f.merkeVor(t, lege("Tom wartet", frist), f.tom, "wartend")
	f.merkeVor(t, lege("Mia wartet selbst", frist), f.mia, "wartend")
	f.merkeVor(t, lege("liegt für Tom bereit", frist), f.tom, "abholbereit")
	gesperrt := testdaten.LegeSchuelerAn(t, f.pool, "SV-GESPERRT", "Gero", "07A")
	f.aendere(t, `UPDATE leser SET ist_gesperrt = true, block_reason = 'Grund' WHERE id = $1`, gesperrt)
	f.merkeVor(t, lege("Gero wartet gesperrt", frist), gesperrt, "wartend")

	f.aendere(t, `INSERT INTO geraete (modellname, barcode_id) VALUES ('Tablet', 'SV-GERAET')`)
	f.aendere(t, `INSERT INTO ausleihen (geraet_id, schueler_id, rueckgabe_frist)
		SELECT id, $1, $2 FROM geraete WHERE barcode_id = 'SV-GERAET'`, f.mia, frist)

	erwartet := map[string]urteil{
		"frei":                 {VerlaengernMoeglich, 2},
		"heute fällig":         {VerlaengernMoeglich, 2},
		"einmal verlängert":    {VerlaengernMoeglich, 1},
		"zweimal verlängert":   {VerlaengernHoechstzahl, 0},
		"fünfmal an der Theke": {VerlaengernHoechstzahl, 0},
		"gesucht":              {VerlaengernNurTheke, 2},
		// Nach Angabe des Kindes ist es zurück: „Bitte bring es in die Bibliothek“ wäre der falsche Satz.
		"gesucht, Frist vorbei": {VerlaengernNurTheke, 2},
		"Tablet":                {VerlaengernNurTheke, 2},
		"Schulbuch":             {VerlaengernSchulbuch, 2},
		"überfällig":            {VerlaengernUeberfaellig, 2},
		"Tom wartet":            {VerlaengernAndererWartet, 2},
		"Mia wartet selbst":     {VerlaengernMoeglich, 2},
		"liegt für Tom bereit":  {VerlaengernMoeglich, 2},
		"Gero wartet gesperrt":  {VerlaengernMoeglich, 2},
	}
	if diff := cmp.Diff(erwartet, f.urteile(t, verlaengernJetzt)); diff != "" {
		t.Errorf("Urteile (-erwartet +ist):\n%s", diff)
	}

	f.aendere(t, `UPDATE leser SET ist_gesperrt = true, block_reason = 'Grund' WHERE id = $1`, f.mia)
	for titel, u := range erwartet {
		if u.Verlaengerbarkeit != VerlaengernSchulbuch && u.Verlaengerbarkeit != VerlaengernUeberfaellig {
			erwartet[titel] = urteil{VerlaengernNurTheke, u.Noch}
		}
	}
	if diff := cmp.Diff(erwartet, f.urteile(t, verlaengernJetzt)); diff != "" {
		t.Errorf("gesperrte Schülerin (-erwartet +ist):\n%s", diff)
	}
}

// Mit 0 in den Einstellungen verlängert nur die Theke: Das Schülerkonto sagt zu keiner Ausleihe etwas,
// und ein Auftrag wird abgelehnt.
func TestVerlaengereEigeneAusleihe_NullUeberlaesstEsDerTheke(t *testing.T) {
	f := legeVerlaengernFallAn(t, "0", "21")
	frist := testdaten.FristEnde(2031, time.February, 12)
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, "Buch", frist)
	if diff := cmp.Diff(map[string]urteil{"Buch": {}}, f.urteile(t, verlaengernJetzt)); diff != "" {
		t.Errorf("Urteile (-erwartet +ist):\n%s", diff)
	}
	_, err := VerlaengereEigeneAusleihe(t.Context(), f.pool, f.mia, ausleihe, frist, verlaengernJetzt)
	var abgelehnt *VerlaengernAbgelehntFehler
	if !errors.As(err, &abgelehnt) {
		t.Errorf("Verlängern = %v, erwartet abgelehnt", err)
	}
	if got := testdaten.LadeFrist(t, f.pool, ausleihe); !got.Equal(frist) {
		t.Errorf("Frist %v, erwartet unverändert %v", got, frist)
	}
}

// Verlängert wird um die eingestellten Tage ab der bisherigen Frist, und jede Verlängerung zählt, bis
// die Höchstzahl erreicht ist.
func TestVerlaengereEigeneAusleihe_BisZurHoechstzahl(t *testing.T) {
	f := legeVerlaengernFallAn(t, "2", "14")
	frist := testdaten.FristEnde(2031, time.February, 12)
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, "Buch", frist)
	for _, schritt := range []struct {
		frist             time.Time
		verlaengerbarkeit Verlaengerbarkeit
		noch              int
	}{
		{testdaten.FristEnde(2031, time.February, 26), VerlaengernMoeglich, 1},
		{testdaten.FristEnde(2031, time.March, 12), VerlaengernHoechstzahl, 0},
	} {
		a, err := VerlaengereEigeneAusleihe(t.Context(), f.pool, f.mia, ausleihe, frist, verlaengernJetzt)
		if err != nil {
			t.Fatalf("Verlängern ab %v: %v", frist, err)
		}
		if !a.RueckgabeFrist.Equal(schritt.frist) || a.Verlaengerbarkeit != schritt.verlaengerbarkeit || a.NochVerlaengerbar != schritt.noch {
			t.Errorf("nach dem Verlängern: Frist %v, %q, noch %d; erwartet %v, %q, noch %d",
				a.RueckgabeFrist, a.Verlaengerbarkeit, a.NochVerlaengerbar, schritt.frist, schritt.verlaengerbarkeit, schritt.noch)
		}
		if got := testdaten.LadeFrist(t, f.pool, ausleihe); !got.Equal(schritt.frist) {
			t.Errorf("gespeicherte Frist %v, erwartet %v", got, schritt.frist)
		}
		frist = schritt.frist
	}
	_, err := VerlaengereEigeneAusleihe(t.Context(), f.pool, f.mia, ausleihe, frist, verlaengernJetzt)
	var abgelehnt *VerlaengernAbgelehntFehler
	if !errors.As(err, &abgelehnt) || abgelehnt.Grund != VerlaengernHoechstzahl {
		t.Errorf("drittes Verlängern = %v, erwartet abgelehnt wegen der Höchstzahl", err)
	}
	if n := f.zaehleVerlaengerungen(t, ausleihe); n != 2 {
		t.Errorf("%d Verlängerungen gezählt, erwartet 2", n)
	}
}

// Ein Abgänger verlängert bis zum letzten Schultag vor den Sommerferien, dem 4. Juli 2031, und danach
// nicht mehr: Die Frist bliebe dieselbe.
func TestVerlaengereEigeneAusleihe_AbgaengerBisZumLetztenSchultag(t *testing.T) {
	f := legeVerlaengernFallAn(t, "2", "21")
	f.aendere(t, `UPDATE leser SET klasse = '10R1' WHERE id = $1`, f.mia)
	jetzt := time.Date(2031, time.June, 23, 10, 0, 0, 0, schulzeit.Zone())
	frist, letzterSchultag := testdaten.FristEnde(2031, time.June, 30), testdaten.FristEnde(2031, time.July, 4)
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, "Buch", frist)
	a, err := VerlaengereEigeneAusleihe(t.Context(), f.pool, f.mia, ausleihe, frist, jetzt)
	if err != nil {
		t.Fatalf("Verlängern: %v", err)
	}
	if !a.RueckgabeFrist.Equal(letzterSchultag) || a.Verlaengerbarkeit != VerlaengernSchuljahrEnde {
		t.Errorf("Frist %v, %q; erwartet %v, %q", a.RueckgabeFrist, a.Verlaengerbarkeit, letzterSchultag, VerlaengernSchuljahrEnde)
	}
}

// Eine fremde und eine zurückgegebene Ausleihe findet das Schülerkonto nicht, und keine ändert sich.
func TestVerlaengereEigeneAusleihe_NurEigeneLaufende(t *testing.T) {
	f := legeVerlaengernFallAn(t, "2", "21")
	frist := testdaten.FristEnde(2031, time.February, 12)
	fremde := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.tom, "Bei Tom", frist)
	zurueck := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, "Zurück", frist)
	f.aendere(t, `UPDATE ausleihen SET rueckgabe_am = now() WHERE id = $1`, zurueck)
	for name, id := range map[string]string{"fremde": fremde, "zurückgegebene": zurueck} {
		if _, err := VerlaengereEigeneAusleihe(t.Context(), f.pool, f.mia, id, frist, verlaengernJetzt); !errors.Is(err, ErrNichtGefunden) {
			t.Errorf("%s Ausleihe verlängern = %v, erwartet ErrNichtGefunden", name, err)
		}
		if got := testdaten.LadeFrist(t, f.pool, id); !got.Equal(frist) {
			t.Errorf("%s Ausleihe: Frist %v, erwartet unverändert %v", name, got, frist)
		}
	}
}

// Kommt das Kind in den Papierkorb, während sein Konto noch offen ist, findet das Schülerkonto nichts mehr,
// und die Frist bleibt.
func TestVerlaengereEigeneAusleihe_KindImPapierkorb(t *testing.T) {
	f := legeVerlaengernFallAn(t, "2", "21")
	frist := testdaten.FristEnde(2031, time.February, 12)
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, "Buch", frist)
	f.aendere(t, `UPDATE leser SET deleted_at = now() WHERE id = $1`, f.mia)
	if _, err := LadeEigeneAusleihen(t.Context(), f.pool, f.mia, verlaengernJetzt); !errors.Is(err, ErrNichtGefunden) {
		t.Errorf("Ausleihen lesen = %v, erwartet ErrNichtGefunden", err)
	}
	if _, err := VerlaengereEigeneAusleihe(t.Context(), f.pool, f.mia, ausleihe, frist, verlaengernJetzt); !errors.Is(err, ErrNichtGefunden) {
		t.Errorf("Verlängern = %v, erwartet ErrNichtGefunden", err)
	}
	if got := testdaten.LadeFrist(t, f.pool, ausleihe); !got.Equal(frist) {
		t.Errorf("Frist %v, erwartet unverändert %v", got, frist)
	}
}

// Bucht die Theke das Buch zurück, während das Kind verlängert, findet der Auftrag keine laufende Ausleihe
// mehr, und die Frist bleibt. Die Rückgabe liegt vor dem letzten Vorgang des Kindes, wie eine
// nachgebuchte: Sonst hielte schon ihr Stempel an der Leserzeile den Auftrag auf.
func TestVerlaengereEigeneAusleihe_RueckgabeImSelbenAugenblick(t *testing.T) {
	f := legeVerlaengernFallAn(t, "2", "21")
	frist := testdaten.FristEnde(2031, time.February, 12)
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, "Buch", frist)
	f.aendere(t, `UPDATE leser SET letzter_vorgang_am = now() + interval '1 hour' WHERE id = $1`, f.mia)
	theke, err := f.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(context.Background(), theke)
	if _, err := theke.Exec(t.Context(), `UPDATE ausleihen SET rueckgabe_am = now() WHERE id = $1`, ausleihe); err != nil {
		t.Fatalf("zurückbuchen: %v", err)
	}
	ergebnis := make(chan error, 1)
	go func() {
		_, err := VerlaengereEigeneAusleihe(context.Background(), f.pool, f.mia, ausleihe, frist, verlaengernJetzt)
		ergebnis <- err
	}()
	warteAufWartende(t, f.pool, theke, 1)
	if err := theke.Commit(t.Context()); err != nil {
		t.Fatalf("Rückgabe abschließen: %v", err)
	}
	if err := <-ergebnis; !errors.Is(err, ErrNichtGefunden) {
		t.Errorf("Verlängern = %v, erwartet ErrNichtGefunden", err)
	}
	if got := testdaten.LadeFrist(t, f.pool, ausleihe); !got.Equal(frist) || f.zaehleVerlaengerungen(t, ausleihe) != 0 {
		t.Errorf("Frist %v, erwartet unverändert %v und keine gezählte Verlängerung", got, frist)
	}
}

// Zwei Klicks zugleich, etwa an zwei Geräten: Einer verlängert, der andere erfährt die neue Frist. Die
// gesperrte Ausleihe hält beide auf, bis beide unterwegs sind.
func TestVerlaengereEigeneAusleihe_ZweiKlicksZugleich(t *testing.T) {
	f := legeVerlaengernFallAn(t, "5", "21")
	frist := testdaten.FristEnde(2031, time.February, 12)
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, "Buch", frist)
	halter, err := f.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(context.Background(), halter)
	if _, err := halter.Exec(t.Context(), `SELECT 1 FROM ausleihen WHERE id = $1 FOR UPDATE`, ausleihe); err != nil {
		t.Fatalf("Ausleihe sperren: %v", err)
	}
	fehler := make([]error, 2)
	var wg sync.WaitGroup
	for i := range fehler {
		wg.Go(func() {
			_, fehler[i] = VerlaengereEigeneAusleihe(context.Background(), f.pool, f.mia, ausleihe, frist, verlaengernJetzt)
		})
	}
	for wartend, bis := 0, time.Now().Add(10*time.Second); wartend < len(fehler); time.Sleep(5 * time.Millisecond) {
		if err := f.pool.QueryRow(t.Context(), `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&wartend); err != nil {
			t.Fatalf("Wartende zählen: %v", err)
		}
		if time.Now().After(bis) {
			t.Fatalf("nach 10 Sekunden warten %d Aufträge, erwartet beide", wartend)
		}
	}
	if err := halter.Commit(t.Context()); err != nil {
		t.Fatalf("Sperre lösen: %v", err)
	}
	wg.Wait()
	geschafft := 0
	for _, err := range fehler {
		var geaendert *FristGeaendertFehler
		switch {
		case err == nil:
			geschafft++
		case !errors.As(err, &geaendert):
			t.Errorf("zweiter Klick = %v, erwartet FristGeaendertFehler", err)
		case !geaendert.Frist.Equal(testdaten.FristEnde(2031, time.March, 5)):
			t.Errorf("der zweite Klick nennt %v, erwartet den 05.03.2031", geaendert.Frist)
		}
	}
	if n := f.zaehleVerlaengerungen(t, ausleihe); geschafft != 1 || n != 1 {
		t.Errorf("%d Aufträge verlängert, %d gezählt, erwartet je 1", geschafft, n)
	}
}
