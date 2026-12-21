package leser

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/repository"
)

// Entsteht das Konto nicht, geht die Zeile zum 500 mit der Alarm-Mail hinaus. Sie nennt die
// Ursache, nicht die Adresse (docs/STIL.md, Abschnitt 11).
func TestAntworteAufKontoFehler_AdresseBleibtAusDemLog(t *testing.T) {
	protokoll := leseLogMit(t)
	rec := httptest.NewRecorder()
	antworteAufKontoFehler(rec, repository.ErrKontoNichtEntstanden, "eva.muster@schule.invalid")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Status %d, erwartet 500", rec.Code)
	}
	if strings.Contains(protokoll.String(), "eva.muster") {
		t.Errorf("Adresse im Log: %s", protokoll.String())
	}
	if !strings.Contains(protokoll.String(), repository.ErrKontoNichtEntstanden.Error()) {
		t.Errorf("Ursache fehlt im Log: %s", protokoll.String())
	}
}
