package altsoftware

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"bibliothek/internal/pkg/leserart"
	"bibliothek/internal/repository"
	"bibliothek/internal/uebernahme"

	"github.com/jackc/pgx/v5"
)

// PersonenBericht ist die Bilanz des Personenteils.
type PersonenBericht struct {
	QuellLeser    int
	Leer          int // ohne Namen und ohne Ausleihe, nicht übernommen (ohneLeereLeser)
	Schueler      int
	Kollegium     int // jede Leserzeile im Kollegium, mit Konto oder ohne (leserart.HatKonto)
	Uebersprungen int // an einem Fehler gescheiterte
	Gesperrt      int // Schüler, die Altsoftware sperrt und die gesperrt ankommen
	SperreKollege int // gesperrt in Altsoftware, aber im Kollegium: das Programm sperrt Kollegen nicht
	Vorhanden     int // im Kollegium, an ein Konto gehängt, das schon bestand (vorhandenesKonto)
	Kuerzel       int // Konten, die ihr Kürzel als LDAP-Kennung bekamen
	KuerzelOffen  int // Kürzel, die nicht mitkamen, weil sie nicht genau einer Person gehören

	IstSchueler  int
	IstKollegium int
	AbgleichOK   bool

	// Zielleser bildet Altsoftware-Leser → Ziel ab. Der Ausleihteil braucht sie.
	Zielleser map[string]Zielleser
}

// Zielleser ist die Leserzeile, an der die Ausleihen einer übernommenen Person hängen.
type Zielleser struct {
	LeserID string
	// IstSchueler trennt nur noch die Zählung im Bericht und die Dauerleihe.
	IstSchueler bool
	// vorhanden: Das Konto der Person stand schon da; unklar: welches, war nicht zu entscheiden.
	// kuerzel ist die Kennung, die ein neues bekam.
	vorhanden, unklar bool
	kuerzel           string
	// mitMail: Die E-Mail aus Altsoftware steht an der Person oder an ihrem Konto.
	mitMail bool
}

// Der DSGVO-Rahmen dieses Imports, bewusst eng gefasst:
//
// Übernommen werden Name, Klasse, Ausweisnummer, Geburtsdatum und Anschrift. Das Geburtsdatum ist
// nicht Beiwerk, sondern der Schlüssel gegen Doppelanlage: unique_schueler_name_gebdatum
// greift nur, wenn es gesetzt ist — ohne es legt der spätere LUSD-Import dieselben
// Schüler ein zweites Mal an.
//
// Die Anschrift steht auf Mahnung und Rechnung. Bis zum ersten LUSD-Import ist Altsoftware ihre einzige
// Quelle, für Ehemalige bleibt sie es. Altsoftware führt Straße und Hausnummer in einem Feld; sie
// kommen so in die Straße, wie aus dem Bericht All_Inklusiv der LUSD, der sie später ersetzt.
// Das Kollegium führt keine (chk_leser_anschrift_nur_schueler); was Altsoftware davon führt, steht in den
// Altdaten der Person (altdaten.go).
//
// Das Telefon hat jeder Leser. Für die E-Mail des Schülers führt das Programm die der Eltern; wem die
// in Altsoftware gehört, steht dort nicht.
const sqlSchuelerEinfuegen = `
	INSERT INTO schueler
		(barcode_id, vorname, nachname, klasse, geburtsdatum,
		 abgaenger_jahr, ist_abgaenger, lusd_id, erstellt_am, strasse, plz, ort,
		 telefon, eltern_email, bemerkung)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
	RETURNING id`

// benutzer.email ist NOT NULL UNIQUE, im Altbestand aber bei so gut wie allen Lehrkräften
// leer. Ein Platzhalter muss also her, und er muss unzustellbar sein: .invalid ist nach
// RFC 2606 dauerhaft reserviert und wird von keinem Mailserver aufgelöst. Ein erfundener
// Wert unter der Schuldomäne ginge dagegen irgendwann an eine echte, fremde Person.
//
// Diese Adresse ist auch der Grund, warum importierte Lehrkräfte trotzdem aktiv=true
// bekommen dürfen: Die Anmeldung läuft ausschließlich über IMAP gegen den Schul-
// Mailserver (internal/auth/imap.go), und altsoftware-1234@altsoftware.invalid gibt es dort nicht.
// Login und Ausweis sind damit über das richtige Feld getrennt — nicht über aktiv, das
// die Omnibox für die Ausweis-Suche braucht.
const platzhalterDomain = "@altsoftware.invalid"

