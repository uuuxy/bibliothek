package altsoftware

import (
	"context"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// ausleihWelt legt einen kleinen Bestand mit Personen an und liefert die beiden Berichte,
// die schreibeAusleihen als Eingang braucht.
func ausleihWelt(t *testing.T, s *schreiber, ab *Altbestand) (BestandBericht, PersonenBericht) {
	t.Helper()
	ctx := context.Background()
	bestandBericht, err := s.schreibeBestand(ctx, ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	personenBericht, err := s.schreibePersonen(ctx, ab)
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	return bestandBericht, personenBericht
}

func ausleihe(id, exemplar, leserID string, tage int) Ausleihe {
	start := time.Date(2010, 9, 1, 8, 0, 0, 0, time.UTC)
	return Ausleihe{ID: id, ExemplarID: exemplar, LeserID: leserID,
		AusgeliehenAm: start.AddDate(0, 0, tage), Frist: start.AddDate(1, 0, tage)}
}

// TestAusleiheTrifftDieRichtigeSpalte: Die Ausleihe einer Lehrkraft kommt an ihrer eigenen
// Leserzeile an und bleibt als Dauerleihe gekennzeichnet, die eines Schülers als gewöhnliche
// Ausleihe.
func TestAusleiheTrifftDieRichtigeSpalte(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""), titel("2", "Noch eins", ""))
	ab.Leser = []Leser{
		leser("S1", "101", "07H1", ArtSchueler),
		leser("L1", "201", "", ArtLehrkraft),
	}
	ab.Ausleihen = []Ausleihe{
		ausleihe("A1", "E1", "S1", 0),
		ausleihe("A2", "E2", "L1", 1),
	}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)

	bericht, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht)
	if err != nil {
		t.Fatalf("schreibeAusleihen: %v", err)
	}
	if bericht.Geschrieben != 2 || !bericht.AbgleichOK {
		t.Fatalf("2 Ausleihen erwartet, gemeldet: %+v", bericht)
	}

	if n := zaehle(t, pool,
		`SELECT count(*) FROM ausleihen WHERE schueler_id IS NOT NULL AND NOT ist_handapparat`); n != 1 {
		t.Errorf("die Schülerausleihe muss an schueler_id hängen, gefunden: %d", n)
	}
	// Beide hängen an derselben Spalte; die Ausleihe einer Lehrkraft erkennt man an der Art des
	// Lesers, und sie bleibt als Dauerleihe gekennzeichnet (ist_handapparat).
	if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen a
		 JOIN leser l ON l.id = a.schueler_id
		WHERE l.art = 'lehrkraft' AND a.ist_handapparat`); n != 1 {
		t.Errorf("die Lehrerausleihe muss an der Leserzeile der Lehrkraft hängen und Dauerleihe sein, gefunden: %d", n)
	}
}

// TestHeuteFaelligIstNichtUeberfaellig: Ein Buch, das laut der bisherigen Bibliothekssoftware heute zurück soll, gehört erst morgen
// auf die Mahnliste. Und eine laufende Ausleihe ohne Verleihdatum bleibt bei ihrem Leser.
func TestHeuteFaelligIstNichtUeberfaellig(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, func(o *Optionen) { o.Jetzt = schulzeit.Jetzt() })

	ab := bestand(titel("1", "Ein Buch", ""), titel("2", "Noch eins", ""))
	ab.Leser = []Leser{leser("S1", "101", "07H1", ArtSchueler)}
	heute := schulzeit.Jetzt()
	faellig := ausleihe("A1", "E1", "S1", 0)
	faellig.Frist = time.Date(heute.Year(), heute.Month(), heute.Day(), 0, 0, 0, 0, time.UTC)
	ohneTag := ausleihe("A2", "E2", "S1", 0)
	ohneTag.AusgeliehenAm, ohneTag.Frist = time.Time{}, faellig.Frist.AddDate(0, 0, 1)
	ab.Ausleihen = []Ausleihe{faellig, ohneTag}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)
	bericht, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht)
	if err != nil {
		t.Fatalf("schreibeAusleihen: %v", err)
	}
	if bericht.Geschrieben != 2 || !bericht.AbgleichOK {
		t.Errorf("2 Ausleihen erwartet, gemeldet: %+v", bericht)
	}

	mahnliste, err := repository.NewMahnwesenAbfragen(pool).LadeUeberfaelligeNachKlasse(context.Background(), "")
	if err != nil {
		t.Fatalf("Mahnliste: %v", err)
	}
	if len(mahnliste) != 0 {
		t.Errorf("heute fällig steht schon auf der Mahnliste: %+v", mahnliste)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen
		WHERE (rueckgabe_frist AT TIME ZONE 'Europe/Berlin')::date = `+schulzeit.SQLHeute); n != 1 {
		t.Error("der Tag der Rückgabe hat sich verschoben")
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen WHERE ausgeliehen_am < '1900-01-01'`); n != 0 {
		t.Error("eine Ausleihe ohne Verleihdatum steht im Jahr 1")
	}
}

// TestLetzteMahnungKommtMit: Ohne das Datum stünde an einer gemahnten Ausleihe „nie gemahnt“, und
// wer nie gemahnt wurde, bleibt ohne Datum.
func TestLetzteMahnungKommtMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""), titel("2", "Noch eins", ""))
	ab.Leser = []Leser{leser("S1", "101", "07H1", ArtSchueler)}
	gemahnt := ausleihe("A1", "E1", "S1", 0)
	gemahnt.Mahnungen, gemahnt.LetzteMahnung = 1, time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC)
	ab.Ausleihen = []Ausleihe{gemahnt, ausleihe("A2", "E2", "S1", 1)}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)
	if _, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht); err != nil {
		t.Fatalf("schreibeAusleihen: %v", err)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen
		WHERE mahnstufe = 1 AND (letztes_mahndatum AT TIME ZONE 'UTC')::date = '2026-02-03'`); n != 1 {
		t.Error("die gemahnte Ausleihe trägt das Datum der letzten Mahnung nicht")
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen WHERE mahnstufe = 0 AND letztes_mahndatum IS NULL`); n != 1 {
		t.Error("die nie gemahnte Ausleihe trägt ein Mahndatum")
	}
}

// TestZweiteOffeneAusleiheEndetMitDerJuengeren: uniq_ausleihen_aktiv_exemplar lässt höchstens
// eine offene Ausleihe je Exemplar zu — ein Buch liegt nicht bei zwei Leuten. Ohne die
// Vorsortierung liefe die zweite Zeile in einen 23505 mitten im Batch.
func TestZweiteOffeneAusleiheEndetMitDerJuengeren(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Leser = []Leser{leser("S1", "101", "07H1", ArtSchueler), leser("S2", "102", "07H1", ArtSchueler)}
	ab.Ausleihen = []Ausleihe{
		ausleihe("ALT", "E1", "S1", 0),
		ausleihe("NEU", "E1", "S2", 30), // dieselbe Kopie, später ausgegeben
	}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)

	bericht, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht)
	if err != nil {
		t.Fatalf("die Doppelbelegung darf den Lauf nicht abbrechen: %v", err)
	}
	if bericht.Geschrieben != 2 || bericht.Doppelbelegung != 1 || !bericht.AbgleichOK {
		t.Errorf("2 geschrieben / 1 Doppelbelegung erwartet, gemeldet: %+v", bericht)
	}
	// Offen bleibt die jüngere; die ältere ist die Karteileiche.
	var schuelerBarcode string
	err = pool.QueryRow(context.Background(), `
		SELECT s.barcode_id FROM ausleihen a JOIN schueler s ON s.id = a.schueler_id WHERE a.rueckgabe_am IS NULL`).Scan(&schuelerBarcode)
	if err != nil {
		t.Fatalf("Abfrage: %v", err)
	}
	if schuelerBarcode != "102" {
		t.Errorf("die jüngere Ausleihe (Schüler 102) muss offen bleiben, gefunden: %s", schuelerBarcode)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen a JOIN ausleihen j ON j.ausgeliehen_am = a.rueckgabe_am AND j.rueckgabe_am IS NULL`); n != 1 {
		t.Errorf("%d Ausleihen enden, wo die offene beginnt; erwartet 1", n)
	}
	if text := protokoll(); !strings.Contains(text, "altsoftware_id=ALT") {
		t.Errorf("die beendete Ausleihe muss im Protokoll stehen:\n%s", text)
	}
}

