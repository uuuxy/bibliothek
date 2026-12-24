package docs_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Ein Tag auf einem Commit, der schon hochgeladen ist, bringt keinen neuen Stand hinaus: Der
// pre-push-Hook prüft dann nur Namen und Nachricht. Sobald ein Commit mitgeht, fährt er die ganze
// Prüfung. git ruft hier den echten Hook in einem Wegwerf-Repo; go ist ein Stellvertreter, der
// jeden Testlauf mitschreibt und scheitern lässt. Ein Push, der durchkommt, hat also nichts getestet.
//
// Nicht gesehen: ob die Prüfläufe des Commits auf GitHub grün sind. Das verlangt scripts/tag-gate.sh.
func TestPrePush_NurTagsOhneNeuenCommitSparenDieTests(t *testing.T) {
	wurzel := t.TempDir()
	arbeit := filepath.Join(wurzel, "arbeit")
	protokoll := filepath.Join(wurzel, "go.log")
	bin := filepath.Join(wurzel, "bin")
	hooks := filepath.Join(arbeit, "scripts", "git-hooks")
	git := func(argumente ...string) {
		t.Helper()
		fuehreGitAus(t, arbeit, argumente...)
	}
	schreibe := func(pfad, inhalt string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(pfad), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pfad, []byte(inhalt), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	quelle := filepath.Join(wurzel, "quelle.git")
	fuehreGitAus(t, wurzel, "init", "-q", "--bare", "-b", "main", quelle)
	fuehreGitAus(t, wurzel, "clone", "-q", quelle, arbeit)
	for _, datei := range []string{"pre-push", "keine-daten.sh", "nie-oeffentlich.pl"} {
		schreibe(filepath.Join(hooks, datei), lies(t, "../scripts/git-hooks/"+datei))
	}
	schreibe(filepath.Join(bin, "go"), "#!/bin/sh\n[ \"$1\" = env ] && exit 0\necho \"$*\" >> '"+protokoll+"'\nexit 1\n")
	git("add", ".")
	git("commit", "-qm", "geprüft und hochgeladen")
	git("push", "-q", "origin", "HEAD:main")
	git("config", "core.hooksPath", "scripts/git-hooks")
	schreibe(filepath.Join(arbeit, ".git", "info", "nie-oeffentlich"), "Geheimwort\n")

	git("tag", "-a", "v1.0.0", "-m", "v1.0.0 — Probe")
	git("tag", "-a", "v1.0.1", "-m", "v1.0.1 — Geheimwort")
	git("commit", "-q", "--allow-empty", "-m", "noch nicht hochgeladen")
	git("tag", "-a", "v1.1.0", "-m", "v1.1.0 — Probe")
	git("tag", "-a", "v1.0.2", "-m", "v1.0.2 — Probe", "HEAD~1")

	for _, fall := range []struct {
		name           string
		ziele          []string
		geht, getestet bool
	}{
		{"Tag auf dem hochgeladenen Commit", []string{"v1.0.0"}, true, false},
		{"seine Nachricht trägt ein gesperrtes Wort", []string{"v1.0.1"}, false, false},
		{"Tag auf einem neuen Commit", []string{"v1.1.0"}, false, true},
		{"neuer Commit", []string{"HEAD:main"}, false, true},
		{"neuer Commit und ein Tag auf dem alten", []string{"HEAD:main", "v1.0.2"}, false, true},
		{"neuer Zweig ohne neuen Commit", []string{"HEAD~1:refs/heads/seite"}, false, true},
	} {
		t.Run(fall.name, func(t *testing.T) {
			schreibe(protokoll, "")
			befehl := exec.Command("git", append([]string{"push", "origin"}, fall.ziele...)...)
			befehl.Dir = arbeit
			befehl.Env = append(gitUmgebung(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			ausgabe, err := befehl.CombinedOutput()
			if geht := err == nil; geht != fall.geht {
				t.Errorf("Push durchgekommen: %v, erwartet %v\n%s", geht, fall.geht, ausgabe)
			}
			if getestet := strings.Contains(lies(t, protokoll), "test ./..."); getestet != fall.getestet {
				t.Errorf("Tests gelaufen: %v, erwartet %v\n%s", getestet, fall.getestet, ausgabe)
			}
		})
	}
}
