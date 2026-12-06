package theke

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// vormerkungWelt ist die Welt der Nachbuch-Tests mit einem gesperrten Exemplar, auf dessen Titel
// Ben wartet.
func vormerkungWelt(t *testing.T) (w *nachbuchWelt, status func() string) {
	t.Helper()
	w = baueNachbuchWelt(t)
	if _, err := w.pool.Exec(t.Context(), `UPDATE buecher_exemplare SET ist_ausleihbar = false, zustand_notiz = 'Wasserschaden' WHERE id = $1`,
		w.exemplarID); err != nil {
		t.Fatalf("Exemplar sperren: %v", err)
	}
	if _, err := w.pool.Exec(t.Context(), `INSERT INTO vormerkungen (titel_id, schueler_id, status)
		SELECT titel_id, $2, 'wartend' FROM buecher_exemplare WHERE id = $1`, w.exemplarID, w.ben); err != nil {
		t.Fatalf("Vormerkung anlegen: %v", err)
	}
	status = func() (s string) {
		t.Helper()
		if err := w.pool.QueryRow(t.Context(), `SELECT status FROM vormerkungen WHERE schueler_id = $1`, w.ben).Scan(&s); err != nil {
			t.Fatalf("Vormerkung lesen: %v", err)
		}
		return s
	}
	return w, status
}

// Holt der Scan an der Theke ein gesperrtes Buch zurück, auf dessen Titel jemand wartet, bekommt
// es der Wartende wie bei einer Rückgabe: Die Antwort nennt ihn für das Fenster „Achtung!
// Vorgemerkt!“, und der nächste Scan verleiht es keinem anderen.
func TestRueckkehr_ScanAnDerThekeBedientWartenden(t *testing.T) {
	w, status := vormerkungWelt(t)

	code, r := w.onlineScan(t, uuid.NewString(), "")
	if code != http.StatusOK || r.Art != "info" || !r.HatVormerkung || r.VorgemerktFuer != "Ben Zweiter, 07B" || r.VormerkungTitel != "Nachbuch-Tür-Band" {
		t.Fatalf("Scan des gesperrten Buchs: %d %q, Vormerkung %v „%s“ für %q; erwartet info, vorgemerkt für Ben Zweiter, 07B",
			code, r.Art, r.HatVormerkung, r.VormerkungTitel, r.VorgemerktFuer)
	}
	if s := status(); s != "abholbereit" {
		t.Errorf("Vormerkung %q, erwartet abholbereit", s)
	}
	code, _, rumpf := w.scanne(t, w.code, uuid.NewString(), w.anna)
	if code != http.StatusConflict || !strings.Contains(rumpf, "Ben Zweiter reserviert") {
		t.Errorf("Ausleihe an Anna: %d %s; erwartet 409, noch für Ben reserviert", code, rumpf)
	}
}

// Das Nachbuchen teilt nichts zu: Der Scan ohne Netz hat das Buch verliehen, ohne dass an der
// Theke ein Hinweis auf den Wartenden kam.
func TestRueckkehr_NachbuchenTeiltNichtZu(t *testing.T) {
	w, status := vormerkungWelt(t)

	w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.anna, time.Now()))
	var bei string
	if err := w.pool.QueryRow(t.Context(), `SELECT coalesce(schueler_id::text, '') FROM ausleihen WHERE exemplar_id = $1 AND rueckgabe_am IS NULL`,
		w.exemplarID).Scan(&bei); err != nil {
		t.Fatalf("Ausleihe lesen: %v", err)
	}
	if bei != w.anna {
		t.Errorf("Buch bei %q, erwartet bei Anna (%s)", bei, w.anna)
	}
	if s := status(); s != "wartend" {
		t.Errorf("Vormerkung %q, erwartet wartend", s)
	}
}
