package repository

import (
	"context"
	"errors"
	"strings"
	"testing"

	"bibliothek/internal/db"
)

func sp(s string) *string { return &s }
func ip(i int) *int       { return &i }

// Die Regeln: „global" schließt jeden anderen Lauf aus, Signaturen mit gemeinsamem Präfix
// enthalten einander, vereinbare Filter überlappen, getrennte Bereiche nicht (sonst wären Läufe
// nebeneinander gesperrt). Was sich an den Feldern nicht entscheiden lässt (Signatur gegen
// Filter, eine unbekannte Art), geht an den Abgleich mit dem Bestand.
func TestInventurBereicheUeberlappen(t *testing.T) {
	faelle := []struct {
		name     string
		aType    string
		a        InventurBereich
		bType    string
		b        InventurBereich
		erwartet bereichUeberlappung
	}{
		{"global vs signatur", "global", InventurBereich{}, "signature", InventurBereich{Signatur: sp("BIB Deu")}, ueberlapptImmer},
		{"signatur vs global", "signature", InventurBereich{Signatur: sp("BIB Deu")}, "global", InventurBereich{}, ueberlapptImmer},
		{"global vs global", "global", InventurBereich{}, "global", InventurBereich{}, ueberlapptImmer},
		{"signatur präfix enthalten", "signature", InventurBereich{Signatur: sp("BIB")}, "signature", InventurBereich{Signatur: sp("BIB Deu")}, ueberlapptImmer},
		{"signatur präfix umgekehrt", "signature", InventurBereich{Signatur: sp("BIB Deu")}, "signature", InventurBereich{Signatur: sp("bib")}, ueberlapptImmer},
		{"signatur disjunkt", "signature", InventurBereich{Signatur: sp("BIB Deu")}, "signature", InventurBereich{Signatur: sp("BIB Mat")}, ueberlapptNie},
		{"signatur anders geschrieben", "signature", InventurBereich{Signatur: sp("BIB Deu")}, "signature", InventurBereich{Signatur: sp("bib deu")}, ueberlapptImmer},
		{"signatur nachbaradresse", "signature", InventurBereich{Signatur: sp("BIB Deu")}, "signature", InventurBereich{Signatur: sp("BIB DeuX")}, ueberlapptNie},
		{"signatur nachbaradresse umgekehrt", "signature", InventurBereich{Signatur: sp("SC")}, "signature", InventurBereich{Signatur: sp("S")}, ueberlapptNie},
		{"vorhandene signatur neben der längeren", "signature", InventurBereich{Signatur: sp("Eng"), Genau: true}, "signature", InventurBereich{Signatur: sp("Eng 3"), Genau: true}, ueberlapptNie},
		{"vorhandene signatur neben dem anfang der längeren", "signature", InventurBereich{Signatur: sp("Eng 3")}, "signature", InventurBereich{Signatur: sp("Eng"), Genau: true}, ueberlapptNie},
		{"vorhandene signatur neben ihrer aufschrift", "signature", InventurBereich{Signatur: sp("Eng"), Genau: true}, "signature", InventurBereich{Signatur: sp("eng / Bie")}, ueberlapptImmer},
		{"vorhandene signatur neben ihrer abgebrochenen aufschrift", "signature", InventurBereich{Signatur: sp("Eng"), Genau: true}, "signature", InventurBereich{Signatur: sp("Eng /")}, ueberlapptImmer},
		{"vorhandene signatur neben der abgebrochenen aufschrift der längeren", "signature", InventurBereich{Signatur: sp("Eng"), Genau: true}, "signature", InventurBereich{Signatur: sp("Eng 3 /")}, ueberlapptNie},
		{"zwei vorhandene signaturen, eine mit strich am ende", "signature", InventurBereich{Signatur: sp("Eng"), Genau: true}, "signature", InventurBereich{Signatur: sp("Eng /"), Genau: true}, ueberlapptNie},
		{"vorhandene signatur im anfang", "signature", InventurBereich{Signatur: sp("LMF Deu 7"), Genau: true}, "signature", InventurBereich{Signatur: sp("LMF")}, ueberlapptImmer},
		{"vorhandene signatur zweimal", "signature", InventurBereich{Signatur: sp("Eng"), Genau: true}, "signature", InventurBereich{Signatur: sp("ENG"), Genau: true}, ueberlapptImmer},
		{"filter gleiches fach alle klassen vs eine", "filter", InventurBereich{Fach: sp("Deutsch")}, "filter", InventurBereich{Fach: sp("Deutsch"), Jahrgang: ip(5)}, ueberlapptImmer},
		{"filter fach disjunkt", "filter", InventurBereich{Fach: sp("Deutsch")}, "filter", InventurBereich{Fach: sp("Mathe")}, ueberlapptNie},
		{"filter klasse disjunkt", "filter", InventurBereich{Jahrgang: ip(5)}, "filter", InventurBereich{Jahrgang: ip(6)}, ueberlapptNie},
		{"filter klasse-wildcard vs fach-wildcard", "filter", InventurBereich{Jahrgang: ip(5)}, "filter", InventurBereich{Fach: sp("Deutsch")}, ueberlapptImmer},
		{"signatur vs filter entscheidet der bestand", "signature", InventurBereich{Signatur: sp("BIB Deu")}, "filter", InventurBereich{Fach: sp("Deutsch")}, ueberlapptJeNachBestand},
		{"filter vs signatur entscheidet der bestand", "filter", InventurBereich{Fach: sp("Deutsch")}, "signature", InventurBereich{Signatur: sp("BIB Deu")}, ueberlapptJeNachBestand},
		{"unbekannter scope-typ fällt konservativ auf den bestand", "signature", InventurBereich{Signatur: sp("BIB Deu")}, "kuenftig", InventurBereich{}, ueberlapptJeNachBestand},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			if got := bestimmeUeberlappung(f.aType, f.a, f.bType, f.b); got != f.erwartet {
				t.Errorf("überlappt=%v, erwartet %v", got, f.erwartet)
			}
		})
	}
}

