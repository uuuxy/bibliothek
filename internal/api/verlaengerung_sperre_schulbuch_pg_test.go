package api

import (
	"context"
	"encoding/json"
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
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Sperre, die das Programm den Ehemaligen setzt, hält beim Schulbuch auch die Verlängerung
// nicht an; entschieden ist: „Der Satz der Schule gilt auch für die Ehemaligen, und auch bei
// der Verlängerung." Geprüft an den vier Stellen, die die Frist einer offenen Ausleihe
// umschreiben (die einzigen UPDATE auf rueckgabe_frist): Einzelverlängerung, Frist von Hand,
// Klassenverlängerung, LMF-Plan. Weiter angehalten werden die Sperre von Hand, der
// anonymisierte Datensatz, der Papierkorb und beim Buch der Bücherei auch die Sperre der
// Ehemaligen, wie an der Theke (TestTheke_EhemaligeSperreNichtAmSchulbuch).

// sperrFristLage: vier gesperrte Kinder der 10R1, jedes mit einem offenen Schulbuch, der
// Ehemalige zusätzlich mit einem Buch der Bücherei. Das anonymisierte Kind behält hier seine
// Klasse (die Anonymisierung leert sie oder setzt „ABG"), damit die Klassenwege es überhaupt
// erreichen und der Test die Bedingung prüft, nicht die Klasse.
type sperrFristLage struct {
	pool      *pgxpool.Pool
	srv       *Server
	alteFrist time.Time

	ehemaligSchulbuch, ehemaligBuecherei, vonHandSchulbuch, anonymSchulbuch, papierkorbSchulbuch string
}

// sperrFristFall: eine Ausleihe und ob ihre Frist sich bewegen darf.
type sperrFristFall struct {
	was  string
	id   string
	geht bool
}

// jetzt ist die Uhr des Servers; die Frist aller Ausleihen endet zehn Monate danach. Die Klassenwege
// nehmen ein überfälliges Buch eines Ehemaligen nicht mit und messen das an der Uhr der Datenbank:
// Ihre Tests rechnen deshalb ab heute.
func sperrFristLageAnlegen(t *testing.T, jetzt time.Time) *sperrFristLage {
	t.Helper()
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	l := &sperrFristLage{
		pool:      pool,
		srv:       &Server{Basis: tuer.Basis{DB: &db.Verbindung{Pool: pool}}},
		alteFrist: schulzeit.TagesEnde(jetzt.AddDate(0, 10, 0)),
	}
	l.srv.Uhr = func() time.Time { return jetzt }

	sperre := func(id, was, sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, id); err != nil {
			t.Fatalf("%s sperren: %v", was, err)
		}
	}
	ehemalig := testdaten.LegeSchuelerAn(t, pool, "S-VSP-1", "Ehemalig", "10R1")
	sperre(ehemalig, "Ehemaligen", `UPDATE leser SET ist_abgaenger = true, ist_gesperrt = true,
		block_reason = 'Automatisierte Ehemaligen-Sperre' WHERE id = $1`)
	vonHand := testdaten.LegeSchuelerAn(t, pool, "S-VSP-2", "VonHand", "10R1")
	sperre(vonHand, "von Hand", `UPDATE leser SET is_manually_blocked = true, block_reason = 'Buchverlust' WHERE id = $1`)
	anonym := testdaten.LegeSchuelerAn(t, pool, "S-VSP-3", "Anonym", "10R1")
	sperre(anonym, "anonymisiert", `UPDATE leser SET ist_abgaenger = true, ist_gesperrt = true,
		block_reason = 'Anonymisiert (DSGVO)', anonymized_at = NOW() WHERE id = $1`)
	papierkorb := testdaten.LegeSchuelerAn(t, pool, "S-VSP-4", "Papierkorb", "10R1")
	sperre(papierkorb, "Papierkorb", `UPDATE leser SET deleted_at = NOW(), ist_gesperrt = true,
		block_reason = 'Systematisch gelöscht' WHERE id = $1`)

	l.ehemaligSchulbuch = testdaten.LegeAusleiheMitFristAn(t, pool, ehemalig, "LMF Mathe 10 Ehemalig", l.alteFrist)
	l.ehemaligBuecherei = testdaten.LegeAusleiheMitFristAn(t, pool, ehemalig, "Roman Ehemalig", l.alteFrist)
	l.vonHandSchulbuch = testdaten.LegeAusleiheMitFristAn(t, pool, vonHand, "LMF Mathe 10 VonHand", l.alteFrist)
	l.anonymSchulbuch = testdaten.LegeAusleiheMitFristAn(t, pool, anonym, "LMF Mathe 10 Anonym", l.alteFrist)
	l.papierkorbSchulbuch = testdaten.LegeAusleiheMitFristAn(t, pool, papierkorb, "LMF Mathe 10 Papierkorb", l.alteFrist)
	return l
}

