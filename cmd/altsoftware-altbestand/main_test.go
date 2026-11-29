package main

import (
	"bytes"
	"errors"
	"log"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/altsoftware"
)

func TestRueckgabewert(t *testing.T) {
	faelle := []struct {
		name    string
		bericht altsoftware.Bericht
		want    int
	}{
		{
			name: "Alles OK",
			bericht: altsoftware.Bericht{
				Bestand:     altsoftware.BestandBericht{AbgleichOK: true},
				Schlagworte: altsoftware.SchlagwortBericht{AbgleichOK: true},
				Personen:    altsoftware.PersonenBericht{AbgleichOK: true},
				Ausleihen:   altsoftware.AusleihBericht{AbgleichOK: true},
				Fotos:       altsoftware.FotoBericht{AbgleichOK: true},
				Fehler:      0,
				Abbruch:     nil,
			},
			want: rueckgabeOK,
		},
		{
			name: "Abgleich der Fotos fehlgeschlagen (unvollständig)",
			bericht: altsoftware.Bericht{
				Bestand:     altsoftware.BestandBericht{AbgleichOK: true},
				Schlagworte: altsoftware.SchlagwortBericht{AbgleichOK: true},
				Personen:    altsoftware.PersonenBericht{AbgleichOK: true},
				Ausleihen:   altsoftware.AusleihBericht{AbgleichOK: true},
			},
			want: rueckgabeUnvollstaendig,
		},
		{
			name: "Mit Abbruch",
			bericht: altsoftware.Bericht{
				Abbruch: errors.New("ein fehler"),
			},
			want: rueckgabeAbgebrochen,
		},
		{
			name: "Mit Fehler (unvollständig)",
			bericht: altsoftware.Bericht{
				Bestand:   altsoftware.BestandBericht{AbgleichOK: true},
				Personen:  altsoftware.PersonenBericht{AbgleichOK: true},
				Ausleihen: altsoftware.AusleihBericht{AbgleichOK: true},
				Fotos:     altsoftware.FotoBericht{AbgleichOK: true},
				Fehler:    1,
			},
			want: rueckgabeUnvollstaendig,
		},
		{
			name: "Abgleich fehlgeschlagen (unvollständig)",
			bericht: altsoftware.Bericht{
				Bestand:   altsoftware.BestandBericht{AbgleichOK: false},
				Personen:  altsoftware.PersonenBericht{AbgleichOK: true},
				Ausleihen: altsoftware.AusleihBericht{AbgleichOK: true},
				Fotos:     altsoftware.FotoBericht{AbgleichOK: true},
				Fehler:    0,
			},
			want: rueckgabeUnvollstaendig,
		},
		{
			// Fehlen Schlagworte in der Datenbank, ist der Lauf nicht vollständig, auch wenn Bestand
			// und Personen stimmen.
			name: "Abgleich der Schlagworte fehlgeschlagen (unvollständig)",
			bericht: altsoftware.Bericht{
				Bestand:     altsoftware.BestandBericht{AbgleichOK: true},
				Schlagworte: altsoftware.SchlagwortBericht{AbgleichOK: false},
				Personen:    altsoftware.PersonenBericht{AbgleichOK: true},
				Ausleihen:   altsoftware.AusleihBericht{AbgleichOK: true},
				Fotos:       altsoftware.FotoBericht{AbgleichOK: true},
			},
			want: rueckgabeUnvollstaendig,
		},
	}

	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			if got := rueckgabewert(f.bericht); got != f.want {
				t.Errorf("rueckgabewert() = %v, erwartet %v", got, f.want)
			}
		})
	}
}

func TestOptionen(t *testing.T) {
	s := schalter{
		batchGroesse:       100,
		barcodes:           "neu",
		lehrkraefteInaktiv: true,
		schuljahrEnde:      2025,
	}

	opt := optionen(s)

	if opt.BatchGroesse != 100 {
		t.Errorf("BatchGroesse = %v, erwartet 100", opt.BatchGroesse)
	}
	if string(opt.Barcodes) != "neu" {
		t.Errorf("Barcodes = %v, erwartet 'neu'", opt.Barcodes)
	}
	if !opt.LehrkraefteInaktiv {
		t.Error("LehrkraefteInaktiv = false, erwartet true")
	}
	if opt.SchuljahrEnde != 2025 {
		t.Errorf("SchuljahrEnde = %v, erwartet 2025", opt.SchuljahrEnde)
	}
}

