package leser

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auskunft"
	"bibliothek/internal/db"

	"github.com/pashagolub/pgxmock/v6"
)

const dsgvoTestID = "11111111-1111-1111-1111-111111111111"

func dsgvoAnfrage(t *testing.T, mock pgxmock.PgxPoolIface) *httptest.ResponseRecorder {
	t.Helper()
	s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}
	req := httptest.NewRequest(http.MethodGet, "/api/schueler/"+dsgvoTestID+"/dsgvo-auskunft", nil)
	req.SetPathValue("id", dsgvoTestID)
	rec := httptest.NewRecorder()
	s.DSGVOAuskunft()(rec, req)
	return rec
}

// erwarteStammdaten registriert die Abfrage der Stammdaten mit einem vollständigen Schüler.
func erwarteStammdaten(mock pgxmock.PgxPoolIface) {
	geb := "2010-04-01"
	now := time.Now()
	mock.ExpectQuery(`SELECT id, COALESCE\(barcode_id, ''\) AS barcode_id, vorname, nachname`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "barcode_id", "vorname", "nachname", "klasse", "geburtsdatum",
			"abgaenger_jahr", "ist_gesperrt", "ist_abgaenger", "lusd_id",
			"strasse", "hausnummer", "plz", "ort", "eltern_email", "telefon", "bemerkung", "altdaten",
			"is_manually_blocked", "block_reason", "erstellt_am", "aktualisiert_am", "deleted_at",
			// Migration 137: die zweite Uhr der Karenz — der letzte abgeschlossene Vorgang.
			"schul_eintritt_am", "abgaenger_seit", "letzter_vorgang_am",
			"lusd_bestaetigt_am", "anonymized_at",
			// Migration 123: die Art des Lesers und ob eine Anmeldung auf ihn zeigt.
			"art", "hat_konto",
			// Migration 197: die Tage, an denen ein Paar mit „Nicht doppelt“ beantwortet wurde.
			"nicht_doppelt_am",
		}).AddRow(
			dsgvoTestID, "S-0042", "Max", "Muster", "07B", &geb,
			2029, false, false, (*string)(nil),
			"Reisstraße", "1", "61169", "Friedberg", "eltern@example.org", "06000 1234", "Leiht sich den Laptop der Klasse", []byte(`[{"Leser":[{"Geschlecht":"1"}]}]`),
			false, (*string)(nil), now, now, (*time.Time)(nil),
			(*string)(nil), (*time.Time)(nil), &now,
			&now, (*time.Time)(nil),
			"schueler", false,
			[]time.Time{now},
		))
}

