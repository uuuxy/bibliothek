package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"
)

// Ein Buch, das niemand ausgeliehen hat, scannt die Theke, um es zurückzulegen: Ein Schüler hat den
// Titel vorgemerkt, jemand hat ein Exemplar aus dem Regal geholt. Welches, ist gleich; der Scan teilt es
// dem Ersten in der Schlange zu, mit und ohne geöffnetes Konto.

// scanne scannt das Exemplar ohne geöffneten Leser.
func (v *vormerkTheke) scanne(t *testing.T, nummer string) (*AusleihErgebnis, error) {
	t.Helper()
	exemplar, err := v.buecher.FindeExemplar(t.Context(), nummer)
	if err != nil || exemplar == nil {
		t.Fatalf("Exemplar %s laden: %v", nummer, err)
	}
	return v.dienst.NimmZurueck(t.Context(), exemplar, v.mitarbeiter)
}

// merkeVor lässt die Leser den Titel in dieser Reihenfolge vormerken.
func (v *vormerkTheke) merkeVor(t *testing.T, titelID string, leser ...string) {
	t.Helper()
	for _, id := range leser {
		if _, err := repository.NewVormerkungsAbfragen(v.pool).LegeAn(t.Context(), titelID, "", id); err != nil {
			t.Fatalf("vormerken: %v", err)
		}
	}
}

// imFach liefert die Nummer des Exemplars, das für den Leser im Abholfach liegt, leer ohne.
func (v *vormerkTheke) imFach(t *testing.T, titelID, leserID string) string {
	t.Helper()
	var nummer string
	if err := v.pool.QueryRow(t.Context(), `SELECT coalesce(max(e.barcode_id), '')
		FROM vormerkungen v JOIN buecher_exemplare e ON e.id = v.bereitgestellt_exemplar_id
		WHERE v.titel_id = $1 AND v.schueler_id = $2 AND v.status = 'abholbereit' AND v.bereitgestellt_bis > now()`,
		titelID, leserID).Scan(&nummer); err != nil {
		t.Fatalf("Abholfach lesen: %v", err)
	}
	return nummer
}

// offeneAusleihen zählt die offenen Ausleihen der Exemplare des Titels.
func (v *vormerkTheke) offeneAusleihen(t *testing.T, titelID string) (n int) {
	t.Helper()
	if err := v.pool.QueryRow(t.Context(), `SELECT count(*) FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
		WHERE e.titel_id = $1 AND a.rueckgabe_am IS NULL`, titelID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// nenntAbholfach prüft die Antwort auf einen Scan, der das Buch zurücklegt oder zurückgelegt findet.
func nenntAbholfach(t *testing.T, was string, erg *AusleihErgebnis, err error, nummer, fuer string, lagSchon bool) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", was, err)
	}
	if erg.Art != "abholfach" || erg.Exemplar == nil || erg.Exemplar.BarcodeID != nummer || erg.AusleiheID != nil ||
		!erg.HatVormerkung || erg.VorgemerktFuer != fuer || !strings.HasPrefix(erg.VormerkungTitel, "Vormerktheke ") ||
		erg.LagSchonImAbholfach != lagSchon {
		t.Errorf("%s: %+v, erwartet das Exemplar %s im Abholfach für %q (lag schon: %v)", was, erg, nummer, fuer, lagSchon)
	}
}

