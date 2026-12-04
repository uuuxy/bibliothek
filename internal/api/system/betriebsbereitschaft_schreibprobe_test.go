package system

import (
	"os"
	"path/filepath"
	"testing"
)

// Die Probe nennt den Grund des Betriebssystems und lässt nichts im Ordner zurück.
func TestProbiereSchreiben(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root darf in jeden Ordner schreiben")
	}
	frei := t.TempDir()
	if p := probiereSchreiben(frei); p.Grund != "" || p.Ordner != frei {
		t.Errorf("beschreibbarer Ordner: %+v", p)
	}
	reste, err := os.ReadDir(frei)
	if err != nil {
		t.Fatal(err)
	}
	if len(reste) != 0 {
		t.Errorf("die Probe hat %d Datei(en) liegen lassen", len(reste))
	}

	gesperrt := filepath.Join(t.TempDir(), "uploads")
	if err := os.Mkdir(gesperrt, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(gesperrt, 0o700); err != nil {
			t.Error(err)
		}
	})
	if p := probiereSchreiben(gesperrt); p.Grund != "permission denied" {
		t.Errorf("gesperrter Ordner: Grund %q statt permission denied", p.Grund)
	}
}