// Der Vergleich an den Feldern und das SQL des Scans ziehen dieselbe Grenze: Je Regaladresse steht ein
// Buch da, und zwei Läufe schließen einander genau dann aus, wenn ein Buch in beiden läge.
func TestInventurBereicheUeberlappen_WieDasRegal(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	adressen := []string{"S", "SC", "S 1", "SC 1", "BIB", "BIB Deu", "BIB DeuX", "BIB Deu 5", "BIBO"}
	for _, adresse := range adressen {
		legeSignaturMitExemplarenAn(t, pool, adresse, 1)
		legeSignaturMitExemplarenAn(t, pool, adresse+SignaturTrenner+"Abc", 1)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(ctx, tx)

	gemeinsame, abgebrochene := 0, 0
	var bereiche []InventurBereich
	for _, a := range adressen {
		// Vor dem Kürzel abgebrochen („S /“) ist die Eingabe keine Signatur, sondern ein Anfang.
		bereiche = append(bereiche, InventurBereich{Signatur: sp(a)}, InventurBereich{Signatur: sp(a), Genau: true},
			InventurBereich{Signatur: sp(a + " /")})
	}
	for _, a := range bereiche {
		for _, b := range bereiche {
			imRegal, err := hatGemeinsamenBestand(ctx, tx, a, b)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case !imRegal || *a.Signatur == *b.Signatur:
			case strings.HasSuffix(*a.Signatur, "/") || strings.HasSuffix(*b.Signatur, "/"):
				abgebrochene++
			case !a.Genau && !b.Genau:
				gemeinsame++
			}
			if got := bestimmeUeberlappung("signature", a, "signature", b) == ueberlapptImmer; got != imRegal {
				t.Errorf("%q (genau %v) und %q (genau %v): schließen einander aus = %v, gemeinsames Buch = %v",
					*a.Signatur, a.Genau, *b.Signatur, b.Genau, got, imRegal)
			}
		}
	}
	// „S" mit „S 1", „SC" mit „SC 1", „BIB" mit drei, „BIB Deu" mit „BIB Deu 5", je in beiden Richtungen.
	if gemeinsame != 12 {
		t.Errorf("%d Paare mit gemeinsamem Buch, erwartet 12: Der Vergleich prüft nichts mehr", gemeinsame)
	}
	// Je Adresse „S /" mit „S" (genau und als Anfang), dazu die sechs Anfänge, die eine längere Adresse
	// haben, je in beiden Richtungen.
	if abgebrochene != 48 {
		t.Errorf("%d Paare mit einer abgebrochenen Signatur, erwartet 48: Der Vergleich prüft nichts mehr", abgebrochene)
	}
}