// Das Konto trägt weder Ausweis noch Personenart; beides gehört zur Leserzeile, die der
// Trigger trg_benutzer_hat_leserzeile mit anlegt und deren ID hier zurückkommt. Mit einem Kürzel
// meldet sich die Person am Verzeichnisdienst an, ohne am Mailserver.
const sqlKontoEinfuegen = `
	INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, erstellt_am, anmeldeverfahren, ldap_kennung)
	VALUES ($1,$2,$3,'kollegium',$4,$5, CASE WHEN $6::text = '' THEN 'imap' ELSE 'ldap' END, NULLIF($6::text, ''))
	RETURNING leser_id`

const sqlLeserzeileNachtragen = `
	UPDATE leser SET barcode_id = COALESCE($1, barcode_id), art = $2, bemerkung = COALESCE(bemerkung, $4),
		telefon = COALESCE(telefon, $5), geburtsdatum = COALESCE(geburtsdatum, $6::date)
	WHERE id = $3`

// Praktikum und Fachbereich bekommen kein Konto (leserart.HatKonto), nur die Leserzeile, an
// der ihre Ausleihen hängen. Eine Platzhalter-Adresse brauchen sie nicht, weil sie sich nicht
// anmelden.
const sqlLeserOhneKontoEinfuegen = `
	INSERT INTO leser (barcode_id, vorname, nachname, art, erstellt_am, bemerkung, telefon, geburtsdatum)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	RETURNING id`

// schreibePersonen überträgt jeden Leser: Schüler (auch „Abgegangen" und „Im Ausland") in
// die Schülerdatei, alle anderen ins Kollegium.
//
// Ein Leser ohne Art (OhneZuordnung) hält den Lauf an, bevor die erste Person geschrieben
// ist. Bei Personendaten ist eine falsch einsortierte Zeile schlimmer als eine fehlende —
// aber eine fehlende nimmt ihre Ausleihen mit, und das Buch gilt als verfügbar. Deshalb
// weder raten noch auslassen: zuordnen, dann laufen.
func (s *schreiber) schreibePersonen(ctx context.Context, ab *Altbestand) (PersonenBericht, error) {
	bericht := PersonenBericht{
		QuellLeser: len(ab.Leser),
		Leer:       ab.LeereLeser,
		Zielleser:  make(map[string]Zielleser, len(ab.Leser)),
	}
	if offen := OhneZuordnung(ab); len(offen) > 0 {
		return bericht, fmt.Errorf("leser ohne zuordnung, es wurde keine person geschrieben: %v", offen)
	}

	vorherS, vorherK, err := s.zaehlePersonen(ctx)
	if err != nil {
		return bericht, err
	}

	lauf := &personenlauf{s: s, bericht: &bericht,
		belegteAusweise: map[string]bool{}, verbrauchteAusweise: map[string]bool{},
		belegteMails: map[string]bool{}, buchBarcodes: map[string]bool{},
		karten: ab.Ausweisnummern, mehrereKarten: map[string]bool{},
	}
	for _, id := range ab.AusweisMehrfach {
		lauf.mehrereKarten[id] = true
	}
	if err := lauf.belegeVor(ctx); err != nil {
		return bericht, err
	}
	if err := lauf.konten.bereiteVor(ctx, s.db, ab.Leser); err != nil {
		return bericht, err
	}
	if err := lauf.verarbeiteAlle(ctx, ab.Leser); err != nil {
		return bericht, err
	}

	nachherS, nachherK, err := s.zaehlePersonen(ctx)
	if err != nil {
		return bericht, fmt.Errorf("der Abgleich nach der Übernahme schlug fehl: %w", err)
	}
	bericht.IstSchueler, bericht.IstKollegium = nachherS-vorherS, nachherK-vorherK
	// Wer an ein vorhandenes Konto gehängt ist, bringt keine Leserzeile mit: Sie stand schon da.
	bericht.AbgleichOK = bericht.IstSchueler == bericht.Schueler &&
		bericht.IstKollegium == bericht.Kollegium-bericht.Vorhanden
	return bericht, nil
}

