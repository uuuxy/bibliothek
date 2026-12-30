package bereitschaft

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/jobs"
	"bibliothek/internal/repository"
)

// testJetzt ist der feste Bezugspunkt statt time.Now(): Die Altersrechnung des Backups soll
// im Test nicht an der Wanduhr hängen.
var testJetzt = time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)

// vorStunden liefert einen Zeitpunkt n Stunden vor testJetzt.
func vorStunden(n int) *time.Time {
	ts := testJetzt.Add(-time.Duration(n) * time.Hour)
	return &ts
}

// lageEingerichtet liefert eine Lage, in der alles eingerichtet ist. Jeder Fall unten nimmt
// genau eine Sache weg und prüft, dass genau diese gemeldet wird.
func lageEingerichtet() Lage {
	return Lage{
		Umgebung:              "production",
		S3Endpunkt:            "https://s3.example.net",
		S3Zugangsschluessel:   "AK",
		S3Geheimschluessel:    "SK",
		S3Bucket:              "bibliothek-backups",
		GeheimnisSchutzScharf: true,
		JWTGeheimnis:          "ein-eigenes-langes-geheimnis-mit-genug-zeichen",
		Schluessel:            "eigener-schluessel-32-zeichen-ab",
		IMAPHost:              "mail.schule.example",
		SelbstanmeldeDomain:   "musterschule.example",
		VertrauteProxys:       []string{"172.16.0.0/12", "10.0.0.0/8", "192.168.0.0/16"},
		OeffentlicheAdresse:   "https://bibliothek.schule.example",
		SMTPHost:              "mail.schule.example",
		DemoSchueler:          zahl(0),
		DemoExemplare:         zahl(0),
		// Lieferanten: erhoben, keiner trägt eine Kennung der früheren Startdaten.
		BeispielLieferanten: []string{},
		RechteLive:          rechteWieVorgabe(),
		AdminKonten:         []string{"Nina Berger (nberger@musterschule.example)"},
		AdminErreichbar:     1,
		// Klassen: erhoben und leer, also alles verbunden.
		KlassenOhneLehrkraft:  []string{},
		VerwaisteZuordnungen:  []string{},
		VerwaisteBuecherliste: []string{},
		// Nächtliches Backup: Schlüssel stark, letzter Lauf heute Nacht.
		BackupSchluesselGesetzt: true,
		BackupSchluesselSchwach: false,
		LetztesBackup:           vorStunden(10),
		Jetzt:                   testJetzt,
		// Restore-Probe: letzter Wochenlauf erfolgreich.
		RestoreProbe: &jobs.RestoreProbeErgebnis{
			Zeitpunkt: *vorStunden(3 * 24), Erfolg: true,
			BackupDatei: "backup_2026-08-17T023000Z.sql.gz.enc", Tabellen: 31,
		},
		// Löschroutinen: alle erhoben, nichts überfällig, keine Frist auf 0.
		LoeschRueckstand: rueckstandSauber(),
		// Ehemalige mit offenen Vorgängen: erhoben, keiner.
		EhemaligeMitOffenenVorgaengen: zahl(0),
		// Nachbuch-Meldungen: erhoben, keine liegt länger als zwei Wochen.
		NachbuchMeldungenOffen: zahl(0),
		// Ferientabelle: reicht weit genug (testJetzt 2026 + 2 ≤ 2030).
		FerientabelleBis: 2030,
		// Ferien für Leihfristen: ebenso (Programmtabelle bis 2030).
		UebrigeFerienBis: 2030,
		// Schadensersatz-Bescheid: erhoben, keine Pflichtangabe fehlt.
		BescheidFehlend: []string{},
		// Schlüssel und Bestand: geprüft, beide Spalten lesbar.
		SchluesselProbe: &repository.SchluesselProbe{Geprueft: 2},
		// Ordner: beide beschreibbar.
		SchreibprobeCover:   &Schreibprobe{Ordner: "/app/uploads"},
		SchreibprobeBackups: &Schreibprobe{Ordner: "/app/backups"},
	}
}

