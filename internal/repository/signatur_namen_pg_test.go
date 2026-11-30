package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Eine Signatur ohne Buch lässt sich anlegen, benennen und löschen; eine, die an Büchern steht, nur
// benennen. Die Liste nennt beide, jede einmal.
func TestSignaturNamen_AnlegenBenennenLoeschen(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE signatur_namen`); err != nil {
		t.Fatal(err)
	}
	legeSignaturMitExemplarenAn(t, pool, "Eng / Abc", 2)
	legeSignaturMitExemplarenAn(t, pool, "Eng 3 / Def", 1)

	for _, f := range []struct {
		name string
		tu   func() error
		will error
	}{
		{"anlegen", func() error { return LegeSignaturAn(ctx, pool, "Klima", "Klima und Umwelt") }, nil},
		{"noch einmal anlegen", func() error { return LegeSignaturAn(ctx, pool, "Klima", "Anders") }, ErrSignaturVorhanden},
		{"anlegen, nur klein geschrieben", func() error { return LegeSignaturAn(ctx, pool, "klima", "Anders") }, ErrSignaturVorhanden},
		{"anlegen, was an Büchern steht", func() error { return LegeSignaturAn(ctx, pool, "Eng", "Englisch") }, ErrSignaturVorhanden},
		{"anlegen, was an Büchern anders geschrieben steht", func() error { return LegeSignaturAn(ctx, pool, "ENG", "Englisch") }, ErrSignaturVorhanden},
		{"benennen, was an Büchern steht", func() error { return BenenneSignatur(ctx, pool, "Eng", "Englisch") }, nil},
		{"umbenennen", func() error { return BenenneSignatur(ctx, pool, "Eng", "Englisch für alle") }, nil},
		{"benennen, was es nicht gibt", func() error { return BenenneSignatur(ctx, pool, "Xyz", "Nichts") }, ErrSignaturNichtGefunden},
		{"löschen, was an Büchern steht", func() error { return LoescheSignatur(ctx, pool, "Eng") }, ErrSignaturAnTiteln},
		{"löschen, was es nicht gibt", func() error { return LoescheSignatur(ctx, pool, "Xyz") }, ErrSignaturNichtGefunden},
	} {
		if err := f.tu(); !errors.Is(err, f.will) {
			t.Errorf("%s: %v, erwartet %v", f.name, err, f.will)
		}
	}

	gruppen, err := LadeSignaturGruppen(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	soll := []SignaturGruppe{
		{Signatur: "Eng", Name: "Englisch für alle", Titel: 2, Exemplare: 2},
		{Signatur: "Eng 3", Titel: 1, Exemplare: 1},
		{Signatur: "Klima", Name: "Klima und Umwelt"},
	}
	if diff := cmp.Diff(soll, gruppen); diff != "" {
		t.Errorf("Liste (-erwartet +ist):\n%s", diff)
	}

	if err := LoescheSignatur(ctx, pool, "Klima"); err != nil {
		t.Errorf("eine Signatur ohne Buch löschen: %v", err)
	}
}
