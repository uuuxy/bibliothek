package repository

import (
	"context"
	"testing"
)

// Am MAB-Export vom Juni 2026 haben 4.747 von 13.708 Titeln ein leeres Autor-Feld und 779 ein
// Jahr von 0. Ein erneuter Import über einen vorhandenen Bestand darf solche fehlenden Felder
// nicht nachträglich leeren: Schriebe die Anweisung zum Ändern (sqlAendern) autor, verlag und
// erscheinungsjahr ungeschützt, verarmte ein Import aus einer schlechteren Quelle den besseren
// Bestand stillschweigend. Signatur und ISBN schützt dieselbe Anweisung per
// COALESCE(NULLIF(...)).
func TestSchreibeTitel_LeereFelderUeberschreibenBestandNicht(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	repo := NewKatalogAbfragen(pool)

	// Bestand: vollständiger Titel mit Autor, Verlag und Jahr.
	if _, err := repo.SchreibeTitel(ctx, []Titel{{
		Titel: "Effi Briest", Autor: "Fontane, Theodor",
		ISBN: "9783150001", Verlag: "Reclam", Erscheinungsjahr: 2001, Signatur: "Pa",
	}}); err != nil {
		t.Fatalf("Erstimport: %v", err)
	}

	// Reimport derselben ISBN aus einer Quelle ohne Autor/Verlag/Jahr (wie es im
	// echten MAB-Export häufig vorkommt), aber mit neuer Signatur.
	if _, err := repo.SchreibeTitel(ctx, []Titel{{
		Titel: "Effi Briest", ISBN: "9783150001", Signatur: "Pg",
	}}); err != nil {
		t.Fatalf("Reimport: %v", err)
	}

	var autor, verlag, signatur string
	var jahr *int
	if err := pool.QueryRow(ctx,
		`SELECT autor, verlag, erscheinungsjahr, signatur FROM buecher_titel WHERE isbn = $1`,
		"9783150001").Scan(&autor, &verlag, &jahr, &signatur); err != nil {
		t.Fatalf("Titel nach Reimport nicht lesbar: %v", err)
	}

	if autor != "Fontane, Theodor" {
		t.Errorf("autor = %q, will von leerem Reimport nicht überschrieben werden — erwartet %q", autor, "Fontane, Theodor")
	}
	if verlag != "Reclam" {
		t.Errorf("verlag = %q, will von leerem Reimport nicht überschrieben werden — erwartet %q", verlag, "Reclam")
	}
	if jahr == nil || *jahr != 2001 {
		t.Errorf("erscheinungsjahr = %v, will von jahr=0 im Reimport nicht auf NULL gesetzt werden — erwartet 2001", jahr)
	}
	// Die Signatur darf sich ändern — Reimport bringt hier bewusst einen neuen Wert.
	if signatur != "Pg" {
		t.Errorf("signatur = %q, erwartet %q (neuer Wert aus dem Reimport)", signatur, "Pg")
	}
}

// Ein Reimport mit neuen Werten darf die alten weiterhin ersetzen (Enrichment) —
// der Fix darf kein Deadlock in Richtung "nie mehr ändern" werden.
func TestSchreibeTitel_NichtLeereFelderUeberschreibenBestand(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	repo := NewKatalogAbfragen(pool)

	if _, err := repo.SchreibeTitel(ctx, []Titel{{
		Titel: "Faust", Autor: "Unbekannt", ISBN: "9783150002",
		Verlag: "Alter Verlag", Erscheinungsjahr: 1990, Signatur: "De",
	}}); err != nil {
		t.Fatalf("Erstimport: %v", err)
	}

	if _, err := repo.SchreibeTitel(ctx, []Titel{{
		Titel: "Faust", Autor: "Goethe, Johann Wolfgang von", ISBN: "9783150002",
		Verlag: "Reclam", Erscheinungsjahr: 2020, Signatur: "Deu",
	}}); err != nil {
		t.Fatalf("Reimport: %v", err)
	}

	var autor, verlag, signatur string
	var jahr *int
	if err := pool.QueryRow(ctx,
		`SELECT autor, verlag, erscheinungsjahr, signatur FROM buecher_titel WHERE isbn = $1`,
		"9783150002").Scan(&autor, &verlag, &jahr, &signatur); err != nil {
		t.Fatalf("Titel nach Reimport nicht lesbar: %v", err)
	}
	if autor != "Goethe, Johann Wolfgang von" || verlag != "Reclam" || jahr == nil || *jahr != 2020 || signatur != "Deu" {
		t.Errorf("Reimport mit echten Werten wurde nicht übernommen: autor=%q verlag=%q jahr=%v signatur=%q",
			autor, verlag, jahr, signatur)
	}
}

