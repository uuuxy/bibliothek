package altsoftware

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

// bestand baut einen kleinen Altbestand: n Titel mit je einem Exemplar.
func bestand(titel ...Titel) *Altbestand {
	ab := &Altbestand{
		Verlage:     map[string]string{"1": "Klett"},
		Medienarten: map[string]string{"1": "Buch"},
		Signaturen:  map[string]string{},
	}
	for _, t := range titel {
		ab.Titel = append(ab.Titel, t)
		ab.Exemplare = append(ab.Exemplare, Exemplar{
			ID: "E" + t.ID, Exemplarnummer: "10" + t.ID, Bibliotheksnummer: testBibliothek,
			TitelID: t.ID, Zugangsdatum: "05/03/07", Signatur: "Ea 1 / Xyz",
		})
		ab.Signaturen[t.ID] = "Ea 1 / Xyz"
	}
	return ab
}

func titel(id, name, isbn string) Titel {
	return Titel{ID: id, Haupttitel: name, ISBN: isbn, VerlagID: "1", MedienartID: "1", Erscheinungsjahr: 2007}
}

// testBibliothek ist die Bibliotheksnummer der Schule; sie geht in jeden Etikett-Barcode
// ein (siehe EtikettBarcode).
const testBibliothek = "123"

// etikett liefert den Barcode, den ein Scanner bei dieser Exemplarnummer lesen würde.
func etikett(t *testing.T, exemplarnummer string) string {
	t.Helper()
	bc, ok := EtikettBarcode(exemplarnummer, testBibliothek)
	if !ok {
		t.Fatalf("Testdaten: aus %q lässt sich kein Etikett bilden", exemplarnummer)
	}
	return bc
}

// Gültige ISBN-13 (Prüfziffer stimmt) — mit einer ungültigen liefe der Testfall an der
// Kollision vorbei, weil KlaereISBN sie vorher verwirft.
const (
	isbnA = "9783161484100"
	isbnB = "9780306406157"
)

// TestBestandUeberlebtEinzelnenZeilenfehler ist der Kern: ein kollidierender Datensatz in
// der Mitte darf die anderen nicht mitreißen — und die übrigen müssen committet sein.
//
// Der Fall, den das absichert: Postgres versetzt die Transaktion beim ersten Fehler in
// den Abbruchzustand (25P02); ohne Savepoint scheitert danach jedes Statement und der
// COMMIT wird zum ROLLBACK. Das Protokoll meldete dann brav „übersprungen" für Zeilen,
// die in Wahrheit alle verloren waren.
func TestBestandUeberlebtEinzelnenZeilenfehler(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Erster", ""), titel("2", "Kollidiert", ""), titel("3", "Dritter", ""))
	erzwingeZeilenfehler(t, pool, "buecher_titel", "titel", "Kollidiert")

	bericht, err := s.schreibeBestand(context.Background(), ab)
	if err != nil {
		t.Fatalf("ein Datensatzfehler darf den Lauf nicht abbrechen: %v", err)
	}

	if bericht.Titel != 2 || bericht.Uebersprungen != 1 {
		t.Errorf("2 übernommen / 1 übersprungen erwartet, gemeldet: %d / %d",
			bericht.Titel, bericht.Uebersprungen)
	}
	// Die Gegenprobe an der Datenbank: die Meldung oben ist wertlos, wenn der COMMIT nicht
	// durchkam. Genau das war der Zustand, den der Savepoint behebt.
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_titel`); n != 2 {
		t.Errorf("2 Titel müssen committet in der Datenbank stehen, gefunden: %d", n)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_titel WHERE titel = 'Kollidiert'`); n != 0 {
		t.Errorf("der kollidierende Titel darf nicht dastehen, gefunden: %d", n)
	}
	if !bericht.AbgleichOK {
		t.Error("der Abgleich mit der Datenbank muss stimmen")
	}
	if text := protokoll(); !strings.Contains(text, "FEHLER") || !strings.Contains(text, "23514") {
		t.Errorf("das Protokoll benennt die Ursache nicht:\n%s", text)
	}
}

