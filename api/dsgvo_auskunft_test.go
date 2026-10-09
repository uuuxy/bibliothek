package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/db"

	"github.com/pashagolub/pgxmock/v5"
)

const dsgvoTestID = "11111111-1111-1111-1111-111111111111"

func dsgvoRequest(t *testing.T, mock pgxmock.PgxPoolIface) *httptest.ResponseRecorder {
	t.Helper()
	s := &Server{DB: &db.Database{Pool: mock}}
	req := httptest.NewRequest(http.MethodGet, "/api/schueler/"+dsgvoTestID+"/dsgvo-auskunft", nil)
	req.SetPathValue("id", dsgvoTestID)
	rec := httptest.NewRecorder()
	s.DsgvoAuskunftHandler()(rec, req)
	return rec
}

// expectStammdaten registriert die Stammdaten-Query mit einem vollständigen Schüler.
func expectStammdaten(mock pgxmock.PgxPoolIface) {
	geb := "2010-04-01"
	now := time.Now()
	mock.ExpectQuery(`SELECT id, COALESCE\(barcode_id, ''\) AS barcode_id, vorname, nachname`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "barcode_id", "vorname", "nachname", "klasse", "geburtsdatum",
			"abgaenger_jahr", "ist_gesperrt", "ist_abgaenger", "lusd_id",
			"strasse", "hausnummer", "plz", "ort", "eltern_email",
			"is_manually_blocked", "block_reason", "erstellt_am", "aktualisiert_am", "deleted_at",
			// Migration 137: die zweite Uhr der Karenz — der letzte abgeschlossene Vorgang.
			"schul_eintritt_am", "abgaenger_seit", "letzter_vorgang_am",
			"lusd_bestaetigt_am", "anonymized_at",
			// Migration 123: die Art des Lesers und ob eine Anmeldung auf ihn zeigt.
			"art", "hat_konto",
		}).AddRow(
			dsgvoTestID, "S-0042", "Max", "Muster", "07B", &geb,
			2029, false, false, (*string)(nil),
			"Reisstraße", "1", "61169", "Friedberg", "eltern@example.org",
			false, (*string)(nil), now, now, (*time.Time)(nil),
			(*string)(nil), (*time.Time)(nil), &now,
			&now, (*time.Time)(nil),
			"schueler", false,
		))
}

func TestDsgvoAuskunft_HappyPathLiefertAlleSektionen(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	expectStammdaten(mock)
	fotoZeit := time.Now().Add(-24 * time.Hour)
	mock.ExpectQuery(`SELECT aktualisiert_am FROM schueler_fotos`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"aktualisiert_am"}).AddRow(fotoZeit))
	mock.ExpectQuery(`FROM ausleihen a`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"gegenstand", "barcode", "ausgeliehen_am", "rueckgabe_frist", "rueckgabe_am", "ist_handapparat"}).
			AddRow("Mathe 7", "B-100", time.Now(), time.Now().Add(14*24*time.Hour), (*time.Time)(nil), false))
	mock.ExpectQuery(`FROM schadensfaelle`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"beschreibung", "betrag", "ist_bezahlt", "erstellt_am", "storniert_am", "stornierungsgrund"}).
			AddRow("Wasserschaden", "12.50", true, time.Now(), (*time.Time)(nil), (*string)(nil)))
	mock.ExpectQuery(`FROM vormerkungen v`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"titel", "status", "notiz", "erstellt_am"}).
			AddRow("Faust I", "offen", (*string)(nil), time.Now()))
	mock.ExpectQuery(`FROM schadensersatz_bescheide`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"referenznummer", "brief_datum", "frist_bis", "gesamtbetrag", "status"}).
			AddRow("5830 2026 1234 0001", time.Now(), time.Now().Add(28*24*time.Hour), "43.40", "offen"))
	mock.ExpectQuery(`FROM nachbuch_meldungen`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"rolle", "barcode", "ergebnis", "grund", "gescannt_am", "quittiert_am"}))
	mock.ExpectQuery(`FROM audit_log`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"tabelle", "aktion", "akteur", "timestamp", "kontext", "details", "gegenstand", "barcode"}).
			AddRow("ausleihen", "CHECKOUT", "USER", time.Now(), (*string)(nil), []byte(`{"exemplar_id":"e-1"}`), "Mathebuch 7", "B-500"))
	mock.ExpectQuery(`FROM audit_logs`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"aktion", "zeitstempel", "details"}).
			AddRow("RESTORE_STUDENT", time.Now(), []byte(`{"schueler_id":"`+dsgvoTestID+`"}`)))
	// Seit dem 24.09.2026: das Zugangskonto. Ein Schüler hat in der Regel keines.
	mock.ExpectQuery(`FROM benutzer\s+WHERE leser_id = \$1`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"id"}))
	// Seit dem 29.09.2026: frühere Zugangskonten über ihren Löscheintrag. Ein Schüler hat keine.
	mock.ExpectQuery(`FROM audit_log\s+WHERE tabelle = 'benutzer' AND aktion = 'DELETE'`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"id", "timestamp", "email", "rolle"}))
	mock.ExpectExec(`INSERT INTO audit_log`).
		WithArgs(dsgvoTestID, (*string)(nil), "SYSTEM").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	rec := dsgvoRequest(t, mock)
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}

	var resp DsgvoAuskunftResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Antwort kein valides JSON: %v", err)
	}
	if resp.Zugangskonto != nil {
		t.Errorf("ohne Konto muss zugangskonto null sein: %+v", resp.Zugangskonto)
	}
	if resp.Stammdaten.Nachname != "Muster" || !resp.Foto.Vorhanden ||
		len(resp.Ausleihen) != 1 || len(resp.Schadensfaelle) != 1 ||
		len(resp.Vormerkungen) != 1 || len(resp.AuditEintraege) != 1 ||
		len(resp.Verwaltung) != 1 {
		t.Errorf("Sektionen unvollständig: %+v", resp)
	}
	if len(resp.Verarbeitungsangaben.Zwecke) == 0 || resp.Verarbeitungsangaben.Rechtsgrundlage == "" {
		t.Errorf("Art.-15-Pflichtangaben fehlen: %+v", resp.Verarbeitungsangaben)
	}
	// Eine Quelle ohne Zeile steht als leere Liste in der Antwort: „keine", nicht „unbekannt".
	if !strings.Contains(rec.Body.String(), `"nachbuch_meldungen":[]`) {
		t.Errorf("die leere Liste der Nachbuch-Meldungen steht nicht als [] in der Antwort: %s", rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unerfüllte Erwartungen: %s", err)
	}
}

