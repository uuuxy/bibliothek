package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/bestelllink"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Das Anlegen einer Bestellung aus dem Warenkorb: Bestellkopf, Positionen und die Exemplare
// im Zulauf entstehen in einer Transaktion, die Barcodes werden dabei reserviert. Die Tür prüft
// die Anfrage, füllt den Auftrag und verschickt danach die Mail an den Lieferanten.

// BestellDienst legt Bestellungen an.
type BestellDienst struct {
	datenbank           *db.Verbindung
	katalogAbfragen     *repository.KatalogAbfragen
	lieferantenAbfragen *repository.LieferantenAbfragen
}

// NewBestellDienst baut den Dienst für Bestellungen.
func NewBestellDienst(datenbank *db.Verbindung, katalogAbfragen *repository.KatalogAbfragen) *BestellDienst {
	return &BestellDienst{
		datenbank:           datenbank,
		katalogAbfragen:     katalogAbfragen,
		lieferantenAbfragen: repository.NewLieferantenAbfragen(datenbank.Pool),
	}
}

// BestellAuftragPosition ist eine Position des Warenkorbs.
type BestellAuftragPosition struct {
	TitelID string
	Menge   int
	Preis   betrag.Cent
	// MitVorabBarcode sagt, ob die Exemplare dieser Position auf dem Barcodebogen für den
	// Lieferanten stehen.
	MitVorabBarcode bool
}

// BestellAuftrag ist ein Warenkorb an einen Lieferanten, wie die Tür ihn aus der Anfrage füllt.
type BestellAuftrag struct {
	LieferantID string
	Positionen  []BestellAuftragPosition
	// IdempotenzSchluessel vergibt die Oberfläche je Absende-Vorgang; ein Doppelklick schickt
	// denselben. Leer heißt: ohne diesen Schutz.
	IdempotenzSchluessel string
	// Mittel ist der Topf der Bestellung (mitteltopf.Land, mitteltopf.Schultraeger oder
	// mitteltopf.Spende), Pflicht.
	Mittel string
}

// BestellterTitel ist ein bestellter Titel mit seiner Menge, wie Anschreiben und Mail ihn
// nennen.
type BestellterTitel struct {
	Titel  string
	Autor  string
	ISBN   string
	Verlag string
	Menge  int
}

// BestellEtikett ist das Etikett eines bestellten Exemplars für den Barcodebogen des
// Lieferanten. Die Felder sind die des Druckauftrags der Tür (buchetikett.Etikett), sie
// wandelt per Typumwandlung.
type BestellEtikett struct {
	BarcodeID string
	Titel     string
	Autor     string
	ISBN      string
	// AnschaffungsJahr steht als „Ansch.J." auf dem Etikett.
	AnschaffungsJahr string
	Signatur         string
	// Topf ist der Topf der Bestellung und entscheidet über den Eigentumsvermerk.
	Topf string
}

// BestellErgebnis ist das Ergebnis einer angelegten Bestellung.
type BestellErgebnis struct {
	LieferantName  string
	LieferantEmail string
	Kundennummer   string
	Etiketten      []BestellEtikett
	BestellteTitel []BestellterTitel
	Menge          int
	// IstHauptlieferant steuert, ob die Bestellmail zusätzlich das große Lernmittel-Etikett
	// anhängt (repository.Lieferant).
	IstHauptlieferant bool
	// BestellungID ist die Kennung der eben geschriebenen Bestellung.
	BestellungID string
	// BestaetigungsToken ist der Klartext für den Link in der Bestellmail. In der Datenbank
	// liegt nur sein Hash; wer ihn hier nicht mitnimmt, erfährt ihn nicht mehr. Leer, wenn der
	// Lieferant keinen Bestätigungsschritt hat.
	BestaetigungsToken string
	// LinkGueltigBis ist der Ablauf des Bestätigungs-Links für die Mail, nil ohne Link.
	LinkGueltigBis *time.Time
	// Bestelldatum ist der Zeitpunkt, den die Datenbank der Bestellung gegeben hat.
	Bestelldatum time.Time
	// BereitsVorhanden sagt, dass derselbe Idempotenz-Schlüssel schon eine Bestellung erzeugt
	// hat (Doppelklick); die Tür verschickt dann keine zweite Mail.
	BereitsVorhanden bool
	// Mittel ist der Topf dieser Bestellung (mitteltopf.Land, mitteltopf.Schultraeger oder
	// mitteltopf.Spende). Er
	// steuert den Vermerk in Anschreiben und Mail; Kundennummer ist schon die Nummer dieses
	// Topfs (Lieferant.KundennummerFuer).
	Mittel string
	// Nachlass ist der Satz dieser Bestellung in Prozent (Lieferant.NachlassFuer).
	Nachlass int
}

