package theke

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// pruefeFrist belegt die neue Frist auf die Sekunde: Die Verlängerung rechnet mit der Uhr
// des Servers statt mit CURRENT_TIMESTAMP, und der Test setzt sie fest. Mit einem Tag Toleranz
// gegen time.Now() sähe er weder das Tagesende noch den nächsten Schultag.
func pruefeFrist(t *testing.T, frist, soll time.Time) {
	t.Helper()
	if !frist.Equal(soll) {
		t.Errorf("Frist %s, erwartet %s", frist.In(schulzeit.Zone()), soll)
	}
}

func TestAusleiheVerlaengern(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	// Zwei Schüler, der zweite ist gesperrt.
	sid1 := testdaten.LegeSchuelerAn(t, pool, "S-EXT-1", "Normal", "5a")
	sidGesperrt := testdaten.LegeSchuelerAn(t, pool, "S-EXT-2", "Gesperrt", "5b")

	_, err := pool.Exec(context.Background(), "UPDATE schueler SET ist_gesperrt = true, block_reason = 'Mahnung' WHERE id = $1", sidGesperrt)
	if err != nil {
		t.Fatalf("Failed to block student: %v", err)
	}

	alteFrist := time.Date(2023, 1, 1, 23, 59, 59, 0, time.UTC)

	// Ausleihen mit einer längst abgelaufenen Frist.
	ausleiheNormal := testdaten.LegeAusleiheMitFristAn(t, pool, sid1, "Testbuch Normal", alteFrist)
	ausleiheGesperrt := testdaten.LegeAusleiheMitFristAn(t, pool, sidGesperrt, "Testbuch Gesperrt", alteFrist)

	// Eine eigene Ausleihe für den Fall, dass die neue Frist in die Ferien fällt.
	ausleiheFerien := testdaten.LegeAusleiheMitFristAn(t, pool, sid1, "Testbuch Ferien", alteFrist)

	// Eine zurückgegebene Ausleihe.
	ausleiheReturned := testdaten.LegeAusleiheMitFristAn(t, pool, sid1, "Testbuch Returned", alteFrist)
	_, err = pool.Exec(context.Background(), "UPDATE ausleihen SET rueckgabe_am = CURRENT_TIMESTAMP WHERE id = $1", ausleiheReturned)
	if err != nil {
		t.Fatalf("Failed to mark loan as returned: %v", err)
	}

	// Montag 02.11.2026: 14, 21 und 28 Tage fallen von hier aus auf verschiedene Schultage,
	// die Fälle unterscheiden die Tageszahl also.
	november := time.Date(2026, time.November, 2, 10, 0, 0, 0, schulzeit.Zone())

	tests := []struct {
		name           string
		ausleiheID     string
		jetzt          time.Time
		extensionDays  int
		setupRoute     func(*http.ServeMux, *Tueren, einstellungsAbruf)
		expectedStatus int
		verify         func(t *testing.T, resp map[string]any)
	}{
		{
			name:           "Happy Path - Extends Loan with configured interval",
			ausleiheID:     ausleiheNormal,
			jetzt:          november,
			extensionDays:  14,
			expectedStatus: http.StatusOK,
			verify: func(t *testing.T, resp map[string]any) {
				if success, ok := resp["success"].(bool); !ok || !success {
					t.Errorf("resp[\"success\"] = %v, erwartet true", resp["success"])
				}

				// Die Verlängerung rechnet ab dem späteren von alter Frist und heute
				// (internal/api/theke/ausleihe.go). Bei einer längst überfälligen Ausleihe (hier 2023)
				// ist das heute, nicht die alte Frist: Sonst käme eine Verlängerung heraus,
				// die im Moment der Buchung schon wieder abgelaufen ist.
				// Heute plus 14 Tage, auf das Tagesende: Montag 16.11.2026.
				pruefeFrist(t, testdaten.LadeFrist(t, pool, ausleiheNormal), testdaten.FristEnde(2026, time.November, 16))
			},
		},
		{
			name:           "Happy Path - Falls back to the default interval if missing",
			ausleiheID:     ausleiheNormal, // dieselbe Ausleihe, sie wird erneut verlängert
			jetzt:          november,
			extensionDays:  0, // ohne Einstellung gilt die Vorgabe der Leihfrist, 21 Tage
			expectedStatus: http.StatusOK,
			verify: func(t *testing.T, resp map[string]any) {
				// Der vorige Fall hat die Frist bereits auf den 16.11. gesetzt. Die liegt
				// in der Zukunft, also rechnet die Verlängerung ab ihr: 16.11. plus 21 Tage
				// (repository.FristBuchTageVorgabe), wie die Ausleihe ohne Einstellung.
				pruefeFrist(t, testdaten.LadeFrist(t, pool, ausleiheNormal), testdaten.FristEnde(2026, time.December, 7))
			},
		},
		{
			// Donnerstag 24.09.2026 plus 21 Tage ist der 15.10.,
			// mitten in den Herbstferien (05.10.–17.10.) — die Frist ist der Montag danach.
			name:           "Frist in den Herbstferien rückt auf den nächsten Schultag",
			ausleiheID:     ausleiheFerien,
			jetzt:          time.Date(2026, time.September, 24, 10, 0, 0, 0, schulzeit.Zone()),
			extensionDays:  21,
			expectedStatus: http.StatusOK,
			verify: func(t *testing.T, resp map[string]any) {
				pruefeFrist(t, testdaten.LadeFrist(t, pool, ausleiheFerien), testdaten.FristEnde(2026, time.October, 19))
			},
		},
		{
			name:           "Error - Student is suspended",
			ausleiheID:     ausleiheGesperrt,
			extensionDays:  28,
			expectedStatus: http.StatusForbidden,
			verify: func(t *testing.T, resp map[string]any) {
				if msg, ok := resp["error"].(string); !ok || msg == "" {
					t.Errorf("Antwort = %v, erwartet eine Fehlermeldung", resp)
				}
			},
		},
		{
			name:           "Error - Missing ausleihe_id",
			ausleiheID:     "",
			extensionDays:  28,
			expectedStatus: http.StatusBadRequest, // der Mux trifft /extend/, die Tür antwortet 400
			setupRoute: func(mux *http.ServeMux, s *Tueren, settingsRepo einstellungsAbruf) {
				// Direkt eingehängt, damit die Tür selbst die leere Kennung prüft.
				mux.Handle("POST /extend/", s.AusleiheVerlaengern(settingsRepo))
			},
			verify: func(t *testing.T, resp map[string]any) {},
		},
		{
			name:           "Error - Loan not found",
			ausleiheID:     "99999999-9999-9999-9999-999999999999",
			extensionDays:  28,
			expectedStatus: http.StatusNotFound,
			verify:         func(t *testing.T, resp map[string]any) {},
		},
		{
			name:           "Error - Loan already returned",
			ausleiheID:     ausleiheReturned,
			extensionDays:  28,
			expectedStatus: http.StatusNotFound,
			verify:         func(t *testing.T, resp map[string]any) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
			if !tt.jetzt.IsZero() {
				srv.Uhr = func() time.Time { return tt.jetzt }
			}

			settingsRepo := &tuertest.EinstellungenAttrappe{
				Einstellungen: &repository.SystemEinstellungen{
					FristBuchTage: tt.extensionDays,
				},
			}

			mux := http.NewServeMux()
			if tt.setupRoute != nil {
				tt.setupRoute(mux, srv, settingsRepo)
			} else {
				mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", srv.AusleiheVerlaengern(settingsRepo))
			}

			path := "/api/ausleihen/" + tt.ausleiheID + "/verlaengern"
			if tt.ausleiheID == "" && tt.setupRoute != nil {
				path = "/extend/"
			}

			req := httptest.NewRequest(http.MethodPost, path, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Fatalf("rec.Code = %d, erwartet %d: %s", rec.Code, tt.expectedStatus, rec.Body.String())
			}

			if tt.verify != nil && rec.Code == http.StatusOK {
				var resp map[string]any
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}
				tt.verify(t, resp)
			} else if tt.verify != nil && rec.Code != http.StatusOK {
				// Auch eine Fehlerantwort wird gelesen.
				var resp map[string]any
				if rec.Body.Len() > 0 {
					_ = json.NewDecoder(rec.Body).Decode(&resp) //nolint:errcheck // eine Fehlerantwort muss kein JSON sein
				}
				tt.verify(t, resp)
			}
		})
	}
}

