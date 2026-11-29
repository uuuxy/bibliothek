package altsoftware

import (
	"archive/zip"
	"bytes"
	"errors"
	"io/fs"
	"slices"
	"testing"
	"time"

	"bibliothek/internal/backupkrypto"

	"github.com/google/go-cmp/cmp"
)

const probePasswort = "probe-passwort-des-pakets"

// probePaket ist ein kleines Paket: ein Titel, ein Schüler, eine Gruppe ohne Art, die beim Bauen
// zugeordnet wurde, und ein Foto.
func probePaket(t *testing.T) PaketInhalt {
	t.Helper()
	dateien := schreibeExport(t, map[string]string{
		dateiTitel: "Buchungsnummer,Haupttitel,Umfang,Rueckgabehinweis,Reihe\n17,\"Ein Buch\",\"96 S.\",\"neu 2001\",7\n",
		dateiReihe: "Buchungsnummer,Reihe\n7,\"Musterreihe\"\n",
		dateiExemplar: "Buchungsnummer,Titel,Exemplarnummer,Sonderstandort,Eigentumsvermerk,Erwerbungsart,AusleihText,Bemerkung\n" +
			"1,17,101,\"Kein Standort\",\"Musterkreis\",901,\"1 CD\",\"\"\n2,17,102,\"Regal 1\",\"\",901,\"\",\"von Anna Probe\"\n",
		dateiLeser: "Buchungsnummer,Lesernummer,Vorname,Nachname,Lesergruppe,Telefon,Bemerkung,Titel\n" +
			"5,2001,\"Anna\",\"Probe\",30,\"06000 1234\",\"Laptop\",\"PRO\"\n",
		dateiLeserUG:          "Buchungsnummer,KurzBez,Untergruppe\n30,\"Probe\",\"Probegruppe\"\n",
		dateiSchlagworte:      "Buchungsnummer,SuchWort\n11,\"Meer\"\n",
		dateiSchlagZuord:      "Buchungsnummer,Titel,Schlagwort\n1,17,11\n",
		dateiInteressenkreise: "Buchungsnummer,Interessenskreis\n21,\"Abenteuer\"\n",
		dateiIntZuMed:         "Buchungsnummer,Titel,Interessenskreis\n1,17,21\n",
	})
	inhalt := PaketInhalt{
		Angaben: PaketAngaben{Erstellt: time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC),
			KeinStandort: []string{"Kein Standort"}, Gruppen: Gruppenzuordnung{"Probegruppe": "Schüler"},
			Vermerke: Vermerkzuordnung{"Musterkreis": "schultraeger"},
			Spenden:  []string{"901"}, Hinweise: true, KeinHinweis: []string{"Probe"},
			Kuerzel: true, SchuelerMail: true, Telefon: true},
		Tabellen: map[string][]byte{}, Fotos: map[string][]byte{"5": probeFoto("anna").Data},
	}
	namen, err := fs.Glob(dateien, "*.csv")
	if err != nil {
		t.Fatalf("Export lesen: %v", err)
	}
	for _, name := range namen {
		if inhalt.Tabellen[name], err = fs.ReadFile(dateien, name); err != nil {
			t.Fatalf("Export lesen: %v", err)
		}
	}
	return inhalt
}

