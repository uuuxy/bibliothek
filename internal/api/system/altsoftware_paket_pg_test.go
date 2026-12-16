package system_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/backupkrypto"
	"bibliothek/internal/crypto"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/routertest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Türen der Übernahme aus der bisherigen Bibliothekssoftware über den ganzen Router: Der Probelauf schreibt nichts und
// meldet, was ankäme; die Übernahme braucht ihn vorher, schreibt alles in einem Zug und läuft kein
// zweites Mal.

const paketPasswort = "probe-passwort-der-tuer"

// importWelt legt ein Admin-Konto mit Sitzung an und liefert einen Aufruf über den ganzen
// Router — dieselbe Bauart wie routertest.MitAufruf, nur mit frei wählbarem Inhaltstyp für die
// Mehrteil-Form.
func importWelt(t *testing.T, pool *pgxpool.Pool) (adminID string, sitzung string,
	rufeRoh func(t *testing.T, methode, pfad, rumpf, typ string) *httptest.ResponseRecorder) {
	t.Helper()
	adminID, sitzung, router := routertest.MitSitzung(t, pool, "import-tuer@example.org", "Imp", "Ort")
	return adminID, sitzung, func(t *testing.T, methode, pfad, rumpf, typ string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(methode, pfad, strings.NewReader(rumpf))
		req.Header.Set("Content-Type", typ)
		req.AddCookie(&http.Cookie{Name: "session_token", Value: sitzung})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, tuertest.MitCSRF(req))
		return rec
	}
}

// probePaketfoto trägt den Kopf eines WebP; mehr prüft die Übernahme nicht.
var probePaketfoto = []byte("RIFF\x10\x00\x00\x00WEBPprobe")

// bauePaket baut ein kleines Paket: zwei Titel, vier Exemplare (eins bestellt, eins nicht
// auffindbar, eins nur als Bedarf erfasst), ein Schüler mit Karte und Foto, eine Lehrkraft, eine
// laufende und zwei frühere Ausleihen, ein ausgesondertes Buch und eine Bestellung.
func bauePaket(t *testing.T, passwort string) []byte {
	t.Helper()
	tabellen := map[string][]byte{}
	for _, q := range altsoftware.Quelltabellen() {
		tabellen[q.Datei()] = []byte("Buchungsnummer\n")
	}
	for datei, inhalt := range map[string]string{
		"titel.csv": "Buchungsnummer,Haupttitel\n1,\"Paketprobe Eins\"\n2,\"Paketprobe Zwei\"\n",
		"exemplar.csv": "Buchungsnummer,Titel,Exemplarnummer,Bibliotheksnummer,Status,Zugangsdatum\n" +
			"11,1,9001,1234,2,\"05/03/07\"\n12,1,9002,1234,3,\n13,2,9003,1234,8,\"05/03/07\"\n14,2,9004,1234,10,\n",
		"leser.csv": "Buchungsnummer,Lesernummer,Vorname,Nachname,Lesergruppe,Geburtsdatum\n" +
			"5,2001,\"Paula\",\"Paketprobe\",30,\"04/05/12\"\n6,2002,\"Lars\",\"Paketprobe\",31,\n",
		"leser_ug.csv":         "Buchungsnummer,KurzBez,Untergruppe,Obergruppe\n30,\"07G1\",\"07G1\",1\n31,\"L\",\"Lehrer\",2\n",
		"leser_og.csv":         "Buchungsnummer,Obergruppe\n1,\"Gymnasialzweig\"\n2,\"Lehrer\"\n",
		"verleih.csv":          "Buchungsnummer,Exemplar,Leser,Verleihdatum,Rückgabedatum,Zurückgegeben\n21,11,5,\"08/20/26\",\"07/10/27\",0\n",
		"fremdlesernummer.csv": "FremdNummer,Leser\n\"B00000002001\",5\n",
		"exemplarhistorie.csv": "Buchungsnummer,Exemplar,Leser,Verleih,LeserAnzeige,Rueckgabedatum,Verleihdatum\n" +
			"1,11,5,19,,\"07/10/26\",\"08/20/25\"\n2,13,99,20,,\"07/10/25\",\"08/20/24\"\n",
		"abgang.csv": "Buchungsnummer,Exemplarnummer,Abgangsdatum,Loeschbegruendung,Systematik,Haupttitel,Eigentumsvermerk,Status,Zugangsdatum\n" +
			"1,8001,\"02/03/15\",\"Verlust\",\"Ea\",\"Paketprobe Drei\",,1,\"05/03/07\"\n",
		"bestellungenmetadata.csv": "Buchungsnummer,BestellDatum,LieferantenId,DirekterwerbOrderDocument\n1,\"05/03/07\",0,\n",
	} {
		tabellen[datei] = []byte(inhalt)
	}
	datei, err := altsoftware.BauePaket(altsoftware.PaketInhalt{
		Angaben:  altsoftware.PaketAngaben{Erstellt: time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC)},
		Tabellen: tabellen, Fotos: map[string][]byte{"5": probePaketfoto},
	}, passwort)
	if err != nil {
		t.Fatalf("BauePaket: %v", err)
	}
	return datei
}