// Die Verlängerung einer gesperrten Ausleihe wird abgelehnt, und den Grund der Sperre liest nur,
// wer view_students hat (wie an der Theke, ohneSperrgrund). Gelingt sie, beginnt die Mahnfolge neu.
func TestAusleiheVerlaengern_SperrgrundNurMitRechtSchuelerdateiAnzeigenUndMahnstufe(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	const grund = "Schadensrechnung offen - Familie"
	gesperrt := testdaten.LegeSchuelerAn(t, pool, "S-VG-1", "Gesperrt", "5a")
	if _, err := pool.Exec(ctx, `UPDATE schueler SET is_manually_blocked = true, block_reason = $2 WHERE id = $1`, gesperrt, grund); err != nil {
		t.Fatalf("Sperre setzen: %v", err)
	}
	frei := testdaten.LegeSchuelerAn(t, pool, "S-VG-2", "Frei", "5a")
	alteFrist := time.Date(2023, 1, 1, 23, 59, 59, 0, time.UTC)
	ausleiheGesperrt := testdaten.LegeAusleiheMitFristAn(t, pool, gesperrt, "Buch der Gesperrten", alteFrist)
	ausleiheFrei := testdaten.LegeAusleiheMitFristAn(t, pool, frei, "Buch des Freien", alteFrist)
	if _, err := pool.Exec(ctx, `UPDATE ausleihen SET mahnstufe = 2, letztes_mahndatum = CURRENT_TIMESTAMP WHERE id = $1`, ausleiheFrei); err != nil {
		t.Fatalf("Mahnstufe setzen: %v", err)
	}

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	srv.Rechte.MerkeFuerTest("helfer", "view_students", false)
	mux := http.NewServeMux()
	mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", srv.AusleiheVerlaengern(&tuertest.EinstellungenAttrappe{
		Einstellungen: &repository.SystemEinstellungen{FristBuchTage: 21},
	}))
	verlaengere := func(ausleiheID string, rolle auth.Rolle) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/ausleihen/"+ausleiheID+"/verlaengern", nil)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, &auth.Claims{Rolle: rolle}))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	helfer := verlaengere(ausleiheGesperrt, auth.Rolle("helfer"))
	if helfer.Code != http.StatusForbidden || !strings.Contains(helfer.Body.String(), "Die Ausleihe ist gesperrt") {
		t.Errorf("Helfer: Status %d, erwartet 403 mit dem Hinweis auf die Sperre: %s", helfer.Code, helfer.Body.String())
	}
	if strings.Contains(helfer.Body.String(), grund) {
		t.Errorf("der Grund der Sperre erreicht einen Aufrufer ohne view_students: %s", helfer.Body.String())
	}
	admin := verlaengere(ausleiheGesperrt, auth.RolleAdmin)
	if admin.Code != http.StatusForbidden || !strings.Contains(admin.Body.String(), grund) {
		t.Errorf("Admin: Status %d, erwartet 403 mit dem Grund der Sperre: %s", admin.Code, admin.Body.String())
	}
	if frist := testdaten.LadeFrist(t, pool, ausleiheGesperrt); !frist.Equal(alteFrist) {
		t.Errorf("die abgelehnte Verlängerung hat die Frist geschrieben: %s", frist.Format(time.RFC3339))
	}

	if rec := verlaengere(ausleiheFrei, auth.Rolle("helfer")); rec.Code != http.StatusOK {
		t.Fatalf("Verlängerung: Status %d: %s", rec.Code, rec.Body.String())
	}
	var mahnstufe int
	var gemahnt bool
	if err := pool.QueryRow(ctx, `SELECT mahnstufe, letztes_mahndatum IS NOT NULL FROM ausleihen WHERE id = $1`,
		ausleiheFrei).Scan(&mahnstufe, &gemahnt); err != nil {
		t.Fatalf("Ausleihe lesen: %v", err)
	}
	if mahnstufe != 0 || gemahnt {
		t.Errorf("nach der Verlängerung: Mahnstufe %d, Mahndatum gesetzt %v — erwartet 0 und false", mahnstufe, gemahnt)
	}
	if frist := testdaten.LadeFrist(t, pool, ausleiheFrei); !frist.After(time.Now()) {
		t.Errorf("die neue Frist %s liegt nicht in der Zukunft", frist.Format(time.RFC3339))
	}
}

