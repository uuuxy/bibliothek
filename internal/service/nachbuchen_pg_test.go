package service

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Nachbuch-Tür am echten Postgres — die Server-Hälfte der Nachweisliste: Umbuchung,
// Doppelscan, gesperrter Ausweis (Rücknahme bleibt), Rückgabe vor älterer Bewegung (veraltet),
// gleicher Schlüssel nach abgebrochenem Online-Versand (nachgeholt), verloren gemeldetes Buch
// (Forderung endet, Hinweis in der Meldung), zwei parallele Aufrufe auf ein Exemplar,
// unbekanntes Buch, unbekannter Ausweis.

type nbWelt struct {
	pool                      *pgxpool.Pool
	dienst                    *NachbuchDienst
	staff, anna, ben, carla   string
	titelID, exemplarID, code string
}

func nbAufbau(t *testing.T) *nbWelt {
	t.Helper()
	pool := pgtest.Pool(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	w := &nbWelt{pool: pool}
	eins := func(was, sql string, args ...any) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("%s: %v", was, err)
		}
		return id
	}
	w.staff = eins("Mitarbeiter", `INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Nach', 'Bucher', $1, 'mitarbeiter', true) RETURNING id`, "nb-"+suffix+"@schule.invalid")
	w.anna = eins("Anna", `INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr) VALUES ($1, 'Anna', 'Erste', '07B', 2031) RETURNING id`, "S-A-"+suffix)
	w.ben = eins("Ben", `INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr) VALUES ($1, 'Ben', 'Zweiter', '07B', 2031) RETURNING id`, "S-B-"+suffix)
	w.carla = eins("Carla", `INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr, ist_gesperrt, block_reason)
		VALUES ($1, 'Carla', 'Gesperrt', '07B', 2031, true, 'Testsperre') RETURNING id`, "S-C-"+suffix)
	w.titelID = eins("Titel", `INSERT INTO buecher_titel (titel, autor, medientyp, ist_lernmittel) VALUES ('Nachbuch-Testband', 'Prüfer', 'Buch', false) RETURNING id`)
	w.code = "B-NB-" + suffix
	w.exemplarID = eins("Exemplar", `INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, einkaufspreis) VALUES ($1, $2, true, 12.00) RETURNING id`, w.titelID, w.code)

	studentRepo := repository.NewLeserAbfragen(pool)
	bookRepo := repository.NewKatalogAbfragen(pool)
	loanRepo := repository.NewAusleihAbfragen(pool)
	auditRepo := repository.NewProtokollAbfragen(pool)
	w.dienst = NewNachbuchDienst(pool, studentRepo, bookRepo, loanRepo, auditRepo)
	return w
}

func (w *nbWelt) eintrag(absicht string, schueler *string, gescannt time.Time) NachbuchEintrag {
	return NachbuchEintrag{Schluessel: uuid.NewString(), Absicht: absicht, Barcode: w.code, GescanntAm: gescannt, LeserID: schueler, BearbeiterID: w.staff}
}

func (w *nbWelt) offeneAusleihen(t *testing.T) (n int, schueler string) {
	t.Helper()
	err := w.pool.QueryRow(context.Background(), `
		SELECT count(*), coalesce(max(schueler_id::text), '') FROM ausleihen WHERE exemplar_id = $1 AND rueckgabe_am IS NULL`, w.exemplarID).Scan(&n, &schueler)
	if err != nil {
		t.Fatalf("offene Ausleihen: %v", err)
	}
	return
}

func (w *nbWelt) meldungen(t *testing.T, ergebnis string) int {
	t.Helper()
	var n int
	if err := w.pool.QueryRow(context.Background(), `SELECT count(*) FROM nachbuch_meldungen WHERE barcode = $1 AND ergebnis = $2`, w.code, ergebnis).Scan(&n); err != nil {
		t.Fatalf("Meldungen zählen: %v", err)
	}
	return n
}