// zahl liefert einen Zeiger auf n — für die „erhoben"-Felder der Lage.
func zahl(n int) *int { return &n }

// rechteWieVorgabe baut die Rechte der Datenbank genau wie die Vorgabe im Code. Jeder Fall
// zu den Rechten verstellt davon ausgehend genau eine Zeile.
func rechteWieVorgabe() map[string]map[string]bool {
	live := map[string]map[string]bool{}
	for _, v := range db.RechteVorgabe {
		if live[v.Rolle] == nil {
			live[v.Rolle] = map[string]bool{}
		}
		live[v.Rolle][v.Recht] = v.Erlaubt
	}
	return live
}

func befundZu(t *testing.T, befunde []Befund, bereich string) Befund {
	t.Helper()
	for _, b := range befunde {
		if b.Bereich == bereich {
			return b
		}
	}
	t.Fatalf("kein Befund für %q — geprüft wurden: %v", bereich, bereiche(befunde))
	return Befund{}
}

// zeigtZuerstAufFehlerImLog sagt, ob eine Abhilfe die Seite „Fehler im Log“ nennt und die
// Container-Logs, wenn überhaupt, erst danach: An die Container-Logs kommt nur, wer am Rechner
// des Programms arbeitet, den Fehler eines Jobs zeigt das Programm selbst.
// uhrzeit findet eine Uhrzeit wie „02:30“.
var uhrzeit = regexp.MustCompile(`\b\d{1,2}:\d{2}\b`)

func zeigtZuerstAufFehlerImLog(abhilfe string) bool {
	seite := strings.Index(abhilfe, "Einstellungen → Fehler im Log")
	logs := strings.Index(abhilfe, "Container-Logs")
	return seite >= 0 && (logs < 0 || seite < logs)
}

func bereiche(befunde []Befund) []string {
	out := make([]string, 0, len(befunde))
	for _, b := range befunde {
		out = append(out, b.Bereich)
	}
	return out
}

// Die Gegenprobe zuerst: Ist alles eingerichtet, wird nichts gemeldet. Ohne sie wäre ein
// Wächter, der immer meldet, von einem, der richtig meldet, nicht zu unterscheiden.
func TestBetriebsbereitschaft_EingerichteteAnlageIstStill(t *testing.T) {
	for _, b := range Pruefe(lageEingerichtet()) {
		if b.Stufe != StufeOK {
			t.Errorf("%s meldet %q, obwohl alles eingerichtet ist: %s", b.Bereich, b.Stufe, b.Befund)
		}
	}
}