// Die Verlängerung rechnet mit den Sommerferien aus den Einstellungen, auch für ein Jahr, das die
// Tabelle des Programms nicht kennt. Sind die Einstellungen nicht lesbar, gilt die Vorgabe der
// Leihfrist (repository.FristBuchTageVorgabe), mit der dann auch die Ausleihe rechnet.
func TestAusleiheVerlaengern_FerienDerEinstellungenUndVorgabeOhneEinstellungen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	sid := testdaten.LegeSchuelerAn(t, pool, "S-VF-1", "Ferien", "5a")
	alteFrist := time.Date(2023, 1, 1, 23, 59, 59, 0, time.UTC)

	verlaengere := func(ausleiheID string, jetzt time.Time, einstellungen einstellungsAbruf) {
		t.Helper()
		srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Uhr: func() time.Time { return jetzt }}}
		mux := http.NewServeMux()
		mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", srv.AusleiheVerlaengern(einstellungen))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/ausleihen/"+ausleiheID+"/verlaengern", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("Verlängerung: Status %d: %s", rec.Code, rec.Body.String())
		}
	}

	// Montag 30.06.2031 plus 21 Tage ist Montag, der 21.07.2031 — nach den Einstellungen mitten
	// in den Sommerferien (07.07.–15.08.), die Frist ist der Montag danach.
	inDenFerien := testdaten.LegeAusleiheMitFristAn(t, pool, sid, "Buch vor den Ferien", alteFrist)
	verlaengere(inDenFerien, time.Date(2031, time.June, 30, 10, 0, 0, 0, schulzeit.Zone()), &tuertest.EinstellungenAttrappe{
		Einstellungen: &repository.SystemEinstellungen{
			FristBuchTage: 21,
			Sommerferien:  `[{"jahr":2031,"von":"2031-07-07","bis":"2031-08-15"}]`,
		},
	})
	pruefeFrist(t, testdaten.LadeFrist(t, pool, inDenFerien), testdaten.FristEnde(2031, time.August, 18))

	// Montag 02.11.2026 plus 21 Tage ist Montag, der 23.11.2026.
	ohneEinstellungen := testdaten.LegeAusleiheMitFristAn(t, pool, sid, "Buch ohne Einstellungen", alteFrist)
	verlaengere(ohneEinstellungen, time.Date(2026, time.November, 2, 10, 0, 0, 0, schulzeit.Zone()),
		&tuertest.EinstellungenAttrappe{Fehler: errors.New("einstellungen nicht lesbar")})
	pruefeFrist(t, testdaten.LadeFrist(t, pool, ohneEinstellungen), testdaten.FristEnde(2026, time.November, 23))
}