// zaehlePersonen zählt die Leserzeilen, nicht die Konten, weil Praktikum und Fachbereich ohne
// Konto ankommen.
func (s *schreiber) zaehlePersonen(ctx context.Context) (schueler, kollegium int, err error) {
	err = s.db.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM leser WHERE art = 'schueler'),
		       (SELECT count(*) FROM leser WHERE art <> 'schueler')
	`).Scan(&schueler, &kollegium)
	if err != nil {
		return 0, 0, fmt.Errorf("konnte die Personen nicht zählen: %w", err)
	}
	return schueler, kollegium, nil
}

type personenlauf struct {
	s               *schreiber
	bericht         *PersonenBericht
	belegteAusweise map[string]bool
	// verbrauchteAusweise hält die Ersatzvergabe aus jeder Nummer heraus, die schon einmal an
	// einer Leserzeile stand — auch im Papierkorb, auch ausgeschieden —, jede
	// A-Nummer zusätzlich ohne führende Nullen (sqlVerbrauchteAusweise). Die eigene Karte einer
	// Person prüft nur belegteAusweise: Sie gehört dieser Person.
	verbrauchteAusweise map[string]bool
	belegteMails        map[string]bool
	// buchBarcodes sind für Ausweise gesperrt: Die Theke löst eine Nummer ohne Vorsilbe
	// zuerst als Buch auf (verarbeiteOhneVorsilbe).
	buchBarcodes map[string]bool
	// karten bildet Leser → Kartennummer des Ausweises ab (FremdLeserNummer);
	// mehrereKarten nennt die Leser, für die Altsoftware mehr als eine Karte führt.
	karten        map[string]string
	mehrereKarten map[string]bool
	// konten kennt die Konten, die schon bestanden, und vergibt die Kürzel (konten.go).
	konten kontenlauf
}

// belegeVor liest die schon vergebenen Ausweisnummern und Adressen ein — dieselbe
// Vorsichtsmaßnahme wie bei den Barcodes: Eine Kollision mit vorhandenen Zeilen kostet
// sonst die ganze Person.
func (p *personenlauf) belegeVor(ctx context.Context) error {
	// Schüler und Kollegium stehen in einer Tabelle: eine Abfrage für alle Ausweisnummern.
	if err := p.lade(ctx, `SELECT barcode_id FROM leser WHERE deleted_at IS NULL AND barcode_id IS NOT NULL`, p.belegteAusweise); err != nil {
		return err
	}
	// Die Ersatznummer erfindet dieser Lauf selbst; sie darf keine sein, die schon einmal einer
	// Person gehörte.
	if err := p.lade(ctx, sqlVerbrauchteAusweise, p.verbrauchteAusweise); err != nil {
		return err
	}
	// Die Bücher stehen zu diesem Zeitpunkt schon da: Der Lauf schreibt den Bestand vor den
	// Personen (cmd/altsoftware-altbestand).
	if err := p.lade(ctx, `SELECT barcode_id FROM buecher_exemplare WHERE barcode_id IS NOT NULL`, p.buchBarcodes); err != nil {
		return err
	}
	return p.lade(ctx, `SELECT lower(email) FROM benutzer`, p.belegteMails)
}

func (p *personenlauf) lade(ctx context.Context, sql string, ziel map[string]bool) error {
	rows, err := p.s.db.Query(ctx, sql)
	if err != nil {
		return fmt.Errorf("konnte die vorhandenen Personen nicht lesen: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var wert string
		if err := rows.Scan(&wert); err != nil {
			return fmt.Errorf("konnte die vorhandenen Personen nicht lesen: %w", err)
		}
		ziel[wert] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("konnte die vorhandenen Personen nicht lesen: %w", err)
	}
	return nil
}

func (p *personenlauf) verarbeiteAlle(ctx context.Context, leser []Leser) error {
	for i := 0; i < len(leser); i += p.s.opt.BatchGroesse {
		ende := min(i+p.s.opt.BatchGroesse, len(leser))
		if err := p.verarbeiteBatch(ctx, leser[i:ende]); err != nil {
			return fmt.Errorf("abgebrochen ab Leser %s: %w", leser[i].ID, err)
		}
	}
	return nil
}

func (p *personenlauf) verarbeiteBatch(ctx context.Context, batch []Leser) error {
	tx, err := p.s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("konnte die Transaktion nicht öffnen: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() //nolint:errcheck

	for _, l := range batch {
		if err := p.verarbeitePerson(ctx, tx, l); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("der COMMIT schlug fehl – keine Person dieses Batches wurde geschrieben: %w", err)
	}
	return nil
}

func (p *personenlauf) verarbeitePerson(ctx context.Context, tx pgx.Tx, l Leser) error {
	var neu Zielleser
	erg, err := uebernahme.ImSavepoint(ctx, tx, "altsoftware_id="+l.ID, func(sp pgx.Tx) error {
		var innerErr error
		if neu, innerErr = p.schreibePerson(ctx, sp, l); innerErr != nil {
			return innerErr
		}
		return p.sperre(ctx, sp, l, neu)
	})
	if err != nil {
		return err
	}
	if !erg.Uebernommen {
		p.bericht.Uebersprungen++
		p.s.prot.Fehler(l.ID, l.Lesernummer,
			"Person übersprungen: "+uebernahme.BeschreibeFehler(erg.Zurueckgerollt))
		return nil
	}

	p.bericht.Zielleser[l.ID] = neu
	if neu.IstSchueler {
		p.bericht.Schueler++
	} else {
		p.bericht.Kollegium++
		p.bucheKonto(l, neu)
	}
	switch {
	case l.Sperrgrund == "":
	case neu.IstSchueler:
		p.bericht.Gesperrt++
	default:
		p.bericht.SperreKollege++
		p.s.prot.Warnung(l.ID, l.Lesernummer,
			"in Altsoftware gesperrt; das Programm sperrt Kollegen nicht, die Sperre ist nicht übernommen")
	}
	return nil
}

// sperre sperrt einen Schüler, den Altsoftware sperrt, über die Tür der Akte
// (repository.SetzeSperreVonHand), im Savepoint der Person: Scheitert die Sperre, fehlt die
// Person, statt ungesperrt anzukommen. Kollegen sperrt das Programm nicht (Tür der Akte).
func (p *personenlauf) sperre(ctx context.Context, tx pgx.Tx, l Leser, neu Zielleser) error {
	if l.Sperrgrund == "" || !neu.IstSchueler {
		return nil
	}
	if _, err := repository.SetzeSperreVonHand(ctx, tx, neu.LeserID, true, l.Sperrgrund); err != nil {
		return fmt.Errorf("beim Sperren des Lesers %s: %w", l.ID, err)
	}
	return nil
}

// schreibePerson legt die Person nach ihrer Art an: Schüler in die Schülerdatei, im Kollegium
// mit Konto, wo eines dazugehört (leserart.HatKonto), sonst nur die Leserzeile. Die
// Altsoftware-Gruppe steht als Art an der Leserzeile (zielArt).
func (p *personenlauf) schreibePerson(ctx context.Context, tx pgx.Tx, l Leser) (Zielleser, error) {
	ziel := l.Art.zielArt()
	switch {
	case leserart.IstSchueler(ziel):
		return p.schreibeSchueler(ctx, tx, l)
	case leserart.HatKonto(ziel):
		return p.schreibeLehrkraft(ctx, tx, l)
	case ziel != "":
		return p.schreibeOhneKonto(ctx, tx, l)
	}
	// schreibePersonen lässt keinen Leser ohne Art herein (OhneZuordnung); kommt doch einer
	// an, bricht der Lauf ab, statt ihn irgendwo einzusortieren.
	return Zielleser{}, fmt.Errorf("leser %s hat keine art (%d)", l.ID, l.Art)
}

func (p *personenlauf) schreibeSchueler(ctx context.Context, tx pgx.Tx, l Leser) (Zielleser, error) {
	jahr, rueckfall := p.abgangsjahr(l)

	var geburtsdatum *time.Time
	if g, ok := geburtsdatumAus(l.Geburtsdatum, p.s.opt.Jetzt); ok {
		geburtsdatum = &g
	}

	// lusd_id trägt die Herkunft: Ohne eine wiedererkennbare Marke wäre nach dem Import nicht mehr
	// feststellbar, welche Zeilen aus Altsoftware stammen — die Wiederholungssperre in PruefeZielbestand
	// hängt daran.
	herkunft := "altsoftware:" + l.ID

	adresse := p.elternMail(l)
	var id string
	err := tx.QueryRow(ctx, sqlSchuelerEinfuegen,
		p.ausweis(l), p.kuerze(l, "vorname", l.Vorname, uebernahme.MaxMedientyp),
		p.kuerze(l, "nachname", l.Nachname, uebernahme.MaxMedientyp),
		p.kuerze(l, "klasse", l.Klasse, uebernahme.MaxKlasse),
		geburtsdatum, jahr, l.Art == ArtAbgegangen, herkunft, p.s.opt.Jetzt,
		p.kuerzeNullbar(l, "strasse", l.Strasse, uebernahme.MaxFreitext),
		p.kuerzeNullbar(l, "plz", l.PLZ, uebernahme.MaxPLZ),
		p.kuerzeNullbar(l, "ort", l.Ort, uebernahme.MaxFreitext),
		p.telefon(l), adresse, uebernahme.Nullbar(l.Bemerkung),
	).Scan(&id)
	if err != nil {
		return Zielleser{}, fmt.Errorf("beim Schüler %s: %w", l.ID, err)
	}
	if rueckfall {
		p.s.prot.Warnung(l.ID, l.Lesernummer, fmt.Sprintf(
			"Klasse „%s“ nennt keinen Jahrgang, Abgangsjahr %d eingesetzt wie bei der Handanlage; "+
				"das richtige setzt der Abgang bei Versetzung oder LUSD-Import", l.Klasse, jahr))
	}
	return Zielleser{LeserID: id, IstSchueler: true, mitMail: adresse != nil}, nil
}

// abgangsjahr rechnet das Abgangsjahr aus der Klasse, wie das ganze Programm
// (repository.AbgaengerJahrAm).
//
// Für die Gruppe „Abgegangen" gilt das laufende Schuljahr: Sie sind bereits weg, ist_abgaenger sagt
// die Wahrheit, und das Jahr bestimmt nur noch, ab wann die Löschung greifen darf
// (repository.praedikatAbgaengerLoeschung).
//
// Eine Klasse ohne Jahrgang („AUS" der Gruppe „Im Ausland") bekommt, was das Programm dafür überall
// einsetzt (repository.AbgangsjahrOhneKlasse), und rueckfall=true für die Warnung. Ausgelassen fehlten
// der Schüler und seine Ausleihen; ein Archivieren nach dem Abgangsjahr, das ein geschätztes Jahr
// gefährlich machte, gibt es nicht.
func (p *personenlauf) abgangsjahr(l Leser) (jahr int, rueckfall bool) {
	if l.Art == ArtAbgegangen {
		return p.s.opt.SchuljahrEnde, false
	}
	_, _, ok := repository.AbschlussJahrgang(l.Klasse)
	return repository.AbgaengerJahrAm(l.Klasse, p.s.opt.Jetzt), !ok
}

func (p *personenlauf) schreibeLehrkraft(ctx context.Context, tx pgx.Tx, l Leser) (Zielleser, error) {
	konto, unklar, err := p.konten.vorhandenes(ctx, tx, l)
	if err != nil {
		return Zielleser{}, fmt.Errorf("bei der Lehrkraft %s: %w", l.ID, err)
	}
	ziel := Zielleser{LeserID: konto.LeserID, vorhanden: konto.LeserID != "", unklar: unklar, kuerzel: p.konten.kuerzel(l),
		mitMail: konto.Email == kleinOhneRand(l.EMail)}
	if !ziel.vorhanden {
		adresse := p.mailadresse(l)
		ziel.mitMail = adresse == kleinOhneRand(l.EMail)
		err = tx.QueryRow(ctx, sqlKontoEinfuegen,
			p.kuerze(l, "vorname", l.Vorname, uebernahme.MaxMedientyp),
			p.kuerze(l, "nachname", l.Nachname, uebernahme.MaxMedientyp),
			adresse, !p.s.opt.LehrkraefteInaktiv, p.s.opt.Jetzt, ziel.kuerzel,
		).Scan(&ziel.LeserID)
		if err != nil {
			return Zielleser{}, fmt.Errorf("bei der Lehrkraft %s: %w", l.ID, err)
		}
	}
	geburtsdatum, err := p.geburtsdatumKollegium(ctx, tx, l)
	if err != nil {
		return Zielleser{}, fmt.Errorf("bei der Lehrkraft %s: %w", l.ID, err)
	}
	tag, err := tx.Exec(ctx, sqlLeserzeileNachtragen,
		p.nummer(l, konto), l.Art.zielArt(), ziel.LeserID, uebernahme.Nullbar(l.Bemerkung), p.telefon(l), geburtsdatum)
	if err != nil {
		return Zielleser{}, fmt.Errorf("bei der Lehrkraft %s: %w", l.ID, err)
	}
	// 0 Zeilen hieße: Das Konto kam ohne Leserzeile. Ohne diese Prüfung liefe die
	// Übernahme durch und meldete eine Lehrkraft als geschrieben, deren Ausweis und Art
	// nirgends stehen — an der Theke wäre sie nicht auffindbar.
	if tag.RowsAffected() == 0 {
		return Zielleser{}, fmt.Errorf("bei der Lehrkraft %s: die Leserzeile fehlt", l.ID)
	}
	return ziel, nil
}

// geburtsdatumKollegium ist das Geburtsdatum einer Person im Kollegium, nil ohne. Steht dieselbe Person
// schon einmal da, trägt die zweite Zeile keines: Name und Geburtsdatum gibt es unter den Lesern ohne
// LUSD-Nummer nur einmal (unique_schueler_name_gebdatum).
func (p *personenlauf) geburtsdatumKollegium(ctx context.Context, tx pgx.Tx, l Leser) (*time.Time, error) {
	geboren, ok := geburtsdatumAus(l.Geburtsdatum, p.s.opt.Jetzt)
	if !ok {
		return nil, nil
	}
	var vergeben bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM leser WHERE geburtsdatum = $1::date AND deleted_at IS NULL AND lusd_id IS NULL
		                  AND suchnorm(vorname) = suchnorm($2) AND suchnorm(nachname) = suchnorm($3))`,
		geboren, l.Vorname, l.Nachname).Scan(&vergeben)
	if err != nil || vergeben {
		return nil, err
	}
	return &geboren, nil
}

