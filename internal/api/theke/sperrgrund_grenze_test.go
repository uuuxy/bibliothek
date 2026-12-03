package theke

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"

	"github.com/pashagolub/pgxmock/v6"
)

// TestSperrgrundBleibtOhneRechtSchuelerdateiAnzeigenGeheim: Der Freitext aus
// schueler.block_reason kann Zahlungsrückstände oder Familieninterna nennen (PII-Matrix
// Stufe 2). Die Theke erfährt, dass gesperrt ist, den Grund aber nur mit view_students. Ohne die
// Kürzung käme der volle Text („… Fall Jugendamt") bei einem Helfer-Konto durch.
func TestSperrgrundBleibtOhneRechtSchuelerdateiAnzeigenGeheim(t *testing.T) {
	grund := "Eltern zahlen Schadensrechnung nicht - Fall Jugendamt"
	sperrFehler := &service.SperrgrundFehler{
		Kern:  service.Sperre("Manuelle Sperre"),
		Grund: grund,
	}

	ohne := ohneSperrgrund(sperrFehler, false)
	if strings.Contains(ohne.Error(), grund) {
		t.Errorf("Sperrgrund erreicht Aufrufer ohne view_students: %s", ohne)
	}
	if !errors.Is(ohne, service.ErrGesperrt) {
		t.Error("gekürzter Fehler verliert ErrGesperrt — der HTTP-Status würde von 403 auf 500 kippen")
	}

	mit := ohneSperrgrund(sperrFehler, true)
	if !strings.Contains(mit.Error(), grund) {
		t.Errorf("berechtigte Aufrufer müssen den Grund sehen (Theken-Arbeitsfähigkeit): %s", mit)
	}

	// Andere Fehler (auch ErrGesperrt ohne Freitext, z. B. Ausleihlimit) unverändert.
	limit := service.Sperre("Ausleihlimit von 5 Büchern überschritten")
	if ohneSperrgrund(limit, false) != limit {
		t.Error("Fehler ohne Sperr-Freitext dürfen nicht angefasst werden")
	}
	if ohneSperrgrund(nil, false) != nil {
		t.Error("nil bleibt nil")
	}
}

// ohneText passt auf eine Ablage, in der der Text nicht steht.
type ohneText struct{ text string }

func (o ohneText) Match(v any) bool {
	roh, ok := v.([]byte)
	return ok && !strings.Contains(string(roh), o.text)
}

// Wer view_students hat, liest den Grund in seiner Antwort; abgelegt wird sie ohne. Wiederholt ein
// Helfer am selben Rechner den Scan, bekommt er die abgelegte Antwort.
func TestSperrgrundLiegtNichtInDerAblage(t *testing.T) {
	const schluessel, grund = "5e1d0c8a-5b0e-4c55-9d0f-3a8b1c2d4e03", "Eltern zahlen nicht"
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()
	mock.ExpectQuery("INSERT INTO idempotency_keys").
		WithArgs(schluessel, repository.IdempotenzReservierungsfrist.Seconds()).
		WillReturnRows(pgxmock.NewRows([]string{"idempotency_key"}).AddRow(schluessel))
	mock.ExpectExec("UPDATE idempotency_keys SET response_data").
		WithArgs(schluessel, ohneText{grund}, http.StatusForbidden).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	basis := helferOhneRechte(&tuer.Basis{DB: &db.Verbindung{Pool: mock}})
	basis.Rechte.MerkeFuerTest("helfer", "view_students", true)
	w := httptest.NewRecorder()
	fehler := &service.SperrgrundFehler{Kern: service.SperreAmLeser(service.Sperre("Manuelle Sperre")), Grund: grund}
	(&Tueren{Basis: basis}).EingabeVerarbeiten(&sperrOmnibox{fehler: fehler})(w, scanAnfrage(schluessel))

	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), grund) {
		t.Errorf("Antwort %d %s, erwartet 403 mit dem Grund", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("der Grund liegt in der Ablage: %v", err)
	}
}
