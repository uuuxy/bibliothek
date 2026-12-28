package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/clientip"
	"bibliothek/internal/sse"
	"bibliothek/internal/tuertest"
)

// scheitereNMal schickt n Anfragen durch die Bremse b, deren innere Tür immer 401 liefert
// (gescheiterte Anmeldung), und gibt den letzten Statuscode zurück. Davor ermittelt proxys die
// Adresse, wie am Anfang der Kette des Servers.
func scheitereNMal(t *testing.T, b *anmeldeBremse, proxys *clientip.Ermittler, remoteAddr, xff string, n int) int {
	t.Helper()
	handler := proxys.Middleware(b.schuetze(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})))
	last := 0
	for i := 0; i < n; i++ {
		req := httptest.NewRequest("POST", "/login", nil)
		req.RemoteAddr = remoteAddr
		if xff != "" {
			req.Header.Set("X-Forwarded-For", xff)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		last = rec.Code
	}
	return last
}

// schickeNAnfragen schickt n GET-Anfragen auf path durch die allgemeine Bremse je Adresse
// (Limit=5, damit der Burst klein bleibt) und zählt, wie viele 429 zurückkamen.
func schickeNAnfragen(t *testing.T, path string, n int) (blocked int) {
	t.Helper()
	return schickeNAnfragenMit(t, http.MethodGet, path, n)
}

