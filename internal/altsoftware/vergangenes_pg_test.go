package altsoftware

import (
	"context"
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// probeExport ist ein kleiner Export mit je einem Fall von allem, was nicht mehr läuft oder kein Feld hat.
func probeExport(t *testing.T) fs.FS {
	t.Helper()
	return schreibeExport(t, probeDateien())
}

// probeDateien sind die Tabellen von probeExport.
func probeDateien() map[string]string {
	return map[string]string{
		dateiTitel: "Buchungsnummer,Haupttitel,ISBN,Bemerkung\n17,\"Ein Buch\",\"978-3-16-148410-0\",\n18,\"Dasselbe\",\"9783161484100\",\n",
		dateiExemplar: "Buchungsnummer,Titel,Exemplarnummer,Bibliotheksnummer,Status,Zugangsdatum,Lieferant,BestellungenMetaDataId,LetztLeser,Listenpreis,Zugriff_von,Bemerkung,AusleihText,Rückgabehinweis,LetztVerlVon,LetztVerlBis\n" +
			"1,17,101,123,1,\"05/03/07 00:00:00\",39,7,5,12.5,\"Fremde Kraft\",\"von Wanda\",\"von Wanda\",\"von Wanda\",\"05/01/24 00:00:00\",\"06/01/24 00:00:00\"\n" +
			"2,17,102,123,1,\"05/03/07 00:00:00\",40,7,0,,\n" +
			"3,18,103,123,1,\"05/03/07 00:00:00\",39,7,99,,,,,,\"03/01/15 00:00:00\",\"04/01/15 00:00:00\"\n" +
			"4,18,104,123,1,\"05/03/07 00:00:00\",40,0,0\n" +
			"5,18,999,123,1,\"05/03/08 00:00:00\",40,0,0\n",
		dateiLeser: "Buchungsnummer,Lesernummer,Vorname,Nachname,Lesergruppe,Adresse,PLZ,Ort,Geburtsdatum,Telefon,eMail,Geschlecht,Kennwort,Zugriff_von,SperrenBegründung,GesperrtAm,GesperrtVon\n" +
			"5,2001,\"Anna\",\"Probe\",30,\"Musterweg 1\",\"12345\",\"Musterstadt\",\"05/06/12 00:00:00\",\"06000 1\",\"anna@example.org\",1,\"geheim1\",\"Fremde Kraft\",\"Zettel\",,\n" +
			"6,2002,\"Lea\",\"Lehrkraft\",31,\"Lehrerweg 2\",\"54321\",\"Lehrstadt\",\"05/06/70 00:00:00\",\"06000 2\",\"keine Adresse\",2,\"geheim2\",,,,\n" +
			"7,2003,\"Gerd\",\"Gesperrt\",30,,,,,,,1,\"geheim3\",,\"Buch weg\",\"01/02/24 00:00:00\",\"Fremde Kraft\"\n" +
			"8,2004,,,0,,,,,,,0,,,,,\n" +
			"9,2005,\"Paul\",\"Praktikum\",32,,,,,,\"fach@example.org\",1,,,,,\n",
		dateiLeserUG: "Buchungsnummer,KurzBez,Untergruppe\n30,\"07H1\",\"Schüler\"\n31,\"Le\",\"Lehrer\"\n32,\"Pr\",\"Praktikant\"\n",
		dateiVerleih: "Buchungsnummer,Exemplar,Leser,Verleihdatum,Rückgabedatum,Zurückgegeben,Verlängerung,Mahnungen\n" +
			"900,1,5,\"09/01/24 00:00:00\",\"07/31/25 00:00:00\",0,2,0\n" +
			"901,4,5,\"10/01/24 00:00:00\",\"07/31/25 00:00:00\",0,0,0\n" +
			"902,4,6,\"11/01/24 00:00:00\",\"07/31/25 00:00:00\",0,0,0\n",
		dateiHistorie: "Buchungsnummer,Exemplar,Leser,Verleih,LeserAnzeige,Rueckgabedatum,Verleihdatum\n" +
			"1,1,5,801,\"Probe Anna 2001\",\"06/01/24 00:00:00\",\"05/01/24 00:00:00\"\n" +
			"2,2,6,802,\"Lehrkraft Lea 2002\",\"06/02/24 00:00:00\",\"05/02/24 00:00:00\"\n" +
			"3,2,99,803,\"Weg Wanda 1999\",\"03/02/24 00:00:00\",\"02/02/24 00:00:00\"\n" +
			"4,1,5,900,\"Probe Anna 2001\",,\"09/01/24 00:00:00\"\n" +
			"5,1,5,804,\"Probe Anna 2001\",,\"05/01/24 00:00:00\"\n",
		dateiAbgang: "Buchungsnummer,Exemplarnummer,Abgangsdatum,Loeschbegruendung,Systematik,Haupttitel,Eigentumsvermerk,Status,Zugangsdatum,Bemerkung\n" +
			"1,42,\"02/03/15 00:00:00\",\"Verlust\",\"LMF Deu 7\",\"Altes Buch\",,1,\"05/06/10 00:00:00\",\"Einband rot\"\n" +
			"2,43,\"02/04/15 00:00:00\",,\"Ea\",\"Sehr altes Buch\",\"Förderverein\",0,,\n" +
			"3,44,\"02/05/15 00:00:00\",\"falsch angelegt\",\"Ea\",\"Nie gekommen\",,3,,\n",
		dateiLieferant: "Buchungsnummer,Name\n39,\"Buchhandlung Muster\"\n40,\"Verlag direkt\"\n",
		dateiBestellungen: "Buchungsnummer,BestellDatum,LieferantenId,DirekterwerbOrderDocument\n" +
			"7,\"03/04/07 00:00:00\",39,\"<Bestellung bestellwert=\"\"19.5\"\"><Position isbn=\"\"978-3-16\"\" haupttitel=\"\"Ein Buch\"\" preis=\"\"9.75\"\" rabatt=\"\"12\"\" menge=\"\"2\"\">" +
			"<Exemplare><Ex en=\"\"999\"\"/><Ex en=\"\"101\"\"/></Exemplare></Position><Position haupttitel=\"\"\"\" menge=\"\"x\"\"><Exemplare><Ex en=\"\"103\"\"/></Exemplare></Position>" +
			"<Position haupttitel=\"\"Leer\"\" menge=\"\"0\"\"/></Bestellung>\"\n" +
			"8,,39,\n" +
			"9,\"03/05/07 00:00:00\",40,\"<Bestellung><Position haupttitel=\"\"Weg\"\" preis=\"\"4\"\" menge=\"\"3\"\"/></Bestellung>\"\n",
		dateiSchlagworte:          "Buchungsnummer,SuchWort\n11,\"Meer\"\n12,\"Wasser\"\n13,\"Ohne Titel\"\n",
		dateiSchlagZuord:          "Buchungsnummer,Titel,Schlagwort\n1,17,11\n2,18,12\n",
		dateiVerweiseSchlagworte:  "Buchungsnummer,Verweis\n1,\"Ozean\"\n2,\"Wasser\"\n3,\"Nirgendwo\"\n4,\"Gewässer\"\n5,\"" + strings.Repeat("Lang", 30) + "\"\n",
		dateiVerweisZuSchlagworte: "Buchungsnummer,Verweis,Wort\n1,1,11\n2,2,11\n3,4,13\n4,4,12\n5,4,11\n6,5,11\n",
		dateiInteressenkreise:     "Buchungsnummer,Interessenskreis\n",
		dateiIntZuMed:             "Buchungsnummer,Titel,Interessenskreis\n",
		"leser_akt.csv":           "Buchungsnummer,Leser,Jahr,Ausleihen\n1,5,2023,4\n2,5,2024,7\n3,99,2010,3\n",
		"verrechnung.csv":         "Buchungsnummer,Leser,Betrag,Text\n1,5,2.5,\"Ersatz Atlas\"\n2,99,4,\"Ersatz für Wanda\"\n",
		"mahnhistorie.csv":        "Buchungsnummer,Leser,Text\n1,99,\"Mahnung an Wanda\"\n",
		"protokoll.csv": "Buchungsnummer,Modul,Benutzer,Taetigkeit,Zugriff_von\n" +
			"1,VERLEIH,\"Fremde Kraft\",\"Verleih (Exemplar 1 an Leser 5)\",\"Fremde Kraft\"\n2,LESER,\"Fremde Kraft\",\"Änderung; LNr: 2001, BibNr: 123\",\n" +
			"3,VERLEIH,,\"Return (copy 1 from reader 2001)\",\n4,LESER,,\"Change; No.: 2001, BibNr: 123\",\n" +
			"5,LESER,,\"Reader no. Was changed; R-No:2001, BibNr: 123\",\n6,LESER,,\"Deletion; Del-No. 2001\",\n7,KATALOG,,\"Löschung; Nr.: 2001\",\n",
		"leseretkdaten.csv": "Buchungsnummer,Titel,Vorname,Nachname,Adresse,PLZ,Ort,TerminalNr,Abs1,Abs2\n" +
			"5,,\"Anna\",\"Vorher\",\"Altweg 3\",\"12345\",\"Musterstadt\",1,,\n99,,\"Wanda\",\"Weg\",\"Fortweg 4\",\"12345\",\"Wandadorf\",2,,\n",
		"beleg_exemplare.csv":       "Buchungsnummer,Exemplar,Beleg,Datum\n1,1,77,\"05/01/24 00:00:00\"\n",
		"registeredworkstation.csv": "Buchungsnummer,WinBenutzer,Computername,WorkstationKey\n1,\"fkraft\",\"THEKE\",\"schluessel\"\n",
		"stati.csv":                 "Buchungsnummer,Status,Text\n",
		dateiFremdLeserNummer:       "FremdNummer,Leser\n",
		dateiFremdBarcode:           "Buchungsnummer,Exemplarnummer\n\"B000777\",999\n",
	}
}

// probeUebernahme spielt probeExport vollständig ein.
func probeUebernahme(t *testing.T, pool *pgxpool.Pool) Bericht {
	t.Helper()
	return uebernimm(t, pool, probeExport(t))
}

// uebernimm spielt einen Export vollständig ein.
func uebernimm(t *testing.T, pool *pgxpool.Pool, export fs.FS) Bericht {
	t.Helper()
	ab, err := leseAltbestandMit(export, entscheidungen{})
	if err != nil {
		t.Fatalf("leseAltbestandMit: %v", err)
	}
	bericht, err := testLauf(t).FuehreAus(context.Background(), pool, ab)
	if err != nil || bericht.Abbruch != nil {
		t.Fatalf("FuehreAus: %v, Abbruch %v", err, bericht.Abbruch)
	}
	if !bericht.IstVollstaendig() {
		t.Errorf("der Lauf gilt als unvollständig: %+v", bericht)
	}
	return bericht
}

// texte liest je Zeile einen Text.
func texte(t *testing.T, pool *pgxpool.Pool, sql string) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), sql)
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	defer rows.Close()
	zeilen := []string{}
	for rows.Next() {
		var zeile string
		if err := rows.Scan(&zeile); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		zeilen = append(zeilen, zeile)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return zeilen
}

