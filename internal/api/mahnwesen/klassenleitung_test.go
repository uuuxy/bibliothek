package mahnwesen

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Ohne Klasse oder ohne Adresse gibt es nichts zu speichern, auch wenn nur Leerzeichen kommen: Eine
// Klasse mit leerer Adresse stünde als versorgt da, und ihre Mahnlisten gingen nirgendwohin.
func TestKlassenleitungSetzen_VerlangtKlasseUndAdresse(t *testing.T) {
	faelle := []struct{ name, rumpf string }{
		{"ohne Adresse", `{"klasse":"5a","lehrer_email":""}`},
		{"Adresse nur Leerzeichen", `{"klasse":"5a","lehrer_email":"  "}`},
		{"ohne Klasse", `{"klasse":"","lehrer_email":"a@schule.invalid"}`},
		{"Klasse nur Leerzeichen", `{"klasse":"  ","lehrer_email":"a@schule.invalid"}`},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/klassen-lehrer", strings.NewReader(f.rumpf))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			(&Tueren{}).KlassenleitungSetzen()(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("Status %d, erwartet 400: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

// Eine Adresse, die keine ist, wird beim Speichern abgewiesen, nicht erst beim Versand der
// Mahnliste. Eine Adresse mit Namen davor wird zur blanken Adresse, wie beim Absender. Ins Log
// kommt sie nicht: Bei zwei Adressen nennt der Text von ParseAddress die zweite (docs/STIL.md,
// Abschnitt 11).
func TestKlassenleitungSetzen_PrueftDieAdresse(t *testing.T) {
	for _, adresse := range []string{"mueller@@schule.example", "mueller", "mueller@schule.example, meier@schule.example"} {
		t.Run(adresse, func(t *testing.T) {
			var protokoll bytes.Buffer
			vorher := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&protokoll, nil)))
			t.Cleanup(func() { slog.SetDefault(vorher) })
			rumpf := `{"klasse":"05B","lehrer_email":"` + adresse + `"}`
			req := httptest.NewRequest(http.MethodPost, "/api/klassen-mapping", strings.NewReader(rumpf))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			(&Tueren{}).KlassenleitungSetzen()(rec, req)
			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "ist ungültig") {
				t.Errorf("Status %d, erwartet 400 mit „ist ungültig“: %s", rec.Code, rec.Body.String())
			}
			for _, teil := range []string{"mueller", "meier"} {
				if strings.Contains(protokoll.String(), teil) {
					t.Errorf("Adresse im Log: %s", protokoll.String())
				}
			}
		})
	}
}
