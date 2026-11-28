package altsoftware

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEchterAltbestand prüft die Zuordnung gegen den echten Altsoftware-Export statt gegen
// Beispielzeilen. Er läuft nur mit einer Umgebungsvariable, damit CI ohne die Dateien grün
// bleibt.
//
//	mdb-export altsoftware_sav.mdb Titel    > $ALTSOFTWARE_CSV_DIR/titel.csv
//	mdb-export altsoftware_sav.mdb Exemplar > $ALTSOFTWARE_CSV_DIR/exemplar.csv
//	mdb-export altsoftware_sav.mdb Verlag   > $ALTSOFTWARE_CSV_DIR/verlag.csv
//	ALTSOFTWARE_CSV_DIR=... go test ./internal/altsoftware/
//
// Der Kern ist die Prüfung auf verwaiste Exemplare: Findet auch nur eines seinen Titel nicht,
// stimmt die Zuordnung über den Fremdschlüssel nicht. Der Altbestand der Schule hat 10.732
// Titel, 61.520 Exemplare und kein verwaistes.
func TestEchterAltbestand(t *testing.T) {
	basis := os.Getenv("ALTSOFTWARE_CSV_DIR")
	if basis == "" {
		t.Skip("ALTSOFTWARE_CSV_DIR nicht gesetzt — Lauf gegen den echten Altbestand übersprungen")
	}

	titel := ladeTitel(t, filepath.Join(basis, "titel.csv"))
	exemplare := ladeExemplare(t, filepath.Join(basis, "exemplar.csv"))

	if len(titel) < 1000 {
		t.Fatalf("nur %d Titel gelesen — sieht nach falscher oder leerer Datei aus", len(titel))
	}
	if len(exemplare) < 1000 {
		t.Fatalf("nur %d Exemplare gelesen — sieht nach falscher oder leerer Datei aus", len(exemplare))
	}

	// die Invariante: Jedes Exemplar muss seinen Titel finden.
	bekannt := make(map[string]bool, len(titel))
	for _, ti := range titel {
		bekannt[ti.ID] = true
	}
	var verwaist int
	for _, e := range exemplare {
		if !bekannt[e.TitelID] {
			verwaist++
		}
	}
	if verwaist > 0 {
		t.Errorf("%d Exemplare finden ihren Titel nicht — die Fremdschluessel-Zuordnung stimmt nicht",
			verwaist)
	}

	// Die Signatur ist der Grund, warum der Bestand ueberhaupt auffindbar ist. Wenn sie
	// bei der Mehrheit fehlt, stimmt die Spaltenzuordnung (Sig1/Sig2) nicht.
	signaturen, abweichend := signaturJeTitel(exemplare)
	if len(signaturen)*10 < len(titel)*9 {
		t.Errorf("nur %d von %d Titeln haben eine Signatur — Sig1/Sig2 pruefen",
			len(signaturen), len(titel))
	}
	t.Logf("Altbestand: %d Titel, %d Exemplare, %d mit Signatur, davon %d uneinheitlich",
		len(titel), len(exemplare), len(signaturen), len(abweichend))

	pruefeEtiketten(t, exemplare)
	pruefeAutorenAbdeckung(t, basis, titel)
	leser := pruefeLeserEinordnung(t, basis)
	pruefeAusleihen(t, basis, leser, exemplare)
}

