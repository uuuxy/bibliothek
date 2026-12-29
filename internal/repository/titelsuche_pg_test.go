package repository

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"

	"bibliothek/internal/pgtest"
)

// titelsucheFaelle sind die geteilten Fälle der Titelsuche (titelsuche.faelle.json).
type titelsucheFaelle struct {
	Kuerzel map[string]string `json:"kuerzel"`
	Titel   []struct {
		ID            string   `json:"id"`
		Titel         string   `json:"titel"`
		Autor         string   `json:"autor"`
		Subject       string   `json:"subject"`
		ISBN          string   `json:"isbn"`
		Signatur      string   `json:"signatur"`
		IstLernmittel bool     `json:"ist_lernmittel"`
		JahrgangVon   *int     `json:"jahrgang_von"`
		JahrgangBis   *int     `json:"jahrgang_bis"`
		Schlagworte   []string `json:"schlagworte"`
		Reihe         string   `json:"reihe"`
		Sprache       string   `json:"sprache"`
		// Suchwoerter nennt, wo gesetzt, die Wörter, die die Suche im Browser mit dem Titel bekommt; sonst
		// sind es seine Schlagworte.
		Suchwoerter []string `json:"suchwoerter"`
	} `json:"titel"`
	Faelle []struct {
		Fall    string   `json:"fall"`
		Suche   string   `json:"suche"`
		Treffer []string `json:"treffer"`
		// Reihenfolge nennt, wo gesetzt, die Treffer in der Reihenfolge der Anzeige.
		Reihenfolge []string `json:"reihenfolge"`
	} `json:"faelle"`
}

func leseTitelsucheFaelle(t *testing.T) titelsucheFaelle {
	t.Helper()
	roh, err := os.ReadFile("../../frontend/src/inventur/lib/titelsuche.faelle.json")
	if err != nil {
		t.Fatalf("Fälle lesen: %v", err)
	}
	var f titelsucheFaelle
	if err := json.Unmarshal(roh, &f); err != nil {
		t.Fatalf("Fälle: %v", err)
	}
	if len(f.Faelle) < 15 || len(f.Titel) < 5 {
		t.Fatalf("nur %d Fälle und %d Titel gelesen", len(f.Faelle), len(f.Titel))
	}
	return f
}

// Die Kürzel am Server sind die der Fall-Liste und damit die des Browsers.
func TestTitelsuche_KuerzelWieImBrowser(t *testing.T) {
	f := leseTitelsucheFaelle(t)
	if !maps.Equal(titelKuerzel, f.Kuerzel) {
		t.Errorf("titelKuerzel = %v, die Fall-Liste nennt %v", titelKuerzel, f.Kuerzel)
	}
}

// Die Bedingung am Server findet zu jeder Suche der Fall-Liste dieselben Titel wie
// buecherSuchen im Browser (titelsuche.test.js liest dieselbe Datei).
func TestTitelsuche_GemeinsameFaelle(t *testing.T) {
	f := leseTitelsucheFaelle(t)
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tx := beginne(t, pool)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()

	kennung, ids := legeFallTitelAn(ctx, t, tx, f)

	for _, fall := range f.Faelle {
		bedingung, args := sqlTitelTrifft("t", fall.Suche, 2)
		zeilen, err := tx.Query(ctx, `SELECT t.id::text FROM buecher_titel t WHERE t.id = ANY($1::uuid[]) AND `+bedingung,
			append([]any{ids}, args...)...)
		if err != nil {
			t.Fatalf("%s: %v", fall.Fall, err)
		}
		treffer := []string{}
		for zeilen.Next() {
			var id string
			if err := zeilen.Scan(&id); err != nil {
				t.Fatalf("%s: %v", fall.Fall, err)
			}
			treffer = append(treffer, kennung[id])
		}
		zeilen.Close()
		if err := zeilen.Err(); err != nil {
			t.Fatalf("%s: %v", fall.Fall, err)
		}
		slices.Sort(treffer)
		erwartet := slices.Sorted(slices.Values(fall.Treffer))
		if !slices.Equal(treffer, erwartet) {
			t.Errorf("%s: Suche %q findet %v, erwartet %v", fall.Fall, fall.Suche, treffer, erwartet)
		}
	}
}

// Der Browser sucht in den Wörtern, die der Server mit dem Titel liefert. Die Fall-Liste nennt sie; hier
// kommen sie aus der Datenbank.
func TestTitelsuche_SuchwoerterWieInDerFallListe(t *testing.T) {
	f := leseTitelsucheFaelle(t)
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tx := beginne(t, pool)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()
	_, ids := legeFallTitelAn(ctx, t, tx, f)

	geliefert, err := ladeSuchwoerterDerTitel(ctx, tx, ids)
	if err != nil {
		t.Fatal(err)
	}
	for i, titel := range f.Titel {
		erwartet := titel.Suchwoerter
		if erwartet == nil {
			erwartet = titel.Schlagworte
		}
		if got := geliefert[ids[i]]; !slices.Equal(got, erwartet) {
			t.Errorf("%s: Suchwörter %q, erwartet %q", titel.ID, got, erwartet)
		}
	}
}

