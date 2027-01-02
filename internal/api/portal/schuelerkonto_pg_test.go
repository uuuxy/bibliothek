package portal_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/ldaptest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/routertest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	schuelerkontoPfad     = "/api/public/schuelerkonto"
	schuelerAnmeldenPfad  = schuelerkontoPfad + "/anmelden"
	schuelerVormerkenPfad = schuelerkontoPfad + "/vormerkungen"
)

func schuelerVerlaengernPfad(ausleiheID string) string {
	return schuelerkontoPfad + "/ausleihen/" + ausleiheID + "/verlaengern"
}

// schuelerkontoFall ist der ganze Router mit eingeschaltetem Schülerkonto und einem
// Verzeichnisdienst, der Mia (7a, in der Leserdatei) und Ole (nicht in der Leserdatei) kennt.
type schuelerkontoFall struct {
	pool    *pgxpool.Pool
	router  http.Handler
	sitzung string
	mia     string
}

func legeSchuelerkontoFallAn(t *testing.T) schuelerkontoFall {
	t.Helper()
	const miaDN, oleDN = "cn=mia,ou=schueler,dc=schule,dc=test", "cn=ole,ou=schueler,dc=schule,dc=test"
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	testdaten.SchalteSchuelerkontoEin(t, pool)
	ldaptest.Starte(t, &ldaptest.Verzeichnis{
		Treffer: func(_, filter string) []string {
			switch filter {
			case "(sAMAccountName=mia.muster)":
				return []string{miaDN}
			case "(sAMAccountName=ole.ohne)":
				return []string{oleDN}
			}
			return nil
		},
		Passwoerter: map[string]string{miaDN: "geheim-mia", oleDN: "geheim-ole"},
		Felder: map[string]map[string]string{
			miaDN: {"givenName": "Mia Sophie", "sn": "Muster", "streetAddress": "07A"},
			oleDN: {"givenName": "Ole", "sn": "Ohne", "streetAddress": "07A"},
		},
	})
	_, sitzung, router := routertest.MitSitzung(t, pool, "schuelerkonto@schule.example", "Test", "Admin")
	return schuelerkontoFall{
		pool: pool, router: router, sitzung: sitzung,
		mia: testdaten.LegeSchuelerMitNamenAn(t, pool, "SK-MIA", "Mia", "Muster", "07A", 2031),
	}
}

