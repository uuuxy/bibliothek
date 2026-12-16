package altsoftware

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

func leser(id, nummer, klasse string, art LeserArt) Leser {
	return Leser{ID: id, Lesernummer: nummer, Vorname: "Vor" + id, Nachname: "Nach" + id,
		Klasse: klasse, Art: art}
}

// TestSonderkontenKommenMitIhrerArt: Praktikanten, Sekretariat, U-plus und die Sammelkonten
// der Fachbereiche sind keine Schüler, aber Leser mit Ausleihen, deren Bücher ohne sie als
// verfügbar gälten. Die Leserzeile
// trägt die Art; Sekretariat und U-plus bekommen ein Konto mit Platzhalter-Adresse wie eine
// Lehrkraft, Praktikum und Fachbereich keins (leserart.HatKonto).
func TestSonderkontenKommenMitIhrerArt(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := &Altbestand{Leser: []Leser{
		leser("1", "101", "07H1", ArtSchueler),
		leser("2", "102", "", ArtLehrkraft),
		leser("3", "103", "FB Bio", ArtFachbereich),
		leser("4", "104", "Praktikant", ArtPraktikum),
		leser("5", "105", "Ab", ArtAbgegangen),
		leser("6", "106", "Sekr.", ArtSekretariat),
		leser("7", "107", "U+", ArtUPlus),
	}}

	bericht, err := s.schreibePersonen(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if bericht.Schueler != 2 || bericht.Kollegium != 5 || bericht.Uebersprungen != 0 || !bericht.AbgleichOK {
		t.Errorf("2 Schüler / 5 im Kollegium / 0 ausgelassen erwartet, gemeldet: %+v", bericht)
	}
	for ausweis, soll := range map[string]struct {
		art   string
		konto int
	}{
		"102": {"lehrkraft", 1}, "103": {"fachbereich", 0}, "104": {"praktikum", 0},
		"106": {"sekretariat", 1}, "107": {"uplus", 1},
	} {
		if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE barcode_id = $1 AND art = $2`,
			ausweis, soll.art); n != 1 {
			t.Errorf("Ausweis %s: Leserzeilen mit der Art %q = %d, erwartet eine", ausweis, soll.art, n)
		}
		if n := zaehle(t, pool, `SELECT count(*) FROM benutzer b JOIN leser l ON l.id = b.leser_id
			WHERE l.barcode_id = $1 AND b.rolle = 'kollegium' AND b.email LIKE '%.invalid'`,
			ausweis); n != soll.konto {
			t.Errorf("Ausweis %s (%s): Konten mit Platzhalter-Adresse = %d, erwartet %d", ausweis, soll.art, n, soll.konto)
		}
	}
	if text := protokoll(); strings.Contains(text, "Gruppe aus der bisherigen Bibliothekssoftware") {
		t.Errorf("die Gruppe steht an der Leserzeile, nicht mehr im Protokoll:\n%s", text)
	}
}

// TestLeserOhneZuordnungSchreibtNiemanden: Eine Gruppe ohne Art hält den Lauf an, bevor die
// erste Person geschrieben ist — auch die zugeordneten nicht.
// Ein Lauf, der sie ausließe, verlöre ihre Ausleihen; einer, der erst die anderen schreibt,
// müsste nach dem Zuordnen auf eine neue Datenbank.
func TestLeserOhneZuordnungSchreibtNiemanden(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	unklar := leser("4", "104", "IMPORT", ArtUnbekannt)
	unklar.Gruppe, unklar.GruppeNr = "IMPORT", "123"
	ab := &Altbestand{Leser: []Leser{
		leser("1", "101", "07H1", ArtSchueler),
		leser("2", "102", "", ArtLehrkraft),
		unklar,
	}}

	_, err := s.schreibePersonen(context.Background(), ab)
	if err == nil || !strings.Contains(err.Error(), "Lesergruppe 123 „IMPORT“") {
		t.Fatalf("der Lauf muss mit der Gruppe anhalten, Fehler: %v", err)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM leser`) + zaehle(t, pool, `SELECT count(*) FROM benutzer`); n != 0 {
		t.Errorf("vor dem Halt darf niemand geschrieben sein, gefunden: %d Zeilen", n)
	}
}

// TestLehrkraftUndLiVBekommenIhrePersonenart: die bisherige Bibliothekssoftware führt Referendare in einer eigenen
// Gruppe. Sie kommen ins Kollegium mit der Personenart „liv" (Lehrkraft im
// Vorbereitungsdienst), Lehrkräfte mit „lehrkraft".
func TestLehrkraftUndLiVBekommenIhrePersonenart(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := &Altbestand{Leser: []Leser{
		leser("1", "31", "", ArtLehrkraft),
		leser("2", "32", "", ArtLiV),
	}}
	bericht, err := s.schreibePersonen(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if bericht.Kollegium != 2 || !bericht.AbgleichOK {
		t.Fatalf("beide gehören ins Kollegium, gemeldet: %+v", bericht)
	}
	// Ausweis und Art stehen an der Leserzeile des Kontos, nicht am Konto.
	if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE barcode_id = '31' AND art = 'lehrkraft'`); n != 1 {
		t.Errorf("die Lehrkraft soll als Art „lehrkraft“ geführt werden, gefunden: %d", n)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE barcode_id = '32' AND art = 'liv'`); n != 1 {
		t.Errorf("die LiV soll als Art „liv“ geführt werden, gefunden: %d", n)
	}
	// Und beide hängen an einem Konto — sonst könnten sie sich nie anmelden.
	if n := zaehle(t, pool, `SELECT count(*) FROM benutzer b JOIN leser l ON l.id = b.leser_id
		WHERE l.barcode_id IN ('31','32')`); n != 2 {
		t.Errorf("beide Konten müssen auf ihre Leserzeile zeigen, gefunden: %d", n)
	}
}

// TestAbgegangeneKommenAlsEhemalige: Wen die bisherige Bibliothekssoftware als abgegangen führt, der kommt an wie ein
// Ehemaliger aus dem LUSD-Abgleich (repository.SperreAbgaenger): gesperrt, die Uhr der Karenz
// gestempelt, das Jahr der Übernahme als Abgangsjahr, und als Klasse die der Ehemaligen statt des
// Gruppenkürzels „Ab". Sonst stünde er in der Akte als aktiv da und könnte an der Theke ausleihen.
// Eine Sperre aus der bisherigen Bibliothekssoftware behält ihren Grund, wie ein Grund von Hand im LUSD-Abgleich.
func TestAbgegangeneKommenAlsEhemalige(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	gesperrt := leser("6", "106", "Ab", ArtAbgegangen)
	gesperrt.Sperrgrund = "In der bisherigen Bibliothekssoftware gesperrt am 12.03.2024: Ausweis verloren"
	ab := &Altbestand{Leser: []Leser{leser("5", "105", "Ab", ArtAbgegangen), gesperrt}}
	if _, err := s.schreibePersonen(context.Background(), ab); err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}

	jahr := time.Now().In(schulzeit.Zone()).Year()
	for barcode, grund := range map[string]string{"105": repository.AbgaengerSperrgrund, "106": gesperrt.Sperrgrund} {
		var abgaenger, istGesperrt, uhr bool
		var klasse, istGrund string
		var abgang int
		if err := pool.QueryRow(context.Background(), `
			SELECT ist_abgaenger, ist_gesperrt, abgaenger_seit IS NOT NULL, klasse, coalesce(block_reason, ''), abgaenger_jahr
			FROM schueler WHERE barcode_id = $1`, barcode).Scan(&abgaenger, &istGesperrt, &uhr, &klasse, &istGrund, &abgang); err != nil {
			t.Fatalf("Leser %s: %v", barcode, err)
		}
		if !abgaenger || !istGesperrt || !uhr || klasse != repository.KlasseEhemalige || istGrund != grund || abgang != jahr {
			t.Errorf("Leser %s: ehemalig %v, gesperrt %v, Uhr %v, Klasse %q, Grund %q, Abgang %d; erwartet true, true, true, %q, %q, %d",
				barcode, abgaenger, istGesperrt, uhr, klasse, istGrund, abgang, repository.KlasseEhemalige, grund, jahr)
		}
	}
}

