package altsoftware

import (
	"strings"
	"testing"
)

// Die Kopfzeilen sind die aus Altsoftware, nicht eine ausgedachte Struktur: Ein Werkzeug, das Spalten
// nach Vermutung abfragt, liest nichts. Die Nummern der Exemplare sind erfunden.

const titelCSV = `Buchungsdatum,Buchungsnummer,Haupttitel,Untertitel,ISBN,Erscheinungsjahr,Verlag,Urheber,Verfasserangabe,Haupteintrag,Annotation
"08/03/01 11:41:58",2,"Geschichte und Geschehen I","",978-3-12-415600-6,1997,11,"","","Geschichte und Geschehen I",""
"08/03/01 11:41:58",10,"Die Republik von Weimar 1918-1933","",978-3-12-490250-4,1995,11,"","Reinhard Neebe","Die Republik von Weimar 1918-1933","Kurze Einfuehrung"
"08/03/01 11:41:58",11,"Ohne Jahr","",,"[ca. 2003]",11,"Meier, Anna","","Ohne Jahr",""
"08/03/01 11:41:58",,"Ohne Schluessel","",,1999,11,"","","",""
`

// Altsoftware führt die zehnstellige ISBN in einem eigenen Feld. Steht sie nur dort, gilt sie; sonst
// gilt die dreizehnstellige.
func TestLeseTitelNimmtDieISBNAusDemZweitenFeld(t *testing.T) {
	const tabelle = `Buchungsnummer,Haupttitel,ISBN,ISBN10
1,"Nur zehn",,3-12-415600-X
2,"Beide",978-3-12-415600-6,3-12-415600-X
3,"Keine",," "
`
	titel, err := leseTitel(strings.NewReader(tabelle))
	if err != nil || len(titel) != 3 {
		t.Fatalf("leseTitel = %d Titel, %v, erwartet 3", len(titel), err)
	}
	for i, soll := range []string{"3-12-415600-X", "978-3-12-415600-6", ""} {
		if titel[i].ISBN != soll {
			t.Errorf("ISBN von %q = %q, erwartet %q", titel[i].Haupttitel, titel[i].ISBN, soll)
		}
	}
}

func TestLeseTitel_EchteSpaltennamen(t *testing.T) {
	titel, err := leseTitel(strings.NewReader(titelCSV))
	if err != nil {
		t.Fatalf("Titel lesen: %v", err)
	}

	// Die Zeile ohne Buchungsnummer faellt raus — ohne Schluessel laesst sich ihr
	// kein Exemplar zuordnen, sie waere ein Katalogeintrag ohne Buecher.
	if len(titel) != 3 {
		t.Fatalf("len(titel) = %d, erwartet 3 Titel (Zeile ohne Schluessel verworfen)", len(titel))
	}

	if titel[0].Haupttitel != "Geschichte und Geschehen I" {
		t.Errorf("Haupttitel falsch: %q", titel[0].Haupttitel)
	}
	if titel[0].ID != "2" {
		t.Errorf("Schluessel muss die Buchungsnummer sein, war %q", titel[0].ID)
	}

	// Verfasserangabe ist die Autorenquelle ...
	if titel[1].Autor != "Reinhard Neebe" {
		t.Errorf("titel[1].Autor = %q, erwartet Autor aus Verfasserangabe", titel[1].Autor)
	}
	// ... Haupteintrag nicht: Er wiederholt bei Sachbuechern den Titel, und der haette
	// hier als Autorenname gestanden.
	if titel[0].Autor == titel[0].Haupttitel && titel[0].Autor != "" {
		t.Errorf("Haupteintrag darf nicht als Autor durchschlagen: %q", titel[0].Autor)
	}
	// Urheber greift, wenn Verfasserangabe leer ist.
	if titel[2].Autor != "Meier, Anna" {
		t.Errorf("titel[2].Autor = %q, erwartet Rueckfall auf Urheber", titel[2].Autor)
	}
}

func TestJahrAus(t *testing.T) {
	faelle := map[string]int{
		"1997":       1997,
		"[ca. 2003]": 2003,
		"":           0,
		"o.J.":       0,
		"[1995]":     1995,
		// Kein Zusammenkleben ueber Trenner: aus "19" und "97" darf nicht 1997 werden.
		"19-97": 0,
	}
	for roh, erwartet := range faelle {
		if got := jahrAus(roh); got != erwartet {
			t.Errorf("jahrAus(%q) = %d, erwartet %d", roh, got, erwartet)
		}
	}
}

const exemplarCSV = `Buchungsnummer,Titel,Barcode,Sig1,Sig2,Zugangsdatum,Preis
901,2,"B-00001","LMF Deu 7","Bie","08/03/01 00:00:00",12.90
902,2,"B-00002","LMF Deu 7","Bie","08/03/01 00:00:00",12.90
903,10,"B-00003","Ga","Bos","09/05/12 00:00:00",0
4486,11,"B-00004","0","0","",
4487,,"B-00005","Ea","Die","",
`

