package theke

import (
	"context"
	"net/http"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"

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
		if wantFremd := name == "Fremdrückgabe"; r.Fremdrueckgabe != wantFremd {
			t.Errorf("%s: Fremdrückgabe %v, erwartet %v", name, r.Fremdrueckgabe, wantFremd)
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
	ctx := context.Background()
	if _, err := w.pool.Exec(ctx, `UPDATE buecher_exemplare SET hinweis = '1 CD hinten im Buch' WHERE id = $1`, w.exemplarID); err != nil {
		t.Fatalf("Hinweis setzen: %v", err)
	}
	if _, err := repository.NewKatalogAbfragen(w.pool).SondereExemplarAus(ctx, w.exemplarID, "VERLUST", w.bearbeiter); err != nil {
		t.Fatalf("Exemplar abschreiben: %v", err)
	}
	code, r, rumpf := w.scanne(t, w.code, uuid.NewString(), "")
	if code != http.StatusOK || r.Exemplar == nil {
		t.Fatalf("Rückkehr: %d %s", code, rumpf)
	}
	if r.Exemplar.Hinweis != "1 CD hinten im Buch" {
		t.Errorf("Hinweis nach der Rückkehr %q, erwartet „1 CD hinten im Buch“", r.Exemplar.Hinweis)
	}
	if n := pgtest.ZaehleZeilen(t, w.pool, `SELECT count(*) FROM buecher_exemplare
		WHERE NOT ist_ausgesondert AND hinweis = '1 CD hinten im Buch'`); n != 1 {
		t.Errorf("%d zurückgekehrte Exemplare tragen den Hinweis, erwartet 1", n)
	}
}