// TestSchuelerOhneJahrgangBekommtDenRueckfall: „Im Ausland" trägt die Klasse „AUS", aus der
// sich kein Abgangsjahr ablesen lässt. Solche Schüler bekommen samt Ausleihen das Jahr, das die
// Anwendung bei Handanlage und LUSD-Import für eine Klasse ohne Jahrgang einsetzt
// (repository.AbgangsjahrOhneKlasse), und die Warnung sagt, dass es ein Platzhalter ist.
func TestSchuelerOhneJahrgangBekommtDenRueckfall(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil) // Stichtag 04.08.2026

	ab := &Altbestand{Leser: []Leser{leser("1", "101", "AUS", ArtSchueler)}}
	bericht, err := s.schreibePersonen(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if bericht.Schueler != 1 || bericht.Uebersprungen != 0 {
		t.Fatalf("der Schüler muss ankommen, gemeldet: %+v", bericht)
	}
	var jahr int
	var klasse string
	var abgaenger bool
	if err := pool.QueryRow(context.Background(),
		`SELECT abgaenger_jahr, klasse, ist_abgaenger FROM schueler`).Scan(&jahr, &klasse, &abgaenger); err != nil {
		t.Fatalf("Abfrage: %v", err)
	}
	if soll := repository.AbgangsjahrOhneKlasse(time.Date(2026, 8, 4, 12, 0, 0, 0, time.UTC)); jahr != soll || soll != 2031 {
		t.Errorf("abgaenger_jahr = %d, erwartet %d (Rückfall der Anwendung, 2026 + 5)", jahr, soll)
	}
	if klasse != "AUS" || abgaenger {
		t.Errorf("klasse, ist_abgaenger = %q, %v, erwartet AUS, false", klasse, abgaenger)
	}
	if text := protokoll(); !strings.Contains(text, "Klasse „AUS“ nennt keinen Jahrgang, Abgangsjahr 2031") {
		t.Errorf("die Warnung muss Klasse und eingesetztes Jahr nennen:\n%s", text)
	}
}

