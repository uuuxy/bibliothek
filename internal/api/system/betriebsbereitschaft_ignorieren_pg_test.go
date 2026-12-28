package system

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/bereitschaft"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

const auslagerung = "Auslagerung der Backups"

// ignorierProbe ist eine Anlage im echten Betrieb, der einiges fehlt, mit einem Admin, der auf der
// Seite klickt, und dem Wächter, der mailt.
type ignorierProbe struct {
	pool    *pgxpool.Pool
	srv     *Tueren
	post    *alarmPost
	zustand *repository.BetriebszustandAbfragen
	adminID string
}

func newIgnorierProbe(t *testing.T) *ignorierProbe {
	t.Helper()
	pool := pgtest.Pool(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("BACKUP_DIR", t.TempDir())
	t.Setenv("BACKUP_ENCRYPTION_KEY", "")
	for _, name := range []string{"S3_ENDPOINT", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_BUCKET"} {
		t.Setenv(name, "")
	}
	an := true
	if err := repository.NewEinstellungsAbfragen(pool).Schreibe(t.Context(), &repository.EinstellungenPatch{SicherungAn: &an}); err != nil {
		t.Fatalf("Sicherung einschalten: %v", err)
	}
	post := &alarmPost{}
	return &ignorierProbe{
		pool:    pool,
		srv:     &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Mail: post}},
		post:    post,
		zustand: repository.NewBetriebszustandAbfragen(pool),
		adminID: testdaten.LegeAdminKontoAn(t, pool, "ignorieren@schule.example", "Ina", "Ignoriert"),
	}
}

// seite holt die Antwort der Betriebsbereitschaft, wie die Oberfläche sie bekommt.
func (p *ignorierProbe) seite(t *testing.T) betriebsbereitschaftAntwort {
	t.Helper()
	rec := tuertest.RufeAlsAdmin(t, p.adminID, p.srv.Betriebsbereitschaft(repository.NewEinstellungsAbfragen(p.pool),
		repository.NewMailEinstellungsAbfragen(p.pool), p.zustand),
		http.MethodGet, "/api/admin/system/betriebsbereitschaft", "", nil)
	var antwort betriebsbereitschaftAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("Betriebsbereitschaft: Status %d, %v: %s", rec.Code, err, rec.Body)
	}
	return antwort
}

func (p *ignorierProbe) befund(t *testing.T, bereich string) bereitschaft.Befund {
	t.Helper()
	for _, b := range p.seite(t).Befunde {
		if b.Bereich == bereich {
			return b
		}
	}
	t.Fatalf("die Seite nennt den Bereich %q nicht", bereich)
	return bereitschaft.Befund{}
}

func (p *ignorierProbe) klicke(t *testing.T, bereich, stufe string, ignoriert bool) *httptest.ResponseRecorder {
	t.Helper()
	rumpf, err := json.Marshal(betriebsbereitschaftIgnorierenAnfrage{Bereich: bereich, Stufe: stufe, Ignoriert: ignoriert})
	if err != nil {
		t.Fatal(err)
	}
	return tuertest.RufeAlsAdmin(t, p.adminID, p.srv.BetriebsbereitschaftIgnorieren(p.zustand),
		http.MethodPut, "/api/admin/system/betriebsbereitschaft/ignoriert", string(rumpf), nil)
}

// mailAmNaechstenTag lässt den Wächter einen Tag nach der letzten Mail laufen und liefert den Text
// der Mail, leer ohne Mail.
func (p *ignorierProbe) mailAmNaechstenTag(t *testing.T) string {
	t.Helper()
	zuletzt := ladeGemeldetenAlarm(t.Context(), p.zustand)
	zuletzt.Zeit = zuletzt.Zeit.Add(-24 * time.Hour)
	schreibeGemeldetenAlarm(t.Context(), p.zustand, zuletzt)
	p.post.letzte = ""
	p.srv.BereitschaftsAlarm(t.Context())
	return p.post.letzte
}