// Ein Abgänger verlängert nicht über den letzten Schultag vor den Sommerferien hinaus: Statt des
// Montags nach den Ferien (18.08.2031) ist das Buch am Freitag davor, dem 04.07.2031, fällig.
func TestAusleiheVerlaengern_AbgaengerNichtUeberDieSommerferien(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	sid := testdaten.LegeSchuelerAn(t, pool, "S-VF-ABG", "Abgang", "10R1")
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, pool, sid, "Buch eines Abgängers",
		time.Date(2023, 1, 1, 23, 59, 59, 0, time.UTC))

	jetzt := time.Date(2031, time.June, 30, 10, 0, 0, 0, schulzeit.Zone())
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Uhr: func() time.Time { return jetzt }}}
	mux := http.NewServeMux()
	mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", srv.AusleiheVerlaengern(&tuertest.EinstellungenAttrappe{
		Einstellungen: &repository.SystemEinstellungen{
			FristBuchTage: 21,
			Sommerferien:  `[{"jahr":2031,"von":"2031-07-07","bis":"2031-08-15"}]`,
		},
	}))
	verlaengere := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/ausleihen/"+ausleihe+"/verlaengern", nil))
		return rec
	}
	if rec := verlaengere(); rec.Code != http.StatusOK {
		t.Fatalf("Verlängerung: Status %d: %s", rec.Code, rec.Body.String())
	}
	pruefeFrist(t, testdaten.LadeFrist(t, pool, ausleihe), testdaten.FristEnde(2031, time.July, 4))

	// Länger geht es nicht: Die Theke sagt es, statt „Verlängert bis 04.07.2031“ zu melden und mitzuzählen.
	if rec := verlaengere(); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Sommerferien") {
		t.Errorf("Zweite Verlängerung: Status %d: %s; erwartet 409 mit den Sommerferien als Grund", rec.Code, rec.Body.String())
	}
	pruefeFrist(t, testdaten.LadeFrist(t, pool, ausleihe), testdaten.FristEnde(2031, time.July, 4))
	var gezaehlt int
	if err := pool.QueryRow(t.Context(), `SELECT verlaengerungen FROM ausleihen WHERE id = $1`, ausleihe).Scan(&gezaehlt); err != nil {
		t.Fatal(err)
	}
	if gezaehlt != 1 {
		t.Errorf("verlaengerungen = %d, erwartet 1", gezaehlt)
	}

	// Ein Schulbuch hat seine eigene Regel und endet nicht vor den Ferien.
	if _, err := pool.Exec(t.Context(), `UPDATE buecher_titel SET ist_lernmittel = true`); err != nil {
		t.Fatal(err)
	}
	if rec := verlaengere(); rec.Code != http.StatusOK {
		t.Errorf("Schulbuch verlängern: Status %d: %s", rec.Code, rec.Body.String())
	}
	pruefeFrist(t, testdaten.LadeFrist(t, pool, ausleihe), testdaten.FristEnde(2031, time.August, 18))
}