func TestDsgvoAuskunft_UnbekannterSchuelerIst404(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	mock.ExpectQuery(`SELECT id, COALESCE\(barcode_id, ''\) AS barcode_id, vorname`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"id"})) // keine Zeile

	rec := dsgvoRequest(t, mock)
	if rec.Code != http.StatusNotFound {
		t.Errorf("erwartet 404, bekam %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDsgvoAuskunft_AuditFehlerVerhindertAuskunftNicht(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	expectStammdaten(mock)
	mock.ExpectQuery(`SELECT aktualisiert_am FROM schueler_fotos`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"aktualisiert_am"})) // kein Foto
	for _, frag := range []string{`FROM ausleihen a`, `FROM schadensfaelle`, `FROM vormerkungen v`, `FROM schadensersatz_bescheide`, `FROM nachbuch_meldungen`, `FROM audit_log`, `FROM audit_logs`, `FROM benutzer\s+WHERE leser_id`,
		`FROM audit_log\s+WHERE tabelle = 'benutzer' AND aktion = 'DELETE'`} {
		mock.ExpectQuery(frag).WithArgs(dsgvoTestID).
			WillReturnRows(pgxmock.NewRows([]string{"x"}))
	}
	mock.ExpectExec(`INSERT INTO audit_log`).
		WithArgs(dsgvoTestID, (*string)(nil), "SYSTEM").
		WillReturnError(errors.New("audit kaputt"))

	rec := dsgvoRequest(t, mock)
	if rec.Code != http.StatusOK {
		t.Errorf("Audit-Fehler darf die Auskunft nicht blockieren: %d %s", rec.Code, rec.Body.String())
	}
}

// Die Speicherdauer-Angabe nennt die EINGESTELLTE Karenzzeit, keine feste Zahl
// (Rasterdurchgang 02.09.2026: „Altfälle nach 360 Tagen" stand noch im Text, der Job
// rechnete längst mit abgaenger_karenz_tage).
func TestDsgvoVerarbeitungsangaben_KarenzAusEinstellung(t *testing.T) {
	va := dsgvoVerarbeitungsangaben(90, 730, 5, 24)
	if !strings.Contains(va.Speicherdauer, "Karenzzeit von 5 Tagen") {
		t.Errorf("Speicherdauer nennt die Karenz nicht: %q", va.Speicherdauer)
	}
	if strings.Contains(va.Speicherdauer, "360") {
		t.Errorf("Speicherdauer trägt noch die alte feste Frist: %q", va.Speicherdauer)
	}
	if va := dsgvoVerarbeitungsangaben(90, 730, 0, 24); !strings.Contains(va.Speicherdauer, "sofort nach dem letzten Vorgang") {
		t.Errorf("Karenz 0 muss sofort heißen: %q", va.Speicherdauer)
	}
}

// Die Herkunft nennt jeden Weg, auf dem Stammdaten in die Leserdatei kommen — auch die
// Übernahme aus dem bisherigen Bibliotheksprogramm (internal/altsoftware/schreiber_personen.go
// legt Schüler und Lehrkräfte an). Bis zum 24.09.2026 fehlte sie in der Auskunft der Schüler.
func TestDsgvoHerkunft_NenntDieUebernahme(t *testing.T) {
	for art, va := range map[string]DsgvoVerarbeitungsangaben{
		"schueler":  dsgvoVerarbeitungsangaben(90, 730, 90, 24),
		"lehrkraft": dsgvoVerarbeitungsangabenKollegium(dsgvoFristWerte{90, 730, 90, 24, 365}),
	} {
		if !strings.Contains(va.Herkunft, "Übernahme aus dem bisherigen Bibliotheksprogramm") {
			t.Errorf("%s: Herkunft nennt die Übernahme nicht: %q", art, va.Herkunft)
		}
	}
}
