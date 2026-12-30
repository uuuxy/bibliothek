package theke

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bibliothek/internal/repository"
	"bibliothek/internal/tuertest"

	"github.com/google/uuid"
)

// nichtAbgeholt liest die Liste „Zurück ins Regal“ und die Zahl am Menüpunkt über ihre Türen.
func (w *nachbuchWelt) nichtAbgeholt(t *testing.T) (liste []repository.NichtAbgeholtesExemplar, anzahl int) {
	t.Helper()
	abfragen := repository.NewVormerkungsAbfragen(w.pool)
	var zaehler struct {
		Anzahl *int `json:"anzahl"`
	}
	w.lies(t, w.srv.VormerkungenNichtAbgeholt(abfragen), "/api/vormerkungen/nicht-abgeholt", &liste)
	w.lies(t, w.srv.VormerkungenNichtAbgeholtAnzahl(abfragen), "/api/vormerkungen/nicht-abgeholt/anzahl", &zaehler)
	if zaehler.Anzahl == nil {
		t.Fatal("die Antwort nennt keine Anzahl")
	}
	return liste, *zaehler.Anzahl
}

// stelleZurueck klickt „Im Regal“ und liefert den Rumpf der Antwort.
func (w *nachbuchWelt) stelleZurueck(t *testing.T, exemplarID string) string {
	t.Helper()
	req := w.sitzung(httptest.NewRequest(http.MethodPost, "/api/vormerkungen/nicht-abgeholt/x/zurueckgestellt", nil))
	req.SetPathValue("id", exemplarID)
	rec := httptest.NewRecorder()
	w.srv.NichtAbgeholtesZurueckstellen(repository.NewVormerkungsAbfragen(w.pool))(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("zurückstellen: Status %d (%s)", rec.Code, rec.Body.String())
	}
	var antwort struct {
		Status        string `json:"status"`
		AbholfachFuer string `json:"abholfach_fuer"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil || antwort.Status != "ok" {
		t.Fatalf("Antwort %s, %v; erwartet Status ok", rec.Body.String(), err)
	}
	return antwort.AbholfachFuer
}

// Ben holt sein Buch nicht ab: Es steht auf der Liste, bis jemand es zurückstellt. Der Klick meldet sich
// bei den übrigen Plätzen, die dieselbe Liste zeigen. Hat Anna es inzwischen vorgemerkt, nennt er sie.
func TestNichtAbgeholt_VonDerListeInsRegal(t *testing.T) {
	w := baueAbholfachWelt(t)
	abfragen := repository.NewVormerkungsAbfragen(w.pool)
	if liste, anzahl := w.nichtAbgeholt(t); liste == nil || len(liste) != 0 || anzahl != 0 {
		t.Fatalf("ohne nicht abgeholtes Buch: Liste %v, Zahl %d; erwartet eine leere Liste und 0", liste, anzahl)
	}
	lassLiegen := func(leser string) {
		t.Helper()
		w.merkeVor(t, leser, w.zweiterID)
		if _, err := w.pool.Exec(t.Context(), `UPDATE vormerkungen SET bereitgestellt_bis = now() - interval '1 minute'`); err != nil {
			t.Fatal(err)
		}
		if _, _, err := abfragen.LasseAbgelaufeneVerfallen(t.Context()); err != nil {
			t.Fatal(err)
		}
		liste, anzahl := w.nichtAbgeholt(t)
		if len(liste) != 1 || anzahl != 1 || liste[0].ID != w.zweiterID || liste[0].Barcode != w.zweites || liste[0].Titel != "Nachbuch-Tür-Band" {
			t.Fatalf("nicht abgeholt: %+v, Zahl %d; erwartet das zweite Exemplar", liste, anzahl)
		}
	}

	lassLiegen(w.ben)
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	w.srv.Broker = broker
	rundrufe := rundrufeNach(func() {
		if fuer := w.stelleZurueck(t, w.zweiterID); fuer != "" {
			t.Errorf("Im Regal: für %q, erwartet niemanden", fuer)
		}
	})
	if len(rundrufe) != 1 {
		t.Errorf("der Klick sendet %q, erwartet eine Meldung an die übrigen Plätze", rundrufe)
	}
	if liste, anzahl := w.nichtAbgeholt(t); len(liste) != 0 || anzahl != 0 {
		t.Errorf("nach dem Klick: %d Zeilen, Zahl %d; erwartet keine", len(liste), anzahl)
	}

	lassLiegen(w.ben)
	var titelID string
	if err := w.pool.QueryRow(t.Context(), `SELECT titel_id FROM buecher_exemplare WHERE id = $1`, w.zweiterID).Scan(&titelID); err != nil {
		t.Fatal(err)
	}
	if _, err := abfragen.LegeAn(t.Context(), titelID, "", w.anna); err != nil {
		t.Fatal(err)
	}
	if fuer := w.stelleZurueck(t, w.zweiterID); fuer != "Anna Erste, 07B" {
		t.Errorf("Im Regal: für %q, erwartet Anna Erste, 07B", fuer)
	}
}

// Statt zu klicken lässt sich das Buch auch scannen, ohne offene Akte: Die Theke meldet eine Rückgabe ohne
// Leser. Kommt die Antwort nicht an, ist der Scan beim Nachbuchen schon gebucht, und niemand muss etwas
// quittieren.
func TestNichtAbgeholt_ScanStelltEsZurueck(t *testing.T) {
	w := baueAbholfachWelt(t)
	w.merkeVor(t, w.ben, w.exemplarID)
	if _, err := w.pool.Exec(t.Context(), `UPDATE vormerkungen SET bereitgestellt_bis = now() - interval '1 minute'`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repository.NewVormerkungsAbfragen(w.pool).LasseAbgelaufeneVerfallen(t.Context()); err != nil {
		t.Fatal(err)
	}
	k := uuid.NewString()
	code, antwort, rumpf := w.scanne(t, w.code, k, "")
	if code != http.StatusOK || antwort.Art != "rueckgabe" || antwort.Leser != nil || antwort.HatVormerkung {
		t.Fatalf("Scan = %d %s, erwartet eine Rückgabe ohne Leser", code, rumpf)
	}
	if liste, anzahl := w.nichtAbgeholt(t); len(liste) != 0 || anzahl != 0 {
		t.Errorf("nach dem Scan: %d Zeilen, Zahl %d; erwartet keine", len(liste), anzahl)
	}
	if erg := w.nachbuchen(t, w.eintrag(k, "rueckgabe", nil, time.Now()))[0]; erg.Ergebnis != nachbuchBereitsGebucht {
		t.Errorf("Nachbuchen: %+v, erwartet bereits_gebucht", erg)
	}
	if n := w.meldungen(t, k); n != 0 {
		t.Errorf("%d Meldungen zum Quittieren, erwartet keine", n)
	}
}