func TestBetriebsbereitschaft_MeldetJedeLuecke(t *testing.T) {
	faelle := []struct {
		name    string
		aendere func(*Lage)
		bereich string
		stufe   string
		// Ein Wort, das im Befund oder in der Abhilfe vorkommen muss, damit eine Meldung
		// mit der richtigen Stufe nicht von etwas anderem spricht.
		enthaelt string
	}{
		{
			name:     "kein Ziel ausser Haus",
			aendere:  func(l *Lage) { l.S3Bucket = "" },
			bereich:  "Auslagerung der Backups",
			stufe:    StufeKritisch,
			enthaelt: "S3_BUCKET",
		},
		{
			name:     "Ordner der Cover gehört root",
			aendere:  func(l *Lage) { l.SchreibprobeCover.Grund = "permission denied" },
			bereich:  "Schreibrecht in den Ordnern",
			stufe:    StufeKritisch,
			enthaelt: "chown -R appuser:appuser /app/uploads.",
		},
		{
			name:     "Ordner der Backups gehört root",
			aendere:  func(l *Lage) { l.SchreibprobeBackups.Grund = "permission denied" },
			bereich:  "Schreibrecht in den Ordnern",
			stufe:    StufeKritisch,
			enthaelt: "/app/backups (permission denied)",
		},
		{
			name:     "Schreibprobe nicht erhoben",
			aendere:  func(l *Lage) { l.SchreibprobeCover = nil },
			bereich:  "Schreibrecht in den Ordnern",
			stufe:    StufeWarnung,
			enthaelt: "Nicht erhoben",
		},
		{
			name: "Schlüssel passt nicht zum Bestand",
			aendere: func(l *Lage) {
				l.SchluesselProbe = &repository.SchluesselProbe{Geprueft: 2, NichtLesbar: []string{"SMTP-Passwort"}}
			},
			bereich:  "Schlüssel und Bestand",
			stufe:    StufeKritisch,
			enthaelt: "SMTP-Passwort",
		},
		{
			name:     "Schlüssel-Probe nicht lesbar",
			aendere:  func(l *Lage) { l.SchluesselProbe = nil },
			bereich:  "Schlüssel und Bestand",
			stufe:    StufeWarnung,
			enthaelt: "nicht prüfen",
		},
		{
			name:     "Mailversand darf Klartext",
			aendere:  func(l *Lage) { l.SMTPKlartextErlaubt = true },
			bereich:  "Mailversand im Mahnwesen",
			stufe:    StufeWarnung,
			enthaelt: "SMTP_ALLOW_PLAINTEXT",
		},
		{
			name:     "Mailversand prüft das Zertifikat nicht",
			aendere:  func(l *Lage) { l.SMTPUnsicheresTLSErlaubt = true },
			bereich:  "Mailversand im Mahnwesen",
			stufe:    StufeWarnung,
			enthaelt: "SMTP_ALLOW_INSECURE_TLS",
		},
		{
			name:     "Bescheid ohne Schulnummer",
			aendere:  func(l *Lage) { l.BescheidFehlend = []string{"Schulnummer"} },
			bereich:  "Schadensersatz-Bescheid",
			stufe:    StufeWarnung,
			enthaelt: "Schulnummer",
		},
		{
			name:     "Bescheid-Angaben nicht erhoben",
			aendere:  func(l *Lage) { l.BescheidFehlend = nil },
			bereich:  "Schadensersatz-Bescheid",
			stufe:    StufeWarnung,
			enthaelt: "nicht erhoben",
		},
		{
			name:     "Ehemalige mit offenem Vorgang seit über einem Jahr",
			aendere:  func(l *Lage) { l.EhemaligeMitOffenenVorgaengen = zahl(1003) },
			bereich:  "Ehemalige mit offenen Vorgängen",
			stufe:    StufeWarnung,
			enthaelt: "1.003 Ehemalige haben",
		},
		{
			// 2026 + 2 > 2027: zwei Jahre vor dem Ende der Tabelle kommt die Warnung.
			name:     "Ferientabelle läuft in unter zwei Jahren aus",
			aendere:  func(l *Lage) { l.FerientabelleBis = 2027 },
			bereich:  "Ferientabelle",
			stufe:    StufeWarnung,
			enthaelt: "kmk.org",
		},
		{
			// Dieselbe Schwelle für Herbst-, Weihnachts- und Osterferien; die Abhilfe ist ein
			// Programm-Update, keine Einstellung.
			name:     "Ferien für Leihfristen laufen in unter zwei Jahren aus",
			aendere:  func(l *Lage) { l.UebrigeFerienBis = 2027 },
			bereich:  "Ferien für Leihfristen",
			stufe:    StufeWarnung,
			enthaelt: "kultus.hessen.de",
		},
		{
			name:     "Ehemalige nicht erhoben",
			aendere:  func(l *Lage) { l.EhemaligeMitOffenenVorgaengen = nil },
			bereich:  "Ehemalige mit offenen Vorgängen",
			stufe:    StufeWarnung,
			enthaelt: "Nicht erhoben",
		},
		{
			name:     "Beispiel-Geheimnis im Echtbetrieb",
			aendere:  func(l *Lage) { l.JWTGeheimnis = "super-secret-default-key-at-least-32-bytes" },
			bereich:  "Geheimnisse",
			stufe:    StufeKritisch,
			enthaelt: "Sitzungen fälschen",
		},
		{
			name:     "eigene Geheimnisse, Absicherung aber nicht scharf",
			aendere:  func(l *Lage) { l.GeheimnisSchutzScharf = false },
			bereich:  "Geheimnisse",
			stufe:    StufeWarnung,
			enthaelt: "ENFORCE_PROD_SECRETS",
		},
		{
			name:     "mock-Anmeldung im Echtbetrieb",
			aendere:  func(l *Lage) { l.IMAPHost = "mock" },
			bereich:  "Anmeldung",
			stufe:    StufeKritisch,
			enthaelt: "JEDES Passwort",
		},
		{
			name:     "kein IMAP-Host",
			aendere:  func(l *Lage) { l.IMAPHost = "" },
			bereich:  "Anmeldung",
			stufe:    StufeKritisch,
			enthaelt: "anmelden",
		},
		{
			name:     "Selbstanmeldung nicht eingerichtet",
			aendere:  func(l *Lage) { l.SelbstanmeldeDomain = "" },
			bereich:  "Selbstanmeldung Kollegium",
			stufe:    StufeWarnung,
			enthaelt: "SELBSTANMELDUNG_DOMAIN",
		},
		{
			name:     "unlesbarer Eintrag in TRUSTED_PROXIES",
			aendere:  func(l *Lage) { l.VertrauteProxys = []string{"172.16.0.0/12", " caddy "} },
			bereich:  "Vertraute Proxys",
			stufe:    StufeWarnung,
			enthaelt: "caddy",
		},
		{
			name:     "keine oeffentliche Adresse",
			aendere:  func(l *Lage) { l.OeffentlicheAdresse = "" },
			bereich:  "Bestell-Bestätigungslink",
			stufe:    StufeWarnung,
			enthaelt: "bestätigen",
		},
		{
			name:     "oeffentliche Adresse mit http",
			aendere:  func(l *Lage) { l.OeffentlicheAdresse = "http://bibliothek.schule.example" },
			bereich:  "Bestell-Bestätigungslink",
			stufe:    StufeWarnung,
			enthaelt: "unverschlüsselt",
		},
		{
			name:     "kein SMTP-Server",
			aendere:  func(l *Lage) { l.SMTPHost = "" },
			bereich:  "Mailversand im Mahnwesen",
			stufe:    StufeWarnung,
			enthaelt: "Mahnungen",
		},
		{
			name:     "Demo-Daten im Bestand",
			aendere:  func(l *Lage) { l.DemoSchueler = zahl(2000) },
			bereich:  "Demo-Daten",
			stufe:    StufeWarnung,
			enthaelt: "2000",
		},
		{
			name:     "Demo-Daten nicht gezählt",
			aendere:  func(l *Lage) { l.DemoExemplare = nil },
			bereich:  "Demo-Daten",
			stufe:    StufeWarnung,
			enthaelt: "Nicht erhoben",
		},
		{
			name:     "Demo-Schüler nicht gezählt",
			aendere:  func(l *Lage) { l.DemoSchueler = nil },
			bereich:  "Demo-Daten",
			stufe:    StufeWarnung,
			enthaelt: "Nicht erhoben",
		},
		{
			// Halb aufgeräumt: Schüler weg, Exemplare noch da.
			name:     "Demo-Exemplare ohne Demo-Schüler",
			aendere:  func(l *Lage) { l.DemoExemplare = zahl(300) },
			bereich:  "Demo-Daten",
			stufe:    StufeWarnung,
			enthaelt: "300 Demo-Exemplare",
		},
		{
			// Die früheren Startdaten: Die Bestellung geht hinaus, Bücher kommen nie.
			name:     "Beispiel-Lieferant im Bestand",
			aendere:  func(l *Lage) { l.BeispielLieferanten = []string{"Klett Verlag"} },
			bereich:  "Lieferanten",
			stufe:    StufeKritisch,
			enthaelt: "Klett Verlag",
		},
		{
			name:     "Lieferantenliste nicht lesbar",
			aendere:  func(l *Lage) { l.BeispielLieferanten = nil },
			bereich:  "Lieferanten",
			stufe:    StufeWarnung,
			enthaelt: "nicht geprüft",
		},
		{
			// Der Seed fasst bestehende Zeilen nie an: Ein im Code geänderter Wert erreicht
			// die Anlage nicht, die Zeile in der Datenbank bleibt.
			name:     "Rechte-Wert weicht von der Vorgabe ab",
			aendere:  func(l *Lage) { l.RechteLive["HELFER"]["view_students"] = true },
			bereich:  "Rechte-Vorgabe",
			stufe:    StufeWarnung,
			enthaelt: "view_students für HELFER live an, Vorgabe aus",
		},
		{
			name:     "Rechte-Zeile fehlt live",
			aendere:  func(l *Lage) { delete(l.RechteLive["ADMIN"], "manage_users") },
			bereich:  "Rechte-Vorgabe",
			stufe:    StufeWarnung,
			enthaelt: "manage_users für ADMIN fehlt live",
		},
		{
			// Eine umbenannte Rolle, deren Zeilen die Migration nicht mitnahm.
			name:     "verwaiste Live-Zeile",
			aendere:  func(l *Lage) { l.RechteLive["LEHRER"] = map[string]bool{"view_books": true} },
			bereich:  "Rechte-Vorgabe",
			stufe:    StufeWarnung,
			enthaelt: "view_books für LEHRER live an, in der Vorgabe unbekannt",
		},
		{
			name:     "Admin-Konten nicht lesbar",
			aendere:  func(l *Lage) { l.AdminKonten = nil },
			bereich:  "Admin-Konten",
			stufe:    StufeWarnung,
			enthaelt: "nicht gelesen",
		},
		{
			// Ohne aktiven Admin erreichen die Kritisch-Alarme niemanden, und niemand kann
			// das System verwalten.
			name:     "kein aktives Admin-Konto",
			aendere:  func(l *Lage) { l.AdminKonten = []string{} },
			bereich:  "Admin-Konten",
			stufe:    StufeKritisch,
			enthaelt: "Kein aktives Admin-Konto",
		},
		{
			name:     "kein aktives Admin-Konto, Alarm-Empfänger nicht lesbar",
			aendere:  func(l *Lage) { l.AdminKonten, l.EinstellungenUnlesbar = []string{}, true },
			bereich:  "Admin-Konten",
			stufe:    StufeKritisch,
			enthaelt: "Kein aktives Admin-Konto",
		},
		{
			// Als leer gelesen hieße der Punkt in Ordnung, und das Ignorieren einer falschen Adresse endete.
			name:     "Alarm-Empfänger nicht lesbar",
			aendere:  func(l *Lage) { l.EinstellungenUnlesbar = true },
			bereich:  "Admin-Konten",
			stufe:    StufeWarnung,
			enthaelt: "konnten nicht gelesen werden",
		},
		{
			// Den Eintrag verwirft der Versand; ohne eine gültige Adresse geht der Alarm an alle Admins.
			name:     "Alarm-Empfänger ohne Adresse",
			aendere:  func(l *Lage) { l.AlarmEmpfaenger = "it, leitung" },
			bereich:  "Admin-Konten",
			stufe:    StufeWarnung,
			enthaelt: "Die Kritisch-Alarme gehen an dieses Konto. Keine Mailadresse unter den Alarm-Empfängern: it, leitung.",
		},
		{
			name:     "ein Alarm-Empfänger ohne Adresse",
			aendere:  func(l *Lage) { l.AlarmEmpfaenger = "it.schule.example; leitung@schule.example" },
			bereich:  "Admin-Konten",
			stufe:    StufeWarnung,
			enthaelt: "die konfigurierten Empfänger: leitung@schule.example. Keine Mailadresse unter den Alarm-Empfängern: it.schule.example.",
		},
		{
			// Konten aus der bisherigen Bibliothekssoftware ohne E-Mail tragen eine Adresse, die es nicht gibt.
			name:     "kein Admin hat eine Adresse",
			aendere:  func(l *Lage) { l.AdminErreichbar = 0 },
			bereich:  "Admin-Konten",
			stufe:    StufeWarnung,
			enthaelt: "Kein Admin-Konto hat eine Adresse, an die eine Mail geht.",
		},
		{
			name:     "Live-Rechte nicht lesbar",
			aendere:  func(l *Lage) { l.RechteLive = nil },
			bereich:  "Rechte-Vorgabe",
			stufe:    StufeWarnung,
			enthaelt: "nicht gelesen",
		},
		// Nächtliches Backup: Mit diesen Befunden erreicht ein stehender Backup-Job die
		// tägliche Alarm-Mail.
		{
			name:     "Backup-Key fehlt",
			aendere:  func(l *Lage) { l.BackupSchluesselGesetzt = false },
			bereich:  "Nächtliches Backup",
			stufe:    StufeKritisch,
			enthaelt: "BACKUP_ENCRYPTION_KEY",
		},
		{
			name:     "noch nie ein Backup",
			aendere:  func(l *Lage) { l.LetztesBackup = nil },
			bereich:  "Nächtliches Backup",
			stufe:    StufeKritisch,
			enthaelt: "Noch nie",
		},
		{
			name:     "Backup älter als 48h",
			aendere:  func(l *Lage) { l.LetztesBackup = vorStunden(50) },
			bereich:  "Nächtliches Backup",
			stufe:    StufeKritisch,
			enthaelt: "vor 50 Stunden",
		},
		{
			name:     "ein Lauf verpasst (26h)",
			aendere:  func(l *Lage) { l.LetztesBackup = vorStunden(30) },
			bereich:  "Nächtliches Backup",
			stufe:    StufeWarnung,
			enthaelt: "verpasst",
		},
		{
			name:     "schwacher Backup-Key",
			aendere:  func(l *Lage) { l.BackupSchluesselSchwach = true },
			bereich:  "Nächtliches Backup",
			stufe:    StufeWarnung,
			enthaelt: "weniger als 32 Zeichen",
		},
		// Restore-Probe: Ein Backup, das sich nicht einspielen lässt, ist so viel wert wie
		// keins, und ohne diese Befunde erführe das niemand vor dem Ernstfall.
		{
			name:     "Restore-Probe nie gelaufen",
			aendere:  func(l *Lage) { l.RestoreProbe = nil },
			bereich:  "Restore-Probe",
			stufe:    StufeWarnung,
			enthaelt: "kein Probelauf",
		},
		{
			name: "Restore-Probe fehlgeschlagen",
			aendere: func(l *Lage) {
				l.RestoreProbe = &jobs.RestoreProbeErgebnis{
					Zeitpunkt: *vorStunden(24), Erfolg: false,
					Fehler: "entschlüsselung fehlgeschlagen (falscher Schlüssel oder beschädigte Datei)",
				}
			},
			bereich:  "Restore-Probe",
			stufe:    StufeKritisch,
			enthaelt: "FEHLGESCHLAGEN",
		},
		{
			name: "Restore-Probe steht still",
			aendere: func(l *Lage) {
				l.RestoreProbe = &jobs.RestoreProbeErgebnis{
					Zeitpunkt: *vorStunden(12 * 24), Erfolg: true, Tabellen: 31,
				}
			},
			bereich:  "Restore-Probe",
			stufe:    StufeKritisch,
			enthaelt: "steht still",
		},
	}

	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			l := lageEingerichtet()
			f.aendere(&l)
			befunde := Pruefe(l)

			b := befundZu(t, befunde, f.bereich)
			if b.Stufe != f.stufe {
				t.Errorf("Stufe %q statt %q: %s", b.Stufe, f.stufe, b.Befund)
			}
			zusammen := b.Befund + " " + b.Folge + " " + b.Abhilfe
			if !strings.Contains(zusammen, f.enthaelt) {
				t.Errorf("die Meldung nennt %q nicht: %s", f.enthaelt, zusammen)
			}

			// Ein Mangel ohne Abhilfe landet auf einem Zettel statt in der .env.
			if b.Abhilfe == "" {
				t.Errorf("%s meldet einen Mangel, sagt aber nicht, was zu tun ist", b.Bereich)
			}
			if b.Folge == "" {
				t.Errorf("%s meldet einen Mangel, sagt aber nicht, warum er zählt", b.Bereich)
			}
			// Die Restore-Probe läuft nur sonntags, und „Fehler im Log“ zählt 24 Stunden.
			if f.bereich != "Restore-Probe" && strings.Contains(b.Abhilfe, "Container-Logs") && !zeigtZuerstAufFehlerImLog(b.Abhilfe) {
				t.Errorf("%s schickt in die Container-Logs, ohne vorher „Einstellungen → Fehler im Log“ zu nennen: %s", b.Bereich, b.Abhilfe)
			}
			// Die Jobs laufen nach UTC, in Deutschland eine oder zwei Stunden später; eine Uhrzeit
			// hier stimmte für den Leser nie.
			if uhrzeit.MatchString(b.Abhilfe) {
				t.Errorf("%s nennt eine Uhrzeit in der Abhilfe: %s", b.Bereich, b.Abhilfe)
			}

			// Die anderen Bereiche bleiben still: Löst eine fehlende Einstellung fünf
			// Meldungen aus, ist der Wächter nicht zu gebrauchen.
			for _, andere := range befunde {
				if andere.Bereich != f.bereich && andere.Stufe != StufeOK {
					t.Errorf("Nebenwirkung: %s meldet %q, obwohl nur %q verstellt wurde",
						andere.Bereich, andere.Stufe, f.bereich)
				}
			}
		})
	}
}

