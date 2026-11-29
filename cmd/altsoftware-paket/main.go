// Command altsoftware-paket baut am Arbeitsrechner die eine Datei, mit der Altsoftware an die Schule kommt:
// die Tabellen aus dem Datenmodell einer Excel-Mappe, die Ausweisnummern aus dem Etikettendruck
// „Barcode – Leser“ und die Fotos, verschlüsselt (altsoftware.BauePaket). Eingespielt wird sie im
// Programm oder mit altsoftware-altbestand -paket.
//
// Aufruf:
//
//	go run ./cmd/altsoftware-paket -mappe Mappe.xlsx -ausweise Etiketten.pdf -fotos Fotos.zip \
//	    -gruppe 'Gruppe ohne Art=Schüler' -ziel Uebernahme.altsoftware
//
// Am Ende nennt der Befehl das Passwort; es steht nirgends sonst. Ausgegeben werden Zählungen und
// Gruppennamen, kein Leser.
//
// Rückgabewerte: 0 – das Paket liegt da und ließ sich wieder öffnen; 1 – es wurde keins geschrieben.
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/altsoftwareexcel"
	"bibliothek/internal/pkg/closeutil"
)

type schalter struct {
	ausweise, fotos, ziel string
	mappen                werteliste
	keinStandort          werteliste
	gruppen               werteliste
	vermerke              werteliste
	spenden               werteliste
	hinweise              bool
	keinHinweis           werteliste
	kuerzel               bool
	schuelerMail, telefon bool
}

// lesertabelle ist, was das Werkzeug aus der Tabelle Leser liest.
type lesertabelle interface {
	Zeilen() int
	Text(zeile int, spalte string) string
}

// werteliste sammelt einen Schalter, der mehrfach stehen darf.
type werteliste []string

func (w *werteliste) String() string { return strings.Join(*w, ", ") }

func (w *werteliste) Set(wert string) error {
	*w = append(*w, wert)
	return nil
}

func main() {
	s := leseSchalter()
	if err := s.fuehreAus(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "FEHLER:", err)
		os.Exit(1)
	}
}

func leseSchalter() schalter {
	var s schalter
	flag.Var(&s.mappen, "mappe", "Excel-Mappe mit dem Datenmodell aus Altsoftware (mehrfach möglich; steht eine Tabelle in zweien, gilt die zuerst genannte)")
	flag.StringVar(&s.ausweise, "ausweise", "", "Etikettendruck „Barcode – Leser“ aller Leser (PDF)")
	flag.StringVar(&s.fotos, "fotos", "", "gepackter Fotoordner aus Altsoftware (ZIP); ohne ihn kommt das Paket ohne Fotos")
	flag.StringVar(&s.ziel, "ziel", "Uebernahme"+altsoftware.PaketEndung, "Datei, die entsteht")
	flag.Var(&s.keinStandort, "kein-standort", "Wert, der kein Standort ist (mehrfach möglich)")
	flag.Var(&s.gruppen, "gruppe", "Zuordnung „Untergruppe=Art“ für eine Lesergruppe ohne Art (mehrfach möglich)")
	flag.Var(&s.vermerke, "vermerk", "Zuordnung „Eigentumsvermerk=Topf“ für einen Vermerk, den nur diese Schule führt: land, schultraeger, spende oder leer (mehrfach möglich)")
	flag.Var(&s.spenden, "spende", "Nummer einer Erwerbungsart, die eine Spende ist (mehrfach möglich)")
	flag.BoolVar(&s.hinweise, "hinweise", false, "die Hinweise am Exemplar mitnehmen (Rückgabehinweis, Ausleihtext, Bemerkung); vorher lesen, ob sie Personen nennen")
	flag.Var(&s.keinHinweis, "kein-hinweis", "Textstelle; ein Hinweis, der sie enthält, kommt nicht mit (mehrfach möglich)")
	flag.BoolVar(&s.kuerzel, "kuerzel", false, "die Kürzel der Lehrkräfte (Titel am Leser) als LDAP-Kennung mitnehmen; damit können sie sich anmelden")
	flag.BoolVar(&s.schuelerMail, "schueler-mail", false, "die E-Mail der Schüler als Eltern-E-Mail mitnehmen; wem sie gehört, steht in Altsoftware nicht (Einwilligung nötig)")
	flag.BoolVar(&s.telefon, "telefon", false, "die Telefonnummern der Schüler mitnehmen (Einwilligung nötig)")
	flag.Parse()
	return s
}