// pruefeEtiketten haelt die Spalte `Exemplarnummer` gegen Altsoftwares Druckzeichenkette.
//
// Aus der Exemplarnummer rechnet EtikettBarcode den EAN-13, der auf dem Buch klebt —
// stimmt die Spalte nicht, ist jeder geschriebene Barcode falsch, und gemerkt haette man
// es erst an der Theke. Die Druckzeichenkette traegt dieselbe Nummer unabhaengig kodiert
// und ist damit die einzige Gegenprobe, die ohne ein Buch in der Hand auskommt.
func pruefeEtiketten(t *testing.T, exemplare []Exemplar) {
	t.Helper()

	abweichend, unlesbar, keinEAN, falschGerechnet, andereBib := 0, 0, 0, 0, 0
	var beispiel, beispielRechnung string
	for _, e := range exemplare {
		nummer, bib, ok := barcodeInhalt(e.Barcode)
		if !ok {
			unlesbar++
			continue
		}
		if nummer != e.Exemplarnummer {
			abweichend++
			if beispiel == "" {
				beispiel = e.Barcode + " → " + nummer + ", Spalte sagt " + e.Exemplarnummer
			}
		}
		// Der volle EAN-13: Die Rechnung aus den Spalten muss das Etikett ergeben, wo die Spalten
		// dieselben Nummern tragen wie das Etikett. Die Nummer allein sähe eine falsche Rechnung für
		// kurze Nummern nicht.
		ean, eanOK := etikettZiffern(e.Barcode)
		if !eanOK {
			keinEAN++
			continue
		}
		if spalte, _ := zifferngefuellt(e.Bibliotheksnummer, etikettBibLaenge); spalte != bib {
			andereBib++ // am Altbestand zweimal: Spalte 0, Etikett 0123 — die Übernahme nimmt das Etikett
			continue
		}
		if gerechnet, _ := EtikettBarcode(e.Exemplarnummer, e.Bibliotheksnummer); gerechnet != ean {
			falschGerechnet++
			if beispielRechnung == "" {
				beispielRechnung = e.Exemplarnummer + ": Etikett " + ean + ", gerechnet " + gerechnet
			}
		}
	}
	if unlesbar > 0 {
		t.Errorf("%d Etiketten folgen nicht dem bekannten Muster – die Entschluesselung stimmt nicht", unlesbar)
	}
	if abweichend > 0 {
		t.Errorf("%d Etiketten tragen eine ANDERE Nummer als die Spalte Exemplarnummer (%s) – "+
			"barcode_id waere dann falsch", abweichend, beispiel)
	}
	if keinEAN > 0 {
		t.Errorf("%d Druckzeichenketten sind kein EAN-13 (Paritaet oder Pruefziffer) – etikettZiffern pruefen", keinEAN)
	}
	if falschGerechnet > 0 {
		t.Errorf("%d Etiketten weichen von EtikettBarcode ab (%s) – die Rechnung stimmt nicht", falschGerechnet, beispielRechnung)
	}
	t.Logf("Etiketten: %d von %d entschluesselt und mit der Exemplarnummer deckungsgleich; "+
		"%d mit anderer Bibliotheksnummer in der Spalte als auf dem Etikett",
		len(exemplare)-unlesbar-abweichend, len(exemplare), andereBib)
}

// pruefeLeserEinordnung belegt, dass die Weiche Schüler/Lehrkraft am echten Bestand
// greift — und dass keine Lehrkraft in der Schuelermenge landet.
// Liefert die gelesenen Leser zurück, damit die Ausleih-Prüfung sie mitverwenden kann,
// ohne die Datei ein zweites Mal zu lesen.
func pruefeLeserEinordnung(t *testing.T, basis string) []Leser {
	t.Helper()

	gf, err := os.Open(filepath.Join(basis, "leser_ug.csv")) //nolint:gosec // Testumgebung
	if err != nil {
		t.Skipf("leser_ug.csv fehlt — Leser-Pruefung uebersprungen: %v", err)
	}
	t.Cleanup(func() { _ = gf.Close() }) //nolint:errcheck // Testaufraeumen
	obergruppen := map[string]string{}
	if istVorhanden(basis, dateiLeserOG) {
		if obergruppen, err = mitDatei(basis, dateiLeserOG, leseObergruppen); err != nil {
			t.Fatalf("Obergruppen: %v", err)
		}
	}
	gruppen, err := leseLesergruppen(gf, obergruppen, nil)
	if err != nil {
		t.Fatalf("Lesergruppen: %v", err)
	}

	lf, err := os.Open(filepath.Join(basis, "leser.csv")) //nolint:gosec // Testumgebung
	if err != nil {
		t.Skipf("leser.csv fehlt — Leser-Pruefung uebersprungen: %v", err)
	}
	t.Cleanup(func() { _ = lf.Close() }) //nolint:errcheck // Testaufraeumen
	leser, err := leseLeser(lf, gruppen)
	if err != nil {
		t.Fatalf("Leser lesen: %v", err)
	}

	schueler := nurArt(leser, ArtSchueler)
	lehrkraefte := nurArt(leser, ArtLehrkraft)
	abgegangen := nurArt(leser, ArtAbgegangen)

	if len(schueler) == 0 || len(lehrkraefte) == 0 {
		t.Fatalf("Einordnung greift nicht: %d Schueler, %d Lehrkraefte",
			len(schueler), len(lehrkraefte))
	}

	// Die eigentliche Zusicherung: Jeder Schueler hat eine Klasse. schueler.klasse ist
	// in der Zieltabelle NOT NULL — eine leere Klasse waere ein Schreibfehler.
	for _, s := range schueler {
		if s.Klasse == "" {
			t.Fatalf("Schueler (ID %s) ohne Klasse — schueler.klasse ist NOT NULL", s.ID)
		}
	}

	// Und die Gegenprobe: keine Lehrkraft in der Schuelermenge.
	lehrerNummern := map[string]bool{}
	for _, l := range lehrkraefte {
		lehrerNummern[l.ID] = true
	}
	for _, s := range schueler {
		if lehrerNummern[s.ID] {
			t.Errorf("Leser-ID %s steht in beiden Mengen", s.ID)
		}
	}

	sonderkonten := len(nurArt(leser, ArtPraktikum)) + len(nurArt(leser, ArtSekretariat)) +
		len(nurArt(leser, ArtUPlus)) + len(nurArt(leser, ArtFachbereich))
	t.Logf("Leser: %d gesamt — %d Schueler, %d Lehrkraefte, %d abgegangen, %d Sonderkonten, %d unklar",
		len(leser), len(schueler), len(lehrkraefte), len(abgegangen),
		sonderkonten, len(nurArt(leser, ArtUnbekannt)))

	// Das Abgangsjahr kommt aus der Klasse. Eine Klasse ohne Jahrgang („AUS" der Gruppe „Im
	// Ausland") bekommt beim Schreiben das Jahr für Schüler ohne Klasse, mit Warnung
	// (personenlauf.abgangsjahr). Eine Klasse mit Ziffer, aus der abgaengerJahr nichts ableitet,
	// bekäme es still, und die Löschung griffe zur falschen Zeit.
	const schuljahrEnde = 2027
	ausKlasse, abschlussklassen := 0, 0
	ohneJahrgang := map[string]int{}
	for _, s := range schueler {
		if _, ok := abgaengerJahr(s.Klasse, schuljahrEnde); !ok {
			ohneJahrgang[s.Klasse]++
			continue
		}
		ausKlasse++
		if istAbschlussklasse(s.Klasse) {
			abschlussklassen++
		}
	}
	for klasse := range ohneJahrgang {
		if strings.ContainsAny(klasse, "0123456789") {
			t.Errorf("Klasse %q trägt einen Jahrgang, aber abgaengerJahr leitet keinen ab: Ihre Schüler bekämen das Jahr für Schüler ohne Klasse", klasse)
		}
	}
	t.Logf("Abgangsjahr: %d aus der Klasse, davon %d in einer Abschlussklasse (9H/10R/13); ohne Jahrgang mit dem Jahr für Schüler ohne Klasse: %v",
		ausKlasse, abschlussklassen, ohneJahrgang)

	return leser
}