// Was ins Paket kommt, kommt heraus: Tabellen, Fotos und die Entscheidungen des Bauens, die der
// Lauf anwendet, ohne dass jemand sie noch einmal trifft.
func TestPaketHinUndZurueck(t *testing.T) {
	datei, err := BauePaket(probePaket(t), probePasswort)
	if err != nil {
		t.Fatalf("BauePaket: %v", err)
	}
	for _, klartext := range []string{"Anna", "Ein Buch", "Probegruppe"} {
		if bytes.Contains(datei, []byte(klartext)) {
			t.Errorf("%q steht lesbar im Paket", klartext)
		}
	}
	p, err := OeffnePaket(datei, probePasswort)
	if err != nil {
		t.Fatalf("OeffnePaket: %v", err)
	}
	want := probePaket(t).Angaben
	want.Fassung, want.Fotos = paketFassung, 1
	if diff := cmp.Diff(want, p.Angaben); diff != "" {
		t.Errorf("Angaben (-erwartet +ist):\n%s", diff)
	}
	ab, err := p.Altbestand()
	if err != nil {
		t.Fatalf("Altbestand: %v", err)
	}
	if len(ab.Titel) != 1 || len(ab.Exemplare) != 2 || len(ab.Leser) != 1 {
		t.Fatalf("Altbestand = %d Titel, %d Exemplare, %d Leser, erwartet 1, 2, 1",
			len(ab.Titel), len(ab.Exemplare), len(ab.Leser))
	}
	if ab.Exemplare[0].Sonderstandort != "" || ab.Exemplare[1].Sonderstandort != "Regal 1" {
		t.Errorf("Sonderstandorte = %q und %q, erwartet den ersten ausgenommen",
			ab.Exemplare[0].Sonderstandort, ab.Exemplare[1].Sonderstandort)
	}
	if n := ZaehleUnbekannteVermerke(ab); n != 0 {
		t.Errorf("%d Eigentumsvermerke unbekannt, erwartet keinen nach der Zuordnung des Pakets", n)
	}
	if a, b := ab.eigentumVon(ab.Exemplare[0]), ab.eigentumVon(ab.Exemplare[1]); a.Gespendet || !b.Gespendet {
		t.Errorf("Spende = %v und %v, erwartet nur das Exemplar ohne Vermerk", a.Gespendet, b.Gespendet)
	}
	if b := ZaehleHinweise(ab); b.Exemplare != 2 || b.Ausgenommen != 1 {
		t.Errorf("Hinweise = %d mit, %d ausgenommen, erwartet 2 und 1 nach der Entscheidung des Pakets", b.Exemplare, b.Ausgenommen)
	}
	// Der Hinweis am Titel steht an jedem Exemplar, seine übrigen Angaben stehen am Titel.
	if diff := cmp.Diff([][]string{{"1 CD", "neu 2001"}, {"von Anna Probe", "neu 2001"}},
		[][]string{ab.Exemplare[0].Hinweise, ab.Exemplare[1].Hinweise}); diff != "" {
		t.Errorf("Hinweise der Exemplare (-erwartet +ist):\n%s", diff)
	}
	if diff := cmp.Diff(map[string]string{"altsoftware_umfang": "96 S.", "altsoftware_hinweis": "neu 2001", "altsoftware_reihe": "Musterreihe"},
		ab.Titel[0].Angaben); diff != "" {
		t.Errorf("Angaben am Titel (-erwartet +ist):\n%s", diff)
	}
	if l := ab.Leser[0]; l.Telefon != "06000 1234" || l.Bemerkung != "Laptop" || l.Kuerzel != "PRO" {
		t.Errorf("Leser = Telefon %q, Bemerkung %q, Kürzel %q", l.Telefon, l.Bemerkung, l.Kuerzel)
	}
	if want := (leserregel{Kuerzel: true, SchuelerMail: true, Telefon: true}); ab.leserregel != want {
		t.Errorf("Regel der Leser = %+v, erwartet %+v", ab.leserregel, want)
	}
	if ab.Leser[0].Art != ArtSchueler {
		t.Errorf("Art des Lesers = %d, erwartet Schüler nach der Zuordnung des Pakets", ab.Leser[0].Art)
	}
	if !slices.Equal(ab.Schlagworte.JeTitel["17"], []string{"Meer"}) || !slices.Equal(ab.Interessenkreise.JeTitel["17"], []string{"Abenteuer"}) {
		t.Errorf("Schlagworte %v und Interessenkreise %v, erwartet je das Wort des Titels 17",
			ab.Schlagworte.JeTitel, ab.Interessenkreise.JeTitel)
	}
	foto, err := fs.ReadFile(ab.Fotos, "5.webp")
	if err != nil || !bytes.Equal(foto, probeFoto("anna").Data) {
		t.Errorf("Foto des Lesers 5 = %d Byte, %v, erwartet das verpackte", len(foto), err)
	}
}

