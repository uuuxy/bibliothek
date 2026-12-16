package altsoftware

import (
	"testing"
	"time"
)

// TestOptionenVorgabe prüft die Vorgabewerte für einen Lauf.
func TestOptionenVorgabe(t *testing.T) {
	jetzt := time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)
	opt := OptionenVorgabe(jetzt)

	if opt.Barcodes != BarcodeAltsoftware {
		t.Errorf("Barcodes = %q, erwartet %q", opt.Barcodes, BarcodeAltsoftware)
	}
	if opt.BatchGroesse != 200 {
		t.Errorf("BatchGroesse = %d, erwartet 200", opt.BatchGroesse)
	}
	if opt.LehrkraefteInaktiv != false {
		t.Errorf("LehrerInaktiv = %t, erwartet false", opt.LehrkraefteInaktiv)
	}
	if !opt.Jetzt.Equal(jetzt) {
		t.Errorf("Jetzt = %v, erwartet %v", opt.Jetzt, jetzt)
	}
}

// Wo die bisherige Bibliothekssoftware kein Zugangsdatum führt, gilt der Tag des Laufs, und zwar der der Schule: Der Server
// läuft in UTC, dort ist um 0:30 Uhr noch der Tag davor.
func TestOptionenVorgabeNimmtDenTagDerSchule(t *testing.T) {
	opt := OptionenVorgabe(time.Date(2026, 7, 31, 22, 30, 0, 0, time.UTC))
	if got := erworbenAm(Exemplar{}, opt.Jetzt).Format(time.DateOnly); got != "2026-08-01" {
		t.Errorf("Zugang ohne Datum = %s, erwartet 2026-08-01 (0:30 Uhr in der Schule)", got)
	}
}