// nummer ist die Ausweisnummer einer Lehrkraft, nil, wo die an ihrem Konto schon stimmt: Altsoftware führt
// keine, oder es ist dieselbe. Als eigene Nummer gälte sie sonst als vergeben, und die Person bekäme
// eine Ersatznummer statt der auf ihrer Karte.
func (p *personenlauf) nummer(l Leser, konto vorhandenesKonto) *string {
	nummer := p.karten[l.ID]
	if nummer == "" {
		nummer = l.Lesernummer
	}
	if konto.LeserID != "" && (nummer == "" || nummer == konto.Ausweis) {
		return nil
	}
	return uebernahme.Nullbar(p.ausweis(l))
}

// telefon sind die Nummern des Lesers.
func (p *personenlauf) telefon(l Leser) *string {
	return p.kuerzeNullbar(l, "telefon", l.Telefon, uebernahme.MaxFreitext)
}

// elternMail ist die E-Mail des Schülers; was keine Adresse ist, steht nur in seinen Altdaten.
func (p *personenlauf) elternMail(l Leser) *string {
	adresse := kleinOhneRand(l.EMail)
	if adresse == "" {
		return nil
	}
	if !istMailadresse(adresse) {
		p.s.prot.Warnung(l.ID, l.Lesernummer, "die E-Mail ist keine Adresse; sie steht bei den Altdaten der Person")
		return nil
	}
	return &adresse
}