func TestLeseExemplare_SignaturUndFremdschluessel(t *testing.T) {
	ex, err := leseExemplare(strings.NewReader(exemplarCSV))
	if err != nil {
		t.Fatalf("Exemplare lesen: %v", err)
	}

	// Das Exemplar ohne Titel-Fremdschluessel bleibt stehen, mit leerem Titel: trenneOhneTitel
	// nimmt es heraus, und der Schreiber meldet es als FEHLER.
	if len(ex) != 5 {
		t.Fatalf("len(ex) = %d, erwartet 5 Exemplare", len(ex))
	}
	if ex[4].ID != "4487" || ex[4].TitelID != "" {
		t.Errorf("letztes Exemplar %q mit Titel %q, erwartet 4487 ohne Titel", ex[4].ID, ex[4].TitelID)
	}

	if ex[0].Signatur != "LMF Deu 7 / Bie" {
		t.Errorf("Signatur falsch zusammengesetzt: %q", ex[0].Signatur)
	}
	if ex[0].TitelID != "2" {
		t.Errorf("Fremdschluessel muss aus Spalte 'Titel' kommen, war %q", ex[0].TitelID)
	}
	if ex[0].Preis != 1290 {
		t.Errorf("Preis falsch: %v", ex[0].Preis)
	}
	// Der Platzhalter "0" bedeutet "keine Angabe" und darf nicht am Buch landen.
	if ex[3].Signatur != "" {
		t.Errorf("Platzhalter 0 muss verworfen werden, war %q", ex[3].Signatur)
	}
}

// TestSignaturTrifftDenInventurBereich ist der Test, der die beiden Welten verbindet:
// Die aus Altsoftware zusammengesetzte Signatur muss von der Praefix-Regel des
// Inventur-Scopes getroffen werden. Sonst zeigt der Katalog ein Regal an, das die
// Inventur nicht findet.
//
// Die Regel schneidet am Leerzeichen — deshalb " / " und nicht "/".
func TestSignaturTrifftDenInventurBereich(t *testing.T) {
	voll := SignaturAus("LMF Deu 7", "Bie")
	regal := "LMF Deu 7"

	// Nachbildung von repository.signaturPraefixBedingung in Go: gleich oder
	// Praefix mit folgendem Leerzeichen.
	trifft := voll == regal || strings.HasPrefix(voll, regal+" ")
	if !trifft {
		t.Errorf("Regal %q findet sein eigenes Buch %q nicht", regal, voll)
	}

	// Gegenprobe: Das Nachbarregal darf nicht hineinreichen.
	nachbar := "LMF Deu"
	if voll == nachbar || strings.HasPrefix(voll, nachbar+" ") {
		// "LMF Deu" ist ein gueltiges Oberregal von "LMF Deu 7" — das ist gewollt.
		t.Logf("Oberregal %q umfasst %q (beabsichtigt)", nachbar, voll)
	}
	fremd := "LMF De"
	if voll == fremd || strings.HasPrefix(voll, fremd+" ") {
		t.Errorf("fremde Adresse %q darf %q nicht treffen", fremd, voll)
	}
}

func TestSignaturJeTitel_HaeufigsterWertUndAbweichungen(t *testing.T) {
	exemplare := []Exemplar{
		{TitelID: "1", Signatur: "LMF Deu 7 / Bie"},
		{TitelID: "1", Signatur: "LMF Deu 7 / Bie"},
		{TitelID: "1", Signatur: "LMF Deu 8 / Bie"}, // Ausreisser
		{TitelID: "2", Signatur: "Ga / Bos"},
		{TitelID: "3", Signatur: ""}, // ohne Signatur: gar kein Eintrag
	}

	signaturen, abweichend := signaturJeTitel(exemplare)

	if signaturen["1"] != "LMF Deu 7 / Bie" {
		t.Errorf("signaturJeTitel(…)[\"1\"] = %q, erwartet den häufigsten Wert", signaturen["1"])
	}
	if signaturen["2"] != "Ga / Bos" {
		t.Errorf("Titel 2 falsch: %q", signaturen["2"])
	}
	if _, da := signaturen["3"]; da {
		t.Error("Titel ohne Signatur darf keinen Eintrag bekommen")
	}

	// Die Abweichung muss gemeldet werden — sonst verschwindet eine echte
	// Regalabweichung still im Import.
	if len(abweichend) != 1 || abweichend[0] != "1" {
		t.Errorf("Titel 1 muss als abweichend gemeldet werden, war %v", abweichend)
	}
}

func TestLeseVerlage(t *testing.T) {
	const verlagCSV = `Buchungsdatum,Buchungsnummer,Verlag,Ort
,7,"Goldmann","Stuttgart"
"03/05/03 15:17:54",8,"Fischer","Frankfurt a.M."
`
	namen, err := leseVerlage(strings.NewReader(verlagCSV))
	if err != nil {
		t.Fatalf("Verlage lesen: %v", err)
	}
	if namen["7"] != "Goldmann" || namen["8"] != "Fischer" {
		t.Errorf("Verlagsauflösung falsch: %v", namen)
	}
}