// Das Abgangsjahr rechnet dieselbe Regel wie bei Handanlage und LUSD-Import, auch für die Einführungsphase
// und für Klassen ohne Zweig. Wer abgegangen ist, trägt das Jahr der Übernahme wie ein Abgang im
// LUSD-Abgleich, gleich welche Klasse.
func TestAbgangsjahrWieImProgramm(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil) // Stichtag 04.08.2026, Schuljahr 2026/27
	heute := time.Now().In(schulzeit.Zone()).Year()

	faelle := []struct {
		klasse string
		art    LeserArt
		want   int
	}{
		{"09H1", ArtSchueler, 2027}, {"07R2", ArtSchueler, 2030}, {"10G4", ArtSchueler, 2030}, {"05F1", ArtSchueler, 2035},
		{"13T5", ArtSchueler, 2027}, {"ET1", ArtSchueler, 2029}, {"ETX", ArtSchueler, 2029}, {"13", ArtSchueler, 2027}, {"8a", ArtSchueler, 2032},
		{"04NEU", ArtSchueler, 2036}, {"10H1", ArtSchueler, 2027}, {"IKL1", ArtSchueler, 2031},
		{"Ab", ArtAbgegangen, heute}, {"ET9abg", ArtAbgegangen, heute}, {"07R2", ArtAbgegangen, heute},
	}
	ab := &Altbestand{}
	for i, f := range faelle {
		ab.Leser = append(ab.Leser, leser(strconv.Itoa(i), strconv.Itoa(500+i), f.klasse, f.art))
	}
	if bericht, err := s.schreibePersonen(context.Background(), ab); err != nil || bericht.Schueler != len(faelle) {
		t.Fatalf("schreibePersonen: %v, %d Schüler, erwartet %d", err, bericht.Schueler, len(faelle))
	}
	for i, f := range faelle {
		var jahr int
		if err := pool.QueryRow(context.Background(), `SELECT abgaenger_jahr FROM leser WHERE barcode_id = $1`,
			strconv.Itoa(500+i)).Scan(&jahr); err != nil {
			t.Fatal(err)
		}
		if jahr != f.want {
			t.Errorf("Klasse %s (%v): Abgangsjahr %d, erwartet %d", f.klasse, f.art, jahr, f.want)
		}
		if f.art == ArtSchueler {
			if soll := repository.AbgaengerJahrAm(f.klasse, s.opt.Jetzt); jahr != soll {
				t.Errorf("Klasse %s: Abgangsjahr %d, das Programm rechnet %d", f.klasse, jahr, soll)
			}
		}
	}
	if n := strings.Count(protokoll(), "nennt keinen Jahrgang"); n != 1 {
		t.Errorf("%d Klassen ohne Jahrgang gemeldet, erwartet nur IKL1", n)
	}
}

