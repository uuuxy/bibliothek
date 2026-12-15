package katalog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
)

// systematikAnlegen ruft die Tür SachgruppeAnlegen und liefert den Recorder und die neue Kennung.
func systematikAnlegen(t *testing.T, srv *Tueren, bezeichnung string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	koerper, err := json.Marshal(map[string]string{"bezeichnung": bezeichnung})
	if err != nil {
		t.Fatalf("Anfrage kodieren: %v", err)
	}
	rec := httptest.NewRecorder()
	srv.SachgruppeAnlegen().ServeHTTP(rec,
		httptest.NewRequest(http.MethodPost, "/api/systematics", bytes.NewReader(koerper)))

	// Fehlerantworten tragen kein id-Feld; das ist erwartbar und kein Testfehler.
	var antwort map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		return rec, ""
	}
	return rec, antwort["id"]
}

// TestSachgruppeAnlegen: Ein Fach braucht nur seinen Namen. Das Kürzel, das die Spalte verlangt,
// bildet das Programm; zwei Fächer, deren Kürzel gleich wäre, gibt es nebeneinander.
func TestSachgruppeAnlegen(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	// Mit Anhang: Die Bezeichnung ist eindeutig, auch ohne Rücksicht auf Groß- und Kleinschreibung
	// (Migration 078), und andere Testpakete legen in derselben Datenbank schon „Deutsch" an.
	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%100000)
	bezeichnung := "Kochen im Garten " + suffix
	ohneLuecken := "KochenimGarten" + suffix
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM systematik_kategorien WHERE bezeichnung IN ($1, $2)`, bezeichnung, ohneLuecken)
	})

	rec, id := systematikAnlegen(t, srv, "  "+bezeichnung+"  ")
	if rec.Code != http.StatusCreated || id == "" {
		t.Fatalf("Anlegen: Status %d, Kennung %q, Körper %s", rec.Code, id, rec.Body.String())
	}
	var gespeichert, kuerzel string
	if err := pool.QueryRow(ctx,
		`SELECT bezeichnung, kuerzel FROM systematik_kategorien WHERE id = $1::uuid`, id).Scan(&gespeichert, &kuerzel); err != nil {
		t.Fatalf("Fach lesen: %v", err)
	}
	if gespeichert != bezeichnung || kuerzel != ohneLuecken {
		t.Errorf("gespeichert: %q mit Kürzel %q", gespeichert, kuerzel)
	}

	for name, f := range map[string]struct {
		bezeichnung string
		status      int
	}{
		"doppelt":                       {bezeichnung, http.StatusConflict},
		"doppelt, anders geschrieben":   {strings.ToUpper(bezeichnung), http.StatusConflict},
		"ohne Namen":                    {"   ", http.StatusBadRequest},
		"gleiches Kürzel, anderer Name": {ohneLuecken, http.StatusCreated},
	} {
		if rec, _ := systematikAnlegen(t, srv, f.bezeichnung); rec.Code != f.status {
			t.Errorf("%s: Status %d, erwartet %d: %s", name, rec.Code, f.status, rec.Body.String())
		}
	}
}

// TestSachgruppeLoeschenGeschuetzt sichert die Prüfung der Tür ab: 409 mit verständlicher
// Meldung, solange Titel auf dem Fach stehen. Die Datenbank hält zusätzlich dagegen
// (fk_titel_subject_systematik, ON DELETE RESTRICT, Migration 078); die Tür bleibt für die
// fachliche Meldung zuständig, der Fremdschlüssel ist die Rückfallebene für jeden Weg an der
// Tür vorbei.
func TestSachgruppeLoeschenGeschuetzt(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%100000)
	bezeichnung := "Erdkunde" + suffix
	_, id := systematikAnlegen(t, srv, bezeichnung)
	if id == "" {
		t.Fatal("Sachgruppe konnte nicht angelegt werden")
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM systematik_kategorien WHERE id = $1::uuid`, id)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM buecher_titel WHERE subject = $1`, bezeichnung)
	})

	loeschen := func() int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/api/systematics/"+id, nil)
		req.SetPathValue("id", id)
		srv.SachgruppeLoeschen().ServeHTTP(rec, req)
		return rec.Code
	}

	// Erst mit einem Buch belegen, dann den Schutz prüfen.
	if _, err := pool.Exec(ctx,
		`INSERT INTO buecher_titel (titel, subject) VALUES ($1, $2)`,
		"Erdkundebuch-"+suffix, bezeichnung); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}

	if code := loeschen(); code != http.StatusConflict {
		t.Errorf("Loeschen einer benutzten Sachgruppe = %d, erwartet 409", code)
	}

	var nochDa int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM systematik_kategorien WHERE id = $1::uuid`, id).Scan(&nochDa); err != nil {
		t.Fatalf("Bestand pruefen: %v", err)
	}
	if nochDa != 1 {
		t.Error("Sachgruppe wurde trotz 409 geloescht")
	}

	// Nach dem Entfernen des Buches ist sie frei.
	if _, err := pool.Exec(ctx, `DELETE FROM buecher_titel WHERE subject = $1`, bezeichnung); err != nil {
		t.Fatalf("Titel entfernen: %v", err)
	}
	if code := loeschen(); code != http.StatusNoContent {
		t.Errorf("Loeschen einer freien Sachgruppe = %d, erwartet 204", code)
	}
	// Sie ist jetzt fort: Ein zweites Löschen findet sie nicht, und das ist keine Störung.
	if code := loeschen(); code != http.StatusNotFound {
		t.Errorf("Loeschen einer unbekannten Sachgruppe = %d, erwartet 404", code)
	}
}