func TestBucheNach_UmbuchungDoppelscanUndSperre(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	t0 := time.Now().Add(-30 * time.Minute)

	// Anna leiht offline (t0): ausgeliehen, erfasst_am = Scan.
	erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtAusleihe, &w.anna, t0))
	if err != nil || erg.Ergebnis != repository.NachbuchAusgeliehen {
		t.Fatalf("Anna: %v %+v", err, erg)
	}
	var ausgeliehen, erfasst time.Time
	if err := w.pool.QueryRow(ctx, `SELECT ausgeliehen_am, erfasst_am FROM ausleihen WHERE exemplar_id = $1 AND rueckgabe_am IS NULL`, w.exemplarID).Scan(&ausgeliehen, &erfasst); err != nil {
		t.Fatalf("Ausleihe lesen: %v", err)
	}
	if d := ausgeliehen.Sub(t0); d < -time.Second || d > time.Second {
		t.Errorf("ausgeliehen_am %v, erwartet Scan-Zeit %v", ausgeliehen, t0)
	}
	if !erfasst.Equal(ausgeliehen) {
		t.Errorf("erfasst_am %v ≠ ausgeliehen_am %v", erfasst, ausgeliehen)
	}

	// Doppelscan: Anna noch einmal — nichts umgekehrt.
	erg, err = w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtAusleihe, &w.anna, t0.Add(time.Minute)))
	if err != nil || erg.Ergebnis != repository.NachbuchBereitsAusgeliehen {
		t.Fatalf("Doppelscan: %v %+v", err, erg)
	}
	if n, s := w.offeneAusleihen(t); n != 1 || s != w.anna {
		t.Fatalf("nach Doppelscan: %d offene, bei %s", n, s)
	}

	// Umbuchung: Ben scannt dasselbe Buch später — bei Anna zurück, an Ben ausgeliehen, Meldung.
	erg, err = w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtAusleihe, &w.ben, t0.Add(5*time.Minute)))
	if err != nil || erg.Ergebnis != repository.NachbuchUmgebucht {
		t.Fatalf("Umbuchung: %v %+v", err, erg)
	}
	if n, s := w.offeneAusleihen(t); n != 1 || s != w.ben {
		t.Fatalf("nach Umbuchung: %d offene, bei %s (Ben=%s)", n, s, w.ben)
	}
	if erg.Gebucht == nil || erg.Gebucht.Vorbesitzer == nil || erg.Gebucht.Vorbesitzer.ID != w.anna {
		t.Errorf("Umbuchung nennt den Vorbesitzer nicht: %+v", erg.Gebucht)
	}
	if w.meldungen(t, repository.NachbuchUmgebucht) != 1 {
		t.Errorf("Umbuchung ohne Meldung")
	}

	// Gesperrter Ausweis: Carla scannt — bei Ben zurückgenommen, Carla abgewiesen, Meldung.
	erg, err = w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtAusleihe, &w.carla, t0.Add(10*time.Minute)))
	if err != nil || erg.Ergebnis != repository.NachbuchNichtGebucht {
		t.Fatalf("Sperre: %v %+v", err, erg)
	}
	if n, _ := w.offeneAusleihen(t); n != 0 {
		t.Fatalf("nach abgewiesener Ausleihe: %d offene — die Rücknahme bei Ben muss bleiben, die Ausleihe an Carla nicht entstehen", n)
	}
	if w.meldungen(t, repository.NachbuchNichtGebucht) != 1 {
		t.Errorf("abgewiesene Ausleihe ohne Meldung")
	}
}