// Ohne geöffnetes Konto: Der erste Scan legt das Buch für den Ersten zurück, ein zweiter desselben Buchs
// nennt ihn noch einmal und ändert nichts, das nächste Exemplar bekommt der Zweite. Wartet niemand mehr,
// ist der Scan ein Fehler wie bei jedem freien Buch.
func TestFreiesBuch_GehtAnDenErstenWartenden(t *testing.T) {
	v := newVormerkTheke(t)
	titelID, nummern := v.titel(t, "Zuruecklegen", "A", "B", "C")
	erster, zweiter := v.leser(t, "Erste", "schueler"), v.leser(t, "Zweite", "schueler")
	v.merkeVor(t, titelID, erster, zweiter)

	erg, err := v.scanne(t, nummern["C"])
	nenntAbholfach(t, "erster Scan", erg, err, nummern["C"], "Vormerktheke Erste, 06C", false)
	erg, err = v.scanne(t, nummern["C"])
	nenntAbholfach(t, "dasselbe Buch noch einmal", erg, err, nummern["C"], "Vormerktheke Erste, 06C", true)
	if got := v.imFach(t, titelID, zweiter); got != "" {
		t.Errorf("der zweite Scan desselben Buchs legt es auch für den Zweiten zurück (%s)", got)
	}
	erg, err = v.scanne(t, nummern["A"])
	nenntAbholfach(t, "nächstes Buch", erg, err, nummern["A"], "Vormerktheke Zweite, 06C", false)

	if a, b := v.imFach(t, titelID, erster), v.imFach(t, titelID, zweiter); a != nummern["C"] || b != nummern["A"] {
		t.Errorf("im Abholfach %q und %q, erwartet %s und %s", a, b, nummern["C"], nummern["A"])
	}
	if _, err := v.scanne(t, nummern["B"]); !errors.Is(err, ErrUngueltigerZustand) || !strings.Contains(MeldungAus(err), "nicht ausgeliehen") {
		t.Errorf("Scan ohne Wartenden: %v, erwartet „nicht ausgeliehen“", err)
	}
	// Ausgeliehen wird über den Ausweis: Wer Rückläufer sortiert, sammelte sonst Bücher auf seinem Namen.
	if n := v.offeneAusleihen(t, titelID); n != 0 {
		t.Errorf("%d Ausleihen nach Scans ohne Ausweis, erwartet keine", n)
	}
}

