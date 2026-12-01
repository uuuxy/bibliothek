package theke

import (
	"net/http"
	"testing"
	"time"

	"bibliothek/internal/tuertest"

	"github.com/google/uuid"
)

// Wer ein bestelltes Buch an der Theke scannt, bevor es eingebucht ist, holt es aus dem Zulauf, am Netz wie
// beim Nachbuchen: Ein offener Wareneingang an einem anderen Platz zeigte es sonst bis zum Neuladen. Eine
// gewöhnliche Ausleihe meldet nichts.
func TestZulauf_EinScanAnDerThekeMeldetIhn(t *testing.T) {
	w := baueNachbuchWelt(t)
	broker, signale := tuertest.BeobachteLeitung(t)
	w.srv.Broker = broker
	bestellt := func() {
		t.Helper()
		if _, err := w.pool.Exec(t.Context(), `UPDATE buecher_exemplare SET ist_ausleihbar = false, bestellstatus = 'bestellt' WHERE id = $1`, w.exemplarID); err != nil {
			t.Fatal(err)
		}
	}
	imZulauf := func() (ja bool) {
		t.Helper()
		if err := w.pool.QueryRow(t.Context(), `SELECT bestellstatus IS NOT NULL FROM buecher_exemplare WHERE id = $1`, w.exemplarID).Scan(&ja); err != nil {
			t.Fatal(err)
		}
		return ja
	}

	bestellt()
	if code, r := w.onlineScan(t, uuid.NewString(), w.anna); code != http.StatusOK || r.Art != "info" {
		t.Fatalf("Scan eines bestellten Buchs: %d %q", code, r.Art)
	}
	if n := signale("bestellstand"); n != 1 || imZulauf() {
		t.Errorf("Scan am Netz: %d Signale, im Zulauf: %v; erwartet eins und nein", n, imZulauf())
	}
	if code, r := w.onlineScan(t, uuid.NewString(), w.anna); code != http.StatusOK || r.Art != "ausleihe" {
		t.Fatalf("zweiter Scan: %d %q", code, r.Art)
	}
	if n := signale("bestellstand"); n != 0 {
		t.Errorf("gewöhnliche Ausleihe: %d Signale, erwartet keins", n)
	}
	if code, r := w.onlineScan(t, uuid.NewString(), ""); code != http.StatusOK || r.Art != "rueckgabe" {
		t.Fatalf("Rückgabe: %d %q", code, r.Art)
	}

	bestellt()
	signale("bestellstand")
	w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.anna, time.Now().Add(time.Minute)))
	if n := signale("bestellstand"); n != 1 || imZulauf() {
		t.Errorf("Nachbuchen: %d Signale, im Zulauf: %v; erwartet eins und nein", n, imZulauf())
	}
}