// schreibeOhneKonto legt Praktikum und Fachbereich als Leserzeile ohne Konto an. Ausweis und
// Name wie im Kollegium; keine Klasse (chk_leser_schueler_pflichtfelder gilt nur für Schüler).
func (p *personenlauf) schreibeOhneKonto(ctx context.Context, tx pgx.Tx, l Leser) (Zielleser, error) {
	geburtsdatum, err := p.geburtsdatumKollegium(ctx, tx, l)
	if err != nil {
		return Zielleser{}, fmt.Errorf("beim Konto %s: %w", l.ID, err)
	}
	var leserID string
	err = tx.QueryRow(ctx, sqlLeserOhneKontoEinfuegen,
		uebernahme.Nullbar(p.ausweis(l)),
		p.kuerze(l, "vorname", l.Vorname, uebernahme.MaxMedientyp),
		p.kuerze(l, "nachname", l.Nachname, uebernahme.MaxMedientyp),
		l.Art.zielArt(), p.s.opt.Jetzt, uebernahme.Nullbar(l.Bemerkung), p.telefon(l), geburtsdatum,
	).Scan(&leserID)
	if err != nil {
		return Zielleser{}, fmt.Errorf("beim Konto %s: %w", l.ID, err)
	}
	return Zielleser{LeserID: leserID}, nil
}

