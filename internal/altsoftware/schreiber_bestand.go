package altsoftware

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"time"

	"bibliothek/internal/pkg/lmf"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/uebernahme"

	"github.com/jackc/pgx/v5"
)

// BestandBericht ist die Bilanz des Bestandsteils.
type BestandBericht struct {
	QuellTitel     int
	QuellExemplare int
	Titel          int // gemeldet: geschrieben
	Exemplare      int
	Uebersprungen  int
	// OhneTitel zählt die Exemplare, deren Titel nicht in der Tabelle Titel steht; sie stehen in
	// QuellExemplare und einzeln als FEHLER im Protokoll.
	OhneTitel int
	// NurBedarf zählt die Exemplare, die Altsoftware nur als Bedarf führt; sie stehen in
	// QuellExemplare und kommen nicht mit (trenneBedarf).
	NurBedarf int

	// Zustand der geschriebenen Exemplare nach Altsoftwares Status (zustandAus): Bestellt stehen im
	// Wareneingang, Gesperrt an der Buchakte mit Notiz. StatusUnbekannt zählt die gesperrten, deren
	// Status die Liste nicht führt.
	Bestellt, Gesperrt, StatusUnbekannt int

	IstTitel     int // tatsächlicher Zeilenzuwachs in PostgreSQL
	IstExemplare int
	AbgleichOK   bool

	// Eigentumsvermerke der geschriebenen Exemplare (eigentum.go): wie viele das Eigentum
	// Land, Schulträger oder Spende ausdrücklich setzen, wie viele einen bekannten Vermerk ohne
	// Zuordnung tragen und wie viele einen unbekannten. Die
	// letzten stehen einzeln im Protokoll, mit Exemplarnummer und ohne den Wortlaut.
	EigentumLand, EigentumSchultraeger, EigentumSpende, VermerkOhneZuordnung, VermerkUnbekannt int
	// SpendeNachErwerbungsart zählt die Exemplare ohne Vermerk, die Altsoftware als Spende führt.
	SpendeNachErwerbungsart int

	// Hinweise zählt die geschriebenen Exemplare mit einem Hinweis aus Altsoftware, HinweisAusgenommen die,
	// von denen ein Text nicht mitkam (hinweis.go). Die letzten stehen einzeln im Protokoll.
	Hinweise, HinweisAusgenommen int

	// Woher das Fach der geschriebenen Titel kam: aus der Lernmittel-Signatur oder, wo sie
	// keins nennt, aus den Schlagworten (lernmittelUndFach).
	FachAusSignatur, FachAusSchlagworten int

	// Standorte der geschriebenen Exemplare (standort.go): aus dem eigenen Sonderstandort
	// oder aus dem Vermerk am Titel.
	StandortEigen, StandortVomTitel int

	// TitelIDs bildet Altsoftware-Titel → UUID ab, ExemplarIDs Altsoftware-Exemplar → UUID.
	// Der Ausleihteil braucht die zweite Karte.
	TitelIDs    map[string]string
	ExemplarIDs map[string]string
}

// ist_lernmittel, subject, jahrgang_von/bis: aus der Altsoftware-Signatur „LMF Deu 7 / Bie"
// gelesen (internal/pkg/lmf.Zerlege). Ohne Jahrgang bleibt die Spanne leer, also unbekannt.
const sqlTitelEinfuegen = `
	INSERT INTO buecher_titel
		(titel, untertitel, autor, isbn, verlag, erscheinungsjahr,
		 medientyp, signatur, erweiterte_eigenschaften, erstellt_am,
		 ist_lernmittel, subject, jahrgang_von, jahrgang_bis, auflage)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,
	        $11, NULLIF($12, ''), NULLIF($13, 0), NULLIF($14, 0), $15)
	RETURNING id`