// Die früheren Ausleihen kommen zurückgegeben an, beim Kollegium als Dauerleihe und ohne Person, wo es den
// Leser nicht mehr gibt oder die Ausleihe nur am Exemplar steht. Von zwei offenen Ausleihen desselben Buchs endet die ältere mit der jüngeren.
func TestFruehereAusleihenKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	b := probeUebernahme(t, pool)

	a := b.Ausleihen
	if a.Geschrieben != 3 || a.Doppelbelegung != 1 || a.QuellFrueher != 4 || a.Frueher != 4 || a.FrueherOhneLeser != 2 || a.IstAusleihen != 7 {
		t.Errorf("Bericht der Ausleihen: %+v", a)
	}
	want := []string{
		"2015-03-01|2015-04-01|2015-04-01|-|f", "2024-02-02|2024-03-02|2024-03-02|-|f", "2024-05-01|2024-06-01|2024-06-01|2001|f",
		"2024-05-02|2024-06-02|2024-06-02|2002|t", "2024-09-01|2025-07-31|-|2001|f",
		"2024-10-01|2025-07-31|2024-11-01|2001|f", "2024-11-01|2025-07-31|-|2002|t",
	}
	got := texte(t, pool, `SELECT concat_ws('|', (a.ausgeliehen_am AT TIME ZONE 'UTC')::date, (a.rueckgabe_frist AT TIME ZONE 'UTC')::date,
		coalesce((a.rueckgabe_am AT TIME ZONE 'UTC')::date::text, '-'), coalesce(l.barcode_id, '-'), a.ist_handapparat)
		FROM ausleihen a LEFT JOIN leser l ON l.id = a.schueler_id ORDER BY a.ausgeliehen_am`)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Ausleihen (-erwartet +ist):\n%s", diff)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM ausleihen WHERE erfasst_am <> ausgeliehen_am`); n != 0 {
		t.Errorf("%d Ausleihen gelten als heute erfasst", n)
	}
}

