package altsoftware

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

	"bibliothek/internal/pkg/leserart"

	"github.com/jackc/pgx/v5"
)

// Die Altdaten sind alles, was Altsoftware führt und wofür das Programm kein Feld hat. Jede Tabelle des Pakets
// kommt zeilengetreu mit: was an einer Person hängt, in leser.altdaten, alles andere als CSV in die Tabelle
// altdaten. Dort steht kein Leser: Die Auskunft und die Löschläufe finden ihn nur an der Leserzeile.

// altdatenJeTeil ist die Zahl der Zeilen je Teil einer Tabelle.
const altdatenJeTeil = 5000

// AltdatenBericht ist die Bilanz der Altdaten.
type AltdatenBericht struct {
	Tabellen   int
	Zeilen     int // in der Tabelle altdaten
	Leser      int // Personen mit eigenen Altdaten
	LeserZeile int // Zeilen, die bei ihnen stehen
	OhnePerson int // Zeilen über Personen, die es nicht mehr gibt; ohne deren Angaben in altdaten

	IstZeilen, IstLeser int
	AbgleichOK          bool
}

// lesernummerImText ist die Nummer eines Lesers im Text des Protokolls: „… an Leser 123“, „LNr: 123“ und
// von einer englischen Oberfläche „from reader 123“, „R-No:123“, „Change; No.: 123“, „Del-No. 123“.
var lesernummerImText = regexp.MustCompile(`((?:Leser|LNr|[Rr]eader|R-No|; No\.|Del-No\.)\s*:?\s*)\d+`)

type altdatenlauf struct {
	s        *schreiber
	ab       *Altbestand
	personen PersonenBericht
	bericht  *AltdatenBericht
	// jeLeser sammelt Leser → Tabelle → Zeilen.
	jeLeser map[string]map[string][]map[string]string
	leser   map[string]Leser
}

// schreibeAltdaten überträgt die Altdaten. Ein Altbestand ohne Paket hat keine.
func (s *schreiber) schreibeAltdaten(ctx context.Context, ab *Altbestand, personen PersonenBericht) (AltdatenBericht, error) {
	var b AltdatenBericht
	if ab.quelle == nil {
		b.AbgleichOK = true
		return b, nil
	}
	lauf := &altdatenlauf{s: s, ab: ab, personen: personen, bericht: &b,
		jeLeser: map[string]map[string][]map[string]string{}, leser: make(map[string]Leser, len(ab.Leser))}
	for _, l := range ab.Leser {
		lauf.leser[l.ID] = l
	}
	for _, t := range Quelltabellen() {
		if t.Verknuepft || !istVorhanden(ab.quelle, t.Datei()) {
			continue
		}
		if err := lauf.tabelle(ctx, t); err != nil {
			return b, fmt.Errorf("altdaten %s: %w", t.Name, err)
		}
	}
	if err := lauf.schreibeLeser(ctx); err != nil {
		return b, err
	}
	err := s.db.QueryRow(ctx, `SELECT (SELECT COALESCE(sum(zeilen), 0)::int FROM altdaten),
		(SELECT count(*)::int FROM leser WHERE altdaten IS NOT NULL)`).Scan(&b.IstZeilen, &b.IstLeser)
	if err != nil {
		return b, fmt.Errorf("der Abgleich der Altdaten schlug fehl: %w", err)
	}
	b.AbgleichOK = b.IstZeilen == b.Zeilen && b.IstLeser == b.Leser
	return b, nil
}

// tabelle verteilt die Zeilen einer Tabelle: an die Person, zu der sie gehören, sonst in Teile.
func (l *altdatenlauf) tabelle(ctx context.Context, t Quelltabelle) error {
	datei, err := l.ab.quelle.Open(t.Datei())
	if err != nil {
		return err
	}
	defer func() { _ = datei.Close() }() //nolint:errcheck
	leser := csv.NewReader(datei)
	leser.FieldsPerRecord, leser.LazyQuotes = -1, true
	kopf, err := leser.Read()
	if err != nil {
		return fmt.Errorf("kopfzeile unlesbar: %w", err)
	}
	teil := newAltdatenteil(t, kopf)
	for {
		satz, err := leser.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("zeile unlesbar: %w", err)
		}
		// Ein fehlendes Randfeld gilt als leer.
		satz = append(satz, make([]string, max(0, len(kopf)-len(satz)))...)
		if l.nimmLeserzeile(t, kopf, satz) {
			continue
		}
		if err := l.nimmZeile(ctx, &teil, satz); err != nil {
			return err
		}
	}
	l.bericht.Tabellen++
	return l.schreibeTeil(ctx, &teil)
}

// nimmZeile legt eine Zeile in den laufenden Teil und schreibt ihn, sobald er voll ist.
func (l *altdatenlauf) nimmZeile(ctx context.Context, teil *altdatenteil, satz []string) error {
	if err := teil.nimm(satz); err != nil {
		return err
	}
	if teil.zeilen < altdatenJeTeil {
		return nil
	}
	return l.schreibeTeil(ctx, teil)
}