// Der ganze Weg: Der Klick lässt den Punkt stehen und nimmt ihn aus der Alarm-Mail. Ist alles
// Kritische ignoriert, geht keine Mail mehr hinaus; „Nicht mehr ignorieren“ bringt sie zurück.
func TestBetriebsbereitschaftIgnorieren_NimmtDenPunktAusDerAlarmMail(t *testing.T) {
	p := newIgnorierProbe(t)
	if mail := p.mailAmNaechstenTag(t); !strings.Contains(mail, auslagerung) {
		t.Fatalf("vor dem Klick nennt die Mail %q nicht, der Test misst so nichts:\n%s", auslagerung, mail)
	}

	if rec := p.klicke(t, auslagerung, bereitschaft.StufeKritisch, true); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `"ignoriert_seit":"20`) {
		t.Fatalf("ignorieren: Status %d, %s, erwartet 200 mit dem Zeitpunkt", rec.Code, rec.Body)
	}
	b := p.befund(t, auslagerung)
	if b.IgnoriertSeit == nil || time.Since(*b.IgnoriertSeit) > time.Minute {
		t.Errorf("die Seite nennt ignoriert_seit %v, erwartet eben", b.IgnoriertSeit)
	}
	if b.Stufe != bereitschaft.StufeKritisch || b.Befund == "" {
		t.Errorf("der Punkt steht mit Stufe %q und Befund %q da, erwartet unverändert", b.Stufe, b.Befund)
	}
	if mail := p.mailAmNaechstenTag(t); mail == "" || strings.Contains(mail, auslagerung) {
		t.Errorf("die Mail nennt nach dem Klick weiter %q oder fehlt ganz:\n%s", auslagerung, mail)
	}

	for _, b := range p.seite(t).Befunde {
		if b.Stufe == bereitschaft.StufeKritisch && b.IgnoriertSeit == nil {
			p.klicke(t, b.Bereich, b.Stufe, true)
		}
	}
	if got := p.seite(t).Gesamt; got == bereitschaft.StufeKritisch {
		t.Errorf("Gesamt = %q, obwohl alles Kritische ignoriert ist", got)
	}
	if mail := p.mailAmNaechstenTag(t); mail != "" {
		t.Errorf("alles Kritische ist ignoriert, und doch geht eine Mail hinaus:\n%s", mail)
	}

	if rec := p.klicke(t, auslagerung, bereitschaft.StufeKritisch, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `"ignoriert_seit":null`) {
		t.Fatalf("nicht mehr ignorieren: Status %d, %s, erwartet 200 mit null", rec.Code, rec.Body)
	}
	if b := p.befund(t, auslagerung); b.IgnoriertSeit != nil {
		t.Errorf("zurückgeholt, aber ignoriert seit %v", b.IgnoriertSeit)
	}
	if mail := p.mailAmNaechstenTag(t); !strings.Contains(mail, auslagerung) {
		t.Errorf("zurückgeholt, aber die Mail nennt %q nicht:\n%s", auslagerung, mail)
	}
}

// Eine ignorierte Warnung zählt auch die Fußnote der Mail nicht mit, und mit dem Schalter
// alarm_warnungen schreibt die Mail sie nicht aus.
func TestBetriebsbereitschaftIgnorieren_WarnungFehltInFussnoteUndMail(t *testing.T) {
	const bestelllink = "Bestell-Bestätigungslink"
	p := newIgnorierProbe(t)
	fussnote := regexp.MustCompile(`Daneben stehen (\d+) Warnungen`)
	warnungen := func() string {
		t.Helper()
		mail := p.mailAmNaechstenTag(t)
		treffer := fussnote.FindStringSubmatch(mail)
		if treffer == nil {
			t.Fatalf("die Mail hat keine Fußnote zu den Warnungen:\n%s", mail)
		}
		return treffer[1]
	}
	vorher := warnungen()
	p.klicke(t, bestelllink, bereitschaft.StufeWarnung, true)
	n, err := strconv.Atoi(vorher)
	if got := warnungen(); err != nil || got != strconv.Itoa(n-1) {
		t.Errorf("Fußnote zählt %s Warnungen, vor dem Klick %s, erwartet eine weniger", got, vorher)
	}

	an := true
	if err := repository.NewEinstellungsAbfragen(p.pool).Schreibe(t.Context(), &repository.EinstellungenPatch{AlarmWarnungen: &an}); err != nil {
		t.Fatalf("Schalter setzen: %v", err)
	}
	if mail := p.mailAmNaechstenTag(t); !strings.Contains(mail, "Restore-Probe") || strings.Contains(mail, bestelllink) {
		t.Errorf("mit dem Schalter erwartet: „Restore-Probe“ ja, %q nein:\n%s", bestelllink, mail)
	}
	p.klicke(t, bestelllink, bereitschaft.StufeWarnung, false)
	if mail := p.mailAmNaechstenTag(t); !strings.Contains(mail, bestelllink) {
		t.Errorf("zurückgeholt, aber die Mail nennt %q nicht:\n%s", bestelllink, mail)
	}
}

// Ignoriert ist die Stufe, die der Mensch gesehen hat: Stand da eine Warnung und ist der Punkt
// inzwischen kritisch, geht die Mail hinaus.
func TestBetriebsbereitschaftIgnorieren_SchlimmerMeldetSichWieder(t *testing.T) {
	p := newIgnorierProbe(t)
	p.klicke(t, auslagerung, bereitschaft.StufeWarnung, true)
	if b := p.befund(t, auslagerung); b.Stufe != bereitschaft.StufeKritisch || b.IgnoriertSeit != nil {
		t.Errorf("Stufe %q, ignoriert seit %v; erwartet kritisch und offen", b.Stufe, b.IgnoriertSeit)
	}
	if mail := p.mailAmNaechstenTag(t); !strings.Contains(mail, auslagerung) {
		t.Errorf("die Mail nennt %q nicht:\n%s", auslagerung, mail)
	}
}

