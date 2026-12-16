package altsoftware

import (
	"context"
	"strings"
	"testing"

	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// Der Status kommt an den Türen an, die ihn zeigen: Ein bestelltes Exemplar steht im Wareneingang
// und nicht im Bestand, ein nicht auffindbares ist gesperrt und trägt seinen Grund als Notiz, ein
// verliehenes bleibt ausleihbar, auch wenn die bisherige Bibliothekssoftware es nicht auffindbar nennt.
func TestExemplarstatusKommtMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Exemplare = nil
	for _, e := range []struct{ id, nummer, status string }{
		{"frei", "101", "1"}, {"bestellt", "102", "3"}, {"weg", "103", "8"},
		{"verliehen", "104", "8"}, {"unklar", "105", "0"},
	} {
		ab.Exemplare = append(ab.Exemplare, Exemplar{ID: e.id, Exemplarnummer: e.nummer,
			Bibliotheksnummer: testBibliothek, TitelID: "1", Zugangsdatum: "05/03/07", Status: e.status})
	}
	ab.Verliehen = map[string]bool{"verliehen": true}
	ab.NurBedarf = 2

	bericht, err := s.schreibeBestand(ctx, ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	if bericht.Exemplare != 5 || bericht.Bestellt != 1 || bericht.Gesperrt != 2 || bericht.StatusUnbekannt != 1 {
		t.Errorf("Bericht = %d Exemplare, %d bestellt, %d gesperrt, %d unbekannt, erwartet 5, 1, 2, 1",
			bericht.Exemplare, bericht.Bestellt, bericht.Gesperrt, bericht.StatusUnbekannt)
	}
	if bericht.QuellExemplare != 7 || bericht.NurBedarf != 2 || !bericht.AbgleichOK {
		t.Errorf("Bericht = Quelle %d, Bedarf %d, Abgleich %v, erwartet 7, 2, true",
			bericht.QuellExemplare, bericht.NurBedarf, bericht.AbgleichOK)
	}
	if !strings.Contains(protokoll(), "Status 0 steht nicht in der Liste") {
		t.Errorf("das Protokoll nennt den unbekannten Status nicht:\n%s", protokoll())
	}

	zulauf, err := repository.LadeExemplareImZulauf(ctx, pool)
	if err != nil {
		t.Fatalf("LadeExemplareImZulauf: %v", err)
	}
	if len(zulauf) != 1 || zulauf[0].ExemplarID != bericht.ExemplarIDs["bestellt"] {
		t.Errorf("Wareneingang = %d Exemplare, erwartet nur das bestellte", len(zulauf))
	}

	for _, f := range []struct {
		id          string
		ausleihbar  bool
		imBestand   bool
		gedruckt    bool
		mitZugang   bool
		notizAnfang string
	}{
		{"frei", true, true, true, true, ""},
		{"bestellt", false, false, false, false, "In der bisherigen Bibliothekssoftware bestellt"},
		{"weg", false, true, true, true, "In der bisherigen Bibliothekssoftware: nicht auffindbar"},
		{"verliehen", true, true, true, true, ""},
		{"unklar", false, true, true, true, "In der bisherigen Bibliothekssoftware: Status 0"},
	} {
		var ausleihbar, imBestand, gedruckt, mitZugang bool
		var notiz, status string
		err := pool.QueryRow(ctx, `SELECT ist_ausleihbar, (`+repository.SQLExemplarImBestand+`), etikett_gedruckt,
			zugang_am IS NOT NULL, coalesce(zustand_notiz, ''), coalesce(erweiterte_eigenschaften->>'altsoftware_status', '')
			FROM buecher_exemplare e WHERE id = $1`, bericht.ExemplarIDs[f.id]).
			Scan(&ausleihbar, &imBestand, &gedruckt, &mitZugang, &notiz, &status)
		if err != nil {
			t.Fatalf("Exemplar %s: %v", f.id, err)
		}
		if ausleihbar != f.ausleihbar || imBestand != f.imBestand || gedruckt != f.gedruckt ||
			mitZugang != f.mitZugang || notiz != f.notizAnfang {
			t.Errorf("Exemplar %s = ausleihbar %v, im Bestand %v, gedruckt %v, Zugang %v, Notiz %q, erwartet %v, %v, %v, %v, %q",
				f.id, ausleihbar, imBestand, gedruckt, mitZugang, notiz,
				f.ausleihbar, f.imBestand, f.gedruckt, f.mitZugang, f.notizAnfang)
		}
		if (status != "") != (f.notizAnfang != "") {
			t.Errorf("Exemplar %s: altsoftware_status = %q, erwartet nur an einem besonderen Zustand", f.id, status)
		}
	}

	// Der Wareneingang bucht das bestellte Exemplar ein, wie eines aus einer eigenen Bestellung.
	eingebucht, err := repository.BucheZulaufEin(ctx, pool, []string{bericht.ExemplarIDs["bestellt"]})
	if err != nil || len(eingebucht) != 1 {
		t.Fatalf("BucheZulaufEin = %d Exemplare, %v, erwartet 1", len(eingebucht), err)
	}
	heute := schulzeit.Jetzt().Format("2006-01-02")
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_exemplare WHERE ist_ausleihbar AND bestellstatus IS NULL
		AND zugang_am = $2::date AND id = $1`, bericht.ExemplarIDs["bestellt"], heute); n != 1 {
		t.Error("das eingebuchte Exemplar steht nicht mit dem heutigen Zugang im Bestand")
	}
}