// Ein Gerät verlängert um die Leihfrist der Geräte, wie bei seiner Ausleihe (service.geraeteFrist),
// nicht um die der Bücher. Montag 02.11.2026 plus 7 Tage ist Montag, der 09.11.2026; das Buch
// daneben bekommt seine 21 Tage bis Montag, den 23.11.2026.
func TestAusleiheVerlaengern_GeraetMitDerLeihfristDerGeraete(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	sid := testdaten.LegeSchuelerAn(t, pool, "S-VF-GER", "Geraet", "7a")
	alteFrist := time.Date(2023, 1, 1, 23, 59, 59, 0, time.UTC)
	var geraet, geraeteAusleihe string
	if err := pool.QueryRow(ctx, `INSERT INTO geraete (modellname, barcode_id) VALUES ('Tablet', 'G-VF-1') RETURNING id`).Scan(&geraet); err != nil {
		t.Fatalf("Gerät anlegen: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO ausleihen (geraet_id, schueler_id, rueckgabe_frist) VALUES ($1, $2, $3) RETURNING id`,
		geraet, sid, alteFrist).Scan(&geraeteAusleihe); err != nil {
		t.Fatalf("Geräteausleihe anlegen: %v", err)
	}
	buchAusleihe := testdaten.LegeAusleiheMitFristAn(t, pool, sid, "Buch neben dem Gerät", alteFrist)

	jetzt := time.Date(2026, time.November, 2, 10, 0, 0, 0, schulzeit.Zone())
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Uhr: func() time.Time { return jetzt }}}
	mux := http.NewServeMux()
	mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", srv.AusleiheVerlaengern(&tuertest.EinstellungenAttrappe{
		Einstellungen: &repository.SystemEinstellungen{FristBuchTage: 21, FristGeraeteTage: 7},
	}))
	for _, id := range []string{geraeteAusleihe, buchAusleihe} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/ausleihen/"+id+"/verlaengern", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("Verlängerung: Status %d: %s", rec.Code, rec.Body.String())
		}
	}
	pruefeFrist(t, testdaten.LadeFrist(t, pool, geraeteAusleihe), testdaten.FristEnde(2026, time.November, 9))
	pruefeFrist(t, testdaten.LadeFrist(t, pool, buchAusleihe), testdaten.FristEnde(2026, time.November, 23))
}

