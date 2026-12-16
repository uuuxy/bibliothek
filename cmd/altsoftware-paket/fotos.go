package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync"

	"bibliothek/internal/pkg/closeutil"
	"bibliothek/internal/pkg/imageutil"
)

// fotoHoechstens begrenzt eine Bilddatei des Archivs, weit über der Größe eines Passbilds.
const fotoHoechstens = 10 << 20

// fotobilanz zählt, was das Archiv hergab.
type fotobilanz struct {
	Fotos     map[string][]byte // Leser.Buchungsnummer → WebP
	OhneDatei int               // Leser, deren Foto im Archiv fehlt
	OhneLeser int               // Dateien, die zu keinem Leser gehören
	Unlesbar  int               // Dateien, die kein Bild sind
}

// fotoauftrag ist ein Foto, das zu wandeln ist.
type fotoauftrag struct {
	nummer string // Buchungsnummer des Lesers
	datei  *zip.File
}

// leseFotos liest die Fotos aus dem gepackten Ordner von der bisherigen Bibliothekssoftware und wandelt sie in die Form des
// Programms. Leser.Fotodateiname nennt je Leser die Datei.
func leseFotos(archiv *zip.Reader, leser lesertabelle) fotobilanz {
	b := fotobilanz{Fotos: map[string][]byte{}}
	auftraege := b.ordneDateienZu(archiv, leser)

	var warten sync.WaitGroup
	var sperre sync.Mutex
	schlange := make(chan fotoauftrag)
	for range runtime.NumCPU() {
		warten.Go(func() {
			for a := range schlange {
				webp, err := wandleFoto(a.datei)
				sperre.Lock()
				b.nimmAuf(a.nummer, webp, err)
				sperre.Unlock()
			}
		})
	}
	for _, a := range auftraege {
		schlange <- a
	}
	close(schlange)
	warten.Wait()
	return b
}

// ordneDateienZu sucht zu jedem Leser seine Datei im Archiv.
func (b *fotobilanz) ordneDateienZu(archiv *zip.Reader, leser lesertabelle) []fotoauftrag {
	dateien := map[string]*zip.File{}
	for _, d := range archiv.File {
		if !d.FileInfo().IsDir() {
			dateien[dateiname(d.Name)] = d
		}
	}
	var auftraege []fotoauftrag
	benutzt := map[string]bool{}
	for zeile := range leser.Zeilen() {
		name := dateiname(leser.Text(zeile, "Fotodateiname"))
		if name == "" {
			continue
		}
		datei, ok := dateien[name]
		if !ok {
			b.OhneDatei++
			continue
		}
		benutzt[name] = true
		auftraege = append(auftraege, fotoauftrag{leser.Text(zeile, "Buchungsnummer"), datei})
	}
	b.OhneLeser = len(dateien) - len(benutzt)
	return auftraege
}

func (b *fotobilanz) nimmAuf(nummer string, webp []byte, err error) {
	if err != nil {
		b.Unlesbar++
		return
	}
	b.Fotos[nummer] = webp
}

func wandleFoto(datei *zip.File) ([]byte, error) {
	if datei.UncompressedSize64 > fotoHoechstens {
		return nil, errors.New("die datei ist zu groß")
	}
	r, err := datei.Open()
	if err != nil {
		return nil, fmt.Errorf("foto öffnen: %w", err)
	}
	defer closeutil.Schliesse(r, "foto aus der bisherigen Bibliothekssoftware")
	bild, err := io.ReadAll(io.LimitReader(r, fotoHoechstens))
	if err != nil {
		return nil, fmt.Errorf("foto lesen: %w", err)
	}
	return imageutil.AlsWebP(bild, imageutil.FotoQualitaet)
}

// dateiname ist der letzte Teil eines Pfads, klein geschrieben: die bisherige Bibliothekssoftware nennt die Datei mit oder
// ohne Ordner, und Windows unterscheidet Groß und Klein nicht.
func dateiname(pfad string) string {
	pfad = strings.ReplaceAll(strings.TrimSpace(pfad), `\`, "/")
	return strings.ToLower(pfad[strings.LastIndex(pfad, "/")+1:])
}
