package repository

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v6"
)

func TestAendereTitel(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock.NewPool: %v", err)
	}
	defer mock.Close()

	abfragen := NewTitelAbfragen(mock)
	ctx := context.Background()

	eintrag := KatalogTitel{
		ISBN:                    "123",
		Titel:                   "Title",
		Autor:                   "Author",
		CoverURL:                "URL",
		Fach:                    "Math",
		Zweig:                   "A",
		Bestand:                 10,
		ZuletztGezaehlt:         nil, // handle date logic if needed
		Medientyp:               "Buch",
		ErweiterteEigenschaften: map[string]any{"key": "value"},
		JahrgangVon:             5,
		JahrgangBis:             6,
		Untertitel:              "Subtitle",
		Verlag:                  "Publisher",
		Erscheinungsjahr:        2023,
		Signatur:                "SIG-123",
	}

	// Die Anweisung, wie AendereTitel sie absetzt; die Felder der Maske stehen als letzter Parameter.
	aenderAbfrage := regexp.QuoteMeta(sqlTitelAendern)
	felder := alleTitelFelder()
	// Danach läuft gleicheBestandAb.

	t.Run("success", func(t *testing.T) {
		erwarteFachBekannt(mock, eintrag.Fach) // läuft auf dem Pool, vor der Tx
		mock.ExpectBegin()
		erwarteTitelstand(mock, eintrag.ISBN, eintrag.Autor)
		mock.ExpectExec(aenderAbfrage).
			WithArgs(
				eintrag.ISBN, eintrag.Titel, eintrag.Autor, eintrag.CoverURL, eintrag.Fach, eintrag.Zweig, eintrag.ZuletztGezaehlt, eintrag.Medientyp, eintrag.ErweiterteEigenschaften, eintrag.JahrgangVon, eintrag.JahrgangBis, eintrag.Untertitel, eintrag.Verlag, eintrag.Erscheinungsjahr, "book-123", eintrag.Signatur, eintrag.IstLernmittel, eintrag.Auflage, eintrag.Listenpreis, eintrag.Mehrjahresband, felder, eintrag.Reihe, eintrag.Sprache,
			).
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))

		// gleicheBestandAb query (in der Tx)
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM buecher_exemplare e WHERE e.titel_id = \$1 AND e.ist_ausgesondert = false AND e.bestellstatus IS NULL`).
			WithArgs("book-123").
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(10))
		mock.ExpectCommit()

		err := abfragen.AendereTitel(ctx, "book-123", eintrag, felder, &Bestandsangabe{Soll: eintrag.Bestand}, nil)
		if err != nil {
			t.Fatalf("abfragen.AendereTitel: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		erwarteFachBekannt(mock, eintrag.Fach)
		mock.ExpectBegin()
		mock.ExpectQuery(sqlTitelstandMuster).
			WithArgs("book-123").
			WillReturnError(pgx.ErrNoRows)
		mock.ExpectRollback()

		err := abfragen.AendereTitel(ctx, "book-123", eintrag, felder, &Bestandsangabe{Soll: eintrag.Bestand}, nil)
		if !errors.Is(err, ErrTitelNichtGefunden) {
			t.Errorf("abfragen.AendereTitel: Fehler %v, erwartet %v", err, ErrTitelNichtGefunden)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("db error", func(t *testing.T) {
		erwarteFachBekannt(mock, eintrag.Fach)
		mock.ExpectBegin()
		erwarteTitelstand(mock, eintrag.ISBN, eintrag.Autor)
		mock.ExpectExec(aenderAbfrage).
			WithArgs(
				eintrag.ISBN, eintrag.Titel, eintrag.Autor, eintrag.CoverURL, eintrag.Fach, eintrag.Zweig, eintrag.ZuletztGezaehlt, eintrag.Medientyp, eintrag.ErweiterteEigenschaften, eintrag.JahrgangVon, eintrag.JahrgangBis, eintrag.Untertitel, eintrag.Verlag, eintrag.Erscheinungsjahr, "book-123", eintrag.Signatur, eintrag.IstLernmittel, eintrag.Auflage, eintrag.Listenpreis, eintrag.Mehrjahresband, felder, eintrag.Reihe, eintrag.Sprache,
			).
			WillReturnError(fmt.Errorf("db connection failed"))
		mock.ExpectRollback()

		err := abfragen.AendereTitel(ctx, "book-123", eintrag, felder, &Bestandsangabe{Soll: eintrag.Bestand}, nil)
		if err == nil || !strings.Contains(err.Error(), "buch konnte nicht aktualisiert werden") {
			t.Errorf("abfragen.AendereTitel: Fehler %v, erwartet einen mit %q", err, "buch konnte nicht aktualisiert werden")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	// Ein Fehlschlag beim Abgleich des Bestands geht zurück (stünde er nur im Log, gälte ein Titel mit
	// falschem Bestand als gespeichert). Die Änderung des Titels rollt mit zurück.
	t.Run("sync-fehler wird zurückgegeben und rollt zurück", func(t *testing.T) {
		erwarteFachBekannt(mock, eintrag.Fach)
		mock.ExpectBegin()
		erwarteTitelstand(mock, eintrag.ISBN, eintrag.Autor)
		mock.ExpectExec(aenderAbfrage).
			WithArgs(
				eintrag.ISBN, eintrag.Titel, eintrag.Autor, eintrag.CoverURL, eintrag.Fach, eintrag.Zweig, eintrag.ZuletztGezaehlt, eintrag.Medientyp, eintrag.ErweiterteEigenschaften, eintrag.JahrgangVon, eintrag.JahrgangBis, eintrag.Untertitel, eintrag.Verlag, eintrag.Erscheinungsjahr, "book-123", eintrag.Signatur, eintrag.IstLernmittel, eintrag.Auflage, eintrag.Listenpreis, eintrag.Mehrjahresband, felder, eintrag.Reihe, eintrag.Sprache,
			).
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM buecher_exemplare`).
			WithArgs("book-123").
			WillReturnError(fmt.Errorf("bestand nicht lesbar"))
		mock.ExpectRollback()

		err := abfragen.AendereTitel(ctx, "book-123", eintrag, felder, &Bestandsangabe{Soll: eintrag.Bestand}, nil)
		if err == nil || !strings.Contains(err.Error(), "exemplare konnten nicht synchronisiert werden") {
			t.Errorf("abfragen.AendereTitel: Fehler %v, erwartet einen mit %q", err, "exemplare konnten nicht synchronisiert werden")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})
}