// Ein Paket ohne Fotos läuft wie eine Übernahme aus CSVs: Der Schritt der Fotos entfällt.
func TestPaketOhneFotos(t *testing.T) {
	inhalt := probePaket(t)
	inhalt.Fotos = nil
	datei, err := BauePaket(inhalt, probePasswort)
	if err != nil {
		t.Fatalf("BauePaket: %v", err)
	}
	p, err := OeffnePaket(datei, probePasswort)
	if err != nil {
		t.Fatalf("OeffnePaket: %v", err)
	}
	ab, err := p.Altbestand()
	if err != nil || ab.Fotos != nil {
		t.Errorf("Altbestand = Fotos %v, %v, erwartet keine", ab.Fotos, err)
	}
}

// Wer das Passwort vertippt, erfährt das; wer die falsche Datei wählt, auch, sogar wenn sie
// verschlüsselt ist und das Passwort passt.
func TestOeffnePaketNenntWasNichtPasst(t *testing.T) {
	datei, err := BauePaket(probePaket(t), probePasswort)
	if err != nil {
		t.Fatalf("BauePaket: %v", err)
	}
	sicherung, err := backupkrypto.Verschluessele(probePasswort, []byte("-- pg_dump"))
	if err != nil {
		t.Fatalf("Verschluessele: %v", err)
	}
	beschaedigt := bytes.Clone(datei)
	beschaedigt[len(beschaedigt)/2] ^= 1
	for name, f := range map[string]struct {
		datei    []byte
		passwort string
		want     error
	}{
		"falsches Passwort": {datei, "ein anderes", ErrPaketPasswort},
		"leeres Passwort":   {datei, "", ErrPaketPasswort},
		"beschädigt":        {beschaedigt, probePasswort, ErrPaketPasswort},
		"keine Paketdatei":  {[]byte("PK\x03\x04 eine Excel-Datei"), probePasswort, ErrKeinPaket},
		"leer":              {nil, probePasswort, ErrKeinPaket},
		"eine Sicherung":    {sicherung, probePasswort, ErrKeinPaket},
	} {
		if _, err := OeffnePaket(f.datei, f.passwort); !errors.Is(err, f.want) {
			t.Errorf("OeffnePaket(%s) = %v, erwartet %v", name, err, f.want)
		}
	}
}

// Ein Paket einer anderen Fassung liest das Programm nicht mit dem Wissen von heute, und ein Archiv
// ohne Angaben ist kein Paket.
func TestOeffnePaketLehntFremdeFassungAb(t *testing.T) {
	for name, dateien := range map[string]map[string]string{
		"Fassung 2":      {paketAngaben: `{"fassung": 2}`},
		"ohne Angaben":   {"irgendwas.txt": "x"},
		"Angaben kaputt": {paketAngaben: `{"fassung": `},
	} {
		var puffer bytes.Buffer
		archiv := zip.NewWriter(&puffer)
		for datei, inhalt := range dateien {
			w, err := archiv.Create(datei)
			if err != nil {
				t.Fatalf("Archiv bauen: %v", err)
			}
			if _, err := w.Write([]byte(inhalt)); err != nil {
				t.Fatalf("Archiv bauen: %v", err)
			}
		}
		if err := archiv.Close(); err != nil {
			t.Fatalf("Archiv bauen: %v", err)
		}
		datei, err := backupkrypto.Verschluessele(probePasswort, puffer.Bytes())
		if err != nil {
			t.Fatalf("Verschluessele: %v", err)
		}
		if _, err := OeffnePaket(datei, probePasswort); !errors.Is(err, ErrKeinPaket) {
			t.Errorf("OeffnePaket(%s) = %v, erwartet ErrKeinPaket", name, err)
		}
	}
}