// TestDoppelbelegungOhneVerleihdatum: Fehlt beiden offenen Ausleihen desselben Exemplars das
// Verleihdatum, beginnt die jüngere am Tag der Übernahme (verleihdatum), und die ältere endet dort.
// Endete sie am Nulldatum, fiele sie an check_return_date und wäre verloren.
func TestDoppelbelegungOhneVerleihdatum(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Leser = []Leser{leser("S1", "101", "07H1", ArtSchueler), leser("S2", "102", "07H1", ArtSchueler)}
	ohneDatum := func(a Ausleihe) Ausleihe {
		a.AusgeliehenAm = time.Time{}
		return a
	}
	ab.Ausleihen = []Ausleihe{ohneDatum(ausleihe("ALT", "E1", "S1", 0)), ohneDatum(ausleihe("NEU", "E1", "S2", 30))}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)

	bericht, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht)
	if err != nil {
		t.Fatalf("schreibeAusleihen: %v", err)
	}
	if bericht.Geschrieben != 2 || bericht.Doppelbelegung != 1 || bericht.Uebersprungen != 0 {
		t.Errorf("2 geschrieben / 1 Doppelbelegung / 0 übersprungen erwartet, gemeldet: %+v", bericht)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen WHERE rueckgabe_am IS NULL`); n != 1 {
		t.Errorf("%d offene Ausleihen, erwartet 1", n)
	}
}

// TestAusleiheOhneLeserWirdGemeldet: Eine Ausleihe, deren Entleiher nicht angekommen
// ist (an einem Schreibfehler gescheitert, oder in Leser gar nicht vorhanden). Sie blind zu
// schreiben scheiterte am Fremdschlüssel und risse den ganzen Lauf mit; sie
// stillschweigend zu verwerfen verschwiege, dass ein Buch verliehen war.
func TestAusleiheOhneLeserWirdGemeldet(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""), titel("2", "Noch eins", ""))
	ab.Leser = []Leser{leser("S1", "301", "07H1", ArtSchueler)}
	ab.Ausleihen = []Ausleihe{
		ausleihe("A1", "E1", "NIEMAND", 0),     // Entleiher steht nicht in Leser
		ausleihe("A2", "GIBTS NICHT", "S1", 1), // Exemplar unbekannt
	}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)

	bericht, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht)
	if err != nil {
		t.Fatalf("schreibeAusleihen: %v", err)
	}
	if bericht.Geschrieben != 0 || bericht.OhneLeser != 1 || bericht.OhneExemplar != 1 {
		t.Errorf("0 geschrieben, je 1 ohne Entleiher/Exemplar erwartet, gemeldet: %+v", bericht)
	}
	text := protokoll()
	for _, erwartet := range []string{"altsoftware_id=A1", "altsoftware_id=A2", "nicht übernommen"} {
		if !strings.Contains(text, erwartet) {
			t.Errorf("das Protokoll nennt %q nicht:\n%s", erwartet, text)
		}
	}
}

// TestAusleihenDesFachbereichsKommenAlsDauerleihe: Die Bücher, die ein Fachbereich in der bisherigen Bibliothekssoftware
// auf sein Sammelkonto gebucht hat, stehen in den Fachräumen. Ihre Ausleihen kommen mit —
// als Dauerleihe wie bei einer Lehrkraft (ist_handapparat), also ohne Mahnung, und an der
// Leserzeile, obwohl der Fachbereich kein Konto hat. Ein Schüler „Im Ausland" daneben behält
// die gewöhnliche Ausleihe.
func TestAusleihenDesFachbereichsKommenAlsDauerleihe(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""), titel("2", "Noch eins", ""))
	ab.Leser = []Leser{leser("FB", "301", "FB Bio", ArtFachbereich), leser("S1", "302", "AUS", ArtSchueler)}
	ab.Ausleihen = []Ausleihe{ausleihe("A1", "E1", "FB", 0), ausleihe("A2", "E2", "S1", 0)}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)

	bericht, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht)
	if err != nil {
		t.Fatalf("schreibeAusleihen: %v", err)
	}
	if bericht.Geschrieben != 2 || bericht.OhneLeser != 0 || !bericht.AbgleichOK {
		t.Fatalf("beide Ausleihen müssen ankommen, gemeldet: %+v", bericht)
	}
	for barcode, dauerleihe := range map[string]bool{"301": true, "302": false} {
		if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen a JOIN leser l ON l.id = a.schueler_id
			WHERE l.barcode_id = $1 AND a.ist_handapparat = $2 AND a.rueckgabe_am IS NULL`,
			barcode, dauerleihe); n != 1 {
			t.Errorf("Ausweis %s: offene Ausleihen mit ist_handapparat=%v = %d, erwartet eine", barcode, dauerleihe, n)
		}
	}
}

