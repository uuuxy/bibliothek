package repository

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/leserart"

	"github.com/jackc/pgx/v5"
)

// Zwei Datensätze, ein Mensch. Ohne Schüler-ID im LUSD-Export entsteht bei einer
// Namensänderung oder Datumskorrektur ein zweiter Datensatz (Abgänger + Neuanlage,
// siehe internal/lusd/paarung.go für den Fang beim Import). Fällt das erst später auf — das
// Kind steht mit dem alten Ausweis an der Theke und gilt als gesperrter Abgänger — führt
// diese Funktion beide Zeilen zu einer zusammen. Sie ist das Sicherheitsnetz hinter der
// Vorschau-Paarung und gilt genauso für Dubletten aus Handanlage + Import.
//
// Regeln:
//   - Das Ziel bleibt: dieselbe UUID, derselbe Barcode — Ausweis und Historie gelten weiter.
//   - Die Quelle geht auf: Ausleihen, Schäden, Vormerkungen, Foto und Protokollspuren
//     wandern zum Ziel, danach wird die Zeile endgültig gelöscht (kein Papierkorb — eine
//     wiederherstellbare Hülle wäre die dritte Wahrheit über dieselbe Person).
//   - LUSD bleibt führend: Die Stammdaten kommen von dem Datensatz, den ein LUSD-Export
//     zuletzt bestätigt hat (lusd_bestaetigt_am); ein aktiver Datensatz schlägt dabei
//     einen Abgänger (fuehrend); leere Felder füllt der andere auf.
//   - Das Ziel ist danach aktiv (kein Abgänger). Eine automatische Abgänger-Sperre fällt,
//     sofern keine Vorgänge offen sind; eine manuelle Sperre bleibt.

var (
	// ErrZusammenfuehrenGleich meldet: Ziel und Quelle sind derselbe Datensatz.
	ErrZusammenfuehrenGleich = errors.New("ziel und quelle sind derselbe datensatz")
	// ErrZusammenfuehrenNichtGefunden meldet: einer der beiden fehlt oder liegt im Papierkorb.
	ErrZusammenfuehrenNichtGefunden = errors.New("schüler nicht gefunden oder gelöscht")
	// ErrZusammenfuehrenAnonymisiert meldet: ein anonymisierter Datensatz trägt keine Person mehr.
	ErrZusammenfuehrenAnonymisiert = errors.New("anonymisierte datensätze lassen sich nicht zusammenführen")

	// ErrZusammenfuehrenVerschiedeneArten hält die Grenze zwischen Schüler und Kollegium: Die
	// Schreibwege arbeiten auf der Tabelle `leser` (damit ein doppelt stehender Kollege
	// reparierbar ist), und ohne die Grenze ließe sich ein Kollege mit einem Schüler
	// verschmelzen. Das Ergebnis wäre nicht falsch, sondern unrettbar: Zusammenführen löscht
	// die Quelle, und welche Angaben zu wem gehörten, steht danach nur noch im Rückweg-Eintrag.
	//
	// Die Grenze verläuft am Schüler, nicht an der Art: Lehrkraft und LiV sind zwei
	// Schreibweisen für denselben Personenkreis und dürfen sich treffen (die Selbstanmeldung
	// legt jeden als „lehrkraft" an, auch eine LiV).
	ErrZusammenfuehrenVerschiedeneArten = errors.New("ein schüler lässt sich nicht mit einem kollegen zusammenführen")
	// ErrZusammenfuehrenZweiKonten meldet: Beide Datensätze haben ein Zugangskonto. Über den
	// Namen erkennt die Route die Abweisung und nennt den Grund statt einer Störung.
	ErrZusammenfuehrenZweiKonten = errors.New("beide datensätze haben ein eigenes zugangskonto")
)

// PlatzhalterDomain ist die Domäne der Ersatzadressen aus der Übernahme. Sie
// steht hier und nicht in internal/altsoftware, weil dieses Paket altsoftware nicht importieren
// darf — altsoftware importiert repository, ein Zyklus wäre die Folge. Die Übernahme hält
// ihre eigene Konstante dagegen (internal/altsoftware/platzhalter_domain_test.go), damit ein
// Umbenennen nicht still eine der beiden Seiten stehen lässt.
const PlatzhalterDomain = "@altsoftware.invalid"