// TestSachgruppeAendern_ZiehtTitelMit: Wird eine Sachgruppe umbenannt, wandert die neue
// Bezeichnung auf die Titel (buecher_titel.subject); sonst blieben sie still auf dem alten
// Fachnamen und fielen aus der Auswahl der Fächer. Die Signatur am Buchrücken bleibt unberührt.
func TestSachgruppeAendern_ZiehtTitelMit(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%100000)
	alt := "Biologie" + suffix
	neu := "Naturwissenschaften" + suffix
	_, id := systematikAnlegen(t, srv, alt)
	if id == "" {
		t.Fatal("Sachgruppe konnte nicht angelegt werden")
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM systematik_kategorien WHERE id = $1::uuid`, id)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM buecher_titel WHERE subject IN ($1,$2)`, alt, neu)
	})

	// Zwei Titel auf dem alten Fach, einer auf einem Fremdfach (darf nicht mitgezogen
	// werden). Das Fremdfach muss angelegt sein, weil subject ein Fremdschlüssel ist
	// (Migration 078).
	fremd := "Fremdfach" + suffix
	if _, err := pool.Exec(ctx,
		`INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ($1, $2)`,
		"Frd"+suffix, fremd); err != nil {
		t.Fatalf("Fremdfach registrieren: %v", err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM systematik_kategorien WHERE bezeichnung = $1`, fremd)
	})
	if _, err := pool.Exec(ctx, `
		INSERT INTO buecher_titel (titel, subject, signatur) VALUES
		($1,$2,'BIB Bio 1'), ($3,$2,'BIB Bio 2'), ($4,$5,'BIB X')`,
		"Biobuch-A-"+suffix, alt, "Biobuch-B-"+suffix, "Fremd-"+suffix, fremd); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}

	// Umbenennen.
	koerper, err := json.Marshal(map[string]string{"bezeichnung": neu})
	if err != nil {
		t.Fatalf("Anfrage kodieren: %v", err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/systematics/"+id, bytes.NewReader(koerper))
	req.SetPathValue("id", id)
	srv.SachgruppeAendern().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Umbenennen = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	var antwort map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort unlesbar: %v", err)
	}
	mit, ok := antwort["titel_mitgezogen"].(float64)
	if !ok || mit != 2 {
		t.Errorf("titel_mitgezogen = %v, erwartet 2", antwort["titel_mitgezogen"])
	}

	// Die zwei Titel tragen jetzt das neue Fach, der Fremdtitel nicht.
	var aufNeu, aufAlt, fremdCount int
	if err := pool.QueryRow(ctx, `SELECT
		count(*) FILTER (WHERE subject=$1),
		count(*) FILTER (WHERE subject=$2),
		count(*) FILTER (WHERE subject=$3)
		FROM buecher_titel WHERE titel LIKE $4`,
		neu, alt, fremd, "%"+suffix).Scan(&aufNeu, &aufAlt, &fremdCount); err != nil {
		t.Fatalf("Bestand prüfen: %v", err)
	}
	if aufNeu != 2 {
		t.Errorf("aufNeu = %d, erwartet 2 Titel auf dem neuen Fach", aufNeu)
	}
	if aufAlt != 0 {
		t.Errorf("kein Titel darf auf dem alten Fach zurückbleiben, waren %d", aufAlt)
	}
	if fremdCount != 1 {
		t.Errorf("Fremdfach-Titel darf nicht mitgezogen werden, war %d statt 1", fremdCount)
	}

	// Signatur bleibt unberührt (physisches Etikett).
	var sig string
	if err := pool.QueryRow(ctx,
		`SELECT signatur FROM buecher_titel WHERE titel = $1`, "Biobuch-A-"+suffix).Scan(&sig); err != nil {
		t.Fatalf("Signatur lesen: %v", err)
	}
	if sig != "BIB Bio 1" {
		t.Errorf("Signatur darf sich nicht ändern, war %q", sig)
	}
}

// Eine unbekannte Sachgruppe zu ändern ist ein 404; eine Bezeichnung, die eine andere schon
// trägt, ein 409, und die Sachgruppe behält ihre.
func TestSachgruppeAendern_UnbekanntUndDoppelt(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%100000)
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM systematik_kategorien WHERE bezeichnung LIKE 'Doppelt %'`)
	})
	if rec, _ := systematikAnlegen(t, srv, "Doppelt A "+suffix); rec.Code != http.StatusCreated {
		t.Fatalf("erste Sachgruppe: Status %d, %s", rec.Code, rec.Body.String())
	}
	rec, zweite := systematikAnlegen(t, srv, "Doppelt B "+suffix)
	if rec.Code != http.StatusCreated {
		t.Fatalf("zweite Sachgruppe: Status %d, %s", rec.Code, rec.Body.String())
	}
	aendere := func(id, bezeichnung string) *httptest.ResponseRecorder {
		t.Helper()
		koerper, err := json.Marshal(map[string]string{"bezeichnung": bezeichnung})
		if err != nil {
			t.Fatalf("Anfrage kodieren: %v", err)
		}
		req := httptest.NewRequest(http.MethodPut, "/api/systematics/"+id, bytes.NewReader(koerper))
		req.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		srv.SachgruppeAendern().ServeHTTP(rec, req)
		return rec
	}

	if rec := aendere("00000000-0000-0000-0000-00000000dead", "Doppelt C "+suffix); rec.Code != http.StatusNotFound {
		t.Errorf("unbekannte Sachgruppe: Status %d, erwartet 404: %s", rec.Code, rec.Body.String())
	}
	if rec := aendere(zweite, "doppelt a "+suffix); rec.Code != http.StatusConflict {
		t.Errorf("schon vergebene Bezeichnung: Status %d, erwartet 409: %s", rec.Code, rec.Body.String())
	}
	var bezeichnung string
	if err := pool.QueryRow(ctx,
		`SELECT bezeichnung FROM systematik_kategorien WHERE id = $1::uuid`, zweite).Scan(&bezeichnung); err != nil {
		t.Fatalf("Bezeichnung lesen: %v", err)
	}
	if bezeichnung != "Doppelt B "+suffix {
		t.Errorf("die abgelehnte Änderung hat die Bezeichnung geändert: %q", bezeichnung)
	}
}

