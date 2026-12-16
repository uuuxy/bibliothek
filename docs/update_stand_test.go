package docs_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// update.sh spielt am Schulserver nur Releases ein und folgt am Testserver main,
// mit frischem Datenbank-Image und frischen Basis-Images in beiden Fällen. Die Tests fahren das
// echte Skript in einem Wegwerf-Repo: drei Commits auf main, die ersten zwei als v1.0.0 und
// v1.1.0 getaggt, der Server auf dem ersten. docker ist ein Stellvertreter im PATH, der jeden
// Aufruf mitschreibt und nach dem Bau dessen Commit als den des laufenden Images meldet. Nach
// `up -d` meldet er einen neuen Backend-Container, außer GLEICHER_CONTAINER ist gesetzt. Die
// Datenbank läuft, außer DATENBANK_STEHT ist gesetzt; VOLUMES sind die vorhandenen Volumes. Mit
// VOLUMES_SCHEITERN oder CONFIG_SCHEITERT schlägt die Frage danach fehl.

// updateLauf ist das Ergebnis eines Laufs: Ausgabe, Fehler, der Commit des Servers danach, die
// Aufrufe von docker und die Commits des Ursprungs (alt, Release v1.1.0, Spitze von main).
type updateLauf struct {
	ausgabe, kopf, docker string
	err                   error
	alt, release, spitze  string
}