func TestGleicheBestandAb(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock.NewPool: %v", err)
	}
	defer mock.Close()

	abfragen := NewTitelAbfragen(mock)
	ctx := context.Background()

	t.Run("increase stock", func(t *testing.T) {
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM buecher_exemplare e WHERE e.titel_id = \$1 AND e.ist_ausgesondert = false AND e.bestellstatus IS NULL`).
			WithArgs("book-123").
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(2))

		codes := erwarteBarcodeVergabe(mock, 3) // 5 - 2 = 3
		mock.ExpectExec(`INSERT INTO buecher_exemplare`).
			WithArgs("book-123", codes).
			WillReturnResult(pgxmock.NewResult("INSERT", 3))

		err := abfragen.gleicheBestandAb(ctx, mock, "book-123", 5, "")
		if err != nil {
			t.Fatalf("abfragen.gleicheBestandAb: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("decrease stock - only unused", func(t *testing.T) {
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM buecher_exemplare e WHERE e.titel_id = \$1 AND e.ist_ausgesondert = false AND e.bestellstatus IS NULL`).
			WithArgs("book-123").
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(5))

		erwarteSperreDerExemplare(mock, "book-123")
		// Zwei ungenutzte aussondern.
		mock.ExpectQuery(`UPDATE buecher_exemplare SET ist_ausgesondert = true`).
			WithArgs("book-123", 2).
			WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow("ex-1").AddRow("ex-2"))
		erwarteAussonderungsSpur(mock, "ex-1", "ex-2")

		err := abfragen.gleicheBestandAb(ctx, mock, "book-123", 3, "bearbeiter-1")
		if err != nil {
			t.Fatalf("abfragen.gleicheBestandAb: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("decrease stock - lehnt verliehene ab", func(t *testing.T) {
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM buecher_exemplare e WHERE e.titel_id = \$1 AND e.ist_ausgesondert = false AND e.bestellstatus IS NULL`).
			WithArgs("book-123").
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(5))

		erwarteSperreDerExemplare(mock, "book-123")
		// Zwei ungenutzte aussondern, aber nur eines gefunden: Die übrigen vier sind verliehen.
		mock.ExpectQuery(`UPDATE buecher_exemplare SET ist_ausgesondert = true`).
			WithArgs("book-123", 2).
			WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow("ex-1"))

		err := abfragen.gleicheBestandAb(ctx, mock, "book-123", 3, "bearbeiter-1")
		var verliehen *BestandVerliehen
		if !errors.As(err, &verliehen) || verliehen.Verliehen != 4 || verliehen.Moeglich != 1 {
			t.Fatalf("abfragen.gleicheBestandAb: Fehler %v, erwartet BestandVerliehen{Verliehen: 4, Moeglich: 1}", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("decrease stock - ohne Bearbeiter abgelehnt", func(t *testing.T) {
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM buecher_exemplare e WHERE e.titel_id = \$1 AND e.ist_ausgesondert = false AND e.bestellstatus IS NULL`).
			WithArgs("book-123").
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(5))

		err := abfragen.gleicheBestandAb(ctx, mock, "book-123", 3, "")
		if !errors.Is(err, ErrAussonderungOhneBearbeiter) {
			t.Errorf("abfragen.gleicheBestandAb: Fehler %v, erwartet %v", err, ErrAussonderungOhneBearbeiter)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("no change in stock", func(t *testing.T) {
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM buecher_exemplare e WHERE e.titel_id = \$1 AND e.ist_ausgesondert = false AND e.bestellstatus IS NULL`).
			WithArgs("book-123").
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(5))

		err := abfragen.gleicheBestandAb(ctx, mock, "book-123", 5, "")
		if err != nil {
			t.Fatalf("abfragen.gleicheBestandAb: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})
}

// erwarteSperreDerExemplare erwartet die Sperre der Exemplare des Titels vor dem Aussondern.
func erwarteSperreDerExemplare(mock pgxmock.PgxPoolIface, titelID string) {
	mock.ExpectExec(`SELECT e.id FROM buecher_exemplare e`).
		WithArgs([]string{titelID}).
		WillReturnResult(pgxmock.NewResult("SELECT", 5))
}

// erwarteAussonderungsSpur erwartet den Protokolleintrag für die genannten Exemplare.
func erwarteAussonderungsSpur(mock pgxmock.PgxPoolIface, exemplarIDs ...string) {
	mock.ExpectExec(`INSERT INTO audit_log`).
		WithArgs(exemplarIDs, "bearbeiter-1", AussonderungsWegBestandskorrektur, ProtokollAktionAusgesondert, "{}").
		WillReturnResult(pgxmock.NewResult("INSERT", int64(len(exemplarIDs))))
}

// Der Satz der Ablehnung stimmt in Zahl und Fall: ein Exemplar, kein freies.
func TestBestandVerliehen_Meldung(t *testing.T) {
	for _, f := range []struct {
		verliehen, moeglich int
		soll                string
	}{
		{2, 1, "Nichts gespeichert: 2 Exemplare sind verliehen, der Bestand sinkt höchstens um 1. Verliehene Exemplare erst zurücknehmen."},
		{1, 0, "Nichts gespeichert: 1 Exemplar ist verliehen, der Bestand kann nicht sinken. Verliehene Exemplare erst zurücknehmen."},
		{3, 0, "Nichts gespeichert: 3 Exemplare sind verliehen, der Bestand kann nicht sinken. Verliehene Exemplare erst zurücknehmen."},
	} {
		if ist := (&BestandVerliehen{Verliehen: f.verliehen, Moeglich: f.moeglich}).Meldung(); ist != f.soll {
			t.Errorf("Meldung(%d, %d) = %q, erwartet %q", f.verliehen, f.moeglich, ist, f.soll)
		}
	}
}
