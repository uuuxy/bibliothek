package docs_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Gate: Jede Umgebungsvariable, die Compose dem Backend gibt, wird auch gelesen. Eine Zeile,
// nach der kein Go-Code fragt, sieht aus wie eine Einstellung: Wer etwa DB_HOST ändert und neu
// startet, wundert sich, denn die Verbindung kommt aus DATABASE_URL.
//
// Die Gegenrichtung (Go liest etwas, das Compose nicht durchreicht) ist der teurere Fall: Dann
// fällt etwa der nächtliche Backup-Job still aus. Sie prüft TestGelesenesReichtComposeDurch
// weiter unten.
var composeVariable = regexp.MustCompile(`^\s+-\s+([A-Z0-9_]+)=`)

// dienstBlock liefert den Abschnitt eines Dienstes einer Compose-Datei.
func dienstBlock(t *testing.T, inhalt, dienst string) string {
	t.Helper()
	start := strings.Index(inhalt, "\n  "+dienst+":")
	if start < 0 {
		t.Fatalf("kein %s-Dienst in der Compose-Datei — dieses Gate wäre still grün", dienst)
	}
	rest := inhalt[start+1:]
	// Der nächste Dienst auf derselben Ebene beendet den Block.
	if m := regexp.MustCompile(`\n  [a-z0-9_-]+:\n`).FindStringIndex(rest); m != nil {
		return rest[:m[0]]
	}
	return rest
}

func TestComposeVariablenWerdenGelesen(t *testing.T) {
	// Der Go-Code des Servers als eine Zeichenkette: gesucht wird der Name in
	// Anführungszeichen, so wie os.Getenv ihn nimmt.
	var quellen strings.Builder
	err := filepath.Walk("..", func(pfad string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if name := info.Name(); name == "node_modules" || name == ".git" || name == "frontend" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return nil
		}
		inhalt, err := os.ReadFile(pfad) //nolint:gosec // Repo-eigene Quellen
		if err != nil {
			return err
		}
		quellen.Write(inhalt)
		return nil
	})
	if err != nil {
		t.Fatalf("Go-Quellen sammeln: %v", err)
	}
	code := quellen.String()
	if len(code) < 100_000 {
		t.Fatalf("nur %d Bytes Go-Code gesammelt — der Sammler greift ins Leere", len(code))
	}

	for _, datei := range []string{"../docker-compose.yml", "../docker-compose.local.yml"} {
		inhalt := lies(t, datei)
		gesehen := map[string]bool{}
		var namen []string
		for _, zeile := range strings.Split(dienstBlock(t, inhalt, "backend"), "\n") {
			m := composeVariable.FindStringSubmatch(zeile)
			if m == nil || gesehen[m[1]] {
				continue
			}
			gesehen[m[1]] = true
			namen = append(namen, m[1])
		}
		if len(namen) < 10 {
			t.Fatalf("%s: nur %d Variablen gefunden — der Sammler greift ins Leere", datei, len(namen))
		}
		sort.Strings(namen)
		for _, name := range namen {
			if !strings.Contains(code, `"`+name+`"`) {
				t.Errorf("%s reicht %s in den Container, aber kein Go-Code liest es — "+
					"entweder die Zeile streichen oder den Leser bauen (eine Zeile, die nach "+
					"Einstellung aussieht und keine ist, kostet jemanden eine Stunde)", datei, name)
			}
		}
	}
}

// Für fünf Variablen, die der Server liest, hält dieses Gate die Form fest, in der
// docker-compose.yml sie durchreicht (${NAME:-}, leer heißt Vorgabe des Servers); dass
// überhaupt durchgereicht wird, prüft die allgemeine Ratsche TestGelesenesReichtComposeDurch
// darunter.
func TestComposeReichtDieFuenfVariablenDurch(t *testing.T) {
	block := dienstBlock(t, lies(t, "../docker-compose.yml"), "backend")
	for _, name := range []string{
		"ALLOWED_ORIGIN", "RATE_LIMIT", "IMAP_PORT", "SMTP_ALLOW_INSECURE_TLS", "SMTP_ALLOW_PLAINTEXT",
	} {
		// Als ${NAME:-}: Leer ergibt die eingebaute Vorgabe. Ein fester Wert hier würde die
		// Vorgabe des Servers überstimmen, ohne dass es jemand in der .env sieht.
		if !strings.Contains(block, "      - "+name+"=${"+name+":-}\n") {
			t.Errorf("docker-compose.yml reicht %s nicht als ${%s:-} an das Backend durch — "+
				"im Container gälte immer die eingebaute Vorgabe, egal was in der .env steht", name, name)
		}
	}
}

