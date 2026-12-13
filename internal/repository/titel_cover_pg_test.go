package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Das lokal gespeicherte Cover fällt mit seinem Titel, an beiden Lösch-Türen. Die Maske
// „Titel bearbeiten" (LoescheTitel) ließ die Datei liegen, nur die Massenaktion der
// Bestandstabelle nahm sie mit. Eine Datei, die ein weiterer Titel trägt, bleibt.
func TestLoescheTitel_NimmtDasLokaleCoverMit(t *testing.T) {
	pool := pgTestPool(t)
	resetAuflagen(t, pool)
	ctx := context.Background()
	t.Chdir(t.TempDir())
	if err := os.Mkdir("uploads", 0o750); err != nil {
		t.Fatal(err)
	}
	datei := func(name string) string {
		t.Helper()
		if err := os.WriteFile(filepath.Join("uploads", name), []byte("bild"), 0o600); err != nil {
			t.Fatal(err)
		}
		return "/uploads/" + name
	}
	vorhanden := func(coverURL string) bool {
		_, err := os.Stat(filepath.Join(".", coverURL))
		return err == nil
	}
	titelMit := func(name, coverURL string) (id string) {
		t.Helper()
		if err := pool.QueryRow(ctx,
			`INSERT INTO buecher_titel (titel, cover_url) VALUES ($1, $2) RETURNING id::text`,
			name, coverURL).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}

	eigen, geteilt := datei("cover_auto_eigen.webp"), datei("cover_auto_geteilt.webp")
	allein := titelMit("Cover allein", eigen)
	erster := titelMit("Cover geteilt 1", geteilt)
	zweiter := titelMit("Cover geteilt 2", geteilt)
	fremd := titelMit("Cover im Netz", "https://portal.dnb.de/opac/mvb/cover?isbn=9783551551672")

	nur, err := ladeLokaleCoverNurDieserTitel(ctx, pool, []string{allein, erster, fremd})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(nur, []string{eigen}) {
		t.Errorf("Cover nur dieser Titel: %v, erwartet nur %s — das geteilte trägt ein weiterer Titel", nur, eigen)
	}

	bearbeiter := legeBearbeiterAn(t, pool)
	for _, id := range []string{allein, erster} {
		if _, err := NewTitelAbfragen(pool).LoescheTitel(ctx, TitelLoeschauftrag{TitelIDs: []string{id}, Grund: "AUSSORTIERT", BearbeiterID: bearbeiter}); err != nil {
			t.Fatalf("LoescheTitel: %v", err)
		}
	}
	if vorhanden(eigen) {
		t.Errorf("%s liegt noch da, sein Titel ist gelöscht", eigen)
	}
	if !vorhanden(geteilt) {
		t.Fatalf("%s ist entfernt, ein zweiter Titel trägt es noch", geteilt)
	}

	if _, err := NewTitelAbfragen(pool).LoescheTitel(ctx, TitelLoeschauftrag{TitelIDs: []string{zweiter}, Grund: "AUSSORTIERT", BearbeiterID: bearbeiter}); err != nil {
		t.Fatalf("LoescheTitel: %v", err)
	}
	if vorhanden(geteilt) {
		t.Errorf("%s liegt noch da, beide Titel sind gelöscht", geteilt)
	}
}

// Ein neues Cover nimmt die Datei eines hochgeladenen alten mit, wenn kein weiterer Titel sie zeigt.
// Ein geholtes bleibt: Nach einer berichtigten ISBN trägt auch der neue Titel mit der alten ISBN
// dieselbe Datei und zeigte sonst auf nichts. Der Cover-Abgleich holt sie nicht nach, für ihn hat
// der Titel ein Cover. Das gilt auch, wenn gerade kein Titel es zeigt: Eine Suche, die in dem
// Augenblick läuft, findet die Datei vor und trägt sie wieder ein. Ein Upload bleibt auch, wenn das
// neue Cover denselben Namen trägt: Zwei Uploads im selben Augenblick bilden denselben.
func TestErsetzeCover_NimmtNurDasEigeneHochgeladeneMit(t *testing.T) {
	pool := pgTestPool(t)
	resetAuflagen(t, pool)
	ctx := context.Background()
	t.Chdir(t.TempDir())
	if err := os.Mkdir("uploads", 0o750); err != nil {
		t.Fatal(err)
	}
	const (
		geholt, geholtAllein = "cover_auto_9783551551672_0a1b.webp", "cover_auto_9783551551689_2c3d.webp"
		hand1, hand2         = "cover_hand_1.jpg", "cover_hand_2.jpg"
	)
	for _, name := range []string{geholt, geholtAllein, hand1, hand2} {
		if err := os.WriteFile(filepath.Join("uploads", name), []byte("bild"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	titelMit := func(name, cover string) (id string) {
		t.Helper()
		if err := pool.QueryRow(ctx,
			`INSERT INTO buecher_titel (titel, cover_url) VALUES ($1, $2) RETURNING id::text`,
			name, "/uploads/"+cover).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	berichtigt, einziger := titelMit("ISBN berichtigt", geholt), titelMit("Geholtes Cover allein", geholtAllein)
	titelMit("Trägt jetzt die alte ISBN", geholt)
	allein, zuZweit := titelMit("Eigener Upload", hand1), titelMit("Upload an zwei Titeln", hand2)
	titelMit("Upload an zwei Titeln, der andere", hand2)
	abfragen := NewTitelAbfragen(pool)

	schritte := []struct {
		was, id, neu string
		bleiben      []string
	}{
		{"geholtes, das ein zweiter Titel zeigt, ersetzt", berichtigt, "neu.jpg", []string{geholt, geholtAllein, hand1, hand2}},
		{"geholtes, das kein Titel mehr zeigt, ersetzt", einziger, "neu.jpg", []string{geholt, geholtAllein, hand1, hand2}},
		{"eigenen Upload mit demselben Namen eingetragen", allein, hand1, []string{geholt, geholtAllein, hand1, hand2}},
		{"eigenen Upload ersetzt", allein, "neu.jpg", []string{geholt, geholtAllein, hand2}},
		{"Upload, den ein zweiter Titel zeigt, ersetzt", zuZweit, "neu.jpg", []string{geholt, geholtAllein, hand2}},
	}
	for _, s := range schritte {
		if err := abfragen.ErsetzeCover(ctx, s.id, "/uploads/"+s.neu); err != nil {
			t.Fatalf("%s: ErsetzeCover: %v", s.was, err)
		}
		eintraege, err := os.ReadDir("uploads")
		if err != nil {
			t.Fatal(err)
		}
		var da []string
		for _, e := range eintraege {
			da = append(da, e.Name())
		}
		if !slices.Equal(da, s.bleiben) {
			t.Errorf("%s: in uploads/ liegen %v, erwartet %v", s.was, da, s.bleiben)
		}
	}

	err := abfragen.ErsetzeCover(ctx, "00000000-0000-4000-8000-000000000000", "/uploads/neu.jpg")
	if !errors.Is(err, ErrTitelNichtGefunden) {
		t.Errorf("ErsetzeCover an einem unbekannten Titel = %v, erwartet %v", err, ErrTitelNichtGefunden)
	}
}