// etikett_gedruckt ($7): Altbestand trägt seine Altsoftware-Etiketten physisch; als ungedruckt stünde er
// ganz unter „Fehlende Etiketten“. Ausnahme ist eine neu vergebene Nummer (klaereBarcodes,
// ohneEtikett): Die trägt kein Etikett.
//
// eigentum ($8): aus dem Altsoftware-Vermerk oder der Erwerbungsart, NULL ohne Zuordnung (eigentum.go).
// eigentum_quelle ist dann 'altsoftware'; die Datenbank verlangt beide oder keins.
// standort ($9): Sonderstandort des Exemplars oder Vermerk am Titel, NULL ohne.
// ist_ausleihbar, bestellstatus und zustand_notiz ($10 bis $12): der Zustand nach Altsoftwares Status, in
// der Notiz dazu der Hinweis (hinweis.go).
const sqlExemplarEinfuegen = `
	INSERT INTO buecher_exemplare
		(titel_id, barcode_id, erworben_am, einkaufspreis,
		 erweiterte_eigenschaften, erstellt_am, etikett_gedruckt, eigentum, eigentum_quelle, standort,
		 ist_ausleihbar, bestellstatus, zustand_notiz)
	VALUES ($1,$2,$3,$4,$5,$6,$7,NULLIF($8, ''), CASE WHEN $8 = '' THEN NULL ELSE 'altsoftware' END, $9,
	        $10, NULLIF($11, ''), NULLIF($12, ''))
	RETURNING id`

// schreibeBestand überträgt Titel und Exemplare.
//
// Die atomare Einheit ist der Titel, nicht das Exemplar: Die Stückzahl der Quelle wird
// vollständig zu Exemplar-Zeilen. Ein Titel mit 5 Stück, dem nur drei folgen, wäre ein stiller
// Bestandsfehler, den niemand je bemerkt. Entweder ein Titel kommt vollständig an — oder
// gar nicht, und dann steht er als Fehler im Protokoll.
func (s *schreiber) schreibeBestand(ctx context.Context, ab *Altbestand) (BestandBericht, error) {
	bericht := BestandBericht{
		QuellTitel:     len(ab.Titel),
		QuellExemplare: len(ab.Exemplare) + len(ab.ExemplareOhneTitel) + ab.NurBedarf,
		OhneTitel:      len(ab.ExemplareOhneTitel),
		NurBedarf:      ab.NurBedarf,
		TitelIDs:       make(map[string]string, len(ab.Titel)),
		ExemplarIDs:    make(map[string]string, len(ab.Exemplare)),
	}

	for _, e := range ab.ExemplareOhneTitel {
		s.prot.Fehler(e.ID, e.Exemplarnummer,
			"das Exemplar verweist auf keinen Titel der Tabelle Titel (\""+e.TitelID+"\"), nicht übernommen")
	}

	vorherT, vorherE, err := s.zaehleBestand(ctx)
	if err != nil {
		return bericht, err
	}

	barcodes, ohneEtikett, err := s.klaereBarcodes(ctx, ab.Exemplare, ab.Fremdbarcodes)
	if err != nil {
		return bericht, err
	}
	isbns, err := s.ladeVorhandeneISBNs(ctx)
	if err != nil {
		return bericht, err
	}

	lauf := &bestandslauf{s: s, ab: ab, barcodes: barcodes, ohneEtikett: ohneEtikett, isbns: isbns,
		exemplareJeTitel: exemplareJeTitel(ab.Exemplare), bericht: &bericht}
	if err := lauf.verarbeiteAlle(ctx); err != nil {
		return bericht, err
	}

	nachherT, nachherE, err := s.zaehleBestand(ctx)
	if err != nil {
		return bericht, fmt.Errorf("der Abgleich nach der Übernahme schlug fehl: %w", err)
	}
	bericht.IstTitel, bericht.IstExemplare = nachherT-vorherT, nachherE-vorherE
	bericht.AbgleichOK = bericht.IstTitel == bericht.Titel && bericht.IstExemplare == bericht.Exemplare
	return bericht, nil
}