// TestLehrkraftOhneMailBekommtUnzustellbarenPlatzhalter: benutzer.email ist NOT NULL
// UNIQUE, im Altbestand fehlt sie fast jeder Lehrkraft. Der Platzhalter muss auf
// eine nicht auflösbare Domäne zeigen — ein erfundener Wert unter der Schuldomäne ginge
// irgendwann an eine echte, fremde Person.
func TestLehrkraftOhneMailBekommtUnzustellbarenPlatzhalter(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := &Altbestand{Leser: []Leser{
		leser("2", "102", "", ArtLehrkraft),
		leser("3", "103", "", ArtLehrkraft),
	}}
	if _, err := s.schreibePersonen(context.Background(), ab); err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}

	rows, err := pool.Query(context.Background(), `SELECT email, aktiv FROM benutzer ORDER BY email`)
	if err != nil {
		t.Fatalf("Abfrage: %v", err)
	}
	defer rows.Close()
	var adressen []string
	for rows.Next() {
		var mail string
		var aktiv bool
		if err := rows.Scan(&mail, &aktiv); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		if !strings.HasSuffix(mail, ".invalid") {
			t.Errorf("der Platzhalter muss unzustellbar sein (.invalid), gefunden: %q", mail)
		}
		// aktiv=true ist nötig, damit die Omnibox den Ausweis findet — die Lehrer-Abfrage
		// filtert auf aktiv. Den Login sperrt die unzustellbare Adresse, nicht dieses Flag.
		if !aktiv {
			t.Errorf("Lehrkräfte müssen als Entleiher auffindbar sein (aktiv=true): %q", mail)
		}
		adressen = append(adressen, mail)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("Abfrage: %v", err)
	}
	if len(adressen) != 2 || adressen[0] == adressen[1] {
		t.Errorf("adressen = %v, erwartet zwei verschiedene Adressen", adressen)
	}
	if text := protokoll(); !strings.Contains(text, "keine E-Mail im Altbestand") {
		t.Errorf("der Platzhalter muss protokolliert werden:\n%s", text)
	}
}