// ZusammenfuehrenAuftrag benennt die beiden Datensätze. Das Abgangsjahr rechnet das
// Zusammenführen aus der übernommenen Klasse, mit derselben Regel wie die Handanlage
// (AbgaengerJahr); zwei Ehemalige behalten das ihre (schreibeZusammengefuehrtesZiel).
type ZusammenfuehrenAuftrag struct {
	ZielID, QuelleID string
	// BearbeiterID: wer zusammenführt — steht am Rückweg-Eintrag (audit_log); leer = SYSTEM.
	BearbeiterID string
	// PruefeKonto entscheidet über jedes Konto an den beiden Zeilen, bevor eines wandert, den
	// Namen des Ziels bekommt oder als Platzhalter fällt: dieselbe Kontoregel wie beim Löschen
	// (LegeLeserInPapierkorb). Sein Fehler bricht ab, ohne etwas zu ändern.
	PruefeKonto func(KontoDerLeserzeile) error
}

// ZusammenfuehrenErgebnis ist das, was die Oberfläche nach dem Zusammenführen zeigt:
// der verbliebene Datensatz und was zu ihm gewandert ist.
type ZusammenfuehrenErgebnis struct {
	ZielID        string `json:"ziel_id"`
	BarcodeID     string `json:"barcode_id"`
	Vorname       string `json:"vorname"`
	Nachname      string `json:"nachname"`
	Klasse        string `json:"klasse"`
	QuelleBarcode string `json:"quelle_barcode"`
	Ausleihen     int64  `json:"ausleihen"`
	Schaeden      int64  `json:"schaeden"`
	Vormerkungen  int64  `json:"vormerkungen"`
	// DoppelteVormerkungen: Titel, die beide vorgemerkt hatten (die weniger fortgeschrittene fällt,
	// UNIQUE titel_id, schueler_id) oder einer vorgemerkt und der andere ausgeliehen.
	DoppelteVormerkungen int64 `json:"doppelte_vormerkungen"`
	// NachbuchMeldungen: Meldungen der Theke, in denen die Quelle stand.
	NachbuchMeldungen int64 `json:"nachbuch_meldungen"`
	// Konto: der Zugang, den das Zusammenführen wieder geöffnet hat (schalteKontoMitAbgang).
	Konto *GeschaltetesKonto `json:"-"`
}

// zusammenfuehrenZeile sind die Felder, die beim Zusammenführen entschieden werden.
type zusammenfuehrenZeile struct {
	id, barcode, vorname, nachname, klasse             string
	geburtsdatum, eintritt                             *time.Time
	strasse, hausnummer, plz, ort, elternEmail, lusdID *string
	telefon, bemerkung, altdaten                       *string
	bestaetigtAm                                       *time.Time
	anonymisiert                                       bool
	gesperrt, manuellGesperrt, abgaenger               bool
	sperrgrund                                         *string
	abgaengerSeit, letzterVorgang                      *time.Time
	abgaengerJahr                                      int
	art                                                string
}

// istKollege sagt, auf welcher Seite der Schüler-Grenze diese Zeile steht.
func (z *zusammenfuehrenZeile) istKollege() bool { return !leserart.IstSchueler(z.art) }

