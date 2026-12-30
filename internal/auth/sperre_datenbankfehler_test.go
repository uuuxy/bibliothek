package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v6"
)

// Lässt sich nicht prüfen, ob das Passwort stimmt, bleibt die Anmeldung gesperrt, und es zählt kein
// Fehlversuch: Sonst schlösse ein Aussetzer der Datenbank mit jedem Passwort auf, oder er sperrte
// nach fünf Versuchen den aus, der seines richtig eingibt.
func TestPruefeEntsperrPasswort_DatenbankfehlerSchliesstNichtAuf(t *testing.T) {
	aussetzer := errors.New("dial tcp: connection refused")
	erwarteVerfahren := func(mock pgxmock.PgxPoolIface) *pgxmock.ExpectedQuery {
		return mock.ExpectQuery(`SELECT anmeldeverfahren`).WithArgs("konto-1")
	}
	erwartePruefwert := func(mock pgxmock.PgxPoolIface) *pgxmock.ExpectedQuery {
		erwarteVerfahren(mock).WillReturnRows(pgxmock.NewRows([]string{"anmeldeverfahren", "ldap_kennung"}).AddRow("imap", ""))
		return mock.ExpectQuery(`SELECT passwort_pruefwert FROM sitzungen`).WithArgs(testSitzungID)
	}
	for _, fall := range []struct {
		name, want string
		erwarte    func(mock pgxmock.PgxPoolIface)
	}{
		{"das Verfahren ist nicht zu lesen", MeldungPruefungGestoert, func(mock pgxmock.PgxPoolIface) {
			erwarteVerfahren(mock).WillReturnError(aussetzer)
		}},
		{"Mailserver aus, Prüfwert nicht zu lesen", MeldungPruefungGestoert, func(mock pgxmock.PgxPoolIface) {
			erwartePruefwert(mock).WillReturnError(aussetzer)
		}},
		{"Mailserver aus, kein Prüfwert", meldungAnmeldeserverNichtErreichbar, func(mock pgxmock.PgxPoolIface) {
			erwartePruefwert(mock).WillReturnError(pgx.ErrNoRows)
		}},
	} {
		t.Run(fall.name, func(t *testing.T) {
			a, mock := newTestAnmeldung(t, time.Hour)
			mailserverTot(t)
			fall.erwarte(mock)
			rec := httptest.NewRecorder()

			offen := pruefeEntsperrPasswort(context.Background(), rec, mock, a, entsperrPruefung{
				kontoID: "konto-1", sitzungID: testSitzungID, email: "wer@test.invalid", passwort: "geheim", schluessel: "wer@test.invalid",
			})

			if offen {
				t.Error("pruefeEntsperrPasswort(…) = true, erwartet eine gesperrte Anmeldung")
			}
			if rec.Code != http.StatusServiceUnavailable {
				t.Errorf("Status = %d, erwartet 503: %s", rec.Code, rec.Body.String())
			}
			if got := fehlermeldungAus(t, rec); got != fall.want {
				t.Errorf("Meldung = %q, erwartet %q", got, fall.want)
			}
			if len(a.bremse.eintraege) != 0 {
				t.Error("der Ausfall zählt als Fehlversuch, erwartet keinen")
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("Abfrage nicht gestellt: %v", err)
			}
		})
	}
}