// TestDoppelteAusweisnummerWeichtAus: schueler.barcode_id ist unter aktiven Zeilen
// eindeutig; im Altbestand teilen sich zwei Leser die Nummer 24. Ohne Ausweichen verlöre
// man eine Person samt ihren Ausleihen.
func TestDoppelteAusweisnummerWeichtAus(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := &Altbestand{Leser: []Leser{
		leser("1", "24", "07H1", ArtSchueler),
		leser("2", "24", "08R1", ArtSchueler),
	}}
	bericht, err := s.schreibePersonen(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if bericht.Schueler != 2 {
		t.Fatalf("beide Schüler müssen ankommen, gemeldet: %+v", bericht)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schueler WHERE barcode_id = 'A-2'`); n != 1 {
		t.Errorf("der zweite Schüler soll die Ersatznummer A-2 tragen, gefunden: %d", n)
	}
	if text := protokoll(); !strings.Contains(text, "Karte muss neu gedruckt werden") {
		t.Errorf("die Ersatzvergabe muss protokolliert werden — die Karte stimmt nicht mehr:\n%s", text)
	}
}

// TestErsatznummerKommtNieWieder: Die Ersatznummer A-<Kennung aus der bisherigen Bibliothekssoftware> erfindet der Lauf
// selbst — sie ist eine Vergabe im Nummernkreis des Generators. Sie
// darf keine Nummer sein, die schon einmal in der Leserdatei stand: nicht die eines Lesers
// im Papierkorb, nicht eine ausgeschiedene, und nicht dieselbe Zahl in anderer Schreibweise
// (A-01234 und A-1234) und keine Ersatzform eines Lesers im Papierkorb (A-1236-2). Deren Karte
// buchte sonst an der Theke auf die übernommene Person.
// Die Kennungen haben vier Stellen und wachsen mit jeder Anlage in der bisherigen Bibliothekssoftware; sie
// erreichen den Bereich, in dem der Generator seit A-10001 vergibt.
func TestErsatznummerKommtNieWieder(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	ctx := context.Background()
	for _, sql := range []string{
		`INSERT INTO leser (vorname, nachname, art, barcode_id, deleted_at)
		 VALUES ('Im', 'Papierkorb', 'lehrkraft', 'A-10002', now())`,
		`INSERT INTO leser (vorname, nachname, art, barcode_id) VALUES ('Ist', 'Geloescht', 'lehrkraft', 'A-10003')`,
		`DELETE FROM leser WHERE barcode_id = 'A-10003'`,
		`INSERT INTO leser (vorname, nachname, art, barcode_id) VALUES ('Mit', 'Nullen', 'lehrkraft', 'A-01234')`,
		`INSERT INTO leser (vorname, nachname, art, barcode_id) VALUES ('Traegt', 'A1236', 'lehrkraft', 'A-1236')`,
		`INSERT INTO leser (vorname, nachname, art, barcode_id, deleted_at)
		 VALUES ('Ersatzform', 'Papierkorb', 'lehrkraft', 'A-1236-2', now())`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	s, protokoll := testSchreiber(t, pool, nil)

	ab := &Altbestand{Leser: []Leser{
		leser("10002", "", "07H1", ArtSchueler),
		leser("10003", "", "07H1", ArtSchueler),
		leser("1234", "", "07H1", ArtSchueler),
		leser("1235", "", "07H1", ArtSchueler),
		leser("1236", "", "07H1", ArtSchueler),
	}}
	if _, err := s.schreibePersonen(ctx, ab); err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	for kennung, erwartet := range map[string]string{
		"10002": "A-10002-2", "10003": "A-10003-2", "1234": "A-1234-2", "1235": "A-1235",
		"1236": "A-1236-3",
	} {
		var ist string
		if err := pool.QueryRow(ctx, `SELECT coalesce(barcode_id, '') FROM leser WHERE lusd_id = $1`,
			"altsoftware:"+kennung).Scan(&ist); err != nil {
			t.Fatalf("Leser %s lesen: %v", kennung, err)
		}
		if ist != erwartet {
			t.Errorf("Leser aus der bisherigen Bibliothekssoftware %s trägt %q, erwartet %q", kennung, ist, erwartet)
		}
	}
	if text := protokoll(); !strings.Contains(text, "Karte muss neu gedruckt werden") {
		t.Errorf("die Ersatzvergabe muss protokolliert werden:\n%s", text)
	}
}

// TestFremdLeserNummerGewinnt: Der Ausweis liefert beim Scannen die Nummer seines Herstellers
// (ein Buchstabe und elf Ziffern, hier erfunden: „B12345678901"); die bisherige Bibliothekssoftware hält sie in FremdLeserNummer. Steht eine da, wird sie die
// Ausweisnummer, nicht die Lesernummer; sonst fände kein alter Ausweis seine Person.
func TestFremdLeserNummerGewinnt(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := &Altbestand{
		Leser: []Leser{
			leser("1", "24", "07H1", ArtSchueler),
			leser("2", "25", "07H1", ArtSchueler),
			leser("3", "26", "", ArtLehrkraft),
		},
		Ausweisnummern: map[string]string{"1": "B12345678901", "3": "B12345678902"},
	}
	if _, err := s.schreibePersonen(context.Background(), ab); err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schueler WHERE barcode_id = 'B12345678901'`); n != 1 {
		t.Errorf("die Herstellernummer muss der Ausweis des Schülers sein, gefunden: %d", n)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schueler WHERE barcode_id = '24'`); n != 0 {
		t.Errorf("neben einer Herstellernummer darf die Lesernummer nicht stehen, gefunden: %d", n)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schueler WHERE barcode_id = '25'`); n != 1 {
		t.Errorf("ohne Herstellernummer bleibt die Lesernummer der Ausweis, gefunden: %d", n)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE barcode_id = 'B12345678902' AND art = 'lehrkraft'`); n != 1 {
		t.Errorf("auch die Lehrkraft bekommt die Herstellernummer, gefunden: %d", n)
	}
	// Leser 2 hat keine Karte, obwohl die Schule Herstellerausweise nutzt: Ein Ausweis in
	// seiner Hand findet ihn nicht — das muss jemand erfahren, bevor er an der Theke steht.
	if text := protokoll(); !strings.Contains(text, "keine Karte in FremdLeserNummer") {
		t.Errorf("wer ohne Karte übernommen wird, muss im Protokoll stehen:\n%s", text)
	}
}

// TestAusweisnummerGleichBuchBarcodeWeichtAus: Lesernummern sind kleine Zahlen, und im Bestand
// tragen Tausende Bücher nackte Mediennummern. Die Theke löst eine
// Nummer ohne Vorsilbe zuerst als Buch auf (verarbeiteOhneVorsilbe) — ein Schüler mit derselben
// Nummer buchte beim Klick in der Namenssuche oder beim Scan seines neuen Ausweises das Buch.
// Eine Nummer, die schon ein Buch trägt, ist deshalb vergeben.
func TestAusweisnummerGleichBuchBarcodeWeichtAus(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	var titelID string
	if err := pool.QueryRow(ctx, `INSERT INTO buecher_titel (titel, autor, medientyp, ist_lernmittel)
		VALUES ('Kollisionsband', 'Prüfer', 'Buch', false) RETURNING id`).Scan(&titelID); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, einkaufspreis)
		VALUES ($1, '24', true, 10.00)`, titelID); err != nil {
		t.Fatalf("Exemplar anlegen: %v", err)
	}

	ab := &Altbestand{Leser: []Leser{leser("1", "24", "07H1", ArtSchueler)}}
	if _, err := s.schreibePersonen(ctx, ab); err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schueler WHERE barcode_id = '24'`); n != 0 {
		t.Errorf("die Buchnummer 24 darf kein Ausweis werden, gefunden: %d", n)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schueler WHERE barcode_id = 'A-1'`); n != 1 {
		t.Errorf("der Schüler soll die Ersatznummer A-1 tragen, gefunden: %d", n)
	}
	if text := protokoll(); !strings.Contains(text, "Barcode eines Buchs") {
		t.Errorf("die Kollision mit dem Buch muss protokolliert werden:\n%s", text)
	}
}

