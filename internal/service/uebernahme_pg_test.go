package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5"
)

const uebernahmePasswort = "probe-passwort-des-dienstes"

// leeresPaket trägt jede Tabelle ohne Zeilen.
func leeresPaket(t *testing.T, gruppen string, leser string) []byte {
	t.Helper()
	tabellen := map[string][]byte{}
	for _, q := range altsoftware.Quelltabellen() {
		tabellen[q.Datei()] = []byte("Buchungsnummer\n")
	}
	tabellen["leser_ug.csv"] = []byte("Buchungsnummer,KurzBez,Untergruppe\n" + gruppen)
	tabellen["leser.csv"] = []byte("Buchungsnummer,Lesernummer,Vorname,Nachname,Lesergruppe\n" + leser)
	datei, err := altsoftware.BauePaket(altsoftware.PaketInhalt{
		Angaben: altsoftware.PaketAngaben{Erstellt: time.Now()}, Tabellen: tabellen}, uebernahmePasswort)
	if err != nil {
		t.Fatalf("BauePaket: %v", err)
	}
	return datei
}

// stockendePool hält den Lauf beim Öffnen der Transaktion an, bis der Test ihn weiterlässt.
type stockenderPool struct {
	db.Pool
	weiter chan struct{}
	panik  bool
}

func (p *stockenderPool) Begin(ctx context.Context) (pgx.Tx, error) {
	<-p.weiter
	if p.panik {
		panic("probe")
	}
	return p.Pool.Begin(ctx)
}

func probelauf(datei []byte) UebernahmeAuftrag {
	return UebernahmeAuftrag{Datei: datei, Passwort: uebernahmePasswort, Probelauf: true}
}

// Solange ein Lauf arbeitet, nimmt der Dienst keinen zweiten an; die Oberfläche sieht, dass einer
// läuft, und danach sein Ergebnis.
func TestUebernahmeNimmtKeinenZweitenLaufAn(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	p := &stockenderPool{Pool: pool, weiter: make(chan struct{})}
	d := NewUebernahmeDienst(p)
	paket := leeresPaket(t, "", "")

	if err := d.Starte(t.Context(), probelauf(paket)); err != nil {
		t.Fatalf("Starte: %v", err)
	}
	if s := d.Stand(); !s.Laeuft || !s.Probelauf || s.Ergebnis != nil {
		t.Errorf("Stand während des Laufs = %+v, erwartet einen laufenden Probelauf ohne Ergebnis", s)
	}
	if err := d.Starte(t.Context(), probelauf(paket)); !errors.Is(err, altsoftware.ErrUebernahmeLaeuft) {
		t.Errorf("zweiter Start = %v, erwartet ErrUebernahmeLaeuft", err)
	}
	close(p.weiter)
	d.warteFuerTest()
	s := d.Stand()
	if s.Laeuft || s.Ergebnis == nil || s.Ergebnis.Angehalten != nil || !s.Ergebnis.Bericht.IstVollstaendig() {
		t.Errorf("Stand nach dem Lauf = %+v, erwartet ein vollständiges Ergebnis", s)
	}
}

// Das Ende der Anfrage beendet den Lauf nicht: Die Antwort ist hinaus, bevor er fertig ist.
func TestUebernahmeUeberlebtDieAnfrage(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	p := &stockenderPool{Pool: pool, weiter: make(chan struct{})}
	d := NewUebernahmeDienst(p)
	ctx, ende := context.WithCancel(t.Context())
	if err := d.Starte(ctx, probelauf(leeresPaket(t, "", ""))); err != nil {
		t.Fatalf("Starte: %v", err)
	}
	ende()
	close(p.weiter)
	d.warteFuerTest()
	if e := d.Stand().Ergebnis; e == nil || e.Angehalten != nil || e.Bericht.Abbruch != nil {
		t.Errorf("Ergebnis = %+v, erwartet einen Lauf, der zu Ende kam", e)
	}
}

// panischerPool stürzt bei der ersten Abfrage ab.
type panischerPool struct{ db.Pool }

func (panischerPool) QueryRow(context.Context, string, ...any) pgx.Row { panic("probe") }

// Ein Absturz beim Öffnen des Pakets, noch in der Anfrage, gibt den Dienst frei: Sonst hieße es bis
// zum Neustart des Programms, es laufe schon eine Übernahme.
func TestUebernahmeNachAbsturzBeimOeffnen(t *testing.T) {
	d := NewUebernahmeDienst(panischerPool{})
	func() {
		defer func() {
			if recover() == nil {
				t.Error("Starte kehrte zurück, erwartet einen Absturz")
			}
		}()
		if err := d.Starte(t.Context(), probelauf(leeresPaket(t, "", ""))); err != nil {
			t.Errorf("Starte = %v, erwartet einen Absturz", err)
		}
	}()
	if s := d.Stand(); s.Laeuft || s.Schritt != "" {
		t.Errorf("Stand nach dem Absturz = %+v, erwartet einen freien Dienst", s)
	}
}

// Ein Absturz des Laufs reißt das Programm nicht mit, steht als Ergebnis da und gibt den nächsten
// Lauf frei; ein Probelauf, der abstürzte, erlaubt keine Übernahme.
func TestUebernahmeNachAbsturz(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	p := &stockenderPool{Pool: pool, weiter: make(chan struct{}), panik: true}
	close(p.weiter)
	d := NewUebernahmeDienst(p)
	paket := leeresPaket(t, "", "")
	if err := d.Starte(t.Context(), probelauf(paket)); err != nil {
		t.Fatalf("Starte: %v", err)
	}
	d.warteFuerTest()
	if s := d.Stand(); s.Laeuft || s.Ergebnis == nil || !errors.Is(s.Ergebnis.Angehalten, errAbgestuerzt) {
		t.Errorf("Stand nach dem Absturz = %+v, erwartet ein Ergebnis mit dem Absturz", s)
	}
	auftrag := probelauf(paket)
	auftrag.Probelauf = false
	if err := d.Starte(t.Context(), auftrag); !errors.Is(err, ErrErstProbelauf) {
		t.Errorf("Übernahme nach dem Absturz des Probelaufs = %v, erwartet ErrErstProbelauf", err)
	}
	p.panik = false
	if err := d.Starte(t.Context(), probelauf(paket)); err != nil {
		t.Errorf("nächster Probelauf = %v, erwartet, dass er beginnt", err)
	}
	d.warteFuerTest()
}

// Leser, deren Gruppe keine Art hat, hält das Paket an, bevor ein Lauf beginnt.
func TestUebernahmeHaeltBeiGruppeOhneArtAn(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	d := NewUebernahmeDienst(pool)
	paket := leeresPaket(t, "30,\"Probe\",\"Probegruppe\"\n", "5,2001,\"Anna\",\"Probe\",30\n")
	if err := d.Starte(t.Context(), probelauf(paket)); !errors.Is(err, ErrGruppenOhneArt) {
		t.Errorf("Starte = %v, erwartet ErrGruppenOhneArt", err)
	}
	if s := d.Stand(); s.Laeuft || s.Ergebnis != nil {
		t.Errorf("Stand = %+v, erwartet keinen Lauf", s)
	}
}

// warteFuerTest wartet, bis kein Lauf mehr arbeitet.
func (d *UebernahmeDienst) warteFuerTest() { d.laeufe.Wait() }
