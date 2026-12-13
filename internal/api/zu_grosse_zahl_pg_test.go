package api_test

import (
	"net/http"
	"testing"
	"time"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/routertest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Eine Zahl, die nicht in ihre Spalte passt, etwa eine ISBN, die der Scanner ins Preisfeld schreibt,
// ist eine Eingabe, die sich berichtigen lässt: Die Antwort nennt den Bereich. Ohne die Prüfung an
// der Tür meldete sie einen Serverfehler, und eine etwas kleinere Zahl stünde im Katalog.
func TestZuGrosseZahl_NenntDenBereich(t *testing.T) {
	pool := pgtest.Pool(t)
	_, rufe := routertest.MitAufruf(t, pool)
	titelID := testdaten.LegeTitelAn(t, pool, "Zahlenprobe")
	leserID := testdaten.LegeSchuelerAn(t, pool, "S-ZG1", "Zahl", "05A")
	ausleiheID := testdaten.LegeAusleiheMitFristAn(t, pool, leserID, "Zahlenprobe verliehen", time.Now().AddDate(0, 0, 30))
	const (
		preis   = "Der Listenpreis darf höchstens 99.999,99 € betragen"
		jahr    = "Das Erscheinungsjahr muss zwischen 1001 und 2099 liegen. Leer lassen, wenn es unbekannt ist."
		abgang  = "Das Abgangsjahr muss zwischen 2000 und 2100 liegen"
		schaden = "Der Betrag darf höchstens 99.999,99 € betragen"
	)
	neu := func(feld string) string { return `{"title":"Zahl","author":"A","stock":0,` + feld + `}` }
	melde := func(betrag string) string {
		return `{"loan_id":"` + ausleiheID + `","art":"beschaedigt","betrag":` + betrag + `}`
	}

	// Die Grenze selbst geht durch; der Schaden steht zuletzt, er beendet die Ausleihe.
	for _, f := range []struct{ name, methode, pfad, rumpf, meldung string }{
		{"neuer Titel, ISBN als Preis", http.MethodPost, "/api/books", neu(`"listenpreis":9783123456789`), preis},
		{"neuer Titel, Preis einen Cent zu hoch", http.MethodPost, "/api/books", neu(`"listenpreis":100000`), preis},
		{"neuer Titel, ISBN als Jahr", http.MethodPost, "/api/books", neu(`"erscheinungsjahr":9783123456789`), jahr},
		{"neuer Titel, Jahr 32768", http.MethodPost, "/api/books", neu(`"erscheinungsjahr":32768`), jahr},
		{"Titel ändern, ISBN als Preis", http.MethodPut, "/api/books/" + titelID, `{"listenpreis":9783123456789}`, preis},
		{"Titel ändern, ISBN als Jahr", http.MethodPut, "/api/books/" + titelID, `{"erscheinungsjahr":9783123456789}`, jahr},
		{"Titel ändern, Jahr 202", http.MethodPut, "/api/books/" + titelID, `{"erscheinungsjahr":202}`, jahr},
		{"Titel ändern, an der Grenze", http.MethodPut, "/api/books/" + titelID, `{"listenpreis":99999.99,"erscheinungsjahr":2099}`, ""},
		{"Titel ändern, Jahr geleert", http.MethodPut, "/api/books/" + titelID, `{"erscheinungsjahr":0}`, ""},
		{"Leser ändern, ISBN als Jahr", http.MethodPatch, "/api/schueler/" + leserID, `{"abgaenger_jahr":9783123456789}`, abgang},
		{"Leser ändern, Jahr 1999", http.MethodPatch, "/api/schueler/" + leserID, `{"abgaenger_jahr":1999}`, abgang},
		{"Leser ändern, an der Grenze", http.MethodPatch, "/api/schueler/" + leserID, `{"abgaenger_jahr":2100}`, ""},
		{"Schaden, ISBN als Betrag", http.MethodPost, "/api/damage/report", melde("9783123456789"), schaden},
		{"Schaden, an der Grenze", http.MethodPost, "/api/damage/report", melde("99999.99"), ""},
	} {
		t.Run(f.name, func(t *testing.T) {
			rec := rufe(t, f.methode, f.pfad, f.rumpf)
			if f.meldung == "" {
				if rec.Code != http.StatusOK {
					t.Errorf("%s %s: Status %d, erwartet 200: %s", f.methode, f.pfad, rec.Code, rec.Body.String())
				}
				return
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s %s: Status %d, erwartet 400: %s", f.methode, f.pfad, rec.Code, rec.Body.String())
			}
			if got := tuertest.Fehlermeldung(t, rec); got != f.meldung {
				t.Errorf("%s %s: Meldung %q, erwartet %q", f.methode, f.pfad, got, f.meldung)
			}
		})
	}
}