// Die Gegenrichtung: Was der Go-Code aus der Umgebung liest, muss docker-compose.yml dem
// Backend auch geben — sonst gilt im Container immer die eingebaute Vorgabe, egal was in
// der .env steht. Fehlt die Zeile, fällt etwa der nächtliche Backup-Job still aus.
//
// composeAusnahmen sind die Namen, die der Backend-Container nicht bekommen soll, je mit
// Begründung. Die Liste ist eine Ratsche in beide Richtungen: Ein neuer gelesener Name ohne
// Compose-Zeile ist rot, und ein Eintrag hier, den niemand mehr liest oder den Compose
// inzwischen durchreicht, ebenfalls — eine Liste, die Erledigtes weiterführt, verliert ihre
// Aussage.
//
// Blindheit: Gesehen werden os.Getenv und os.LookupEnv mit einem Text oder einer
// auflösbaren Konstante. Ein Name, der zusammengesetzt wird oder über eine Hilfsfunktion
// mit Parameter gelesen wird, bleibt unsichtbar. Geprüft wird nur docker-compose.yml, nicht
// die lokale Datei.
var composeAusnahmen = map[string]string{
	"TEST_DATABASE_URL":        "internal/pgtest — nur für Tests, im Container gibt es keine Test-Datenbank",
	"ALTSOFTWARE_PASSWORT":     "cmd/altsoftware-altbestand — Passwort eines Pakets, nur beim Aufruf des Werkzeugs übergeben; der laufende Server bekommt es mit dem Paket und merkt es sich nicht",
	"NEUER_APP_ENCRYPTION_KEY": "cmd/rotate-encryption-key — nur beim Wechsel des Schlüssels, per docker compose exec -e übergeben; der laufende Server soll ihn nicht kennen (SECURITY.md)",
}

var (
	// os.Getenv("NAME"), os.LookupEnv("NAME") — und dieselben Aufrufe mit einer Konstante.
	envLesestelle = regexp.MustCompile(`os\.(?:Getenv|LookupEnv)\(\s*([^)]+?)\s*\)`)
	// const name = "WERT" bzw. name = "WERT" in einem const-Block.
	envKonstante = regexp.MustCompile(`(?m)^\s*(?:const\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=\s*"([A-Z][A-Z0-9_]*)"`)
)

