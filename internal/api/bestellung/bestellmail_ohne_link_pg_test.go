package bestellung_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// linkNichtErhalten liest den Vermerk aus dem Detail und aus der Liste der Bestellhistorie.
func (l *bestellmailLage) linkNichtErhalten(t *testing.T, bestellungID string) (detail, liste bool) {
	t.Helper()
	type zeile struct {
		ID                string `json:"id"`
		LinkNichtErhalten bool   `json:"link_nicht_erhalten"`
	}
	var kopf zeile
	rec := l.rufe(t, http.MethodGet, "/api/bestellhistorie/"+bestellungID, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &kopf); err != nil {
		t.Fatalf("Detail unlesbar (%d): %v", rec.Code, err)
	}
	var zeilen []zeile
	rec = l.rufe(t, http.MethodGet, "/api/bestellhistorie", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &zeilen); err != nil {
		t.Fatalf("Liste unlesbar (%d): %v", rec.Code, err)
	}
	for _, z := range zeilen {
		if z.ID == bestellungID {
			return kopf.LinkNichtErhalten, z.LinkNichtErhalten
		}
	}
	t.Fatalf("Die Bestellung %s steht nicht in der Liste", bestellungID)
	return false, false
}

// Ohne öffentliche Adresse geht die Bestellmail ohne Bestätigungs-Link hinaus. Der Händler kann
// dann nichts bestätigen: Detail und Liste nennen den Link als nicht erhalten, und die Übersicht
// zählt die Bestellung nicht zu den wartenden. Das gilt auch, wenn erst der zweite Versand ohne
// Adresse gelingt; ein verschickter Link wartet.
func TestBestellmail_OhneAdresseWartetNiemandAufDenHaendler(t *testing.T) {
	const adresse = "https://bib.example.invalid"
	for _, f := range []struct {
		name             string
		beimBestellen    string
		mailScheitert    bool
		nichtErhalten    bool
		wartendeDanachUm int
	}{
		{"mit-Adresse", adresse, false, false, 1},
		{"ohne-Adresse", "", false, true, 0},
		{"zweiter-Versand-ohne-Adresse", adresse, true, true, 0},
	} {
		t.Run(f.name, func(t *testing.T) {
			l := bestellmailLageAnlegen(t, "ohne-link")
			testdaten.SetzeOeffentlicheAdresse(t, l.pool, f.beimBestellen)
			t.Cleanup(func() { testdaten.SetzeOeffentlicheAdresse(t, l.pool, "") })
			lieferant := testdaten.LegeLieferantAn(t, l.pool, "Musterbuch-"+f.name, true)
			titel := testdaten.LegeTitelAn(t, l.pool, "LMF-Mathe-"+f.name)
			wartende := l.offeneBestaetigungen(t)

			post, _ := tuertest.FangeMailAb(t)
			l.srv.Mail = post
			if f.mailScheitert {
				l.srv.Mail = mailserverNichtErreichbar(t, nil)
			}
			bestellung, _ := l.bestelle(t, lieferant, titel)
			if f.mailScheitert {
				testdaten.SetzeOeffentlicheAdresse(t, l.pool, "")
				l.srv.Mail = post
				if rec := l.rufe(t, http.MethodPost, "/api/bestellungen/"+bestellung+"/mail", ""); rec.Code != http.StatusOK {
					t.Fatalf("Erneut senden: Status %d: %s", rec.Code, rec.Body.String())
				}
			}
			if l.gescheitert(t, bestellung) {
				t.Fatal("Die Bestellmail ging nicht hinaus: falscher Fall")
			}

			if detail, liste := l.linkNichtErhalten(t, bestellung); detail != f.nichtErhalten || liste != f.nichtErhalten {
				t.Errorf("Link nicht erhalten: Detail %t, Liste %t; erwartet beide %t", detail, liste, f.nichtErhalten)
			}
			if jetzt := l.offeneBestaetigungen(t); jetzt != wartende+f.wartendeDanachUm {
				t.Errorf("Es warten %d Bestellungen auf den Händler, vorher %d; erwartet %d mehr", jetzt, wartende, f.wartendeDanachUm)
			}
		})
	}
}