// Am echten Postgres: Ein offener Lauf über den ganzen Bestand sperrt jeden weiteren Start
// (ErrInventurUeberlappt); zwei getrennte Signaturen laufen nebeneinander.
func TestInventurlaufUeberlappungWirdAbgewiesen(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)

	// Ein offener Lauf über den ganzen Bestand.
	if _, err := repo.LegeLaufAn(ctx, "global", InventurBereich{}, "Gesamtbestand", ""); err != nil {
		t.Fatalf("globale Session anlegen: %v", err)
	}

	// Signatur-Start muss jetzt an der Überlappung scheitern.
	sig := "BIB Deu"
	_, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &sig}, "Signatur BIB Deu", "")
	if !errors.Is(err, ErrInventurUeberlappt) {
		t.Fatalf("repo.LegeLaufAn(…) = %v, erwartet ErrInventurUeberlappt neben globaler Session", err)
	}

	// Den Lauf über den ganzen Bestand abschließen; die Zeile wird frei.
	if _, err := pool.Exec(ctx, `UPDATE inventur_sessions SET abgeschlossen_am = now() WHERE abgeschlossen_am IS NULL`); err != nil {
		t.Fatalf("globale Session schließen: %v", err)
	}

	// Zwei getrennte Signaturen sind nebeneinander offen.
	sigDeu, sigMat := "BIB Deu", "BIB Mat"
	if _, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &sigDeu}, "Signatur BIB Deu", ""); err != nil {
		t.Fatalf("Signatur Deu: %v", err)
	}
	if _, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &sigMat}, "Signatur BIB Mat", ""); err != nil {
		t.Fatalf("disjunkte Signatur Mat darf NICHT blockiert werden, war: %v", err)
	}

	// Aber "BIB" (Präfix von beiden) muss scheitern.
	sigBib := "BIB"
	_, err = repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &sigBib}, "Signatur BIB", "")
	if !errors.Is(err, ErrInventurUeberlappt) {
		t.Fatalf("Präfix-Signatur BIB muss überlappen, war: %v", err)
	}
}

// Am echten Postgres: Signatur gegen Filter wird am Bestand geprüft. Trägt ein Titel Signatur
// und Fach, umfassen beide Bereiche dieselben Exemplare; ein Scan landet aber nur in einem
// Lauf, und der Abschluss des anderen sonderte das Buch als Verlust aus. Ohne gemeinsamen
// Bestand bleiben beide Läufe nebeneinander erlaubt.
func TestInventurSignaturGegenFilterUeberlappungAmBestand(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)

	// Ein Titel, der in beiden Bereichen liegt: Signatur „BIB Deu" und Fach Deutsch.
	legeSignaturFachExemplarAn(t, pool, "BIB Deu 5 KRÜ", "Deutsch", 5, 6, "BC-KREUZ-1")

	sigDeu := "BIB Deu"
	if _, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &sigDeu}, "Signatur BIB Deu", ""); err != nil {
		t.Fatalf("Signatur-Session anlegen: %v", err)
	}

	// Der Filter „Deutsch" trifft denselben Titel und wird als Überlappung abgewiesen.
	deutsch := "Deutsch"
	_, err := repo.LegeLaufAn(ctx, "filter", InventurBereich{Fach: &deutsch}, "Fach Deutsch", "")
	if !errors.Is(err, ErrInventurUeberlappt) {
		t.Fatalf("LegeLaufAn(Fach Deutsch) = %v, erwartet ErrInventurUeberlappt", err)
	}

	// Auch der Jahrgang allein reicht: 5 liegt im Jahrgangsbereich 5–6.
	kl5 := 5
	_, err = repo.LegeLaufAn(ctx, "filter", InventurBereich{Jahrgang: &kl5}, "Klasse 5", "")
	if !errors.Is(err, ErrInventurUeberlappt) {
		t.Fatalf("LegeLaufAn(Jahrgang 5) = %v, erwartet ErrInventurUeberlappt", err)
	}

	// Getrennt: Kein Titel trägt Mathematik, beide Läufe sind erlaubt.
	mathe := "Mathematik"
	if _, err := repo.LegeLaufAn(ctx, "filter", InventurBereich{Fach: &mathe}, "Fach Mathematik", ""); err != nil {
		t.Fatalf("Filter Mathematik hat keinen gemeinsamen Bestand und darf NICHT blockiert werden, war: %v", err)
	}

	// Umgekehrte Richtung: Der Lauf mit Filter ist offen, der Start mit Signatur scheitert.
	resetInventurDaten(t, pool)
	legeSignaturFachExemplarAn(t, pool, "BIB Deu 5 KRÜ", "Deutsch", 5, 6, "BC-KREUZ-2")
	if _, err := repo.LegeLaufAn(ctx, "filter", InventurBereich{Fach: &deutsch}, "Fach Deutsch", ""); err != nil {
		t.Fatalf("Filter-Session anlegen: %v", err)
	}
	_, err = repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &sigDeu}, "Signatur BIB Deu", "")
	if !errors.Is(err, ErrInventurUeberlappt) {
		t.Fatalf("Signatur-Start neben Filter Deutsch muss überlappen, war: %v", err)
	}
}