// schickeNAnfragenMit ist schickeNAnfragen mit einer anderen Methode als GET.
func schickeNAnfragenMit(t *testing.T, methode, path string, n int) (blocked int) {
	t.Helper()
	handler := anfrageBremse(5, nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for i := 0; i < n; i++ {
		req := httptest.NewRequest(methode, path, nil)
		req.RemoteAddr = "127.0.0.1:5000"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code == http.StatusTooManyRequests {
			blocked++
		}
	}
	return blocked
}

// Regressionstest für die 429-Flut der Strichcode-Bilder: Der Stapeldruck der Ausweise einer
// Klasse rendert dutzende <img src="/api/barcode…"> gleichzeitig. /api/barcode muss — wie
// /api/images/cover — vom Bucket ausgenommen sein, sonst blockiert ein einziger
// Seitenaufruf einen Teil seiner eigenen Barcodes.
func TestAnfrageBremse_BarcodeSalveIstAusgenommen(t *testing.T) {

	// 40 Barcodes in einem Rutsch, Bucket=5 → ohne Ausnahme wären 35 geblockt.
	if got := schickeNAnfragen(t, "/api/barcode?content=112622&width=150&height=50", 40); got != 0 {
		t.Fatalf("/api/barcode: %d Requests mit 429; erwartet 0 (Endpoint ist vom Rate-Limiter ausgenommen)", got)
	}

	// Gegenprobe: ein normaler API-Pfad wird nach dem 5. Token weiter limitiert.
	if got := schickeNAnfragen(t, "/api/books", 40); got == 0 {
		t.Fatal("/api/books: 0 Requests mit 429, erwartet mehr als 0 (normale Pfade bleiben limitiert)")
	}

	// /api/barcode/next (JSON, kein Fan-out) bleibt ebenfalls limitiert — der
	// exakte Pfad-Match darf den Unterpfad nicht mit ausnehmen.
	if got := schickeNAnfragen(t, "/api/barcode/next", 40); got == 0 {
		t.Fatal("/api/barcode/next: 0 Requests mit 429; erwartet >0 (nur exakt /api/barcode ist ausgenommen)")
	}
}

// Der Aufbau der Live-Leitung zählt mit: Jeder Aufbau prüft die Anmeldung in der Datenbank.
func TestAnfrageBremse_LiveLeitungZaehltMit(t *testing.T) {
	if got := schickeNAnfragen(t, "/events", 40); got == 0 {
		t.Fatal("/events: 0 Anfragen mit 429, erwartet mehr als 0 (der Aufbau der Live-Leitung ist gebremst)")
	}
}

// Die Programmdateien der Oberfläche zählen nicht: Ein Browser ohne sie holt beim ersten Öffnen
// Dutzende auf einmal, und die Anmeldeseite kam so auf 51 Anfragen in einer Sekunde.
func TestAnfrageBremse_ProgrammdateienSindAusgenommen(t *testing.T) {
	if got := schickeNAnfragen(t, "/assets/index-DsKwoHU3.js", 40); got != 0 {
		t.Fatalf("/assets/: %d Anfragen mit 429, erwartet 0 (Programmdateien sind von der Bremse ausgenommen)", got)
	}
	// Gegenprobe: Die Startseite selbst bleibt gebremst.
	if got := schickeNAnfragen(t, "/index.html", 40); got == 0 {
		t.Fatal("/index.html: 0 Anfragen mit 429, erwartet mehr als 0 (nur /assets/ ist ausgenommen)")
	}
}

// Die Passbilder zählen nicht: Die Schülerdatei zeigt je Zeile eins, und der Browser schickt alle
// in derselben Sekunde los. Ein abgewiesenes Bild holt er nicht noch einmal, es bliebe leer.
func TestAnfrageBremse_PassbilderSindAusgenommen(t *testing.T) {
	if got := schickeNAnfragen(t, "/api/schueler/B98763127715/photo", 40); got != 0 {
		t.Fatalf("GET Passbild: %d Anfragen mit 429, erwartet 0 (Passbilder sind von der Bremse ausgenommen)", got)
	}
	// Gegenproben: Hochladen, die Akte und Pfade, die nur ähnlich aussehen, bleiben gebremst.
	gebremst := []struct{ methode, pfad string }{
		{http.MethodPost, "/api/schueler/0b6f3c2e-8a1d-4e5f-9c7b-2d4a6e8f0a1b/photo"},
		{http.MethodGet, "/api/schueler/B98763127715"},
		{http.MethodGet, "/api/schueler//photo"},
		{http.MethodGet, "/api/schueler/deleted/B98763127715/photo"},
	}
	for _, g := range gebremst {
		if got := schickeNAnfragenMit(t, g.methode, g.pfad, 40); got == 0 {
			t.Errorf("%s %s: 0 Anfragen mit 429, erwartet mehr als 0 (nur das Abholen eines Passbilds ist ausgenommen)", g.methode, g.pfad)
		}
	}
}

// Nur die Anfragebremse nennt eine Wartezeit: Mit ihr schickt die Oberfläche die Anfrage still noch
// einmal (anfrageBremse.js). Die Bremse der Anmeldung nennt keine, ihre Meldung kommt gleich an.
func TestBremsen_NurDieAnfragebremseNenntEineWartezeit(t *testing.T) {
	bremse := anfrageBremse(1, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	var letzte *httptest.ResponseRecorder
	for i := 0; i < 3; i++ {
		letzte = httptest.NewRecorder()
		bremse.ServeHTTP(letzte, httptest.NewRequest(http.MethodGet, "/api/titel", nil))
	}
	if got := letzte.Header().Get("Retry-After"); letzte.Code != http.StatusTooManyRequests || got != "1" {
		t.Errorf("Bremse der Anfragen: Status %d, Retry-After %q, erwartet 429 und \"1\"", letzte.Code, got)
	}

	proxys := clientip.NewErmittler(nil)
	var b anmeldeBremse
	scheitereNMal(t, &b, proxys, "127.0.0.1:5000", "", maxAnmeldeFehlversucheJeAdresse)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = "127.0.0.1:5000"
	proxys.Middleware(b.schuetze(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))).ServeHTTP(rec, req)
	if got := rec.Header().Get("Retry-After"); rec.Code != http.StatusTooManyRequests || got != "" {
		t.Errorf("Bremse der Anmeldung: Status %d, Retry-After %q, erwartet 429 ohne Wartezeit", rec.Code, got)
	}
}

// Hinter einem vertrauten Proxy haben zwei echte Aufrufer getrennte Zähler für Fehlversuche.
// Zählte die Bremse an r.RemoteAddr, also an der Adresse des Proxys, sperrten die Fehlversuche
// irgendeines Nutzers alle aus.
func TestAnmeldeBremse_AufruferHinterProxyZaehlenGetrennt(t *testing.T) {
	proxys := clientip.NewErmittler([]string{"172.16.0.0/12"})
	var b anmeldeBremse

	const proxy = "172.18.0.5:40000"

	// Angreifer verbrennt sein Kontingent und wird gesperrt.
	if got := scheitereNMal(t, &b, proxys, proxy, "203.0.113.9", maxAnmeldeFehlversucheJeAdresse); got != http.StatusUnauthorized {
		t.Fatalf("letzter erlaubter Versuch des Angreifers: Status %d; erwartet 401 (noch nicht gesperrt)", got)
	}
	if got := scheitereNMal(t, &b, proxys, proxy, "203.0.113.9", 1); got != http.StatusTooManyRequests {
		t.Fatalf("Versuch über dem Limit: Status %d; erwartet 429 (gesperrt)", got)
	}

	// Ein anderer, unbeteiligter Nutzer hinter demselben Proxy darf sich
	// weiterhin einloggen — sein Zähler ist eigenständig.
	if got := scheitereNMal(t, &b, proxys, proxy, "198.51.100.7", 1); got != http.StatusUnauthorized {
		t.Fatalf("unbeteiligter Nutzer: Status %d; erwartet 401 (nicht mitgesperrt)", got)
	}
}

// Ein direkt (nicht über einen vertrauten Proxy) verbundener Angreifer darf sich nicht durch
// einen gefälschten Kopf X-Forwarded-For eine frische Identität erschummeln.
func TestAnmeldeBremse_FremderAufruferKannXFFNichtFaelschen(t *testing.T) {
	proxys := clientip.NewErmittler([]string{"172.16.0.0/12"})
	var b anmeldeBremse

	const attacker = "203.0.113.50:40000"

	// Trotz rotierender, gefälschter XFF-Werte zählt nur die echte Peer-IP: Die
	// Versuche addieren sich über alle XFF-Identitäten hinweg zum selben Zähler.
	scheitereNMal(t, &b, proxys, attacker, "1.1.1.1", maxAnmeldeFehlversucheJeAdresse-10)
	scheitereNMal(t, &b, proxys, attacker, "2.2.2.2", 10)
	if got := scheitereNMal(t, &b, proxys, attacker, "3.3.3.3", 1); got != http.StatusTooManyRequests {
		t.Fatalf("Angreifer über dem Limit: Status %d; erwartet 429 (XFF-Spoof wirkungslos)", got)
	}
}

// In einer Schule hinter einer einzigen NAT-Adresse ist die Adresse eines Kollegen die aller.
// Sperrte die Bremse je Adresse schon nach wenigen Fehlversuchen, legten fünf Vertipper die
// Anmeldung des ganzen Standorts für 15 Minuten lahm, obwohl die Anmeldung selbst bewusst je
// E-Mail und Adresse drosselt.
//
// Der Test hält die Grenze fest, ab der die Sperre eintritt: deutlich oberhalb dessen, was ein
// Standort an ehrlichen Vertippern produziert.
func TestAnmeldeBremse_NATStandortWirdNichtVonWenigenVertippernGesperrt(t *testing.T) {
	proxys := clientip.NewErmittler([]string{"172.16.0.0/12"})
	var b anmeldeBremse

	const proxy = "172.18.0.5:40000"
	const nat = "203.0.113.9" // eine einzige NAT-IP für die ganze Schule

	// Ein Dutzend Fehlversuche über den Tag verteilt — mehrere Nutzer, ein Standort.
	if got := scheitereNMal(t, &b, proxys, proxy, nat, 12); got != http.StatusUnauthorized {
		t.Fatalf("12 Fehlversuche vom Schulstandort: Status %d; want 401 — der Standort darf "+
			"nicht gesperrt werden, sonst kommt niemand mehr rein", got)
	}

	// Gegenprobe: Ein Skript, das den Standort als Tarnung nutzt, läuft weiterhin
	// in die Sperre. Ohne diese Zusicherung wäre die Schicht wirkungslos statt weit.
	scheitereNMal(t, &b, proxys, proxy, nat, maxAnmeldeFehlversucheJeAdresse)
	if got := scheitereNMal(t, &b, proxys, proxy, nat, 1); got != http.StatusTooManyRequests {
		t.Fatalf("Credential-Stuffing über dem Limit: Status %d; erwartet 429", got)
	}
}

// Wer selbst ein Konto hat, leert den Zähler der Adresse nicht mit einer eigenen Anmeldung: Sonst
// riete er knapp unter der Grenze die Passwörter anderer, meldete sich an und riete weiter.
func TestAnmeldeBremse_ErfolgLeertDenZaehlerNicht(t *testing.T) {
	var b anmeldeBremse

	handler := b.schuetze(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// /login mit korrektem Passwort → 200
		if r.Header.Get("X-Test-Outcome") == "ok" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))

	do := func(outcome string) int {
		req := httptest.NewRequest("POST", "/login", nil)
		req.RemoteAddr = "127.0.0.1:5000"
		if outcome != "" {
			req.Header.Set("X-Test-Outcome", outcome)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	for i := 0; i < maxAnmeldeFehlversucheJeAdresse-1; i++ {
		do("") // fremde Passwörter raten, knapp unter der Grenze
	}
	if got := do("ok"); got != http.StatusOK {
		t.Fatalf("die eigene Anmeldung unter der Grenze: Status %d; erwartet 200", got)
	}
	do("") // der letzte Fehlversuch bis zur Grenze
	if got := do(""); got != http.StatusTooManyRequests {
		t.Fatalf("nach %d Fehlversuchen mit einer eigenen Anmeldung dazwischen: Status %d; erwartet 429",
			maxAnmeldeFehlversucheJeAdresse, got)
	}
}

// 403 ist kein Fehlversuch: Bei „Zugang beantragt" (Selbstanmeldung) und „Konto deaktiviert"
// war das Passwort richtig, und die Anmeldung zählt deshalb bewusst nicht (internal/auth/anmelden.go).
// Zählte die äußere Bremse je Adresse 403 trotzdem, wäre die Anmeldung zum Schuljahresbeginn
// für die ganze Schule 15 Minuten dicht: Zwanzig Kollegen probieren die Selbstanmeldung
// mehrfach, alle hinter einer einzigen NAT-Adresse, und nach 50 solcher 403 sperrte die Bremse
// auch die Bibliothekskraft aus, die die Freischaltungen vornehmen müsste.
func TestAnmeldeBremse_403ZaehltNichtAlsFehlversuch(t *testing.T) {
	var b anmeldeBremse
	zugangBeantragt := b.schuetze(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))

	for versuch := 1; versuch <= maxAnmeldeFehlversucheJeAdresse+1; versuch++ {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "198.51.100.20:9999"
		rec := httptest.NewRecorder()
		zugangBeantragt.ServeHTTP(rec, req)
		if rec.Code == http.StatusTooManyRequests {
			t.Fatalf("Versuch %d: 429 — 403 (richtiges Passwort, Zugang nur noch nicht frei) wurde als Fehlversuch gezählt", versuch)
		}
	}
}

// Die Bremsen antworten mit einem Satz, den die Anmeldung unverändert zeigt: die Bremse der
// Adresse mit demselben Satz wie die der Anmeldung (auth.MeldungZuVieleFehlversuche), die der
// Anfragen mit ihrem eigenen.
func TestBremsen_MeldenEinenSatz(t *testing.T) {
	proxys := clientip.NewErmittler([]string{"172.16.0.0/12"})
	var b anmeldeBremse
	scheitereNMal(t, &b, proxys, "172.18.0.5:40000", "203.0.113.9", maxAnmeldeFehlversucheJeAdresse)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = "172.18.0.5:40000"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	proxys.Middleware(b.schuetze(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))).ServeHTTP(rec, req)
	if got, want := meldungDerAntwort(t, rec), "Zu viele fehlgeschlagene Anmeldungen. Bitte 15 Minuten warten."; rec.Code != http.StatusTooManyRequests || got != want {
		t.Errorf("Bremse der Anmeldung: Status %d, Meldung %q, erwartet 429 und %q", rec.Code, got, want)
	}

	bremse := anfrageBremse(1, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	var letzte *httptest.ResponseRecorder
	for i := 0; i < 3; i++ {
		letzte = httptest.NewRecorder()
		bremse.ServeHTTP(letzte, httptest.NewRequest(http.MethodGet, "/api/titel", nil))
	}
	if got, want := meldungDerAntwort(t, letzte), "Zu viele Anfragen in kurzer Zeit. Bitte einen Moment warten."; letzte.Code != http.StatusTooManyRequests || got != want {
		t.Errorf("Bremse der Anfragen: Status %d, Meldung %q, erwartet 429 und %q", letzte.Code, got, want)
	}
}

// meldungDerAntwort liest das Feld error einer Fehlerantwort.
func meldungDerAntwort(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var antwort struct {
		Fehler string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort ist kein JSON-Fehler (%s): %v", rec.Body.String(), err)
	}
	return antwort.Fehler
}

// Laufende Anmeldungen teilen sich die Grenze mit den gezählten Fehlversuchen: Gezählt wird erst
// nach der Antwort, und ohne das gingen aus einer Quelle beliebig viele gleichzeitige Versuche
// durch, bevor der erste zählt.
func TestAnmeldeBremse_GleichzeitigeVersucheTeilenDieGrenze(t *testing.T) {
	var b anmeldeBremse
	var drinnen, abgewiesen atomic.Int32
	weiter := make(chan struct{})
	handler := b.schuetze(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		drinnen.Add(1)
		<-weiter
		w.WriteHeader(http.StatusUnauthorized)
	}))

	const versuche = maxAnmeldeFehlversucheJeAdresse + 20
	var wg sync.WaitGroup
	for range versuche {
		wg.Go(func() {
			req := httptest.NewRequest("POST", "/login", nil)
			req.RemoteAddr = "203.0.113.9:5000"
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code == http.StatusTooManyRequests {
				abgewiesen.Add(1)
			}
		})
	}
	frist := time.Now().Add(5 * time.Second)
	for drinnen.Load()+abgewiesen.Load() < versuche && time.Now().Before(frist) {
		time.Sleep(time.Millisecond)
	}
	close(weiter)
	wg.Wait()

	if got := drinnen.Load(); got != maxAnmeldeFehlversucheJeAdresse {
		t.Errorf("%d von %d gleichzeitigen Versuchen erreichten die Anmeldung, erwartet %d", got, versuche, maxAnmeldeFehlversucheJeAdresse)
	}
}