// rufe schickt eine Anfrage mit dem Token des Schülerkontos; ohne Token bleibt sie unangemeldet.
func (f schuelerkontoFall) rufe(methode, pfad, rumpf, token string) *httptest.ResponseRecorder {
	req := tuertest.MitCSRF(httptest.NewRequest(methode, pfad, strings.NewReader(rumpf)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	return rec
}

func (f schuelerkontoFall) meldeAn(t *testing.T) (token string) {
	t.Helper()
	rec := f.rufe(http.MethodPost, schuelerAnmeldenPfad, `{"benutzername":"mia.muster","passwort":"geheim-mia"}`, "")
	var antwort struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil || rec.Code != http.StatusOK || antwort.Token == "" {
		t.Fatalf("Anmeldung = %d %s (%v), erwartet ein Token", rec.Code, rec.Body.String(), err)
	}
	return antwort.Token
}

// legeVerliehenAn legt einen Titel des Katalogs an, dessen einziges Exemplar der Leser hat.
func (f schuelerkontoFall) legeVerliehenAn(t *testing.T, titel, leserID string, frist time.Time) (titelID string) {
	t.Helper()
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, f.pool, leserID, titel, frist)
	if err := f.pool.QueryRow(context.Background(), `SELECT e.titel_id FROM ausleihen a
		JOIN buecher_exemplare e ON e.id = a.exemplar_id WHERE a.id = $1`, ausleihe).Scan(&titelID); err != nil {
		t.Fatalf("Titel der Ausleihe lesen: %v", err)
	}
	return titelID
}

// kontoZeilen liest aus der Antwort, was die Seite in welcher Reihenfolge zeigt. Ein Feld, das hier
// nicht steht, macht den Test rot: Die Antwort erscheint an Rechnern, die viele benutzen, und trägt
// weder die Notiz der Bibliothek noch bei einer Vormerkung die Nummer eines Exemplars.
func kontoZeilen(t *testing.T, rec *httptest.ResponseRecorder) (name, klasse string, ausleihen, vormerkungen []string) {
	t.Helper()
	type bild struct {
		ISBN     string `json:"isbn"`
		CoverURL string `json:"cover_url"`
	}
	var konto struct {
		Name      string `json:"name"`
		Klasse    string `json:"klasse"`
		Ausleihen []struct {
			bild
			AusleiheID     string    `json:"ausleihe_id"`
			BarcodeID      string    `json:"barcode_id"`
			Titel          string    `json:"titel"`
			IstGeraet      bool      `json:"ist_geraet"`
			RueckgabeFrist time.Time `json:"rueckgabe_frist"`
			GesuchtSeit    time.Time `json:"gesucht_seit"`

			Verlaengerbarkeit string `json:"verlaengerbarkeit"`
			Verlaengerungen   int    `json:"verlaengerungen"`
			NochVerlaengerbar int    `json:"noch_verlaengerbar"`
		} `json:"ausleihen"`
		Vormerkungen []struct {
			bild
			ID                string    `json:"id"`
			TitelID           string    `json:"titel_id"`
			Titel             string    `json:"titel"`
			ErstelltAm        time.Time `json:"erstellt_am"`
			Status            string    `json:"status"`
			BereitgestelltBis time.Time `json:"bereitgestellt_bis"`
		} `json:"vormerkungen"`
	}
	leser := json.NewDecoder(rec.Body)
	leser.DisallowUnknownFields()
	if err := leser.Decode(&konto); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("Schülerkonto = %d, %v", rec.Code, err)
	}
	for _, a := range konto.Ausleihen {
		zeile := a.Titel + " " + a.BarcodeID
		if !a.GesuchtSeit.IsZero() {
			zeile += " gesucht"
		}
		ausleihen = append(ausleihen, zeile)
	}
	for _, v := range konto.Vormerkungen {
		vormerkungen = append(vormerkungen, v.Titel+" "+v.Status)
	}
	return konto.Name, konto.Klasse, ausleihen, vormerkungen
}

