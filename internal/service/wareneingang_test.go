package service

import (
	"testing"

	"bibliothek/internal/repository"

	"github.com/google/go-cmp/cmp"
	"github.com/pashagolub/pgxmock/v6"
)

// Der UPDATE…RETURNING-Kern von BucheWareneingang (Regex für pgxmock).
const wareneingangAbfrage = `UPDATE buecher_exemplare e\s+SET ist_ausleihbar = true, zustand_notiz = '', bestellstatus = NULL\s+FROM buecher_titel t\s+WHERE e\.titel_id = t\.id\s+AND e\.ist_ausleihbar = false\s+(?:--[^\n]*\s+)*AND e\.bestellstatus IS NOT NULL\s+AND e\.ist_ausgesondert = false\s+AND e\.id = ANY\(\$1\)\s+RETURNING e\.id, e\.titel_id, e\.barcode_id, t\.titel, coalesce\(t\.autor, ''\) AS autor`

func TestBucheWareneingang_NenntEingebuchteUndOffeneEtiketten(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	defer mock.Close()

	ids := []string{"ex-1", "ex-2"}

	mock.ExpectBegin()
	mock.ExpectQuery(wareneingangAbfrage).
		WithArgs(ids).
		WillReturnRows(pgxmock.NewRows([]string{"id", "titel_id", "barcode_id", "titel", "autor"}).
			AddRow("ex-1", "t-1", "B-100", "Faust", "Goethe").
			AddRow("ex-2", "t-2", "B-101", "Die Verwandlung", "Kafka"))
	// Niemand wartet auf die Titel: Beide Exemplare gehören ins Regal.
	for _, titel := range []string{"t-1", "t-2"} {
		mock.ExpectQuery(`SELECT EXISTS`).WithArgs(titel).WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(false))
	}
	// Vor dem Festschreiben: Scheitert das Lesen, ist auch nichts eingebucht.
	mock.ExpectQuery(`SELECT e\.barcode_id, t\.titel, coalesce\(t\.autor, ''\)\s+FROM buecher_exemplare e`).
		WithArgs(ids).
		WillReturnRows(pgxmock.NewRows([]string{"barcode_id", "titel", "autor"}).
			AddRow("B-101", "Die Verwandlung", "Kafka").
			AddRow("B-090", "Nathan der Weise", "Lessing"))
	mock.ExpectCommit()

	// Audit-Log-Insert (Anzahl = 2)
	mock.ExpectExec(`INSERT INTO audit_logs`).
		WithArgs(pgxmock.AnyArg(), "BULK_RECEIVE_ITEMS", pgxmock.AnyArg(), pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	ergebnis, err := BucheWareneingang(t.Context(), mock, repository.NewProtokollAbfragen(mock), WareneingangAngaben{
		ExemplarIDs:  ids,
		BearbeiterID: "admin-1",
	})
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	soll := WareneingangErgebnis{
		Eingebucht: []EingebuchtesExemplar{
			{BarcodeID: "B-100", Titel: "Faust", Autor: "Goethe"},
			{BarcodeID: "B-101", Titel: "Die Verwandlung", Autor: "Kafka"},
		},
		EtikettenOffen: []EingebuchtesExemplar{
			{BarcodeID: "B-101", Titel: "Die Verwandlung", Autor: "Kafka"},
			{BarcodeID: "B-090", Titel: "Nathan der Weise", Autor: "Lessing"},
		},
	}
	if diff := cmp.Diff(soll, ergebnis); diff != "" {
		t.Errorf("BucheWareneingang weicht ab (-erwartet +geliefert):\n%s", diff)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("offene Erwartungen: %v", err)
	}
}

func TestBucheWareneingang_OhnePassendeExemplareEinFehler(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	defer mock.Close()

	ids := []string{"bereits-freigegeben"}

	mock.ExpectBegin()
	mock.ExpectQuery(wareneingangAbfrage).
		WithArgs(ids).
		WillReturnRows(pgxmock.NewRows([]string{"id", "titel_id", "barcode_id", "titel", "autor"}))
	mock.ExpectRollback()

	ergebnis, err := BucheWareneingang(t.Context(), mock, repository.NewProtokollAbfragen(mock), WareneingangAngaben{
		ExemplarIDs:  ids,
		BearbeiterID: "admin-1",
	})
	if err == nil {
		t.Fatalf("BucheWareneingang(…) = %+v, erwartet Fehler bei leerem Ergebnis", ergebnis)
	}
	// Der Handler mappt exakt diese Meldung auf 404 — Wortlaut ist Vertrag.
	if err.Error() != "keine zu aktualisierenden Exemplare gefunden (bereits freigegeben?)" {
		t.Errorf("unerwartete Fehlermeldung: %q", err.Error())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("offene Erwartungen: %v", err)
	}
}