// faelle: dieselben fünf Ausleihen für jeden Weg. Nur das Schulbuch des Ehemaligen geht.
func (l *sperrFristLage) faelle() []sperrFristFall {
	return []sperrFristFall{
		{was: "Schulbuch des Ehemaligen", id: l.ehemaligSchulbuch, geht: true},
		{was: "Buch der Bücherei des Ehemaligen", id: l.ehemaligBuecherei},
		{was: "Schulbuch mit Sperre von Hand", id: l.vonHandSchulbuch},
		{was: "Schulbuch des anonymisierten Datensatzes", id: l.anonymSchulbuch},
		{was: "Schulbuch im Papierkorb", id: l.papierkorbSchulbuch},
	}
}

// pruefeFrist: Bewegt hat sich genau, was gehen darf.
func (l *sperrFristLage) pruefeFrist(t *testing.T, f sperrFristFall) {
	t.Helper()
	bewegt := !testdaten.LadeFrist(t, l.pool, f.id).Equal(l.alteFrist)
	if bewegt != f.geht {
		t.Errorf("%s: Frist bewegt=%v, erwartet %v", f.was, bewegt, f.geht)
	}
}

func TestVerlaengerung_EhemaligeSperreNichtAmSchulbuch_Einzeln(t *testing.T) {
	l := sperrFristLageAnlegen(t, time.Date(2026, time.September, 29, 10, 0, 0, 0, schulzeit.Zone()))
	mux := http.NewServeMux()
	mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", l.srv.theke().AusleiheVerlaengern(&tuertest.EinstellungenAttrappe{
		Einstellungen: &repository.SystemEinstellungen{FristBuchTage: 28},
	}))
	for _, f := range l.faelle() {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/ausleihen/"+f.id+"/verlaengern", nil))
		soll := http.StatusForbidden
		if f.geht {
			soll = http.StatusOK
		}
		if rec.Code != soll {
			t.Errorf("%s: Status %d, erwartet %d: %s", f.was, rec.Code, soll, rec.Body.String())
		}
		l.pruefeFrist(t, f)
	}
}

func TestVerlaengerung_EhemaligeSperreNichtAmSchulbuch_FristVonHand(t *testing.T) {
	l := sperrFristLageAnlegen(t, time.Now())
	var adminID string
	if err := l.pool.QueryRow(context.Background(), `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Frist', 'Admin', 'vsp-admin@test.invalid', 'admin', true)
		ON CONFLICT (email) DO UPDATE SET vorname = EXCLUDED.vorname
		RETURNING id`).Scan(&adminID); err != nil {
		t.Fatalf("Test-Admin: %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle("PATCH /api/admin/ausleihen/{id}/faelligkeit", l.srv.theke().AusleihFristSetzen(repository.NewProtokollAbfragen(l.pool)))
	// Ein Datum in der Zukunft — nur dann prüft der Weg die Sperre (ein Rückruf bleibt erlaubt).
	zukunft := time.Now().AddDate(1, 0, 0).Format("2006-01-02")
	for _, f := range l.faelle() {
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/ausleihen/"+f.id+"/faelligkeit",
			strings.NewReader(`{"faellig_am":"`+zukunft+`"}`))
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: adminID, Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		soll := http.StatusForbidden
		if f.geht {
			soll = http.StatusOK
		}
		if rec.Code != soll {
			t.Errorf("%s: Status %d, erwartet %d: %s", f.was, rec.Code, soll, rec.Body.String())
		}
		l.pruefeFrist(t, f)
	}
}

func TestVerlaengerung_EhemaligeSperreNichtAmSchulbuch_Klasse(t *testing.T) {
	jetzt := time.Now()
	l := sperrFristLageAnlegen(t, jetzt)
	rec := httptest.NewRecorder()
	l.srv.lernmittel().LernmittelDerKlasseVerlaengern()(rec, httptest.NewRequest(http.MethodPost, "/api/ausleihen/global-extend-lmf",
		strings.NewReader(`{"klasse":"10r1","neues_rueckgabe_datum":"`+jetzt.AddDate(1, 0, 0).Format(time.DateOnly)+`"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("Klassenverlängerung: %d %s", rec.Code, rec.Body.String())
	}
	var antwort struct {
		UpdatedCount int `json:"updated_count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	if antwort.UpdatedCount != 1 {
		t.Errorf("verlängert: %d, erwartet genau das Schulbuch des Ehemaligen", antwort.UpdatedCount)
	}
	for _, f := range l.faelle() {
		l.pruefeFrist(t, f)
	}
}

func TestVerlaengerung_EhemaligeSperreNichtAmSchulbuch_LMFPlan(t *testing.T) {
	jetzt := time.Now()
	l := sperrFristLageAnlegen(t, jetzt)
	n, err := repository.NewLMFAbfragen(l.pool).SetzeLernmittelFristFuerKlassen(context.Background(),
		l.pool, []string{"10r1"}, jetzt.AddDate(0, 9, 0), jetzt, jetzt.AddDate(1, 0, 0), nil)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("umgeschrieben: %d, erwartet genau das Schulbuch des Ehemaligen", n)
	}
	for _, f := range l.faelle() {
		l.pruefeFrist(t, f)
	}
}