// Eine nachgebuchte Rückgabe stellt das Buch dem nächsten Wartenden bereit wie die Rückgabe am
// Netz, und sie steht im Protokoll. Sonst läge das Buch im Regal, und die Vormerkung wartete weiter.
func TestBucheNach_RueckgabeStelltDieVormerkungBereit(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	jetzt := time.Now()
	if _, err := w.pool.Exec(ctx, `
		INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, ausgeliehen_am, erfasst_am, rueckgabe_frist)
		VALUES ($1, $2, $3, $4::timestamptz, $4::timestamptz, $4::timestamptz + interval '14 days')`,
		w.exemplarID, w.anna, w.staff, jetzt.Add(-time.Hour)); err != nil {
		t.Fatalf("Ausleihe: %v", err)
	}
	if _, err := w.pool.Exec(ctx, `INSERT INTO vormerkungen (titel_id, schueler_id) VALUES ($1, $2)`, w.titelID, w.ben); err != nil {
		t.Fatalf("Vormerkung: %v", err)
	}

	erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtRueckgabe, nil, jetzt.Add(-time.Minute)))
	if err != nil || erg.Ergebnis != repository.NachbuchZurueckgegeben {
		t.Fatalf("Rückgabe: %v %+v", err, erg)
	}

	var status, bereit string
	if err := w.pool.QueryRow(ctx, `
		SELECT status, coalesce(bereitgestellt_exemplar_id::text, '') FROM vormerkungen WHERE titel_id = $1 AND schueler_id = $2`,
		w.titelID, w.ben).Scan(&status, &bereit); err != nil {
		t.Fatalf("Vormerkung lesen: %v", err)
	}
	if status != "abholbereit" || bereit != w.exemplarID {
		t.Errorf("Vormerkung: Status %q, Exemplar %q; erwartet abholbereit mit %s", status, bereit, w.exemplarID)
	}
	var eintraege int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM audit_log
		WHERE tabelle = 'ausleihen' AND aktion = 'RETURN' AND datensatz_id = $1 AND details->>'schueler_id' = $2`,
		w.exemplarID, w.anna).Scan(&eintraege); err != nil {
		t.Fatalf("Protokoll: %v", err)
	}
	if eintraege != 1 {
		t.Errorf("Einträge zur Rückgabe im Protokoll = %d, erwartet 1", eintraege)
	}
}

// Eine nachgebuchte Ausleihe steht im Protokoll wie die am Netz: Die Auskunft an der Theke kennt
// sie nur aus diesem Eintrag.
func TestBucheNach_AusleiheStehtImProtokoll(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtAusleihe, &w.anna, time.Now().Add(-time.Minute)))
	if err != nil || erg.Ergebnis != repository.NachbuchAusgeliehen {
		t.Fatalf("Ausleihe: %v %+v", err, erg)
	}
	var eintraege int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM audit_log
		WHERE tabelle = 'ausleihen' AND aktion = 'CHECKOUT' AND datensatz_id = $1 AND details->>'schueler_id' = $2`,
		w.exemplarID, w.anna).Scan(&eintraege); err != nil {
		t.Fatalf("Protokoll: %v", err)
	}
	if eintraege != 1 {
		t.Errorf("Einträge zur Ausleihe im Protokoll = %d, erwartet 1", eintraege)
	}
}