type paketStand struct {
	Laeuft   bool `json:"laeuft"`
	Leer     bool `json:"leer"`
	Ergebnis *struct {
		Probelauf         bool      `json:"probelauf"`
		Erstellt          time.Time `json:"erstellt"`
		Meldung           string    `json:"meldung"`
		Vollstaendig      bool      `json:"vollstaendig"`
		Titel             int       `json:"titel"`
		Exemplare         int       `json:"exemplare"`
		ExemplareBestellt int       `json:"exemplare_bestellt"`
		ExemplareGesperrt int       `json:"exemplare_gesperrt"`
		ExemplareBedarf   int       `json:"exemplare_bedarf"`
		Schueler          int       `json:"schueler"`
		Kollegium         int       `json:"kollegium"`
		Fotos             int       `json:"fotos"`
		FotosFehlen       int       `json:"fotos_fehlen"`
		Ausleihen         int       `json:"ausleihen"`
		AusleihenFrueher  int       `json:"ausleihen_frueher"`
		Ausgesondert      int       `json:"ausgesondert"`
		Bestellungen      int       `json:"bestellungen"`
		AltdatenZeilen    int       `json:"altdaten_zeilen"`
		Fehler            int       `json:"fehler"`
	} `json:"ergebnis"`
}

// paketTuer ruft die drei Türen über den Router.
type paketTuer struct {
	rufe func(t *testing.T, methode, pfad, rumpf, typ string) *httptest.ResponseRecorder
}