// Ist der Punkt in Ordnung, beendet der nächste Lauf des Wächters das Ignorieren. Fällt die
// Auslagerung später wieder aus, ist das ein neuer Mangel und steht in der Mail.
func TestBetriebsbereitschaftIgnorieren_EndetWennDerPunktInOrdnungIst(t *testing.T) {
	p := newIgnorierProbe(t)
	p.klicke(t, auslagerung, bereitschaft.StufeKritisch, true)
	p.klicke(t, bereitschaft.BereichBackup, bereitschaft.StufeKritisch, true)

	for _, name := range []string{"S3_ENDPOINT", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_BUCKET"} {
		t.Setenv(name, "eingerichtet")
	}
	p.mailAmNaechstenTag(t)
	ignorierte := ladeIgnorierte(t.Context(), p.zustand)
	if _, ok := ignorierte[auslagerung]; ok {
		t.Errorf("%q ist in Ordnung und weiter ignoriert", auslagerung)
	}
	if _, ok := ignorierte[bereitschaft.BereichBackup]; !ok {
		t.Errorf("%q ist nicht in Ordnung, aber das Ignorieren endete", bereitschaft.BereichBackup)
	}

	t.Setenv("S3_BUCKET", "")
	if mail := p.mailAmNaechstenTag(t); !strings.Contains(mail, auslagerung) {
		t.Errorf("wieder ausgefallen, aber die Mail nennt %q nicht:\n%s", auslagerung, mail)
	}
}

// Wer einen Alarm abstellt, steht im Protokoll der Verwaltung, ebenso wer ihn zurückholt. Eine
// abgewiesene Anfrage schreibt nichts: Einen unbekannten Bereich und „ok“ kann niemand ignorieren.
func TestBetriebsbereitschaftIgnorieren_ProtokollUndAblehnung(t *testing.T) {
	p := newIgnorierProbe(t)
	for _, f := range []struct {
		bereich, stufe string
		want           int
	}{
		{"Fehler im Log", bereitschaft.StufeKritisch, http.StatusNotFound},
		{"", bereitschaft.StufeWarnung, http.StatusBadRequest},
		{auslagerung, bereitschaft.StufeOK, http.StatusBadRequest},
		{auslagerung, "", http.StatusBadRequest},
	} {
		if rec := p.klicke(t, f.bereich, f.stufe, true); rec.Code != f.want {
			t.Errorf("Bereich %q, Stufe %q: Status %d, erwartet %d: %s", f.bereich, f.stufe, rec.Code, f.want, rec.Body)
		}
	}
	if got := ladeIgnorierte(t.Context(), p.zustand); len(got) != 0 {
		t.Errorf("ignoriert sind %v nach lauter abgewiesenen Anfragen", got)
	}

	p.klicke(t, auslagerung, bereitschaft.StufeKritisch, true)
	p.klicke(t, auslagerung, bereitschaft.StufeKritisch, false)
	for _, aktion := range []string{"BEREITSCHAFT_IGNORIERT", "BEREITSCHAFT_NICHT_MEHR_IGNORIERT"} {
		if n := pgtest.ZaehleZeilen(t, p.pool, `
			SELECT count(*) FROM audit_logs
			WHERE aktion = $1 AND admin_id = $2 AND details->>'bereich' = $3 AND details->>'stufe' = 'kritisch'`,
			aktion, p.adminID, auslagerung); n != 1 {
			t.Errorf("%d Einträge %s mit Person, Bereich und Stufe, erwartet 1", n, aktion)
		}
	}
}

// Der Hinweis „Backup … fehlt“ über jeder Seite ist dieselbe Warnung wie der Punkt „Nächtliches
// Backup“. Ist der Punkt ignoriert, schweigt auch er; steht es schlimmer als beim Klick, nicht.
func TestBackupStand_IgnorierterPunktMahntNicht(t *testing.T) {
	p := newIgnorierProbe(t)
	stand := func() string {
		t.Helper()
		rec := tuertest.RufeAlsAdmin(t, p.adminID, p.srv.BackupStand(), http.MethodGet, "/api/admin/system/backup-status", "", nil)
		var antwort backupStandAntwort
		if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
			t.Fatalf("Antwort lesen: %v: %s", err, rec.Body)
		}
		return antwort.Status
	}
	if got := stand(); got != "critical" {
		t.Fatalf("Stand vor dem Klick = %q, erwartet critical", got)
	}
	p.klicke(t, bereitschaft.BereichBackup, bereitschaft.StufeWarnung, true)
	if got := stand(); got != "critical" {
		t.Errorf("als Warnung ignoriert, jetzt kritisch: Stand = %q, erwartet critical", got)
	}
	p.klicke(t, bereitschaft.BereichBackup, bereitschaft.StufeKritisch, true)
	if got := stand(); got != "ignoriert" {
		t.Errorf("Stand nach dem Klick = %q, erwartet ignoriert", got)
	}
}