// Ein Exemplar, dessen Titel nicht in der Tabelle Titel steht, kommt unter einem Platzhalter an: Das Buch
// steht im Regal, auch wenn die bisherige Bibliothekssoftware seinen Titel verloren hat.
func TestExemplarOhneTitelKommtUnterPlatzhalter(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Exemplare = append(ab.Exemplare, Exemplar{ID: "E99", Exemplarnummer: "990", Bibliotheksnummer: testBibliothek, TitelID: "77"})
	ab.Titel, ab.FehlendeTitel = ergaenzeFehlendeTitel(ab.Titel, ab.Exemplare)

	bericht, err := s.schreibeBestand(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	if bericht.QuellExemplare != 2 || bericht.FehlendeTitel != 1 || bericht.Exemplare != 2 || !bericht.AbgleichOK {
		t.Errorf("Quelle 2, fehlende Titel 1, geschrieben 2 erwartet, gemeldet: %+v", bericht)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_titel WHERE titel = '[ohne Titel, die bisherige Bibliothekssoftware 77]'`); n != 1 {
		t.Errorf("%d Titel mit Platzhalter, erwartet 1", n)
	}
	if text := protokoll(); !strings.Contains(text, "WARNUNG") || !strings.Contains(text, "Haupttitel ist leer") {
		t.Errorf("das Protokoll nennt den Platzhalter nicht:\n%s", text)
	}
}

// TestTitelKommtGanzOderGarNicht sichert die Wahl der atomaren Einheit ab: buecher_titel.stock
// trägt die Stückzahl. Ein Titel mit stock=3 und nur zwei Exemplaren wäre ein stiller
// Bestandsfehler, den niemand je bemerkt.
func TestTitelKommtGanzOderGarNicht(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := bestand(titel("7", "Dreibändiges Werk", ""))
	ab.Exemplare = append(ab.Exemplare,
		Exemplar{ID: "E7b", Exemplarnummer: "700", Bibliotheksnummer: testBibliothek, TitelID: "7"},
		Exemplar{ID: "E7c", Exemplarnummer: "701", Bibliotheksnummer: testBibliothek, TitelID: "7"})
	// Das zweite von drei Exemplaren scheitert — der Titel selbst steht dann schon.
	erzwingeZeilenfehler(t, pool, "buecher_exemplare", "barcode_id", etikett(t, "700"))

	bericht, err := s.schreibeBestand(context.Background(), ab)
	if err != nil {
		t.Fatalf("ein Exemplarfehler ist ein Datensatzfehler, kein Abbruch: %v", err)
	}
	if bericht.Titel != 0 || bericht.Exemplare != 0 || bericht.Uebersprungen != 1 {
		t.Errorf("der Titel muss vollständig zurückgenommen werden, gemeldet: %+v", bericht)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_titel`); n != 0 {
		t.Errorf("kein halb befüllter Titel erlaubt, gefunden: %d", n)
	}
}

// TestStockEntsprichtDenExemplaren: Die Stückzahl der Quelle muss vollständig als
// Exemplar-Zeilen ankommen; gezählt wird über buecher_exemplare, eine eigene Spalte für den
// Bestand gibt es nicht.
func TestStockEntsprichtDenExemplaren(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := bestand(titel("9", "Klassensatz", ""))
	for i := range 4 {
		ab.Exemplare = append(ab.Exemplare, Exemplar{
			ID:             "E9-" + string(rune('a'+i)),
			Exemplarnummer: strconv.Itoa(900 + i), Bibliotheksnummer: testBibliothek, TitelID: "9"})
	}

	if _, err := s.schreibeBestand(context.Background(), ab); err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	var exemplare int
	err := pool.QueryRow(context.Background(), `
		SELECT (SELECT count(*) FROM buecher_exemplare WHERE titel_id = bt.id)
		FROM buecher_titel bt`).Scan(&exemplare)
	if err != nil {
		t.Fatalf("Abfrage: %v", err)
	}
	if exemplare != 5 {
		t.Errorf("exemplare = %d, erwartet 5", exemplare)
	}
}

// TestDoppelteISBNKostetDieISBNNichtDasBuch: buecher_titel.isbn ist UNIQUE, und im
// Altbestand tragen viele Titel eine doppelt vergebene ISBN. Ohne Abwertung wären das
// verlorene Titel samt Exemplaren.
func TestDoppelteISBNKostetDieISBNNichtDasBuch(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Erstausgabe", isbnA), titel("2", "Nachdruck", isbnA))
	bericht, err := s.schreibeBestand(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	if bericht.Titel != 2 || bericht.Uebersprungen != 0 {
		t.Fatalf("beide Titel müssen ankommen, gemeldet: %+v", bericht)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_titel WHERE isbn IS NOT NULL`); n != 1 {
		t.Errorf("genau ein Titel darf die ISBN tragen, gefunden: %d", n)
	}
	if text := protokoll(); !strings.Contains(text, "WARNUNG") || !strings.Contains(text, "doppelte ISBN") {
		t.Errorf("die Abwertung muss als WARNUNG im Protokoll stehen:\n%s", text)
	}
}

// Die Erkennung der Dubletten steht im Arbeitsspeicher, und der Savepoint rollt sie nicht zurück.
// Ohne die Freigabe verlöre der nächste Titel seine ISBN an einen, der nicht in der Datenbank steht.
func TestISBNReservierungWirdBeiRuecknahmeFrei(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Kollidiert", isbnA), titel("2", "Kommt durch", isbnA))
	erzwingeZeilenfehler(t, pool, "buecher_titel", "titel", "Kollidiert")

	bericht, err := s.schreibeBestand(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	if bericht.Titel != 1 || bericht.Uebersprungen != 1 {
		t.Fatalf("1 übernommen / 1 übersprungen erwartet, gemeldet: %d / %d", bericht.Titel, bericht.Uebersprungen)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_titel WHERE titel = 'Kommt durch' AND isbn IS NOT NULL`); n != 1 {
		t.Errorf("Titel mit ISBN = %d, erwartet 1: Die Reservierung des zurückgenommenen Titels blieb stehen", n)
	}
}

// TestVorhandeneISBNKollidiertNicht: läuft der Import in eine Datenbank, in der schon
// Titel stehen, wäre eine dort vergebene ISBN sonst ein 23505
// — und der Titel aus der bisherigen Bibliothekssoftware ginge samt Exemplaren verloren.
func TestVorhandeneISBNKollidiertNicht(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	if _, err := pool.Exec(context.Background(),
		`INSERT INTO buecher_titel (titel, isbn) VALUES ('Aus dem Bestand', $1)`, isbnB); err != nil {
		t.Fatalf("Vorbedingung: %v", err)
	}

	bericht, err := s.schreibeBestand(context.Background(), bestand(titel("1", "Fassung aus der bisherigen Bibliothekssoftware", isbnB)))
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	if bericht.Titel != 1 || bericht.Uebersprungen != 0 {
		t.Errorf("der Titel muss ohne ISBN ankommen statt verloren zu gehen, gemeldet: %+v", bericht)
	}
	if n := zaehle(t, pool,
		`SELECT count(*) FROM buecher_titel WHERE titel = 'Fassung aus der bisherigen Bibliothekssoftware' AND isbn IS NULL`); n != 1 {
		t.Errorf("der Titel aus der bisherigen Bibliothekssoftware soll ohne ISBN dastehen, gefunden: %d", n)
	}
}

// TestBarcodeAusAltsoftwareBleibtErhalten: die Etiketten kleben schon auf den Büchern.
// Geschrieben werden muss der Wert, den der Scanner liest — der EAN-13 — und nicht die
// Exemplarnummer, die im Klartext danebensteht. Sonst wäre der ganze Bestand bis zur
// Neubeklebung nicht auffindbar.
func TestBarcodeAusAltsoftwareBleibtErhalten(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	if _, err := s.schreibeBestand(context.Background(), bestand(titel("1", "Ein Buch", ""))); err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	var barcode string
	if err := pool.QueryRow(context.Background(),
		`SELECT barcode_id FROM buecher_exemplare`).Scan(&barcode); err != nil {
		t.Fatalf("Abfrage: %v", err)
	}
	if erwartet := etikett(t, "101"); barcode != erwartet {
		t.Errorf("den Etikett-Barcode %q erwartet, gespeichert: %q", erwartet, barcode)
	}
}

// TestBarcodeNeuZiehtAusDerSequenz: die Alternative muss aus barcode_seq bedient werden —
// derselben Sequenz, aus der die laufende Anwendung ihre Barcodes zieht. Ein eigener
// Zähler im Werkzeug wäre am Tag nach dem Import eingeholt und kollidierte.
func TestBarcodeNeuZiehtAusDerSequenz(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, func(o *Optionen) { o.Barcodes = BarcodeNeu })

	if _, err := s.schreibeBestand(context.Background(), bestand(titel("1", "Ein Buch", ""))); err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	var barcode string
	if err := pool.QueryRow(context.Background(),
		`SELECT barcode_id FROM buecher_exemplare`).Scan(&barcode); err != nil {
		t.Fatalf("Abfrage: %v", err)
	}
	if !strings.HasPrefix(barcode, "B-") {
		t.Fatalf("B-XXXXX aus der Sequenz erwartet, gespeichert: %q", barcode)
	}
	// Und die eigentliche Zusicherung: die Anwendung darf danach keine belegte Nummer ziehen.
	naechste, err := repository.ZieheExemplarNummern(context.Background(), pool, 1)
	if err != nil {
		t.Fatalf("Sequenz: %v", err)
	}
	if naechste[0] == barcode {
		t.Error("die Sequenz gibt dieselbe Nummer erneut aus — sie wurde nicht mitgeführt")
	}
}

// TestBarcodeNeuSechsstellig: Über 99999 wächst die Nummer um eine Stelle, in derselben Form wie
// in der laufenden Anwendung (repository.ZieheExemplarNummern). Auf fünf Zeichen gekürzt,
// bekämen die Exemplare Nummern alter Bücher (B-10000, B-10001).
func TestBarcodeNeuSechsstellig(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	ctx := context.Background()
	s, _ := testSchreiber(t, pool, func(o *Optionen) { o.Barcodes = BarcodeNeu })
	var stand int64
	if err := pool.QueryRow(ctx, `SELECT setval('barcode_seq', GREATEST(last_value, 99998)) FROM barcode_seq`).
		Scan(&stand); err != nil {
		t.Fatalf("Sequenz an die Grenze stellen: %v", err)
	}

	namen := []string{"Erstes Buch", "Zweites Buch", "Drittes Buch"}
	if _, err := s.schreibeBestand(ctx, bestand(titel("1", namen[0], ""), titel("2", namen[1], ""), titel("3", namen[2], ""))); err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	for i, name := range namen {
		var nummer string
		if err := pool.QueryRow(ctx, `SELECT e.barcode_id FROM buecher_exemplare e
			JOIN buecher_titel t ON t.id = e.titel_id WHERE t.titel = $1`, name).Scan(&nummer); err != nil {
			t.Fatalf("Exemplar von %q: %v", name, err)
		}
		if want := fmt.Sprintf("B-%05d", stand+int64(i)+1); nummer != want {
			t.Errorf("%q trägt %s, erwartet %s", name, nummer, want)
		}
	}
}

// TestDoppelterBarcodeWeichtAus: 13 Exemplare des Altbestands teilen sich 5 Nummern.
// Der Titel darf daran nicht scheitern — bei einem Klassensatz wären das 354 Bücher
// wegen einer doppelten Nummer.
func TestDoppelterBarcodeWeichtAus(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Exemplare = append(ab.Exemplare,
		Exemplar{ID: "E1b", Exemplarnummer: "101", Bibliotheksnummer: testBibliothek,
			TitelID: "1"}) // dieselbe Nummer wie E1

	bericht, err := s.schreibeBestand(context.Background(), ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	if bericht.Exemplare != 2 || bericht.Uebersprungen != 0 {
		t.Errorf("beide Exemplare müssen ankommen, gemeldet: %+v", bericht)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_exemplare WHERE barcode_id ~ '^B-'`); n != 1 {
		t.Errorf("genau ein Exemplar bekommt eine Ersatznummer, gefunden: %d", n)
	}
	if text := protokoll(); !strings.Contains(text, "Barcode bereits vergeben") {
		t.Errorf("die Ersatzvergabe muss protokolliert werden:\n%s", text)
	}
}

// TestNeueNummerStehtInFehlendeEtiketten: Eine neu vergebene Nummer steht auf keinem
// Etikett am Buch. Als gedruckt vermerkt, fehlte das Exemplar in der Liste „Fehlende
// Etiketten", und am Scanner läse das Buch weiter die Nummer des anderen Exemplars.
// Gezählt wird mit der Bedingung, mit der die Liste selbst filtert.
func TestNeueNummerStehtInFehlendeEtiketten(t *testing.T) {
	// Auch der Test selbst holt die Datenbank: pgtest setzt am Ende des Tests zurück, der sie
	// geholt hat, nicht am Ende eines Untertests.
	pgTestPool(t)
	aufDerListe := `SELECT count(*) FROM buecher_exemplare e WHERE ` + repository.EtikettOffenBedingung

	t.Run("doppelte Nummer", func(t *testing.T) {
		pool := pgTestPool(t)
		leereAlles(t, pool)
		s, _ := testSchreiber(t, pool, nil)

		ab := bestand(titel("1", "Ein Buch", ""))
		ab.Exemplare = append(ab.Exemplare,
			Exemplar{ID: "E1b", Exemplarnummer: "101", Bibliotheksnummer: testBibliothek,
				TitelID: "1"}) // dieselbe Nummer wie E1
		if _, err := s.schreibeBestand(context.Background(), ab); err != nil {
			t.Fatalf("schreibeBestand: %v", err)
		}
		if n := zaehle(t, pool, aufDerListe); n != 1 {
			t.Errorf("genau ein Exemplar gehört in die Liste, dort stehen: %d", n)
		}
		if n := zaehle(t, pool, aufDerListe+` AND e.barcode_id ~ '^B-'`); n != 1 {
			t.Errorf("das Exemplar mit der neuen Nummer fehlt in der Liste")
		}
	})

	t.Run("alle Nummern neu", func(t *testing.T) {
		pool := pgTestPool(t)
		leereAlles(t, pool)
		s, _ := testSchreiber(t, pool, func(o *Optionen) { o.Barcodes = BarcodeNeu })

		ab := bestand(titel("1", "Ein Buch", ""), titel("2", "Noch ein Buch", ""))
		if _, err := s.schreibeBestand(context.Background(), ab); err != nil {
			t.Fatalf("schreibeBestand: %v", err)
		}
		if n := zaehle(t, pool, aufDerListe); n != 2 {
			t.Errorf("beide Exemplare gehören in die Liste, dort stehen: %d", n)
		}
	})
}

// TestSignaturLandetAmTitel: buecher_titel.signatur ist die Signatur, der die Exemplare ohne eigene
// folgen, und damit die Quelle des Bereichs einer Inventur, und der schneidet als Präfix am
// Leerzeichen. Steht dort nichts, findet keine Inventur ihr Regal.
func TestSignaturLandetAmTitel(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""))
	ab.Signaturen["1"] = "LMF Deu 7 / Bie"

	if _, err := s.schreibeBestand(context.Background(), ab); err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	var sig string
	if err := pool.QueryRow(context.Background(), `SELECT signatur FROM buecher_titel`).Scan(&sig); err != nil {
		t.Fatalf("Abfrage: %v", err)
	}
	if sig != "LMF Deu 7 / Bie" {
		t.Errorf("Signatur erwartet, gespeichert: %q", sig)
	}
	// Die Zusicherung, auf die es ankommt: das Regal findet sein Buch über das Präfix.
	if n := zaehle(t, pool,
		`SELECT count(*) FROM buecher_titel WHERE signatur = $1 OR signatur LIKE $1 || ' %'`,
		"LMF Deu 7"); n != 1 {
		t.Errorf("der Präfix-Scope 'LMF Deu 7' muss den Titel treffen, gefunden: %d", n)
	}
}

// TestEigeneSignaturKommtMit: die bisherige Bibliothekssoftware führt die Signatur am Exemplar. Der Titel bekommt die
// häufigste (signaturJeTitel), ein Exemplar mit einer anderen trägt sie als eigene, die übrigen
// folgen dem Titel. Eine überlange wird gekürzt, mit Vermerk im Protokoll.
func TestEigeneSignaturKommtMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	lang := strings.Repeat("Ü", 300)
	ab := bestand(titel("1", "Andorra", ""))
	ab.Exemplare = nil
	for _, e := range [][2]string{{"101", "Pa / Fri"}, {"102", "Pa / Fri"}, {"103", "KS 11 / Fri"}, {"104", lang}} {
		ab.Exemplare = append(ab.Exemplare, Exemplar{ID: "E" + e[0], Exemplarnummer: e[0],
			Bibliotheksnummer: testBibliothek, TitelID: "1", Zugangsdatum: "05/03/07", Signatur: e[1]})
	}
	ab.Signaturen, _ = signaturJeTitel(ab.Exemplare)

	bericht, err := s.schreibeBestand(ctx, ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	for nummer, want := range map[string]string{"101": "", "102": "", "103": "KS 11 / Fri", "104": strings.Repeat("Ü", 255)} {
		var got string
		if err := pool.QueryRow(ctx, `SELECT coalesce(signatur, '') FROM buecher_exemplare WHERE id = $1`,
			bericht.ExemplarIDs["E"+nummer]).Scan(&got); err != nil {
			t.Fatalf("Exemplar %s: %v", nummer, err)
		}
		if got != want {
			t.Errorf("Exemplar %s: eigene Signatur %q, erwartet %q", nummer, got, want)
		}
	}
	if log := protokoll(); !strings.Contains(log, "signatur war 300 Zeichen lang") {
		t.Errorf("die Kürzung fehlt im Protokoll:\n%s", log)
	}
}

// TestWiederholterLaufWirdAbgelehnt: es gibt keinen natürlichen Schlüssel, an dem Postgres
// einen zweiten Import erkennen könnte. Ohne diese Sperre stünde der Bestand danach
// doppelt in der Datenbank.
func TestWiederholterLaufWirdAbgelehnt(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)
	ctx := context.Background()

	if err := PruefeZielbestand(ctx, pool); err != nil {
		t.Fatalf("die leere Datenbank muss durchgehen: %v", err)
	}
	if _, err := s.schreibeBestand(ctx, bestand(titel("1", "Ein Buch", ""))); err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	err := PruefeZielbestand(ctx, pool)
	if err == nil {
		t.Fatal("nach einem Lauf muss der zweite abgelehnt werden")
	}
	if !strings.Contains(err.Error(), "früheren Import aus der bisherigen Bibliothekssoftware") {
		t.Errorf("die Meldung muss die Ursache benennen: %v", err)
	}
}

// erzwingeZeilenfehler lässt Postgres bei einem bestimmten Spaltenwert eine
// Integritätsverletzung werfen.
//
// Nötig, weil die Vorläufe des Schreibers (Barcodes, ISBN) genau die Kollisionen abfangen,
// die man sonst zum Provozieren nähme — sie kommen gar nicht erst bis zum INSERT. Was hier
// geprüft werden soll, liegt aber dahinter: dass ein Fehler mitten in der Transaktion nur
// diesen einen Datensatz kostet. SQLSTATE 23514 ist bewusst gewählt: Es ist ein
// Zeilenfehler im Sinne des Pakets uebernahme (istZeilenfehler), wie ihn jeder CHECK und jeder
// UNIQUE-Index liefert, den eine spätere Migration hinzufügen mag.
func erzwingeZeilenfehler(t *testing.T, pool *pgxpool.Pool, tabelle, spalte, wert string) {
	t.Helper()
	ctx := context.Background()
	name := "test_zeilenfehler_" + tabelle
	ddl := fmt.Sprintf(`
		CREATE OR REPLACE FUNCTION %[1]s() RETURNS trigger AS $$
		BEGIN
			IF NEW.%[2]s = %[3]s THEN
				RAISE EXCEPTION 'Testfehler auf %[2]s' USING ERRCODE = '23514';
			END IF;
			RETURN NEW;
		END; $$ LANGUAGE plpgsql;
		CREATE TRIGGER %[1]s BEFORE INSERT ON %[4]s
		FOR EACH ROW EXECUTE FUNCTION %[1]s();`,
		name, spalte, quoteLiteral(wert), tabelle)
	if _, err := pool.Exec(ctx, ddl); err != nil {
		t.Fatalf("Trigger anlegen: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, fmt.Sprintf( //nolint:errcheck // Testaufräumen
			`DROP TRIGGER IF EXISTS %[1]s ON %[2]s; DROP FUNCTION IF EXISTS %[1]s();`, name, tabelle))
	})
}

func quoteLiteral(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// TestEigentumsvermerkKommtMit: Ein bekannter Vermerk landet am Exemplar — als
// Eigentum, wo er eindeutig ist, und immer als Wortlaut. Ein unbekannter Vermerk
// kommt nicht mit und steht mit Exemplarnummer, aber ohne Wortlaut im Protokoll.
func TestEigentumsvermerkKommtMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Nathan der Weise", ""), titel("2", "Schulbuch", ""),
		titel("3", "Spende", ""), titel("4", "Privat", ""), titel("5", "Ohne", ""))
	ab.Signaturen["2"] = "LMF Deu 7 / Bie"
	ab.Vermerke = Vermerkzuordnung{"Musterkreis": mitteltopf.Schultraeger}
	for i, v := range []string{"land hessen", "Musterkreis", "Förderverein", "Erika Mustermann", "Bibliothek"} {
		ab.Exemplare[i].Eigentumsvermerk = v
		ab.Exemplare[i].Signatur = ab.Signaturen[ab.Exemplare[i].TitelID]
	}

	bericht, err := s.schreibeBestand(ctx, ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}

	// Das Eigentum, das die Regel des ganzen Programms daraus macht (ExemplarTopfSQL).
	topf := func(altsoftwareID string) (eigentum, vermerk, gilt string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `
			SELECT COALESCE(e.eigentum, ''), COALESCE(e.erweiterte_eigenschaften->>'altsoftware_eigentumsvermerk', ''),
			       `+repository.ExemplarTopfSQL+`
			FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id
			`+repository.ExemplarTopfJoin+`
			WHERE e.erweiterte_eigenschaften->>'altsoftware_id' = $1`, altsoftwareID).Scan(&eigentum, &vermerk, &gilt); err != nil {
			t.Fatalf("Exemplar %s lesen: %v", altsoftwareID, err)
		}
		return eigentum, vermerk, gilt
	}
	faelle := []struct{ id, eigentum, vermerk, gilt string }{
		// Keine LMF-Signatur — die Faustregel sagte Schulträger, die bisherige Bibliothekssoftware sagt Land.
		{"E1", mitteltopf.Land, "Land Hessen", mitteltopf.Land},
		// Ein Schulbuch, das die bisherige Bibliothekssoftware dem Schulträger zuschreibt.
		{"E2", mitteltopf.Schultraeger, "Musterkreis", mitteltopf.Schultraeger},
		// Der Förderverein ist eine Spende, die eigene Liste der Bücher.
		{"E3", mitteltopf.Spende, "Förderverein", mitteltopf.Spende},
		// Unbekannt: kein Wortlaut, Eigentum aus der Faustregel.
		{"E4", "", "", mitteltopf.Schultraeger},
		// Bekannt, ohne Zuordnung: Wortlaut ja, Eigentum aus der Faustregel.
		{"E5", "", "Bibliothek", mitteltopf.Schultraeger},
	}
	for _, f := range faelle {
		eigentum, vermerk, gilt := topf(f.id)
		if eigentum != f.eigentum || vermerk != f.vermerk || gilt != f.gilt {
			t.Errorf("%s: eigentum %q, Vermerk %q, gilt %q — erwartet %q, %q, %q",
				f.id, eigentum, vermerk, gilt, f.eigentum, f.vermerk, f.gilt)
		}
	}

	if bericht.EigentumLand != 1 || bericht.EigentumSchultraeger != 1 || bericht.EigentumSpende != 1 ||
		bericht.VermerkOhneZuordnung != 1 || bericht.VermerkUnbekannt != 1 {
		t.Errorf("Bericht: Land %d, Schulträger %d, Spende %d, ohne Zuordnung %d, unbekannt %d — erwartet je 1",
			bericht.EigentumLand, bericht.EigentumSchultraeger, bericht.EigentumSpende, bericht.VermerkOhneZuordnung, bericht.VermerkUnbekannt)
	}
	log := protokoll()
	if !strings.Contains(log, "104") || !strings.Contains(log, "Eigentumsvermerk") {
		t.Errorf("der unbekannte Vermerk fehlt mit Exemplarnummer 104 im Protokoll:\n%s", log)
	}
	if strings.Contains(log, "Mustermann") {
		t.Errorf("der Wortlaut eines unbekannten Vermerks steht im Protokoll:\n%s", log)
	}

	// Wer Eigentum setzt, nennt die Quelle: altsoftware, sonst keine.
	if n := zaehle(t, pool, `SELECT count(*) FROM buecher_exemplare
		WHERE (eigentum IS NOT NULL AND eigentum_quelle = 'altsoftware') OR (eigentum IS NULL AND eigentum_quelle IS NULL)`); n != 5 {
		t.Errorf("Quelle des Eigentums: %d von 5 Exemplaren stimmen", n)
	}

	// Die Datenbank hält das Vokabular (chk_exemplar_eigentum). Mit Quelle, damit allein diese
	// Bedingung greifen kann und nicht die Kopplung.
	_, err = pool.Exec(ctx, `UPDATE buecher_exemplare SET eigentum = 'stadt', eigentum_quelle = 'altsoftware'`)
	if err == nil || !strings.Contains(err.Error(), `"chk_exemplar_eigentum"`) {
		t.Errorf("UPDATE mit eigentum = 'stadt': Fehler = %v, erwartet die Abweisung durch chk_exemplar_eigentum", err)
	}
}

// TestStandortKommtMit: Der Standort landet am Exemplar — der eigene Sonderstandort, sonst
// der Vermerk am Titel. Ein Titel, den nur der Vermerk „LMF" kennzeichnet, kommt als
// Lernmittel an.
func TestStandortKommtMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Klassensatz", ""), titel("2", "Schulbuch ohne LMF-Signatur", ""),
		titel("3", "Ohne Standort", ""))
	// Titel 1 bekommt ein zweites Exemplar mit eigenem Sonderstandort.
	ab.Exemplare = append(ab.Exemplare, Exemplar{
		ID: "E1b", Exemplarnummer: "109", Bibliotheksnummer: testBibliothek, TitelID: "1",
		Zugangsdatum: "05/03/07", Signatur: "Ea 1 / Xyz", Sonderstandort: "Lehrerschrank",
	})
	ab.Standortvermerke = map[string][]string{
		"1": {"Bibliothek Klassensatz Regal 11"},
		"2": {"LMF/Bibliothek"},
	}

	bericht, err := s.schreibeBestand(ctx, ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}

	lies := func(altsoftwareID string) (standort string, lernmittel bool) {
		t.Helper()
		if err := pool.QueryRow(ctx, `
			SELECT COALESCE(e.standort, ''), t.ist_lernmittel
			FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id
			WHERE e.erweiterte_eigenschaften->>'altsoftware_id' = $1`, altsoftwareID).Scan(&standort, &lernmittel); err != nil {
			t.Fatalf("Exemplar %s lesen: %v", altsoftwareID, err)
		}
		return standort, lernmittel
	}
	faelle := []struct {
		id, standort string
		lernmittel   bool
	}{
		{"E1", "Bibliothek Klassensatz Regal 11", false},
		{"E1b", "Lehrerschrank", false},
		{"E2", "LMF/Bibliothek", true},
		{"E3", "", false},
	}
	for _, f := range faelle {
		if standort, lernmittel := lies(f.id); standort != f.standort || lernmittel != f.lernmittel {
			t.Errorf("%s: Standort %q, Lernmittel %v — erwartet %q, %v", f.id, standort, lernmittel, f.standort, f.lernmittel)
		}
	}
	if leer := zaehle(t, pool, `SELECT count(*) FROM buecher_exemplare WHERE standort = ''`); leer != 0 {
		t.Errorf("%d Exemplare tragen einen leeren Standort statt NULL", leer)
	}
	if bericht.StandortEigen != 1 || bericht.StandortVomTitel != 2 {
		t.Errorf("Bericht: eigen %d, vom Titel %d — erwartet 1 und 2", bericht.StandortEigen, bericht.StandortVomTitel)
	}
}

// TestUeberlangerStandortWirdGekuerzt: Vermerke mehrerer Zeilen können zusammen länger sein
// als die Spalte. Das Exemplar kommt trotzdem an, gekürzt und mit Vermerk im Protokoll.
func TestUeberlangerStandortWirdGekuerzt(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Langer Vermerk", ""))
	ab.Standortvermerke = map[string][]string{"1": {strings.Repeat("Regal ", 30), strings.Repeat("Schrank ", 20)}}

	bericht, err := s.schreibeBestand(ctx, ab)
	if err != nil {
		t.Fatalf("schreibeBestand: %v", err)
	}
	if bericht.Exemplare != 1 || bericht.Uebersprungen != 0 {
		t.Fatalf("geschrieben %d Exemplare, übersprungen %d — erwartet 1 und 0", bericht.Exemplare, bericht.Uebersprungen)
	}
	if laenge := zaehle(t, pool, `SELECT char_length(standort) FROM buecher_exemplare`); laenge != 255 {
		t.Errorf("Standort ist %d Zeichen lang, erwartet 255", laenge)
	}
	if log := protokoll(); !strings.Contains(log, "standort") || !strings.Contains(log, "gekürzt") {
		t.Errorf("die Kürzung fehlt im Protokoll:\n%s", log)
	}
}