// Ging die Antwort auf eine Verlängerung verloren, verlängerte der zweite Auftrag noch einmal: Aus
// 21 Tagen wurden 42, und die Leserakte meldete nur „Verlängert bis …". Nennt die Oberfläche die
// Frist, die sie zeigte, und steht am Server schon eine andere, antwortet die Tür mit 409 und der
// jetzigen Frist.
func TestAusleiheVerlaengern_ZweiterAuftragMitAlterFristVerlaengertNichtNochEinmal(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	schueler := testdaten.LegeSchuelerAn(t, pool, "S-VG-3", "Zweimal", "5a")
	gezeigt := time.Date(2023, 1, 1, 23, 59, 59, 0, time.UTC)
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Buch für zwei Klicks", gezeigt)

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	mux := http.NewServeMux()
	mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", srv.AusleiheVerlaengern(&tuertest.EinstellungenAttrappe{
		Einstellungen: &repository.SystemEinstellungen{FristBuchTage: 21},
	}))
	ohneLaenge := false
	verlaengere := func(fristBisher time.Time) *httptest.ResponseRecorder {
		t.Helper()
		rumpf := `{"frist_bisher":"` + fristBisher.Format(time.RFC3339) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/ausleihen/"+ausleihe+"/verlaengern", strings.NewReader(rumpf))
		if ohneLaenge {
			req.ContentLength = -1
		}
		req.Header.Set("Content-Type", "application/json")
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, &auth.Claims{Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	if rec := verlaengere(gezeigt); rec.Code != http.StatusOK {
		t.Fatalf("erste Verlängerung: Status %d: %s", rec.Code, rec.Body.String())
	}
	nachErster := testdaten.LadeFrist(t, pool, ausleihe)

	// Ohne Längenangabe im Kopf (HTTP/2, chunked) verwarf die Tür den Rumpf, und der zweite Auftrag
	// verlängerte noch einmal. Sie liest ihn jetzt auch dann.
	ohneLaenge = true
	zweite := verlaengere(gezeigt)
	ohneLaenge = false
	if zweite.Code != http.StatusConflict {
		t.Fatalf("zweiter Auftrag mit der alten Frist: Status %d, erwartet 409: %s", zweite.Code, zweite.Body.String())
	}
	if frist := testdaten.LadeFrist(t, pool, ausleihe); !frist.Equal(nachErster) {
		t.Errorf("der zweite Auftrag hat noch einmal verlängert: %s statt %s",
			frist.Format(time.RFC3339), nachErster.Format(time.RFC3339))
	}
	var antwort struct {
		Fehler         string    `json:"error"`
		RueckgabeFrist time.Time `json:"rueckgabe_frist"`
	}
	if err := json.Unmarshal(zweite.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort lesen: %v", err)
	}
	datum := nachErster.In(schulzeit.Zone()).Format(tuer.DatumsformatDE)
	if !antwort.RueckgabeFrist.Equal(nachErster) || !strings.Contains(antwort.Fehler, datum) {
		t.Errorf("die Antwort nennt nicht die jetzige Frist %s: %+v", datum, antwort)
	}

	// Mit der jetzigen Frist verlängert ein bewusster zweiter Auftrag weiter.
	if rec := verlaengere(nachErster); rec.Code != http.StatusOK {
		t.Errorf("Verlängerung mit der jetzigen Frist: Status %d: %s", rec.Code, rec.Body.String())
	}
}

// Die gezeigte Frist dient nur dem Abgleich mit dem Server. Die Grenze der Frist von Hand
// (service.FristHoechstensJahre) galt auch ihr, und eine Ausleihe mit einer Frist dahinter, etwa aus den
// Altdaten, ließ sich nicht mehr verlängern: 400 „zu weit in der Zukunft".
func TestAusleiheVerlaengern_GezeigteFristHinterDerGrenzeDerHandeingabe(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	schueler := testdaten.LegeSchuelerAn(t, pool, "S-VG-4", "Fern", "5a")
	gezeigt := schulzeit.TagesEnde(schulzeit.Jetzt().AddDate(service.FristHoechstensJahre+7, 0, 0))
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Buch mit ferner Frist", gezeigt)

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	rumpf := `{"frist_bisher":"` + gezeigt.Format(time.RFC3339) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/ausleihen/"+ausleihe+"/verlaengern", strings.NewReader(rumpf))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("ausleihe_id", ausleihe)
	req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, &auth.Claims{Rolle: auth.RolleAdmin}))
	rec := httptest.NewRecorder()
	srv.AusleiheVerlaengern(&tuertest.EinstellungenAttrappe{
		Einstellungen: &repository.SystemEinstellungen{FristBuchTage: 21},
	})(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	if frist := testdaten.LadeFrist(t, pool, ausleihe); !frist.After(gezeigt) {
		t.Errorf("Frist %s, erwartet nach der bisherigen %s", frist.Format(time.RFC3339), gezeigt.Format(time.RFC3339))
	}
}

