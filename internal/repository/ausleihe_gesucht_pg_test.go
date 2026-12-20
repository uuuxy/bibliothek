package repository

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"bibliothek/internal/db"
	"bibliothek/internal/testdaten"
)

// Ein gesuchtes Buch läuft weiter, wird aber auf keinem Weg gemahnt; das andere überfällige Buch
// desselben Schülers schon.
func TestMeldeGesucht_WirdNichtGemahnt(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	frist := time.Now().AddDate(0, 0, -20)
	schueler := legeSchuelerAn(t, pool, "GES-1", "Gina", "10R1")
	gesucht := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Gesuchtes Buch", frist)
	gemahnt := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Fälliges Buch", frist)
	if _, err := MeldeGesucht(ctx, pool, gesucht, legeBearbeiterAn(t, pool), "laut Schüler zurückgegeben"); err != nil {
		t.Fatalf("MeldeGesucht: %v", err)
	}
	mahn := NewMahnwesenAbfragen(pool)

	t.Run("Mahnliste", func(t *testing.T) {
		klassen, err := mahn.LadeUeberfaelligeNachKlasse(ctx, "10R1")
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, k := range klassen {
			for _, s := range k.Schueler {
				for _, m := range s.Medien {
					ids = append(ids, m.AusleiheID)
				}
			}
		}
		if !slices.Equal(ids, []string{gemahnt}) {
			t.Errorf("Ausleihen in der Mahnliste = %v, erwartet nur %s", ids, gemahnt)
		}
	})
	t.Run("Mahnbrief und Mahnstufe", func(t *testing.T) {
		tx := beginne(t, pool)
		defer db.Verwerfe(ctx, tx)
		briefe, err := mahn.LadeMahnbriefe(ctx, tx, []string{gesucht, gemahnt})
		if err != nil || len(briefe) != 1 || len(briefe[0].Buecher) != 1 || briefe[0].Buecher[0].Titel != "Fälliges Buch" {
			t.Errorf("LadeMahnbriefe = %+v, %v; erwartet einen Brief nur mit dem fälligen Buch", briefe, err)
		}
		if n, err := mahn.ErhoeheMahnstufe(ctx, tx, []string{gesucht, gemahnt}); err != nil || n != 1 {
			t.Errorf("ErhoeheMahnstufe = %d, %v; erwartet 1", n, err)
		}
	})
	t.Run("Bescheid", func(t *testing.T) {
		offen, err := NewBescheidAbfragen(pool).LadeUeberfaelligeAusleihen(ctx, schueler)
		if err != nil || len(offen) != 1 || offen[0].AusleiheID != gemahnt {
			t.Errorf("LadeUeberfaelligeAusleihen = %+v, %v; erwartet nur %s", offen, err, gemahnt)
		}
	})
	t.Run("Kennzahlen", func(t *testing.T) {
		k, err := LadeMahnKennzahlen(ctx, pool, "")
		if err != nil || k.Ueberfaellig != 1 || k.Laufend != 2 {
			t.Errorf("LadeMahnKennzahlen = %+v, %v; erwartet 1 überfällig von 2 laufenden", k, err)
		}
	})
	// Die Akte zeigt „Gesucht“ an der Zeile, an der das Buch gesucht wird, und nur dort.
	t.Run("Leserakte", func(t *testing.T) {
		ausleihen, err := NewLeserAbfragen(pool).LadeLaufendeAusleihen(ctx, schueler)
		if err != nil || len(ausleihen) != 2 {
			t.Fatalf("LadeLaufendeAusleihen = %+v, %v; erwartet zwei Ausleihen", ausleihen, err)
		}
		for _, a := range ausleihen {
			if gesuchtGemeldet := a.GesuchtSeit != nil; gesuchtGemeldet != (a.AusleiheID == gesucht) {
				t.Errorf("Ausleihe %q: gesucht_seit gesetzt = %v, erwartet %v", a.Titel, gesuchtGemeldet, a.AusleiheID == gesucht)
			}
		}
	})
	// Beide Kontoauszüge tragen den Tag der Suche an derselben Zeile und nur dort.
	nurGesucht := map[string]bool{"Gesuchtes Buch": true, "Fälliges Buch": false}
	t.Run("Kontoauszug", func(t *testing.T) {
		buecher, err := LadeKontoauszugBuecher(ctx, pool, uuid.MustParse(schueler))
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, b := range buecher {
			got[b.Titel] = b.GesuchtSeit != nil
		}
		if diff := cmp.Diff(nurGesucht, got); diff != "" {
			t.Errorf("gesucht auf dem Kontoauszug (-erwartet +bekommen):\n%s", diff)
		}
	})
	t.Run("Kontoauszug der Abgänger", func(t *testing.T) {
		ausleihen, err := LadeAbgaengerAusleihen(ctx, pool, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, a := range ausleihen {
			got[a.Titel] = a.GesuchtSeit != nil
		}
		if diff := cmp.Diff(nurGesucht, got); diff != "" {
			t.Errorf("gesucht auf dem Kontoauszug der Abgänger (-erwartet +bekommen):\n%s", diff)
		}
	})
	t.Run("Abgängerliste", func(t *testing.T) {
		zeilen, err := LadeAbgaengerMitOffenenAusleihen(ctx, pool)
		if err != nil || len(zeilen) != 1 || zeilen[0].OffeneAusleihen != 2 || zeilen[0].Ueberfaellig != 1 {
			t.Errorf("LadeAbgaengerMitOffenenAusleihen = %+v, %v; erwartet 2 offene, davon 1 überfällig", zeilen, err)
		}
	})
}

// Unter „Meldungen“ steht das gesuchte Buch an der Stelle seiner Meldung, mit Leser und Notiz,
// nur für Konten mit view_students und aus ihren Bereichen. Zurückgebucht ist es dort weg.
func TestMeldeGesucht_StehtUnterMeldungenBisZurRueckgabe(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	bearbeiter := legeBearbeiterAn(t, pool)
	schueler := legeSchuelerAn(t, pool, "GES-2", "Gina", "7a")
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Gesuchtes Buch", time.Now().AddDate(0, 0, 10))
	repo := NewAnliegenAbfragen(pool)
	if _, err := repo.LegeAn(ctx, NeuesAnliegen{Art: "wunsch", TitelText: "Neuer Wunsch", AngefordertVon: bearbeiter}); err != nil {
		t.Fatalf("Wunsch anlegen: %v", err)
	}
	if leser, err := MeldeGesucht(ctx, pool, ausleihe, bearbeiter, "  im Regal nicht gefunden  "); err != nil || leser != schueler {
		t.Fatalf("MeldeGesucht = %q, %v; erwartet %q", leser, err, schueler)
	}
	// Die Suche ist älter als der Wunsch: Sie steht vor ihm.
	if _, err := pool.Exec(ctx, `UPDATE ausleihen SET gesucht_seit = now() - interval '1 day' WHERE id = $1`, ausleihe); err != nil {
		t.Fatal(err)
	}

	alle, err := repo.LadeOffene(ctx, bearbeiter, true)
	if err != nil || len(alle) != 2 {
		t.Fatalf("LadeOffene = %+v, %v; erwartet die Suche und den Wunsch", alle, err)
	}
	gesucht := alle[0]
	if gesucht.ErstelltAm.IsZero() || gesucht.TitelID == "" {
		t.Errorf("Meldung ohne Tag oder Titel: %+v", gesucht)
	}
	gesucht.ErstelltAm, gesucht.TitelID = time.Time{}, ""
	var exemplar string
	if err := pool.QueryRow(ctx, `SELECT exemplar_id::text FROM ausleihen WHERE id = $1`, ausleihe).Scan(&exemplar); err != nil {
		t.Fatal(err)
	}
	want := Anliegen{
		ID: ausleihe, Art: "gesucht", TitelText: "Gesuchtes Buch", Klasse: "07A",
		Kommentar: "im Regal nicht gefunden", LeserID: schueler, LeserName: "Gina Test",
		LeserArt: "schueler", BarcodeID: "BC-Gesuchtes Buch", ExemplarID: exemplar,
	}
	if diff := cmp.Diff(want, gesucht); diff != "" {
		t.Errorf("Meldung des gesuchten Buchs (-erwartet +bekommen):\n%s", diff)
	}
	if ohne, err := repo.LadeOffene(ctx, bearbeiter, false); err != nil || len(ohne) != 1 || ohne[0].Art != "wunsch" {
		t.Errorf("LadeOffene ohne view_students = %+v, %v; erwartet nur den Wunsch", ohne, err)
	}

	zaehle := func(konto string, mitGesuchten bool) int {
		t.Helper()
		n, err := repo.ZaehleOffene(ctx, konto, mitGesuchten)
		if err != nil {
			t.Fatalf("ZaehleOffene: %v", err)
		}
		return n
	}
	if mit, ohne := zaehle(bearbeiter, true), zaehle(bearbeiter, false); mit != 2 || ohne != 1 {
		t.Errorf("ZaehleOffene mit und ohne Gesuchte = %d, %d; erwartet 2, 1", mit, ohne)
	}

	fremd := testdaten.LegeKontoAn(t, pool, "Nur", "Lernmittel", "lernmittel@example.org", "mitarbeiter", true)
	if _, err := pool.Exec(ctx, `UPDATE benutzer SET zustaendig = $2 WHERE id = $1`, fremd, []string{BereichLernmittel}); err != nil {
		t.Fatal(err)
	}
	if n := zaehle(fremd, true); n != 1 {
		t.Errorf("ZaehleOffene für ein Konto nur der Lernmittel = %d, erwartet 1: das Buch gehört zur Bücherei", n)
	}

	bucheRueckgabe(t, pool, ausleihe)
	if n := zaehle(bearbeiter, true); n != 1 {
		t.Errorf("ZaehleOffene nach der Rückgabe = %d, erwartet 1", n)
	}
	if danach, err := repo.LadeOffene(ctx, bearbeiter, true); err != nil || len(danach) != 1 || danach[0].Art != "wunsch" {
		t.Errorf("LadeOffene nach der Rückgabe = %+v, %v; erwartet nur den Wunsch", danach, err)
	}

	// Der andere Weg hinaus: Bleibt das Buch verschwunden, wird es als verloren gemeldet.
	verloren := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Verschwundenes Buch", time.Now().AddDate(0, 0, 10))
	if _, err := MeldeGesucht(ctx, pool, verloren, bearbeiter, "nicht gefunden"); err != nil {
		t.Fatal(err)
	}
	if n := zaehle(bearbeiter, true); n != 2 {
		t.Fatalf("ZaehleOffene mit der zweiten Suche = %d, erwartet 2", n)
	}
	if _, _, err := NewSchadensAbfragen(pool).Melde(ctx, verloren, bearbeiter, "Verloren", SchadensArtNichtZurueck, 500); err != nil {
		t.Fatalf("Verlust melden: %v", err)
	}
	if danach, err := repo.LadeOffene(ctx, bearbeiter, true); err != nil || len(danach) != 1 || danach[0].Art != "wunsch" {
		t.Errorf("LadeOffene nach der Verlustmeldung = %+v, %v; erwartet nur den Wunsch", danach, err)
	}
}

// Eine zweite Meldung ersetzt die Notiz und lässt den Tag stehen. Abgelehnt wird ohne Notiz, mit
// zu langer Notiz, für ein zurückgebuchtes Buch, ein Gerät und eine unbekannte Ausleihe.
func TestMeldeGesucht_ZweiteMeldungUndAblehnungen(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	bearbeiter := legeBearbeiterAn(t, pool)
	schueler := legeSchuelerAn(t, pool, "GES-3", "Gina", "7a")
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Gesuchtes Buch", time.Now().AddDate(0, 0, 10))
	lies := func() (seit time.Time, grund string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT gesucht_seit, gesucht_grund FROM ausleihen WHERE id = $1`, ausleihe).Scan(&seit, &grund); err != nil {
			t.Fatal(err)
		}
		return seit, grund
	}

	if _, err := MeldeGesucht(ctx, pool, ausleihe, bearbeiter, "erste Notiz"); err != nil {
		t.Fatal(err)
	}
	ersterTag, _ := lies()
	// 500 Zeichen sind erlaubt, auch wenn sie mehr Bytes brauchen.
	zweite := strings.Repeat("ä", gesuchtGrundMaxZeichen)
	if _, err := MeldeGesucht(ctx, pool, ausleihe, bearbeiter, zweite); err != nil {
		t.Fatalf("zweite Meldung mit %d Zeichen: %v", gesuchtGrundMaxZeichen, err)
	}
	if tag, grund := lies(); !tag.Equal(ersterTag) || grund != zweite {
		t.Errorf("nach der zweiten Meldung: seit %v, Notiz %d Zeichen; erwartet seit %v und die neue Notiz", tag, len([]rune(grund)), ersterTag)
	}

	zurueck := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Zurückgebuchtes Buch", time.Now())
	bucheRueckgabe(t, pool, zurueck)
	geraet, leser, _ := geraeteAufbau(t, pool, "gesucht")
	var geraeteAusleihe string
	if err := pool.QueryRow(ctx, `INSERT INTO ausleihen (geraet_id, schueler_id, rueckgabe_frist)
		VALUES ($1, $2, CURRENT_DATE + 14) RETURNING id::text`, geraet, leser).Scan(&geraeteAusleihe); err != nil {
		t.Fatal(err)
	}
	for _, fall := range []struct {
		name, ausleihe, grund string
		want                  error
	}{
		{"ohne Notiz", ausleihe, "   ", ErrGesuchtGrundUngueltig},
		{"zu lange Notiz", ausleihe, strings.Repeat("x", gesuchtGrundMaxZeichen+1), ErrGesuchtGrundUngueltig},
		{"zurückgebucht", zurueck, "Notiz", ErrAusleiheInzwischenZurueck},
		{"Gerät", geraeteAusleihe, "Notiz", ErrAusleiheOhneBuch},
		{"unbekannt", uuid.NewString(), "Notiz", ErrAusleiheWeg},
	} {
		if _, err := MeldeGesucht(ctx, pool, fall.ausleihe, bearbeiter, fall.grund); !errors.Is(err, fall.want) {
			t.Errorf("%s: MeldeGesucht = %v, erwartet %v", fall.name, err, fall.want)
		}
	}
	if _, grund := lies(); grund != zweite {
		t.Error("eine abgelehnte Meldung hat die Notiz geändert")
	}
	var gesuchteGeraete int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ausleihen WHERE gesucht_seit IS NOT NULL AND id <> $1`, ausleihe).Scan(&gesuchteGeraete); err != nil || gesuchteGeraete != 0 {
		t.Errorf("%d weitere Ausleihen als gesucht markiert, %v; erwartet keine", gesuchteGeraete, err)
	}
}

// Die Notiz kann vom Kind erzählen. Sie steht an der Ausleihe und im Protokoll, das wie Ausleihe
// und Rückgabe am Exemplar hängt, und geht auf allen Wegen mit dem Leser: beim Löschen, bei der
// Anonymisierung und mit der Frist der Lesehistorie.
func TestMeldeGesucht_NotizGehtMitDemLeser(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	bearbeiter := legeBearbeiterAn(t, pool)
	melde := func(barcode string) (schueler, ausleihe, exemplar string) {
		t.Helper()
		schueler = legeSchuelerAn(t, pool, barcode, "Gina", "7a")
		ausleihe = testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Buch "+barcode, time.Now())
		if _, err := MeldeGesucht(ctx, pool, ausleihe, bearbeiter, "sagt, sie habe es abgegeben"); err != nil {
			t.Fatal(err)
		}
		if err := pool.QueryRow(ctx, `SELECT exemplar_id::text FROM ausleihen WHERE id = $1`, ausleihe).Scan(&exemplar); err != nil {
			t.Fatal(err)
		}
		bucheRueckgabe(t, pool, ausleihe)
		return schueler, ausleihe, exemplar
	}
	// Was von Notiz und Leser an Ausleihe und Protokolleintrag übrig ist.
	spur := func(ausleihe, exemplar string) (notizAnDerAusleihe bool, eintrag string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `
			SELECT (SELECT gesucht_grund IS NOT NULL FROM ausleihen WHERE id = $1),
			       (SELECT string_agg(k, ',' ORDER BY k) FROM audit_log, jsonb_object_keys(details) k
			        WHERE tabelle = 'ausleihen' AND datensatz_id = $2::uuid AND kontext = 'Als gesucht gemeldet')`,
			ausleihe, exemplar).Scan(&notizAnDerAusleihe, &eintrag); err != nil {
			t.Fatal(err)
		}
		return notizAnDerAusleihe, eintrag
	}

	geloescht, ausleihe1, exemplar1 := melde("GES-4")
	if notiz, eintrag := spur(ausleihe1, exemplar1); !notiz || eintrag != "exemplar_id,grund,schueler_id" {
		t.Fatalf("vor dem Löschen: Notiz an der Ausleihe %v, Eintrag %q; erwartet beides mit Leser", notiz, eintrag)
	}
	if _, err := pool.Exec(ctx, `UPDATE leser SET deleted_at = now() WHERE id = $1`, geloescht); err != nil {
		t.Fatal(err)
	}
	if err := NewLeserAbfragen(pool).LoescheLeserEndgueltig(ctx, geloescht, bearbeiter); err != nil {
		t.Fatalf("LoescheLeserEndgueltig: %v", err)
	}
	if notiz, eintrag := spur(ausleihe1, exemplar1); notiz || eintrag != "exemplar_id" {
		t.Errorf("nach dem Löschen: Notiz an der Ausleihe %v, Eintrag %q; erwartet keine Notiz und nur das Exemplar", notiz, eintrag)
	}

	_, ausleihe2, exemplar2 := melde("GES-5")
	if _, err := pool.Exec(ctx, `UPDATE ausleihen SET ausgeliehen_am = now() - interval '430 days', rueckgabe_am = now() - interval '400 days' WHERE id = $1`, ausleihe2); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE audit_log SET timestamp = now() - interval '400 days' WHERE datensatz_id = $1::uuid`, exemplar2); err != nil {
		t.Fatal(err)
	}
	for _, land := range []bool{false, true} {
		if _, err := TrenneAusleihenVomLeser(ctx, pool, land, 90); err != nil {
			t.Fatal(err)
		}
		if _, err := TilgeLeserImAusleihProtokoll(ctx, pool, land, 90); err != nil {
			t.Fatal(err)
		}
	}
	if notiz, eintrag := spur(ausleihe2, exemplar2); notiz || eintrag != "exemplar_id" {
		t.Errorf("nach der Frist der Lesehistorie: Notiz an der Ausleihe %v, Eintrag %q; erwartet keine Notiz und nur das Exemplar", notiz, eintrag)
	}

	// Die Anonymisierung (Abgang aus der LUSD, Lauf der Nacht) fährt die Liste der Spuren: Die Notiz
	// der zurückgegebenen Ausleihe fällt, die einer offenen bleibt.
	anonym, ausleihe3, exemplar3 := melde("GES-6")
	offen := testdaten.LegeAusleiheMitFristAn(t, pool, anonym, "Noch gesucht", time.Now())
	if _, err := MeldeGesucht(ctx, pool, offen, bearbeiter, "sagt, sie habe es abgegeben"); err != nil {
		t.Fatal(err)
	}
	if err := TilgeSchuelerSpuren(ctx, pool, anonym, "Anonymisierung"); err != nil {
		t.Fatalf("TilgeSchuelerSpuren: %v", err)
	}
	if notiz, eintrag := spur(ausleihe3, exemplar3); notiz || eintrag != "exemplar_id" {
		t.Errorf("nach der Anonymisierung: Notiz an der Ausleihe %v, Eintrag %q; erwartet keine Notiz und nur das Exemplar", notiz, eintrag)
	}
	var offenMitNotiz bool
	if err := pool.QueryRow(ctx, `SELECT gesucht_grund IS NOT NULL FROM ausleihen WHERE id = $1`, offen).Scan(&offenMitNotiz); err != nil {
		t.Fatal(err)
	}
	if !offenMitNotiz {
		t.Error("die offene Ausleihe hat ihre Notiz bei der Anonymisierung verloren")
	}
}

// Die Auskunft nach Art. 15 nennt die Suche an der Ausleihe: Der Protokolleintrag fällt mit seiner
// eigenen Frist und kann vor der Notiz verschwinden.
func TestMeldeGesucht_AuskunftNenntDieSuche(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	schueler := legeSchuelerAn(t, pool, "GES-7", "Gina", "7a")
	ausleihe := testdaten.LegeAusleiheMitFristAn(t, pool, schueler, "Gesuchtes Buch", time.Now())
	if _, err := MeldeGesucht(ctx, pool, ausleihe, legeBearbeiterAn(t, pool), "sagt, sie habe es abgegeben"); err != nil {
		t.Fatal(err)
	}
	zeilen, err := LadeDSGVOAusleihen(ctx, pool, schueler)
	if err != nil {
		t.Fatal(err)
	}
	if len(zeilen) != 1 || zeilen[0].GesuchtSeit == nil || zeilen[0].GesuchtGrund == nil ||
		*zeilen[0].GesuchtGrund != "sagt, sie habe es abgegeben" {
		t.Fatalf("LadeDSGVOAusleihen = %+v, erwartet die eine Ausleihe mit Tag und Notiz der Suche", zeilen)
	}
}