// pruefeAusleihen belegt, dass jede Ausleihe ihr Exemplar und ihren Entleiher findet.
// Eine Ausleihe ins Leere waere beim Schreiben ein Fremdschluesselfehler — und der
// bricht den Import mitten in der Transaktion ab.
func pruefeAusleihen(t *testing.T, basis string, leser []Leser, exemplare []Exemplar) {
	t.Helper()

	vf, err := os.Open(filepath.Join(basis, "verleih.csv")) //nolint:gosec // Testumgebung
	if err != nil {
		t.Skipf("verleih.csv fehlt — Ausleih-Pruefung uebersprungen: %v", err)
	}
	t.Cleanup(func() { _ = vf.Close() }) //nolint:errcheck // Testaufraeumen

	ausleihen, err := leseAusleihen(vf)
	if err != nil {
		t.Fatalf("Ausleihen lesen: %v", err)
	}
	if len(ausleihen) == 0 {
		t.Fatal("keine Ausleihen gelesen")
	}

	bekannteExemplare := make(map[string]bool, len(exemplare))
	for _, e := range exemplare {
		bekannteExemplare[e.ID] = true
	}
	bekannteLeser := make(map[string]bool, len(leser))
	for _, l := range leser {
		bekannteLeser[l.ID] = true
	}

	ohneExemplar, ohneLeser, ohneDatum := 0, 0, 0
	for _, a := range ausleihen {
		if !bekannteExemplare[a.ExemplarID] {
			ohneExemplar++
		}
		if !bekannteLeser[a.LeserID] {
			ohneLeser++
		}
		if a.AusgeliehenAm.IsZero() {
			ohneDatum++
		}
	}
	// Der Entleiher muss immer gefunden werden: Verleih.Leser zeigt auf
	// Leser.Buchungsnummer. Waere hier auch nur eine Zeile offen, haette man den
	// falschen Schluessel erwischt (ueber Lesernummer treffen nur 792 von 15.615).
	if ohneLeser > 0 {
		t.Errorf("%d Ausleihen finden ihren Entleiher nicht — falscher Fremdschluessel?", ohneLeser)
	}

	// Beim Exemplar ist eine verschwindende Zahl Datenfehler in Altsoftware, kein
	// Zuordnungsfehler. Ein nennenswerter Anteil waere dagegen der falsche Schluessel
	// (ueber Exemplarnummer treffen nur 7.985 von 15.615).
	if ohneExemplar*1000 > len(ausleihen) {
		t.Errorf("%d von %d Ausleihen finden ihr Exemplar nicht — das ist zu viel fuer Datenfehler",
			ohneExemplar, len(ausleihen))
	} else if ohneExemplar > 0 {
		t.Logf("%d von %d Ausleihen ohne Exemplar — Datenfehler im Altbestand, beim Import zu melden",
			ohneExemplar, len(ausleihen))
	}
	if ohneDatum > 0 {
		t.Errorf("%d Ausleihen ohne lesbares Verleihdatum", ohneDatum)
	}

	t.Logf("Ausleihen: %d gesamt, %d offen, %d ohne Frist (rueckgabe_frist ist NOT NULL)",
		len(ausleihen), len(NurOffene(ausleihen)), len(OhneFrist(ausleihen)))
}

