package theke

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// Trägt ein Exemplar einen Hinweis, nennt ihn die Antwort auf jeden Scan des Buchs: bei der Ausleihe, bei
// der Rückgabe und bei der Fremdrückgabe. Ohne Hinweis fehlt das Feld.
func TestHinweisAmExemplar_StehtInJederAntwort(t *testing.T) {
	w := baueNachbuchWelt(t)
	scanne := func(name, leser, wantArt, wantHinweis string) {
		t.Helper()
		code, r, rumpf := w.scanne(t, w.code, uuid.NewString(), leser)
		if code != http.StatusOK || r.Art != wantArt || r.Exemplar == nil {
			t.Fatalf("%s: %d %s, erwartet %s", name, code, rumpf, wantArt)
		}
		if r.Exemplar.Hinweis != wantHinweis {
			t.Errorf("%s: Hinweis %q, erwartet %q", name, r.Exemplar.Hinweis, wantHinweis)
		}
	}

	scanne("Ausleihe ohne Hinweis", w.anna, "ausleihe", "")
	if _, err := w.pool.Exec(context.Background(),
		`UPDATE buecher_exemplare SET hinweis = '1 CD hinten im Buch' WHERE id = $1`, w.exemplarID); err != nil {
		t.Fatalf("Hinweis setzen: %v", err)
	}
	scanne("Rückgabe", w.anna, "rueckgabe", "1 CD hinten im Buch")
	scanne("Ausleihe", w.anna, "ausleihe", "1 CD hinten im Buch")
	scanne("Fremdrückgabe", w.ben, "rueckgabe", "1 CD hinten im Buch")
	scanne("Ausleihe an Ben", w.ben, "ausleihe", "1 CD hinten im Buch")
	scanne("Schnellrückgabe ohne Leser", "", "rueckgabe", "1 CD hinten im Buch")
}

// Auch ein abgeschriebenes Buch, das beim Scan zurückkehrt, nennt seinen Hinweis: Das Abschreiben und
// die Rückkehr lassen ihn am Exemplar stehen.
func TestHinweisAmExemplar_UeberstehtDieAbschreibung(t *testing.T) {
	w := baueNachbuchWelt(t)
	if _, err := w.pool.Exec(context.Background(), `
		UPDATE buecher_exemplare SET hinweis = '1 CD hinten im Buch', zustand_notiz = 'verloren',
			ist_ausgesondert = true, aussonderung_grund = 'VERLUST', ist_ausleihbar = false WHERE id = $1`, w.exemplarID); err != nil {
		t.Fatalf("Exemplar abschreiben: %v", err)
	}
	code, r, rumpf := w.scanne(t, w.code, uuid.NewString(), "")
	if code != http.StatusOK || r.Exemplar == nil {
		t.Fatalf("Rückkehr: %d %s", code, rumpf)
	}
	if r.Exemplar.Hinweis != "1 CD hinten im Buch" {
		t.Errorf("Hinweis nach der Rückkehr %q, erwartet „1 CD hinten im Buch“", r.Exemplar.Hinweis)
	}
}