// fahreUpdate ruft jedes vorher mit dem Ordner des Servers, bevor update.sh läuft; was es
// zurückgibt, kommt in die Umgebung des Laufs.
func fahreUpdate(t *testing.T, envZeile string, mitTags, serverVorn bool, vorher ...func(server string) []string) updateLauf {
	t.Helper()
	for _, werkzeug := range []string{"bash", "git", "gzip"} {
		if _, err := exec.LookPath(werkzeug); err != nil {
			t.Fatalf("%s fehlt: %v", werkzeug, err)
		}
	}
	skript := lies(t, "../update.sh")
	wurzel := t.TempDir()
	git := func(ordner string, argumente ...string) string {
		t.Helper()
		return fuehreGitAus(t, ordner, argumente...)
	}
	schreibe := func(pfad, inhalt string, modus os.FileMode) {
		t.Helper()
		if err := os.WriteFile(pfad, []byte(inhalt), modus); err != nil {
			t.Fatal(err)
		}
	}

	var lauf updateLauf
	quelle := filepath.Join(wurzel, "quelle.git")
	arbeit := filepath.Join(wurzel, "arbeit")
	server := filepath.Join(wurzel, "server")
	git(wurzel, "init", "-q", "--bare", "-b", "main", quelle)
	git(wurzel, "clone", "-q", quelle, arbeit)
	schreibe(filepath.Join(arbeit, "update.sh"), skript, 0o755)
	git(arbeit, "add", "update.sh")
	git(arbeit, "commit", "-qm", "alt")
	lauf.alt = git(arbeit, "rev-parse", "HEAD")
	if mitTags {
		git(arbeit, "tag", "v1.0.0")
	}
	git(arbeit, "push", "-q", "--tags", "origin", "HEAD:main")
	git(wurzel, "clone", "-q", quelle, server)

	for _, schritt := range []string{"release", "spitze"} {
		schreibe(filepath.Join(arbeit, schritt+".txt"), schritt+"\n", 0o644)
		git(arbeit, "add", schritt+".txt")
		git(arbeit, "commit", "-qm", schritt)
		if schritt == "release" {
			lauf.release = git(arbeit, "rev-parse", "HEAD")
			if mitTags {
				git(arbeit, "tag", "v1.1.0")
			}
		}
	}
	lauf.spitze = git(arbeit, "rev-parse", "HEAD")
	git(arbeit, "push", "-q", "--tags", "origin", "HEAD:main")
	if serverVorn {
		git(server, "pull", "-q")
	}
	if envZeile != "" {
		schreibe(filepath.Join(server, ".env"), envZeile+"\n", 0o600)
	}

	bin := filepath.Join(wurzel, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	protokoll := filepath.Join(wurzel, "docker.log")
	gebaut := filepath.Join(wurzel, "gebaut")
	kennung := filepath.Join(wurzel, "kennung")
	schreibe(filepath.Join(bin, "docker"), `#!/bin/sh
echo "$*" >> "`+protokoll+`"
case "$1" in
  ps) [ -n "$DATENBANK_STEHT" ] || echo bibliothek-db ;;
  volume) [ -z "$VOLUMES_SCHEITERN" ] || exit 1; printf '%s\n' $VOLUMES ;;
  exec)
    case "$*" in
      *"printenv GIT_COMMIT"*) cat "`+gebaut+`" 2>/dev/null || echo alt ;;
      *pg_dump*) echo "-- Probe-Dump" ;;
    esac ;;
  inspect)
    case "$*" in
      *.Id*) cat "`+kennung+`" 2>/dev/null || echo alter-container ;;
      *) echo healthy ;;
    esac ;;
  logs) echo '{"level":"INFO","msg":"Zeile aus dem alten Container"}' ;;
  compose)
    case "$*" in
      *" config"*)
        [ -z "$CONFIG_SCHEITERT" ] || exit 1
        printf 'services:\n  postgres-db:\n    volumes:\n      - source: postgres_data\n'
        printf 'volumes:\n  bibliothek_backups:\n    name: server_bibliothek_backups\n'
        printf '  postgres_data:\n    name: server_postgres_data\n' ;;
      *build*) printf '%s' "$GIT_COMMIT" > "`+gebaut+`" ;;
      *"up -d"*) [ -n "$GLEICHER_CONTAINER" ] || echo neuer-container > "`+kennung+`" ;;
    esac ;;
esac
exit 0
`, 0o755)

	befehl := exec.Command("bash", filepath.Join(server, "update.sh"))
	befehl.Dir = server
	befehl.Env = append(gitUmgebung(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, vorbereite := range vorher {
		befehl.Env = append(befehl.Env, vorbereite(server)...)
	}
	roh, err := befehl.CombinedOutput()
	lauf.ausgabe, lauf.err = string(roh), err
	lauf.kopf = git(server, "rev-parse", "HEAD")
	if aufrufe, lesefehler := os.ReadFile(protokoll); lesefehler == nil {
		lauf.docker = string(aufrufe)
	}
	return lauf
}

// gitUmgebung ist die Umgebung der Wegwerf-Repos: ohne die Einstellungen des Rechners, mit
// festem Autor.
func gitUmgebung() []string {
	return append(umgebungOhneGit(),
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Probe", "GIT_AUTHOR_EMAIL=probe@example.invalid",
		"GIT_COMMITTER_NAME=Probe", "GIT_COMMITTER_EMAIL=probe@example.invalid")
}

// fuehreGitAus führt git in ordner aus und liefert die Ausgabe ohne Zeilenende.
func fuehreGitAus(t *testing.T, ordner string, argumente ...string) string {
	t.Helper()
	befehl := exec.Command("git", argumente...)
	befehl.Dir = ordner
	befehl.Env = gitUmgebung()
	ausgabe, err := befehl.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", argumente, err, ausgabe)
	}
	return strings.TrimSpace(string(ausgabe))
}

// schreibeGeschichteUm gibt jedem Commit von main im Ordner arbeit eine neue Kennung bei
// gleichem Inhalt, wie git filter-repo, wenn es nur Nachrichten ändert. Die Tags ziehen auf die
// neuen Commits um, und beides geht mit --force in den Ursprung. Geliefert wird die neue Kennung
// von v1.1.0.
func schreibeGeschichteUm(t *testing.T, arbeit string) string {
	t.Helper()
	neu := map[string]string{}
	eltern := ""
	for _, alt := range strings.Fields(fuehreGitAus(t, arbeit, "rev-list", "--reverse", "main")) {
		argumente := []string{"commit-tree", alt + "^{tree}", "-m", "neu geschrieben"}
		if eltern != "" {
			argumente = append(argumente, "-p", eltern)
		}
		eltern = fuehreGitAus(t, arbeit, argumente...)
		neu[alt] = eltern
	}
	fuehreGitAus(t, arbeit, "reset", "-q", "--hard", eltern)
	for _, tag := range strings.Fields(fuehreGitAus(t, arbeit, "tag", "--list")) {
		fuehreGitAus(t, arbeit, "tag", "-f", tag, neu[fuehreGitAus(t, arbeit, "rev-parse", tag+"^{commit}")])
	}
	fuehreGitAus(t, arbeit, "push", "-q", "--force", "--tags", "origin", "HEAD:main")
	return fuehreGitAus(t, arbeit, "rev-parse", "v1.1.0^{commit}")
}

// pruefeFrischeImages: das Datenbank-Image geholt, gebaut mit --pull, dann gestartet, in dieser
// Reihenfolge.
func pruefeFrischeImages(t *testing.T, lauf updateLauf) {
	t.Helper()
	letzte := -1
	for _, schritt := range []string{"pull postgres-db", "build --pull", "up -d"} {
		stelle := strings.Index(lauf.docker, "docker-compose.yml "+schritt)
		if stelle < 0 || stelle < letzte {
			t.Errorf("docker compose %s fehlt oder steht außer der Reihe:\n%s", schritt, lauf.docker)
		}
		letzte = stelle
	}
}

func TestUpdate_ReleaseNimmtDasNeuesteTagStattMain(t *testing.T) {
	lauf := fahreUpdate(t, "UPDATE_STAND=release", true, false)
	if lauf.err != nil {
		t.Fatalf("update.sh: %v\n%s", lauf.err, lauf.ausgabe)
	}
	if lauf.kopf != lauf.release {
		t.Errorf("Server steht auf %s, erwartet v1.1.0 (%s), nicht die Spitze von main (%s)", lauf.kopf, lauf.release, lauf.spitze)
	}
	if !strings.Contains(lauf.ausgabe, "Stand: Release v1.1.0") {
		t.Errorf("die Ausgabe nennt das Release nicht:\n%s", lauf.ausgabe)
	}
	pruefeFrischeImages(t, lauf)
}

func TestUpdate_OhneEintragFolgtMain(t *testing.T) {
	lauf := fahreUpdate(t, "", true, false)
	if lauf.err != nil {
		t.Fatalf("update.sh: %v\n%s", lauf.err, lauf.ausgabe)
	}
	if lauf.kopf != lauf.spitze {
		t.Errorf("Server steht auf %s, erwartet die Spitze von main (%s)", lauf.kopf, lauf.spitze)
	}
	pruefeFrischeImages(t, lauf)
}

// Ohne Release bricht das Update ab, bevor es etwas tut: keine Sicherung, kein Wechsel, kein Bau.
func TestUpdate_OhneReleaseBrichtVorDerSicherungAb(t *testing.T) {
	lauf := fahreUpdate(t, "UPDATE_STAND=release", false, false)
	if lauf.err == nil || !strings.Contains(lauf.ausgabe, "Kein Release gefunden") {
		t.Fatalf("update.sh hätte ohne Release abbrechen sollen (err=%v):\n%s", lauf.err, lauf.ausgabe)
	}
	if lauf.kopf != lauf.alt {
		t.Errorf("Server steht auf %s, erwartet unverändert %s", lauf.kopf, lauf.alt)
	}
	if strings.Contains(lauf.docker, "pg_dump") || strings.Contains(lauf.docker, "compose") {
		t.Errorf("vor dem Abbruch lief schon etwas:\n%s", lauf.docker)
	}
}

// Ein Tippfehler im Wert fällt nicht still auf main zurück; am Schulserver spielte das den
// ungeprüften Zweig ein.
func TestUpdate_UnbekannterStandBrichtAb(t *testing.T) {
	lauf := fahreUpdate(t, "UPDATE_STAND=Release", true, false)
	if lauf.err == nil || !strings.Contains(lauf.ausgabe, "UPDATE_STAND=Release in der .env ist unbekannt") {
		t.Fatalf("update.sh hätte den Wert ablehnen sollen (err=%v):\n%s", lauf.err, lauf.ausgabe)
	}
	if lauf.kopf != lauf.alt || strings.Contains(lauf.docker, "pg_dump") {
		t.Errorf("vor dem Abbruch lief schon etwas (Server %s, docker: %s)", lauf.kopf, lauf.docker)
	}
}

// Steht der Server schon weiter als das neueste Release, wechselt das Update nicht zurück:
// Migrationen laufen nur vorwärts. Es bricht ab, bevor es etwas tut.
func TestUpdate_ReleaseHinterDemStandBrichtAb(t *testing.T) {
	lauf := fahreUpdate(t, "UPDATE_STAND=release", true, true)
	if lauf.err == nil || !strings.Contains(lauf.ausgabe, "liegt nicht nach dem Stand im Arbeitsverzeichnis") {
		t.Fatalf("update.sh hätte den Rückschritt ablehnen sollen (err=%v):\n%s", lauf.err, lauf.ausgabe)
	}
	if lauf.kopf != lauf.spitze || strings.Contains(lauf.docker, "pg_dump") {
		t.Errorf("vor dem Abbruch lief schon etwas (Server %s, docker: %s)", lauf.kopf, lauf.docker)
	}
}

// Nach einem Umschreiben der Geschichte trägt jeder Stand eine neue Kennung. Das Update erkennt
// den Stand am Server an seinem Inhalt in der Geschichte des Releases wieder und läuft wie sonst.
func TestUpdate_ReleaseNachNeuGeschriebenerGeschichte(t *testing.T) {
	var neuesRelease string
	lauf := fahreUpdate(t, "UPDATE_STAND=release", true, false, func(server string) []string {
		neuesRelease = schreibeGeschichteUm(t, filepath.Join(filepath.Dir(server), "arbeit"))
		return nil
	})
	if lauf.err != nil {
		t.Fatalf("update.sh: %v\n%s", lauf.err, lauf.ausgabe)
	}
	if neuesRelease == lauf.release {
		t.Fatalf("das Umschreiben ließ v1.1.0 auf %s", lauf.release)
	}
	if lauf.kopf != neuesRelease {
		t.Errorf("Server steht auf %s, erwartet das neu geschriebene v1.1.0 (%s)", lauf.kopf, neuesRelease)
	}
	if !strings.Contains(lauf.ausgabe, "Geschichte des Repositorys ist neu geschrieben") {
		t.Errorf("die Ausgabe nennt das Umschreiben nicht:\n%s", lauf.ausgabe)
	}
	pruefeFrischeImages(t, lauf)
}

// Auch in neu geschriebener Geschichte geht es nur vorwärts: Steht der Server weiter als das
// neueste Release, findet sich sein Inhalt dort nicht, und das Update tut nichts.
func TestUpdate_NeuGeschriebeneGeschichteHinterDemStandBrichtAb(t *testing.T) {
	lauf := fahreUpdate(t, "UPDATE_STAND=release", true, true, func(server string) []string {
		schreibeGeschichteUm(t, filepath.Join(filepath.Dir(server), "arbeit"))
		return nil
	})
	if lauf.err == nil || !strings.Contains(lauf.ausgabe, "liegt nicht nach dem Stand im Arbeitsverzeichnis") {
		t.Fatalf("update.sh hätte den Rückschritt ablehnen sollen (err=%v):\n%s", lauf.err, lauf.ausgabe)
	}
	if lauf.kopf != lauf.spitze || strings.Contains(lauf.docker, "pg_dump") {
		t.Errorf("vor dem Abbruch lief schon etwas (Server %s, docker: %s)", lauf.kopf, lauf.docker)
	}
}

// Die Sicherung vor dem Update nimmt Benutzer und Datenbank aus der .env wie docker-compose.yml
// und scripts/backup.sh; ohne Eintrag gelten deren Vorgaben. Mit festen Werten scheiterte
// pg_dump an einer Anlage mit anderen Namen, und das Update brach ab.
func TestUpdate_SichertMitBenutzerUndDatenbankAusDerEnv(t *testing.T) {
	for _, fall := range []struct{ name, env, soll string }{
		{"aus der .env", "POSTGRES_USER=gateuser\nPOSTGRES_DB=\"gatedb\"", "pg_dump -U gateuser -d gatedb"},
		{"Vorgaben", "", "pg_dump -U postgres -d bibliothek"},
	} {
		t.Run(fall.name, func(t *testing.T) {
			lauf := fahreUpdate(t, fall.env, true, false)
			if lauf.err != nil {
				t.Fatalf("update.sh: %v\n%s", lauf.err, lauf.ausgabe)
			}
			if !strings.Contains(lauf.docker, fall.soll) {
				t.Errorf("Sicherung ohne %q:\n%s", fall.soll, lauf.docker)
			}
		})
	}
}

// Läuft die Datenbank nicht, gibt es keine Sicherung, und zurück geht es nur über sie. Das Update
// bricht ab, bevor es etwas tut, und nennt den Befehl zum Starten.
func TestUpdate_OhneSicherungKeinUpdate(t *testing.T) {
	for _, fall := range []struct{ name, umgebung, meldung string }{
		{"Daten da", "VOLUMES=fremd_postgres_data server_postgres_data", "docker compose up -d --wait postgres-db"},
		{"Compose-Datei nicht lesbar", "CONFIG_SCHEITERT=1", "ließ sich nicht feststellen"},
		{"Volumes nicht lesbar", "VOLUMES_SCHEITERN=1", "ließ sich nicht feststellen"},
	} {
		t.Run(fall.name, func(t *testing.T) {
			lauf := fahreUpdate(t, "", true, false, func(string) []string {
				return []string{"DATENBANK_STEHT=1", fall.umgebung}
			})
			if lauf.err == nil || !strings.Contains(lauf.ausgabe, fall.meldung) {
				t.Fatalf("update.sh hätte ohne Sicherung abbrechen und %q nennen sollen (err=%v):\n%s", fall.meldung, lauf.err, lauf.ausgabe)
			}
			if lauf.kopf != lauf.alt || strings.Contains(lauf.docker, "build") || strings.Contains(lauf.docker, "up -d") {
				t.Errorf("vor dem Abbruch lief schon etwas (Server %s, docker: %s)", lauf.kopf, lauf.docker)
			}
		})
	}
}

// Beim Einrichten gibt es noch kein Volume der Datenbank und nichts zu sichern; das einer anderen
// Anlage auf demselben Host zählt nicht.
func TestUpdate_ErsteinrichtungLaeuftOhneSicherung(t *testing.T) {
	lauf := fahreUpdate(t, "", true, false, func(string) []string {
		return []string{"DATENBANK_STEHT=1", "VOLUMES=fremd_server_postgres_data server_bibliothek_backups"}
	})
	if lauf.err != nil {
		t.Fatalf("update.sh: %v\n%s", lauf.err, lauf.ausgabe)
	}
	if lauf.kopf != lauf.spitze || strings.Contains(lauf.docker, "pg_dump") {
		t.Errorf("Server steht auf %s, erwartet %s ohne Sicherung; docker:\n%s", lauf.kopf, lauf.spitze, lauf.docker)
	}
	pruefeFrischeImages(t, lauf)
}