// Eine frühere Ausleihe, deren Buch nicht angekommen ist, steht als FEHLER im Protokoll, und der Lauf gilt
// nicht als vollständig. Den Zahlen ist trotzdem zu trauen: Was als geschrieben gemeldet ist, steht da.
func TestFruehereAusleiheOhneExemplar(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	ab := bestand(titel("1", "Ein Buch", ""))
	am := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	ab.Frueher = []Ausleihe{
		{ID: "F1", ExemplarID: "E1", AusgeliehenAm: am, RueckgabeAm: am, Zurueckgegeben: true, Frueher: true},
		{ID: "F2", ExemplarID: "E77", AusgeliehenAm: am, RueckgabeAm: am, Zurueckgegeben: true, Frueher: true},
	}
	bestandBericht, personenBericht := ausleihWelt(t, s, ab)
	b, err := s.schreibeAusleihen(context.Background(), ab, bestandBericht, personenBericht)
	if err != nil {
		t.Fatalf("schreibeAusleihen: %v", err)
	}
	if b.QuellFrueher != 2 || b.Frueher != 1 || b.FrueherOhneLeser != 1 || !b.AbgleichOK {
		t.Errorf("Bericht = %d früher von %d, %d ohne Leser, Abgleich %t; erwartet 1 von 2, 1, true", b.Frueher, b.QuellFrueher, b.FrueherOhneLeser, b.AbgleichOK)
	}
	if n := s.prot.FehlerAnzahl(); n != 1 {
		t.Errorf("%d Fehler, erwartet 1: Der Lauf gälte sonst als vollständig", n)
	}
	if text := protokoll(); !strings.Contains(text, "FEHLER") || !strings.Contains(text, "E77") {
		t.Errorf("das Protokoll nennt das fehlende Exemplar nicht:\n%s", text)
	}
}