// schicke lädt ein Paket hoch.
func (p paketTuer) schicke(t *testing.T, datei []byte, passwort, probelauf string) *httptest.ResponseRecorder {
	t.Helper()
	var koerper strings.Builder
	mw := multipart.NewWriter(&koerper)
	teil, err := mw.CreateFormFile("file", "Uebernahme.altsoftware")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := teil.Write(datei); err != nil {
		t.Fatal(err)
	}
	for feld, wert := range map[string]string{"passwort": passwort, "probelauf": probelauf} {
		if err := mw.WriteField(feld, wert); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return p.rufe(t, http.MethodPost, "/api/import/altsoftware-paket", koerper.String(), mw.FormDataContentType())
}

// warte fragt den Stand ab, bis der Lauf fertig ist.
func (p paketTuer) warte(t *testing.T) paketStand {
	t.Helper()
	for range 600 {
		rec := p.rufe(t, http.MethodGet, "/api/import/altsoftware-paket", "", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("Stand: Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
		}
		var s paketStand
		if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
			t.Fatalf("Stand unlesbar (%s): %v", rec.Body.String(), err)
		}
		if !s.Laeuft {
			return s
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("der Lauf wurde nicht fertig")
	return paketStand{}
}

// meldung liest den Satz einer abgewiesenen Anfrage.
func meldung(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var antwort struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort unlesbar (%s): %v", rec.Body.String(), err)
	}
	return antwort.Error
}

// paketDerFassung ist ein leeres Paket einer bestimmten Fassung.
func paketDerFassung(t *testing.T, fassung string) []byte {
	t.Helper()
	var puffer bytes.Buffer
	archiv := zip.NewWriter(&puffer)
	w, err := archiv.Create("paket.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(`{"fassung": ` + fassung + `}`)); err != nil {
		t.Fatal(err)
	}
	if err := archiv.Close(); err != nil {
		t.Fatal(err)
	}
	datei, err := backupkrypto.Verschluessele(paketPasswort, puffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return datei
}

func zaehlePaketzeilen(t *testing.T, pool *pgxpool.Pool) [5]int {
	t.Helper()
	var n [5]int
	for i, sql := range []string{
		`SELECT count(*) FROM buecher_titel`, `SELECT count(*) FROM buecher_exemplare`,
		`SELECT count(*) FROM schueler`, `SELECT count(*) FROM ausleihen`, `SELECT count(*) FROM schueler_fotos`,
	} {
		n[i] = pgtest.ZaehleZeilen(t, pool, sql)
	}
	return n
}

func TestAltsoftwarePaket_UeberDieTuer(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	t.Setenv(crypto.SchluesselVariable, "12345678901234567890123456789012")
	adminID, _, rufe := importWelt(t, pool)
	tuer := paketTuer{rufe}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE aktion = 'ALTSOFTWARE_IMPORT'`)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM system_einstellungen WHERE schluessel = '`+altsoftware.ErgebnisSchluessel+`'`)
	})
	paket := bauePaket(t, paketPasswort)
	ergebnisAbgelegt := func() int {
		return pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM system_einstellungen WHERE schluessel = $1`, altsoftware.ErgebnisSchluessel)
	}

	if rec := tuer.rufe(t, http.MethodGet, "/api/import/altsoftware-paket/protokoll", "", ""); rec.Code != http.StatusNotFound {
		t.Errorf("Protokoll vor dem ersten Lauf: Status %d, erwartet 404", rec.Code)
	}
	if s := tuer.warte(t); !s.Leer || s.Ergebnis != nil {
		t.Errorf("Stand eines leeren Programms: leer %v, Ergebnis %v, erwartet true und keins", s.Leer, s.Ergebnis)
	}

	for name, f := range map[string]struct {
		datei               []byte
		passwort, probelauf string
		status              int
		satz                string
	}{
		"ohne Passwort":               {paket, "", "true", http.StatusBadRequest, "Passwort des Pakets eingeben"},
		"falsches Passwort":           {paket, "ein anderes", "true", http.StatusBadRequest, "Das Passwort passt nicht"},
		"andere Datei":                {[]byte("PK eine Excel-Datei"), paketPasswort, "true", http.StatusBadRequest, "kein Paket aus der bisherigen Bibliothekssoftware"},
		"Paket einer anderen Fassung": {paketDerFassung(t, "1"), paketPasswort, "true", http.StatusBadRequest, "gehört zu einer anderen Version des Programms"},
		"Übernahme ohne Probelauf":    {paket, paketPasswort, "false", http.StatusConflict, "zuerst den Probelauf"},
		"Übernahme mit anderer Datei": {bauePaket(t, paketPasswort), paketPasswort, "false", http.StatusConflict, "zuerst den Probelauf"},
	} {
		rec := tuer.schicke(t, f.datei, f.passwort, f.probelauf)
		if rec.Code != f.status || !strings.Contains(meldung(t, rec), f.satz) {
			t.Errorf("%s: Status %d, „%s“, erwartet %d und „%s“", name, rec.Code, meldung(t, rec), f.status, f.satz)
		}
		if s := tuer.warte(t); s.Ergebnis != nil {
			t.Errorf("%s: Es lief ein Lauf an, erwartet keinen", name)
		}
	}

	if rec := tuer.schicke(t, paket, paketPasswort, "true"); rec.Code != http.StatusAccepted {
		t.Fatalf("Probelauf: Status %d, erwartet 202: %s", rec.Code, rec.Body.String())
	}
	s := tuer.warte(t)
	pruefePaketErgebnis(t, s, true)
	if !s.Leer {
		t.Error("nach dem Probelauf gilt das Programm als belegt, erwartet leer")
	}
	if n := zaehlePaketzeilen(t, pool); n != ([5]int{}) {
		t.Errorf("nach dem Probelauf stehen %v Zeilen in der Datenbank, erwartet keine", n)
	}
	if ergebnisAbgelegt() != 0 {
		t.Error("der Probelauf legt ein Ergebnis für die Selbstprüfung ab, erwartet keins")
	}
	rec := tuer.rufe(t, http.MethodGet, "/api/import/altsoftware-paket/protokoll", "", "")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Disposition"), "inline") ||
		!strings.Contains(rec.Body.String(), "altsoftware_id=") {
		t.Errorf("Protokoll: Status %d, %q, erwartet 200 im Tab mit den Zeilen des Laufs", rec.Code, rec.Header().Get("Content-Disposition"))
	}
	// Das Protokoll kann Namen nennen; der Browser darf es nicht ablegen.
	if kopf := rec.Header().Get("Cache-Control"); !strings.Contains(kopf, "no-store") {
		t.Errorf("Protokoll: Cache-Control %q, erwartet no-store", kopf)
	}

	if rec := tuer.schicke(t, paket, paketPasswort, "false"); rec.Code != http.StatusAccepted {
		t.Fatalf("Übernahme: Status %d, erwartet 202: %s", rec.Code, rec.Body.String())
	}
	s = tuer.warte(t)
	pruefePaketErgebnis(t, s, false)
	if s.Leer {
		t.Error("nach der Übernahme gilt das Programm als leer, erwartet belegt")
	}
	// Ein neu gestarteter Server kennt kein Ergebnis mehr; nur die Datenbank sagt noch, dass die
	// Übernahme hier nichts zu suchen hat.
	_, _, neugestartet := importWelt(t, pool)
	if s := (paketTuer{neugestartet}).warte(t); s.Leer || s.Ergebnis != nil {
		t.Errorf("Stand nach einem Neustart: leer %v, Ergebnis %v, erwartet false und keins", s.Leer, s.Ergebnis)
	}
	if n := zaehlePaketzeilen(t, pool); n != ([5]int{2, 3, 1, 3, 1}) {
		t.Errorf("nach der Übernahme stehen %v Zeilen in der Datenbank, erwartet 2, 3, 1, 3, 1", n)
	}
	if ergebnisAbgelegt() != 1 {
		t.Error("die Übernahme legt kein Ergebnis für die Selbstprüfung ab")
	}
	if n := pgtest.ZaehleZeilen(t, pool,
		`SELECT count(*) FROM audit_logs WHERE aktion = 'ALTSOFTWARE_IMPORT' AND admin_id = $1 AND ip_adresse <> ''`, adminID); n != 1 {
		t.Errorf("%d Einträge im Protokoll der Verwaltung mit Bearbeiter und Adresse, erwartet 1", n)
	}

	// Das Foto kommt an der Tür heraus, an der die Theke es holt, über die Nummer der Karte.
	foto := tuer.rufe(t, http.MethodGet, "/api/schueler/B00000002001/photo", "", "")
	if foto.Code != http.StatusOK || !bytes.Equal(foto.Body.Bytes(), probePaketfoto) {
		t.Errorf("Foto an der Theke: Status %d, %d Byte, erwartet das Bild aus dem Paket", foto.Code, foto.Body.Len())
	}

	// Wer das Recht der Einrichtung nicht hat, kommt an keine der drei Türen, auch nicht ans Protokoll
	// eines fertigen Laufs.
	setzeRolle := func(rolle string) {
		t.Helper()
		if _, err := pool.Exec(context.Background(), `UPDATE benutzer SET rolle = $2::benutzer_rolle WHERE id = $1`, adminID, rolle); err != nil {
			t.Fatalf("Rolle setzen: %v", err)
		}
	}
	setzeRolle("mitarbeiter")
	for _, f := range [][2]string{{http.MethodGet, "/api/import/altsoftware-paket"},
		{http.MethodGet, "/api/import/altsoftware-paket/protokoll"}, {http.MethodPost, "/api/import/altsoftware-paket"}} {
		if rec := tuer.rufe(t, f[0], f[1], "", ""); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s als Mitarbeiter: Status %d, erwartet 403", f[0], f[1], rec.Code)
		}
	}
	setzeRolle("admin")

	// Ein zweites Mal hält die belegte Datenbank an, mit und ohne Probelauf.
	rec = tuer.schicke(t, paket, paketPasswort, "true")
	if rec.Code != http.StatusConflict || !strings.Contains(meldung(t, rec), "2 Titel, 3 Exemplare, 1 Schüler und 3 Ausleihen") {
		t.Errorf("Probelauf nach der Übernahme: Status %d, „%s“, erwartet 409 mit den Zahlen", rec.Code, meldung(t, rec))
	}
	if rec = tuer.schicke(t, paket, paketPasswort, "false"); rec.Code != http.StatusConflict {
		t.Errorf("zweite Übernahme: Status %d, erwartet 409", rec.Code)
	}
	tuer.warte(t)
	if n := zaehlePaketzeilen(t, pool); n != ([5]int{2, 3, 1, 3, 1}) {
		t.Errorf("nach dem zweiten Versuch stehen %v Zeilen in der Datenbank, erwartet dieselben", n)
	}
}

func pruefePaketErgebnis(t *testing.T, s paketStand, probelauf bool) {
	t.Helper()
	if s.Ergebnis == nil {
		t.Fatal("der Stand nennt kein Ergebnis")
	}
	e := *s.Ergebnis
	if e.Probelauf != probelauf || e.Meldung != "" || !e.Vollstaendig || e.Fehler != 0 || e.Erstellt.IsZero() {
		t.Errorf("Ergebnis = Probelauf %v, Meldung %q, vollständig %v, %d Fehler, erwartet %v, keine, true, 0",
			e.Probelauf, e.Meldung, e.Vollstaendig, e.Fehler, probelauf)
	}
	if e.Titel != 2 || e.Exemplare != 3 || e.ExemplareBestellt != 1 || e.ExemplareGesperrt != 1 || e.ExemplareBedarf != 1 {
		t.Errorf("Bestand = %d Titel, %d Exemplare, %d bestellt, %d gesperrt, %d Bedarf, erwartet 2, 3, 1, 1, 1",
			e.Titel, e.Exemplare, e.ExemplareBestellt, e.ExemplareGesperrt, e.ExemplareBedarf)
	}
	if e.Schueler != 1 || e.Kollegium != 1 || e.Fotos != 1 || e.FotosFehlen != 0 || e.Ausleihen != 1 {
		t.Errorf("Leser = %d Schüler, %d Kollegium, %d Fotos, %d ohne Foto, %d Ausleihen, erwartet 1, 1, 1, 0, 1",
			e.Schueler, e.Kollegium, e.Fotos, e.FotosFehlen, e.Ausleihen)
	}
	// Die Altdaten zählen jede Zeile des Pakets außer den Karten: 2 Titel, 4 Exemplare, 2 Leser, je 2
	// Gruppen und Obergruppen, 1 Verleih, 2 frühere, 1 Abgang, 1 Bestellung.
	if e.AusleihenFrueher != 2 || e.Ausgesondert != 1 || e.Bestellungen != 1 || e.AltdatenZeilen != 17 {
		t.Errorf("Vergangenes = %d frühere Ausleihen, %d ausgesonderte Bücher, %d Bestellungen, %d weitere Zeilen, erwartet 2, 1, 1, 17",
			e.AusleihenFrueher, e.Ausgesondert, e.Bestellungen, e.AltdatenZeilen)
	}
}

// Bricht der schreibende Lauf ab, ist nichts geschrieben, der Stand sagt es, und die Datei braucht
// einen neuen Probelauf.
func TestAltsoftwarePaket_AbbruchSchreibtNichts(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	t.Setenv(crypto.SchluesselVariable, "12345678901234567890123456789012")
	_, _, rufe := importWelt(t, pool)
	tuer := paketTuer{rufe}
	ctx := context.Background()
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE aktion = 'ALTSOFTWARE_IMPORT'`)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM system_einstellungen WHERE schluessel = '`+altsoftware.ErgebnisSchluessel+`'`)
	})
	paket := bauePaket(t, paketPasswort)
	if rec := tuer.schicke(t, paket, paketPasswort, "true"); rec.Code != http.StatusAccepted {
		t.Fatalf("Probelauf: Status %d, erwartet 202: %s", rec.Code, rec.Body.String())
	}
	tuer.warte(t)

	if _, err := pool.Exec(ctx, `
		CREATE FUNCTION test_paket_bricht_ab() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'abbruch im test' USING ERRCODE = '57014'; END $$;
		CREATE TRIGGER test_paket_bricht_ab BEFORE INSERT ON ausleihen
		FOR EACH ROW EXECUTE FUNCTION test_paket_bricht_ab();`); err != nil {
		t.Fatalf("Abbruch vorbereiten: %v", err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DROP TRIGGER IF EXISTS test_paket_bricht_ab ON ausleihen; DROP FUNCTION IF EXISTS test_paket_bricht_ab()`)
	})
	if rec := tuer.schicke(t, paket, paketPasswort, "false"); rec.Code != http.StatusAccepted {
		t.Fatalf("Übernahme: Status %d, erwartet 202: %s", rec.Code, rec.Body.String())
	}
	s := tuer.warte(t)
	if s.Ergebnis == nil || s.Ergebnis.Vollstaendig || !strings.Contains(s.Ergebnis.Meldung, "Es ist nichts geschrieben") {
		t.Errorf("Ergebnis des abgebrochenen Laufs = %+v, erwartet eine Meldung", s.Ergebnis)
	}
	if n := zaehlePaketzeilen(t, pool); n != ([5]int{}) {
		t.Errorf("nach dem Abbruch stehen %v Zeilen in der Datenbank, erwartet keine", n)
	}
	if rec := tuer.schicke(t, paket, paketPasswort, "false"); rec.Code != http.StatusConflict {
		t.Errorf("Übernahme nach dem Abbruch ohne neuen Probelauf: Status %d, erwartet 409", rec.Code)
	}
}