// Ein Mehrjahresband behält seine Spanne (Migration 134).
//
// Der Katalogisat-Import übernimmt die Jahrgangsspanne aus Altsoftwares Signatur, und die nennt
// oft nur einen Jahrgang („LMF Bio 7"). Bei einem Mehrjahresband verletzte das
// chk_mehrjahresband_spanne — und weil der Import alles oder nichts schreibt, fiel mit dem
// einen Titel der ganze Import („violates check constraint
// chk_mehrjahresband_spanne"). Den Schalter gibt es nur in der Titel-Verwaltung; wer ihn
// setzt, setzt die Spanne mit, und an ihrem „bis" hängt die Frist.
func TestSchreibeTitel_MehrjahresbandBehaeltSeineSpanne(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	repo := NewKatalogAbfragen(pool)
	const isbnBand, isbnNormal = "9780000134017", "9780000134024"
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM buecher_titel WHERE isbn IN ($1, $2)`, isbnBand, isbnNormal); err != nil {
			t.Errorf("aufräumen: %v", err)
		}
	})
	if _, err := pool.Exec(ctx, `
		INSERT INTO buecher_titel (titel, isbn, ist_lernmittel, jahrgang_von, jahrgang_bis, mehrjahresband)
		VALUES ('Band Bio 7-9', $1, true, 7, 9, true),
		       ('Normal Bio 7', $2, true, 5, 10, false)`, isbnBand, isbnNormal); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}

	// Gegenprobe: Ohne Schalter folgt die Spanne weiter der Quelle.
	if _, err := repo.SchreibeTitel(ctx, []Titel{{
		Titel: "Normal Bio 7", ISBN: isbnNormal, Signatur: "LMF Bio 7",
		IstLernmittel: true, JahrgangVon: 7, JahrgangBis: 7,
	}}); err != nil {
		t.Fatalf("Import über einen gewöhnlichen Titel: %v", err)
	}
	var von, bis int
	if err := pool.QueryRow(ctx, `SELECT jahrgang_von, jahrgang_bis FROM buecher_titel WHERE isbn = $1`, isbnNormal).Scan(&von, &bis); err != nil {
		t.Fatal(err)
	}
	if von != 7 || bis != 7 {
		t.Errorf("gewöhnlicher Titel: Spanne %d–%d, erwartet 7–7 aus der Signatur", von, bis)
	}

	if _, err := repo.SchreibeTitel(ctx, []Titel{{
		Titel: "Band Bio 7-9", ISBN: isbnBand, Signatur: "LMF Bio 7",
		IstLernmittel: true, JahrgangVon: 7, JahrgangBis: 7,
	}}); err != nil {
		t.Fatalf("Import über einen Mehrjahresband: %v", err)
	}
	var band bool
	if err := pool.QueryRow(ctx, `SELECT jahrgang_von, jahrgang_bis, mehrjahresband FROM buecher_titel WHERE isbn = $1`, isbnBand).Scan(&von, &bis, &band); err != nil {
		t.Fatal(err)
	}
	if von != 7 || bis != 9 || !band {
		t.Errorf("Mehrjahresband nach dem Import: Spanne %d–%d, Schalter %v — erwartet 7–9 und an", von, bis, band)
	}
}

// Der Katalog-Import ordnet einen Datensatz über die ISBN zu und vergleicht dabei Zeichen für
// Zeichen. Die Datenbank speichert eine zehnstellige ISBN dreizehnstellig;
// die Zuordnung muss dieselbe Form führen. Sonst findet der Import den vorhandenen Titel nicht,
// legt ihn neu an und scheitert am UNIQUE-Index — der ganze Import, er läuft in einer
// Transaktion.
func TestSchreibeTitel_BeideLaengenDerISBNSindEinTitel(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewKatalogAbfragen(pool)

	titelZur := func(isbn string) (anzahl int, signatur string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT count(*)::int, coalesce(max(signatur), '')
			FROM buecher_titel WHERE isbn = $1`, isbn).Scan(&anzahl, &signatur); err != nil {
			t.Fatal(err)
		}
		return anzahl, signatur
	}

	// Der Bestand trägt die dreizehnstellige; die Datei nennt das Buch zehnstellig und unter
	// einem anderen Titeltext, damit nur die ISBN zuordnen kann.
	if _, err := repo.SchreibeTitel(ctx, []Titel{{
		Titel: "Harry Potter und der Stein der Weisen", ISBN: "9783551551672", Signatur: "Jf",
	}}); err != nil {
		t.Fatalf("Erstimport: %v", err)
	}
	if _, err := repo.SchreibeTitel(ctx, []Titel{{
		Titel: "Harry Potter 1", ISBN: "3551551677", Signatur: "JF Row",
	}}); err != nil {
		t.Fatalf("Import mit der zehnstelligen ISBN: %v", err)
	}
	if anzahl, signatur := titelZur("9783551551672"); anzahl != 1 || signatur != "JF Row" {
		t.Errorf("nach dem Import: %d Titel mit Signatur %q, erwartet 1 mit „JF Row“", anzahl, signatur)
	}

	// Eine Datei nennt dasselbe Buch in beiden Längen: ein Titel, der zweite Datensatz ist
	// eine Dublette innerhalb der Datei.
	eingereiht, err := repo.SchreibeTitel(ctx, []Titel{
		{Titel: "Advanced Organic Chemistry", ISBN: "0306406152"},
		{Titel: "Advanced Organic Chemistry, Part A", ISBN: "9780306406157"},
	})
	if err != nil {
		t.Fatalf("Import mit beiden Längen: %v", err)
	}
	if anzahl, _ := titelZur("9780306406157"); anzahl != 1 || eingereiht != 1 {
		t.Errorf("beide Längen in einer Datei: %d Titel, %d Datensätze eingereiht, erwartet je 1", anzahl, eingereiht)
	}

	// Der Aufrufer behält seine Liste, wie er sie übergeben hat.
	datei := []Titel{{Titel: "Harry Potter 1", ISBN: "3551551677"}}
	if _, err := repo.SchreibeTitel(ctx, datei); err != nil {
		t.Fatal(err)
	}
	if datei[0].ISBN != "3551551677" {
		t.Errorf("die Liste des Aufrufers trägt danach %q, übergeben war 3551551677", datei[0].ISBN)
	}
}