// Die ausgesonderten Bücher stehen in den Bestandsbüchern, mit der Nummer ihres Etiketts und dem Topf nach
// der Regel des Programms. Was nie eingetroffen ist, steht in keinem.
func TestAusgesonderteBuecherKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	b := probeUebernahme(t, pool)

	if a := b.Ausgesondert; a.Quell != 3 || a.Geschrieben != 2 || a.NieEingetroffen != 1 || a.OhneZugang != 1 || a.IstBuecher != 2 {
		t.Errorf("Bericht der ausgesonderten Bücher: %+v", a)
	}
	want := []string{
		etikett(t, "42") + "|Altes Buch|LMF Deu 7|2010-05-06|-|land|2015-02-03|VERLUST|t",
		etikett(t, "43") + "|Sehr altes Buch|Ea|-|spende|spende|2015-02-04|AUSSORTIERT|f",
	}
	got := texte(t, pool, `SELECT concat_ws('|', barcode, titel, signatur, coalesce(zugang_am::text, '-'), coalesce(topf_belegt, '-'), topf,
		(abgang_am AT TIME ZONE 'UTC')::date, grund, ist_lernmittel) FROM geloeschte_exemplare ORDER BY abgang_am`)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ausgesonderte Bücher (-erwartet +ist):\n%s", diff)
	}
}

