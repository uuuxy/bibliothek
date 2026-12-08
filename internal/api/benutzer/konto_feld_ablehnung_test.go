package benutzer

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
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

// Auch die Prüfungen der Türen selbst nennen das Feld: die Regeln der Anfrage (das Format der
// E-Mail, das der Browser weiter fasst), ein Pflichtfeld aus Leerzeichen, eine unbekannte Rolle
// und ein unbekannter oder fehlender Bereich.
func TestKontoTuerNenntDasAbgelehnteFeld(t *testing.T) {
	const person = `"vorname":"Eva","nachname":"Neu","email":"eva@schule.de","rolle":"mitarbeiter"`
	faelle := []struct {
		name, methode, rumpf, feld string
	}{
		{"E-Mail ohne Punkt in der Domain, Neuanlage", http.MethodPost,
			`{"vorname":"Eva","nachname":"Neu","email":"eva@schule","rolle":"mitarbeiter"}`, "email"},
		{"Vorname aus Leerzeichen, Neuanlage", http.MethodPost,
			`{"vorname":"   ","nachname":"Neu","email":"eva@schule.de","rolle":"mitarbeiter"}`, "vorname"},
		{"unbekannte Rolle, Neuanlage", http.MethodPost,
			`{"vorname":"Eva","nachname":"Neu","email":"eva@schule.de","rolle":"lehrer"}`, "rolle"},
		{"unbekannter Bereich", http.MethodPost, `{` + person + `,"zustaendig":["keller"]}`, "zustaendig"},
		{"kein Bereich", http.MethodPost, `{` + person + `,"zustaendig":[]}`, "zustaendig"},
		{"E-Mail ohne Punkt in der Domain, Änderung", http.MethodPut, `{"email":"eva@schule"}`, "email"},
		{"Nachname aus Leerzeichen, Änderung", http.MethodPut, `{"nachname":" \t "}`, "nachname"},
		{"unbekannte Rolle, Änderung", http.MethodPut, `{"rolle":"lehrer"}`, "rolle"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			repo := &eskalationsAttrappe{rollen: map[string]string{"kollege-1": "KOLLEGIUM"}}
			srv := &Tueren{Basis: &tuer.Basis{}}
			req := anfrageAls(t, f.methode, "/api/benutzer/kollege-1", f.rumpf, "admin-1", auth.RolleAdmin)
			req.SetPathValue("id", "kollege-1")
			w := httptest.NewRecorder()
			tuerFuer := map[string]http.HandlerFunc{
				http.MethodPost: srv.KontoAnlegen(repo),
				http.MethodPut:  srv.KontoAendern(repo),
			}

			tuerFuer[f.methode].ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("Status %d, erwartet 400 (Rumpf: %s)", w.Code, w.Body.String())
			}
			if feld := tuertest.FehlerFeld(t, w); feld != f.feld {
				t.Errorf("Feld der Ablehnung %q, erwartet %q (Rumpf: %s)", feld, f.feld, w.Body.String())
			}
			if repo.angelegt || repo.geaendert {
				t.Error("trotz Ablehnung geschrieben")
			}
		})
	}
}