// Die Vorgabe steht als Zahl im Test: 100 je Anmeldung nennen .env.example, DEPLOYMENT, SECURITY und
// ARCHITEKTUR, und der Router nimmt die Grenze aus anfragenJeSekundeAusUmgebung.
func TestAnfrageBremse_GrenzeAusDerUmgebung(t *testing.T) {
	for _, tc := range []struct {
		roh  string
		want int
	}{
		{roh: "", want: 100},
		{roh: "viel", want: 100},
		{roh: "0", want: 100},
		{roh: "-5", want: 100},
		{roh: "250", want: 250},
	} {
		t.Setenv("RATE_LIMIT", tc.roh)
		if got := anfragenJeSekundeAusUmgebung(); got != tc.want {
			t.Errorf("anfragenJeSekundeAusUmgebung() mit RATE_LIMIT=%q = %d, erwartet %d", tc.roh, got, tc.want)
		}
	}
}

// Personal und Schüler kommen hinter dem Router der Schule mit einer Adresse an. Ist deren Vorrat an
// Fehlversuchen an der einen Anmeldung verbraucht, nimmt die andere weiter an: Eine Klasse, die sich
// am Schülerkonto vertippt, sperrt die Theke nicht aus.
func TestAnmeldeBremse_SchuelerkontoUndPersonalZaehlenGetrennt(t *testing.T) {
	const adresse = "203.0.113.20"
	verbraucht := func() map[string]*fehlversuche {
		return map[string]*fehlversuche{adresse: {anzahl: maxAnmeldeFehlversucheJeAdresse, erster: time.Now()}}
	}
	for _, fall := range []struct {
		name                        string
		personal, schueler          map[string]*fehlversuche
		personalZu, schuelerkontoZu bool
	}{
		{"Vorrat der Schüler verbraucht", nil, verbraucht(), false, true},
		{"Vorrat des Personals verbraucht", verbraucht(), nil, true, false},
	} {
		srv := NewServer(&db.Verbindung{}, baueTestAnmeldung(t, geheimnisDerBremse, time.Hour), sse.NewBroker(), ServerKonfig{})
		srv.bremse.jeAdresse, srv.schuelerBremse.jeAdresse = fall.personal, fall.schueler
		router := srv.Routes()
		for _, tuer := range []struct {
			pfad string
			zu   bool
		}{{"/login", fall.personalZu}, {"/api/public/schuelerkonto/anmelden", fall.schuelerkontoZu}} {
			req := tuertest.MitCSRF(httptest.NewRequest(http.MethodPost, tuer.pfad, strings.NewReader("{}")))
			req.RemoteAddr = adresse + ":40000"
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if got := rec.Code == http.StatusTooManyRequests; got != tuer.zu {
				t.Errorf("%s: POST %s = %d, gebremst erwartet: %v", fall.name, tuer.pfad, rec.Code, tuer.zu)
			}
		}
	}
}