// TestErsatznummerWeichtVergebenerNummerAus: Die Ersatznummer „L-<Nummer aus der bisherigen Bibliothekssoftware>" kann schon
// vergeben sein, etwa von Hand an eine Lehrkraft. Die Datenbank wiese den Import dann ab;
// ausweichen soll er trotzdem.
func TestErsatznummerWeichtVergebenerNummerAus(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	// Zwei Anweisungen: Eine schreibende CTE sähe das äußere UPDATE nicht (die Zeile liegt
	// außerhalb seines Schnappschusses) und änderte still 0 Zeilen.
	var handLeserID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Hand', 'Vergeben', 'hand@schule.invalid', 'kollegium', true)
		RETURNING leser_id::text`).Scan(&handLeserID); err != nil {
		t.Fatalf("Lehrkraft anlegen: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`UPDATE leser SET barcode_id = 'A-2' WHERE id = $1`, handLeserID); err != nil {
		t.Fatalf("Ausweis der Lehrkraft eintragen: %v", err)
	}
	ab := &Altbestand{Leser: []Leser{
		leser("1", "24", "07H1", ArtSchueler),
		leser("2", "24", "08R1", ArtSchueler),
	}}
	bericht, err := s.schreibePersonen(ctx, ab)
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if bericht.Schueler != 2 {
		t.Fatalf("beide Schüler müssen ankommen, gemeldet: %+v", bericht)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schueler WHERE barcode_id = 'A-2'`); n != 0 {
		t.Errorf("A-2 trägt schon die Lehrkraft, kein Schüler darf sie bekommen, gefunden: %d", n)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schueler WHERE barcode_id = 'A-2-2'`); n != 1 {
		t.Errorf("der zweite Schüler soll auf A-2-2 ausweichen, gefunden: %d", n)
	}
	if text := protokoll(); !strings.Contains(text, "Ausweis A-2-2 vergeben") {
		t.Errorf("die ausgewichene Ersatznummer muss im Protokoll stehen:\n%s", text)
	}
}

// TestMehrereKartenWerdenProtokolliert: Hat ein Leser mehrere Karten hinterlegt, gilt die
// zuletzt angelegte (leseAusweisnummern) — mit einer älteren Karte findet die Theke niemanden.
// Das gehört ins Protokoll.
func TestMehrereKartenWerdenProtokolliert(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := &Altbestand{
		Leser:           []Leser{leser("1", "24", "07H1", ArtSchueler)},
		Ausweisnummern:  map[string]string{"1": "B97601826459"},
		AusweisMehrfach: []string{"1"},
	}
	if _, err := s.schreibePersonen(context.Background(), ab); err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if text := protokoll(); !strings.Contains(text, "mehrere Karten") {
		t.Errorf("mehrere hinterlegte Karten müssen protokolliert werden:\n%s", text)
	}
}

// TestGeburtsdatumLandetNichtInDerZukunft: die Jahrhundertgrenze bei zweistelligen Jahren
// liegt in Go fest auf 69. Wer vor 1969 geboren ist, landete dadurch in der Zukunft, und ein
// Geburtsdatum dort ist immer falsch.
func TestGeburtsdatumLandetNichtInDerZukunft(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	l := leser("1", "101", "07H1", ArtSchueler)
	l.Geburtsdatum = "03/17/63" // gemeint ist 1963, Go liest 2063
	if _, err := s.schreibePersonen(context.Background(), &Altbestand{Leser: []Leser{l}}); err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}

	var geboren time.Time
	if err := pool.QueryRow(context.Background(),
		`SELECT geburtsdatum FROM schueler`).Scan(&geboren); err != nil {
		t.Fatalf("Abfrage: %v", err)
	}
	if geboren.Year() != 1963 {
		t.Errorf("1963 erwartet, gespeichert: %d", geboren.Year())
	}
}

// TestAnschriftDerSchuelerKommtMit: Mahnung und Rechnung brauchen sie, und bis zum ersten
// LUSD-Import hat das Programm keine andere Quelle; für Ehemalige kommt auch danach keine. Die
// E-Mail kommt als die der Eltern, und eine Lehrkraft führt keine Anschrift: Trüge ihre Zeile eine,
// lehnte die Datenbank sie ab.
func TestAnschriftDerSchuelerKommtMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	mitAnschrift := func(l Leser) Leser {
		l.Strasse, l.PLZ, l.Ort, l.EMail = "Musterstr. 1a", "12345", "Musterdorf", l.ID+"@example.org"
		return l
	}
	bericht, err := s.schreibePersonen(context.Background(), &Altbestand{Leser: []Leser{
		mitAnschrift(leser("1", "101", "07H1", ArtSchueler)),
		mitAnschrift(leser("2", "102", "Ab", ArtAbgegangen)),
		leser("3", "103", "07H1", ArtSchueler),
		mitAnschrift(leser("4", "104", "", ArtLehrkraft)),
		mitAnschrift(leser("5", "105", "", ArtFachbereich)),
	}})
	if err != nil || bericht.Uebersprungen != 0 {
		t.Fatalf("schreibePersonen: %v, übersprungen %d", err, bericht.Uebersprungen)
	}
	for id, soll := range map[string]string{
		"1": "Musterstr. 1a|12345|Musterdorf||1@example.org", "2": "Musterstr. 1a|12345|Musterdorf||2@example.org", "3": "||||",
	} {
		var ist string
		if err := pool.QueryRow(context.Background(), `SELECT concat_ws('|', coalesce(strasse, ''), coalesce(plz, ''),
			coalesce(ort, ''), coalesce(hausnummer, ''), coalesce(eltern_email, '')) FROM leser WHERE lusd_id = 'altsoftware:' || $1`,
			id).Scan(&ist); err != nil {
			t.Fatalf("Schüler %s: %v", id, err)
		}
		if ist != soll {
			t.Errorf("Schüler %s: Straße, PLZ, Ort, Hausnummer, Eltern-E-Mail = %q, erwartet %q", id, ist, soll)
		}
	}
	// Ohne Anschrift steht NULL, nicht leerer Text: Die Maske und der LUSD-Import unterscheiden beides.
	if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE strasse = '' OR plz = '' OR ort = ''`); n != 0 {
		t.Errorf("%d Leser mit leerem Text statt NULL", n)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE art <> 'schueler' AND strasse IS NOT NULL`); n != 0 {
		t.Errorf("%d Leser aus dem Kollegium tragen eine Anschrift", n)
	}
}

// TestAnschriftPasstInDieSpalten: Eine überlange Angabe wird gekürzt und gemeldet, statt den Schüler
// samt seinen Ausleihen zu verlieren.
func TestAnschriftPasstInDieSpalten(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	l := leser("1", "101", "07H1", ArtSchueler)
	l.Strasse, l.PLZ, l.Ort = strings.Repeat("ä", 300), strings.Repeat("1", 25), strings.Repeat("ö", 300)
	if bericht, err := s.schreibePersonen(context.Background(), &Altbestand{Leser: []Leser{l}}); err != nil || bericht.Schueler != 1 {
		t.Fatalf("schreibePersonen: %v, Schüler %d, erwartet 1", err, bericht.Schueler)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE length(strasse) = 255 AND length(plz) = 20 AND length(ort) = 255`); n != 1 {
		t.Error("die Anschrift steht nicht gekürzt am Schüler")
	}
	for _, feld := range []string{"strasse", "plz", "ort"} {
		if !strings.Contains(protokoll(), feld+" war") {
			t.Errorf("das Protokoll nennt die Kürzung von %s nicht", feld)
		}
	}
}