func TestMeldeAbgleich(t *testing.T) {
	var puffer bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&puffer)

	meldeAbgleich(true, "100 neu")
	if !strings.Contains(puffer.String(), "✓ Abgleich: 100 neu") {
		t.Errorf("Erwartete Erfolgsmeldung nicht gefunden, log: %s", puffer.String())
	}

	puffer.Reset()
	meldeAbgleich(false, "50 neu")
	if !strings.Contains(puffer.String(), "⚠ ABGLEICH FEHLGESCHLAGEN: 50 neu") {
		t.Errorf("Erwartete Fehlermeldung nicht gefunden, log: %s", puffer.String())
	}
}

func TestTrockenlauf(t *testing.T) {
	var puffer bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&puffer)

	ab := &altsoftware.Altbestand{
		Titel:      []altsoftware.Titel{{}, {}},
		Signaturen: map[string]string{"1": "A", "2": "B"},
		Leser: []altsoftware.Leser{
			{Art: altsoftware.ArtSchueler},
			{Art: altsoftware.ArtLehrkraft},
			{Art: altsoftware.ArtFachbereich},
		},
		Ausleihen: []altsoftware.Ausleihe{{Frist: time.Now()}},
	}

	trockenlauf(ab)

	ausgabe := puffer.String()
	if !strings.Contains(ausgabe, "TROCKENLAUF: es wird nichts geschrieben") {
		t.Errorf("Trockenlauf Meldung fehlt")
	}
	if !strings.Contains(ausgabe, "Leser: 1 Schüler, 0 abgegangen; Kollegium: 1 Lehrkräfte, 0 LiV, 0 Praktikum, "+
		"0 Sekretariat, 0 U-plus, 1 Fachbereich; ohne Zuordnung: 0") {
		t.Errorf("Leser Statistik fehlt oder falsch, log: %s", ausgabe)
	}
}

// ohneZuordnung ist ein Export mit einem Leser der Gruppe „Undefinierte Untergruppe" und seiner
// Ausleihe.
func ohneZuordnung() *altsoftware.Altbestand {
	return &altsoftware.Altbestand{
		Leser: []altsoftware.Leser{
			{ID: "1", Vorname: "Geheim", Nachname: "Person", Art: altsoftware.ArtSchueler, Klasse: "07H1"},
			{ID: "2", Vorname: "Auch", Nachname: "Geheim", Art: altsoftware.ArtUnbekannt, Klasse: "UNDEF",
				Gruppe: "Undefinierte Untergruppe", GruppeNr: "1"},
		},
		Ausleihen: []altsoftware.Ausleihe{{ID: "A", LeserID: "2"}},
	}
}

// Eine Gruppe ohne Zuordnung hält den Lauf an, bevor irgendetwas geschrieben ist. Belegt am
// Weg selbst: Der
// Lauf endet mit 1, legt kein Protokoll an und versucht keine Verbindung (die Adresse wäre nicht
// auflösbar, die Meldung „Datenbank" stünde im Log). Ausgegeben werden Gruppe und Zahlen, kein Name.
func TestLeserOhneZuordnungHaeltVorDemErstenSchreibenAn(t *testing.T) {
	t.Chdir(t.TempDir())
	var puffer bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&puffer)

	s := schalter{personen: true, ausleihen: true, bestand: true, datenbankURL: "postgres://nicht-erreichbar.invalid/x"}
	if code := uebertrage(s, ohneZuordnung()); code != rueckgabeAbgebrochen {
		t.Errorf("Rückgabe %d, erwartet %d (abgebrochen)", code, rueckgabeAbgebrochen)
	}
	ausgabe := puffer.String()
	if !strings.Contains(ausgabe, "Lesergruppe 1 „Undefinierte Untergruppe“ mit Kurzbezeichnung UNDEF: 1 Person, 1 Ausleihe") {
		t.Errorf("die Gruppe muss mit Zahlen genannt werden, log: %s", ausgabe)
	}
	for _, verboten := range []string{"Geheim", "Datenbank"} {
		if strings.Contains(ausgabe, verboten) {
			t.Errorf("%q hat im Log nichts zu suchen — Name oder Verbindungsversuch, log: %s", verboten, ausgabe)
		}
	}
	if _, err := os.Stat(protokollPfad); !os.IsNotExist(err) {
		t.Errorf("vor dem Halt darf kein Protokoll entstehen (%s): %v", protokollPfad, err)
	}
}