// Die Farbe der Signaturetiketten ändert sich für sich: Eine Anfrage nur mit der Farbe lässt den
// Namen stehen, eine nur mit dem Namen die Farbe. Leer nimmt die Farbe weg; was kein Farbwert ist,
// lehnt die Tür ab, ebenso eine Anfrage ohne Namen und ohne Farbe. Die Liste der Fächer nennt sie.
func TestSachgruppeAendern_EtikettFarbe(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%100000)
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM systematik_kategorien WHERE bezeichnung LIKE 'Farbfach %'`)
	})
	alt, neu := "Farbfach A "+suffix, "Farbfach B "+suffix
	rec, id := systematikAnlegen(t, srv, alt)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Fach anlegen: Status %d, %s", rec.Code, rec.Body.String())
	}
	aendere := func(koerper string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPut, "/api/systematics/"+id, strings.NewReader(koerper))
		req.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		srv.SachgruppeAendern().ServeHTTP(rec, req)
		return rec
	}

	for _, schritt := range []struct {
		koerper            string
		status             int
		bezeichnung, farbe string
	}{
		{`{"etikett_farbe": " #4A86E8 "}`, http.StatusOK, alt, "#4a86e8"},
		{`{"bezeichnung": "` + neu + `"}`, http.StatusOK, neu, "#4a86e8"},
		{`{"etikett_farbe": "blau"}`, http.StatusBadRequest, neu, "#4a86e8"},
		{`{"etikett_farbe": "#4a86e"}`, http.StatusBadRequest, neu, "#4a86e8"},
		{`{}`, http.StatusBadRequest, neu, "#4a86e8"},
		{`{"bezeichnung": "` + alt + `", "etikett_farbe": ""}`, http.StatusOK, alt, ""},
	} {
		if rec := aendere(schritt.koerper); rec.Code != schritt.status {
			t.Errorf("%s: Status %d, erwartet %d — %s", schritt.koerper, rec.Code, schritt.status, rec.Body.String())
		}
		var bezeichnung, farbe string
		if err := pool.QueryRow(ctx, `SELECT bezeichnung, coalesce(etikett_farbe, '')
			FROM systematik_kategorien WHERE id = $1::uuid`, id).Scan(&bezeichnung, &farbe); err != nil {
			t.Fatalf("Fach lesen: %v", err)
		}
		if bezeichnung != schritt.bezeichnung || farbe != schritt.farbe {
			t.Errorf("nach %s: %q mit Farbe %q, erwartet %q mit %q", schritt.koerper, bezeichnung, farbe,
				schritt.bezeichnung, schritt.farbe)
		}
	}

	if rec := aendere(`{"etikett_farbe": "#16a766"}`); rec.Code != http.StatusOK {
		t.Fatalf("Farbe setzen: Status %d", rec.Code)
	}
	liste := httptest.NewRecorder()
	srv.Systematik()(liste, httptest.NewRequest(http.MethodGet, "/api/systematics", nil))
	type fach struct {
		ID           string `json:"id"`
		EtikettFarbe string `json:"etikett_farbe"`
	}
	var faecher []fach
	if err := json.Unmarshal(liste.Body.Bytes(), &faecher); err != nil {
		t.Fatalf("Liste lesen: %v — %s", err, liste.Body.String())
	}
	if i := slices.IndexFunc(faecher, func(f fach) bool { return f.ID == id }); i < 0 || faecher[i].EtikettFarbe != "#16a766" {
		t.Errorf("die Liste der Fächer nennt die Farbe nicht: %s", liste.Body.String())
	}
}