func TestBucheNach_WaechterUndFremdrueckgabe(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	jetzt := time.Now()
	// Online: Anna lieh vor 20 Minuten, gab vor 5 Minuten zurück — die letzte Bewegung ist -5 min.
	var annaAusleihe string
	if err := w.pool.QueryRow(ctx, `
		INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, ausgeliehen_am, erfasst_am, rueckgabe_frist, rueckgabe_am)
		VALUES ($1, $2, $3, $4::timestamptz, $4::timestamptz, $4::timestamptz + interval '14 days', $5::timestamptz) RETURNING id`,
		w.exemplarID, w.anna, w.staff, jetzt.Add(-20*time.Minute), jetzt.Add(-5*time.Minute)).Scan(&annaAusleihe); err != nil {
		t.Fatalf("Online-Ausleihe: %v", err)
	}
	if _, err := w.pool.Exec(ctx, `UPDATE buecher_exemplare SET letzte_bewegung_am = $2 WHERE id = $1`, w.exemplarID, jetzt.Add(-5*time.Minute)); err != nil {
		t.Fatalf("Stempel: %v", err)
	}

	// Ein Scan von -10 min ist älter als die letzte Bewegung: veraltet, Meldung, nichts gebucht.
	erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtRueckgabe, nil, jetzt.Add(-10*time.Minute)))
	if err != nil || erg.Ergebnis != repository.NachbuchVeraltet {
		t.Fatalf("veraltet: %v %+v", err, erg)
	}
	if w.meldungen(t, repository.NachbuchVeraltet) != 1 {
		t.Errorf("veralteter Scan ohne Meldung")
	}

	// Die Ausnahme hängt an einer FREMDrückgabe: Annas Rückgabe war eine gewöhnliche — ein
	// Eintrag, der auf sie verweist, bleibt veraltet.
	e := w.eintrag(NachbuchAbsichtAusleihe, &w.ben, jetzt.Add(-10*time.Minute))
	e.NachFremdrueckgabeVon = &annaAusleihe
	erg, err = w.dienst.BucheNach(ctx, e)
	if err != nil || erg.Ergebnis != repository.NachbuchVeraltet {
		t.Fatalf("Verweis auf eine gewöhnliche Rückgabe: %v %+v", err, erg)
	}

	// War sie eine Fremdrückgabe (Bens Sitzung scannte online Annas Buch, die Antwort ging
	// verloren), holt das Nachbuchen Bens Ausleihe nach — ab der Rückgabe, nicht ab dem Scan.
	if _, err := w.pool.Exec(ctx, `UPDATE ausleihen SET ist_fremdrueckgabe = true WHERE id = $1`, annaAusleihe); err != nil {
		t.Fatalf("Fremdrückgabe: %v", err)
	}
	e = w.eintrag(NachbuchAbsichtAusleihe, &w.ben, jetzt.Add(-10*time.Minute))
	e.NachFremdrueckgabeVon = &annaAusleihe
	erg, err = w.dienst.BucheNach(ctx, e)
	if err != nil || erg.Ergebnis != repository.NachbuchAusgeliehen {
		t.Fatalf("nach Fremdrückgabe: %v %+v", err, erg)
	}
	if n, s := w.offeneAusleihen(t); n != 1 || s != w.ben {
		t.Fatalf("nachgeholt: %d offene, bei %s", n, s)
	}
	var ausgeliehen time.Time
	if err := w.pool.QueryRow(ctx, `SELECT ausgeliehen_am FROM ausleihen WHERE exemplar_id = $1 AND rueckgabe_am IS NULL`, w.exemplarID).Scan(&ausgeliehen); err != nil {
		t.Fatalf("Ausleihe lesen: %v", err)
	}
	if d := ausgeliehen.Sub(jetzt.Add(-5 * time.Minute)); d < -time.Millisecond || d > time.Millisecond {
		t.Errorf("ausgeliehen_am %v, erwartet die Rückgabe um %v", ausgeliehen, jetzt.Add(-5*time.Minute))
	}

	// Die Ausnahme gilt nur, solange sich das Exemplar seit der Fremdrückgabe nicht bewegt hat.
	e = w.eintrag(NachbuchAbsichtAusleihe, &w.anna, jetzt.Add(-10*time.Minute))
	e.NachFremdrueckgabeVon = &annaAusleihe
	erg, err = w.dienst.BucheNach(ctx, e)
	if err != nil || erg.Ergebnis == repository.NachbuchAusgeliehen || erg.Ergebnis == repository.NachbuchUmgebucht {
		t.Fatalf("nach einer Bewegung seit der Fremdrückgabe: %v %+v", err, erg)
	}
	if n, s := w.offeneAusleihen(t); n != 1 || s != w.ben {
		t.Fatalf("Bens Ausleihe muss bleiben: %d offene, bei %s", n, s)
	}

	// Ben gibt das Buch zurück: Es liegt frei im Regal, aber es hat sich seit der Fremdrückgabe
	// bewegt. Ein Eintrag, der auf dieselbe Fremdrückgabe verweist, ist veraltet.
	loans := repository.NewAusleihAbfragen(w.pool)
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	aktiv, err := loans.SperreOffene(ctx, tx, w.exemplarID)
	if err != nil || aktiv == nil {
		t.Fatalf("Bens Ausleihe: %v %v", aktiv, err)
	}
	if err := loans.BucheRueckgabe(ctx, tx, aktiv.ID, w.staff, false); err != nil {
		t.Fatalf("Rückgabe von Ben: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	e = w.eintrag(NachbuchAbsichtAusleihe, &w.anna, jetzt.Add(-10*time.Minute))
	e.NachFremdrueckgabeVon = &annaAusleihe
	erg, err = w.dienst.BucheNach(ctx, e)
	if err != nil || erg.Ergebnis != repository.NachbuchVeraltet {
		t.Fatalf("frei im Regal, aber seit der Fremdrückgabe bewegt: %v %+v — erwartet veraltet", err, erg)
	}
	if n, _ := w.offeneAusleihen(t); n != 0 {
		t.Fatalf("das Buch liegt im Regal, das Nachbuchen hat es verliehen: %d offene", n)
	}
}

// Ein verloren gemeldetes Buch kommt zurück: Der Scan liegt nach der Verlustmeldung — das
// Kind bringt das Buch, nachdem die Mahnung es abgeschrieben hat. Die Verlustmeldung ist eine
// Bewegung, auch über den Status-Editor (den Stempel setzt die Datenbank, Migration 132);
// ein Scan davor wäre veraltet (TestBucheNach_RueckgabeVorDerVerlustmeldungIstVeraltet).
func TestBucheNach_VerlorenGemeldetesBuchKommtZurueck(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	schadensfallID := verlorenGemeldet(t, w)
	time.Sleep(50 * time.Millisecond)
	erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtRueckgabe, nil, time.Now()))
	if err != nil || erg.Ergebnis != repository.NachbuchNurReaktiviert {
		t.Fatalf("Rückkehr: %v %+v", err, erg)
	}
	var storniert, ausleihbar bool
	if err := w.pool.QueryRow(ctx, `SELECT f.storniert_am IS NOT NULL, e.ist_ausleihbar FROM schadensfaelle f JOIN buecher_exemplare e ON e.id = f.exemplar_id WHERE f.id = $1`, schadensfallID).Scan(&storniert, &ausleihbar); err != nil {
		t.Fatalf("Lage: %v", err)
	}
	if !storniert || !ausleihbar {
		t.Errorf("Forderung storniert=%v, ausleihbar=%v — erwartet beides true", storniert, ausleihbar)
	}
	if w.meldungen(t, repository.NachbuchNurReaktiviert) != 1 {
		t.Errorf("Rückkehr ohne Meldung")
	}
}

