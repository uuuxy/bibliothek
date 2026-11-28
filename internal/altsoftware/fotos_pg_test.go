package altsoftware

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"testing/fstest"

	"bibliothek/internal/crypto"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// probeFoto ist ein Bild mit dem Kopf eines WebP; mehr prüft die Übernahme nicht.
func probeFoto(inhalt string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte("RIFF\x10\x00\x00\x00WEBP" + inhalt)}
}

// Ein Foto des Pakets kommt an der Tür an, die es der Theke zeigt, verschlüsselt und unverändert.
// Was nicht ankommt, kostet keine Person und steht im Protokoll: ein Foto ohne Leser und eine
// Datei, die kein Bild ist.
func TestFotosKommenAnIhrenLesern(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	t.Setenv(crypto.SchluesselVariable, "12345678901234567890123456789012")
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := &Altbestand{
		Leser: []Leser{leser("S1", "201", "07H1", ArtSchueler), leser("L1", "202", "", ArtLehrkraft),
			leser("S2", "203", "07H1", ArtSchueler)},
		Fotos: fstest.MapFS{
			"S1.webp": probeFoto("schüler"), "L1.webp": probeFoto("lehrkraft"),
			"S2.webp":  &fstest.MapFile{Data: []byte("das ist kein bild, auch wenn es so heißt")},
			"999.webp": probeFoto("niemand"),
		},
	}
	personen, err := s.schreibePersonen(ctx, ab)
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	bericht, err := s.schreibeFotos(ctx, ab, personen)
	if err != nil {
		t.Fatalf("schreibeFotos: %v", err)
	}
	if bericht != (FotoBericht{Quell: 4, Geschrieben: 2, OhneLeser: 1, Unlesbar: 1, IstFotos: 2, AbgleichOK: true}) {
		t.Errorf("Bericht = %+v, erwartet 4 im Paket, 2 geschrieben, 1 ohne Leser, 1 unlesbar", bericht)
	}

	for nummer, erwartet := range map[string]string{"201": "schüler", "202": "lehrkraft"} {
		geheim, err := repository.LadeFotoZurAusweisnummer(ctx, pool, nummer)
		if err != nil {
			t.Fatalf("Foto zur Ausweisnummer %s: %v", nummer, err)
		}
		if bytes.Contains(geheim, []byte(erwartet)) {
			t.Errorf("das Foto zu %s steht unverschlüsselt in der Datenbank", nummer)
		}
		bild, err := crypto.Entschluessele(geheim)
		if err != nil {
			t.Fatalf("Foto zu %s entschlüsseln: %v", nummer, err)
		}
		if !bytes.Equal(bild, probeFoto(erwartet).Data) {
			t.Errorf("das Foto zu %s ist ein anderes als im Paket", nummer)
		}
	}
	if _, err := repository.LadeFotoZurAusweisnummer(ctx, pool, "203"); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("Foto zu 203 = %v, erwartet keins", err)
	}
	for _, erwartet := range []string{"altsoftware_id=999", "Der Leser kam nicht an", "altsoftware_id=S2", "kein WebP"} {
		if !bytes.Contains([]byte(protokoll()), []byte(erwartet)) {
			t.Errorf("das Protokoll nennt %q nicht:\n%s", erwartet, protokoll())
		}
	}
}

// Ohne Schlüssel hält der Lauf an, statt jedes Foto einzeln als Warnung zu melden.
func TestFotosOhneSchluesselHaltenAn(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	t.Setenv(crypto.SchluesselVariable, "")
	s, _ := testSchreiber(t, pool, nil)
	ab := &Altbestand{Fotos: fstest.MapFS{"S1.webp": probeFoto("x")}}
	if _, err := s.schreibeFotos(context.Background(), ab, PersonenBericht{}); err == nil {
		t.Error("schreibeFotos ohne Schlüssel = nil, erwartet einen Fehler")
	}
}
