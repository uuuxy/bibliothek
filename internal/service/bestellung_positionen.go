package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Die Positionen einer Bestellung: Jede wird geprüft, ihre Barcodes werden reserviert, und aus ihr
// entstehen die Exemplare im Zulauf, ihre Etiketten und ihr Teil der Summe nach dem Nachlass des
// Topfs.

// positionsErgebnis bündelt die aus einer einzelnen Bestellposition erzeugten Daten.
type positionsErgebnis struct {
	bestellterTitel BestellterTitel
	position        repository.BestellpositionNeu
	exemplare       []repository.ExemplarNeu
	etiketten       []BestellEtikett
	betrag          betrag.Cent
}

// bestellPosten ist, was die Positionen eines Warenkorbs zusammen ergeben.
type bestellPosten struct {
	etiketten      []BestellEtikett
	bestellteTitel []BestellterTitel
	positionen     []repository.BestellpositionNeu
	exemplare      []repository.ExemplarNeu
	gesamtbetrag   betrag.Cent
	menge          int
}

// verarbeitePositionen prüft jede Position, reserviert ihre Barcodes und sammelt Exemplare,
// Etiketten und Summen der Bestellung.
func (d *BestellDienst) verarbeitePositionen(ctx context.Context, tx pgx.Tx, auftrag BestellAuftrag, lieferant *repository.Lieferant) (bestellPosten, error) {
	posten := bestellPosten{etiketten: make([]BestellEtikett, 0), bestellteTitel: make([]BestellterTitel, 0)}
	if err := d.katalogAbfragen.SperreTitel(ctx, tx, titelDerPositionen(auftrag.Positionen)); err != nil {
		return bestellPosten{}, err
	}
	nachlass := lieferant.NachlassFuer(auftrag.Mittel)
	for i, position := range auftrag.Positionen {
		erg, err := d.verarbeitePosition(ctx, tx, position, lieferant, nachlass)
		if err != nil {
			// Der Warenkorb schickt die Positionen in der Reihenfolge seiner Liste.
			return bestellPosten{}, &BestellpositionFehler{Position: i + 1, Grund: err}
		}
		posten.bestellteTitel = append(posten.bestellteTitel, erg.bestellterTitel)
		posten.positionen = append(posten.positionen, erg.position)
		posten.exemplare = append(posten.exemplare, erg.exemplare...)
		// Der Topf jedes Etiketts ist der Topf dieser Bestellung, derselbe Wert, den
		// repository.ExemplarTopfSQL später aus bestellungen_verlauf.mittel liest. Die Exemplare
		// entstehen erst in dieser Transaktion und lassen sich noch nicht abfragen.
		// TestEtikettenWegeDruckenDasselbe hält die Wege am PDF zusammen.
		for i := range erg.etiketten {
			erg.etiketten[i].Topf = auftrag.Mittel
		}
		posten.etiketten = append(posten.etiketten, erg.etiketten...)
		posten.gesamtbetrag += erg.betrag
		posten.menge += erg.position.Menge
	}
	if posten.gesamtbetrag > repository.HoechsteBestellsumme {
		return bestellPosten{}, repository.ErrBestellsummeZuHoch
	}
	return posten, nil
}

// schreibeExemplareUndPositionen hängt die Exemplare an den geschriebenen Bestellkopf und
// schreibt sie und die Positionen; deren Ladenpreise ergänzen fehlende Listenpreise.
func (d *BestellDienst) schreibeExemplareUndPositionen(ctx context.Context, tx pgx.Tx, bestellungID string, posten bestellPosten) error {
	for i := range posten.exemplare {
		posten.exemplare[i].BestellungID = bestellungID
	}
	if err := d.katalogAbfragen.LegeExemplareAn(ctx, tx, posten.exemplare); err != nil {
		return fmt.Errorf("bulk insert error: %w", err)
	}
	if err := repository.SchreibeBestellpositionen(ctx, tx, bestellungID, posten.positionen); err != nil {
		return fmt.Errorf("position bulk insert: %w", err)
	}
	if err := repository.ErgaenzeListenpreise(ctx, tx, bestellungID); err != nil {
		return fmt.Errorf("listenpreise ergänzen: %w", err)
	}
	return nil
}