// Wer eine überfällige Ausleihe verlängert, setzt Mahnfolge und Überfällig-Sperre zurück, wie
// mit der Frist von Hand (FRIST_OVERRIDE). Das steht im Protokoll; die Verlängerung vor Ablauf
// der Frist, der gewöhnliche Fall der Leserakte, nicht.
func TestAusleiheVerlaengern_UeberfaelligStehtImProtokoll(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	var bearbeiter string
	if err := pool.QueryRow(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Vera', 'Verlaengert', $1, 'admin', true) RETURNING id`,
		fmt.Sprintf("verlaengert-%d@example.org", time.Now().UnixNano())).Scan(&bearbeiter); err != nil {
		t.Fatalf("Bearbeiter anlegen: %v", err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE admin_id = $1`, bearbeiter)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM benutzer WHERE id = $1`, bearbeiter)
	})

	schueler := testdaten.LegeSchuelerAn(t, pool, "S-VG-9", "Protokoll", "05F1")
	ueberfaellig := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Buch über der Frist", time.Date(2023, 1, 1, 23, 59, 59, 0, time.UTC))
	inDerFrist := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Buch in der Frist", time.Now().AddDate(0, 0, 5))

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	mux := http.NewServeMux()
	mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", srv.AusleiheVerlaengern(&tuertest.EinstellungenAttrappe{
		Einstellungen: &repository.SystemEinstellungen{FristBuchTage: 21},
	}))
	for _, ausleihe := range []string{ueberfaellig, inDerFrist} {
		req := httptest.NewRequest(http.MethodPost, "/api/ausleihen/"+ausleihe+"/verlaengern", nil)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: bearbeiter, Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("Verlängerung %s: Status %d: %s", ausleihe, rec.Code, rec.Body.String())
		}
	}

	for ausleihe, soll := range map[string]int{ueberfaellig: 1, inDerFrist: 0} {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs
			WHERE aktion = 'UEBERFAELLIG_VERLAENGERT' AND admin_id = $1 AND details->>'ausleihe_id' = $2`,
			bearbeiter, ausleihe).Scan(&n); err != nil {
			t.Fatalf("Protokoll zählen: %v", err)
		}
		if n != soll {
			t.Errorf("Ausleihe %s: %d Einträge UEBERFAELLIG_VERLAENGERT, erwartet %d", ausleihe, n, soll)
		}
	}
}
