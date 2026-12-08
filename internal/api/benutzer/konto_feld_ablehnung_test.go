package benutzer

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"bibliothek/internal/repository"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgconn"
)

// ausweisVergebenAttrappe meldet jede Ausweisnummer als vergeben.
type ausweisVergebenAttrappe struct{ eskalationsAttrappe }

func (a *ausweisVergebenAttrappe) IstAusweisnummerVergeben(_ context.Context, _, _ string) (bool, error) {
	return true, nil
}

// Eine Ablehnung, die eine Angabe betrifft, nennt deren Feld; die Oberfläche zeigt den Satz dort
// (KontoBearbeitenDialog). Hier die Wege ohne eigene Türprüfung: die Vorprüfung der Ausweisnummer
// und die Ablehnungen der Datenbank hinter den Vorprüfungen.
func TestAblehnungNenntIhrFeld(t *testing.T) {
	ablehnung := func(code, constraint string) error {
		return &pgconn.PgError{Code: code, ConstraintName: constraint}
	}
	faelle := []struct {
		name   string
		rufe   func(w http.ResponseWriter) bool
		status int
		feld   string
	}{
		{"Ausweisnummer vergeben (Vorprüfung)", func(w http.ResponseWriter) bool {
			_, ok := pruefeAusweisnummerEindeutig(context.Background(), w, &ausweisVergebenAttrappe{},
				ausweisPruefung{nummer: "A-1", ausgenommeneID: "", konfliktmeldung: meldungAusweisnummerVergeben})
			return !ok
		}, http.StatusBadRequest, "barcode_id"},
		{"Nummer eines Buchs", func(w http.ResponseWriter) bool {
			return meldeAusweisKollision(w, ablehnung("23505", repository.ConstraintNummerUeberBuchUndAusweis))
		}, http.StatusConflict, "barcode_id"},
		{"Ausweis einer anderen Person", func(w http.ResponseWriter) bool {
			return meldeAusweisKollision(w, ablehnung("23505", "uniq_schueler_barcode_active"))
		}, http.StatusConflict, "barcode_id"},
		{"LDAP-Kennung von zwei Plätzen gleichzeitig", func(w http.ResponseWriter) bool {
			return meldeLDAPKennungFehler(w, ablehnung("23505", "uniq_benutzer_ldap_kennung_lower"))
		}, http.StatusConflict, "ldap_kennung"},
		{"LDAP-Konto ohne Kennung", func(w http.ResponseWriter) bool {
			return meldeLDAPKennungFehler(w, ablehnung("23514", "benutzer_ldap_kennung_nur_bei_ldap"))
		}, http.StatusBadRequest, "ldap_kennung"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			if !f.rufe(w) {
				t.Fatal("die Ablehnung wurde nicht geschrieben")
			}
			if w.Code != f.status {
				t.Errorf("Status %d, erwartet %d", w.Code, f.status)
			}
			if feld := tuertest.FehlerFeld(t, w); feld != f.feld {
				t.Errorf("Feld der Ablehnung %q, erwartet %q", feld, f.feld)
			}
		})
	}
}