// angaben sind die Entscheidungen des Aufrufs, wie sie im Paket stehen.
func (s schalter) angaben(erstellt time.Time) (altsoftware.PaketAngaben, error) {
	gruppen, err := altsoftware.LeseGruppenzuordnung(s.gruppen)
	if err != nil {
		return altsoftware.PaketAngaben{}, err
	}
	vermerke, err := altsoftware.LeseVermerkzuordnung(s.vermerke)
	if err != nil {
		return altsoftware.PaketAngaben{}, err
	}
	a := altsoftware.PaketAngaben{
		Erstellt: erstellt, KeinStandort: s.keinStandort, Gruppen: gruppen, Vermerke: vermerke,
		Spenden: s.spenden, Hinweise: s.hinweise, KeinHinweis: s.keinHinweis,
		Kuerzel: s.kuerzel, SchuelerMail: s.schuelerMail, Telefon: s.telefon,
	}
	return a, a.Pruefe()
}

func (s schalter) fuehreAus(ctx context.Context) error {
	if len(s.mappen) == 0 || s.ausweise == "" {
		return errors.New("-mappe und -ausweise werden gebraucht")
	}
	if _, err := os.Stat(s.ziel); err == nil {
		return fmt.Errorf("%s gibt es schon", s.ziel)
	}
	angaben, err := s.angaben(time.Now())
	if err != nil {
		return err
	}
	inhalt := altsoftware.PaketInhalt{Angaben: angaben}
	modell, schliesse, err := oeffneMappen(s.mappen)
	if err != nil {
		return err
	}
	defer schliesse()
	if inhalt.Tabellen, err = leseTabellen(modell); err != nil {
		return err
	}
	leser, err := modell.Lese("Leser")
	if err != nil {
		return err
	}
	if err := s.trageAusweiseEin(ctx, modell, leser, inhalt.Tabellen); err != nil {
		return err
	}
	if inhalt.Fotos, err = s.holeFotos(leser); err != nil {
		return err
	}
	return s.schreibe(inhalt)
}

// datenmodell ist, was das Werkzeug aus einer Mappe liest.
type datenmodell interface {
	HatTabelle(name string) bool
	Lese(name string) (altsoftwareexcel.Tabelle, error)
}

// mappen sind die Excel-Mappen eines Aufrufs. Die Schule lieferte ihre Tabellen auf zwei verteilt.
type mappen []datenmodell

// oeffneMappen öffnet die genannten Mappen; schliesse gibt ihre Dateien frei.
func oeffneMappen(pfade []string) (geoeffnet mappen, schliesse func(), err error) {
	var dateien []*os.File
	schliesse = func() {
		for _, d := range dateien {
			closeutil.Schliesse(d, "mappe")
		}
	}
	for _, pfad := range pfade {
		datei, err := os.Open(pfad) // #nosec G304 - Datei aus dem Aufruf
		if err != nil {
			schliesse()
			return nil, nil, err
		}
		dateien = append(dateien, datei)
		stand, err := datei.Stat()
		if err != nil {
			schliesse()
			return nil, nil, err
		}
		mappe, err := altsoftwareexcel.Oeffne(datei, stand.Size())
		if err != nil {
			schliesse()
			return nil, nil, fmt.Errorf("%s: %w", pfad, err)
		}
		geoeffnet = append(geoeffnet, mappe)
	}
	return geoeffnet, schliesse, nil
}

// HatTabelle sagt, ob eine der Mappen die Tabelle trägt.
func (m mappen) HatTabelle(name string) bool {
	return m[m.stelle(name)].HatTabelle(name)
}

