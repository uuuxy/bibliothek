package leser

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
	"bibliothek/internal/xlsxtest"
)

// Was der LUSD-Upload ablehnt, kommt über die Route mit dem Status an, an dem die Oberfläche
// die Rückfrage zum Massenabgang (409) von einer Fehleingabe (400) unterscheidet. Eine
// Ablehnung schreibt nichts, auch keinen Protokolleintrag; erst der bestätigte Lauf tut beides.
func TestLUSDDatei_AblehnungenUeberDieRoute(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	adminID := testdaten.LegeKontoAn(t, pool, "Ada", "Admin", "ada@upload.invalid", "admin", true)
	admin := &auth.Claims{KontoID: adminID, Rolle: auth.RolleAdmin}

	// Zehn bestätigte Schüler, der Export nennt sechs: Vier Abgänger sind 40 % und liegen über
	// der Schwelle für die Rückfrage.
	export := "vorname,nachname,klasse,geburtsdatum\n"
	for i := 1; i <= 10; i++ {
		legeNmSchuelerAn(t, ctx, pool, nmSchueler{
			vorname: "Kind", nachname: fmt.Sprintf("Nummer%02d", i), klasse: "7a",
			barcode: fmt.Sprintf("UPA-%02d", i), geb: testdaten.Datum(2012, 1, i), bestaetigt: true,
		})
		if i <= 6 {
			export += fmt.Sprintf("Kind,Nummer%02d,7a,2012-01-%02d\n", i, i)
		}
	}

	// sendeDatei schickt das Formular mit dieser Datei; ohne Inhalt ohne Datei.
	sendeDatei := func(t *testing.T, pfad string, inhalt []byte, felder map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		var koerper bytes.Buffer
		mw := multipart.NewWriter(&koerper)
		if inhalt != nil {
			teil, err := mw.CreateFormFile("csvFile", "lusd_export.csv")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := teil.Write(inhalt); err != nil {
				t.Fatal(err)
			}
		}
		for k, v := range felder {
			if err := mw.WriteField(k, v); err != nil {
				t.Fatal(err)
			}
		}
		if err := mw.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, pfad, &koerper)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		return ladeLUSDDateiHoch(srv, req, admin)
	}
	sende := func(t *testing.T, pfad string, mitDatei bool, felder map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		if !mitDatei {
			return sendeDatei(t, pfad, nil, felder)
		}
		return sendeDatei(t, pfad, []byte(export), felder)
	}
	erwarte := func(t *testing.T, rec *httptest.ResponseRecorder, status int, stueck string) {
		t.Helper()
		if rec.Code != status {
			t.Fatalf("Status %d, erwartet %d: %s", rec.Code, status, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), stueck) {
			t.Errorf("Antwort nennt %q nicht: %s", stueck, rec.Body.String())
		}
	}
	erwarteMeldung := func(t *testing.T, rec *httptest.ResponseRecorder, status int, meldung string) {
		t.Helper()
		if rec.Code != status {
			t.Fatalf("Status %d, erwartet %d: %s", rec.Code, status, rec.Body.String())
		}
		if got := tuertest.Fehlermeldung(t, rec); got != meldung {
			t.Errorf("Meldung %q, erwartet %q", got, meldung)
		}
	}

	t.Run("kein Formular", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/lusd/import", strings.NewReader("keine Datei"))
		req.Header.Set("Content-Type", "text/plain")
		erwarte(t, ladeLUSDDateiHoch(srv, req, admin), http.StatusBadRequest, "error")
	})
	t.Run("Formular ohne Datei", func(t *testing.T) {
		erwarte(t, sende(t, "/api/lusd/import", false, map[string]string{"confirm_graduates": "true"}),
			http.StatusBadRequest, "Bitte die Exportdatei aus der LUSD auswählen")
	})
	t.Run("die Vorschau liest die Auswahl nicht", func(t *testing.T) {
		erwarte(t, sende(t, "/api/lusd/preview", true, map[string]string{"umbenennungen": "{kaputt"}),
			http.StatusOK, `"graduates"`)
	})
	t.Run("Pflichtspalte fehlt", func(t *testing.T) {
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", []byte("vorname,nachname,geburtsdatum\nKind,Nummer01,2012-01-01\n"), nil),
			http.StatusBadRequest, "In der Kopfzeile fehlt die Pflichtspalte „klasse“. Ist das die Exportdatei aus der LUSD?")
	})
	t.Run("altes Excel", func(t *testing.T) {
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, nil),
			http.StatusBadRequest, "Die Datei hat das alte Excel-Format .xls. "+
				"Bitte in Excel „Speichern unter“ → .xlsx oder CSV wählen und erneut hochladen.")
	})
	t.Run("Auswahl unlesbar", func(t *testing.T) {
		erwarteMeldung(t, sende(t, "/api/lusd/import", true, map[string]string{"umbenennungen": "{kaputt"}),
			http.StatusBadRequest, "Die Auswahl der Umbenennungen ließ sich nicht lesen. Bitte die Vorschau neu laden.")
	})
	t.Run("Zuordnung nicht vorgeschlagen", func(t *testing.T) {
		wahl := `[{"zeile":2,"schueler_id":"00000000-0000-0000-0000-000000000000"}]`
		erwarteMeldung(t, sende(t, "/api/lusd/import", true, map[string]string{"umbenennungen": wahl}),
			http.StatusBadRequest, "Die Zuordnung für Zeile 2 ist nicht mehr gültig. Bitte die Vorschau neu laden.")
	})
	// In einer Mappe beginnt jedes Blatt bei Zeile 1; die Meldung nennt deshalb das Blatt, bei
	// einer Mappe mit einem Blatt nur die Zeile.
	kopf := []any{"vorname", "nachname", "klasse", "geburtsdatum"}
	t.Run("Pflichtfeld leer im zweiten Blatt", func(t *testing.T) {
		mappe := xlsxtest.BaueInReihenfolge(t,
			xlsxtest.Blatt{Name: "7a", Zeilen: [][]any{kopf, {"Kind", "Nummer01", "7a", "2012-01-01"}}},
			xlsxtest.Blatt{Name: "7b", Zeilen: [][]any{kopf, {"Kind", "Nummer02", "7b", "2012-01-02"}, {"", "Nummer03", "7b", "2012-01-03"}}})
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", mappe, nil),
			http.StatusBadRequest, "In Zeile 3 im Blatt „7b“ ist Vorname, Nachname oder Klasse leer")
	})
	t.Run("Pflichtfeld leer in einer Mappe mit einem Blatt", func(t *testing.T) {
		mappe := xlsxtest.BaueInReihenfolge(t,
			xlsxtest.Blatt{Name: "Hinweise", Zeilen: [][]any{{"Stand März 2026"}}},
			xlsxtest.Blatt{Name: "Klassenliste", Zeilen: [][]any{{"Schuljahr 2026/27"}, kopf, {"Kind", "Nummer01", "7a", "2012-01-01"}, {"Kind", "", "7a", "2012-01-02"}}})
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", mappe, nil),
			http.StatusBadRequest, "In Zeile 4 ist Vorname, Nachname oder Klasse leer")
	})
	// Nennte die Meldung nur die erste Zeile, bräuchte jede weitere einen eigenen Versuch.
	t.Run("Pflichtfeld leer in drei Zeilen", func(t *testing.T) {
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", []byte(export+"Kind,,7a,2012-02-01\nKind,Voll,7a,2012-02-02\nKind,Halb,,2012-02-03\n,Kurz,7a,2012-02-04\n"), nil),
			http.StatusBadRequest, "In Zeile 8, 10 und 11 ist Vorname, Nachname oder Klasse leer")
	})
	t.Run("Geburtsdatum fehlt in 25 Zeilen", func(t *testing.T) {
		datei, zeilen := export, []string{}
		for i := range 25 {
			datei += fmt.Sprintf("Ohne,Datum%02d,7a,\n", i)
			zeilen = append(zeilen, strconv.Itoa(8+i))
		}
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", []byte(datei), nil), http.StatusBadRequest,
			"In Zeile "+strings.Join(zeilen[:20], ", ")+" und 5 weiteren fehlt das Geburtsdatum oder ist unlesbar. Ohne LUSD-ID ordnen "+
				"Name und Geburtsdatum die Zeile zu, deshalb muss es in jeder Zeile stehen.")
	})
	// Excel speichert „CSV“ in Windows-1252 und setzt für ş ein Fragezeichen; das ü (0xFC) zeigt dem
	// Import die Kodierung. Ohne die Ablehnung entstünde neben „Ayşe“ eine zweite Schülerin „Ay?e“.
	const fragezeichenMeldung = "In Zeile 2 steht im Namen ein Fragezeichen. Excel setzt es beim Speichern als „CSV“ " +
		"für Buchstaben wie ş oder ł. Bitte als Excel-Arbeitsmappe oder als „CSV UTF-8“ speichern und erneut hochladen."
	t.Run("Fragezeichen im Namen aus einer CSV in Windows-1252", func(t *testing.T) {
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", []byte("vorname,nachname,klasse,geburtsdatum\nAy?e,Y\xFCcel,7a,2012-01-01\n"), nil),
			http.StatusBadRequest, fragezeichenMeldung)
	})
	t.Run("Ersatzzeichen U+FFFD im Namen", func(t *testing.T) {
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", []byte("vorname,nachname,klasse,geburtsdatum\nLukasz,Wi\uFFFDniewski,7a,2012-01-01\n"), nil),
			http.StatusBadRequest, fragezeichenMeldung)
	})
	t.Run("Geburtsdatum fehlt im zweiten Blatt", func(t *testing.T) {
		mappe := xlsxtest.BaueInReihenfolge(t,
			xlsxtest.Blatt{Name: "7a", Zeilen: [][]any{kopf, {"Kind", "Nummer01", "7a", "2012-01-01"}}},
			xlsxtest.Blatt{Name: "7b", Zeilen: [][]any{kopf, {"Kind", "Nummer02", "7b", ""}}})
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", mappe, nil),
			http.StatusBadRequest, "In Zeile 2 im Blatt „7b“ fehlt das Geburtsdatum oder ist unlesbar. Ohne LUSD-ID ordnen "+
				"Name und Geburtsdatum die Zeile zu, deshalb muss es in jeder Zeile stehen.")
	})
	t.Run("Zuordnung im zweiten Blatt nicht vorgeschlagen", func(t *testing.T) {
		mappe := xlsxtest.BaueInReihenfolge(t,
			xlsxtest.Blatt{Name: "7a", Zeilen: [][]any{kopf, {"Kind", "Nummer01", "7a", "2012-01-01"}}},
			xlsxtest.Blatt{Name: "7b", Zeilen: [][]any{kopf, {"Kind", "Nummer02", "7b", "2012-01-02"}}})
		// Das erste Blatt hat zwei Zeilen; Zeile 2 des zweiten trägt deshalb die Nr 4.
		wahl := `[{"zeile":4,"schueler_id":"00000000-0000-0000-0000-000000000000"}]`
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/import", mappe, map[string]string{"umbenennungen": wahl}),
			http.StatusBadRequest, "Die Zuordnung für Zeile 2 im Blatt „7b“ ist nicht mehr gültig. Bitte die Vorschau neu laden.")
	})
	t.Run("Datei über 20 MB", func(t *testing.T) {
		erwarteMeldung(t, sendeDatei(t, "/api/lusd/preview", []byte(export+strings.Repeat("x", 20<<20)), nil),
			http.StatusBadRequest, "Die Datei ließ sich nicht hochladen. Möglich sind CSV und .xlsx bis 20 MB.")
	})
	t.Run("Bericht mit vielen Spalten, 12 MB", func(t *testing.T) {
		breit := strings.ReplaceAll(export, "geburtsdatum\n", "geburtsdatum,bemerkung\n")
		breit = strings.ReplaceAll(breit, "-01-01\n", "-01-01,"+strings.Repeat("x", 12<<20)+"\n")
		erwarte(t, sendeDatei(t, "/api/lusd/preview", []byte(breit), nil), http.StatusOK, `"graduates"`)
	})
	t.Run("Massenabgang ohne Bestätigung", func(t *testing.T) {
		const meldung = "4 von 10 aktiven Schülern würden zu Ehemaligen, die Schwelle liegt bei 30%. Bitte die Datei prüfen. Ist der " +
			"Massenabgang zum Schuljahreswechsel beabsichtigt, den Import mit Bestätigung wiederholen."
		protokoll := leseLogMit(t)
		erwarteMeldung(t, sende(t, "/api/lusd/import", true, nil), http.StatusConflict, meldung)
		// Die Rückfrage steht als Warnung im Log, wie jede Abweisung (TestLUSDAbweisung_StehtAlsWarnungImLog).
		if n := warnungenMitGrund(t, protokoll, meldung); n != 1 {
			t.Errorf("%d Warnungen zum Massenabgang im Log, erwartet 1:\n%s", n, protokoll)
		}
	})

	if n := zaehle(t, pool, "ist_abgaenger"); n != 0 {
		t.Fatalf("eine Ablehnung hat geschrieben: %d Abgänger", n)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM audit_logs WHERE aktion = 'LUSD_IMPORT'`); n != 0 {
		t.Fatalf("vor dem bestätigten Lauf stehen %d Einträge im Protokoll", n)
	}

	t.Run("Massenabgang mit Bestätigung", func(t *testing.T) {
		erwarte(t, sende(t, "/api/lusd/import", true, map[string]string{"confirm_graduates": "true"}),
			http.StatusOK, `"graduates"`)
		if n := zaehle(t, pool, "ist_abgaenger"); n != 4 {
			t.Errorf("%d Abgänger nach dem bestätigten Lauf, erwartet 4", n)
		}
		if n := pgtest.ZaehleZeilen(t, pool, `
			SELECT count(*) FROM audit_logs
			WHERE aktion = 'LUSD_IMPORT' AND admin_id = $1
			  AND details->>'abgaenger' = '4' AND details->>'massenabgang_bestaetigt' = 'true'`, adminID); n != 1 {
			t.Errorf("%d Protokolleinträge zum bestätigten Lauf, erwartet 1", n)
		}
	})
}

// ladeLUSDDateiHoch schickt die Anfrage je nach Pfad an die Vorschau oder den Import.
func ladeLUSDDateiHoch(srv *Tueren, req *http.Request, claims *auth.Claims) *httptest.ResponseRecorder {
	req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, claims))
	rec := httptest.NewRecorder()
	if req.URL.Path == "/api/lusd/import" {
		srv.LUSDImport().ServeHTTP(rec, req)
	} else {
		srv.LUSDVorschau().ServeHTTP(rec, req)
	}
	return rec
}