// TestImportierteLehrkraftIstAmScannerAuffindbar schliesst den Kreis zwischen Import und
// Ausleihpfad: Die Theke sucht bei jedem Ausweis unter den Lesern. Landete
// die importierte Lehrkraft nur in der Kontentabelle, waere jeder gedruckte Lehrerausweis
// wertlos — und gemerkt haette man es erst an der Theke.
//
// Der Login bleibt trotzdem gesperrt: Ohne Kuerzel meldet sich das Konto ueber IMAP am
// Schul-Mailserver an, und die Platzhalter-Adresse gibt es dort nicht.
func TestImportierteLehrkraftIstAmScannerAuffindbar(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	l := leser("2", "B12345678902", "", ArtLehrkraft)
	if _, err := s.schreibePersonen(context.Background(), &Altbestand{Leser: []Leser{l}}); err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}

	// Genau die Abfrage, die die Omnibox stellt.
	lehrkraft, err := repository.NewLeserAbfragen(pool).
		FindeZuBarcode(context.Background(), "B12345678902")
	if err != nil {
		t.Fatalf("Ausweis-Abfrage: %v", err)
	}
	if lehrkraft == nil {
		t.Fatal("die importierte Lehrkraft ist ueber ihren Ausweis nicht auffindbar")
	}
	if lehrkraft.Nachname != "Nach2" {
		t.Errorf("falsche Lehrkraft geladen: %+v", lehrkraft)
	}
	if lehrkraft.Art != "lehrkraft" {
		t.Errorf("die Theke muss die Art am Treffer sehen, gelesen: %q", lehrkraft.Art)
	}
}