// ausweis liefert die Ausweisnummer und weicht bei Kollision auf die Altsoftware-interne
// Nummer aus. schueler.barcode_id ist unter aktiven Zeilen eindeutig; im Altbestand
// kollidieren zwei Leser über dieselbe Lesernummer.
//
// Die Nummer ist die, die der Ausweis beim Scannen liefert: Steht in FremdLeserNummer eine
// Kartennummer, gewinnt sie gegen die Lesernummer (fremdnummern.go); ohne sie fände kein
// alter Ausweis seine Person. Vergeben ist außerdem jede Nummer, die schon ein Buch trägt.
func (p *personenlauf) ausweis(l Leser) string {
	nummer := l.Lesernummer
	if karte := p.karten[l.ID]; karte != "" {
		nummer = karte
	} else if len(p.karten) > 0 {
		// Die Schule nutzt Herstellerausweise, für diese Person führt Altsoftware aber keinen: Ein
		// Ausweis in ihrer Hand findet sie nicht — das muss vor dem ersten Scan jemand wissen.
		p.s.prot.Warnung(l.ID, nummer,
			"keine Karte in FremdLeserNummer; Ausweis trägt die Lesernummer, ein vorhandener Herstellerausweis findet die Person nicht")
	}
	if p.mehrereKarten[l.ID] {
		p.s.prot.Warnung(l.ID, nummer,
			"mehrere Karten hinterlegt; die zuletzt angelegte gilt, mit einer älteren findet die Theke niemanden")
	}
	if nummer != "" && !p.belegteAusweise[nummer] && !p.buchBarcodes[nummer] {
		p.belegteAusweise[nummer] = true
		return nummer
	}
	// Auch die Ersatznummer kann schon vergeben sein, etwa von Hand an eine Lehrkraft.
	//
	// „A-" wie Ausweis statt des früheren „L-": Ein Buchstabe auf dem
	// Ausweis soll nichts über die Person behaupten — wer jemand ist, steht in den
	// Stammdaten. Die Theke liest „L-" weiterhin, damit Nummern aus früheren Läufen
	// scannen; vergeben wird es nicht mehr.
	//
	// Die Ersatznummer liegt im Nummernkreis des Generators (ausweis_nummer_start): Die
	// Altsoftware-Kennungen haben vier Stellen und wachsen mit jeder Anlage. Deshalb weicht sie
	// jeder Nummer aus, die schon einmal einer Person gehörte (istErsatzFrei).
	ersatz := "A-" + l.ID
	for n := 2; !p.istErsatzFrei(ersatz); n++ {
		ersatz = fmt.Sprintf("A-%s-%d", l.ID, n)
	}
	grund := "Ausweisnummer bereits vergeben"
	switch {
	case nummer == "":
		grund = "keine Lesernummer im Altbestand"
	case p.buchBarcodes[nummer]:
		grund = "Ausweisnummer ist schon der Barcode eines Buchs"
	}
	p.s.prot.Warnung(l.ID, nummer, grund+"; Ausweis "+ersatz+" vergeben, Karte muss neu gedruckt werden")
	p.belegteAusweise[ersatz] = true
	return ersatz
}