func ladeZusammenfuehrenZeile(ctx context.Context, tx pgx.Tx, id string) (*zusammenfuehrenZeile, error) {
	z := &zusammenfuehrenZeile{}
	// COALESCE auf barcode_id, klasse und abgaenger_jahr: Die Abfrage läuft auf `leser` und
	// kommt auch an einem Kollegen vorbei, und der hat keines der drei (die NOT-NULL-Pflicht
	// hängt an der Art). Die Felder der Struktur sind einfache Typen; ohne COALESCE endet das
	// Zusammenführen an der ersten Kollegenzeile mit "cannot scan NULL into *string".
	//
	// Der Rückweg steht im UPDATE (schreibeZusammengefuehrtesZiel): Dort werden dieselben drei
	// Spalten an der Art wieder auf NULL gesetzt. Ein leerer String in `klasse` wäre ein
	// Fehler: Die Spalte hat einen Fremdschlüssel auf klassen(name), und eine Klasse "" gibt es
	// nicht.
	err := tx.QueryRow(ctx, `
		SELECT id, COALESCE(barcode_id, ''), vorname, nachname, COALESCE(klasse, ''),
		       geburtsdatum, schul_eintritt_am,
		       strasse, hausnummer, plz, ort, eltern_email, telefon, bemerkung, altdaten::text, lusd_id, lusd_bestaetigt_am,
		       anonymized_at IS NOT NULL,
		       ist_gesperrt, COALESCE(is_manually_blocked, false), ist_abgaenger, block_reason,
		       abgaenger_seit, letzter_vorgang_am, COALESCE(abgaenger_jahr, 0), art
		FROM leser WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(
		&z.id, &z.barcode, &z.vorname, &z.nachname, &z.klasse, &z.geburtsdatum, &z.eintritt,
		&z.strasse, &z.hausnummer, &z.plz, &z.ort, &z.elternEmail, &z.telefon, &z.bemerkung, &z.altdaten, &z.lusdID, &z.bestaetigtAm,
		&z.anonymisiert, &z.gesperrt, &z.manuellGesperrt, &z.abgaenger, &z.sperrgrund,
		&z.abgaengerSeit, &z.letzterVorgang, &z.abgaengerJahr, &z.art)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrZusammenfuehrenNichtGefunden
	}
	if err != nil {
		return nil, err
	}
	if z.anonymisiert {
		return nil, ErrZusammenfuehrenAnonymisiert
	}
	return z, nil
}

// fuehrend sagt, wessen Stammdaten gelten. Erst der Status: Ein aktiver Datensatz
// schlägt einen Abgänger — der Abgänger ist per Definition der Stand, den die LUSD
// nicht mehr kennt (typisch: Kind umbenannt, an der Theke von Hand neu angelegt, alter
// Datensatz wegen des Ausweises behalten). Sind beide aktiv oder beide Abgänger, gilt
// die jüngere LUSD-Bestätigung; ohne Bestätigung oder bei Gleichstand bleibt das Ziel
// führend — es ist der Datensatz, den der Admin bewusst behalten will.
func fuehrend(ziel, quelle *zusammenfuehrenZeile) (*zusammenfuehrenZeile, *zusammenfuehrenZeile) {
	if ziel.abgaenger != quelle.abgaenger {
		if quelle.abgaenger {
			return ziel, quelle
		}
		return quelle, ziel
	}
	if quelle.bestaetigtAm != nil && (ziel.bestaetigtAm == nil || quelle.bestaetigtAm.After(*ziel.bestaetigtAm)) {
		return quelle, ziel
	}
	return ziel, quelle
}

func erster(a, b *string) *string {
	if a != nil && strings.TrimSpace(*a) != "" {
		return a
	}
	if b != nil && strings.TrimSpace(*b) != "" {
		return b
	}
	return nil
}

// ersteLUSDID ist die LUSD-ID zweier Datensätze. Eine Herkunftsmarke aus der bisherigen Bibliothekssoftware verdrängt sie nicht, auch wenn
// ihr Datensatz führt: Der andere wird gelöscht, und der nächste LUSD-Import fände die Person nicht mehr.
func ersteLUSDID(a, b *string) *string {
	if !hatEchteLUSDID(a) && hatEchteLUSDID(b) {
		return b
	}
	return erster(a, b)
}

// beide hängt zwei Freitexte aneinander: Eine Bemerkung des zweiten Datensatzes hat kein Feld, das
// sie füllen könnte, und ginge neben einer des ersten sonst verloren.
func beide(a, b *string) *string {
	x, y := erster(a, nil), erster(b, nil)
	if x == nil || y == nil || strings.TrimSpace(*x) == strings.TrimSpace(*y) {
		return erster(a, b)
	}
	text := strings.TrimSpace(*x) + "; " + strings.TrimSpace(*y)
	return &text
}

// FuehreLeserZusammen führt quelle in ziel auf — in einer Transaktion, mit beiden
// Zeilen gesperrt. Reihenfolge ist Schutz: Erst wandern die Fremdschlüssel, dann fällt
// die Quelle, erst dann bekommt das Ziel die Stammdaten — sonst kollidierten Name +
// Geburtsdatum bzw. lusd_id am partiellen Unique-Index, solange die Quelle noch lebt.
func FuehreLeserZusammen(ctx context.Context, pool db.Pool, a ZusammenfuehrenAuftrag) (*ZusammenfuehrenErgebnis, error) {
	if a.ZielID == a.QuelleID {
		return nil, ErrZusammenfuehrenGleich
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer db.Verwerfe(ctx, tx)

	// Beide Zeilen in fester Reihenfolge sperren (kleinere UUID zuerst), damit zwei
	// gleichzeitige Zusammenführungen derselben Paare sich nicht gegenseitig verklemmen.
	erste, zweite := a.ZielID, a.QuelleID
	if zweite < erste {
		erste, zweite = zweite, erste
	}
	zeilen := map[string]*zusammenfuehrenZeile{}
	for _, id := range []string{erste, zweite} {
		z, err := ladeZusammenfuehrenZeile(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		zeilen[id] = z
	}
	ziel, quelle := zeilen[a.ZielID], zeilen[a.QuelleID]
	if ziel.istKollege() != quelle.istKollege() {
		return nil, ErrZusammenfuehrenVerschiedeneArten
	}
	if err := pruefeKontenDerLeserzeilen(ctx, tx, a.PruefeKonto, erste, zweite); err != nil {
		return nil, err
	}

	erg := &ZusammenfuehrenErgebnis{ZielID: ziel.id, BarcodeID: cmp.Or(ziel.barcode, quelle.barcode), QuelleBarcode: quelle.barcode}
	gewandert, err := verschiebeVorgaenge(ctx, tx, ziel.id, quelle.id, erg)
	if err != nil {
		return nil, err
	}
	if err := schreibeRueckwegEintrag(ctx, tx, rueckwegEintrag{
		BearbeiterID: a.BearbeiterID,
		Ziel:         ziel,
		Quelle:       quelle,
		Gewandert:    gewandert,
	}); err != nil {
		return nil, err
	}
	tag, err := tx.Exec(ctx, `DELETE FROM leser WHERE id = $1`, quelle.id)
	if err != nil {
		return nil, fmt.Errorf("quelle löschen: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return nil, ErrZusammenfuehrenNichtGefunden
	}

	f, o := fuehrend(ziel, quelle)
	erg.Vorname, erg.Nachname, erg.Klasse = f.vorname, f.nachname, f.klasse
	if erg.Konto, err = schreibeZusammengefuehrtesZiel(ctx, tx, zusammengefuehrtesZiel{
		ZielID:        ziel.id,
		Fuehrend:      f,
		Andere:        o,
		AbgaengerJahr: AbgaengerJahr(f.klasse),
		Quelle:        quelle,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return erg, nil
}

// gewanderteVorgaenge sind die Zeilen, die beim Zusammenführen den Schüler gewechselt
// haben — der Rückweg-Eintrag hält sie fest, damit sich ein falsches Paar von Hand
// wieder trennen lässt.
type gewanderteVorgaenge struct {
	Ausleihen, Schadensfaelle, Vormerkungen, VormerkungenDoppelt []string
	Bescheide                                                    []string
	// NachbuchMeldungen: Meldungen, in denen die Quelle als Ausleiher
	// oder Vorbesitzer stand.
	NachbuchMeldungen []string
	// Konten: Zugangskonten, deren Verknüpfung von der Quelle auf das
	// Ziel gezogen ist. Normalerweise leer — ein Schüler hat kein Konto.
	Konten []string
	// PlatzhalterKonten: Konten unter der Platzhalter-Domäne, die beim Zusammenführen
	// entfallen sind. Sie stehen im Rückweg-Eintrag, weil hier als einziger Stelle des
	// Vorgangs ein Konto gelöscht wird — ohne den Eintrag wäre nicht mehr zu sehen, dass
	// es eines gab.
	PlatzhalterKonten []string
	Foto              bool
	// ZielFotoGewichen: das Ziel hatte ein älteres Foto, das dem jüngeren der Quelle
	// gewichen ist — der Rückweg weiß dann, dass ein Foto verloren ist.
	ZielFotoGewichen bool
}

// verschiebeVorgaenge hängt alles, was an der Quelle hängt, an das Ziel: Vorgänge (FK),
// das Foto (das jüngere von beiden) und die Protokollspuren, über die die
// Art.-15-Auskunft und die DSGVO-Tilgung den Schüler finden (details->>'schueler_id',
// datensatz_id) — dieselben Schlüssel wie in SpurTilgungen. Von zwei Vormerkungen auf
// denselben Titel bleibt die fortgeschrittenere (UNIQUE titel_id, schueler_id).
func verschiebeVorgaenge(ctx context.Context, tx pgx.Tx, ziel, quelle string, erg *ZusammenfuehrenErgebnis) (*gewanderteVorgaenge, error) {
	g := &gewanderteVorgaenge{}
	var freigaben []freigewordenesExemplar
	// Erst die Ausleihen, dann die Exemplare im Abholfach (invarianten.md, Sperrreihenfolge): Die
	// Schadensmeldung sperrt eine Ausleihe und danach ihr Exemplar.
	var err error
	if g.Ausleihen, err = ladeIDs(ctx, tx, `UPDATE ausleihen SET schueler_id = $1 WHERE schueler_id = $2 RETURNING id`, ziel, quelle); err != nil {
		return nil, fmt.Errorf("ausleihen verschieben: %w", err)
	}
	if err = sperreAbholfach(ctx, tx, `schueler_id IN ($1, $2)`, ziel, quelle); err != nil {
		return nil, err
	}
	// Dublette auf denselben Titel: Es bleibt die weiter fortgeschrittene Vormerkung
	// (abholbereit vor wartend), bei Gleichstand die ältere, dann die des Ziels — egal,
	// auf welcher Seite sie steht. Sonst verlöre das Kind den bereitgestellten Platz. Lag auch
	// für die andere ein Exemplar bereit, bekommt es der Nächste in der Warteschlange.
	if g.VormerkungenDoppelt, freigaben, err = loescheDoppelteVormerkungen(ctx, tx, `
		WITH paar AS (
			SELECT v.id, v.schueler_id, v.titel_id, v.erstellt_am,
			       CASE WHEN v.status = 'abholbereit' THEN 2 ELSE 1 END AS rang
			FROM vormerkungen v WHERE v.schueler_id IN ($1, $2)
		)
		DELETE FROM vormerkungen d USING paar v, paar w
		WHERE d.id = v.id AND v.titel_id = w.titel_id AND v.schueler_id <> w.schueler_id
		  AND (v.rang < w.rang
		       OR (v.rang = w.rang AND v.erstellt_am > w.erstellt_am)
		       OR (v.rang = w.rang AND v.erstellt_am = w.erstellt_am AND v.schueler_id = $2))
		RETURNING d.id, CASE WHEN d.status = 'abholbereit' THEN d.bereitgestellt_exemplar_id::text END,
		          d.titel_id::text`, ziel, quelle); err != nil {
		return nil, fmt.Errorf("doppelte vormerkungen: %w", err)
	}
	if g.Schadensfaelle, err = ladeIDs(ctx, tx, `UPDATE schadensfaelle SET schueler_id = $1 WHERE schueler_id = $2 RETURNING id`, ziel, quelle); err != nil {
		return nil, fmt.Errorf("schadensfälle verschieben: %w", err)
	}
	if g.Vormerkungen, err = ladeIDs(ctx, tx, `UPDATE vormerkungen SET schueler_id = $1 WHERE schueler_id = $2 RETURNING id`, ziel, quelle); err != nil {
		return nil, fmt.Errorf("vormerkungen verschieben: %w", err)
	}
	if err = loescheErfuellteVormerkungenUndRueckeNach(ctx, tx, freigaben, &g.VormerkungenDoppelt, `v.schueler_id = $1`, ziel); err != nil {
		return nil, fmt.Errorf("zusammenführen: %w", err)
	}
	erg.DoppelteVormerkungen = int64(len(g.VormerkungenDoppelt))
	// Der Bescheid hängt per SET NULL: Bliebe er stehen, machte der DELETE der Quelle ihn
	// still personenlos — weg aus der Akte und der Auskunft des Ziels, und die Tilgung
	// (sie sucht über schueler_id) fände Name und Anschrift im Snapshot nie mehr. Der
	// Snapshot selbst bleibt, wie er ist: Er zeigt, an wen der Brief damals ging.
	if g.Bescheide, err = ladeIDs(ctx, tx, `UPDATE schadensersatz_bescheide SET schueler_id = $1 WHERE schueler_id = $2 RETURNING id`, ziel, quelle); err != nil {
		return nil, fmt.Errorf("bescheide verschieben: %w", err)
	}
	// Nachbuch-Meldungen hängen per SET NULL: Blieben sie stehen, machte der
	// DELETE der Quelle sie still personenlos — die Meldung zeigte kein Kind mehr.
	if g.NachbuchMeldungen, err = ladeIDs(ctx, tx, `UPDATE nachbuch_meldungen SET ausleiher_schueler_id = CASE WHEN ausleiher_schueler_id = $2 THEN $1 ELSE ausleiher_schueler_id END, vorbesitzer_schueler_id = CASE WHEN vorbesitzer_schueler_id = $2 THEN $1 ELSE vorbesitzer_schueler_id END WHERE ausleiher_schueler_id = $2 OR vorbesitzer_schueler_id = $2 RETURNING id`, ziel, quelle); err != nil {
		return nil, fmt.Errorf("nachbuch-meldungen verschieben: %w", err)
	}
	erg.NachbuchMeldungen = int64(len(g.NachbuchMeldungen))
	if err = verschiebeZugangskonto(ctx, tx, ziel, quelle, g); err != nil {
		return nil, err
	}
	erg.Ausleihen, erg.Schaeden, erg.Vormerkungen = int64(len(g.Ausleihen)), int64(len(g.Schadensfaelle)), int64(len(g.Vormerkungen))
	// Foto: Es kommt nie aus der LUSD, also gibt es keinen „führenden" Datensatz dafür; das
	// jüngere Foto gewinnt, egal auf welcher Seite. Hat das Ziel ein älteres, weicht es; der
	// Rückweg-Eintrag hält fest, ob das Quell-Foto gewandert ist.
	gewichen, err := tx.Exec(ctx, `DELETE FROM schueler_fotos z WHERE z.schueler_id = $1
		AND EXISTS (SELECT 1 FROM schueler_fotos q WHERE q.schueler_id = $2 AND q.aktualisiert_am > z.aktualisiert_am)`, ziel, quelle)
	if err != nil {
		return nil, fmt.Errorf("älteres foto weichen lassen: %w", err)
	}
	g.ZielFotoGewichen = gewichen.RowsAffected() == 1
	fotos, err := ladeIDs(ctx, tx, `UPDATE schueler_fotos SET schueler_id = $1 WHERE schueler_id = $2
		AND NOT EXISTS (SELECT 1 FROM schueler_fotos WHERE schueler_id = $1) RETURNING schueler_id`, ziel, quelle)
	if err != nil {
		return nil, fmt.Errorf("foto verschieben: %w", err)
	}
	g.Foto = len(fotos) == 1
	// Die Kennung in den Details wandert in jedem Eintrag, gleich zu welcher Tabelle: Auch die
	// Spur einer gelöschten Forderung oder Vormerkung trägt sie, und die Tilgung sucht danach.
	for _, sql := range []string{
		`UPDATE audit_log SET details = jsonb_set(details, '{schueler_id}', to_jsonb($1::text))
			WHERE details->>'schueler_id' = $2`,
		`UPDATE audit_log SET datensatz_id = $1::uuid WHERE tabelle = 'schueler' AND datensatz_id = $2::uuid`,
		`UPDATE audit_logs SET details = jsonb_set(details, '{schueler_id}', to_jsonb($1::text))
			WHERE details->>'schueler_id' = $2`,
	} {
		if _, err := tx.Exec(ctx, sql, ziel, quelle); err != nil {
			return nil, fmt.Errorf("protokollspuren umschlüsseln: %w", err)
		}
	}
	return g, nil
}

// verschiebeZugangskonto hängt das Konto der Quelle an das Ziel. Zeigt eine
// Anmeldung auf die Quelle, muss sie nach dem Zusammenführen auf das Ziel zeigen — sonst macht
// der DELETE der Quelle sie still leserlos, und die Person könnte sich anmelden, ohne ihre
// Bücher zu sehen.
//
// Haben beide Seiten ein Konto, wird nicht geraten: uniq_benutzer_leser verbietet zwei
// Anmeldungen auf einer Leserzeile, und welche der beiden bleiben soll, ist eine
// Entscheidung über zwei Menschen. Lieber ein klarer Abbruch als eine
// Constraint-Meldung, die niemand liest.
//
// Eine Ausnahme, und nur diese: ein Konto unter der Platzhalter-Domäne. Es ist kein
// Zugang, sondern Füllmaterial — die Übernahme aus der bisherigen Bibliothekssoftware braucht für jedes Konto
// eine Adresse, die Leserdatei dort führt aber keine (internal/altsoftware:
// schreiber_personen.go). Die Domäne ist nach RFC 2606 dauerhaft reserviert, kein
// Mailserver löst sie auf — mit dieser Adresse kommt am Schul-Mailserver niemand hinein.
// Trägt das Konto eine LDAP-Kennung, meldet sich damit jemand am Verzeichnisdienst an: Dann
// ist es ein Zugang wie jeder andere (IstZugangskonto) und weicht nicht.
//
// Ohne die Räumung stünde der Abbruch genau dort, wo „das ist dieselbe Person"
// gebraucht wird: Eine übernommene Lehrkraft, die sich selbst anmeldet, hat dann ein
// Platzhalter-Konto und ein echtes — zwei Konten, aber nur ein Zugang.
//
// Die Bedingung ist eng: Geräumt wird nur, wenn die andere Seite ein echtes Konto hat.
// Stehen zwei Platzhalter gegeneinander (zwei Zeilen aus der bisherigen Bibliothekssoftware derselben Person), bleibt
// der Abbruch — dort ist nichts zu retten und nichts zu entscheiden, was diese Schicht
// wüsste.
func verschiebeZugangskonto(ctx context.Context, tx pgx.Tx, ziel, quelle string, g *gewanderteVorgaenge) error {
	var err error
	if g.PlatzhalterKonten, err = ladeIDs(ctx, tx, `
		DELETE FROM benutzer b
		 WHERE b.leser_id IN ($1, $2)
		   AND lower(b.email) LIKE '%'||$3 AND b.ldap_kennung IS NULL
		   AND EXISTS (SELECT 1 FROM benutzer a
		                WHERE a.leser_id IN ($1, $2) AND a.leser_id <> b.leser_id
		                  AND (lower(a.email) NOT LIKE '%'||$3 OR a.ldap_kennung IS NOT NULL))
		RETURNING b.id`, ziel, quelle, PlatzhalterDomain); err != nil {
		return fmt.Errorf("platzhalter-konto räumen: %w", err)
	}

	var zielKonto, quelleKonto bool
	if err := tx.QueryRow(ctx, `SELECT
			EXISTS (SELECT 1 FROM benutzer WHERE leser_id = $1),
			EXISTS (SELECT 1 FROM benutzer WHERE leser_id = $2)`, ziel, quelle).Scan(&zielKonto, &quelleKonto); err != nil {
		return fmt.Errorf("zugangskonten prüfen: %w", err)
	}
	if zielKonto && quelleKonto {
		return ErrZusammenfuehrenZweiKonten
	}
	if g.Konten, err = ladeIDs(ctx, tx,
		`UPDATE benutzer SET leser_id = $1, aktualisiert_am = NOW() WHERE leser_id = $2 RETURNING id`,
		ziel, quelle); err != nil {
		return fmt.Errorf("zugangskonto verschieben: %w", err)
	}
	return nil
}

// ladeIDs führt ein Statement mit RETURNING aus und sammelt die Kennungen.
func ladeIDs(ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]string, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// rueckwegEintrag bündelt die Angaben des Rückweg-Eintrags. Ziel und Quelle sind
// typgleich — als Positionsargumente wären sie stumm vertauschbar.
type rueckwegEintrag struct {
	BearbeiterID string
	Ziel         *zusammenfuehrenZeile
	Quelle       *zusammenfuehrenZeile
	Gewandert    *gewanderteVorgaenge
}

// schreibeRueckwegEintrag hält in audit_log (tabelle='schueler', datensatz_id=Ziel)
// fest, was das Zusammenführen unumkehrbar macht: die vollständigen Stammdaten der
// Quelle, den Stand des Ziels davor und die Kennungen aller gewanderten Zeilen. Ohne
// diesen Eintrag wäre ein falsch bestätigtes Paar nicht mehr zu trennen (Raster-
// frage 10, Rückweg). Der Eintrag entsteht in derselben Transaktion — kein Fenster,
// in dem die Quelle weg ist und die Spur fehlt. Lebenszyklus: Wird das Ziel später
// anonymisiert, ersetzt SpurTilgungen dieses Objekt als Ganzes — die Klardaten der
// Quelle leben nicht länger als die des Ziels.
func schreibeRueckwegEintrag(ctx context.Context, tx pgx.Tx, p rueckwegEintrag) error {
	details, err := json.Marshal(map[string]any{
		"action":             "zusammenfuehren",
		"aufgeloest_id":      p.Quelle.id,
		"aufgeloest_barcode": p.Quelle.barcode,
		"quelle":             stammdatenSnapshot(p.Quelle),
		"ziel_vorher":        stammdatenSnapshot(p.Ziel),
		"gewandert": map[string]any{
			"ausleihen": p.Gewandert.Ausleihen, "schadensfaelle": p.Gewandert.Schadensfaelle,
			"vormerkungen": p.Gewandert.Vormerkungen, "vormerkungen_doppelt_geloescht": p.Gewandert.VormerkungenDoppelt,
			"bescheide": p.Gewandert.Bescheide, "nachbuch_meldungen": p.Gewandert.NachbuchMeldungen,
			"konten": p.Gewandert.Konten,
			"foto":   p.Gewandert.Foto, "ziel_foto_gewichen": p.Gewandert.ZielFotoGewichen,
			// Das einzige, was der Vorgang löscht statt umzuhängen — steht deshalb im
			// Rückweg, auch wenn es kein Zugang war.
			"platzhalter_konten": p.Gewandert.PlatzhalterKonten,
		},
	})
	if err != nil {
		return fmt.Errorf("rückweg-eintrag: %w", err)
	}
	var bearbeiter *string
	akteur := "SYSTEM"
	if p.BearbeiterID != "" {
		bearbeiter, akteur = &p.BearbeiterID, "USER"
	}
	tag, err := tx.Exec(ctx, `INSERT INTO audit_log (tabelle, aktion, datensatz_id, bearbeiter_id, akteur, details)
		VALUES ('schueler', 'ZUSAMMENGEFUEHRT', $1::uuid, $2, $3, $4::jsonb)`, p.Ziel.id, bearbeiter, akteur, string(details))
	if err != nil {
		return fmt.Errorf("rückweg-eintrag schreiben: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return errors.New("rückweg-eintrag nicht geschrieben")
	}
	return nil
}

func stammdatenSnapshot(z *zusammenfuehrenZeile) map[string]any {
	datum := func(t *time.Time) any {
		if t == nil {
			return nil
		}
		return t.Format("2006-01-02")
	}
	zeit := func(t *time.Time) any {
		if t == nil {
			return nil
		}
		return t.Format(time.RFC3339)
	}
	return map[string]any{
		"id": z.id, "barcode_id": z.barcode, "vorname": z.vorname, "nachname": z.nachname, "klasse": z.klasse,
		"geburtsdatum": datum(z.geburtsdatum), "schul_eintritt_am": datum(z.eintritt),
		"strasse": z.strasse, "hausnummer": z.hausnummer, "plz": z.plz, "ort": z.ort, "eltern_email": z.elternEmail,
		"telefon": z.telefon, "bemerkung": z.bemerkung,
		"lusd_id": z.lusdID, "lusd_bestaetigt_am": zeit(z.bestaetigtAm),
		"ist_gesperrt": z.gesperrt, "is_manually_blocked": z.manuellGesperrt, "block_reason": z.sperrgrund,
		"ist_abgaenger": z.abgaenger, "abgaenger_seit": zeit(z.abgaengerSeit), "abgaenger_jahr": z.abgaengerJahr,
	}
}