// verlorenGemeldet bucht den Verlust so, wie der Status-Editor es tut (ohne eigenen Stempel;
// den setzt die Datenbank, Migration 132), und legt die Forderung dazu.
func verlorenGemeldet(t *testing.T, w *nbWelt) string {
	t.Helper()
	ctx := context.Background()
	if _, err := w.pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausleihbar = false, ist_ausgesondert = true, aussonderung_grund = 'VERLUST' WHERE id = $1`, w.exemplarID); err != nil {
		t.Fatalf("aussondern: %v", err)
	}
	var schadensfallID string
	if err := w.pool.QueryRow(ctx, `INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag, art)
		VALUES ($1, $2, 'Nicht zurückgegeben', 12.00, 'nicht_zurueckgegeben') RETURNING id`, w.exemplarID, w.anna).Scan(&schadensfallID); err != nil {
		t.Fatalf("Forderung: %v", err)
	}
	return schadensfallID
}

// Die Gegenprobe: Ein Rückgabe-Scan, der vor der Verlustmeldung liegt, beschreibt eine
// Wirklichkeit, die es nicht mehr gibt — „eine Rückgabe hinter einer neueren Buchung weist er
// ab" (FACHKONZEPT 18.4). Das gilt gleich, ob der Verlust über den Status-Editor (ohne eigenen
// Stempel) oder über „Schaden melden" gebucht wurde: zwei Türen, eine Antwort. Das Buch bleibt
// abgeschrieben, die Forderung bleibt offen; die Meldung nennt den Grund.
func TestBucheNach_RueckgabeVorDerVerlustmeldungIstVeraltet(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	schadensfallID := verlorenGemeldet(t, w)
	erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtRueckgabe, nil, time.Now().Add(-time.Minute)))
	if err != nil || erg.Ergebnis != repository.NachbuchVeraltet {
		t.Fatalf("Rückgabe vor der Verlustmeldung: %v %+v — erwartet veraltet", err, erg)
	}
	var storniert, ausgesondert bool
	if err := w.pool.QueryRow(ctx, `SELECT f.storniert_am IS NOT NULL, e.ist_ausgesondert FROM schadensfaelle f JOIN buecher_exemplare e ON e.id = f.exemplar_id WHERE f.id = $1`, schadensfallID).Scan(&storniert, &ausgesondert); err != nil {
		t.Fatalf("Lage: %v", err)
	}
	if storniert || !ausgesondert {
		t.Errorf("Forderung storniert=%v, ausgesondert=%v — ein veralteter Scan darf nichts buchen", storniert, ausgesondert)
	}
	if w.meldungen(t, repository.NachbuchVeraltet) != 1 {
		t.Errorf("veralteter Scan ohne Meldung")
	}
}

func TestBucheNach_ZweiParalleleAufrufeEinExemplar(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	gescannt := time.Now().Add(-time.Minute)
	var wg sync.WaitGroup
	ergebnisse := make([]string, 2)
	fehler := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtAusleihe, &w.anna, gescannt))
			fehler[i] = err
			if erg != nil {
				ergebnisse[i] = erg.Ergebnis
			}
		}(i)
	}
	wg.Wait()
	for i := range fehler {
		if fehler[i] != nil {
			t.Fatalf("Aufruf %d: %v", i, fehler[i])
		}
	}
	if n, _ := w.offeneAusleihen(t); n != 1 {
		t.Fatalf("zwei parallele Aufrufe: %d offene Ausleihen, erwartet genau 1 (%v)", n, ergebnisse)
	}
	einmalJe := (ergebnisse[0] == repository.NachbuchAusgeliehen && ergebnisse[1] == repository.NachbuchBereitsAusgeliehen) ||
		(ergebnisse[1] == repository.NachbuchAusgeliehen && ergebnisse[0] == repository.NachbuchBereitsAusgeliehen)
	if !einmalJe {
		t.Errorf("Ergebnisse %v — erwartet einmal ausgeliehen, einmal bereits_ausgeliehen", ergebnisse)
	}
}

func TestBucheNach_UnbekanntesBuchUndUnbekannterAusweis(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	// Gedruckt steht auf dem ersten Etikett 76887; das zweite ist eine ISBN vom Verlag und bleibt ganz.
	for barcode, genannt := range map[string]string{"7688700012351": "76887", "9783100012357": "9783100012357"} {
		e := w.eintrag(NachbuchAbsichtAusleihe, &w.anna, time.Now())
		e.Barcode = barcode
		erg, err := w.dienst.BucheNach(ctx, e)
		if err != nil || erg.Ergebnis != repository.NachbuchNichtGebucht || erg.Grund != "Buch unbekannt: "+genannt {
			t.Fatalf("unbekanntes Buch %s: %v %+v", barcode, err, erg)
		}
	}
	ausweis := "S-UNBEKANNT-" + uuid.NewString()[:8]
	e := w.eintrag(NachbuchAbsichtAusleihe, nil, time.Now())
	e.AusweisBarcode = &ausweis
	erg, err := w.dienst.BucheNach(ctx, e)
	if err != nil || erg.Ergebnis != repository.NachbuchNichtGebucht {
		t.Fatalf("unbekannter Ausweis: %v %+v", err, erg)
	}
	var text string
	if err := w.pool.QueryRow(ctx, `SELECT coalesce(ausweis_text, '') FROM nachbuch_meldungen WHERE barcode = $1 AND ergebnis = 'nicht_gebucht'`, w.code).Scan(&text); err != nil {
		t.Fatalf("Meldung lesen: %v", err)
	}
	if text != ausweis {
		t.Errorf("Meldung trägt den Ausweis-Text %q, erwartet %q", text, ausweis)
	}
}

// Nachgebucht gilt dieselbe Frist wie am Netz: Eine Schülerin bekommt die Leihfrist ab dem Scan,
// nicht das Jahr des Kollegiums.
func TestBucheNach_SchuelerinBekommtDieLeihfristAbDemScan(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	gescannt := time.Now().Add(-time.Hour)

	erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtAusleihe, &w.anna, gescannt))
	if err != nil || erg.Ergebnis != repository.NachbuchAusgeliehen {
		t.Fatalf("Ausleihe: %v %+v", err, erg)
	}
	var frist time.Time
	if err := w.pool.QueryRow(ctx, `SELECT rueckgabe_frist FROM ausleihen WHERE exemplar_id = $1 AND rueckgabe_am IS NULL`,
		w.exemplarID).Scan(&frist); err != nil {
		t.Fatalf("Frist lesen: %v", err)
	}
	if !frist.After(gescannt) || !frist.Before(gescannt.AddDate(0, 6, 0)) {
		t.Errorf("Frist %v nach dem Scan %v: erwartet die Leihfrist eines Freihand-Buchs, nicht das Jahr des Kollegiums",
			frist, gescannt)
	}
}