// sqlVerbrauchteAusweise liest jede Nummer, die je an einer Leserzeile stand, und jede A-Nummer
// als Zahl ohne führende Nullen — aus leser und aus ausweisnummern_ausgeschieden. So zählt sie
// auch der Generator (substr(barcode_id, 3)::bigint): A-01234 steht hier als A-1234 und sperrt
// die Ersatznummer A-1234, die aus der Altsoftware-Kennung 1234 entstünde.
const sqlVerbrauchteAusweise = `
	SELECT barcode_id FROM leser WHERE barcode_id IS NOT NULL
	UNION
	SELECT 'A-' || substr(barcode_id, 3)::bigint FROM leser WHERE barcode_id ~ '^A-[0-9]{1,15}$'
	UNION
	SELECT 'A-' || nummer FROM ausweisnummern_ausgeschieden`

// istErsatzFrei sagt, ob eine selbst erfundene Nummer vergeben werden darf: Sie steht weder an
// einer aktiven Leserzeile noch an einem Buch, und sie stand nie an einer Person — auch nicht
// als dieselbe Zahl in anderer Schreibweise (A-01234 und A-1234). Deren Karte buchte sonst an
// der Theke auf die übernommene Person.
func (p *personenlauf) istErsatzFrei(nummer string) bool {
	return !p.belegteAusweise[nummer] && !p.buchBarcodes[nummer] && !p.verbrauchteAusweise[nummer]
}