// Führen die Exemplare verschiedene Bibliotheksnummern, weiß niemand, welche auf dem Etikett eines
// ausgesonderten Buchs stand; es behält seine Exemplarnummer.
func TestAusgesondertOhneEindeutigeBibliothek(t *testing.T) {
	ab := &Altbestand{Exemplare: []Exemplar{{Bibliotheksnummer: "123"}, {Bibliotheksnummer: "124"}}}
	var spalten ausgesondertspalten
	spalten.nimm(Ausgesondert{Exemplarnummer: "42"}, nil, ab.bibliotheksnummer())
	if spalten.nummern[0] != "42" {
		t.Errorf("Nummer = %s, erwartet 42", spalten.nummern[0])
	}
	if nummer := (&Altbestand{Exemplare: []Exemplar{{Bibliotheksnummer: "123"}, {Bibliotheksnummer: "123"}}}).bibliotheksnummer(); nummer != "123" {
		t.Errorf("bibliotheksnummer = %q, erwartet 123", nummer)
	}
}

// Die Bestellung steht in der Historie, ihre Exemplare hängen an ihr, und ein Exemplar, das im Dokument
// fehlt, bekommt seine Zeile. Auf eine Bestätigung wartet sie nicht.
func TestBestellungenKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	b := probeUebernahme(t, pool)

	if r := b.Bestellungen; r.Quell != 2 || r.Geschrieben != 2 || r.Positionen != 4 || r.Exemplare != 3 || r.Ist != 2 {
		t.Errorf("Bericht der Bestellungen: %+v", r)
	}
	kopf := texte(t, pool, `SELECT concat_ws('|', lieferant_name, lieferant_email, (bestelldatum AT TIME ZONE 'UTC')::date, gesamtbetrag,
		anzahl_exemplare, herkunft, bestaetigungs_token_hash IS NULL, mail_gescheitert_am IS NULL) FROM bestellungen_verlauf ORDER BY bestelldatum`)
	if diff := cmp.Diff([]string{"Buchhandlung Muster||2007-03-04|19.50|4|altsoftware|t|t",
		"Verlag direkt||2007-03-05|12.00|3|altsoftware|t|t"}, kopf); diff != "" {
		t.Errorf("Bestellung (-erwartet +ist):\n%s", diff)
	}
	zeilen := texte(t, pool, `SELECT concat_ws('|', p.titel_name, p.isbn, p.menge, p.einzelpreis, coalesce(t.titel, '-'))
		FROM bestellungen_positionen p LEFT JOIN buecher_titel t ON t.id = p.titel_id ORDER BY p.titel_name, p.menge`)
	if diff := cmp.Diff([]string{"Ein Buch||1|0.00|Ein Buch", "Ein Buch|978-3-16|2|8.58|Ein Buch", "Weg||3|4.00|-", "[ohne Titel]||1|0.00|Dasselbe"}, zeilen); diff != "" {
		t.Errorf("Positionen (-erwartet +ist):\n%s", diff)
	}
	exemplare := texte(t, pool, `SELECT concat_ws('|', erweiterte_eigenschaften->>'altsoftware_exemplarnr', bestellung_id IS NOT NULL,
		coalesce(erweiterte_eigenschaften->>'altsoftware_lieferant', '-')) FROM buecher_exemplare ORDER BY 1`)
	if diff := cmp.Diff([]string{"101|t|Buchhandlung Muster", "102|t|Verlag direkt", "103|t|Buchhandlung Muster", "104|f|Verlag direkt", "999|f|Verlag direkt"}, exemplare); diff != "" {
		t.Errorf("Exemplare (-erwartet +ist):\n%s", diff)
	}
}