// TestRueckgabeVorAusgabeWirdVerworfen: check_return_date verlangt rueckgabe_am >=
// ausgeliehen_am. Ein Rückgabedatum davor ist ein Datenfehler in der bisherigen Bibliothekssoftware — die Zeile
// deswegen zu verlieren wäre unnötig.
func TestRueckgabeVorAusgabeWirdVerworfen(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Leser = []Leser{leser("S1", "101", "07H1", ArtSchueler)}
	a := ausleihe("A1", "E1", "S1", 0)
	a.Zurueckgegeben = true
	a.RueckgabeAm = a.AusgeliehenAm.AddDate(0, 0, -5)
	ab.Ausleihen = []Ausleihe{a}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)

	bericht, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht)
	if err != nil {
		t.Fatalf("schreibeAusleihen: %v", err)
	}
	if bericht.Geschrieben != 1 {
		t.Fatalf("die Ausleihe muss ankommen, gemeldet: %+v", bericht)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen WHERE rueckgabe_am IS NULL`); n != 1 {
		t.Errorf("das unmögliche Rückgabedatum muss verworfen sein, gefunden: %d offene", n)
	}
	if text := protokoll(); !strings.Contains(text, "vor dem Verleihdatum") {
		t.Errorf("die Verwerfung muss protokolliert werden:\n%s", text)
	}
}

// TestZurueckgegebeneAusleiheBelegtDasExemplarNicht: „zurückgegeben" ohne Rückgabedatum
// steht in dieser Anwendung für „läuft noch". Die Doppelbelegungsprüfung muss dieselbe
// Auslegung benutzen wie der INSERT — sonst schreibt sie zwei Zeilen, die der partielle
// Unique-Index anschließend nicht nebeneinander duldet.
func TestZurueckgegebeneAusleiheBelegtDasExemplarNicht(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Leser = []Leser{leser("S1", "101", "07H1", ArtSchueler), leser("S2", "102", "07H1", ArtSchueler)}

	alt := ausleihe("ALT", "E1", "S1", 0)
	alt.Zurueckgegeben = true
	alt.RueckgabeAm = alt.AusgeliehenAm.AddDate(0, 0, 10) // sauber zurückgegeben

	ab.Ausleihen = []Ausleihe{alt, ausleihe("NEU", "E1", "S2", 30)}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)

	bericht, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht)
	if err != nil {
		t.Fatalf("schreibeAusleihen: %v", err)
	}
	if bericht.Geschrieben != 2 || bericht.Doppelbelegung != 0 {
		t.Errorf("beide Ausleihen dürfen nebeneinander stehen, gemeldet: %+v", bericht)
	}
}
