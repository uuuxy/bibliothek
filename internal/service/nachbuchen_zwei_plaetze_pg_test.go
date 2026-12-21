package service

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"
)

// Zwei Rechner an der Theke, ein Buch, der Server war weg: Anna leiht es an Rechner 1 und gibt es
// fünf Minuten später an Rechner 2 zurück. Danach muss das Buch frei sein, gleich in welcher
// Reihenfolge die beiden Rechner nachschicken.

func TestBucheNach_ZweiPlaetzeRueckgabeKommtZuerst(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	jetzt := time.Now()

	erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtRueckgabe, nil, jetzt.Add(-5*time.Minute)))
	if err != nil || erg.Ergebnis != repository.NachbuchNichtGebucht {
		t.Fatalf("Rückgabe eines freien Buchs: %v %+v", err, erg)
	}
	erg, err = w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtAusleihe, &w.anna, jetzt.Add(-10*time.Minute)))
	if err != nil || erg.Ergebnis != repository.NachbuchVeraltet {
		t.Fatalf("ältere Ausleihe nach der Rückgabe: %v %+v, erwartet veraltet", err, erg)
	}
	if n, _ := w.offeneAusleihen(t); n != 0 {
		t.Errorf("das zurückgegebene Buch steht wieder bei Anna (%d offene Ausleihen)", n)
	}
}

func TestBucheNach_ZweiPlaetzeZugleich(t *testing.T) {
	w := nbAufbau(t)
	ctx := context.Background()
	jetzt := time.Now()

	// Rechner 1 mitten in seiner Buchung: Exemplar gesperrt, Annas Ausleihe angelegt, noch nicht
	// festgeschrieben.
	platz1, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(context.Background(), platz1)
	var platz1PID int
	if err := platz1.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&platz1PID); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.SperreExemplarzeile(ctx, platz1, w.exemplarID); err != nil {
		t.Fatalf("Exemplar sperren: %v", err)
	}
	ausgeliehen := jetzt.Add(-10 * time.Minute)
	if _, err := repository.LegeAusleiheAn(ctx, platz1, repository.AusleiheNeu{
		ExemplarID: w.exemplarID, LeserID: w.anna, BearbeiterID: w.staff,
		RueckgabeFrist: jetzt.AddDate(0, 0, 14), Zeitpunkt: &ausgeliehen,
	}); err != nil {
		t.Fatalf("Annas Ausleihe: %v", err)
	}

	type antwort struct {
		erg *NachbuchErgebnis
		err error
	}
	rueckgabe := make(chan antwort, 1)
	go func() {
		erg, err := w.dienst.BucheNach(ctx, w.eintrag(NachbuchAbsichtRueckgabe, nil, jetzt.Add(-5*time.Minute)))
		rueckgabe <- antwort{erg, err}
	}()

	// Erst festschreiben, wenn die Rückgabe am Exemplar wartet; sonst sähe sie die Ausleihe ohnehin,
	// und der Test bewiese nichts.
	frist := time.Now().Add(10 * time.Second)
	for wartend := 0; wartend == 0; {
		select {
		case a := <-rueckgabe:
			t.Fatalf("die Rückgabe wartete nicht auf Rechner 1: %v %+v", a.err, a.erg)
		default:
		}
		if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE $1 = ANY (pg_blocking_pids(pid))`, platz1PID).Scan(&wartend); err != nil {
			t.Fatalf("wartende Rückgabe suchen: %v", err)
		}
		if wartend == 0 && time.Now().After(frist) {
			t.Fatal("die Rückgabe erschien nie als wartend auf Rechner 1")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := platz1.Commit(ctx); err != nil {
		t.Fatalf("Rechner 1 festschreiben: %v", err)
	}

	a := <-rueckgabe
	if a.err != nil || a.erg.Ergebnis != repository.NachbuchZurueckgegeben {
		t.Fatalf("Rückgabe nach Annas Ausleihe: %v %+v, erwartet zurückgegeben", a.err, a.erg)
	}
	if n, _ := w.offeneAusleihen(t); n != 0 {
		t.Errorf("das zurückgegebene Buch steht noch bei Anna (%d offene Ausleihen)", n)
	}
}
