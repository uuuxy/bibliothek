package system

import (
	"context"
	"strings"
	"testing"

	"bibliothek/internal/bereitschaft"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Ein Admin-Konto aus der bisherigen Bibliothekssoftware ohne E-Mail trägt eine Adresse, die es nicht gibt. Ist es das einzige, erreicht
// der Alarm niemanden, und die Seite sagt es.
func TestBetriebsbereitschaft_AdminOhneAdresse(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	befund := func(sql string) bereitschaft.Befund {
		t.Helper()
		if _, err := pool.Exec(context.Background(), sql); err != nil {
			t.Fatal(err)
		}
		var lage bereitschaft.Lage
		rechteKlassenUndAdminsInDieLage(context.Background(), repository.NewBetriebszustandAbfragen(pool), &lage)
		for _, b := range bereitschaft.Pruefe(lage) {
			if b.Bereich == "Admin-Konten" {
				return b
			}
		}
		t.Fatal("kein Befund zu den Admin-Konten")
		return bereitschaft.Befund{}
	}
	if _, err := pool.Exec(context.Background(), `UPDATE benutzer SET rolle = 'mitarbeiter' WHERE rolle = 'admin'`); err != nil {
		t.Fatal(err)
	}
	b := befund(`INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, anmeldeverfahren, ldap_kennung)
		VALUES ('Lea', 'Altsoftware', 'altsoftware-42@altsoftware.invalid', 'admin', true, 'ldap', 'LIT')`)
	if b.Stufe != bereitschaft.StufeWarnung || !strings.Contains(b.Befund, "Kein Admin-Konto hat eine Adresse") {
		t.Errorf("ein Admin mit Ersatzadresse: %+v, erwartet eine Warnung", b)
	}
	b = befund(`INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv) VALUES ('Ada', 'Admin', 'ada@schule.example', 'admin', true)`)
	if b.Stufe != bereitschaft.StufeOK {
		t.Errorf("dazu ein Admin mit Adresse: %+v, erwartet ok", b)
	}
}