// Das Fach eines importierten Titels kommt an: Kennt die Systematik es noch nicht, wird es in
// derselben Transaktion registriert, und der Titel trägt es.
func TestSchreibeTitel_FachWirdRegistriertUndEingetragen(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	const fach = "Importfach Astronomie"
	t.Cleanup(func() {
		for _, sql := range []string{
			`DELETE FROM buecher_titel WHERE subject = $1`,
			`DELETE FROM systematik_kategorien WHERE bezeichnung = $1`,
		} {
			if _, err := pool.Exec(context.Background(), sql, fach); err != nil {
				t.Errorf("aufräumen: %v", err)
			}
		}
	})

	if _, err := NewKatalogAbfragen(pool).SchreibeTitel(ctx, []Titel{
		{Titel: "Sterne und Planeten", Fach: fach},
		{Titel: "Ohne Fach"},
	}); err != nil {
		t.Fatalf("Import: %v", err)
	}

	var subject string
	if err := pool.QueryRow(ctx,
		`SELECT coalesce(subject, '') FROM buecher_titel WHERE titel = 'Sterne und Planeten'`).Scan(&subject); err != nil {
		t.Fatalf("Titel nach dem Import nicht lesbar: %v", err)
	}
	if subject != fach {
		t.Errorf("Fach am Titel %q, erwartet %q", subject, fach)
	}
	var registriert int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM systematik_kategorien WHERE bezeichnung = $1`, fach).Scan(&registriert); err != nil {
		t.Fatal(err)
	}
	if registriert != 1 {
		t.Errorf("%d Sachgruppen mit der Bezeichnung %q, erwartet 1", registriert, fach)
	}
}

// Nennt die Quelle keinen Jahrgang, bleibt er am neuen Titel unbekannt (NULL, Migration 162),
// und ein vorhandener Titel behält seine Spanne: Der Import überschreibt sie nicht mit nichts.
func TestSchreibeTitel_OhneJahrgangBleibtUnbekannt(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	repo := NewKatalogAbfragen(pool)
	const isbnNeu, isbnMitSpanne = "9780000162011", "9780000162028"
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM buecher_titel WHERE isbn IN ($1, $2)`, isbnNeu, isbnMitSpanne); err != nil {
			t.Errorf("aufräumen: %v", err)
		}
	})
	if _, err := pool.Exec(ctx, `
		INSERT INTO buecher_titel (titel, isbn, jahrgang_von, jahrgang_bis)
		VALUES ('Lesebuch 7 bis 9', $1, 7, 9)`, isbnMitSpanne); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}

	if _, err := repo.SchreibeTitel(ctx, []Titel{
		{Titel: "Roman ohne Jahrgang", ISBN: isbnNeu},
		{Titel: "Lesebuch 7 bis 9", ISBN: isbnMitSpanne},
	}); err != nil {
		t.Fatalf("Import: %v", err)
	}

	var unbekannt bool
	if err := pool.QueryRow(ctx,
		`SELECT jahrgang_von IS NULL AND jahrgang_bis IS NULL FROM buecher_titel WHERE isbn = $1`, isbnNeu).Scan(&unbekannt); err != nil {
		t.Fatal(err)
	}
	if !unbekannt {
		t.Error("der neue Titel ohne Jahrgang trägt eine Spanne, erwartet NULL und NULL")
	}
	var von, bis int
	if err := pool.QueryRow(ctx,
		`SELECT coalesce(jahrgang_von, 0), coalesce(jahrgang_bis, 0) FROM buecher_titel WHERE isbn = $1`, isbnMitSpanne).Scan(&von, &bis); err != nil {
		t.Fatal(err)
	}
	if von != 7 || bis != 9 {
		t.Errorf("der vorhandene Titel trägt nach dem Import %d bis %d, erwartet weiter 7 bis 9", von, bis)
	}
}