// Eine Adresse ohne Schema bekommt im Link https (bestelllink.Adresse); das ist keine Lücke.
func TestBetriebsbereitschaft_AdresseOhneSchemaGiltAlsHTTPS(t *testing.T) {
	l := lageEingerichtet()
	l.OeffentlicheAdresse = "bibliothek.schule.example"
	if b := befundZu(t, Pruefe(l), "Bestell-Bestätigungslink"); b.Stufe != StufeOK {
		t.Errorf("Pruefe mit der Adresse %q: Stufe %q, erwartet %q (%s)", l.OeffentlicheAdresse, b.Stufe, StufeOK, b.Befund)
	}
}

// Auf dem Entwicklungsrechner sind mock-Anmeldung und Beispiel-Geheimnisse richtig. Meldete
// die Prüfung sie dort als Mangel, wäre sie dauerhaft rot und damit wertlos.
func TestBetriebsbereitschaft_SpielwieseIstKeinMangel(t *testing.T) {
	for _, env := range []string{"local", "development", "test"} {
		l := lageEingerichtet()
		l.Umgebung = env
		l.IMAPHost = "mock"
		l.JWTGeheimnis = "super-secret-default-key-at-least-32-bytes"
		l.Schluessel = "super-secure-aes-key-32-chars-ok"
		l.GeheimnisSchutzScharf = false
		// Auf dem Entwicklungsrechner gibt es weder Schlüssel noch Backup-Dateien.
		l.BackupSchluesselGesetzt = false
		l.LetztesBackup = nil

		for _, bereich := range []string{"Anmeldung", "Geheimnisse", "Nächtliches Backup"} {
			if b := befundZu(t, Pruefe(l), bereich); b.Stufe != StufeOK {
				t.Errorf("APP_ENV=%s: %s meldet %q — auf der Spielwiese ist das richtig so (%s)",
					env, bereich, b.Stufe, b.Befund)
			}
		}
	}
}

