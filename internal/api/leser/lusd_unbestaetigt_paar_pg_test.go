package leser

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Einen Schüler, den noch kein Export bestätigt hat, führt die LUSD mit einem Vornamen weniger.
// Ohne Paar entstünde ein zweiter Datensatz, und Ausweis und Bücher blieben am alten: von Hand
// angelegt „nicht im Export“, aus der bisherigen Bibliothekssoftware übernommen als Ehemaliger. Das Paar steht zur
// Entscheidung: Bestätigt bleibt es ein Datensatz, der die Zeile übernimmt und als bestätigt gilt.
func TestUnbestaetigterBestand_StehtAlsPaarZurEntscheidung(t *testing.T) {
	geb := testdaten.Datum(2012, 3, 4)
	for _, modus := range []struct {
		name  string
		datei func(...lusd.Zeile) lusd.Datei
		geb   *time.Time
		marke *string
	}{
		{"von Hand, Name und Geburtsdatum", nmDatei, geb, nil},
		{"von Hand, nur Name", nnDatei, nil, nil},
		{"aus der bisherigen Bibliothekssoftware, Name und Geburtsdatum", nmDatei, geb, testdaten.ZeigerAuf("altsoftware:88")},
		{"aus der bisherigen Bibliothekssoftware, nur Name", nnDatei, nil, testdaten.ZeigerAuf("altsoftware:88")},
	} {
		ausAltsoftware := modus.marke != nil
		for _, bestaetigen := range []bool{false, true} {
			name := modus.name + ", unbestätigt"
			if bestaetigen {
				name = modus.name + ", bestätigt"
			}
			t.Run(name, func(t *testing.T) {
				pool := pgtest.Pool(t)
				testdaten.LeereBestandsdaten(t, pool)
				ctx := context.Background()
				s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
				alt := legeNmSchuelerAn(t, ctx, pool, nmSchueler{vorname: "Anna Maria", nachname: "Beispiel", klasse: "7b", barcode: "UB-1", geb: geb, lusdID: modus.marke})
				datei := modus.datei(nmZeile(2, "Anna", "Beispiel", "8b", modus.geb))

				prev, err := s.berechneLUSD(ctx, datei, false, false)
				if err != nil {
					t.Fatalf("Vorschau: %v", err)
				}
				if len(prev.Neuzugaenge) != 1 || len(prev.NichtImExport)+len(prev.Abgaenger) != 1 ||
					(len(prev.Abgaenger) == 1) != ausAltsoftware || len(prev.Umbenennungen) != 1 {
					t.Fatalf("Vorschau: Neuzugänge %+v, nicht im Export %+v, Ehemalige %+v, Paare %+v; erwartet einen, den alten nach seiner Herkunft, ein Paar",
						prev.Neuzugaenge, prev.NichtImExport, prev.Abgaenger, prev.Umbenennungen)
				}
				if p := prev.Umbenennungen[0]; p.SchuelerID != alt || p.Sicher {
					t.Errorf("Paar %+v, erwartet den alten Datensatz, nicht vorangekreuzt", p)
				}

				lauf := lusd.Lauf{Anwenden: true, MassenabgangBestaetigt: true}
				if bestaetigen {
					lauf.Umbenennungen = []lusd.UmbenennungWahl{{Zeile: 2, SchuelerID: alt}}
				}
				res, err := s.berechneLUSDLauf(ctx, datei, lauf)
				if err != nil {
					t.Fatalf("Anwenden: %v", err)
				}
				var vorname, klasse, ausweis string
				var bestaetigt, ehemalig bool
				if err := pool.QueryRow(ctx, `SELECT vorname, klasse, coalesce(barcode_id, ''), lusd_bestaetigt_am IS NOT NULL, ist_abgaenger
					FROM schueler WHERE id = $1`, alt).Scan(&vorname, &klasse, &ausweis, &bestaetigt, &ehemalig); err != nil {
					t.Fatal(err)
				}
				n := zaehle(t, pool, "lower(nachname) = 'beispiel'")
				if bestaetigen {
					if n != 1 || vorname != "Anna" || !lusd.IstKlasseGleich(klasse, "8b") || ausweis != "UB-1" || !bestaetigt || ehemalig || len(res.NichtImExport)+len(res.Abgaenger) != 0 {
						t.Errorf("bestätigt: %d Datensätze, alter %q in %q, Ausweis %q, bestätigt %v, ehemalig %v, nicht im Export %+v, Ehemalige %+v; erwartet einer, Anna in der 8b, UB-1, bestätigt, aktiv",
							n, vorname, klasse, ausweis, bestaetigt, ehemalig, res.NichtImExport, res.Abgaenger)
					}
					return
				}
				if n != 2 || vorname != "Anna Maria" || bestaetigt || ehemalig != ausAltsoftware {
					t.Errorf("unbestätigt: %d Datensätze, alter %q, bestätigt %v, ehemalig %v; erwartet zwei, der alte mit seinem Namen, ehemalig nur aus der bisherigen Bibliothekssoftware",
						n, vorname, bestaetigt, ehemalig)
				}
			})
		}
	}
}
