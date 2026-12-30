package db

import (
	"bytes"
	"context"
	"errors"
	"log"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pkg/logger"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v6"
)

func TestVerbinde_Erfolg(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL nicht gesetzt")
	}

	ctx := context.Background()
	db, err := Verbinde(ctx, dsn)
	if err != nil {
		t.Fatalf("Erwartete erfolgreiche Verbindung, erhielt Fehler: %v", err)
	}
	defer db.Close()

	if db == nil || db.Pool == nil {
		t.Fatal("Erwartete initialisierte Datenbank")
	}
}

// Mit JIT übersetzt PostgreSQL eine Suche mit vielen Wörtern länger, als sie läuft.
func TestVerbinde_OhneJIT(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL nicht gesetzt")
	}

	ctx := context.Background()
	db, err := Verbinde(ctx, dsn)
	if err != nil {
		t.Fatalf("Verbinde: %v", err)
	}
	defer db.Close()

	var jit string
	if err := db.Pool.QueryRow(ctx, "SHOW jit").Scan(&jit); err != nil {
		t.Fatalf("SHOW jit: %v", err)
	}
	if jit != "off" {
		t.Errorf("jit = %q, erwartet \"off\"", jit)
	}
}

func TestVerbinde_UnlesbareAdresse(t *testing.T) {
	ctx := context.Background()

	_, err := Verbinde(ctx, "postgres://user@localhost:invalid_port/db")
	if err == nil {
		t.Fatal("Erwartete Fehler beim Parsen der DSN, erhielt keinen")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("Unerwartete Fehlermeldung: %v", err)
	}
}

func TestVerbinde_PingScheitert(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := Verbinde(ctx, "postgres://user:pass@127.0.0.1:1/nonexistentdb?connect_timeout=1")
	if err == nil {
		t.Fatal("Erwartete Fehler beim Ping, erhielt keinen")
	}
	if !strings.Contains(err.Error(), "failed to ping database") {
		t.Errorf("Unerwartete Fehlermeldung: %v", err)
	}
}

func TestVerbindung_Close(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}

	db := &Verbindung{Pool: mock}
	db.Close()

	dbNil := &Verbindung{Pool: nil}
	dbNil.Close()
}

func TestVerwerfe(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()

	// 1. Das Zurückrollen gelingt.
	mock.ExpectBegin()
	mock.ExpectRollback()

	tx1, err := mock.Begin(ctx)
	if err != nil {
		t.Fatalf("failed to begin tx: %v", err)
	}
	Verwerfe(ctx, tx1)

	// 2. Die Transaktion ist schon abgeschlossen (ErrTxClosed): kein Eintrag im Log.
	mock.ExpectBegin()
	mock.ExpectRollback().WillReturnError(pgx.ErrTxClosed)

	tx2, err := mock.Begin(ctx)
	if err != nil {
		t.Fatalf("failed to begin tx: %v", err)
	}

	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr) // Reset logger

	Verwerfe(ctx, tx2)

	if buf.Len() > 0 {
		t.Errorf("erwartete keine Log-Ausgabe für ErrTxClosed, erhielt: %s", buf.String())
	}
	buf.Reset()

	// 3. Ein anderer Fehler beim Zurückrollen steht im Log.
	mock.ExpectBegin()
	testErr := errors.New("some unexpected error")
	mock.ExpectRollback().WillReturnError(testErr)

	tx3, err := mock.Begin(ctx)
	if err != nil {
		t.Fatalf("failed to begin tx: %v", err)
	}

	Verwerfe(ctx, tx3)

	if !strings.Contains(buf.String(), "db: transaction rollback failed") {
		t.Errorf("erwartete Log-Ausgabe für unerwarteten Fehler, erhielt: %s", buf.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

// Lädt jemand die Seite neu, während eine Abfrage läuft, schließt pgx die Verbindung, und das
// Zurückrollen nennt nur „conn closed“. Ohne den Abbruch als Ursache stünde die Zeile als Fehler des
// Servers im Log und in der Alarm-Mail.
func TestVerwerfe_AbbruchIstKeinFehler(t *testing.T) {
	pool := pgTestPool(t)
	ctx, brichAb := context.WithCancel(context.Background())
	defer brichAb()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	time.AfterFunc(50*time.Millisecond, brichAb)
	if _, err := tx.Exec(ctx, "SELECT pg_sleep(5)"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Abfrage endet mit %v, erwartet den Abbruch", err)
	}

	var protokoll bytes.Buffer
	stand := logger.NewFehlerstand()
	vorher := slog.Default()
	slog.SetDefault(slog.New(stand.SchalteVor(slog.NewTextHandler(&protokoll, nil))))
	t.Cleanup(func() { slog.SetDefault(vorher) })
	Verwerfe(ctx, tx)

	if zeile := protokoll.String(); !strings.Contains(zeile, "level=WARN") || !strings.Contains(zeile, "conn closed") {
		t.Errorf("Log = %q, erwartet eine Warnung mit „conn closed“", zeile)
	}
	if gruppen := stand.Gruppen(time.Now()); len(gruppen) != 0 {
		t.Errorf("Fehlerstand = %+v, erwartet keinen Eintrag", gruppen)
	}
}