// LegeAn legt die Bestellung in einer Transaktion an und reserviert ihre Barcodes.
func (d *BestellDienst) LegeAn(ctx context.Context, auftrag BestellAuftrag) (*BestellErgebnis, error) {
	// Topf, Mengen und Preise werden vor jedem Datenbankzugriff geprüft, damit keine Barcodes
	// für eine Bestellung reserviert werden, die es nicht geben wird: Das Zurückrollen gibt
	// gezogene Nummern nicht zurück.
	if !mitteltopf.IstGueltig(auftrag.Mittel) {
		return nil, mitteltopf.ErrUngueltig
	}
	if err := pruefePositionen(auftrag.Positionen); err != nil {
		return nil, err
	}

	lieferant, err := d.lieferantenAbfragen.Lade(ctx, auftrag.LieferantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLieferantUnbekannt
		}
		return nil, err
	}

	// Der Bestätigungs-Link entsteht nur für den Hauptlieferanten, der selbst etikettiert und
	// bestätigt. Alle anderen bekämen eine Seite, auf der es nichts zu tun gibt; für sie bleibt
	// es bei der Bestellmail.
	var token, tokenHash string
	var linkEnde time.Time
	if lieferant.IstHauptlieferant {
		token, tokenHash, err = bestelllink.ErzeugeToken()
		if err != nil {
			return nil, fmt.Errorf("bestaetigungs-token: %w", err)
		}
		linkEnde = ladeLinkEnde(ctx, d.datenbank.Pool)
	}

	tx, err := d.datenbank.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer db.Verwerfe(ctx, tx)

	posten, err := d.verarbeitePositionen(ctx, tx, auftrag, lieferant)
	if err != nil {
		return nil, err
	}

	// Der Bestellkopf kommt vor den Exemplaren: Sie tragen ihre bestellung_id, und die gibt es
	// erst, wenn der Kopf geschrieben ist. Keine der beiden Einfügungen liest die andere; die
	// Barcodes sind in verarbeitePositionen schon reserviert, und der Kopf zählt nur die dort
	// errechneten Summen.
	kopf, err := d.schreibeBestellkopf(ctx, tx, auftrag, lieferant, posten, tokenHash, linkEnde)
	if errors.Is(err, errBestellungDuplikat) {
		// Doppelklick: Dieselbe Bestellung lief schon durch. Die Transaktion wird zurückgerollt,
		// die hier reservierten Exemplare verschwinden wieder, und gemeldet wird die bestehende
		// Bestellung.
		return d.ladeBestehendeBestellung(ctx, auftrag.IdempotenzSchluessel)
	}
	if err != nil {
		return nil, err
	}
	if err := d.schreibeExemplareUndPositionen(ctx, tx, kopf.ID, posten); err != nil {
		return nil, err
	}
	if err := nimmAusWarenkorb(ctx, tx, auftrag); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &BestellErgebnis{
		LieferantName:      lieferant.Name,
		LieferantEmail:     lieferant.Email,
		Kundennummer:       lieferant.KundennummerFuer(auftrag.Mittel),
		Mittel:             auftrag.Mittel,
		Nachlass:           lieferant.NachlassFuer(auftrag.Mittel),
		Etiketten:          posten.etiketten,
		BestellteTitel:     posten.bestellteTitel,
		Menge:              posten.menge,
		IstHauptlieferant:  lieferant.IstHauptlieferant,
		BestellungID:       kopf.ID,
		BestaetigungsToken: token,
		LinkGueltigBis:     kopf.LinkGueltigBis,
		Bestelldatum:       kopf.Bestelldatum,
	}, nil
}