// nimmLeserzeile legt eine Zeile zu ihrer Person. false heißt: Sie hängt an keiner, oder die Person gibt
// es nicht mehr; dann kommt sie ohne die Leserspalte in die Tabelle altdaten. Eine Zeile der Tabelle
// Leser ohne Person ist leer (ohneLeereLeser) und kommt nicht mit.
func (l *altdatenlauf) nimmLeserzeile(t Quelltabelle, kopf, satz []string) bool {
	spalte := slices.Index(kopf, t.Leser)
	if spalte < 0 {
		return false
	}
	leserID := strings.TrimSpace(satz[spalte])
	if _, da := l.personen.Zielleser[leserID]; !da {
		l.bericht.OhnePerson++
		return t.Name == tabelleLeser
	}
	weg := slices.Concat(GeheimeSpalten(), bedienspalten, t.Ohne)
	if t.Name == tabelleLeser {
		weg = append(weg, spaltenMitFeld(l.leser[leserID], l.personen.Zielleser[leserID])...)
	} else {
		weg = append(weg, t.Leser)
	}
	zeile := map[string]string{}
	for i, spalte := range kopf {
		if wert := altdatenText(satz[i]); wert != "" && !slices.Contains(weg, spalte) {
			zeile[spalte] = wert
		}
	}
	if l.jeLeser[leserID] == nil {
		l.jeLeser[leserID] = map[string][]map[string]string{}
	}
	l.jeLeser[leserID][t.Name] = append(l.jeLeser[leserID][t.Name], zeile)
	l.bericht.LeserZeile++
	return true
}

// tabelleLeser ist die Tabelle, aus der die Personen selbst kommen.
const tabelleLeser = "Leser"

// spaltenMitFeld sind die Spalten, deren Wert an der Person ein Feld hat. Sie stehen nicht noch einmal in
// den Altdaten: Wer ein Feld berichtigt oder leert, soll den alten Wert nicht ein zweites Mal finden.
func spaltenMitFeld(p Leser, ziel Zielleser) []string {
	spalten := []string{"Vorname", "Nachname", "Geburtsdatum", "Telefon", "Mobiltelefon", "Bemerkung", "Info", "Info2", "Info3"}
	schueler := leserart.IstSchueler(p.Art.zielArt())
	if schueler {
		spalten = append(spalten, "Adresse", "PLZ", "Ort")
	}
	if ziel.mitMail {
		spalten = append(spalten, "eMail")
	}
	if schueler && p.Sperrgrund != "" {
		spalten = append(spalten, "SperrenBegründung", "GesperrtAm")
	}
	return spalten
}

// schreibeLeser legt die gesammelten Zeilen an die Leser: eine Liste mit einem Eintrag je Person aus
// Altsoftware, damit beim Zusammenführen zweier Leser beide stehen bleiben.
func (l *altdatenlauf) schreibeLeser(ctx context.Context) error {
	tx, err := l.s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("konnte die Transaktion nicht öffnen: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() //nolint:errcheck
	for kennungen := range slices.Chunk(slices.Sorted(maps.Keys(l.jeLeser)), 500) {
		batch := &pgx.Batch{}
		for _, id := range kennungen {
			daten, err := json.Marshal([]any{l.jeLeser[id]})
			if err != nil {
				return fmt.Errorf("altdaten des Lesers %s: %w", id, err)
			}
			batch.Queue(`UPDATE leser SET altdaten = $2::jsonb WHERE id = $1`, l.personen.Zielleser[id].LeserID, string(daten))
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return fmt.Errorf("altdaten der Leser: %w", err)
		}
		l.bericht.Leser += len(kennungen)
	}
	return tx.Commit(ctx)
}

// altdatenteil sammelt die Zeilen eines Teils als CSV.
type altdatenteil struct {
	tabelle string
	kopf    []string
	spalten []int // die Spalten, die mitkommen
	nummer  int
	zeilen  int
	inhalt  bytes.Buffer
}

// newAltdatenteil wählt die Spalten, die mitkommen.
func newAltdatenteil(t Quelltabelle, kopf []string) altdatenteil {
	weg := slices.Concat(GeheimeSpalten(), bedienspalten, t.Ohne, t.Freitext)
	teil := altdatenteil{tabelle: t.Name, kopf: kopf}
	for i, spalte := range kopf {
		if !slices.Contains(weg, spalte) && (t.Leser == "" || spalte != t.Leser) {
			teil.spalten = append(teil.spalten, i)
		}
	}
	return teil
}

func (t *altdatenteil) nimm(satz []string) error {
	w := csv.NewWriter(&t.inhalt)
	if t.zeilen == 0 {
		if err := w.Write(t.auswahl(t.kopf)); err != nil {
			return err
		}
	}
	if err := w.Write(t.auswahl(satz)); err != nil {
		return err
	}
	t.zeilen++
	w.Flush()
	return w.Error()
}

// auswahl sind die Werte der Spalten, die mitkommen. Im Protokoll fehlt die Nummer des Lesers: Dort steht
// zu jeder Ausleihe, wer sie hatte.
func (t *altdatenteil) auswahl(satz []string) []string {
	werte := make([]string, len(t.spalten))
	for i, s := range t.spalten {
		werte[i] = altdatenText(satz[s])
		if t.tabelle == "Protokoll" {
			werte[i] = lesernummerImText.ReplaceAllString(werte[i], "$1")
		}
	}
	return werte
}

// altdatenText nimmt das Zeichen heraus, das PostgreSQL in keinem Text führt.
func altdatenText(wert string) string { return strings.ReplaceAll(wert, "\x00", "") }

func (l *altdatenlauf) schreibeTeil(ctx context.Context, t *altdatenteil) error {
	if t.zeilen == 0 {
		return nil
	}
	t.nummer++
	tag, err := l.s.db.Exec(ctx, `INSERT INTO altdaten (tabelle, teil, zeilen, inhalt) VALUES ($1, $2, $3, $4)`,
		t.tabelle, t.nummer, t.zeilen, t.inhalt.String())
	if err != nil {
		return err
	}
	l.bericht.Zeilen += t.zeilen * int(tag.RowsAffected())
	t.zeilen = 0
	t.inhalt.Reset()
	return nil
}