// Der Weg eines Kindes am Katalog: anmelden, die eigenen Ausleihen sehen (was zuerst zurück muss,
// zuerst), ein verliehenes Buch vormerken und die Vormerkung wieder löschen. Von anderen Lesern
// steht nichts dabei.
func TestSchuelerkonto_AnmeldenSehenVormerkenLoeschen(t *testing.T) {
	f := legeSchuelerkontoFallAn(t)
	tom := testdaten.LegeSchuelerAn(t, f.pool, "SK-TOM", "Tom", "07A")
	jetzt := time.Now()
	f.legeVerliehenAn(t, "Später fällig", f.mia, jetzt.AddDate(0, 0, 20))
	eigenes := f.legeVerliehenAn(t, "Bald fällig", f.mia, jetzt.AddDate(0, 0, 2))
	// Zuletzt ausgeliehen, aber weder zuerst noch zuletzt fällig.
	gesucht := f.legeVerliehenAn(t, "Dazwischen fällig", f.mia, jetzt.AddDate(0, 0, 9))
	if _, err := f.pool.Exec(t.Context(), `UPDATE ausleihen SET gesucht_seit = now()
		WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE titel_id = $1)`, gesucht); err != nil {
		t.Fatalf("als gesucht melden: %v", err)
	}
	zurueck := f.legeVerliehenAn(t, "Schon zurück", f.mia, jetzt.AddDate(0, 0, 1))
	if _, err := f.pool.Exec(t.Context(), `UPDATE ausleihen SET rueckgabe_am = now()
		WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE titel_id = $1)`, zurueck); err != nil {
		t.Fatalf("zurückgeben: %v", err)
	}
	fremdes := f.legeVerliehenAn(t, "Bei Tom", tom, jetzt.AddDate(0, 0, 5))
	konten := func() (konten, sitzungen int) {
		t.Helper()
		if err := f.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM benutzer),
			(SELECT count(*) FROM sitzungen)`).Scan(&konten, &sitzungen); err != nil {
			t.Fatalf("Konten zählen: %v", err)
		}
		return konten, sitzungen
	}
	kontenVorher, sitzungenVorher := konten()
	token := f.meldeAn(t)
	if n, s := konten(); n != kontenVorher || s != sitzungenVorher {
		t.Errorf("nach der Anmeldung %d Konten und %d Sitzungen, erwartet weiter %d und %d", n, s, kontenVorher, sitzungenVorher)
	}

	name, klasse, ausleihen, vormerkungen := kontoZeilen(t, f.rufe(http.MethodGet, schuelerkontoPfad, "", token))
	if name != "Mia Muster" || klasse != "07A" {
		t.Errorf("angemeldet ist %q, Klasse %q, erwartet Mia Muster, 07A", name, klasse)
	}
	if diff := cmp.Diff([]string{"Bald fällig BC-Bald fällig", "Dazwischen fällig BC-Dazwischen fällig gesucht", "Später fällig BC-Später fällig"}, ausleihen); diff != "" {
		t.Errorf("Ausleihen (-erwartet +ist):\n%s", diff)
	}
	if len(vormerkungen) != 0 {
		t.Errorf("Vormerkungen = %v, erwartet keine", vormerkungen)
	}

	merkeVor := func(titelID string) *httptest.ResponseRecorder {
		return f.rufe(http.MethodPost, schuelerVormerkenPfad, `{"titel_id":"`+titelID+`"}`, token)
	}
	rec := merkeVor(fremdes)
	var neu struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &neu); err != nil || rec.Code != http.StatusCreated || neu.ID == "" {
		t.Fatalf("Vormerken = %d %s (%v), erwartet 201 mit Kennung", rec.Code, rec.Body.String(), err)
	}
	if _, _, _, vormerkungen = kontoZeilen(t, f.rufe(http.MethodGet, schuelerkontoPfad, "", token)); !cmp.Equal(vormerkungen, []string{"Bei Tom wartend"}) {
		t.Errorf("Vormerkungen = %v, erwartet „Bei Tom“", vormerkungen)
	}

	lernmittel := testdaten.LegeLernmittelAn(t, f.pool, "Schulbuch 7")
	for _, fall := range []struct {
		name, titelID string
		status        int
		meldung       string
	}{
		{"zweimal", fremdes, http.StatusConflict, "Dieses Buch hast du schon reserviert"},
		{"selbst ausgeliehen", eigenes, http.StatusConflict, "Dieses Buch hast du schon ausgeliehen"},
		{"nicht im Katalog", lernmittel, http.StatusNotFound, "Dieses Buch steht nicht mehr im Katalog"},
	} {
		rec := merkeVor(fall.titelID)
		if got := tuertest.Fehlermeldung(t, rec); rec.Code != fall.status || got != fall.meldung {
			t.Errorf("Vormerken, %s = %d %q, erwartet %d %q", fall.name, rec.Code, got, fall.status, fall.meldung)
		}
	}

	if rec := f.rufe(http.MethodDelete, schuelerVormerkenPfad+"/"+neu.ID, "", token); rec.Code != http.StatusOK {
		t.Errorf("Löschen = %d %s, erwartet 200", rec.Code, rec.Body.String())
	}
	rec = f.rufe(http.MethodDelete, schuelerVormerkenPfad+"/"+neu.ID, "", token)
	if got := tuertest.Fehlermeldung(t, rec); rec.Code != http.StatusNotFound || got != "Diese Reservierung gibt es nicht mehr" {
		t.Errorf("zweites Löschen = %d %q, erwartet 404", rec.Code, got)
	}
}

// Mia verlängert ihr Buch: Die Antwort ist die Ausleihe, wie die Liste sie danach zeigt. Geht es nicht,
// sagt die Antwort in einem Satz, warum. Ein Satz über Tom steht nirgends, nur dass jemand wartet.
func TestSchuelerkonto_Verlaengern(t *testing.T) {
	f := legeSchuelerkontoFallAn(t)
	tom := testdaten.LegeSchuelerAn(t, f.pool, "SK-TOM", "Tom", "07A")
	token := f.meldeAn(t)
	inZehnTagen := schulzeit.TagesEnde(schulzeit.Jetzt().AddDate(0, 0, 10))
	verlaengere := func(ausleiheID string, gezeigt time.Time) *httptest.ResponseRecorder {
		t.Helper()
		return f.rufe(http.MethodPost, schuelerVerlaengernPfad(ausleiheID), `{"frist_bisher":"`+gezeigt.Format(time.RFC3339)+`"}`, token)
	}

	ausleihe := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, "Verlängerbar", inZehnTagen)
	rec := verlaengere(ausleihe, inZehnTagen)
	type zeile struct {
		AusleiheID        string    `json:"ausleihe_id"`
		BarcodeID         string    `json:"barcode_id"`
		RueckgabeFrist    time.Time `json:"rueckgabe_frist"`
		Verlaengerbarkeit string    `json:"verlaengerbarkeit"`
		Verlaengerungen   int       `json:"verlaengerungen"`
		NochVerlaengerbar int       `json:"noch_verlaengerbar"`
	}
	var got zeile
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("Verlängern = %d %s (%v), erwartet 200", rec.Code, rec.Body.String(), err)
	}
	neueFrist := testdaten.LadeFrist(t, f.pool, ausleihe)
	if neueFrist.Before(inZehnTagen.AddDate(0, 0, 21).Add(-time.Hour)) || !got.RueckgabeFrist.Equal(neueFrist) {
		t.Errorf("Frist in der Antwort %v, gespeichert %v, erwartet beide mindestens 21 Tage nach %v", got.RueckgabeFrist, neueFrist, inZehnTagen)
	}
	got.RueckgabeFrist = time.Time{}
	if diff := cmp.Diff(zeile{AusleiheID: ausleihe, BarcodeID: "BC-Verlängerbar", Verlaengerbarkeit: "moeglich", Verlaengerungen: 1, NochVerlaengerbar: 1}, got); diff != "" {
		t.Errorf("Antwort (-erwartet +ist):\n%s", diff)
	}

	lege := func(titel, sql string, frist time.Time, args ...any) string {
		t.Helper()
		id := testdaten.LegeAusleiheMitFristAn(t, f.pool, f.mia, titel, frist)
		if sql != "" {
			if _, err := f.pool.Exec(t.Context(), sql, append([]any{id}, args...)...); err != nil {
				t.Fatalf("%s: %v", titel, err)
			}
		}
		return id
	}
	const vormerken = `INSERT INTO vormerkungen (titel_id, schueler_id) SELECT e.titel_id, $2
		FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id WHERE a.id = $1`
	const inDieAbschlussklasse = `UPDATE leser SET klasse = '10R1' FROM ausleihen a WHERE a.id = $1 AND leser.id = a.schueler_id`
	ueberfaellig := schulzeit.TagesEnde(schulzeit.Jetzt().AddDate(0, 0, -3))
	hinterDenFerien := inZehnTagen.AddDate(2, 0, 0)
	for _, fall := range []struct {
		name, ausleiheID string
		gezeigt          time.Time
		status           int
		meldung          string
	}{
		{"mit der alten Frist", ausleihe, inZehnTagen, http.StatusConflict,
			"Die Frist steht schon auf dem " + neueFrist.In(schulzeit.Zone()).Format("02.01.2006")},
		{"Tom wartet", lege("Begehrt", vormerken, inZehnTagen, tom), inZehnTagen, http.StatusConflict,
			"Ein anderes Kind wartet auf dieses Buch. Bitte gib es pünktlich zurück."},
		{"zweimal verlängert", lege("Lang", `UPDATE ausleihen SET verlaengerungen = 2 WHERE id = $1`, inZehnTagen), inZehnTagen,
			http.StatusConflict, "Öfter kannst du dieses Buch nicht verlängern"},
		{"überfällig", lege("Spät", "", ueberfaellig), ueberfaellig, http.StatusConflict,
			"Dieses Buch ist überfällig. Bitte bring es in die Bibliothek."},
		{"gesucht", lege("Gesucht", `UPDATE ausleihen SET gesucht_seit = now() WHERE id = $1`, inZehnTagen), inZehnTagen,
			http.StatusConflict, "Dieses Buch lässt sich nur an der Theke verlängern"},
		{"gesucht, Frist vorbei", lege("Gesucht und spät", `UPDATE ausleihen SET gesucht_seit = now() WHERE id = $1`, ueberfaellig), ueberfaellig,
			http.StatusConflict, "Dieses Buch lässt sich nur an der Theke verlängern"},
		{"in der Abschlussklasse", lege("Zuletzt", inDieAbschlussklasse, hinterDenFerien), hinterDenFerien,
			http.StatusConflict, "Vor den Sommerferien geht es nicht länger"},
		{"bei Tom", testdaten.LegeAusleiheMitFristAn(t, f.pool, tom, "Bei Tom", inZehnTagen), inZehnTagen,
			http.StatusNotFound, "Dieses Buch ist schon zurückgegeben"},
	} {
		vorher := testdaten.LadeFrist(t, f.pool, fall.ausleiheID)
		rec := verlaengere(fall.ausleiheID, fall.gezeigt)
		if got := tuertest.Fehlermeldung(t, rec); rec.Code != fall.status || got != fall.meldung {
			t.Errorf("Verlängern, %s = %d %q, erwartet %d %q", fall.name, rec.Code, got, fall.status, fall.meldung)
		}
		if nachher := testdaten.LadeFrist(t, f.pool, fall.ausleiheID); !nachher.Equal(vorher) {
			t.Errorf("Verlängern, %s: Frist %v, erwartet unverändert %v", fall.name, nachher, vorher)
		}
	}
	if rec := f.rufe(http.MethodPost, schuelerVerlaengernPfad(ausleihe), `{}`, token); rec.Code != http.StatusBadRequest {
		t.Errorf("Verlängern ohne die gezeigte Frist = %d %s, erwartet 400", rec.Code, rec.Body.String())
	}
}

// Die Seite bietet „Vormerken“ genau dort an, wo die Tür es annimmt: wenn ein Exemplar im Regal steht
// oder auf eins zu warten ist. Sind alle gesperrt, wartete das Kind vergeblich. „Vorgemerkt“ heißt ein
// Buch, das niemand ausgeliehen hat und das doch für andere zurückliegt.
func TestSchuelerkonto_VormerkbarIstWasDieTuerAnnimmt(t *testing.T) {
	f := legeSchuelerkontoFallAn(t)
	tom := testdaten.LegeSchuelerAn(t, f.pool, "SK-TOM", "Tom", "07A")
	token := f.meldeAn(t)
	const frei, verliehen, gesperrt, bestellt = "frei", "verliehen", "gesperrt", "bestellt"
	const abholfach, ausgesondert, fuerTom = "im Abholfach", "ausgesondert", "für Tom zurückzulegen"
	const vergeblich = "Dieses Buch ist zurzeit nicht ausleihbar"
	for i, fall := range []struct {
		exemplare              []string
		vormerkbar, vorgemerkt bool
		meldung                string
	}{
		{[]string{frei}, true, false, ""},
		{[]string{frei, verliehen}, true, false, ""},
		{[]string{verliehen}, true, false, ""},
		{[]string{abholfach}, true, true, ""},
		{[]string{fuerTom}, true, true, ""},
		{[]string{fuerTom, frei}, true, false, ""},
		{[]string{fuerTom, verliehen}, true, false, ""},
		{[]string{gesperrt}, false, false, vergeblich},
		{[]string{gesperrt, verliehen}, true, false, ""},
		{[]string{gesperrt, bestellt}, true, false, ""},
		{[]string{gesperrt, ausgesondert}, false, false, vergeblich},
		// Verliehen gesperrt: Bei der Rückgabe geht es nicht ins Abholfach.
		{[]string{verliehen + " und " + gesperrt}, false, false, vergeblich},
	} {
		t.Run(strings.Join(fall.exemplare, " + "), func(t *testing.T) {
			name := fmt.Sprintf("Wartebuch%d", i)
			titel := testdaten.LegeTitelAn(t, f.pool, name)
			for j, stand := range fall.exemplare {
				barcode := fmt.Sprintf("SK-W%d-%d", i, j)
				if stand == bestellt {
					testdaten.LegeExemplarImZulaufAn(t, f.pool, titel, barcode)
					continue
				}
				id := testdaten.LegeExemplarAn(t, f.pool, titel, barcode, !strings.Contains(stand, gesperrt), "")
				if strings.Contains(stand, verliehen) {
					testdaten.LegeAusleiheVorZweiTagenAn(t, f.pool, id, tom)
				}
				if stand == ausgesondert {
					if _, err := f.pool.Exec(t.Context(), `
						UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'VERLUST'
						WHERE id = $1`, id); err != nil {
						t.Fatalf("aussondern: %v", err)
					}
				}
				if stand == abholfach {
					if _, err := f.pool.Exec(t.Context(), `
						INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
						VALUES ($1, $2, 'abholbereit', $3, now() + interval '2 days')`, titel, tom, id); err != nil {
						t.Fatalf("ins Abholfach legen: %v", err)
					}
				}
				if stand == fuerTom {
					if _, err := f.pool.Exec(t.Context(), `INSERT INTO vormerkungen (titel_id, schueler_id) VALUES ($1, $2)`, titel, tom); err != nil {
						t.Fatalf("für Tom vormerken: %v", err)
					}
				}
			}
			var treffer []struct {
				Vormerkbar bool `json:"vormerkbar"`
				Vorgemerkt bool `json:"vorgemerkt"`
			}
			rec := f.rufe(http.MethodGet, "/api/public/opac/suche?q="+name, "", "")
			if err := json.Unmarshal(rec.Body.Bytes(), &treffer); err != nil || len(treffer) != 1 {
				t.Fatalf("Suche = %d %s (%v), erwartet einen Treffer", rec.Code, rec.Body.String(), err)
			}
			if treffer[0].Vormerkbar != fall.vormerkbar {
				t.Errorf("vormerkbar = %v, erwartet %v", treffer[0].Vormerkbar, fall.vormerkbar)
			}
			if treffer[0].Vorgemerkt != fall.vorgemerkt {
				t.Errorf("vorgemerkt = %v, erwartet %v", treffer[0].Vorgemerkt, fall.vorgemerkt)
			}
			rec = f.rufe(http.MethodPost, schuelerVormerkenPfad, `{"titel_id":"`+titel+`"}`, token)
			if fall.vormerkbar {
				if rec.Code != http.StatusCreated {
					t.Errorf("Vormerken = %d %s, erwartet 201", rec.Code, rec.Body.String())
				}
				// Sonst stünde Mia beim sechsten Fall an ihrer Höchstzahl.
				if _, err := f.pool.Exec(t.Context(), `DELETE FROM vormerkungen WHERE schueler_id = $1`, f.mia); err != nil {
					t.Fatalf("Vormerkung wieder löschen: %v", err)
				}
				return
			}
			if got := tuertest.Fehlermeldung(t, rec); rec.Code != http.StatusConflict || got != fall.meldung {
				t.Errorf("Vormerken = %d %q, erwartet 409 %q", rec.Code, got, fall.meldung)
			}
		})
	}
}

// Ein Schüler merkt höchstens so viele Bücher vor, wie er ausleihen darf.
func TestSchuelerkonto_HoechstensSovieleVormerkungenWieAusleihen(t *testing.T) {
	f := legeSchuelerkontoFallAn(t)
	ctx := context.Background()
	if _, err := f.pool.Exec(ctx, `INSERT INTO system_einstellungen (schluessel, wert) VALUES ('max_ausleihen_schueler', '1')
		ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`); err != nil {
		t.Fatalf("Höchstzahl setzen: %v", err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, f.pool, `DELETE FROM system_einstellungen WHERE schluessel = 'max_ausleihen_schueler'`)
	})
	tom := testdaten.LegeSchuelerAn(t, f.pool, "SK-TOM", "Tom", "07A")
	frist := time.Now().AddDate(0, 0, 5)
	token := f.meldeAn(t)

	erstes, zweites := f.legeVerliehenAn(t, "Erstes", tom, frist), f.legeVerliehenAn(t, "Zweites", tom, frist)
	if rec := f.rufe(http.MethodPost, schuelerVormerkenPfad, `{"titel_id":"`+erstes+`"}`, token); rec.Code != http.StatusCreated {
		t.Fatalf("erste Vormerkung = %d %s, erwartet 201", rec.Code, rec.Body.String())
	}
	rec := f.rufe(http.MethodPost, schuelerVormerkenPfad, `{"titel_id":"`+zweites+`"}`, token)
	const want = "Mehr Bücher kannst du nicht reservieren. Lösche zuerst eine andere Reservierung."
	if got := tuertest.Fehlermeldung(t, rec); rec.Code != http.StatusConflict || got != want {
		t.Errorf("zweite Vormerkung = %d %q, erwartet 409 %q", rec.Code, got, want)
	}
}

// Stimmt das Passwort und fehlt der Schüler in der Leserdatei, sagt die Antwort, wohin er geht, und
// stellt kein Token aus.
func TestSchuelerkonto_OhneTrefferInDerLeserdatei(t *testing.T) {
	f := legeSchuelerkontoFallAn(t)
	rec := f.rufe(http.MethodPost, schuelerAnmeldenPfad, `{"benutzername":"ole.ohne","passwort":"geheim-ole"}`, "")
	const want = "Dein Passwort stimmt, aber wir finden dich nicht eindeutig in der Leserdatei. Bitte komm in die Bibliothek."
	if got := tuertest.Fehlermeldung(t, rec); rec.Code != http.StatusForbidden || got != want {
		t.Errorf("Anmeldung = %d %q, erwartet 403 %q", rec.Code, got, want)
	}
}

// Was im Abholfach liegt, steht oben, auch wenn das Kind auf anderes länger wartet: Die Abholfrist
// läuft.
func TestSchuelerkonto_BereitliegendesStehtOben(t *testing.T) {
	f := legeSchuelerkontoFallAn(t)
	tom := testdaten.LegeSchuelerAn(t, f.pool, "SK-TOM", "Tom", "07A")
	frist := time.Now().AddDate(0, 0, 5)
	wartet := f.legeVerliehenAn(t, "Wartet lange", tom, frist)
	bereit := testdaten.LegeTitelAn(t, f.pool, "Liegt bereit")
	exemplar := testdaten.LegeExemplarAn(t, f.pool, bereit, "SK-BEREIT", true, "")
	if _, err := f.pool.Exec(t.Context(), `
		INSERT INTO vormerkungen (titel_id, schueler_id, status, erstellt_am, bereitgestellt_exemplar_id, bereitgestellt_bis)
		VALUES ($1, $3, 'wartend', now() - interval '9 days', NULL, NULL),
		       ($2, $3, 'abholbereit', now() - interval '1 day', $4, now() + interval '2 days')`,
		wartet, bereit, f.mia, exemplar); err != nil {
		t.Fatalf("Vormerkungen anlegen: %v", err)
	}
	_, _, _, got := kontoZeilen(t, f.rufe(http.MethodGet, schuelerkontoPfad, "", f.meldeAn(t)))
	if diff := cmp.Diff([]string{"Liegt bereit abholbereit", "Wartet lange wartend"}, got); diff != "" {
		t.Errorf("Vormerkungen (-erwartet +ist):\n%s", diff)
	}
}

// Von der Vormerkung eines anderen erfährt ein Schüler nicht, dass es sie gibt, und sie bleibt.
func TestSchuelerkonto_FremdeVormerkungBleibt(t *testing.T) {
	f := legeSchuelerkontoFallAn(t)
	tom := testdaten.LegeSchuelerAn(t, f.pool, "SK-TOM", "Tom", "07A")
	titel := f.legeVerliehenAn(t, "Bei Mia", f.mia, time.Now().AddDate(0, 0, 5))
	var fremde string
	if err := f.pool.QueryRow(t.Context(), `INSERT INTO vormerkungen (titel_id, schueler_id) VALUES ($1, $2) RETURNING id`,
		titel, tom).Scan(&fremde); err != nil {
		t.Fatalf("Vormerkung von Tom anlegen: %v", err)
	}
	rec := f.rufe(http.MethodDelete, schuelerVormerkenPfad+"/"+fremde, "", f.meldeAn(t))
	if got := tuertest.Fehlermeldung(t, rec); rec.Code != http.StatusNotFound || got != "Diese Reservierung gibt es nicht mehr" {
		t.Errorf("fremde Vormerkung löschen = %d %q, erwartet 404", rec.Code, got)
	}
	var n int
	if err := f.pool.QueryRow(t.Context(), `SELECT count(*) FROM vormerkungen WHERE id = $1`, fremde).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d Vormerkungen von Tom (%v), erwartet weiter eine", n, err)
	}
}

// Hinter das Schülerkonto kommt nur sein Token: nicht ohne, nicht mit der Sitzung eines
// Administrators, nicht nach dem Abgang von der Schule. Umgekehrt öffnet das Token keine Tür des
// Personals.
func TestSchuelerkonto_NurMitEigenemToken(t *testing.T) {
	f := legeSchuelerkontoFallAn(t)
	token := f.meldeAn(t)
	tueren := []struct{ methode, pfad string }{
		{http.MethodGet, schuelerkontoPfad},
		{http.MethodPost, schuelerVormerkenPfad},
		{http.MethodPost, schuelerVerlaengernPfad("11111111-1111-4111-8111-111111111111")},
		{http.MethodDelete, schuelerVormerkenPfad + "/11111111-1111-4111-8111-111111111111"},
	}
	pruefeAbgewiesen := func(fall, token string) {
		t.Helper()
		for _, tuer := range tueren {
			if rec := f.rufe(tuer.methode, tuer.pfad, "{}", token); rec.Code != http.StatusUnauthorized {
				t.Errorf("%s: %s %s = %d %s, erwartet 401", fall, tuer.methode, tuer.pfad, rec.Code, rec.Body.String())
			}
		}
	}
	pruefeAbgewiesen("ohne Token", "")
	pruefeAbgewiesen("Sitzung des Personals als Token", f.sitzung)
	alsPersonal := tuertest.RouterAufruf(f.router, f.sitzung)
	for _, tuer := range tueren {
		if rec := alsPersonal(t, tuer.methode, tuer.pfad, "{}"); rec.Code != http.StatusUnauthorized {
			t.Errorf("Sitzung des Personals: %s %s = %d, erwartet 401", tuer.methode, tuer.pfad, rec.Code)
		}
	}
	alsSchueler := tuertest.RouterAufruf(f.router, token)
	for _, pfad := range []string{"/api/schueler", "/api/auth/me", "/api/einstellungen/sitzung"} {
		if rec := alsSchueler(t, http.MethodGet, pfad, ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("Token des Schülerkontos als Sitzung: GET %s = %d, erwartet 401", pfad, rec.Code)
		}
	}

	if _, err := f.pool.Exec(context.Background(), `UPDATE leser SET ist_abgaenger = true WHERE id = $1`, f.mia); err != nil {
		t.Fatalf("Mia verlässt die Schule: %v", err)
	}
	pruefeAbgewiesen("Schülerin nicht mehr an der Schule", token)
}

// Das Schülerkonto gibt es nur, wenn die Schule es einschaltet und ein Verzeichnisdienst
// eingetragen ist; sonst bietet der Katalog es nicht an, und keine seiner Türen antwortet.
func TestSchuelerkonto_NurEingeschaltetUndMitVerzeichnisdienst(t *testing.T) {
	f := legeSchuelerkontoFallAn(t)
	token := f.meldeAn(t)
	pruefe := func(fall string, offen bool) {
		t.Helper()
		var schule struct {
			Schuelerkonto bool `json:"schuelerkonto"`
		}
		rec := f.rufe(http.MethodGet, "/api/public/schule", "", "")
		if err := json.Unmarshal(rec.Body.Bytes(), &schule); err != nil || schule.Schuelerkonto != offen {
			t.Errorf("%s: GET /api/public/schule = %s (%v), erwartet schuelerkonto=%v", fall, rec.Body.String(), err, offen)
		}
		if offen {
			return
		}
		for _, rec := range []*httptest.ResponseRecorder{
			f.rufe(http.MethodPost, schuelerAnmeldenPfad, `{"benutzername":"mia.muster","passwort":"geheim-mia"}`, ""),
			f.rufe(http.MethodGet, schuelerkontoPfad, "", token),
		} {
			if got := tuertest.Fehlermeldung(t, rec); rec.Code != http.StatusNotFound || got != "Das Schülerkonto ist nicht eingeschaltet" {
				t.Errorf("%s: Antwort %d %q, erwartet 404", fall, rec.Code, got)
			}
		}
	}
	pruefe("eingeschaltet", true)
	if _, err := f.pool.Exec(context.Background(), `UPDATE system_einstellungen SET wert = 'false' WHERE schluessel = 'schuelerkonto_aktiv'`); err != nil {
		t.Fatalf("Schülerkonto ausschalten: %v", err)
	}
	pruefe("ausgeschaltet", false)
	testdaten.SchalteSchuelerkontoEin(t, f.pool)
	t.Setenv("LDAP_URL", "")
	pruefe("ohne Verzeichnisdienst", false)
}
