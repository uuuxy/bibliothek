package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v6"
)

const loescheVormerkungAbfrage = "DELETE FROM vormerkungen WHERE titel_id = \\$1 AND schueler_id = \\$2"

// erwarteSperreAbholfach: Vor dem Löschen sperrt LoescheErfuellteVormerkung das Exemplar im
// Abholfach (sperreAbholfach), wie jeder, der das Fach freigibt.
func erwarteSperreAbholfach(mock pgxmock.PgxPoolIface, titelID, schuelerID string) {
	mock.ExpectExec("SELECT FROM buecher_exemplare").WithArgs(titelID, schuelerID).
		WillReturnResult(pgxmock.NewResult("SELECT", 0))
}

// TestRegalfreigabe_AnderesExemplar deckt den "Geisterbuch"-Fall ab: Für den Schüler
// lag Exemplar A im Reservierungsfach, er nimmt aber Exemplar B (Freihand). Die
// erfüllte Vormerkung wird gelöscht und der Barcode von A als Regal-Hinweis gemeldet,
// damit A nicht unauffindbar im Fach liegen bleibt.
func TestRegalfreigabe_AnderesExemplar(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Mock-Pool: %v", err)
	}
	defer mock.Close()
	tx := beginneTx(t, mock)

	copyB := &repository.Exemplar{ID: "exB", TitelID: "titel1"}

	// Die gelöschte Vormerkung hatte Exemplar A bereitgestellt (nicht B).
	erwarteSperreAbholfach(mock, "titel1", "s1")
	mock.ExpectQuery(loescheVormerkungAbfrage).WithArgs("titel1", "s1").
		WillReturnRows(pgxmock.NewRows([]string{"bereitgestellt_exemplar_id"}).AddRow(strPtr("exA")))
	mock.ExpectQuery("SELECT barcode_id FROM buecher_exemplare").WithArgs("exA").
		WillReturnRows(pgxmock.NewRows([]string{"barcode_id"}).AddRow("BC-A-123"))
	// Niemand wartet auf den Titel: Das Exemplar gehört ins Regal, eine Bewegung.
	mock.ExpectQuery("v.status = 'wartend'").WithArgs("titel1").
		WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(false))
	jetzt := time.Now()
	mock.ExpectExec("UPDATE buecher_exemplare SET letzte_bewegung_am").WithArgs("exA", jetzt).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	resp := &AusleihErgebnis{}
	if err := entferneErfuellteVormerkung(context.Background(), tx, copyB, "s1", jetzt, resp); err != nil {
		t.Fatalf("entferneErfuellteVormerkung: %v", err)
	}

	if resp.RegalfreigabeBarcode != "BC-A-123" {
		t.Errorf("Regal-Hinweis = %q, erwartet 'BC-A-123'", resp.RegalfreigabeBarcode)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("offene Mock-Erwartungen: %v", err)
	}
}

// TestRegalfreigabe_SelbesExemplar: Nimmt der Schüler genau das reservierte Exemplar,
// gibt es keinen Regal-Hinweis (nichts liegt falsch).
func TestRegalfreigabe_SelbesExemplar(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Mock-Pool: %v", err)
	}
	defer mock.Close()
	tx := beginneTx(t, mock)

	copyA := &repository.Exemplar{ID: "exA", TitelID: "titel1"}

	erwarteSperreAbholfach(mock, "titel1", "s1")
	mock.ExpectQuery(loescheVormerkungAbfrage).WithArgs("titel1", "s1").
		WillReturnRows(pgxmock.NewRows([]string{"bereitgestellt_exemplar_id"}).AddRow(strPtr("exA")))
	// kein barcode-Lookup erwartet.

	resp := &AusleihErgebnis{}
	if err := entferneErfuellteVormerkung(context.Background(), tx, copyA, "s1", time.Now(), resp); err != nil {
		t.Fatalf("entferneErfuellteVormerkung: %v", err)
	}

	if resp.RegalfreigabeBarcode != "" {
		t.Errorf("resp.RegalfreigabeBarcode = %q, erwartet kein Regal-Hinweis", resp.RegalfreigabeBarcode)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("offene Mock-Erwartungen: %v", err)
	}
}

// TestRegalfreigabe_KeineVormerkung: Der Normalfall — keine Vormerkung vorhanden.
// Kein Fehler, kein Hinweis.
func TestRegalfreigabe_KeineVormerkung(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Mock-Pool: %v", err)
	}
	defer mock.Close()
	tx := beginneTx(t, mock)

	copyX := &repository.Exemplar{ID: "exX", TitelID: "titel9"}

	erwarteSperreAbholfach(mock, "titel9", "s1")
	mock.ExpectQuery(loescheVormerkungAbfrage).WithArgs("titel9", "s1").
		WillReturnError(pgx.ErrNoRows)

	resp := &AusleihErgebnis{}
	if err := entferneErfuellteVormerkung(context.Background(), tx, copyX, "s1", time.Now(), resp); err != nil {
		t.Fatalf("entferneErfuellteVormerkung: %v", err)
	}

	if resp.RegalfreigabeBarcode != "" {
		t.Errorf("resp.RegalfreigabeBarcode = %q, erwartet kein Hinweis", resp.RegalfreigabeBarcode)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("offene Mock-Erwartungen: %v", err)
	}
}

// Ein Fehler der Datenbank geht an den Rufer: Nach ihm ist die Transaktion abgebrochen, und die
// Ausleihe muss mit dem wahren Grund scheitern statt am nächsten Schritt. Gibt es nur das
// reservierte Exemplar nicht mehr, entfällt der Regal-Hinweis, und die Ausleihe läuft weiter.
func TestRegalfreigabe_FehlerGehtAnDenRufer(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Mock-Pool: %v", err)
	}
	defer mock.Close()
	tx := beginneTx(t, mock)
	exemplar := &repository.Exemplar{ID: "exB", TitelID: "titel1"}

	ursache := errors.New("verbindung abgebrochen")
	erwarteSperreAbholfach(mock, "titel1", "s1")
	mock.ExpectQuery(loescheVormerkungAbfrage).WithArgs("titel1", "s1").WillReturnError(ursache)
	if err := entferneErfuellteVormerkung(context.Background(), tx, exemplar, "s1", time.Now(), &AusleihErgebnis{}); !errors.Is(err, ursache) {
		t.Errorf("entferneErfuellteVormerkung bei Datenbankfehler = %v, erwartet %v", err, ursache)
	}

	erwarteSperreAbholfach(mock, "titel1", "s1")
	mock.ExpectQuery(loescheVormerkungAbfrage).WithArgs("titel1", "s1").
		WillReturnRows(pgxmock.NewRows([]string{"bereitgestellt_exemplar_id"}).AddRow(strPtr("exA")))
	mock.ExpectQuery("SELECT barcode_id FROM buecher_exemplare").WithArgs("exA").WillReturnError(pgx.ErrNoRows)
	resp := &AusleihErgebnis{}
	if err := entferneErfuellteVormerkung(context.Background(), tx, exemplar, "s1", time.Now(), resp); err != nil || resp.RegalfreigabeBarcode != "" {
		t.Errorf("entferneErfuellteVormerkung ohne reserviertes Exemplar = %v, Hinweis %q, erwartet nil und keinen", err, resp.RegalfreigabeBarcode)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("offene Erwartungen: %v", err)
	}
}