// legeFallTitelAn legt die Titel der Fall-Liste an. Es liefert zu jeder Kennung den Namen des
// Titels in der Fall-Liste und die Kennungen in der Reihenfolge der Liste.
func legeFallTitelAn(ctx context.Context, t *testing.T, d Datenbank, f titelsucheFaelle) (map[string]string, []string) {
	t.Helper()
	kennung := map[string]string{}
	ids := make([]string, 0, len(f.Titel))
	for _, titel := range f.Titel {
		// Das Fach hängt an der Systematik (fk_titel_subject_systematik).
		if titel.Subject != "" {
			if _, err := d.Exec(ctx, `INSERT INTO systematik_kategorien (kuerzel, bezeichnung)
				SELECT 'TS-' || $1, $1 WHERE NOT EXISTS (SELECT 1 FROM systematik_kategorien WHERE bezeichnung = $1)`,
				titel.Subject); err != nil {
				t.Fatalf("Fach %s anlegen: %v", titel.Subject, err)
			}
		}
		var id string
		if err := d.QueryRow(ctx, `INSERT INTO buecher_titel
			(titel, autor, subject, isbn, signatur, ist_lernmittel, jahrgang_von, jahrgang_bis, reihe, sprache)
			VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), $6, $7, $8, $9, $10)
			RETURNING id::text`, titel.Titel, titel.Autor, titel.Subject, titel.ISBN, titel.Signatur,
			titel.IstLernmittel, titel.JahrgangVon, titel.JahrgangBis, titel.Reihe, titel.Sprache).Scan(&id); err != nil {
			t.Fatalf("Titel %s anlegen: %v", titel.ID, err)
		}
		for _, wort := range titel.Schlagworte {
			if _, err := d.Exec(ctx, `WITH sw AS (INSERT INTO schlagworte (wort) VALUES ($1) RETURNING id)
				INSERT INTO titel_schlagworte (titel_id, schlagwort_id) SELECT $2, id FROM sw`, wort, id); err != nil {
				t.Fatalf("Schlagwort %s anlegen: %v", wort, err)
			}
		}
		kennung[id] = titel.ID
		ids = append(ids, id)
	}
	return kennung, ids
}

// Die Liste beim Tippen an der Ausleihe (FindeTitelUnscharf), Mein Portal und der öffentliche
// Katalog (FindeImKatalog) ordnen wie buecherSuchen den Medienkatalog: vorn, wessen Titel mit den
// meisten eingegebenen Wörtern beginnt, sonst nach dem Titel.
func TestTitelsuche_ReihenfolgeWieImBrowser(t *testing.T) {
	f := leseTitelsucheFaelle(t)
	pool := pgtest.Pool(t)
	ctx := context.Background()
	kennung, ids := legeFallTitelAn(ctx, t, pool, f)
	// Die Liste zeigt nur Titel mit einem Exemplar.
	for _, id := range ids {
		if _, err := pool.Exec(ctx, `INSERT INTO buecher_exemplare (titel_id, barcode_id) VALUES ($1, $2)`,
			id, "TS-"+id); err != nil {
			t.Fatalf("Exemplar zu %s anlegen: %v", kennung[id], err)
		}
	}

	ausleihe := func(suche string) ([]string, error) {
		treffer, _, err := NewKatalogAbfragen(pool).FindeTitelUnscharf(ctx, suche, 100)
		ids := []string{}
		for _, titel := range treffer {
			ids = append(ids, titel.ID)
		}
		return ids, err
	}
	katalog := func(sichtbar string) func(string) ([]string, error) {
		return func(suche string) ([]string, error) {
			treffer, _, err := FindeImKatalog(ctx, pool, KatalogSuche{Sichtbar: sichtbar, Suchtext: suche, Grenze: 100})
			ids := []string{}
			for _, titel := range treffer {
				ids = append(ids, titel.ID)
			}
			return ids, err
		}
	}
	tueren := []struct {
		name  string
		finde func(string) ([]string, error)
	}{
		{"Ausleihe", ausleihe},
		{"Mein Portal", katalog(SQLKollegiumSichtbar("bt"))},
		{"öffentlicher Katalog", katalog(OeffentlichSichtbar("bt"))},
	}

	geprueft := 0
	for _, tuer := range tueren {
		for _, fall := range f.Faelle {
			if fall.Reihenfolge == nil {
				continue
			}
			geprueft++
			ids, err := tuer.finde(fall.Suche)
			if err != nil {
				t.Fatalf("%s, %s: %v", tuer.name, fall.Fall, err)
			}
			namen := []string{}
			for _, id := range ids {
				if name, ok := kennung[id]; ok {
					namen = append(namen, name)
				}
			}
			if !slices.Equal(namen, fall.Reihenfolge) {
				t.Errorf("%s, %s: Suche %q ordnet %v, erwartet %v", tuer.name, fall.Fall, fall.Suche, namen, fall.Reihenfolge)
			}
		}
	}
	if geprueft == 0 {
		t.Fatal("kein Fall mit reihenfolge in der Fall-Liste")
	}
}

// Der Zeilenumbruch trennt in suchtext die Felder (Migration 186). Ein Suchwort enthält keinen,
// weil strings.Fields die Eingabe an ihm teilt; suchnorm darf auch aus keinem anderen Zeichen
// einen machen, sonst träfe ein Wort über zwei Felder hinweg.
func TestTitelsuche_SuchnormMachtKeinenZeilenumbruch(t *testing.T) {
	pool := pgtest.Pool(t)
	var zeichen []int
	zeilen, err := pool.Query(context.Background(), `
		SELECT i FROM generate_series(1, 1114111) AS i
		WHERE i NOT BETWEEN 55296 AND 57343 AND i <> 10
		  AND position(E'\n' IN suchnorm(chr(i))) > 0`)
	if err != nil {
		t.Fatal(err)
	}
	defer zeilen.Close()
	for zeilen.Next() {
		var i int
		if err := zeilen.Scan(&i); err != nil {
			t.Fatal(err)
		}
		zeichen = append(zeichen, i)
	}
	if err := zeilen.Err(); err != nil {
		t.Fatal(err)
	}
	if len(zeichen) > 0 {
		t.Errorf("suchnorm macht aus den Zeichen %U einen Zeilenumbruch", zeichen)
	}
}