// TestTrockenlaufMeldetFehlendeZuordnung: Der Trockenlauf sagt voraus, ob der echte Lauf mit
// denselben Schaltern anhielte — mit -personen endet er dann mit 1. Ohne -personen betrifft die
// Gruppe nichts, der Lauf schreibt keine Person.
func TestTrockenlaufMeldetFehlendeZuordnung(t *testing.T) {
	defer log.SetOutput(log.Writer())
	log.SetOutput(&bytes.Buffer{})

	if code := zuordnungGeprueft(ohneZuordnung(), true); code != rueckgabeAbgebrochen {
		t.Errorf("mit -personen: Rückgabe %d, erwartet %d", code, rueckgabeAbgebrochen)
	}
	if code := zuordnungGeprueft(ohneZuordnung(), false); code != rueckgabeOK {
		t.Errorf("ohne -personen: Rückgabe %d, erwartet %d", code, rueckgabeOK)
	}
}

// TestTrockenlaufListetStandorte: Der Trockenlauf nennt jeden Wert, der als Standort ankäme,
// mit seiner Zahl — nur an dieser Liste fällt ein Verfasser ohne Komma auf.
func TestTrockenlaufListetStandorte(t *testing.T) {
	var puffer bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&puffer)

	trockenlauf(&altsoftware.Altbestand{
		Signaturen:       map[string]string{},
		Standortvermerke: map[string][]string{"1": {"LMF"}, "2": {"Louise Carleton-Gertsch"}},
		Exemplare: []altsoftware.Exemplar{
			{ID: "a", TitelID: "1"}, {ID: "b", TitelID: "1", Sonderstandort: "Lehrerschrank"},
			{ID: "c", TitelID: "2"},
		},
	})

	ausgabe := puffer.String()
	for _, zeile := range []string{
		"1 Exemplare mit eigenem Sonderstandort, 2 über den Vermerk am Titel; 1 Titel sind nur nach dem Vermerk Lernmittel",
		"Vermerke am Titel (2 Werte",
		"    1  LMF", "    1  Louise Carleton-Gertsch",
		"Sonderstandorte der Exemplare (1 Werte",
		"    1  Lehrerschrank",
	} {
		if !strings.Contains(ausgabe, zeile) {
			t.Errorf("im Trockenlauf fehlt %q, log: %s", zeile, ausgabe)
		}
	}
}

// Ein Lauf mit -ausleihen ohne -bestand oder -personen schrieb erst den Katalog und verwarf dann
// jede Ausleihe, weil Buch und Leser aus demselben Lauf fehlten. Er hält jetzt an, bevor er ein
// Protokoll anlegt oder die Datenbank anspricht.
func TestAusleihenOhneBestandOderPersonenHaeltVorDemSchreibenAn(t *testing.T) {
	for _, s := range []schalter{
		{ausleihen: true, bestand: true},
		{ausleihen: true, personen: true},
	} {
		if err := s.pruefeAusleihen(); err == nil {
			t.Errorf("pruefeAusleihen(%+v) = nil, erwartet einen Fehler", s)
		}
	}
	if err := (schalter{ausleihen: true, bestand: true, personen: true}).pruefeAusleihen(); err != nil {
		t.Errorf("pruefeAusleihen mit allen drei = %v, erwartet nil", err)
	}

	t.Chdir(t.TempDir())
	var puffer bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&puffer)
	s := schalter{ausleihen: true, bestand: true, datenbankURL: "postgres://nicht-erreichbar.invalid/x"}
	if code := uebertrage(s, ohneZuordnung()); code != rueckgabeAbgebrochen {
		t.Errorf("Rückgabe %d, erwartet %d (abgebrochen)", code, rueckgabeAbgebrochen)
	}
	if ausgabe := puffer.String(); !strings.Contains(ausgabe, "-ausleihen braucht") || strings.Contains(ausgabe, "Datenbank") {
		t.Errorf("log = %q, erwartet die Meldung zu -ausleihen und keinen Verbindungsversuch", ausgabe)
	}
	if _, err := os.Stat(protokollPfad); !os.IsNotExist(err) {
		t.Errorf("vor dem Halt darf kein Protokoll entstehen (%s): %v", protokollPfad, err)
	}
}