// rueckstandSauber liefert den Rückstand einer Nacht, die getan hat, was sie soll: alle
// Routinen erhoben, keine überfällige Zeile, keine Frist auf 0.
func rueckstandSauber() []repository.LoeschRueckstand {
	return []repository.LoeschRueckstand{
		{Routine: "Schüler-Anonymisierung", Frist: "180 Tage nach dem Löschen, für Ehemalige 360 Tage Karenz"},
		{Routine: "Ehemalige endgültig löschen", Frist: "30 Tage nach Schuljahresende"},
		{Routine: "Lesehistorie Schülerbücherei", Frist: "90 Tage"},
		{Routine: "Lesehistorie Lernmittel", Frist: "730 Tage"},
		{Routine: "Erledigte Anliegen", Frist: "365 Tage"},
		{Routine: "Audit-Aufbewahrung", Frist: "24 Monate"},
	}
}

// Die schärfste Stufe gewinnt, gleich an welcher Stelle sie steht; ohne Befund ist alles in
// Ordnung.
func TestGesamt(t *testing.T) {
	befunde := func(stufen ...string) []Befund {
		var b []Befund
		for _, s := range stufen {
			b = append(b, Befund{Stufe: s})
		}
		return b
	}
	for _, f := range []struct {
		stufen []string
		want   string
	}{
		{nil, StufeOK},
		{[]string{StufeOK, StufeOK}, StufeOK},
		{[]string{StufeOK, StufeWarnung, StufeOK}, StufeWarnung},
		{[]string{StufeWarnung, StufeKritisch, StufeOK}, StufeKritisch},
		{[]string{StufeKritisch, StufeWarnung}, StufeKritisch},
		{[]string{StufeOK, StufeKritisch}, StufeKritisch},
	} {
		if ist := Gesamt(befunde(f.stufen...)); ist != f.want {
			t.Errorf("Gesamt über %v: %s, erwartet %s", f.stufen, ist, f.want)
		}
	}
}