// Ein Buch, das niemand abgeholt hat, nimmt der Scan aus dem Abholfach zurück wie jedes Buch, das ins Regal
// geht: Die Theke sagt „zurückgegeben“, und es steht nicht mehr auf der Liste „Zurück ins Regal“. Der
// zweite Scan findet ein freies Buch.
func TestFreiesBuch_NichtAbgeholtKommtZurueck(t *testing.T) {
	v := newVormerkTheke(t)
	titelID, nummern := v.titel(t, "Liegengeblieben", "A")
	v.merkeVor(t, titelID, v.leser(t, "Erste", "schueler"))
	if _, err := v.scanne(t, nummern["A"]); err != nil {
		t.Fatalf("zurücklegen: %v", err)
	}
	if _, err := v.pool.Exec(t.Context(), `UPDATE vormerkungen SET bereitgestellt_bis = now() - interval '1 minute' WHERE titel_id = $1`, titelID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repository.NewVormerkungsAbfragen(v.pool).LasseAbgelaufeneVerfallen(t.Context()); err != nil {
		t.Fatal(err)
	}
	liegtNoch := func() (liegt bool) {
		t.Helper()
		if err := v.pool.QueryRow(t.Context(), `SELECT coalesce(abholfach_freigegeben_am = letzte_bewegung_am, false)
			FROM buecher_exemplare WHERE titel_id = $1`, titelID).Scan(&liegt); err != nil {
			t.Fatal(err)
		}
		return liegt
	}
	if !liegtNoch() {
		t.Fatal("nach dem Ablauf gilt das Buch nicht als nicht abgeholt")
	}

	erg, err := v.scanne(t, nummern["A"])
	if err != nil || erg.Art != "rueckgabe" || erg.Exemplar == nil || erg.Exemplar.BarcodeID != nummern["A"] ||
		erg.Leser != nil || erg.AusleiheID != nil || erg.HatVormerkung {
		t.Fatalf("Scan = %+v, %v; erwartet eine Rückgabe ohne Leser und ohne Wartenden", erg, err)
	}
	if liegtNoch() {
		t.Error("nach dem Scan steht das Buch noch auf der Liste „Zurück ins Regal“")
	}
	if _, err := v.scanne(t, nummern["A"]); !errors.Is(err, ErrUngueltigerZustand) || !strings.Contains(MeldungAus(err), "nicht ausgeliehen") {
		t.Errorf("zweiter Scan: %v, erwartet „nicht ausgeliehen“", err)
	}
}

// Zwei Plätze scannen dasselbe Buch im selben Augenblick: Der Erste legt es zurück, der andere findet es
// zurückgelegt. Teilten es beide zu, läge ein Buch für zwei Kinder bereit.
func TestFreiesBuch_ZweiPlaetzeZugleich(t *testing.T) {
	v := newVormerkTheke(t)
	titelID, nummern := v.titel(t, "Zugleich", "A")
	erste, zweite := v.leser(t, "Erste", "schueler"), v.leser(t, "Zweite", "schueler")
	v.merkeVor(t, titelID, erste, zweite)
	exemplar, err := v.buecher.FindeExemplar(t.Context(), nummern["A"])
	if err != nil {
		t.Fatal(err)
	}

	halter, err := v.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(context.Background(), halter)
	if _, err := repository.SperreExemplarzeile(t.Context(), halter, exemplar.ID); err != nil {
		t.Fatal(err)
	}
	ergebnisse, fehler := make([]*AusleihErgebnis, 2), make([]error, 2)
	var plaetze sync.WaitGroup
	for i := range 2 {
		plaetze.Go(func() {
			buch := *exemplar
			ergebnisse[i], fehler[i] = v.dienst.NimmZurueck(t.Context(), &buch, v.mitarbeiter)
		})
	}
	warteAufWartende(t, v.pool, halter, 2)
	if err := halter.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	plaetze.Wait()

	lagSchon := 0
	for i := range 2 {
		if fehler[i] != nil {
			t.Fatalf("Platz %d: %v", i+1, fehler[i])
		}
		if ergebnisse[i].LagSchonImAbholfach {
			lagSchon++
		}
		if ergebnisse[i].VorgemerktFuer != "Vormerktheke Erste, 06C" {
			t.Errorf("Platz %d nennt %q, erwartet die Erste", i+1, ergebnisse[i].VorgemerktFuer)
		}
	}
	if lagSchon != 1 {
		t.Errorf("%d der beiden Scans finden das Buch zurückgelegt, erwartet einer", lagSchon)
	}
	if a, b := v.imFach(t, titelID, erste), v.imFach(t, titelID, zweite); a != nummern["A"] || b != "" {
		t.Errorf("im Abholfach %q für die Erste und %q für die Zweite, erwartet %s und nichts", a, b, nummern["A"])
	}
}

// Ein gesperrtes Buch geht in kein Abholfach, und für einen gesperrten Schüler wird nichts zurückgelegt.
func TestFreiesBuch_NurFuerWerAbholenDarf(t *testing.T) {
	v := newVormerkTheke(t)
	titelID, nummern := v.titel(t, "Gesperrt", "A")
	gesperrt := v.leser(t, "Gesperrte", "schueler")
	v.merkeVor(t, titelID, gesperrt)
	if _, err := v.pool.Exec(t.Context(), `UPDATE leser SET ist_gesperrt = true, block_reason = 'Test' WHERE id = $1`, gesperrt); err != nil {
		t.Fatal(err)
	}
	if _, err := v.scanne(t, nummern["A"]); !errors.Is(err, ErrUngueltigerZustand) {
		t.Errorf("Scan für eine gesperrte Schülerin: %v, erwartet ErrUngueltigerZustand", err)
	}
	if got := v.imFach(t, titelID, gesperrt); got != "" {
		t.Errorf("im Abholfach liegt %s für eine gesperrte Schülerin", got)
	}
}

// Das Buch verlässt das Regal: Eine laufende Inventur, die es dort noch erwartet, meldet es sonst als
// Verlust (docs/invarianten.md, Abschnitt 1).
func TestFreiesBuch_ZuruecklegenIstEineBewegung(t *testing.T) {
	v := newVormerkTheke(t)
	titelID, nummern := v.titel(t, "Bewegung", "A")
	v.merkeVor(t, titelID, v.leser(t, "Bewegt", "schueler"))
	alt := time.Now().Add(-48 * time.Hour)
	if _, err := v.pool.Exec(t.Context(), `UPDATE buecher_exemplare SET letzte_bewegung_am = $2 WHERE barcode_id = $1`, nummern["A"], alt); err != nil {
		t.Fatal(err)
	}
	if _, err := v.scanne(t, nummern["A"]); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	var bewegt time.Time
	if err := v.pool.QueryRow(t.Context(), `SELECT letzte_bewegung_am FROM buecher_exemplare WHERE barcode_id = $1`, nummern["A"]).Scan(&bewegt); err != nil {
		t.Fatal(err)
	}
	if time.Since(bewegt) > time.Minute {
		t.Errorf("letzte Bewegung %v, erwartet eben", bewegt)
	}
}

// Mit geöffnetem Konto verleiht der Scan ein Buch aus dem Regal, solange für jeden vorher Vorgemerkten
// eins übrig bleibt. Das letzte legt er für ihn zurück, statt es dem Leser zu geben.
func TestAusleihe_DasLetzteBuchGehoertDemVorgemerkten(t *testing.T) {
	v := newVormerkTheke(t)
	titelID, nummern := v.titel(t, "Letztes", "A", "B")
	erste := v.leser(t, "Vorgemerkte", "schueler")
	v.merkeVor(t, titelID, erste)

	erg, err := v.leihe(t, nummern["A"], v.leser(t, "Kollegin", "lehrkraft"))
	if err != nil || erg.Art != "ausleihe" {
		t.Fatalf("eins von zweien: %+v, %v; erwartet die Ausleihe", erg, err)
	}
	anderer := v.leser(t, "Anderer", "schueler")
	erg, err = v.leihe(t, nummern["B"], anderer)
	nenntAbholfach(t, "das letzte", erg, err, nummern["B"], "Vormerktheke Vorgemerkte, 06C", false)
	if n := v.offeneAusleihen(t, titelID); n != 1 {
		t.Errorf("%d offene Ausleihen, erwartet die eine der Kollegin", n)
	}
	if got := v.imFach(t, titelID, erste); got != nummern["B"] {
		t.Errorf("im Abholfach %q, erwartet %s", got, nummern["B"])
	}
	// Danach ist es das Abholfach, das den anderen abweist, mit dem Namen der Vorgemerkten.
	if _, err := v.leihe(t, nummern["B"], anderer); !errors.Is(err, ErrKonflikt) {
		t.Errorf("noch ein Scan am selben Konto: %v, erwartet ErrKonflikt", err)
	}
}

// Wer selbst vorgemerkt hat und sein Buch gleich mitnimmt, bekommt es, wenn er an der Reihe ist, und
// seine Vormerkung ist erfüllt.
func TestAusleihe_VorgemerkterHoltSeinBuchSelbst(t *testing.T) {
	v := newVormerkTheke(t)
	titelID, nummern := v.titel(t, "Selbst", "A")
	erste, zweite := v.leser(t, "Erste", "schueler"), v.leser(t, "Zweite", "schueler")
	v.merkeVor(t, titelID, erste, zweite)

	erg, err := v.leihe(t, nummern["A"], zweite)
	nenntAbholfach(t, "die Zweite", erg, err, nummern["A"], "Vormerktheke Erste, 06C", false)
	erg, err = v.leihe(t, nummern["A"], erste)
	if err != nil || erg.Art != "ausleihe" {
		t.Fatalf("die Erste: %+v, %v; erwartet die Ausleihe", erg, err)
	}
	if n := v.vormerkungen(t, titelID); n != 1 {
		t.Errorf("%d Vormerkungen, erwartet nur noch die der Zweiten", n)
	}
}

// Liegt für den Leser schon eins im Abholfach, nimmt er mit einem anderen aus dem Regal niemandem etwas
// weg: Seines geht an den Wartenden.
func TestAusleihe_AusDemRegalStattAusDemAbholfach(t *testing.T) {
	v := newVormerkTheke(t)
	titelID, nummern := v.titel(t, "Tausch", "Fach", "Regal")
	erste, zweite := v.leser(t, "Erste", "schueler"), v.leser(t, "Zweite", "schueler")
	v.legeBereit(t, titelID, erste, nummern["Fach"])
	v.merkeVor(t, titelID, zweite)

	erg, err := v.leihe(t, nummern["Regal"], erste)
	if err != nil || erg.Art != "ausleihe" {
		t.Fatalf("Ausleihe: %+v, %v", erg, err)
	}
	if erg.RegalfreigabeBarcode != nummern["Fach"] || erg.AbholfachJetztFuer != "Vormerktheke Zweite, 06C" {
		t.Errorf("Hinweis %q für %q, erwartet %s für „Vormerktheke Zweite, 06C“", erg.RegalfreigabeBarcode, erg.AbholfachJetztFuer, nummern["Fach"])
	}
	if got := v.imFach(t, titelID, zweite); got != nummern["Fach"] {
		t.Errorf("im Abholfach der Zweiten %q, erwartet %s", got, nummern["Fach"])
	}
}

// Verleiht ein anderer Platz das Buch, während der Scan auf dessen Sperre wartet, legt er nichts zurück:
// Es ist nicht mehr da. Mit geöffnetem Konto ist es die Absage wie bei jedem Buch, das eben ein anderer
// bekommen hat.
func TestFreiesBuch_InzwischenVerliehen(t *testing.T) {
	v := newVormerkTheke(t)
	ctx := context.Background()
	for name, fall := range map[string]struct {
		scan     func(exemplar *repository.Exemplar, leserID string) (*AusleihErgebnis, error)
		erwartet error
	}{
		"OhneKonto": {func(exemplar *repository.Exemplar, _ string) (*AusleihErgebnis, error) {
			return v.dienst.NimmZurueck(ctx, exemplar, v.mitarbeiter)
		}, ErrUngueltigerZustand},
		"MitKonto": {func(exemplar *repository.Exemplar, leserID string) (*AusleihErgebnis, error) {
			return v.dienst.BucheAmLeser(ctx, exemplar, &leserID, v.mitarbeiter, false)
		}, ErrKonflikt},
	} {
		t.Run(name, func(t *testing.T) {
			titelID, nummern := v.titel(t, "Zugleich"+name, "A")
			erste, leserID := v.leser(t, "Wartende"+name, "schueler"), v.leser(t, "Langsame"+name, "schueler")
			v.merkeVor(t, titelID, erste)
			exemplar, err := v.buecher.FindeExemplar(ctx, nummern["A"])
			if err != nil {
				t.Fatal(err)
			}

			andererPlatz, err := v.pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Verwerfe(ctx, andererPlatz)
			if _, err := repository.SperreExemplarzeile(ctx, andererPlatz, exemplar.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := andererPlatz.Exec(ctx, `INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, rueckgabe_frist)
				VALUES ($1, $2, $3, now() + interval '14 days')`, exemplar.ID, v.leser(t, "Schnellere"+name, "schueler"), v.mitarbeiter); err != nil {
				t.Fatal(err)
			}
			fertig := make(chan error, 1)
			go func() {
				_, err := fall.scan(exemplar, leserID)
				fertig <- err
			}()
			warteAufWartende(t, v.pool, andererPlatz, 1)
			if err := andererPlatz.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			if err := <-fertig; !errors.Is(err, fall.erwartet) {
				t.Errorf("Scan = %v, erwartet %v", err, fall.erwartet)
			}
			if got := v.imFach(t, titelID, erste); got != "" {
				t.Errorf("im Abholfach liegt %s, das ein anderer hat", got)
			}
		})
	}
}
