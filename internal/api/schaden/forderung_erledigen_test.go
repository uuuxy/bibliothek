package schaden

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"
	"bibliothek/internal/tuertest"
)

// Die Türen zum Erledigen einer Forderung: die Zuordnung der Fehler zu einem Status (404/409
// statt eines bereinigten 500), der Pflicht-Grund beim Storno, 401 ohne Sitzung.
// Das SQL-Verhalten selbst sichert internal/repository/forderung_erledigen_pg_test.go.

type gebuehrAttrappe struct {
	stornoErr  error
	bezahltErr error
	grund      string
	leser      string
}

func (a *gebuehrAttrappe) StorniereForderung(_ context.Context, _, _, grund string) (string, error) {
	a.grund = grund
	return a.leser, a.stornoErr
}
func (a *gebuehrAttrappe) VerbucheZahlung(_ context.Context, _, _ string) (string, error) {
	return a.leser, a.bezahltErr
}

func gebuehrAnfrage(t *testing.T, methode, ziel, body string, mitClaims bool) *http.Request {
	t.Helper()
	var leser *strings.Reader
	if body == "" {
		leser = strings.NewReader("")
	} else {
		leser = strings.NewReader(body)
	}
	req := httptest.NewRequest(methode, ziel, leser)
	req.SetPathValue("id", "sf-1")
	req.Header.Set("Content-Type", "application/json")
	if mitClaims {
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: "u-1", Rolle: auth.RolleMitarbeiter}))
	}
	return req
}

func TestForderungStornieren(t *testing.T) {
	srv := &Tueren{Basis: &tuer.Basis{}}

	faelle := []struct {
		name       string
		body       string
		mitClaims  bool
		repoErr    error
		wantStatus int
		wantGrund  string
		meldung    string // leer: nicht geprüft
	}{
		{"ohne Session -> 401", `{"grund":"x"}`, false, nil, http.StatusUnauthorized, "", ""},
		{"leerer Grund -> 400", `{"grund":"   "}`, true, nil, http.StatusBadRequest, "", ""},
		{"bereits erledigt -> 409", `{"grund":"Kulanz"}`, true, repository.ErrSchadensfallErledigt, http.StatusConflict, "Kulanz",
			"Schadensfall wurde bereits bezahlt oder storniert"},
		{"unbekannt -> 404", `{"grund":"Kulanz"}`, true, repository.ErrSchadensfallNichtGefunden, http.StatusNotFound, "Kulanz",
			"Schadensfall nicht gefunden"},
		{"Erfolg, Grund getrimmt", `{"grund":"  Buch wiedergefunden  "}`, true, nil, http.StatusOK, "Buch wiedergefunden", ""},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			repo := &gebuehrAttrappe{stornoErr: f.repoErr}
			rec := httptest.NewRecorder()
			srv.ForderungStornieren(repo)(rec, gebuehrAnfrage(t, http.MethodPost, "/api/schadensfaelle/sf-1/storno", f.body, f.mitClaims))
			if rec.Code != f.wantStatus {
				t.Fatalf("Status = %d, erwartet %d (Body: %s)", rec.Code, f.wantStatus, rec.Body.String())
			}
			if repo.grund != f.wantGrund {
				t.Errorf("übergebener Grund = %q, erwartet %q", repo.grund, f.wantGrund)
			}
			if f.meldung == "" {
				return
			}
			if got := tuertest.Fehlermeldung(t, rec); got != f.meldung {
				t.Errorf("ForderungStornieren: Meldung %q, erwartet %q", got, f.meldung)
			}
		})
	}
}

func TestZahlungVerbuchen(t *testing.T) {
	srv := &Tueren{Basis: &tuer.Basis{}}

	t.Run("bereits erledigt -> 409 mit lesbarer Meldung", func(t *testing.T) {
		repo := &gebuehrAttrappe{bezahltErr: repository.ErrSchadensfallErledigt}
		rec := httptest.NewRecorder()
		srv.ZahlungVerbuchen(repo)(rec, gebuehrAnfrage(t, http.MethodPost, "/api/schadensfaelle/sf-1/bezahlt", "", true))
		if rec.Code != http.StatusConflict {
			t.Fatalf("Status = %d, erwartet 409", rec.Code)
		}
		// Die Meldung muss den Konflikt benennen, nicht der bereinigte Text einer 500.
		const erwartet = "Schadensfall wurde bereits bezahlt oder storniert"
		if got := tuertest.Fehlermeldung(t, rec); got != erwartet {
			t.Errorf("ZahlungVerbuchen: Meldung %q, erwartet %q", got, erwartet)
		}
	})

	t.Run("Erfolg -> 200", func(t *testing.T) {
		repo := &gebuehrAttrappe{}
		rec := httptest.NewRecorder()
		srv.ZahlungVerbuchen(repo)(rec, gebuehrAnfrage(t, http.MethodPost, "/api/schadensfaelle/sf-1/bezahlt", "", true))
		if rec.Code != http.StatusOK {
			t.Fatalf("Status = %d, erwartet 200 (Body: %s)", rec.Code, rec.Body.String())
		}
	})
}

// Nach Zahlung und Storno zeigen Akte und Mahnliste an den übrigen Plätzen sonst die Forderung
// weiter offen: Die Tür meldet den Leser der Forderung, und nur, wenn gebucht ist.
func TestForderungErledigen_MeldetDenLeser(t *testing.T) {
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	srv := &Tueren{Basis: &tuer.Basis{Broker: broker}}
	for _, weg := range []string{"bezahlt", "storno"} {
		for _, fehler := range []error{nil, repository.ErrSchadensfallErledigt} {
			repo := &gebuehrAttrappe{leser: "leser-1", stornoErr: fehler, bezahltErr: fehler}
			aufruf := srv.ZahlungVerbuchen(repo)
			if weg == "storno" {
				aufruf = srv.ForderungStornieren(repo)
			}
			rundrufe := rundrufeNach(func() {
				aufruf(httptest.NewRecorder(), gebuehrAnfrage(t, http.MethodPost,
					"/api/schadensfaelle/sf-1/"+weg, `{"grund":"Kulanz"}`, true))
			})
			if fehler != nil {
				if len(rundrufe) != 0 {
					t.Errorf("%s gescheitert: Rundrufe %v, erwartet keinen", weg, rundrufe)
				}
				continue
			}
			if len(rundrufe) != 1 || !strings.Contains(rundrufe[0], `"event":"aenderung"`) ||
				!strings.Contains(rundrufe[0], `"student_id":"leser-1"`) {
				t.Errorf("%s: Rundrufe %v, erwartet einen „aenderung“ mit dem Leser", weg, rundrufe)
			}
		}
	}
}