// Ein Verweis entsteht, wo das Wort frei ist und ein Ziel an Titeln steht; von mehreren Zielen gilt das
// erste, das es gibt. Ein Wort, das selbst an Titeln steht, bleibt Schlagwort.
func TestVerweiseKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	b := probeUebernahme(t, pool)

	if s := b.Schlagworte; s.QuellVerweise != 5 || s.Verweise != 2 || s.VerweiseOffen != 3 {
		t.Errorf("Bericht der Verweise: %d Quelle, %d angelegt, %d offen; erwartet 5, 2, 3", s.QuellVerweise, s.Verweise, s.VerweiseOffen)
	}
	got := texte(t, pool, `SELECT s.wort || coalesce(' → ' || z.wort, '') FROM schlagworte s LEFT JOIN schlagworte z ON z.id = s.verweis_auf ORDER BY s.wort`)
	if diff := cmp.Diff([]string{"Gewässer → Wasser", "Meer", "Ozean → Meer", "Wasser"}, got); diff != "" {
		t.Errorf("Schlagworte (-erwartet +ist):\n%s", diff)
	}
}

// Was kein Feld hat, steht zeilengetreu in den Altdaten: an der Person, was an ihr hängt, alles andere in
// der Tabelle, und dort ohne jede Person.
func TestAltdatenKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	b := probeUebernahme(t, pool)

	teile := map[string]string{}
	for _, zeile := range texte(t, pool, `SELECT tabelle || ':' || teil || ':' || zeilen || E'\n' || inhalt FROM altdaten`) {
		kopf, inhalt, _ := strings.Cut(zeile, "\n")
		teile[kopf] = inhalt
	}
	for kopf, want := range map[string]string{
		"Exemplar:1:5": "Buchungsnummer,Titel,Exemplarnummer,Bibliotheksnummer,Status,Zugangsdatum,Lieferant,BestellungenMetaDataId,Listenpreis,LetztVerlVon,LetztVerlBis\n" +
			"1,17,101,123,1,05/03/07 00:00:00,39,7,12.5,05/01/24 00:00:00,06/01/24 00:00:00\n2,17,102,123,1,05/03/07 00:00:00,40,7,,,\n" +
			"3,18,103,123,1,05/03/07 00:00:00,39,7,,03/01/15 00:00:00,04/01/15 00:00:00\n4,18,104,123,1,05/03/07 00:00:00,40,0,,,\n" +
			"5,18,999,123,1,05/03/08 00:00:00,40,0,,,\n",
		"Verleih:1:3": "Buchungsnummer,Exemplar,Verleihdatum,Rückgabedatum,Zurückgegeben,Verlängerung,Mahnungen\n" +
			"900,1,09/01/24 00:00:00,07/31/25 00:00:00,0,2,0\n901,4,10/01/24 00:00:00,07/31/25 00:00:00,0,0,0\n" +
			"902,4,11/01/24 00:00:00,07/31/25 00:00:00,0,0,0\n",
		"Leser_Akt:1:1":    "Buchungsnummer,Jahr,Ausleihen\n3,2010,3\n",
		"Verrechnung:1:1":  "Buchungsnummer,Betrag\n2,4\n",
		"Mahnhistorie:1:1": "Buchungsnummer\n1\n",
		"Protokoll:1:7": "Buchungsnummer,Modul,Taetigkeit\n1,VERLEIH,Verleih (Exemplar 1 an Leser )\n2,LESER,\"Änderung; LNr: , BibNr: 123\"\n" +
			"3,VERLEIH,Return (copy 1 from reader )\n4,LESER,\"Change; No.: , BibNr: 123\"\n" +
			"5,LESER,\"Reader no. Was changed; R-No:, BibNr: 123\"\n6,LESER,Deletion; Del-No. \n7,KATALOG,Löschung; Nr.: 2001\n",
		"LeserEtkDaten:1:1":         "TerminalNr\n2\n",
		"Beleg_Exemplare:1:1":       "Buchungsnummer,Exemplar,Datum\n1,1,05/01/24 00:00:00\n",
		"RegisteredWorkstation:1:1": "Buchungsnummer,Computername\n1,THEKE\n",
	} {
		if diff := cmp.Diff(want, teile[kopf]); diff != "" {
			t.Errorf("Teil %s (-erwartet +ist):\n%s", kopf, diff)
		}
	}
	alles := strings.Join(texte(t, pool, `SELECT inhalt FROM altdaten`), "\n")
	for _, person := range []string{"Anna", "Probe", "Lehrkraft", "Wanda", "Musterweg", "Altweg", "Fortweg", "Wandadorf", "Vorher", "fach@", "geheim", "Fremde Kraft", "fkraft", "schluessel", "Gerd"} {
		if strings.Contains(alles, person) {
			t.Errorf("die Tabelle altdaten nennt %q", person)
		}
	}
	for tabelle := range teile {
		if strings.HasPrefix(tabelle, "Leser:") || strings.HasPrefix(tabelle, "Stati:") || strings.HasPrefix(tabelle, "Fremd") {
			t.Errorf("Teil %s: Die Leser stehen an ihrer Zeile, eine leere Tabelle hat keinen Teil, und eine verknüpfte steht schon an den Zeilen", tabelle)
		}
	}

	var anna, lea, gerd, paul []map[string][]map[string]string
	for nummer, ziel := range map[string]*[]map[string][]map[string]string{"2001": &anna, "2002": &lea, "2003": &gerd, "2005": &paul} {
		var roh []byte
		if err := pool.QueryRow(context.Background(), `SELECT altdaten FROM leser WHERE barcode_id = $1`, nummer).Scan(&roh); err != nil {
			t.Fatalf("Leser %s: %v", nummer, err)
		}
		if err := json.Unmarshal(roh, ziel); err != nil {
			t.Fatalf("Leser %s: %v", nummer, err)
		}
	}
	// Was ein Feld hat, steht nicht noch einmal da: beim Schüler Anschrift und E-Mail, beim Gesperrten der
	// Grund. Im Kollegium hat die Anschrift keins, und eine E-Mail, die keine ist, auch nicht.
	if diff := cmp.Diff([]map[string][]map[string]string{{
		"Leser":         {{"Buchungsnummer": "5", "Lesernummer": "2001", "Lesergruppe": "30", "Geschlecht": "1", "SperrenBegründung": "Zettel"}},
		"LeserEtkDaten": {{"Vorname": "Anna", "Nachname": "Vorher", "Adresse": "Altweg 3", "PLZ": "12345", "Ort": "Musterstadt", "TerminalNr": "1"}},
		"Leser_Akt": {{"Buchungsnummer": "1", "Jahr": "2023", "Ausleihen": "4"},
			{"Buchungsnummer": "2", "Jahr": "2024", "Ausleihen": "7"}},
		"Verrechnung": {{"Buchungsnummer": "1", "Betrag": "2.5", "Text": "Ersatz Atlas"}},
	}}, anna); diff != "" {
		t.Errorf("Altdaten des Schülers (-erwartet +ist):\n%s", diff)
	}
	if diff := cmp.Diff([]map[string][]map[string]string{{"Leser": {{"Buchungsnummer": "6", "Lesernummer": "2002", "Lesergruppe": "31",
		"Adresse": "Lehrerweg 2", "PLZ": "54321", "Ort": "Lehrstadt", "eMail": "keine Adresse", "Geschlecht": "2"}}}}, lea); diff != "" {
		t.Errorf("Altdaten der Lehrkraft (-erwartet +ist):\n%s", diff)
	}
	if diff := cmp.Diff([]map[string][]map[string]string{{"Leser": {{"Buchungsnummer": "7", "Lesernummer": "2003", "Lesergruppe": "30", "Geschlecht": "1"}}}}, gerd); diff != "" {
		t.Errorf("Altdaten des Gesperrten (-erwartet +ist):\n%s", diff)
	}
	// Das Praktikum hat kein Konto und damit kein Feld für die E-Mail.
	if diff := cmp.Diff([]map[string][]map[string]string{{"Leser": {{"Buchungsnummer": "9", "Lesernummer": "2005", "Lesergruppe": "32",
		"eMail": "fach@example.org", "Geschlecht": "1"}}}}, paul); diff != "" {
		t.Errorf("Altdaten des Praktikums (-erwartet +ist):\n%s", diff)
	}
	if a := b.Altdaten; a.Tabellen != 27 || a.Leser != 4 || a.LeserZeile != 8 || a.OhnePerson != 5 || a.IstZeilen != a.Zeilen || a.IstLeser != 4 {
		t.Errorf("Bericht der Altdaten: %+v", a)
	}
}

