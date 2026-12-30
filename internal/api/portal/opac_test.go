package portal

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/repository"

	"github.com/pashagolub/pgxmock/v6"
)

// Ein Suchtext über der Grenze fragt die Datenbank nicht: Die Tür steht ohne Anmeldung offen,
// und kein Titel, Autor oder Schlagwort ist so lang.
func TestOPACSuche_ZuLangerSuchtextFragtDieDatenbankNicht(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}
	rec := httptest.NewRecorder()
	s.OPACSuche()(rec, httptest.NewRequest("GET", "/api/public/opac/suche?q="+strings.Repeat("ä", opacSuchtextMax+1), nil))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("Status %d, Antwort %q, erwartet 200 mit leerer Liste", rec.Code, rec.Body.String())
	}
}

// Die Kachel zeigt je eine Zeile für Reihe und Sprache; fehlt die Angabe, fehlt der Schlüssel.
func TestOPACTitel_ReiheUndSprache(t *testing.T) {
	mit, err := json.Marshal(opacTitelAus(repository.KatalogTreffer{ID: "1", Reihe: "Musterreihe", Sprache: "Türkisch"}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mit), `"reihe":"Musterreihe","sprache":"Türkisch"`) {
		t.Errorf("Antwort %s, erwartet Reihe und Sprache", mit)
	}
	ohne, err := json.Marshal(opacTitelAus(repository.KatalogTreffer{ID: "2"}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(ohne), "reihe") || strings.Contains(string(ohne), "sprache") {
		t.Errorf("Antwort %s, erwartet beide Schlüssel nur mit Wert", ohne)
	}
}

// Der Rückgabetag ist der Tag in der Schule: Kurz nach Mitternacht ist es in UTC noch der Vortag.
func TestOPACTitel_RueckgabetagInDerSchulzeit(t *testing.T) {
	kurzNachMitternacht := time.Date(2031, time.February, 11, 23, 30, 0, 0, time.UTC)
	if got := opacTitelAus(repository.KatalogTreffer{ZurueckBis: &kurzNachMitternacht}).ZurueckBis; got != "2031-02-12" {
		t.Errorf("zurueck_bis = %q, erwartet 2031-02-12", got)
	}
}