// TestSperreAusAltsoftwareKommtMit: Ein Schüler, den die bisherige Bibliothekssoftware sperrt, kommt gesperrt an, mit Datum und
// Begründung als Grund, über die Tür der Akte. Eine gesperrte Lehrkraft nicht, denn das Programm
// sperrt Kollegen nicht; das steht im Protokoll.
func TestSperreAusAltsoftwareKommtMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	gesperrt := leser("1", "24", "07H1", ArtSchueler)
	gesperrt.Sperrgrund = "In der bisherigen Bibliothekssoftware gesperrt am 12.03.2024: Ausweis verloren"
	kollege := leser("3", "26", "", ArtLehrkraft)
	kollege.Sperrgrund = "In der bisherigen Bibliothekssoftware gesperrt am 01.02.2023"
	ab := &Altbestand{Leser: []Leser{gesperrt, leser("2", "25", "07H1", ArtSchueler), kollege}}
	bericht, err := s.schreibePersonen(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE barcode_id = '24' AND is_manually_blocked
		AND block_reason = 'In der bisherigen Bibliothekssoftware gesperrt am 12.03.2024: Ausweis verloren'`); n != 1 {
		t.Errorf("der gesperrte Schüler muss mit Grund gesperrt ankommen, gefunden: %d", n)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE barcode_id IN ('25', '26')
		AND (coalesce(is_manually_blocked, false) OR ist_gesperrt)`); n != 0 {
		t.Errorf("der freie Schüler und die Lehrkraft dürfen nicht gesperrt sein, gefunden: %d", n)
	}
	if bericht.Gesperrt != 1 || bericht.SperreKollege != 1 {
		t.Errorf("Bericht: gesperrt %d, bei Kollegen %d; erwartet 1 und 1", bericht.Gesperrt, bericht.SperreKollege)
	}
	if text := protokoll(); !strings.Contains(text, "das Programm sperrt Kollegen nicht") {
		t.Errorf("die nicht übernommene Sperre der Lehrkraft muss im Protokoll stehen:\n%s", text)
	}
}

// Scheitert eine Person, nennt der Fehler ihre Kennung aus der bisherigen Bibliothekssoftware und nicht ihren Namen: Ein
// abgebrochener Lauf steht mit seinem Fehler im Log des Programms und in der Alarm-Mail.
func TestFehlertextDerPersonenOhneNamen(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ab := &Altbestand{Leser: []Leser{
		leser("4711", "201", "07H1", ArtSchueler), leser("4712", "202", "", ArtLehrkraft),
		leser("4713", "203", "", ArtPraktikum),
	}}
	erzwingeZeilenfehler(t, pool, "leser", "vorname", "Vor4711")
	erzwingeZeilenfehler(t, pool, "benutzer", "vorname", "Vor4712")
	bericht, err := s.schreibePersonen(context.Background(), ab)
	if err != nil || bericht.Uebersprungen != 2 {
		t.Fatalf("schreibePersonen = %d übersprungen, %v, erwartet 2", bericht.Uebersprungen, err)
	}
	text := protokoll()
	for _, erwartet := range []string{"beim Schüler 4711", "bei der Lehrkraft 4712"} {
		if !strings.Contains(text, erwartet) {
			t.Errorf("das Protokoll nennt %q nicht:\n%s", erwartet, text)
		}
	}
	for _, name := range []string{"Vor4711", "Nach4711", "Vor4712", "Nach4712"} {
		if strings.Contains(text, name) {
			t.Errorf("das Protokoll nennt den Namen %q:\n%s", name, text)
		}
	}
}