// schreibeBestellkopf schreibt den Bestellkopf und liefert, was die Datenbank dabei setzt. Vom
// Warenkorb stehen dort nur die Summen: Gesamtbetrag und Zahl der Exemplare. tokenHash ist
// leer, wenn dieser Lieferant keinen Bestätigungs-Link bekommt.
func (d *BestellDienst) schreibeBestellkopf(ctx context.Context, tx pgx.Tx, auftrag BestellAuftrag, lieferant *repository.Lieferant, posten bestellPosten, tokenHash string, linkEnde time.Time) (repository.BestellkopfAngelegt, error) {
	// Die Kundennummer ist die des Topfs (Lieferant.KundennummerFuer): Händler führen Lernmittel
	// und Bibliothek oft als getrennte Kundenkonten. Sie steht als Abschrift auf der
	// Bestellung, wie Name und Adresse, damit der Beleg auch nach einer Änderung am Lieferanten
	// stimmt.
	kopf, err := repository.LegeBestellkopfAn(ctx, tx, repository.BestellkopfNeu{
		LieferantID:          auftrag.LieferantID,
		LieferantName:        lieferant.Name,
		LieferantEmail:       lieferant.Email,
		Kundennummer:         lieferant.KundennummerFuer(auftrag.Mittel),
		Gesamtbetrag:         posten.gesamtbetrag,
		Menge:                posten.menge,
		TokenHash:            tokenHash,
		LinkGueltigBis:       linkEnde,
		IdempotenzSchluessel: leerAlsNil(auftrag.IdempotenzSchluessel),
		Mittel:               auftrag.Mittel,
		Nachlass:             lieferant.NachlassFuer(auftrag.Mittel),
	})
	// Keine Zeile: Ein Doppelklick mit demselben Schlüssel lief am Unique-Index auf.
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.BestellkopfAngelegt{}, errBestellungDuplikat
	}
	if err != nil {
		return repository.BestellkopfAngelegt{}, fmt.Errorf("bestellverlauf insert: %w", err)
	}
	return kopf, nil
}

// leerAlsNil macht aus einem leeren Text einen fehlenden Wert: Der Idempotenz-Schlüssel ist
// in der Spalte NULL, wenn die Oberfläche keinen schickt.
func leerAlsNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// errBestellungDuplikat meldet, dass es zu diesem Idempotenz-Schlüssel schon eine Bestellung
// gibt (Doppelklick). LegeAn liefert dann die bestehende Bestellung mit
// BereitsVorhanden.
var errBestellungDuplikat = errors.New("bestellung mit diesem idempotenz-schlüssel existiert bereits")

// ladeBestehendeBestellung liest die Bestellung, die es zum Idempotenz-Schlüssel schon gibt,
// am Pool und außerhalb der zurückgerollten Transaktion. Das Ergebnis trägt nur die Meldung;
// Etiketten und Mail gab es beim ersten Lauf.
func (d *BestellDienst) ladeBestehendeBestellung(ctx context.Context, idempotenzSchluessel string) (*BestellErgebnis, error) {
	var erg BestellErgebnis
	erg.BereitsVorhanden = true
	var err error
	erg.BestellungID, erg.LieferantName, erg.Menge, err = repository.LadeBestellungZuIdempotenzSchluessel(ctx, d.datenbank.Pool, idempotenzSchluessel)
	if err != nil {
		return nil, fmt.Errorf("bestehende bestellung laden: %w", err)
	}
	return &erg, nil
}
