package theke

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/testdaten"

	"github.com/google/uuid"
)

// Was nach dem Nachbuchen mit dem Abholfach zu tun ist, muss jemand erfahren: Am Netz sagt es die Theke im
// Augenblick des Scans, hier liegt das Buch längst auf dem Wagen. Die Antwort nennt, für wen es ist; die
// Meldung bleibt stehen, bis jemand sie quittiert, und nennt deshalb niemanden.

// abholfachWelt ist die Welt des Nachbuchens mit einem zweiten Exemplar des Titels.
type abholfachWelt struct {
	*nachbuchWelt
	start              time.Time
	zweites, zweiterID string
}

func baueAbholfachWelt(t *testing.T) abholfachWelt {
	t.Helper()
	w := abholfachWelt{nachbuchWelt: baueNachbuchWelt(t), start: time.Now().Add(-10 * time.Minute)}
	var titelID string
	if err := w.pool.QueryRow(t.Context(), `SELECT titel_id FROM buecher_exemplare WHERE id = $1`, w.exemplarID).Scan(&titelID); err != nil {
		t.Fatal(err)
	}
	w.zweites = w.code + "-2"
	w.zweiterID = testdaten.LegeExemplarAn(t, w.pool, titelID, w.zweites, true, "")
	return w
}

// merkeVor legt eine wartende Vormerkung auf den Titel an, mit exemplar eine, die schon im Abholfach liegt.
func (w abholfachWelt) merkeVor(t *testing.T, leser, exemplar string) {
	t.Helper()
	if _, err := w.pool.Exec(t.Context(), `INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
		SELECT titel_id, $2, CASE WHEN $3 = '' THEN 'wartend' ELSE 'abholbereit' END, NULLIF($3, '')::uuid,
		       CASE WHEN $3 = '' THEN NULL ELSE now() + interval '3 days' END
		FROM buecher_exemplare WHERE id = $1`, w.exemplarID, leser, exemplar); err != nil {
		t.Fatal(err)
	}
}

// grund liest den Grund der Meldung zu einem Eintrag, leer ohne Meldung.
func (w abholfachWelt) grund(t *testing.T, schluessel string) (ergebnis, grund string) {
	t.Helper()
	if err := w.pool.QueryRow(t.Context(), `SELECT coalesce(max(ergebnis), ''), coalesce(max(grund), '')
		FROM nachbuch_meldungen WHERE idempotency_key = $1`, schluessel).Scan(&ergebnis, &grund); err != nil {
		t.Fatal(err)
	}
	return ergebnis, grund
}

const aufgabeAbholfach = "Vorgemerkt: nicht ins Regal stellen, ins Abholfach legen."

func TestNachbuchen_RueckgabeSagtWennEsInsAbholfachGehoert(t *testing.T) {
	w := baueAbholfachWelt(t)
	w.merkeVor(t, w.ben, "")
	w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.anna, w.start))

	k := uuid.NewString()
	erg := w.nachbuchen(t, w.eintrag(k, "rueckgabe", nil, w.start.Add(time.Minute)))[0]
	if erg.Ergebnis != "zurueckgegeben" || !erg.Daten.HatVormerkung || erg.Daten.VorgemerktFuer != "Ben Zweiter, 07B" {
		t.Errorf("Antwort %q mit Vormerkung %t für %q, erwartet zurueckgegeben für Ben Zweiter, 07B", erg.Ergebnis, erg.Daten.HatVormerkung, erg.Daten.VorgemerktFuer)
	}
	if ergebnis, grund := w.grund(t, k); ergebnis != "zurueckgegeben" || grund != aufgabeAbholfach {
		t.Errorf("Meldung %q mit Grund %q, erwartet zurueckgegeben und %q", ergebnis, grund, aufgabeAbholfach)
	}
}

func TestNachbuchen_RueckgabeOhneVormerkungMeldetNichts(t *testing.T) {
	w := baueAbholfachWelt(t)
	w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.anna, w.start))
	k := uuid.NewString()
	if erg := w.nachbuchen(t, w.eintrag(k, "rueckgabe", nil, w.start.Add(time.Minute)))[0]; erg.AbholfachFuer != "" || erg.Daten.HatVormerkung || w.meldungen(t, k) != 0 {
		t.Errorf("Antwort %+v mit %d Meldungen, erwartet ohne Aufgabe und ohne Meldung", erg, w.meldungen(t, k))
	}
}