// Nach der Übernahme kennt die Datenbank die Größe ihrer Tabellen; sonst plant sie mit leeren, und die
// erste Auswertung dauert Minuten.
func TestUebernahmeFrischtDieStatistikAuf(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	probeUebernahme(t, pool)
	if n := zaehle(t, pool, `SELECT reltuples::int FROM pg_class WHERE oid = 'ausleihen'::regclass`); n != 7 {
		t.Errorf("die Statistik zählt %d Ausleihen, erwartet 7", n)
	}
}

// Ein Lauf, der nicht alles überträgt, bringt auch nichts Vergangenes: Dafür fehlten ihm Bücher und Leser.
func TestTeillaufOhneVergangenes(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	ab, err := leseAltbestandMit(probeExport(t), entscheidungen{})
	if err != nil {
		t.Fatalf("leseAltbestandMit: %v", err)
	}
	lauf := testLauf(t)
	lauf.Teile = Teile{Bestand: true}
	bericht, err := lauf.FuehreAus(context.Background(), pool, ab)
	if err != nil || !bericht.IstVollstaendig() {
		t.Fatalf("FuehreAus: %v, Bericht %+v", err, bericht)
	}
	if n := zaehle(t, pool, `SELECT (SELECT count(*) FROM altdaten) + (SELECT count(*) FROM geloeschte_exemplare)
		+ (SELECT count(*) FROM bestellungen_verlauf) + (SELECT count(*) FROM ausleihen)`); n != 0 {
		t.Errorf("%d Zeilen Vergangenes, erwartet keine", n)
	}
}