// Der Bereitschafts-Alarm erkennt einen neuen kritischen Befund an seinem Bereich (AlarmPunkte).
// Trügen zwei Prüfungen denselben, käme ein neuer Befund der zweiten erst mit der Erinnerung am
// nächsten Tag.
func TestPruefe_JederBereichKommtEinmalVor(t *testing.T) {
	gesehen := map[string]bool{}
	for _, b := range Pruefe(Lage{}) {
		if b.Bereich == "" || gesehen[b.Bereich] {
			t.Errorf("Bereich %q ist leer oder kommt doppelt vor", b.Bereich)
		}
		gesehen[b.Bereich] = true
	}
	if len(gesehen) < 20 {
		t.Fatalf("nur %d Bereiche geprüft, die Selbstprüfung hat 21", len(gesehen))
	}
}

// Ein Verteiler mit Strichpunkt, wie ein Mailprogramm ihn schreibt, gilt: Die Seite nennt jede Adresse.
func TestAlarmEmpfaengerMitStrichpunkt(t *testing.T) {
	b := pruefeAdminKonten(Lage{AdminKonten: []string{"A (a@schule.example)"}, AdminErreichbar: 1, AlarmEmpfaenger: "it@schule.example; leitung@schule.example"})
	want := "1 Admin-Konto mit Vollzugriff: A (a@schule.example). Die Kritisch-Alarme gehen an die konfigurierten Empfänger: it@schule.example, leitung@schule.example."
	if b.Stufe != StufeOK || b.Befund != want || b.Folge != "" || b.Abhilfe != "" {
		t.Errorf("pruefeAdminKonten = %+v, erwartet ok und %q", b, want)
	}
}

// Mit einem Verteiler braucht kein Admin eine eigene Adresse.
func TestAlarmEmpfaengerErsetzenDieAdresseDerAdmins(t *testing.T) {
	b := pruefeAdminKonten(Lage{AdminKonten: []string{"A (altsoftware-1@altsoftware.invalid)"}, AlarmEmpfaenger: "it@schule.example"})
	if b.Stufe != StufeOK {
		t.Errorf("pruefeAdminKonten = %+v, erwartet ok", b)
	}
}