// TestCSVMitKommaImFeld sichert den Grund ab, warum hier der Standard-CSV-Leser steht
// und kein selbstgebautes Aufteilen an ",": Die Annotationen im Altbestand enthalten
// Kommata und Zeilenumbrueche.
func TestCSVMitKommaImFeld(t *testing.T) {
	const csvMitKomma = `Buchungsnummer,Haupttitel,Annotation,ISBN
5,"Titel, mit Komma","Eine Zusammenfassung, die ein Komma enthaelt",978-3-12-000000-0
`
	titel, err := leseTitel(strings.NewReader(csvMitKomma))
	if err != nil {
		t.Fatalf("lesen: %v", err)
	}
	if len(titel) != 1 {
		t.Fatalf("len(titel) = %d, erwartet 1 Titel", len(titel))
	}
	if titel[0].Haupttitel != "Titel, mit Komma" {
		t.Errorf("Titel mit Komma falsch zerlegt: %q", titel[0].Haupttitel)
	}
	if titel[0].ISBN != "978-3-12-000000-0" {
		t.Errorf("ISBN verrutscht: %q", titel[0].ISBN)
	}
}

// Ein Exemplar ohne Titel oder mit einem Titel, den die Tabelle Titel nicht kennt, kommt in die
// zweite Liste; die übrigen behalten ihre Reihenfolge.
func TestTrenneOhneTitel(t *testing.T) {
	titel := []Titel{{ID: "1"}, {ID: "2"}}
	exemplare := []Exemplar{{ID: "a", TitelID: "1"}, {ID: "b"}, {ID: "c", TitelID: "9"}, {ID: "d", TitelID: "2"}}
	mitTitel, ohneTitel := trenneOhneTitel(exemplare, titel)

	kennungen := func(liste []Exemplar) string {
		var k []string
		for _, e := range liste {
			k = append(k, e.ID)
		}
		return strings.Join(k, ",")
	}
	if got := kennungen(mitTitel); got != "a,d" {
		t.Errorf("mit Titel %q, erwartet a,d", got)
	}
	if got := kennungen(ohneTitel); got != "b,c" {
		t.Errorf("ohne Titel %q, erwartet b,c", got)
	}
}

// Der ganze Leseweg trennt die Exemplare ohne vorhandenen Titel ab, eines ohne Verweis und eines
// mit einem Verweis ins Leere, bevor Nummern, Signaturen oder Standorte sie sehen.
func TestLeseAltbestandMitTrenntExemplareOhneTitel(t *testing.T) {
	dateien := schreibeExport(t, map[string]string{
		dateiTitel: "Buchungsnummer,Haupttitel\n17,\"Ein Buch\"\n",
		dateiExemplar: "Buchungsnummer,Titel,Exemplarnummer,Sig1,Sig2\n" +
			"1,17,101,\"Ea 1\",\"Xyz\"\n2,,102,\"Ea 1\",\"Xyz\"\n3,99,103,\"Ea 1\",\"Xyz\"\n",
	})

	ab, err := leseAltbestandMit(dateien, entscheidungen{})
	if err != nil {
		t.Fatalf("leseAltbestandMit: %v", err)
	}
	if len(ab.Exemplare) != 1 || ab.Exemplare[0].ID != "1" {
		t.Errorf("mit Titel: %+v, erwartet nur Exemplar 1", ab.Exemplare)
	}
	if len(ab.ExemplareOhneTitel) != 2 {
		t.Errorf("ohne Titel: %+v, erwartet die Exemplare 2 und 3", ab.ExemplareOhneTitel)
	}
}

// Ein Titel, von dem es nur erfassten Bedarf gibt, kommt ohne Exemplar an und behält seine
// Signatur; an ihr hängt, dass er ein Lernmittel ist.
func TestBedarfLaesstDemTitelSeineSignatur(t *testing.T) {
	dateien := schreibeExport(t, map[string]string{
		dateiTitel: "Buchungsnummer,Haupttitel\n17,\"Mathebuch\"\n",
		dateiExemplar: "Buchungsnummer,Titel,Exemplarnummer,Sig1,Sig2,Status\n" +
			"1,17,101,\"LMF Mat 7\",\"Cor\",10\n2,17,102,\"LMF Mat 7\",\"Cor\",10\n",
	})

	ab, err := leseAltbestandMit(dateien, entscheidungen{})
	if err != nil {
		t.Fatalf("leseAltbestandMit: %v", err)
	}
	if len(ab.Exemplare) != 0 || ab.NurBedarf != 2 {
		t.Errorf("leseAltbestandMit(…) = %d Exemplare, %d Bedarf, erwartet 0 und 2", len(ab.Exemplare), ab.NurBedarf)
	}
	if got := ab.Signaturen["17"]; got != "LMF Mat 7 / Cor" {
		t.Errorf("Signatur des Titels = %q, erwartet „LMF Mat 7 / Cor“", got)
	}
}
