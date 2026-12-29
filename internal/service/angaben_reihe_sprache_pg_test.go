package service

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"bibliothek/internal/pgtest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// setzeReiheUndSprache trägt beide Felder ein; leer heißt, die Angabe fehlt.
func setzeReiheUndSprache(t *testing.T, pool *pgxpool.Pool, titelID, reihe, sprache string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `UPDATE buecher_titel SET reihe = $2, sprache = $3 WHERE id = $1`,
		titelID, reihe, sprache); err != nil {
		t.Fatal(err)
	}
}

// dnbSatzMitReihe ist die Antwort der DNB zu einem zweisprachigen Buch der genannten Reihe.
func dnbSatzMitReihe(reihe string) string {
	return strings.Replace(dnbSatz("Muster, Erika", "Musterverlag", "2021"), `<datafield tag="100"`,
		`<datafield tag="041" ind1=" " ind2=" "><subfield code="a">ger</subfield><subfield code="a">eng</subfield></datafield>
      <datafield tag="490" ind1="0" ind2=" "><subfield code="a">`+reihe+`</subfield></datafield>
      <datafield tag="100"`, 1)
}

// Der Abgleich fragt einen Titel ohne Sprache, auch wenn sonst nichts fehlt, und nimmt die Reihe dabei mit.
// Eine fehlende Reihe allein ist kein Grund zu fragen, und Eingetragenes bleibt.
func TestVerarbeiteAngaben_ReiheUndSprache(t *testing.T) {
	pool := pgtest.Pool(t)
	dnb := &dnbAttrappe{t: t, status: http.StatusOK, rumpf: dnbSatzMitReihe("Musterreihe")}

	faelle := []struct {
		name, isbn, reihe, sprache string
		gefragt                    bool
		sollReihe, sollSprache     string
	}{
		{"beides fehlt", "9789991943016", "", "", true, "Musterreihe", "Deutsch, Englisch"},
		{"eigene Reihe bleibt", "9789991943023", "Eigene Reihe", "", true, "Eigene Reihe", "Deutsch, Englisch"},
		{"eigene Sprache bleibt", "9789991943030", "", "Latein", false, "Musterreihe", "Latein"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			titel := angabenTitel(t, pool, f.isbn, "Eigener Autor", "Eigener Verlag", 1999)
			setzeReiheUndSprache(t, pool, titel.ID, f.reihe, f.sprache)
			if got := inDerAngabenAuswahl(t, pool, titel.ID); got != f.gefragt {
				t.Errorf("in der Auswahl: %v, erwartet %v", got, f.gefragt)
			}

			stand := verarbeiteMit(pool, dnb, titel)

			var reihe, sprache string
			if err := pool.QueryRow(context.Background(), `SELECT COALESCE(reihe, ''), COALESCE(sprache, '') FROM buecher_titel WHERE id = $1`,
				titel.ID).Scan(&reihe, &sprache); err != nil {
				t.Fatal(err)
			}
			if reihe != f.sollReihe || sprache != f.sollSprache || stand.ergaenzt != 1 {
				t.Errorf("Reihe %q, Sprache %q, Stand %+v; erwartet %q und %q, als ergänzt gezählt", reihe, sprache, stand, f.sollReihe, f.sollSprache)
			}
		})
	}
}

// Eine Reihe breiter als ihre Spalte bleibt weg, statt das Schreiben der Sprache scheitern zu lassen.
func TestVerarbeiteAngaben_UeberlangeReiheBleibtWeg(t *testing.T) {
	pool := pgtest.Pool(t)
	dnb := &dnbAttrappe{t: t, status: http.StatusOK, rumpf: dnbSatzMitReihe(strings.Repeat("ü", angabeHoechstlaenge+1))}
	titel := angabenTitel(t, pool, "9789991943047", "", "", 0)

	verarbeiteMit(pool, dnb, titel)

	var got string
	if err := pool.QueryRow(context.Background(), `SELECT COALESCE(reihe, 'NULL') || '|' || COALESCE(sprache, 'NULL') FROM buecher_titel WHERE id = $1`,
		titel.ID).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "NULL|Deutsch, Englisch"; got != want {
		t.Errorf("am Titel %q, erwartet %q", got, want)
	}
}