// Nennt die Quelle eine Spanne über mehrere Jahrgänge, steht sie als „von" und „bis" am Titel,
// am neuen wie am vorhandenen ohne Jahrgang. Mit einem einzigen Jahrgang fiele nicht auf, wenn
// die zwei Werte vertauscht ankämen.
func TestSchreibeTitel_SpanneKommtAlsVonUndBisAn(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	repo := NewKatalogAbfragen(pool)
	const isbnNeu, isbnVorhanden = "9780000163018", "9780000163025"
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM buecher_titel WHERE isbn IN ($1, $2)`, isbnNeu, isbnVorhanden); err != nil {
			t.Errorf("aufräumen: %v", err)
		}
	})
	if _, err := pool.Exec(ctx, `
		INSERT INTO buecher_titel (titel, isbn) VALUES ('Oberstufenband ohne Jahrgang', $1)`, isbnVorhanden); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}

	if _, err := repo.SchreibeTitel(ctx, []Titel{
		{Titel: "Natur und Technik 7 bis 9", ISBN: isbnNeu, IstLernmittel: true, JahrgangVon: 7, JahrgangBis: 9},
		{Titel: "Oberstufenband ohne Jahrgang", ISBN: isbnVorhanden, JahrgangVon: 11, JahrgangBis: 13},
	}); err != nil {
		t.Fatalf("Import: %v", err)
	}

	for isbn, soll := range map[string][2]int{isbnNeu: {7, 9}, isbnVorhanden: {11, 13}} {
		var von, bis int
		if err := pool.QueryRow(ctx,
			`SELECT coalesce(jahrgang_von, 0), coalesce(jahrgang_bis, 0) FROM buecher_titel WHERE isbn = $1`, isbn).Scan(&von, &bis); err != nil {
			t.Fatal(err)
		}
		if von != soll[0] || bis != soll[1] {
			t.Errorf("Titel %s trägt %d bis %d, erwartet %d bis %d", isbn, von, bis, soll[0], soll[1])
		}
	}
}

// Ein Reimport nimmt einem Lernmittel das Merkmal nicht und kann es setzen: Eine Quelle ohne die
// Angabe heißt „weiß nicht“, nicht „kein Lernmittel“. An dem Merkmal hängen LMF-Plan und Portal.
func TestSchreibeTitel_LernmittelBleibtUndKommtHinzu(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewKatalogAbfragen(pool)

	if _, err := repo.SchreibeTitel(ctx, []Titel{
		{Titel: "Lernmittel bleibt", ISBN: "9783150011", IstLernmittel: true},
		{Titel: "Lernmittel kommt", ISBN: "9783150012"},
	}); err != nil {
		t.Fatalf("Erstimport: %v", err)
	}
	if _, err := repo.SchreibeTitel(ctx, []Titel{
		{Titel: "Lernmittel bleibt", ISBN: "9783150011"},
		{Titel: "Lernmittel kommt", ISBN: "9783150012", IstLernmittel: true},
	}); err != nil {
		t.Fatalf("Reimport: %v", err)
	}
	for _, titel := range []string{"Lernmittel bleibt", "Lernmittel kommt"} {
		var lernmittel bool
		if err := pool.QueryRow(ctx, `SELECT ist_lernmittel FROM buecher_titel WHERE titel = $1`, titel).Scan(&lernmittel); err != nil {
			t.Fatalf("%s lesen: %v", titel, err)
		}
		if !lernmittel {
			t.Errorf("%s: kein Lernmittel nach dem Reimport", titel)
		}
	}
}