func TestGelesenesReichtComposeDurch(t *testing.T) {
	var quellen strings.Builder
	err := filepath.Walk("..", func(pfad string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if name := info.Name(); name == "node_modules" || name == ".git" || name == "frontend" || name == "tmp" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return nil
		}
		inhalt, err := os.ReadFile(pfad) //nolint:gosec // Repo-eigene Quellen
		if err != nil {
			return err
		}
		quellen.Write(inhalt)
		quellen.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatalf("Go-Quellen sammeln: %v", err)
	}
	code := quellen.String()

	konstanten := map[string]string{}
	for _, m := range envKonstante.FindAllStringSubmatch(code, -1) {
		konstanten[m[1]] = m[2]
	}

	gelesen := map[string]bool{}
	for _, m := range envLesestelle.FindAllStringSubmatch(code, -1) {
		argument := m[1]
		if strings.HasPrefix(argument, `"`) {
			gelesen[strings.Trim(argument, `"`)] = true
			continue
		}
		// crypto.SchluesselVariable → SchluesselVariable. Lässt sich eine Lesestelle nicht
		// auflösen, sähe die Ratsche sie nicht — dann lieber rot als still grün.
		bezeichner := argument[strings.LastIndex(argument, ".")+1:]
		wert, ok := konstanten[bezeichner]
		if !ok {
			t.Errorf("os.Getenv(%s): Der Name lässt sich nicht auflösen — keine Konstante %q mit "+
				"einem Wert in GROSSBUCHSTABEN gefunden. Die Ratsche sähe diese Lesestelle nicht.",
				argument, bezeichner)
			continue
		}
		gelesen[wert] = true
	}
	// Die Nicht-leer-Garantie: Greift das Muster ins Leere, wäre alles Folgende still grün.
	if len(gelesen) < 25 {
		t.Fatalf("nur %d gelesene Umgebungsnamen erkannt — das Muster greift vermutlich nicht mehr", len(gelesen))
	}

	durchgereicht := map[string]bool{}
	for _, zeile := range strings.Split(dienstBlock(t, lies(t, "../docker-compose.yml"), "backend"), "\n") {
		if m := composeVariable.FindStringSubmatch(zeile); m != nil {
			durchgereicht[m[1]] = true
		}
	}

	var namen []string
	for name := range gelesen {
		namen = append(namen, name)
	}
	sort.Strings(namen)
	for _, name := range namen {
		if !durchgereicht[name] && composeAusnahmen[name] == "" {
			t.Errorf("Der Go-Code liest %s, docker-compose.yml gibt es dem Backend nicht — im Container "+
				"gälte immer die eingebaute Vorgabe.\n→ Als „- %s=${%s:-}“ in den backend-Block aufnehmen, "+
				"oder mit Begründung in composeAusnahmen eintragen.", name, name, name)
		}
	}
	for name, grund := range composeAusnahmen {
		switch {
		case !gelesen[name]:
			t.Errorf("composeAusnahmen führt %s (%s), aber kein Go-Code liest es mehr — austragen.", name, grund)
		case durchgereicht[name]:
			t.Errorf("composeAusnahmen führt %s, docker-compose.yml reicht es aber durch — austragen.", name)
		}
	}
}

// Im Betriebs-Compose hängt die Datenbank nur am Netz intern: Am gemeinsamen Netz
// caddy_global_net erreichte jeder andere Container ihren Port. APP_ENV steht dort fest auf
// production, denn local, development und test aus der .env ließen die Beispiel-Geheimnisse und
// IMAP_HOST=mock zu.
func TestCompose_DatenbankImEigenenNetzAppEnvFest(t *testing.T) {
	inhalt := lies(t, "../docker-compose.yml")
	if !strings.Contains(dienstBlock(t, inhalt, "backend"), "\n      - APP_ENV=production\n") {
		t.Error("docker-compose.yml setzt APP_ENV im backend-Block nicht fest auf production")
	}
	datenbank := dienstBlock(t, inhalt, "postgres-db")
	if !strings.Contains(datenbank, "\n    networks:\n      - intern\n") || strings.Contains(datenbank, "      - default") {
		t.Error("Die Datenbank hängt nicht allein am Netz intern; am gemeinsamen Netz erreichte sie jeder Container")
	}
}

// Die Datenbank bekommt in jeder Compose-Datei mindestens 256 MB gemeinsamen Speicher. Die
// Docker-Vorgabe von 64 MB läuft voll, wenn mehrere Plätze zugleich große Listen laden, und
// Postgres bricht die Abfrage dann mit SQLSTATE 53100 ab (Doku des Postgres-Images, shm-size).
func TestCompose_DatenbankHatGenugGemeinsamenSpeicher(t *testing.T) {
	groesse := regexp.MustCompile(`\n    shm_size: (\d+)mb\n`)
	for _, datei := range []string{"../docker-compose.yml", "../docker-compose.local.yml", "../scripts/generalprobe/docker-compose.yml"} {
		m := groesse.FindStringSubmatch(dienstBlock(t, lies(t, datei), "postgres-db"))
		if m == nil {
			t.Errorf("%s: postgres-db ohne shm_size in mb, es gilt die Docker-Vorgabe von 64 MB", datei)
			continue
		}
		if mb, err := strconv.Atoi(m[1]); err != nil || mb < 256 {
			t.Errorf("%s: shm_size %smb, gebraucht werden mindestens 256mb", datei, m[1])
		}
	}
}
