package leser

import (
	"context"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Ein Gegangener aus der 10a steht aus der bisherigen Bibliothekssoftware noch aktiv im Bestand, ein neuer Fünftklässler
// gleichen Namens kommt über die LUSD. Allein über den Namen landete das Kind auf dem alten
// Datensatz, mit dessen Ausweis und Ausleihen. Der Klassensprung geht deshalb zur Entscheidung:
// ohne Bestätigung ein neuer Datensatz, und der alte wird Ehemaliger; mit Bestätigung derselbe.
func TestKlassensprung_NamensvetterLandetNichtAufAltemDatensatz(t *testing.T) {
	for _, modus := range []struct {
		name  string
		datei func(...lusd.Zeile) lusd.Datei
		geb   *time.Time
	}{
		{"nur Name", nnDatei, nil},
		{"Name und Geburtsdatum, Bestand ohne Datum", nmDatei, testdaten.Datum(2015, 6, 7)},
	} {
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
				marke := "altsoftware:90"
				alt := legeNmSchuelerAn(t, ctx, pool, nmSchueler{vorname: "Max", nachname: "Muster", klasse: "10a", barcode: "KS-1", lusdID: &marke})
				datei := modus.datei(nmZeile(2, "Max", "Muster", "5a", modus.geb))

				prev, err := s.berechneLUSD(ctx, datei, false, false)
				if err != nil {
					t.Fatalf("Vorschau: %v", err)
				}
				if len(prev.Klassenwechsel) != 0 || len(prev.Neuzugaenge) != 1 || len(prev.Umbenennungen) != 1 {
					t.Fatalf("Vorschau: Klassenwechsel %+v, Neuzugänge %+v, Paare %+v, erwartet nur Neuzugang und Paar",
						prev.Klassenwechsel, prev.Neuzugaenge, prev.Umbenennungen)
				}
				if p := prev.Umbenennungen[0]; p.SchuelerID != alt || p.Sicher || !strings.Contains(p.Grund, "Jahrgang") {
					t.Errorf("Paar %+v, erwartet den alten Datensatz, nicht vorangekreuzt, mit Grund Jahrgang", p)
				}

				lauf := lusd.Lauf{Anwenden: true, MassenabgangBestaetigt: true}
				if bestaetigen {
					lauf.Umbenennungen = []lusd.UmbenennungWahl{{Zeile: 2, SchuelerID: alt}}
				}
				res, err := s.berechneLUSDLauf(ctx, datei, lauf)
				if err != nil {
					t.Fatalf("Anwenden: %v", err)
				}
				var klasse string
				var ehemalig bool
				if err := pool.QueryRow(ctx, `SELECT klasse, ist_abgaenger FROM schueler WHERE id = $1`, alt).Scan(&klasse, &ehemalig); err != nil {
					t.Fatal(err)
				}
				n := zaehle(t, pool, "lower(nachname) = 'muster'")
				if bestaetigen {
					if n != 1 || !lusd.IstKlasseGleich(klasse, "5a") || ehemalig || len(res.Abgaenger)+len(res.NichtImExport)+len(res.NichtAbgleichbar) != 0 {
						t.Errorf("bestätigt: %d Datensätze, alter in %q, ehemalig %v, Listen %+v %+v %+v; erwartet einer, aktiv in der 5a",
							n, klasse, ehemalig, res.Abgaenger, res.NichtImExport, res.NichtAbgleichbar)
					}
					return
				}
				if n != 2 || !lusd.IstKlasseGleich(klasse, "10a") || !ehemalig {
					t.Errorf("unbestätigt: %d Datensätze, alter in %q, ehemalig %v; erwartet zwei, der alte ehemalig aus der 10a", n, klasse, ehemalig)
				}
			})
		}
	}
}