// pruefeAutorenAbdeckung belegt, dass die Aufloesung ueber Personen/Personen_Zuordnung
// deutlich mehr Titel mit einem Autor versorgt als die Freitext-Verfasserangabe.
//
// Ohne sie waere der Katalog fuer die Autorensuche weitgehend blind: Nur gut ein
// Viertel der Titel traegt eine Verfasserangabe.
func pruefeAutorenAbdeckung(t *testing.T, basis string, titel []Titel) {
	t.Helper()

	pf, err := os.Open(filepath.Join(basis, "personen.csv")) //nolint:gosec // Testumgebung
	if err != nil {
		t.Skipf("personen.csv fehlt — Autoren-Pruefung uebersprungen: %v", err)
	}
	t.Cleanup(func() { _ = pf.Close() }) //nolint:errcheck // Testaufraeumen

	personen, err := lesePersonen(pf)
	if err != nil {
		t.Fatalf("Personen lesen: %v", err)
	}

	zf, err := os.Open(filepath.Join(basis, "personen_zuordnung.csv")) //nolint:gosec // Testumgebung
	if err != nil {
		t.Skipf("personen_zuordnung.csv fehlt — Autoren-Pruefung uebersprungen: %v", err)
	}
	t.Cleanup(func() { _ = zf.Close() }) //nolint:errcheck // Testaufraeumen

	zuordnungen, err := lesePersonenZuordnungen(personen, zf, Standortregel{})
	if err != nil {
		t.Fatalf("Zuordnung lesen: %v", err)
	}
	autoren := zuordnungen.Autoren

	vorher := 0
	for _, ti := range titel {
		if ti.Autor != "" {
			vorher++
		}
	}
	nachher := 0
	for _, ti := range mitAutoren(titel, autoren) {
		if ti.Autor != "" {
			nachher++
		}
	}

	if nachher <= vorher {
		t.Errorf("Aufloesung bringt nichts: vorher %d, nachher %d Titel mit Autor", vorher, nachher)
	}
	// Deutlich mehr als die Haelfte muss abgedeckt sein, sonst stimmt die
	// Funktions-Auswahl (Verfasser = 0) nicht.
	if nachher*2 < len(titel) {
		t.Errorf("nur %d von %d Titeln haben einen Autor — Funktionsschluessel pruefen",
			nachher, len(titel))
	}
	// Und die Gegenprobe auf die Qualität: Das Verfasserfeld wurde in dieser Bibliothek
	// jahrelang auch zum Kennzeichnen des Bestands benutzt. Ohne bestandsmarken stuende
	// bei 7.131 Titeln „Buchbestand Bibliothek" mitten in der Autorenangabe — eine hohe
	// Abdeckung, die im Katalog schlicht falsch ist.
	verschmutzt := 0
	for _, ti := range mitAutoren(titel, autoren) {
		for _, teil := range strings.Split(ti.Autor, "; ") {
			if bestandsmarken[teil] {
				verschmutzt++
				break
			}
		}
	}
	if verschmutzt > 0 {
		t.Errorf("%d Titel tragen einen Bestandsvermerk im Autorenfeld – bestandsmarken greift nicht",
			verschmutzt)
	}

	t.Logf("Autoren: %d von %d ueber Verfasserangabe, %d nach Personen-Aufloesung",
		vorher, len(titel), nachher)
}

func ladeTitel(t *testing.T, pfad string) []Titel {
	t.Helper()
	f, err := os.Open(pfad) //nolint:gosec // Pfad kommt aus der Testumgebung
	if err != nil {
		t.Fatalf("%s: %v", pfad, err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Logf("Datei schliessen: %v", err)
		}
	})
	titel, err := leseTitel(f)
	if err != nil {
		t.Fatalf("Titel lesen: %v", err)
	}
	return titel
}

func ladeExemplare(t *testing.T, pfad string) []Exemplar {
	t.Helper()
	f, err := os.Open(pfad) //nolint:gosec // Pfad kommt aus der Testumgebung
	if err != nil {
		t.Fatalf("%s: %v", pfad, err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Logf("Datei schliessen: %v", err)
		}
	})
	ex, err := leseExemplare(f)
	if err != nil {
		t.Fatalf("Exemplare lesen: %v", err)
	}
	return ex
}