// Lese liest die Tabelle aus der ersten Mappe, die sie trägt.
func (m mappen) Lese(name string) (altsoftwareexcel.Tabelle, error) {
	return m[m.stelle(name)].Lese(name)
}

// stelle ist die erste Mappe mit der Tabelle, sonst die zuerst genannte: Deren Meldung nennt, was fehlt.
func (m mappen) stelle(name string) int {
	for i, mappe := range m {
		if mappe.HatTabelle(name) {
			return i
		}
	}
	return 0
}

// leseTabellen gibt jede Tabelle der Übernahme als CSV aus.
func leseTabellen(modell mappen) (map[string][]byte, error) {
	tabellen := map[string][]byte{}
	for _, t := range altsoftware.Quelltabellen() {
		if t.Freiwillig && !modell.HatTabelle(t.Name) {
			continue
		}
		tabelle, err := modell.Lese(t.Name)
		if err != nil {
			return nil, err
		}
		var csv bytes.Buffer
		if err := tabelle.SchreibeCSV(&csv); err != nil {
			return nil, fmt.Errorf("tabelle %s: %w", t.Name, err)
		}
		tabellen[t.Datei()] = csv.Bytes()
	}
	fmt.Printf("Tabellen: %d\n", len(tabellen))
	return tabellen, nil
}

// trageAusweiseEin schreibt die Nummern aus dem Druck als FremdLeserNummer. Führt Altsoftware dort
// schon eigene, ist offen, welche Nummer auf der Karte steht, und das Werkzeug rät nicht.
func (s schalter) trageAusweiseEin(ctx context.Context, modell mappen, leser lesertabelle, tabellen map[string][]byte) error {
	if modell.HatTabelle("FremdLeserNummer") {
		fremd, err := modell.Lese("FremdLeserNummer")
		if err != nil {
			return err
		}
		if fremd.Zeilen() > 0 {
			return fmt.Errorf("FremdLeserNummer trägt schon %d Nummern; erst klären, welche auf der Karte steht", fremd.Zeilen())
		}
	}
	fmt.Println("Lese den Etikettendruck, das dauert einige Minuten …")
	druck, err := leseAusweise(ctx, s.ausweise)
	if err != nil {
		return err
	}
	fmt.Printf("Ausweise: %d auf %d Seiten; ohne Strichcode %d, mehrdeutig %d, Strichcodes ohne Leser %d, "+
		"Leser mit dem Strichcode eines anderen %d\n",
		len(druck.Nummern), druck.Seiten, druck.OhneCode, druck.Mehrdeutig, druck.Ungenutzt, druck.doppelt())
	if !druck.vollstaendig() {
		return errors.New("der Druck lässt sich nicht eindeutig lesen")
	}
	csv, ohneKarte := kartenCSV(leser, druck.Nummern)
	fmt.Printf("Leser ohne Karte im Druck: %d\n", ohneKarte)
	tabellen["fremdlesernummer.csv"] = csv
	return nil
}

// kartenCSV ordnet jedem Leser die Nummer seiner Karte zu (Leser = Buchungsnummer).
func kartenCSV(leser lesertabelle, nummern map[string]string) (csv []byte, ohneKarte int) {
	var b bytes.Buffer
	b.WriteString("FremdNummer,Leser\n")
	for zeile := range leser.Zeilen() {
		karte, ok := nummern[leser.Text(zeile, "Lesernummer")]
		if !ok {
			ohneKarte++
			continue
		}
		fmt.Fprintf(&b, "%q,%s\n", karte, leser.Text(zeile, "Buchungsnummer"))
	}
	return b.Bytes(), ohneKarte
}

func (s schalter) holeFotos(leser lesertabelle) (map[string][]byte, error) {
	if s.fotos == "" {
		fmt.Println("Fotos: keine (-fotos fehlt)")
		return nil, nil
	}
	archiv, err := zip.OpenReader(s.fotos)
	if err != nil {
		return nil, fmt.Errorf("fotos: %w", err)
	}
	defer closeutil.Schliesse(archiv, "fotos")
	b := leseFotos(&archiv.Reader, leser)
	fmt.Printf("Fotos: %d; Leser, deren Foto fehlt: %d; Dateien ohne Leser: %d; kein Bild: %d\n",
		len(b.Fotos), b.OhneDatei, b.OhneLeser, b.Unlesbar)
	return b.Fotos, nil
}

