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
	if da, err := gibtEsSignatur(ctx, pool, "Klima"); err != nil || da {
		t.Errorf("nach dem Löschen gibt es sie noch: %v, %v", da, err)
	}
	for _, s := range []string{"Eng", "Eng 3", " Eng "} {
		if da, err := gibtEsSignatur(ctx, pool, s); err != nil || !da {
			t.Errorf("gibtEsSignatur(%q) = %v, %v", s, da, err)
		}
	}
	for _, s := range []string{"eng", "Eng / Abc", "En"} {
		if da, err := gibtEsSignatur(ctx, pool, s); err != nil || da {
			t.Errorf("gibtEsSignatur(%q) = %v, %v; erwartet nein", s, da, err)
		}
	}
}

// Eine Signatur, die es gibt, meint als Bereich einer Inventur nur sich: „Eng“ und „Eng 3“ sind zwei
// Gruppen, die nur gleich anfangen. Eine Eingabe, die es nicht gibt („LMF“), meint alle, die so
// beginnen. Beides entscheidet der Start, und der Abschluss bucht danach.
func TestInventurNachSignatur_VorhandeneMeintNurSich(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE signatur_namen`); err != nil {
		t.Fatal(err)
	}
	repo := NewInventurAbfragen(pool)
	bearbeiter := legeBearbeiterAn(t, pool)
	eng := legeSignaturMitExemplarenAn(t, pool, "Eng / Abc", 1)[0]
	engOhneKuerzel := legeSignaturMitExemplarenAn(t, pool, "Eng", 1)[0]
	eng3 := legeSignaturMitExemplarenAn(t, pool, "Eng 3 / Def", 1)[0]
	deu7 := legeSignaturMitExemplarenAn(t, pool, "LMF Deu 7 / Ghi", 1)[0]
	deu8 := legeSignaturMitExemplarenAn(t, pool, "LMF Deu 8 / Jkl", 1)[0]
	if err := LegeSignaturAn(ctx, pool, "Kli", "Klima"); err != nil {
		t.Fatal(err)
	}
	legeSignaturMitExemplarenAn(t, pool, "Kli 2 / Mno", 1)

	starte := func(signatur string, genau bool, erwartet int) *Inventurlauf {
		t.Helper()
		lauf, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &signatur}, signatur, "")
		if err != nil {
			t.Fatalf("Inventur %q: %v", signatur, err)
		}
		if lauf.Genau != genau {
			t.Errorf("Inventur %q: Genau = %v, erwartet %v", signatur, lauf.Genau, genau)
		}
		stand, err := repo.ZaehleStand(ctx, lauf.ID, lauf.Bereich())
		if err != nil || stand.Erwartet != erwartet {
			t.Errorf("Inventur %q erwartet %d Exemplare, %v; erwartet %d", signatur, stand.Erwartet, err, erwartet)
		}
		return lauf
	}
	// Vier Läufe nebeneinander: Keiner hat ein Buch mit einem anderen gemeinsam.
	laufEng := starte("Eng", true, 2)
	laufEng3 := starte("Eng 3", true, 1)
	laufLMF := starte("LMF", false, 2)
	starte("Kli", true, 0) // angelegt, noch ohne Buch: nicht die Bücher von „Kli 2“

	// Ein Titel, der während des Laufs „LMF“ bekommt, macht aus dem Bereich keine einzelne Signatur.
	legeSignaturMitExemplarenAn(t, pool, "LMF / Pqr", 1)

	offen, err := repo.LadeOffeneLaeufe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	genau := map[string]bool{}
	for _, l := range offen {
		genau[l.Bezeichnung] = l.Genau
	}
	if diff := cmp.Diff(map[string]bool{"Eng": true, "Eng 3": true, "LMF": false, "Kli": true}, genau); diff != "" {
		t.Errorf("offene Läufe (-erwartet +ist):\n%s", diff)
	}

	geladen, err := repo.LadeLauf(ctx, laufEng.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct {
		exemplar string
		bereich  InventurBereich
		drin     bool
	}{
		{eng, geladen.Bereich(), true}, {engOhneKuerzel, geladen.Bereich(), true}, {eng3, geladen.Bereich(), false},
		{eng3, laufEng3.Bereich(), true}, {eng, laufEng3.Bereich(), false},
		{deu7, laufLMF.Bereich(), true}, {deu8, laufLMF.Bereich(), true}, {eng, laufLMF.Bereich(), false},
	} {
		if drin, err := repo.IstExemplarImBereich(ctx, f.exemplar, f.bereich); err != nil || drin != f.drin {
			t.Errorf("%s in „%s“: %v, %v; erwartet %v", f.exemplar, *f.bereich.Signatur, drin, err, f.drin)
		}
	}

	// Niemand hat gescannt: Der Abschluss von „Eng“ bucht seine zwei, nicht auch „Eng 3“.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	gesperrt, err := NewInventurAbfragen(tx).SperreLaufFuerAbschluss(ctx, laufEng.ID)
	if err != nil {
		t.Fatal(err)
	}
	verloren, _, err := NewInventurAbfragen(tx).SchliesseLaufAb(ctx, laufEng.ID, gesperrt.Bereich(), bearbeiter)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if verloren != 2 || ausgesonderteZahl(t, pool, []string{eng3}) != 0 {
		t.Errorf("Abschluss von „Eng“ bucht %d Verluste, „Eng 3“ ausgesondert: %d; erwartet 2 und 0",
			verloren, ausgesonderteZahl(t, pool, []string{eng3}))
	}
	seite, err := repo.LadeAbgeschlosseneLaeufe(ctx, nil, 10)
	if err != nil || len(seite.Laeufe) != 1 || !seite.Laeufe[0].Genau {
		t.Errorf("abgeschlossene Läufe: %+v, %v; erwartet einen, genau", seite.Laeufe, err)
	}
}
