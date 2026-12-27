package theke

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/repository"

	"github.com/pashagolub/pgxmock/v6"
)

// Eine Antwort mit Serverfehler wird nicht abgelegt, sie gibt den Schlüssel frei: Die Wiederholung
// soll es neu versuchen. Alles darunter gilt als Antwort auf diesen Schlüssel. Die Grenze ist 500:
// Das ist der häufigste Serverfehler.
func TestLegeAntwortAb_GrenzeServerfehler(t *testing.T) {
	const schluessel = "5e1d0c8a-5b0e-4c55-9d0f-3a8b1c2d4e02"
	faelle := []struct {
		status   int
		erwartet func(mock pgxmock.PgxPoolIface)
	}{
		{http.StatusInternalServerError, func(mock pgxmock.PgxPoolIface) {
			mock.ExpectExec("DELETE FROM idempotency_keys").WithArgs(schluessel).
				WillReturnResult(pgxmock.NewResult("DELETE", 1))
		}},
		{499, func(mock pgxmock.PgxPoolIface) {
			mock.ExpectExec("UPDATE idempotency_keys SET response_data").
				WithArgs(schluessel, pgxmock.AnyArg(), 499).
				WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		}},
	}
	for _, f := range faelle {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatal(err)
		}
		f.erwartet(mock)
		s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}
		s.legeAntwortAb(context.Background(), schluessel, map[string]string{"error": "x"}, f.status)
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("Status %d: %v", f.status, err)
		}
		mock.Close()
	}
}

// Eine abgelegte Fehlerantwort kommt als Fehler zurück, auch bei genau 400; als gewöhnliche Antwort
// gelesen, stünde an der Theke eine leere Buchung statt der Meldung.
func TestAntworteAusAblage_FehlerantwortBleibtFehler(t *testing.T) {
	s := &Tueren{Basis: &tuer.Basis{}}
	w := httptest.NewRecorder()
	if !s.antworteAusAblage(w, &repository.IdempotenzAntwort{Status: http.StatusBadRequest, Daten: []byte(`{"error":"Nummer unlesbar"}`)}) {
		t.Fatal("die Antwort aus der Ablage gilt als unlesbar")
	}
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Nummer unlesbar") {
		t.Errorf("Status %d, Rumpf %s", w.Code, w.Body.String())
	}
}

// Die abgelegte Meldung kann sagen, für wen ein Buch bereitliegt. Die Wiederholung zeigt den Satz an
// der Theke; ins Log gehört der Name nicht (docs/STIL.md, Abschnitt 11).
func TestAntworteAusAblage_LogNenntDenWartendenNicht(t *testing.T) {
	var protokoll bytes.Buffer
	vorher := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&protokoll, nil)))
	t.Cleanup(func() { slog.SetDefault(vorher) })

	s := &Tueren{Basis: &tuer.Basis{}}
	w := httptest.NewRecorder()
	s.antworteAusAblage(w, &repository.IdempotenzAntwort{Status: http.StatusConflict,
		Daten: []byte(`{"error":"Achtung: dieses Exemplar ist noch für Mia Muster reserviert"}`)})

	if !strings.Contains(w.Body.String(), "Mia Muster") {
		t.Errorf("Antwort %s, erwartet die Meldung mit Namen", w.Body.String())
	}
	if !strings.Contains(protokoll.String(), `"status":409`) || strings.Contains(protokoll.String(), "Muster") {
		t.Errorf("Logzeile %q, erwartet eine zum Status 409 ohne den Namen", protokoll.String())
	}
}