// schreibe baut das Paket und öffnet es wieder, bevor es auf die Platte kommt: Was die Übernahme
// nicht lesen könnte, soll hier auffallen und nicht in der Schule.
func (s schalter) schreibe(inhalt altsoftware.PaketInhalt) error {
	passwort := erzeugePasswort()
	datei, err := altsoftware.BauePaket(inhalt, passwort)
	if err != nil {
		return err
	}
	paket, err := altsoftware.OeffnePaket(datei, passwort)
	if err != nil {
		return fmt.Errorf("das fertige paket lässt sich nicht öffnen: %w", err)
	}
	ab, err := paket.Altbestand()
	if err != nil {
		return fmt.Errorf("die tabellen des pakets: %w", err)
	}
	if offen := altsoftware.OhneZuordnung(ab); len(offen) > 0 {
		for _, b := range offen {
			fmt.Println("  ohne Art:", b)
		}
		return errors.New("lesergruppen ohne Art; mit -gruppe 'Untergruppe=Art' zuordnen")
	}
	if err := os.WriteFile(s.ziel, datei, 0o600); err != nil {
		return err
	}
	// Ohne Wortlaut: Ein Vermerk ist Freitext und kann einen Personennamen tragen.
	if n := altsoftware.ZaehleUnbekannteVermerke(ab); n > 0 {
		fmt.Printf("Eigentumsvermerke, die keiner kennt (kommen nicht mit, siehe -vermerk): %d\n", n)
	}
	for _, z := range altsoftware.ZaehleSpenden(ab) {
		fmt.Printf("Spende nach der Erwerbungsart %s, ohne Eigentumsvermerk: %d Exemplare\n", z.Wert, z.Anzahl)
	}
	h := altsoftware.ZaehleHinweise(ab)
	fmt.Printf("Hinweise am Exemplar: %d in Altsoftware, %d kommen mit (siehe -hinweise), %d mit einer ausgenommenen Textstelle\n",
		h.InAltsoftware, h.Exemplare, h.Ausgenommen)
	l := altsoftware.ZaehleLeserangaben(ab)
	fmt.Printf("Leser: Telefon bei %d Schülern (siehe -telefon), E-Mail bei %d (siehe -schueler-mail), Bemerkung bei %d Lesern\n",
		l.Telefon, l.SchuelerMail, l.Bemerkung)
	fmt.Printf("Kürzel: %d werden zur Anmeldung, %d stehen bei mehr als einer Person und kommen nicht mit (siehe -kuerzel)\n",
		l.Kuerzel, l.KuerzelMehrfach)
	fmt.Printf("Inhalt: %d Titel, %d Exemplare, %d Leser, %d Ausleihen, %d Fotos\n",
		len(ab.Titel), len(ab.Exemplare), len(ab.Leser), len(ab.Ausleihen), paket.Angaben.Fotos)
	fmt.Printf("Paket: %s (%d MB)\nPasswort: %s\n", s.ziel, len(datei)>>20, passwort)
	return nil
}

// passwortZeichen lässt weg, was sich beim Abschreiben verwechselt (0 und O, 1, l und I).
const passwortZeichen = "abcdefghijkmnpqrstuvwxyz23456789"

// erzeugePasswort zieht ein Passwort aus vier Gruppen zu fünf Zeichen, hundert Bit.
func erzeugePasswort() string {
	zufall := make([]byte, 20)
	rand.Read(zufall) //nolint:errcheck // liefert nie einen Fehler (crypto/rand.Read)
	var b strings.Builder
	for i, z := range zufall {
		if i > 0 && i%5 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(passwortZeichen[int(z)%len(passwortZeichen)])
	}
	return b.String()
}
