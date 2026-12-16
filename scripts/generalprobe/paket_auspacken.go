//go:build ignore

// paket_auspacken legt die Tabellen eines Pakets aus altsoftware-paket als CSV ab, dazu seine Angaben
// (paket.json). Die Generalprobe liest beides unabhängig vom Code der Übernahme und hält das Ergebnis
// dagegen. Gebaut und gestartet
// von scripts/generalprobe/generalprobe.sh:
//
//	go build -o paket-auspacken scripts/generalprobe/paket_auspacken.go
//	ALTSOFTWARE_PASSWORT=… ./paket-auspacken Uebernahme.altsoftware ZIEL
package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"

	"bibliothek/internal/backupkrypto"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Aufruf: paket-auspacken PAKET ZIEL")
		os.Exit(1)
	}
	if err := packeAus(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "FEHLER:", err)
		os.Exit(1)
	}
}

func packeAus(paket, ziel string) error {
	geheim, err := os.ReadFile(paket)
	if err != nil {
		return err
	}
	klar, err := backupkrypto.Entschluessele(os.Getenv("ALTSOFTWARE_PASSWORT"), geheim)
	if err != nil {
		return err
	}
	archiv, err := zip.NewReader(bytes.NewReader(klar), int64(len(klar)))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(ziel, 0o700); err != nil {
		return err
	}
	n := 0
	for _, f := range archiv.File {
		// Nur die Tabellen und die Angaben, unter ihrem bloßen Namen: Ein Pfad im Archiv führt nicht
		// aus dem Ziel.
		tabelle := path.Dir(f.Name) == "tabellen"
		if !tabelle && f.Name != "paket.json" {
			continue
		}
		if err := legeAb(f, ziel); err != nil {
			return err
		}
		if tabelle {
			n++
		}
	}
	fmt.Printf("%d Tabellen\n", n)
	return nil
}

func legeAb(f *zip.File, ziel string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	inhalt, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(ziel, path.Base(f.Name)), inhalt, 0o600)
}
