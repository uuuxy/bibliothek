package druck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Das Druck-Center druckt auf jedem Bogen der Buch-Etiketten statt des Strichcodes die Signatur
// für den Buchrücken. Die Signatur holt der Server, der Browser schickt nur Barcode, Titel und
// Autor. Ein Exemplar ohne Signatur sperrt den Auftrag mit seinem Barcode, statt ein leeres
// Etikett zu drucken.
func TestEtikettenbogen_SignaturEtikett(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	mitSignatur := testdaten.LegeTitelMitSignaturAn(t, pool, "Tintenherz", "Sk / Fun")
	testdaten.LegeExemplarAn(t, pool, mitSignatur, "B-SIG-1", true, "")
	ohneSignatur := testdaten.LegeTitelAn(t, pool, "Die Brüder Löwenherz")
	testdaten.LegeExemplarAn(t, pool, ohneSignatur, "B-SIG-2", true, "")

	aufBogen := func(formatID string, startposition int, items string) *httptest.ResponseRecorder {
		payload := `{"formatId": "` + formatID + `", "startPosition": ` + strconv.Itoa(startposition) +
			`, "isQR": false, "alsSignatur": true, "items": [` + items + `]}`
		rec := httptest.NewRecorder()
		srv.Etikettenbogen()(rec, httptest.NewRequest(http.MethodPost, "/api/print/labels", strings.NewReader(payload)))
		return rec
	}
	ab := func(startposition int, items string) *httptest.ResponseRecorder {
		return aufBogen("standard_52", startposition, items)
	}
	drucke := func(items string) *httptest.ResponseRecorder { return ab(1, items) }
	const mitEtikett = `{"BarcodeID": "B-SIG-1", "Titel": "Tintenherz", "Autor": "Funke, Cornelia"}`
	const ohneEtikett = `{"BarcodeID": "B-SIG-2", "Titel": "Die Brüder Löwenherz", "Autor": ""}`

	t.Run("Regaladresse und Kürzel stehen auf dem Etikett", func(t *testing.T) {
		rec := drucke(mitEtikett)
		if rec.Code != http.StatusOK {
			t.Fatalf("Status %d — %s", rec.Code, rec.Body.String())
		}
		texte := pdftest.Texte(t, rec.Body.Bytes())
		slices.Sort(texte)
		if strings.Join(texte, "|") != "Fun|Sk" {
			t.Errorf("Texte auf dem Bogen %q, erwartet nur „Sk“ und „Fun“", texte)
		}
	})

	// Hinter dem letzten Platz begänne der Bogen mit einer leeren Seite, davor still am Anfang.
	t.Run("die Startposition liegt auf dem Bogen", func(t *testing.T) {
		for startposition, status := range map[int]int{-3: http.StatusBadRequest, 0: http.StatusOK, 52: http.StatusOK, 53: http.StatusBadRequest, 55: http.StatusBadRequest} {
			if rec := ab(startposition, mitEtikett); rec.Code != status {
				t.Errorf("Startposition %d: Status %d, erwartet %d", startposition, rec.Code, status)
			}
		}
	})

	// Der Bogen ist der gewählte: HERMA 4610 hat 40 Felder, Avery Zweckform 3650 hat 52. Das große
	// Lernmittel-Etikett ist kein Bogen und trägt keine Signatur.
	t.Run("gedruckt wird auf dem gewählten Bogen", func(t *testing.T) {
		for _, fall := range []struct {
			formatID      string
			startposition int
			status        int
		}{
			{"herma_4610", 40, http.StatusOK},
			{"herma_4610", 41, http.StatusBadRequest},
			{"zweckform_l4760", 21, http.StatusOK},
			{"zweckform_l4760", 22, http.StatusBadRequest},
			{"lernmittel_gross", 1, http.StatusBadRequest},
		} {
			rec := aufBogen(fall.formatID, fall.startposition, mitEtikett)
			if rec.Code != fall.status {
				t.Errorf("%s ab Feld %d: Status %d, erwartet %d — %s", fall.formatID, fall.startposition, rec.Code, fall.status, rec.Body.String())
				continue
			}
			if rec.Code != http.StatusOK {
				continue
			}
			texte := pdftest.Texte(t, rec.Body.Bytes())
			slices.Sort(texte)
			if strings.Join(texte, "|") != "Fun|Sk" {
				t.Errorf("%s: Texte auf dem Bogen %q, erwartet nur „Sk“ und „Fun“", fall.formatID, texte)
			}
		}
	})

	t.Run("Titel ohne Signatur sperrt den Auftrag", func(t *testing.T) {
		rec := drucke(mitEtikett + "," + ohneEtikett)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("Status %d, erwartet 400", rec.Code)
		}
		if body := rec.Body.String(); !strings.Contains(body, "B-SIG-2") || strings.Contains(body, "B-SIG-1") {
			t.Errorf("die Meldung nennt nicht genau das Exemplar ohne Signatur: %s", body)
		}
	})

	auftrag := func(felder, items string) *httptest.ResponseRecorder {
		payload := `{"formatId": "herma_4610", "startPosition": 1, ` + felder + `, "items": [` + items + `]}`
		rec := httptest.NewRecorder()
		srv.Etikettenbogen()(rec, httptest.NewRequest(http.MethodPost, "/api/print/labels", strings.NewReader(payload)))
		return rec
	}

	// Im kombinierten Druck steht neben dem Etikett mit dem Strichcode das Signaturetikett
	// desselben Exemplars (in welchem Feld, prüft pdf.TestBuchEtikettenMitSignatur_SignaturImFeldDahinter);
	// ohne Signatur gilt dieselbe Sperre wie beim Signaturetikett allein.
	t.Run("Strichcode und Signatur stehen beide auf dem Bogen", func(t *testing.T) {
		rec := auftrag(`"mitSignatur": true`, mitEtikett)
		if rec.Code != http.StatusOK {
			t.Fatalf("Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
		}
		texte := pdftest.Texte(t, rec.Body.Bytes())
		slices.Sort(texte)
		if strings.Join(texte, "|") != "B-SIG-1|Fun|Sk|Tintenherz" {
			t.Errorf("Texte auf dem Bogen %q, erwartet das Etikett von B-SIG-1 und „Sk“ über „Fun“", texte)
		}
	})
	t.Run("Strichcode und Signatur: Titel ohne Signatur sperrt den Auftrag", func(t *testing.T) {
		rec := auftrag(`"mitSignatur": true`, mitEtikett+","+ohneEtikett)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "B-SIG-2") {
			t.Errorf("Status %d, erwartet 400 mit B-SIG-2: %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("die Schriftgröße liegt zwischen 8 und 48 pt", func(t *testing.T) {
		for groesse, soll := range map[string]int{"7.9": 400, "8": 200, "20": 200, "48": 200, "48.1": 400} {
			if rec := auftrag(`"alsSignatur": true, "signaturSchrift": `+groesse, mitEtikett); rec.Code != soll {
				t.Errorf("%s pt: Status %d, erwartet %d", groesse, rec.Code, soll)
			}
		}
	})
}

// Hat das Fach eines Titels eine Farbe, steht sein Signaturetikett auf dieser Farbe, allein und im
// gemeinsamen Druck mit dem Strichcode. Die Farbe holt der Server über das Fach des Titels; ein
// Titel, dessen Fach keine hat, bleibt weiß.
func TestEtikettenbogen_SignaturInDerFarbeDesFachs(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `INSERT INTO systematik_kategorien (kuerzel, bezeichnung, etikett_farbe)
		VALUES ('Bio', 'Biologie', '#4a86e8'), ('Deu', 'Deutsch', NULL)`); err != nil {
		t.Fatalf("Fächer anlegen: %v", err)
	}
	for barcode, titel := range map[string]struct{ name, signatur, fach string }{
		"B-FARBE-1": {"Die Biene", "Na / Bie", "Biologie"},
		"B-FARBE-2": {"Tintenherz", "Sk / Fun", "Deutsch"},
	} {
		id := testdaten.LegeTitelMitSignaturAn(t, pool, titel.name, titel.signatur)
		if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET subject = $2 WHERE id = $1`, id, titel.fach); err != nil {
			t.Fatalf("Fach an %s: %v", titel.name, err)
		}
		testdaten.LegeExemplarAn(t, pool, id, barcode, true, "")
	}

	drucke := func(felder, barcode string) string {
		t.Helper()
		payload := `{"formatId": "herma_4610", "startPosition": 1, ` + felder +
			`, "items": [{"BarcodeID": "` + barcode + `", "Titel": "T", "Autor": ""}]}`
		rec := httptest.NewRecorder()
		srv.Etikettenbogen()(rec, httptest.NewRequest(http.MethodPost, "/api/print/labels", strings.NewReader(payload)))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s, %s: Status %d — %s", felder, barcode, rec.Code, rec.Body.String())
		}
		return string(pdftest.Inhalt(t, rec.Body.Bytes()))
	}
	for _, felder := range []string{`"alsSignatur": true`, `"mitSignatur": true`} {
		if !strings.Contains(drucke(felder, "B-FARBE-1"), "0.290 0.525 0.910 rg") {
			t.Errorf("%s: das Etikett steht nicht auf dem Blau des Fachs", felder)
		}
		if strings.Contains(drucke(felder, "B-FARBE-2"), " re f") {
			t.Errorf("%s: ein Titel, dessen Fach keine Farbe hat, bekommt eine Farbfläche", felder)
		}
	}
}