// mailadresse liefert die echte Adresse oder einen unzustellbaren Platzhalter.
//
// Die kollidierende Adresse steht nicht im Protokoll: `altsoftware_import.log` ist eine
// unverschlüsselte Datei im Arbeitsverzeichnis ohne Frist und ohne Löschregel, und bei einer
// Übernahme kollidieren Adressen reihenweise (Familien mit einer gemeinsamen Adresse,
// Sammelkonten). Wer die Adresse braucht, findet sie in der Quelldatei neben der Lesernummer.
func (p *personenlauf) mailadresse(l Leser) string {
	echt := kleinOhneRand(l.EMail)
	if istMailadresse(echt) && !p.belegteMails[echt] {
		p.belegteMails[echt] = true
		return echt
	}
	ersatz := "altsoftware-" + l.ID + platzhalterDomain
	switch {
	case echt == "":
		p.s.prot.Warnung(l.ID, "", "keine E-Mail im Altbestand, Platzhalter "+ersatz+
			" eingesetzt (benutzer.email ist NOT NULL); vor dem ersten Mailversand nachtragen")
	case istMailadresse(echt):
		p.s.prot.Warnung(l.ID, l.Lesernummer, "E-Mail-Adresse bereits vergeben, Platzhalter "+ersatz+" eingesetzt")
	default:
		p.s.prot.Warnung(l.ID, l.Lesernummer, "die E-Mail ist keine Adresse; sie steht bei den Altdaten der Person, Platzhalter "+
			ersatz+" eingesetzt")
	}
	p.belegteMails[ersatz] = true
	return ersatz
}

func (p *personenlauf) kuerze(l Leser, feld, wert string, grenze int) string {
	return uebernahme.Kuerze(uebernahme.Kuerzung{Protokoll: p.s.prot, QuellID: l.ID, Kennung: l.Lesernummer, Feld: feld, Wert: wert, Max: grenze})
}

func (p *personenlauf) kuerzeNullbar(l Leser, feld, wert string, grenze int) *string {
	return uebernahme.KuerzeNullbar(uebernahme.Kuerzung{Protokoll: p.s.prot, QuellID: l.ID, Kennung: l.Lesernummer, Feld: feld, Wert: wert, Max: grenze})
}

// istMailadresse sagt, ob der Text genau eine Adresse ist und in die Spalte passt.
func istMailadresse(adresse string) bool {
	gelesen, err := mail.ParseAddress(adresse)
	return err == nil && gelesen.Address == adresse && utf8.RuneCountInString(adresse) <= uebernahme.MaxFreitext
}

// kleinOhneRand bringt eine Adresse auf die Form, in der benutzer.email verglichen wird.
func kleinOhneRand(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
