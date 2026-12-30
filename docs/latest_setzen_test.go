package docs_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Wer das fertige Paket ohne Nummer holt, bekommt `latest`. Der Name zeigt auf die höchste
// veröffentlichte Version und nie auf einen Zwischenstand, dessen Prüfungen noch laufen.
//
// Sieht nicht: ein `latest`, das jemand von Hand hochlädt, eine Schreibweise im Workflow außerhalb des
// Musters unten, und ob die echte Registry den Namen umhängt. Das zeigt erst der Tag-Lauf.

// TestLatestKommtErstNachDenPruefungen hält die Reihenfolge im Tag-Lauf fest: Prüfungen des Commits
// grün, Image hochgeladen, Image einmal gestartet, dann erst der Name. Kein Workflow setzt `latest`
// auf einem anderen Weg.
func TestLatestKommtErstNachDenPruefungen(t *testing.T) {
	workflows, err := filepath.Glob("../.github/workflows/*.yml")
	if err != nil || len(workflows) == 0 {
		t.Fatalf("keine Workflows gefunden: %v", err)
	}
	andererWeg := regexp.MustCompile(`value=latest|bibliothek:latest|latest=(true|auto)`)
	for _, workflow := range workflows {
		if fund := andererWeg.FindString(ohneShellKommentare(t, workflow)); fund != "" {
			t.Errorf("%s setzt latest mit %q am Tag-Gate vorbei. Der einzige Weg ist scripts/latest-setzen.sh.", workflow, fund)
		}
	}

	ablauf := ohneShellKommentare(t, "../.github/workflows/docker-publish.yml")
	if !regexp.MustCompile(`flavor: \|\n\s+latest=false\n`).MatchString(ablauf) {
		t.Error("docker-publish.yml braucht flavor latest=false: Sonst hängt metadata-action jeder Version latest an, " +
			"auch einer Korrektur auf altem Stand.")
	}
	bis := 0
	for _, schritt := range []string{
		"\n          ./scripts/tag-gate.sh\n",
		"uses: docker/build-push-action@",
		"up -d --no-build --wait",
		"run: ./scripts/latest-setzen.sh \"$TAG\"\n",
	} {
		stelle := strings.Index(ablauf[bis:], schritt)
		if stelle < 0 {
			t.Fatalf("docker-publish.yml: %q fehlt oder steht nicht mehr nach den Schritten davor (Tag-Gate, Bau, Start, latest).",
				strings.TrimSpace(schritt))
		}
		bis += stelle + len(schritt)
	}
}

// TestLatestGehtNurVorwaerts fährt das echte Skript an einem Repository mit Versionen. docker ist ein
// Stellvertreter im PATH, der seinen Aufruf mitschreibt.
func TestLatestGehtNurVorwaerts(t *testing.T) {
	skript, err := filepath.Abs("../scripts/latest-setzen.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, fall := range []struct {
		name, tag, versionen string
		will                 string // die Namen, die das Paket der Version bekommt
		bricht               bool
	}{
		{name: "höchste Version, zehn liegt über neun", tag: "v1.10.0", versionen: "v1.9.0 v1.10.0", will: "1.10 latest"},
		{name: "Korrektur einer alten Reihe", tag: "v1.9.1", versionen: "v1.9.0 v1.9.1 v1.10.0", will: "1.9"},
		{name: "wiederholter Lauf einer alten Version", tag: "v1.9.0", versionen: "v1.9.0 v1.9.1 v1.10.0"},
		{name: "andere Muster zählen nicht", tag: "v1.9.0", versionen: "v1.9.0 v2.0.0-rc1 v9 3.0.0", will: "1.9 latest"},
		{name: "main ist keine Version", tag: "main", versionen: "v1.9.0", bricht: true},
		{name: "Version ohne Tag im Repository", tag: "v1.9.2", versionen: "v1.9.0", bricht: true},
	} {
		t.Run(fall.name, func(t *testing.T) {
			ordner := t.TempDir()
			fuehreGitAus(t, ordner, "init", "-q", "-b", "main")
			fuehreGitAus(t, ordner, "commit", "-q", "--allow-empty", "-m", "Stand")
			fuehreGitAus(t, ordner, "remote", "add", "origin", ordner)
			for version := range strings.FieldsSeq(fall.versionen) {
				fuehreGitAus(t, ordner, "tag", version)
			}
			protokoll := filepath.Join(ordner, "docker.log")
			docker := "#!/bin/sh\necho \"$*\" >> \"" + protokoll + "\"\n"
			if err := os.WriteFile(filepath.Join(ordner, "docker"), []byte(docker), 0o700); err != nil {
				t.Fatal(err)
			}

			befehl := exec.Command("bash", skript, fall.tag)
			befehl.Dir = ordner
			befehl.Env = append(gitUmgebung(), "PAKET=probe", "PATH="+ordner+string(os.PathListSeparator)+os.Getenv("PATH"))
			ausgabe, err := befehl.CombinedOutput()
			if (err != nil) != fall.bricht {
				t.Fatalf("Ende %v, Abbruch erwartet: %v\n%s", err, fall.bricht, ausgabe)
			}

			will := ""
			if fall.will != "" {
				will = "buildx imagetools create"
				for name := range strings.FieldsSeq(fall.will) {
					will += " --tag probe:" + name
				}
				will += " probe:" + strings.TrimPrefix(fall.tag, "v") + "\n"
			}
			aufruf, err := os.ReadFile(protokoll)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if string(aufruf) != will {
				t.Errorf("docker bekam %q, erwartet %q\n%s", aufruf, will, ausgabe)
			}
		})
	}
}
