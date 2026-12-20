package mahnwesen

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// TestLaufzettel_NurAbgaengerMitBuechern: Der Massendruck der Kontoauszüge darf nur Abgänger
// mit noch offenen Büchern enthalten. Mit einem LEFT JOIN erschiene jeder Abgänger, und
// 150 Abgänger, davon 140 ohne Buch, ergäben 140 leere Seiten. Abgänger heißt hier:
// Abschlussklasse, noch an der Schule.
func TestLaufzettel_NurAbgaengerMitBuechern(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	// Abschlussklasse mit offenem Buch.
	mitBuch := testdaten.LegeSchuelerAn(t, pool, "AB-1", "Anna", "10R1")
	testdaten.LegeAusleiheMitFristAn(t, pool, mitBuch, "Physikbuch 10", time.Now().AddDate(0, 0, -3))
	// Abschlussklasse ohne Buch — darf keinen (leeren) Laufzettel bekommen.
	testdaten.LegeSchuelerAn(t, pool, "AB-2", "Bodo", "10R1")
	// Kein Abschlussjahrgang, mit Buch — darf nicht auftauchen.
	kein := testdaten.LegeSchuelerAn(t, pool, "AB-3", "Cleo", "8a")
	testdaten.LegeAusleiheMitFristAn(t, pool, kein, "Chemiebuch 8", time.Now().AddDate(0, 0, -3))

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	students, err := srv.ladeAbgaengerKontoauszuege(ctx, "", nil)
	if err != nil {
		t.Fatalf("ladeAbgaengerKontoauszuege: %v", err)
	}

	if len(students) != 1 {
		t.Fatalf("len(students) = %d, erwartet genau 1 Laufzettel (nur Abgänger mit Buch)", len(students))
	}
	if students[0].Schueler.Vorname != "Anna" || len(students[0].Buecher) != 1 {
		t.Errorf("falscher/leerer Laufzettel: %+v", students[0])
	}
}

// TestLaufzettel_GesuchtesBuchIstNichtUeberfaellig: Liste und Blatt sagen dasselbe. Das gesuchte
// Buch steht auf beiden als offen; überfällig ist nur das andere.
func TestLaufzettel_GesuchtesBuchIstNichtUeberfaellig(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	anna := testdaten.LegeSchuelerAn(t, pool, "AB-1", "Anna", "10R1")
	frist := time.Now().AddDate(0, 0, -3)
	testdaten.LegeAusleiheMitFristAn(t, pool, anna, "Physikbuch 10", frist)
	gesucht := testdaten.LegeAusleiheMitFristAn(t, pool, anna, "Andorra", frist)
	if _, err := pool.Exec(context.Background(), `UPDATE ausleihen SET gesucht_seit = now() WHERE id = $1`, gesucht); err != nil {
		t.Fatal(err)
	}

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Uhr: testdaten.SaisonUhr}}
	liste := abgaengerAntwort(t, srv).Abgaenger
	if len(liste) != 1 || liste[0].OffeneAusleihen != 2 || liste[0].Ueberfaellig != 1 {
		t.Errorf("Abgängerliste = %+v, erwartet Anna mit 2 offenen, davon 1 überfällig", liste)
	}
	rec, text := kontoauszugPDF(t, srv, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("Kontoauszüge der Abgänger: Status %d — %s", rec.Code, rec.Body.String())
	}
	if ueberfaellig, suche := strings.Count(text, "überfällig"), strings.Count(text, ", gesucht"); ueberfaellig != 1 || suche != 1 {
		t.Errorf("auf dem Blatt steht %d-mal „überfällig“ und %d-mal „gesucht“, erwartet je einmal: %s", ueberfaellig, suche, text)
	}
}
