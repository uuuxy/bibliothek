package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/pashagolub/pgxmock/v6"
)

// Hier wird die Reihenfolge geprüft; pgxmock verlangt sie genau so, wie sie erwartet wird: Begin
// zuerst, dann jedes Lesen in der Transaktion, dann die beiden Befehle des Löschens, die ihre Spur
// über RETURNING liefern. Ein Lesen vor dem Begin lässt den Test rot werden, weil dann eine
// Abfrage vor dem erwarteten Begin ankommt.
func TestLoescheTitel(t *testing.T) {
	ctx := context.Background()
	ids := []string{"id-1", "id-2"}

	// Die Leser in der Transaktion, in ihrer Reihenfolge — den Erfolgs- und den
	// Nicht-gefunden-Fall unterscheidet erst der Titel-DELETE danach.
	erwarteLeser := func(mock pgxmock.PgxPoolIface, cover string) {
		mock.ExpectBegin()
		erwarteSperreDerAuflagen(mock)
		// Angaben und Exemplare der Titel vor den DELETEs: Daraus entstehen der Eintrag zum Titel mit
		// dem Bearbeiter und die Spur jedes Exemplars, über die die Theken-Auskunft es findet.
		mock.ExpectQuery(`FROM buecher_titel WHERE id = ANY`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"id", "titel", "autor", "isbn"}).
				AddRow("id-1", "Titel Eins", "", "").AddRow("id-2", "Titel Zwei", "", ""))
		mock.ExpectQuery(`FROM buecher_exemplare e`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "id", "barcode_id", "lmf_barcode", "war_im_bestand"}).
				AddRow("id-1", "ex-1", "BC-1", "", true))
		// Die verliehenen Exemplare der Titel: Ein unbestätigtes hielte seinen Titel fest.
		mock.ExpectQuery(`SELECT e\.titel_id::text, e\.id::text FROM buecher_exemplare e`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "id"}))
		// Vor dem Löschen gezählt: die Vormerkungen, deren Akte sich ändert.
		mock.ExpectQuery(`SELECT count\(\*\) FROM vormerkungen`).
			WithArgs(ids, pgxmock.AnyArg()).
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(0))
		erwarteAuflagenSperre(mock, ids)
		// Die drei Kinder des Titels über CASCADE: Vormerkungen, Reservierungen und Zuordnungen von
		// Klassensätzen.
		mock.ExpectQuery(`FROM vormerkungen v`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"id", "titel_id", "titel", "wer", "status", "seit", "schueler_id"}))
		mock.ExpectQuery(`FROM klassensatz_reservierungen r`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"id", "titel_id", "titel", "klasse", "status", "seit"}))
		mock.ExpectQuery(`FROM class_books c`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"id", "titel_id", "titel", "klasse"}))
		zeilen := pgxmock.NewRows([]string{"cover_url"})
		if cover != "" {
			zeilen.AddRow(cover)
		}
		mock.ExpectQuery(`SELECT t\.cover_url FROM buecher_titel t\s+WHERE t\.id = ANY\(\$1::uuid\[\]\) AND t\.cover_url LIKE '/uploads/%'`).
			WithArgs(ids).
			WillReturnRows(zeilen)
	}
	schadenSpalten := []string{"id", "exemplar_id", "barcode_id", "titel", "schuldner", "schueler_id", "betrag", "beschreibung", "seit"}
	ausleiheSpalten := []string{"id", "exemplar_id", "barcode_id", "titel", "entleiher", "schueler_id", "seit"}

	t.Run("empty ids", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		_, err = abfragen.LoescheTitel(ctx, TitelLoeschauftrag{BearbeiterID: "konto-1"})
		if err != nil {
			t.Fatalf("abfragen.LoescheTitel: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	// Scheitert das Löschen der Ausleihen, bleibt nichts stehen: kein Titel-DELETE,
	// keine Spur, Rollback. Ohne die Spur verschwände ein verliehenes Buch lautlos.
	t.Run("Ausleihen nicht löschbar", func(t *testing.T) {
		t.Chdir(t.TempDir()) // LoescheTitel legt sonst internal/repository/uploads/ an
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		erwarteLeser(mock, "")
		mock.ExpectQuery(`DELETE FROM schadensfaelle sf`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows(schadenSpalten))
		mock.ExpectQuery(`DELETE FROM ausleihen a`).
			WithArgs(ids).
			WillReturnError(fmt.Errorf("db error"))
		mock.ExpectRollback()

		_, err = abfragen.LoescheTitel(ctx, TitelLoeschauftrag{TitelIDs: ids, Grund: "AUSSORTIERT", BearbeiterID: "konto-1"})
		if err == nil || !strings.Contains(err.Error(), "ausleihen konnten nicht gelöscht werden") {
			t.Errorf("abfragen.LoescheTitel: Fehler %v, erwartet einen mit %q", err, "ausleihen konnten nicht gelöscht werden")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Chdir(t.TempDir()) // LoescheTitel legt sonst internal/repository/uploads/ an
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		erwarteLeser(mock, "/uploads/cover1.jpg")
		// Offene Forderungen und laufende Ausleihen kommen als Spur aus dem Befehl des Löschens selbst
		// (RETURNING): Eine unbezahlte Forderung ist Geld, das ein Schüler schuldet, und darf nicht
		// spurlos mit dem Titel verschwinden.
		mock.ExpectQuery(`DELETE FROM schadensfaelle sf`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows(schadenSpalten))
		mock.ExpectQuery(`DELETE FROM ausleihen a`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows(ausleiheSpalten))
		mock.ExpectQuery(`WITH weg AS`).
			WithArgs(ids, "AUSSORTIERT").
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(int64(2)))
		mock.ExpectExec(`DELETE FROM buecher_titel WHERE id = ANY\(\$1::uuid\[\]\)`).
			WithArgs(ids).
			WillReturnResult(pgxmock.NewResult("DELETE", 2))
		// Je Titel der Eintrag mit dem Bearbeiter, dahinter die Exemplare des Titels.
		for _, eintrag := range [][2]string{{"buecher_titel", "id-1"}, {"buecher_exemplare", "ex-1"}, {"buecher_titel", "id-2"}} {
			mock.ExpectExec(`INSERT INTO audit_log`).
				WithArgs(eintrag[0], "DELETE", eintrag[1], pgxmock.AnyArg(), "USER", pgxmock.AnyArg(), pgxmock.AnyArg()).
				WillReturnResult(pgxmock.NewResult("INSERT", 1))
		}
		mock.ExpectCommit()

		_, err = abfragen.LoescheTitel(ctx, TitelLoeschauftrag{TitelIDs: ids, Grund: "AUSSORTIERT", BearbeiterID: "konto-1"})
		if err != nil {
			t.Fatalf("abfragen.LoescheTitel: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("book not found", func(t *testing.T) {
		t.Chdir(t.TempDir()) // LoescheTitel legt sonst internal/repository/uploads/ an
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		erwarteLeser(mock, "/uploads/cover1.jpg")
		mock.ExpectQuery(`DELETE FROM schadensfaelle sf`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows(schadenSpalten))
		mock.ExpectQuery(`DELETE FROM ausleihen a`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows(ausleiheSpalten))
		mock.ExpectQuery(`WITH weg AS`).
			WithArgs(ids, "AUSSORTIERT").
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(int64(0)))
		mock.ExpectExec(`DELETE FROM buecher_titel`).
			WithArgs(ids).
			WillReturnResult(pgxmock.NewResult("DELETE", 0))
		mock.ExpectRollback()

		_, err = abfragen.LoescheTitel(ctx, TitelLoeschauftrag{TitelIDs: ids, Grund: "AUSSORTIERT", BearbeiterID: "konto-1"})
		if !errors.Is(err, ErrTitelNichtGefunden) {
			t.Errorf("abfragen.LoescheTitel: Fehler %v, erwartet %v", err, ErrTitelNichtGefunden)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})
}