func (s *schreiber) zaehleBestand(ctx context.Context) (titel, exemplare int, err error) {
	err = s.db.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM buecher_titel), (SELECT count(*) FROM buecher_exemplare)
	`).Scan(&titel, &exemplare)
	if err != nil {
		return 0, 0, fmt.Errorf("konnte den Bestand nicht zählen: %w", err)
	}
	return titel, exemplare, nil
}

// bestandslauf hält den Zustand einer Bestandsübernahme zusammen. Ohne dieses Bündel
// müsste jede Ebene sieben Parameter durchreichen.
type bestandslauf struct {
	s                *schreiber
	ab               *Altbestand
	barcodes         map[string]string // Altsoftware-Exemplar-ID → barcode_id
	ohneEtikett      map[string]bool   // Altsoftware-Exemplar-ID → Nummer neu vergeben
	isbns            map[string]string // normalisierte ISBN → Altsoftware-Titel-ID
	exemplareJeTitel map[string][]Exemplar
	bericht          *BestandBericht
}

// verarbeiteAlle schreibt die Titel in Transaktionen von BatchGroesse Stück.
//
// Meldet ein Batch einen Fehler, ist die Übernahme zu Ende: dann betrifft er nicht mehr
// einen einzelnen Datensatz, sondern die Verbindung oder die Transaktion selbst.
// Weiterzulaufen hieße, Tausende Zeilen „übersprungen" zu protokollieren, die in
// Wahrheit nie versucht wurden.
func (l *bestandslauf) verarbeiteAlle(ctx context.Context) error {
	titel := l.ab.Titel
	for i := 0; i < len(titel); i += l.s.opt.BatchGroesse {
		ende := min(i+l.s.opt.BatchGroesse, len(titel))
		if err := l.verarbeiteBatch(ctx, titel[i:ende]); err != nil {
			return fmt.Errorf("abgebrochen ab Titel %s: %w", titel[i].ID, err)
		}
	}
	return nil
}

func (l *bestandslauf) verarbeiteBatch(ctx context.Context, batch []Titel) error {
	tx, err := l.s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("konnte die Transaktion nicht öffnen: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() //nolint:errcheck

	for _, t := range batch {
		if err := l.verarbeiteTitel(ctx, tx, t); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf(
			"der COMMIT schlug fehl – KEIN Titel dieses Batches wurde geschrieben, auch nicht "+
				"die zuvor als übernommen protokollierten: %w", err)
	}
	return nil
}

// verarbeiteTitel schreibt einen Titel samt Exemplaren in einem Savepoint und bucht das Ergebnis.
func (l *bestandslauf) verarbeiteTitel(ctx context.Context, tx pgx.Tx, t Titel) error {
	var titelID string
	var exemplarIDs map[string]string
	var reservierteISBN string

	erg, err := uebernahme.ImSavepoint(ctx, tx, "altsoftware_id="+t.ID, func(sp pgx.Tx) error {
		var innerErr error
		titelID, exemplarIDs, reservierteISBN, innerErr = l.schreibeTitel(ctx, sp, t)
		return innerErr
	})
	if err != nil {
		return err
	}

	if !erg.Uebernommen {
		// Die ISBN-Vormerkung lebte nur im Arbeitsspeicher und muss mit zurück, sonst
		// verlöre der nächste echte Titel sie an einen, der gar nicht in der Datenbank steht.
		if reservierteISBN != "" {
			delete(l.isbns, reservierteISBN)
		}
		l.bericht.Uebersprungen++
		l.s.prot.Fehler(t.ID, t.ISBN,
			"Titel samt Exemplaren übersprungen: "+uebernahme.BeschreibeFehler(erg.Zurueckgerollt))
		return nil
	}

	l.bericht.Titel++
	l.bericht.Exemplare += len(exemplarIDs)
	l.bericht.TitelIDs[t.ID] = titelID
	for altsoftware, uuid := range exemplarIDs {
		l.bericht.ExemplarIDs[altsoftware] = uuid
	}
	switch lern, ausSchlagworten := l.lernmittel(t); {
	case ausSchlagworten:
		l.bericht.FachAusSchlagworten++
	case lern.Fach != "":
		l.bericht.FachAusSignatur++
	}
	l.bucheVermerke(l.exemplareJeTitel[t.ID])
	l.bucheHinweise(l.exemplareJeTitel[t.ID])
	l.bucheStandorte(t.ID)
	l.bucheZustaende(t.ID)
	return nil
}

// bucheZustaende zählt die Zustände der Exemplare eines übernommenen Titels und meldet jeden
// Status, den die Liste nicht führt.
func (l *bestandslauf) bucheZustaende(titelID string) {
	for _, e := range l.exemplareJeTitel[titelID] {
		z := zustandAus(e.Status, l.ab.Verliehen[e.ID])
		switch {
		case z.Bestellt:
			l.bericht.Bestellt++
		case z.Gesperrt:
			l.bericht.Gesperrt++
		}
		if z.Unbekannt {
			l.bericht.StatusUnbekannt++
			l.s.prot.Warnung(e.ID, e.Exemplarnummer,
				"Status "+e.Status+" steht nicht in der Liste; gesperrt übernommen, am Regal nachsehen")
		}
	}
}

// bucheStandorte zählt, woher die Standorte der Exemplare eines übernommenen Titels kamen.
func (l *bestandslauf) bucheStandorte(titelID string) {
	for _, e := range l.exemplareJeTitel[titelID] {
		switch standort, vomTitel := standortVon(e, l.ab.Standortvermerke[titelID]); {
		case vomTitel:
			l.bericht.StandortVomTitel++
		case standort != "":
			l.bericht.StandortEigen++
		}
	}
}

// bucheVermerke zählt die Eigentumsvermerke eines übernommenen Titels und meldet jeden, der
// nicht bekannt ist. Erst hier, nach dem Savepoint: Ein übersprungener Titel
// hat keine Exemplare im Bestand, und sein Vermerk ist nichts, dem jemand nachgehen müsste.
//
// Die Meldung nennt die Exemplarnummer, nicht den Wortlaut — der Vermerk ist Freitext und
// kann einen Personennamen tragen; das Protokoll soll ihn nicht weitertragen.
func (l *bestandslauf) bucheVermerke(exemplare []Exemplar) {
	for _, e := range exemplare {
		angabe := l.ab.eigentumVon(e)
		switch {
		case !angabe.Bekannt:
			l.bericht.VermerkUnbekannt++
			l.s.prot.Warnung(e.ID, e.Exemplarnummer,
				"Eigentumsvermerk unbekannt; nicht übernommen, in Altsoftware nachsehen")
		case angabe.Gespendet:
			l.bericht.SpendeNachErwerbungsart++
		case angabe.Eigentum == mitteltopf.Land:
			l.bericht.EigentumLand++
		case angabe.Eigentum == mitteltopf.Schultraeger:
			l.bericht.EigentumSchultraeger++
		case angabe.Eigentum == mitteltopf.Spende:
			l.bericht.EigentumSpende++
		case angabe.Wortlaut != "":
			l.bericht.VermerkOhneZuordnung++
		}
	}
}

// bucheHinweise zählt die Hinweise eines übernommenen Titels und meldet jedes Exemplar, von dem ein
// Text nicht mitkam: mit der Exemplarnummer und ohne Wortlaut, wie beim Eigentumsvermerk.
func (l *bestandslauf) bucheHinweise(exemplare []Exemplar) {
	for _, e := range exemplare {
		hinweis, ausgenommen := l.ab.hinweise.hinweisVon(e)
		if hinweis != "" {
			l.bericht.Hinweise++
		}
		if ausgenommen {
			l.bericht.HinweisAusgenommen++
			l.s.prot.Warnung(e.ID, e.Exemplarnummer,
				"Hinweis ausgenommen; nicht übernommen, in Altsoftware nachsehen")
		}
	}
}

// schreibeTitel führt die INSERTs aus. Abwertungen werden hier protokolliert, harte
// Fehler unverändert nach oben gereicht, damit ImSavepoint sie einordnen kann.
func (l *bestandslauf) schreibeTitel(
	ctx context.Context, tx pgx.Tx, t Titel,
) (titelID string, exemplarIDs map[string]string, reservierteISBN string, err error) {
	exemplare := l.exemplareJeTitel[t.ID]
	f := l.felder(t)
	reservierteISBN = uebernahme.KlaereISBN(l.s.prot, t.ID, t.ISBN, l.isbns)

	angaben := map[string]string{"quelle": "altsoftware", "altsoftware_id": t.ID}
	maps.Copy(angaben, t.Angaben)
	eigenschaften, err := jsonEigenschaften(angaben)
	if err != nil {
		return "", nil, reservierteISBN, err
	}

	// subject ist FK auf die Systematik: das Fach im Savepoint
	// registrieren, bevor der Titel es trägt.
	lern, _ := l.lernmittel(t)
	kanonisch, err := repository.StelleFaecherSicher(ctx, tx, []string{lern.Fach})
	if err != nil {
		return "", nil, reservierteISBN, err
	}

	err = tx.QueryRow(ctx, sqlTitelEinfuegen,
		f.titel, f.untertitel, f.autor, uebernahme.Nullbar(reservierteISBN), f.verlag,
		jahrOderNil(t.Erscheinungsjahr),
		f.medientyp, f.signatur, eigenschaften, l.s.opt.Jetzt,
		lern.IstLernmittel, kanonisch[lern.Fach], lern.JahrgangVon, lern.JahrgangBis,
		f.auflage,
	).Scan(&titelID)
	if err != nil {
		return "", nil, reservierteISBN, fmt.Errorf("beim Titel %q: %w", f.titel, err)
	}

	exemplarIDs, err = l.schreibeExemplare(ctx, tx, titelID, exemplare)
	return titelID, exemplarIDs, reservierteISBN, err
}

// schreibeExemplare schreibt alle Exemplare eines Titels und bricht beim ersten Fehler ab
// — der Titel ist die atomare Einheit, ein halb gefüllter Bestand wäre schlimmer als ein
// protokollierter Ausfall.
func (l *bestandslauf) schreibeExemplare(
	ctx context.Context, tx pgx.Tx, titelID string, exemplare []Exemplar,
) (map[string]string, error) {
	ids := make(map[string]string, len(exemplare))
	if len(exemplare) == 0 {
		return ids, nil
	}

	batch := &pgx.Batch{}
	for _, e := range exemplare {
		if err := l.reiheExemplarEin(batch, titelID, e); err != nil {
			return nil, err
		}
	}

	br := tx.SendBatch(ctx, batch)
	defer func() { _ = br.Close() }() //nolint:errcheck

	for _, e := range exemplare {
		var id string
		if err := br.QueryRow().Scan(&id); err != nil {
			return nil, fmt.Errorf("beim Exemplar mit Barcode %s: %w", l.barcodes[e.ID], err)
		}
		ids[e.ID] = id
	}
	return ids, nil
}

// reiheExemplarEin legt die Anweisung eines Exemplars in den Stapel seines Titels.
func (l *bestandslauf) reiheExemplarEin(batch *pgx.Batch, titelID string, e Exemplar) error {
	barcode, ok := l.barcodes[e.ID]
	if !ok {
		return fmt.Errorf("%w: Exemplar %s hat keinen Barcode zugewiesen bekommen", uebernahme.ErrZeile, e.ID)
	}
	zustand := zustandAus(e.Status, l.ab.Verliehen[e.ID])
	// Nur ein bekannter Vermerk kommt mit; einen unbekannten meldet verarbeiteTitel.
	angabe := l.ab.eigentumVon(e)
	hinweis, _ := l.ab.hinweise.hinweisVon(e)
	eigenschaften, err := exemplarEigenschaften(e, angabe.Wortlaut, hinweis, zustand)
	if err != nil {
		return err
	}
	standort, _ := standortVon(e, l.ab.Standortvermerke[e.TitelID])
	bestellstatus := ""
	if zustand.Bestellt {
		bestellstatus = "bestellt"
	}
	batch.Queue(sqlExemplarEinfuegen, titelID, barcode,
		erworbenAm(e, l.s.opt.Jetzt), e.Preis, eigenschaften, l.s.opt.Jetzt,
		// Ein bestelltes Buch ist noch nicht da und trägt kein Etikett.
		!l.ohneEtikett[e.ID] && !zustand.Bestellt,
		angabe.Eigentum,
		uebernahme.KuerzeNullbar(uebernahme.Kuerzung{Protokoll: l.s.prot, QuellID: e.ID,
			Kennung: e.Exemplarnummer, Feld: "standort", Wert: standort, Max: uebernahme.MaxFreitext}),
		!zustand.Bestellt && !zustand.Gesperrt, bestellstatus, notizAus(zustand.Notiz, hinweis))
	return nil
}

// exemplarEigenschaften sind die Angaben zur Herkunft eines Exemplars. Der Status steht nur dabei,
// wo er einen besonderen Zustand ergab.
func exemplarEigenschaften(e Exemplar, vermerk, hinweis string, zustand exemplarzustand) (string, error) {
	werte := map[string]string{
		"quelle":                   "altsoftware",
		"altsoftware_id":               e.ID,
		"altsoftware_etikett":          e.Barcode,
		"altsoftware_signatur":         e.Signatur,
		"altsoftware_exemplarnr":       e.Exemplarnummer,
		"altsoftware_eigentumsvermerk": vermerk,
		"altsoftware_hinweis":          hinweis,
	}
	if zustand.Notiz != "" {
		werte["altsoftware_status"] = e.Status
	}
	return jsonEigenschaften(werte)
}

// lernmittelfelder ist, was die Altsoftware-Signatur eines Titels über Lernmittel, Fach
// und Jahrgang sagt.
type lernmittelfelder struct {
	IstLernmittel            bool
	Fach                     string
	JahrgangVon, JahrgangBis int
}

// lernmittel liefert Lernmittel, Fach und Jahrgang eines Titels.
func (l *bestandslauf) lernmittel(t Titel) (lernmittelfelder, bool) {
	return l.ab.lernmittelFuer(t.ID)
}

// lernmittelFuer liest Fach und Jahrgang wie lernmittelUndFach. Lernmittel ist der Titel
// nach seiner Signatur oder nach dem Vermerk, den die Bibliothek an ihn geschrieben hat.
func (ab *Altbestand) lernmittelFuer(titelID string) (lernmittelfelder, bool) {
	lern, ausSchlagworten := lernmittelUndFach(ab.Signaturen[titelID],
		ab.Schlagworte.JeTitel[titelID], ab.Interessenkreise.JeTitel[titelID])
	if hatLernmittelVermerk(ab.Standortvermerke[titelID]) {
		lern.IstLernmittel = true
	}
	return lern, ausSchlagworten
}

func lernmittelAusSignatur(signatur string) lernmittelfelder {
	z, ok := lmf.Zerlege(signatur)
	if !ok {
		return lernmittelfelder{}
	}
	return lernmittelfelder{IstLernmittel: true, Fach: z.Fach, JahrgangVon: z.JahrgangVon, JahrgangBis: z.JahrgangBis}
}

// titelfelder sind die auf Spaltenbreite gebrachten Textfelder eines Titels.
type titelfelder struct {
	titel      string
	untertitel *string
	autor      *string
	verlag     *string
	signatur   *string
	auflage    *string
	medientyp  string
}

func (l *bestandslauf) felder(t Titel) titelfelder {
	k := func(feld, wert string, grenze int) string {
		return uebernahme.Kuerze(uebernahme.Kuerzung{Protokoll: l.s.prot, QuellID: t.ID, Kennung: t.ISBN, Feld: feld, Wert: wert, Max: grenze})
	}
	kn := func(feld, wert string, grenze int) *string {
		return uebernahme.KuerzeNullbar(uebernahme.Kuerzung{Protokoll: l.s.prot, QuellID: t.ID, Kennung: t.ISBN, Feld: feld, Wert: wert, Max: grenze})
	}

	f := titelfelder{
		titel:      k("titel", t.Haupttitel, uebernahme.MaxFreitext),
		untertitel: kn("untertitel", t.Untertitel, uebernahme.MaxFreitext),
		autor:      kn("autor", t.Autor, uebernahme.MaxFreitext),
		verlag:     kn("verlag", l.ab.Verlage[t.VerlagID], uebernahme.MaxFreitext),
		signatur:   kn("signatur", l.ab.Signaturen[t.ID], uebernahme.MaxFreitext),
		// Die Datenbank bringt nur Titel, Untertitel, Autor und Verlag selbst in die Form der
		// Titeltexte; die Auflage vergleicht die Dublettenkontrolle im Wortlaut.
		auflage:   kn("auflage", repository.TiteltextNormalform(t.Auflage), uebernahme.MaxAuflage),
		medientyp: "Buch",
	}
	// buecher_titel.titel ist NOT NULL; ein Katalogeintrag ohne Aufschrift wäre in der
	// Oberfläche eine leere Zeile, die niemand zuordnen kann.
	if f.titel == "" {
		f.titel = "[ohne Titel, Altsoftware " + t.ID + "]"
		l.s.prot.Warnung(t.ID, t.ISBN, "Haupttitel ist leer, Platzhalter eingesetzt")
	}
	if name := l.ab.Medienarten[t.MedienartID]; name != "" {
		f.medientyp = k("medientyp", name, uebernahme.MaxMedientyp)
	}
	return f
}

// erworbenAm liefert das Zugangsdatum; ohne lesbaren Wert das Datum des Laufs.
// buecher_exemplare.erworben_am ist NOT NULL.
func erworbenAm(e Exemplar, ersatz time.Time) time.Time {
	if t, ok := datumAus(e.Zugangsdatum); ok {
		return t
	}
	return ersatz
}

func jahrOderNil(jahr int) *int {
	if jahr == 0 {
		return nil
	}
	return &jahr
}

// jsonEigenschaften serialisiert die Herkunftsangaben für die JSONB-Spalte. Leere Werte
// bleiben draußen, damit der Datensatz nicht mit Leerstrings zugestellt wird.
func jsonEigenschaften(werte map[string]string) (string, error) {
	gefiltert := make(map[string]string, len(werte))
	for k, v := range werte {
		if v != "" {
			gefiltert[k] = v
		}
	}
	b, err := json.Marshal(gefiltert)
	if err != nil {
		return "", fmt.Errorf("%w: erweiterte_eigenschaften nicht serialisierbar: %w",
			uebernahme.ErrZeile, err)
	}
	return string(b), nil
}