func TestDSGVOAuskunft_HappyPathLiefertAlleSektionen(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	erwarteStammdaten(mock)
	fotoZeit := time.Now().Add(-24 * time.Hour)
	mock.ExpectQuery(`SELECT aktualisiert_am FROM schueler_fotos`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"aktualisiert_am"}).AddRow(fotoZeit))
	mock.ExpectQuery(`FROM ausleihen a`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"gegenstand", "barcode", "ausgeliehen_am", "rueckgabe_frist", "rueckgabe_am", "ist_fremdrueckgabe", "ist_handapparat",
			"verlaengerungen", "mahnstufe", "letztes_mahndatum", "gesucht_seit", "gesucht_grund"}).
			AddRow("Mathe 7", "B-100", time.Now(), time.Now().Add(14*24*time.Hour), (*time.Time)(nil), false, false,
				0, 0, (*time.Time)(nil), (*time.Time)(nil), (*string)(nil)))
	mock.ExpectQuery(`FROM schadensfaelle`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"gegenstand", "barcode", "art", "beschreibung", "betrag", "ist_bezahlt", "erstellt_am", "storniert_am", "stornierungsgrund"}).
			AddRow("Mathe 7", "B-100", "beschaedigt", "Wasserschaden", "12.50", true, time.Now(), (*time.Time)(nil), (*string)(nil)))
	mock.ExpectQuery(`FROM vormerkungen v`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"titel", "status", "notiz", "erstellt_am", "bereitgestellt_bis"}).
			AddRow("Faust I", "offen", (*string)(nil), time.Now(), (*time.Time)(nil)))
	mock.ExpectQuery(`FROM schadensersatz_bescheide`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"referenznummer", "empfaenger_snapshot", "brief_datum", "frist_bis", "gesamtbetrag", "status",
			"uebergeben_am", "rueckgabe_nach_uebergabe", "erledigt_am", "letzter_druck_am"}).
			AddRow("4711 2026 1234 0001", []byte(`{"name":"Erika Beispiel"}`), time.Now(), time.Now().Add(28*24*time.Hour), "43.40", "offen",
				(*time.Time)(nil), false, (*time.Time)(nil), (*time.Time)(nil)))
	mock.ExpectQuery(`FROM nachbuch_meldungen`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"rolle", "ausweis", "barcode", "ergebnis", "grund", "gescannt_am", "quittiert_am"}))
	mock.ExpectQuery(`FROM audit_log`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"tabelle", "aktion", "akteur", "timestamp", "kontext", "details", "gegenstand", "barcode"}).
			AddRow("ausleihen", "CHECKOUT", "USER", time.Now(), (*string)(nil), []byte(`{"exemplar_id":"e-1"}`), "Mathebuch 7", "B-500"))
	mock.ExpectQuery(`FROM audit_logs`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"aktion", "zeitstempel", "details", "gegenstand", "barcode"}).
			AddRow("RESTORE_STUDENT", time.Now(), []byte(`{"schueler_id":"`+dsgvoTestID+`"}`), "", ""))
	// Das Zugangskonto. Ein Schüler hat in der Regel keines.
	mock.ExpectQuery(`FROM benutzer\s+WHERE leser_id = \$1`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"id"}))
	// Frühere Zugangskonten über ihren Löscheintrag. Ein Schüler hat keine.
	mock.ExpectQuery(`FROM audit_log\s+WHERE tabelle = 'benutzer' AND aktion = 'DELETE'`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"id", "timestamp", "email", "rolle"}))
	mock.ExpectExec(`INSERT INTO audit_log`).
		WithArgs(dsgvoTestID, (*string)(nil), "SYSTEM").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	rec := dsgvoAnfrage(t, mock)
	if rec.Code != http.StatusOK {
		t.Fatalf("rec.Code = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}

	var resp auskunft.Antwort
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Antwort kein valides JSON: %v", err)
	}
	if resp.Zugangskonto != nil {
		t.Errorf("ohne Konto muss zugangskonto null sein: %+v", resp.Zugangskonto)
	}
	if resp.Stammdaten.Nachname != "Muster" || !resp.Foto.Vorhanden ||
		len(resp.Ausleihen) != 1 || len(resp.Schadensfaelle) != 1 ||
		len(resp.Vormerkungen) != 1 || len(resp.ProtokollEintraege) != 1 ||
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

func TestDSGVOAuskunft_UnbekannterSchuelerIst404(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	mock.ExpectQuery(`SELECT id, COALESCE\(barcode_id, ''\) AS barcode_id, vorname`).
		WithArgs(dsgvoTestID).
		WillReturnRows(pgxmock.NewRows([]string{"id"})) // keine Zeile

	rec := dsgvoAnfrage(t, mock)
	if rec.Code != http.StatusNotFound {
		t.Errorf("rec.Code = %d, erwartet 404: %s", rec.Code, rec.Body.String())
	}
}

func TestDSGVOAuskunft_ProtokollFehlerVerhindertAuskunftNicht(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	erwarteStammdaten(mock)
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

	rec := dsgvoAnfrage(t, mock)
	if rec.Code != http.StatusOK {
		t.Errorf("Audit-Fehler darf die Auskunft nicht blockieren: %d %s", rec.Code, rec.Body.String())
	}
}

// Sind die Einstellungen nicht lesbar, nennt die Auskunft die Vorgaben, jede an ihrer Stelle:
// Lesehistorie der Bücherei 1 Tag, der Lernmittel 730 Tage, Karenz 90 Tage, Protokolle 24
// Monate, erledigte Anliegen 365 Tage.
func TestDSGVOFristen_OhneEinstellungenGeltenDieVorgaben(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()
	mock.ExpectQuery(`FROM system_einstellungen`).WillReturnError(errors.New("datenbank nicht erreichbar"))

	s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}
	soll := auskunft.FristWerte{LesehistorieTage: 1, LernmittelTage: 730, KarenzTage: 90, ProtokollMonate: 24, AnliegenTage: 365}
	if ist := s.dsgvoFristen(context.Background()); ist != soll {
		t.Errorf("Fristen ohne Einstellungen = %+v, erwartet die Vorgaben %+v", ist, soll)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("die Einstellungen wurden nicht gelesen: %s", err)
	}
}