// Der Trockenlauf listet jeden Hinweis, der ankäme, und zählt die Spenden je Erwerbungsart: Einen
// Namen im Freitext und eine vertippte Nummer sieht nur, wer die Liste liest. Was ausgenommen ist,
// steht nicht in ihr.
func TestTrockenlaufListetHinweiseUndSpenden(t *testing.T) {
	var puffer bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&puffer)
	exemplare := "Buchungsnummer,Titel,Erwerbungsart,AusleihText,Bemerkung\n" +
		"1,1,901,\"1 CD\",\n2,1,902,\"1 CD\",\n3,1,,,\"verliehen an Erika Muster\"\n"
	pfad := bauePaketMit(t, "probe", altsoftware.PaketAngaben{
		Spenden: []string{"901", "99"}, Hinweise: true, KeinHinweis: []string{"verliehen an"},
	}, map[string][]byte{"exemplar.csv": []byte(exemplare)})
	t.Setenv(passwortVariable, "probe")
	ab, err := schalter{paket: pfad}.lesePaket()
	if err != nil {
		t.Fatalf("lesePaket: %v", err)
	}

	trockenlauf(ab)

	ausgabe := puffer.String()
	for _, zeile := range []string{
		"Spende nach der Erwerbungsart 901: 1 Exemplare ohne Eigentumsvermerk",
		"Spende nach der Erwerbungsart 99: 0 Exemplare ohne Eigentumsvermerk",
		"Hinweise am Exemplar:    3 in Altsoftware, 2 kommen mit, 1 mit einem ausgenommenen Text",
		"Hinweise (1 Werte", "    2  1 CD",
	} {
		if !strings.Contains(ausgabe, zeile) {
			t.Errorf("im Trockenlauf fehlt %q, log: %s", zeile, ausgabe)
		}
	}
	if strings.Contains(ausgabe, "Erika Muster") {
		t.Errorf("der Trockenlauf nennt den ausgenommenen Hinweis, log: %s", ausgabe)
	}
}

// bauePaket legt ein Paket mit einem Titel ohne Exemplar an und liefert seinen Pfad.
func bauePaket(t *testing.T, passwort string) string {
	t.Helper()
	return bauePaketMit(t, passwort, altsoftware.PaketAngaben{}, nil)
}

// bauePaketMit legt ein Paket mit den Angaben und den genannten Tabellen an; die übrigen sind leer.
func bauePaketMit(t *testing.T, passwort string, angaben altsoftware.PaketAngaben, eigene map[string][]byte) string {
	t.Helper()
	tabellen := map[string][]byte{}
	for _, q := range altsoftware.Quelltabellen() {
		tabellen[q.Datei()] = []byte("Buchungsnummer\n")
	}
	tabellen["titel.csv"] = []byte("Buchungsnummer,Haupttitel\n1,\"Ein Buch\"\n")
	maps.Copy(tabellen, eigene)
	angaben.Erstellt = time.Now()
	datei, err := altsoftware.BauePaket(altsoftware.PaketInhalt{Angaben: angaben, Tabellen: tabellen}, passwort)
	if err != nil {
		t.Fatalf("BauePaket: %v", err)
	}
	pfad := filepath.Join(t.TempDir(), "Uebernahme.altsoftware")
	if err := os.WriteFile(pfad, datei, 0o600); err != nil {
		t.Fatalf("Paket schreiben: %v", err)
	}
	return pfad
}

// Das Paket öffnet sich mit dem Passwort aus der Umgebung; was nicht passt, hält den Lauf an.
func TestLesePaket(t *testing.T) {
	defer log.SetOutput(log.Writer())
	log.SetOutput(&bytes.Buffer{})
	paket := bauePaket(t, "probe")
	t.Setenv(passwortVariable, "probe")

	ab, err := schalter{paket: paket}.lesePaket()
	if err != nil || len(ab.Titel) != 1 {
		t.Fatalf("lesePaket() = %v, erwartet einen Titel", err)
	}
	for _, pfad := range []string{"", paket + "x", t.TempDir()} {
		if _, err := (schalter{paket: pfad}).lesePaket(); err == nil {
			t.Errorf("lesePaket(%q) = nil, erwartet einen Fehler", pfad)
		}
	}

	t.Setenv(passwortVariable, "falsch")
	if _, err := (schalter{paket: paket}).lesePaket(); !errors.Is(err, altsoftware.ErrPaketPasswort) || !strings.Contains(err.Error(), passwortVariable) {
		t.Errorf("lesePaket mit falschem Passwort = %v, erwartet ErrPaketPasswort mit dem Namen der Variable", err)
	}
}
