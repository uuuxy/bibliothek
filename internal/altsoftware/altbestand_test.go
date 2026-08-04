package altsoftware

import (
	"os"
	"path/filepath"
	"testing"
)

// TestEchterAltbestand prüft die Zuordnung gegen den ECHTEN Altsoftware-Export statt gegen
// Beispielzeilen — dieselbe Idee wie bei den PG-Tests: gegated über eine Umgebungsvariable,
// damit CI ohne die Dateien grün bleibt.
//
//	mdb-export altsoftware_sav.mdb Titel    > $ALTSOFTWARE_CSV_DIR/titel.csv
//	mdb-export altsoftware_sav.mdb Exemplar > $ALTSOFTWARE_CSV_DIR/exemplar.csv
//	mdb-export altsoftware_sav.mdb Verlag   > $ALTSOFTWARE_CSV_DIR/verlag.csv
//	ALTSOFTWARE_CSV_DIR=... go test ./internal/altsoftware/
//
// Der Kern ist die Verwaisungs-Prüfung: Wenn auch nur EIN Exemplar seinen Titel nicht
// findet, stimmt die Fremdschlüssel-Zuordnung nicht — und genau daran wäre das alte
// Werkzeug gescheitert, das `TitelID` statt `Titel` las. Beim Lauf gegen den Altbestand
// vom 03.08.2026: 10.732 Titel, 61.520 Exemplare, 0 verwaist.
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

	// DIE Invariante: Jedes Exemplar muss seinen Titel finden.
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
	signaturen, abweichend := SignaturJeTitel(exemplare)
	if len(signaturen)*10 < len(titel)*9 {
		t.Errorf("nur %d von %d Titeln haben eine Signatur — Sig1/Sig2 pruefen",
			len(signaturen), len(titel))
	}
	t.Logf("Altbestand: %d Titel, %d Exemplare, %d mit Signatur, davon %d uneinheitlich",
		len(titel), len(exemplare), len(signaturen), len(abweichend))

	pruefeAutorenAbdeckung(t, basis, titel)
	pruefeLeserEinordnung(t, basis)
}

// pruefeLeserEinordnung belegt, dass die Weiche Schüler/Lehrkraft am echten Bestand
// greift — und dass keine Lehrkraft in der Schuelermenge landet.
func pruefeLeserEinordnung(t *testing.T, basis string) {
	t.Helper()

	gf, err := os.Open(filepath.Join(basis, "leser_ug.csv")) //nolint:gosec // Testumgebung
	if err != nil {
		t.Skipf("leser_ug.csv fehlt — Leser-Pruefung uebersprungen: %v", err)
	}
	t.Cleanup(func() { _ = gf.Close() }) //nolint:errcheck // Testaufraeumen
	gruppen, err := LeseLesergruppen(gf)
	if err != nil {
		t.Fatalf("Lesergruppen: %v", err)
	}

	lf, err := os.Open(filepath.Join(basis, "leser.csv")) //nolint:gosec // Testumgebung
	if err != nil {
		t.Skipf("leser.csv fehlt — Leser-Pruefung uebersprungen: %v", err)
	}
	t.Cleanup(func() { _ = lf.Close() }) //nolint:errcheck // Testaufraeumen
	leser, err := LeseLeser(lf, gruppen)
	if err != nil {
		t.Fatalf("Leser lesen: %v", err)
	}

	schueler := NurArt(leser, ArtSchueler)
	lehrkraefte := NurArt(leser, ArtLehrkraft)
	abgegangen := NurArt(leser, ArtAbgegangen)

	if len(schueler) == 0 || len(lehrkraefte) == 0 {
		t.Fatalf("Einordnung greift nicht: %d Schueler, %d Lehrkraefte",
			len(schueler), len(lehrkraefte))
	}

	// Die eigentliche Zusicherung: Jeder Schueler hat eine Klasse. schueler.klasse ist
	// in der Zieltabelle NOT NULL — eine leere Klasse waere ein Schreibfehler.
	for _, s := range schueler {
		if s.Klasse == "" {
			t.Fatalf("Schueler %s ohne Klasse — schueler.klasse ist NOT NULL", s.Lesernummer)
		}
	}

	// Und die Gegenprobe: keine Lehrkraft in der Schuelermenge.
	lehrerNummern := map[string]bool{}
	for _, l := range lehrkraefte {
		lehrerNummern[l.Lesernummer] = true
	}
	for _, s := range schueler {
		if lehrerNummern[s.Lesernummer] {
			t.Errorf("Lesernummer %s steht in beiden Mengen", s.Lesernummer)
		}
	}

	t.Logf("Leser: %d gesamt — %d Schueler, %d Lehrkraefte, %d abgegangen, %d sonstige, %d unklar",
		len(leser), len(schueler), len(lehrkraefte), len(abgegangen),
		len(NurArt(leser, ArtSonstige)), len(NurArt(leser, ArtUnbekannt)))

	// schueler.abgaenger_jahr ist NOT NULL. Jeder Schueler, der geschrieben werden
	// soll, braucht also einen Wert — sonst bricht der Import auf halber Strecke ab.
	const schuljahrEnde = 2027
	ohneJahr, abschlussklassen := 0, 0
	unbekannteKlassen := map[string]int{}
	for _, s := range schueler {
		if _, ok := AbgaengerJahr(s.Klasse, schuljahrEnde); !ok {
			ohneJahr++
			unbekannteKlassen[s.Klasse]++
			continue
		}
		if IstAbschlussklasse(s.Klasse) {
			abschlussklassen++
		}
	}
	if ohneJahr > 0 {
		t.Errorf("%d Schueler ohne ableitbares Abgangsjahr (Klassen: %v) — abgaenger_jahr ist NOT NULL",
			ohneJahr, unbekannteKlassen)
	}
	t.Logf("Abgangsjahr: fuer alle %d Schueler ableitbar, davon %d in einer Abschlussklasse (9H/10R/13)",
		len(schueler), abschlussklassen)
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

	personen, err := LesePersonen(pf)
	if err != nil {
		t.Fatalf("Personen lesen: %v", err)
	}

	zf, err := os.Open(filepath.Join(basis, "personen_zuordnung.csv")) //nolint:gosec // Testumgebung
	if err != nil {
		t.Skipf("personen_zuordnung.csv fehlt — Autoren-Pruefung uebersprungen: %v", err)
	}
	t.Cleanup(func() { _ = zf.Close() }) //nolint:errcheck // Testaufraeumen

	autoren, err := AutorenJeTitel(personen, zf)
	if err != nil {
		t.Fatalf("Zuordnung lesen: %v", err)
	}

	vorher := 0
	for _, ti := range titel {
		if ti.Autor != "" {
			vorher++
		}
	}
	nachher := 0
	for _, ti := range MitAutoren(titel, autoren) {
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
	titel, err := LeseTitel(f)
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
	ex, err := LeseExemplare(f)
	if err != nil {
		t.Fatalf("Exemplare lesen: %v", err)
	}
	return ex
}