// verarbeitePosition lädt den Titel einer geprüften Bestellposition, reserviert die Barcodes und
// erzeugt die Exemplare samt ihren Etiketten.
func (d *BestellDienst) verarbeitePosition(ctx context.Context, tx pgx.Tx, position BestellAuftragPosition, lieferant *repository.Lieferant, nachlass int) (*positionsErgebnis, error) {
	lieferantName := lieferant.Name
	// Getippt ist der Ladenpreis; die Schule zahlt ihn nach dem Nachlass ihres Topfs. Die Position
	// behält den Ladenpreis, die Exemplare tragen den Preis nach Nachlass, die Summe den Betrag der
	// Zeile.
	netto := position.Preis.NachNachlass(nachlass)

	titel, err := d.katalogAbfragen.LadeTitel(ctx, tx, position.TitelID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTitelUnbekannt
		}
		return nil, err
	}

	erg := &positionsErgebnis{
		bestellterTitel: BestellterTitel{
			Titel:  titel.Titel,
			Autor:  titel.Autor,
			ISBN:   titel.ISBN,
			Verlag: titel.Verlag,
			Menge:  position.Menge,
		},
		position: repository.BestellpositionNeu{
			TitelID:         position.TitelID,
			TitelName:       titel.Titel,
			ISBN:            titel.ISBN,
			Menge:           position.Menge,
			Einzelpreis:     position.Preis,
			MitVorabBarcode: position.MitVorabBarcode,
		},
		betrag: position.Preis.ZeileNachNachlass(position.Menge, nachlass),
	}

	// Jedes Exemplar bekommt seinen Barcode schon mit der Bestellung, auch ohne Barcodebogen.
	barcodes, err := d.katalogAbfragen.ErzeugeBarcodes(ctx, position.Menge)
	if err != nil {
		return nil, fmt.Errorf("sequence error: %w", err)
	}

	// Text für Menschen und Status für das Programm sind getrennt: Die Notiz nennt den
	// Lieferanten, die Spalte steuert den Weg des Exemplars.
	statusText := fmt.Sprintf("Im Zulauf - %s", lieferantName)
	bestellstatus := "im_zulauf"
	if !position.MitVorabBarcode {
		statusText = fmt.Sprintf("Bestellt ohne Vorab-Barcode - %s", lieferantName)
		bestellstatus = "bestellt"
	}

	// Beklebt der Händler selbst, gilt das Exemplar sofort als etikettiert. Sonst stünde ein
	// fertig beklebt geliefertes Buch dauerhaft auf der Nachdruck-Liste. Beide Bedingungen
	// müssen zutreffen: Ohne erzeugten Barcode steht für diese Position nichts auf dem
	// Barcodebogen, der Händler kann nichts aufkleben, und das Etikett bleibt Aufgabe der
	// Schule.
	beklebtGeliefert := lieferant.IstHauptlieferant && position.MitVorabBarcode

	for i := 0; i < position.Menge; i++ {
		barcodeID := barcodes[i]
		erg.exemplare = append(erg.exemplare, repository.ExemplarNeu{
			TitelID:         position.TitelID,
			BarcodeID:       barcodeID,
			ZustandNotiz:    statusText,
			Bestellstatus:   bestellstatus,
			IstAusleihbar:   false,
			EtikettGedruckt: beklebtGeliefert,
			Einkaufspreis:   netto,
		})

		// Auf den Barcodebogen für den Lieferanten kommt das Exemplar nur auf Wunsch.
		if position.MitVorabBarcode {
			erg.etiketten = append(erg.etiketten, BestellEtikett{
				BarcodeID: barcodeID,
				Titel:     titel.Titel,
				Autor:     titel.Autor,
				ISBN:      titel.ISBN,
				Signatur:  titel.Signatur,
				// Die Exemplare entstehen in dieser Transaktion mit erworben_am = heute in der Zone
				// der Schule (Vorgabe der Spalte). Das Jahr dieses Tages liest später auch die Seite
				// des Lieferanten aus der Datenbank.
				AnschaffungsJahr: strconv.Itoa(schulzeit.Jetzt().Year()),
			})
		}
	}

	return erg, nil
}