// Das Buch kam bei Anna zurück, war damit für Ben bereitgestellt, und Ben hat es mitgenommen: nichts zu tun.
func TestNachbuchen_UmbuchungAnDenVorgemerktenHatKeineAufgabe(t *testing.T) {
	w := baueAbholfachWelt(t)
	w.merkeVor(t, w.ben, "")
	w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.anna, w.start))
	k := uuid.NewString()
	erg := w.nachbuchen(t, w.eintrag(k, "ausleihe", &w.ben, w.start.Add(time.Minute)))[0]
	if erg.Ergebnis != "umgebucht" || erg.Daten.HatVormerkung || erg.Daten.VorgemerktFuer != "" || erg.AbholfachFuer != "" {
		t.Errorf("Antwort %q mit Vormerkung %t für %q, erwartet umgebucht ohne Vormerkung", erg.Ergebnis, erg.Daten.HatVormerkung, erg.Daten.VorgemerktFuer)
	}
	if _, grund := w.grund(t, k); grund != "lag bei jemand anderem, dort zurückgenommen und neu ausgeliehen" {
		t.Errorf("Meldung mit Grund %q, erwartet nur die Umbuchung", grund)
	}
	var vorher string
	if err := w.pool.QueryRow(t.Context(), `SELECT coalesce(vorbesitzer_schueler_id::text, '') FROM nachbuch_meldungen
		WHERE idempotency_key = $1`, k).Scan(&vorher); err != nil || vorher != w.anna {
		t.Errorf("Meldung nennt als Vorbesitzer %q (%v), erwartet Anna", vorher, err)
	}
}

// Die Ausleihe scheitert, die Rücknahme bleibt: Das Buch gehört ins Abholfach.
func TestNachbuchen_AbgewieseneAusleiheSagtWennEsInsAbholfachGehoert(t *testing.T) {
	w := baueAbholfachWelt(t)
	w.merkeVor(t, w.ben, "")
	w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.anna, w.start))
	k := uuid.NewString()
	erg := w.nachbuchen(t, w.eintrag(k, "ausleihe", &w.carla, w.start.Add(time.Minute)))[0]
	if erg.Ergebnis != "nicht_gebucht" || erg.AbholfachFuer != "Ben Zweiter, 07B" {
		t.Errorf("Antwort %q, Abholfach für %q, erwartet nicht_gebucht und Ben Zweiter, 07B", erg.Ergebnis, erg.AbholfachFuer)
	}
	if _, grund := w.grund(t, k); !strings.HasSuffix(grund, ". "+aufgabeAbholfach) || strings.Contains(grund, "Ben") {
		t.Errorf("Meldung mit Grund %q, erwartet am Ende %q und keinen Namen", grund, aufgabeAbholfach)
	}
}

// Ben nahm ein Exemplar aus dem Regal, während eins für ihn im Abholfach lag.
func TestNachbuchen_AusleiheSagtWasMitDemReserviertenGeschieht(t *testing.T) {
	for _, f := range []struct {
		name, fuer, grund string
		wartetAnna        bool
	}{
		{"niemand wartet", "", "muss zurück ins Regal.", false},
		{"Anna wartet", "Anna Erste, 07B", "bleibt im Abholfach, jetzt für den Nächsten in der Warteschlange.", true},
	} {
		t.Run(f.name, func(t *testing.T) {
			w := baueAbholfachWelt(t)
			w.merkeVor(t, w.ben, w.zweiterID)
			if f.wartetAnna {
				w.merkeVor(t, w.anna, "")
			}
			k := uuid.NewString()
			erg := w.nachbuchen(t, w.eintrag(k, "ausleihe", &w.ben, w.start))[0]
			if erg.Ergebnis != "ausgeliehen" || erg.Daten.RegalfreigabeBarcode != w.zweites || erg.Daten.AbholfachJetztFuer != f.fuer {
				t.Errorf("Antwort %q, reserviert %q, jetzt für %q, erwartet ausgeliehen, %s, %q",
					erg.Ergebnis, erg.Daten.RegalfreigabeBarcode, erg.Daten.AbholfachJetztFuer, w.zweites, f.fuer)
			}
			ergebnis, grund := w.grund(t, k)
			if want := "Das reservierte Exemplar " + w.zweites + " " + f.grund; ergebnis != "ausgeliehen" || grund != want {
				t.Errorf("Meldung %q mit Grund %q, erwartet ausgeliehen und %q", ergebnis, grund, want)
			}
		})
	}
}

