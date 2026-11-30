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

// Ein Konto, das schon ein Foto trägt, behält es. Der Lauf gilt trotzdem als vollständig, und das Protokoll
// nennt die Person.
func TestVorhandenesFotoBleibt(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	t.Setenv(crypto.SchluesselVariable, "12345678901234567890123456789012")
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle) VALUES
		('VorL1', 'NachL1', 'l1@schule.example', 'admin'), ('VorL2', 'NachL2', 'l2@schule.example', 'kollegium')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO schueler_fotos (schueler_id, foto_encrypted)
		SELECT leser_id, 'vorher' FROM benutzer WHERE email = 'l1@schule.example'`); err != nil {
		t.Fatal(err)
	}
	s, protokoll := testSchreiber(t, pool, nil)
	ab := &Altbestand{
		Leser: []Leser{leser("L1", "201", "", ArtLehrkraft), leser("L2", "202", "", ArtLehrkraft), leser("S1", "203", "07H1", ArtSchueler)},
		Fotos: fstest.MapFS{"L1.webp": probeFoto("eins"), "L2.webp": probeFoto("zwei"), "S1.webp": probeFoto("drei")},
	}
	personen, err := s.schreibePersonen(ctx, ab)
	if err != nil || personen.Vorhanden != 2 {
		t.Fatalf("schreibePersonen: %v, vorhandene Konten %d, erwartet 2", err, personen.Vorhanden)
	}
	bericht, err := s.schreibeFotos(ctx, ab, personen)
	if err != nil {
		t.Fatalf("schreibeFotos: %v", err)
	}
	if bericht != (FotoBericht{Quell: 3, Vorhanden: 1, Geschrieben: 2, IstFotos: 2, AbgleichOK: true}) {
		t.Errorf("Bericht = %+v, erwartet 3 im Paket, 1 schon da, 2 geschrieben, Abgleich stimmt", bericht)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schueler_fotos f JOIN leser l ON l.id = f.schueler_id
		WHERE l.barcode_id = '201' AND f.foto_encrypted = 'vorher'`); n != 1 {
		t.Error("das Foto, das am Konto stand, ist ersetzt")
	}
	if text := protokoll(); !bytes.Contains([]byte(text), []byte("Am Konto steht schon ein Foto")) {
		t.Errorf("das Protokoll nennt das vorhandene Foto nicht:\n%s", text)
	}
}