// Eine doppelte ISBN steht an einem Titel; der zweite behält sie bei seinen Angaben.
func TestDoppelteISBNStehtBeiDenAngaben(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	probeUebernahme(t, pool)

	got := texte(t, pool, `SELECT concat_ws('|', titel, coalesce(isbn, '-'), coalesce(erweiterte_eigenschaften->>'altsoftware_isbn', '-'))
		FROM buecher_titel ORDER BY titel`)
	if diff := cmp.Diff([]string{"Dasselbe|-|9783161484100", "Ein Buch|9783161484100|-"}, got); diff != "" {
		t.Errorf("ISBN (-erwartet +ist):\n%s", diff)
	}
}

// Ein Teil fasst eine feste Zahl Zeilen; der Rest bekommt einen eigenen.
func TestAltdatenInTeilen(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	var b strings.Builder
	b.WriteString("Buchungsnummer,Text\n")
	for range altdatenJeTeil + 1 {
		b.WriteString("1,\"a,b\x00\"\n")
	}
	ab := &Altbestand{quelle: schreibeExport(t, map[string]string{"statistik.csv": b.String()})}
	bericht, err := s.schreibeAltdaten(context.Background(), ab, PersonenBericht{})
	if err != nil {
		t.Fatalf("schreibeAltdaten: %v", err)
	}
	got := texte(t, pool, `SELECT concat_ws('|', tabelle, teil, zeilen, left(inhalt, 28)) FROM altdaten ORDER BY teil`)
	want := []string{"Statistik|1|5000|Buchungsnummer,Text\n1,\"a,b\"\n", "Statistik|2|1|Buchungsnummer,Text\n1,\"a,b\"\n"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Teile (-erwartet +ist):\n%s", diff)
	}
	if bericht.Zeilen != altdatenJeTeil+1 || !bericht.AbgleichOK {
		t.Errorf("Bericht: %+v", bericht)
	}
}