// Am Netz gebucht, die Antwort kam nicht an: Die Theke hat den Hinweis nie gezeigt. Eine Wiederholung schreibt
// keine zweite Meldung, und eine Buchung ohne Aufgabe keine.
func TestNachbuchen_BereitsGebuchtSagtWasZuTunIst(t *testing.T) {
	w := baueAbholfachWelt(t)
	w.merkeVor(t, w.ben, "")
	ausleihe, rueckgabe := uuid.NewString(), uuid.NewString()
	if code, r := w.onlineScan(t, ausleihe, w.anna); code != http.StatusOK || r.Art != "ausleihe" {
		t.Fatalf("Ausleihe: %d %q", code, r.Art)
	}
	if code, r := w.onlineScan(t, rueckgabe, ""); code != http.StatusOK || !r.HatVormerkung {
		t.Fatalf("Rückgabe: %d, Vormerkung %t", code, r.HatVormerkung)
	}
	scan := time.Now()
	for range 2 {
		erg := w.nachbuchen(t, w.eintrag(ausleihe, "ausleihe", &w.anna, scan), w.eintrag(rueckgabe, "rueckgabe", nil, scan))
		if erg[0].Ergebnis != "bereits_gebucht" || erg[1].Ergebnis != "bereits_gebucht" {
			t.Fatalf("Ergebnisse %q und %q, erwartet zweimal bereits_gebucht", erg[0].Ergebnis, erg[1].Ergebnis)
		}
	}
	// Ben nimmt am Netz ein Exemplar aus dem Regal, seins bleibt liegen.
	mitnahme := uuid.NewString()
	if code, r, rumpf := w.scanne(t, w.zweites, mitnahme, w.ben); code != http.StatusOK || r.RegalfreigabeBarcode != w.code {
		t.Fatalf("Mitnahme: %d %s", code, rumpf)
	}
	e := w.eintrag(mitnahme, "ausleihe", &w.ben, scan.Add(-time.Hour))
	e["barcode"] = w.zweites
	if erg := w.nachbuchen(t, e)[0]; erg.Ergebnis != "bereits_gebucht" {
		t.Fatalf("Mitnahme: %q, erwartet bereits_gebucht", erg.Ergebnis)
	}
	var meldung string
	if err := w.pool.QueryRow(t.Context(), `SELECT concat_ws('|', ergebnis, barcode, exemplar_id, grund, coalesce(ausleiher_schueler_id::text, '-'),
		gescannt_am BETWEEN now() - interval '61 minutes' AND now() - interval '59 minutes')
		FROM nachbuch_meldungen WHERE idempotency_key = $1`, mitnahme).Scan(&meldung); err != nil {
		t.Fatal(err)
	}
	if want := "ausgeliehen|" + w.zweites + "|" + w.zweiterID + "|Das reservierte Exemplar " + w.code + " muss zurück ins Regal.|-|t"; meldung != want {
		t.Errorf("Meldung zur Mitnahme = %q, erwartet %q", meldung, want)
	}

	if n := w.meldungen(t, ausleihe); n != 0 {
		t.Errorf("%d Meldungen zur Ausleihe, erwartet keine", n)
	}
	if ergebnis, grund := w.grund(t, rueckgabe); ergebnis != "zurueckgegeben" || grund != aufgabeAbholfach || w.meldungen(t, rueckgabe) != 1 {
		t.Errorf("Rückgabe: %d Meldungen, %q mit Grund %q, erwartet eine mit %q", w.meldungen(t, rueckgabe), ergebnis, grund, aufgabeAbholfach)
	}
}

// Die Uhr des Rechners kann falsch gehen: Der Scan steht in der Meldung in der Zeit des Servers.
func TestNachbuchen_BereitsGebuchtRechnetDieUhrDesRechnersUm(t *testing.T) {
	w := baueAbholfachWelt(t)
	k, scan := uuid.NewString(), time.Now().Add(-2*time.Hour)
	w.srv.meldeBereitsGebucht(t.Context(), nachbuchEintrag{Schluessel: k, Barcode: w.code, GescanntAm: scan},
		nachbuchErgebnis{Ergebnis: nachbuchBereitsGebucht, Daten: &eingabeAntwort{Art: "rueckgabe", AufsichtInformieren: "Aufsicht informieren."}}, time.Hour)
	var gescannt time.Time
	var grund string
	if err := w.pool.QueryRow(t.Context(), `SELECT gescannt_am, grund FROM nachbuch_meldungen WHERE idempotency_key = $1`, k).Scan(&gescannt, &grund); err != nil {
		t.Fatal(err)
	}
	if d := gescannt.Sub(scan.Add(time.Hour)); d.Abs() > time.Second || grund != "Aufsicht informieren." {
		t.Errorf("Meldung vom %v mit Grund %q, erwartet eine Stunde nach dem Scan und den Hinweis auf die Aufsicht", gescannt, grund)
	}
}
