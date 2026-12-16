package altsoftware

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"bibliothek/internal/crypto"
	"bibliothek/internal/repository"
	"bibliothek/internal/uebernahme"

	"github.com/jackc/pgx/v5"
)

// fotoEndung steht an jedem Foto des Pakets: „<Leser.Buchungsnummer>.webp“. Das Paket trägt sie
// schon in der Form, in der das Programm Fotos führt (imageutil.AlsWebP); der Server
// verschlüsselt sie nur und braucht dafür keine Bildbibliothek.
const fotoEndung = ".webp"

// fotoHoechstens ist weit mehr, als ein Passbild wiegt.
const fotoHoechstens = 1 << 20

// FotoBericht ist die Bilanz der Fotos.
type FotoBericht struct {
	Quell         int // Fotos im Paket
	Geschrieben   int
	Vorhanden     int // am Konto stand schon eins; es bleibt
	OhneLeser     int // der Leser kam nicht an
	Unlesbar      int // kein Bild im Format des Programms
	Uebersprungen int // an einem Schreibfehler gescheitert

	IstFotos   int
	AbgleichOK bool
}

// ZaehleFotos zählt die Fotos des Pakets, für den Trockenlauf.
func ZaehleFotos(ab *Altbestand) int {
	if ab.Fotos == nil {
		return 0
	}
	dateien, err := fs.ReadDir(ab.Fotos, ".")
	if err != nil {
		return 0
	}
	return len(dateien)
}

// schreibeFotos überträgt die Fotos der übernommenen Leser, verschlüsselt mit dem Schlüssel des
// Programms, über die Tür der Akte (repository.SchreibeFoto). Ein Foto, das sich nicht schreiben
// lässt, steht als Warnung im Protokoll: Die Person ist da, nur ihr Bild fehlt.
func (s *schreiber) schreibeFotos(ctx context.Context, ab *Altbestand, personen PersonenBericht) (FotoBericht, error) {
	var bericht FotoBericht
	// Ohne Schlüssel scheiterte jedes Foto einzeln, und der Bericht nennte tausende Warnungen.
	schluessel, err := crypto.SchluesselAusUmgebung()
	if err != nil {
		return bericht, err
	}
	dateien, err := fs.ReadDir(ab.Fotos, ".")
	if err != nil {
		return bericht, fmt.Errorf("fotos des pakets lesen: %w", err)
	}
	lauf := &fotolauf{s: s, ab: ab, bericht: &bericht, zielleser: personen.Zielleser, schluessel: schluessel}
	if err := lauf.belegeVor(ctx); err != nil {
		return bericht, err
	}
	for i := 0; i < len(dateien); i += s.opt.BatchGroesse {
		if err := lauf.verarbeiteBatch(ctx, dateien[i:min(i+s.opt.BatchGroesse, len(dateien))]); err != nil {
			return bericht, err
		}
	}
	nachher, err := s.zaehle(ctx, `SELECT count(*) FROM schueler_fotos`)
	if err != nil {
		return bericht, fmt.Errorf("der Abgleich nach der Übernahme schlug fehl: %w", err)
	}
	bericht.IstFotos = nachher - len(lauf.vorhanden)
	bericht.AbgleichOK = bericht.IstFotos == bericht.Geschrieben
	return bericht, nil
}

type fotolauf struct {
	s          *schreiber
	ab         *Altbestand
	bericht    *FotoBericht
	zielleser  map[string]Zielleser
	schluessel []byte
	// vorhanden sind die Leserzeilen, an denen schon vor dem Lauf ein Foto stand.
	vorhanden map[string]bool
}

// belegeVor liest die Fotos ein, die schon dastehen. Nur ein Konto kann eins haben, und jemand hat es in
// diesem Programm hochgeladen: Es ist jünger als das aus der bisherigen Bibliothekssoftware.
func (f *fotolauf) belegeVor(ctx context.Context) error {
	rows, err := f.s.db.Query(ctx, `SELECT schueler_id::text FROM schueler_fotos`)
	if err != nil {
		return fmt.Errorf("konnte die vorhandenen Fotos nicht lesen: %w", err)
	}
	leser, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("konnte die vorhandenen Fotos nicht lesen: %w", err)
	}
	f.vorhanden = make(map[string]bool, len(leser))
	for _, id := range leser {
		f.vorhanden[id] = true
	}
	return nil
}

func (f *fotolauf) verarbeiteBatch(ctx context.Context, dateien []fs.DirEntry) error {
	tx, err := f.s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("konnte die Transaktion nicht öffnen: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() //nolint:errcheck

	for _, d := range dateien {
		if err := f.verarbeiteFoto(ctx, tx, d.Name()); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("der COMMIT schlug fehl – kein Foto dieses Batches wurde geschrieben: %w", err)
	}
	return nil
}

func (f *fotolauf) verarbeiteFoto(ctx context.Context, tx pgx.Tx, name string) error {
	f.bericht.Quell++
	altsoftwareID := strings.TrimSuffix(name, fotoEndung)
	ziel, ok := f.zielleser[altsoftwareID]
	if !ok {
		f.bericht.OhneLeser++
		f.s.prot.Warnung(altsoftwareID, "", "Foto nicht übernommen: Der Leser kam nicht an")
		return nil
	}
	if f.vorhanden[ziel.LeserID] {
		f.bericht.Vorhanden++
		f.s.prot.Warnung(altsoftwareID, "", "Foto nicht übernommen: Am Konto steht schon ein Foto, es bleibt")
		return nil
	}
	verschluesselt, err := f.leseUndVerschluessele(name)
	if err != nil {
		f.bericht.Unlesbar++
		f.s.prot.Warnung(altsoftwareID, "", "Foto nicht übernommen: "+err.Error())
		return nil
	}
	erg, err := uebernahme.ImSavepoint(ctx, tx, "foto altsoftware_id="+altsoftwareID, func(sp pgx.Tx) error {
		return repository.SchreibeFoto(ctx, sp, ziel.LeserID, verschluesselt)
	})
	if err != nil {
		return err
	}
	if !erg.Uebernommen {
		f.bericht.Uebersprungen++
		f.s.prot.Warnung(altsoftwareID, "", "Foto nicht übernommen: "+uebernahme.BeschreibeFehler(erg.Zurueckgerollt))
		return nil
	}
	f.bericht.Geschrieben++
	return nil
}

// leseUndVerschluessele liest ein Foto des Pakets. Was kein WebP ist, käme als Bild an, das kein
// Browser zeigt.
func (f *fotolauf) leseUndVerschluessele(name string) ([]byte, error) {
	bild, err := fs.ReadFile(f.ab.Fotos, name)
	if err != nil {
		return nil, fmt.Errorf("foto lesen: %w", err)
	}
	if len(bild) > fotoHoechstens {
		return nil, fmt.Errorf("foto mit %d Byte ist zu groß", len(bild))
	}
	if !istWebP(bild) {
		return nil, errors.New("foto ist kein WebP")
	}
	return crypto.VerschluesseleMit(f.schluessel, bild)
}

// istWebP prüft den Kopf der Datei: „RIFF“, vier Byte Länge, „WEBP“.
func istWebP(bild []byte) bool {
	return len(bild) > 12 && bytes.Equal(bild[:4], []byte("RIFF")) && bytes.Equal(bild[8:12], []byte("WEBP"))
}
