package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/repository"
)

// Was ein Warenkorb bestehen muss, bevor die Bestellung die erste Nummer zieht, und woran sie
// scheitern kann.

// Ablehnungen eines Warenkorbs. Die Tür erkennt sie am Wert, nicht am Wortlaut, und setzt den
// Satz für die Person im Bestellwesen. Ein anderer Platz kann Lieferant oder Titel inzwischen
// gelöscht oder den Warenkorb bestellt haben.
var (
	ErrLieferantUnbekannt = errors.New("der Lieferant ist nicht mehr angelegt, bitte einen anderen wählen")
	ErrTitelUnbekannt     = errors.New("der Titel steht nicht mehr im Katalog, bitte aus dem Warenkorb nehmen")
	ErrMengeUngueltig     = errors.New("die Menge muss zwischen 1 und 200 liegen")
	ErrPreisUngueltig     = errors.New("der Preis muss zwischen 0 und 99.999,99 € liegen")
	// ErrZuVieleExemplare: Die Positionen zusammen zögen mehr Nummern, als eine Vergabe hergibt
	// (repository.HoechstensNummernJeVergabe, dieselbe Grenze wie beim Listenimport).
	ErrZuVieleExemplare = errors.New("die Bestellung darf zusammen höchstens 200.000 Exemplare umfassen")
	// ErrTitelDoppelt: Ein Titel steht in zwei Positionen. Die Exemplare hängen an Bestellung und
	// Titel, nicht an der Position; eine spätere Preisänderung der einen träfe die Exemplare beider.
	ErrTitelDoppelt = errors.New("der Titel steht schon in einer anderen Position")
	// ErrNichtImWarenkorb: Ein Titel der Bestellung liegt nicht mehr so im Warenkorb, weil ein
	// anderer Platz ihn bestellt, herausgenommen oder an ihm Menge oder Topf geändert hat. Ohne
	// die Ablehnung ginge er zweimal oder mit dem alten Stand an den Händler.
	ErrNichtImWarenkorb = errors.New("ein Titel liegt nicht mehr so im Warenkorb")
)

// HoechsterEinzelpreis begrenzt den Einzelpreis einer Position so, dass Menge mal Preis in die
// Summe der Bestellung passt (NUMERIC(10,2)); er gilt beim Anlegen und beim Ändern.
const HoechsterEinzelpreis = betrag.Cent(9_999_999)

// BestellpositionFehler nennt die Position des Warenkorbs, an der das Anlegen scheiterte. Die
// Nummer zählt wie die Liste im Warenkorb, ab 1; ohne sie ließe sich der Warenkorb nicht
// berichtigen.
type BestellpositionFehler struct {
	Position int
	Grund    error
}

func (e *BestellpositionFehler) Error() string {
	return fmt.Sprintf("%v (Position %d)", e.Grund, e.Position)
}

func (e *BestellpositionFehler) Unwrap() error { return e.Grund }

// pruefePositionen prüft Menge und Preis jeder Position und die Zahl der Exemplare zusammen.
// Stünde eine Prüfung erst in der Schleife, hätten die Positionen davor schon Nummern gezogen,
// und eine negative Menge am Ende höbe die Summe auf.
func pruefePositionen(positionen []BestellAuftragPosition) error {
	exemplare := 0
	gesehen := make(map[string]int, len(positionen))
	for i, position := range positionen {
		if position.Menge <= 0 || position.Menge > repository.HoechsteMengeJePosition {
			return &BestellpositionFehler{Position: i + 1, Grund: fmt.Errorf("%w, angegeben ist %d", ErrMengeUngueltig, position.Menge)}
		}
		if position.Preis < 0 || position.Preis > HoechsterEinzelpreis {
			return &BestellpositionFehler{Position: i + 1, Grund: ErrPreisUngueltig}
		}
		if erste, doppelt := gesehen[position.TitelID]; doppelt {
			return &BestellpositionFehler{Position: i + 1, Grund: fmt.Errorf("%w (Position %d)", ErrTitelDoppelt, erste)}
		}
		gesehen[position.TitelID] = i + 1
		exemplare += position.Menge
	}
	if exemplare > repository.HoechstensNummernJeVergabe {
		return fmt.Errorf("%w, angegeben sind %d", ErrZuVieleExemplare, exemplare)
	}
	return nil
}

// nimmAusWarenkorb nimmt die bestellten Titel aus dem Warenkorb der Bücherei, in der Transaktion der
// Bestellung: Scheitert sie, bleiben sie liegen. Fehlt einer, hat ihn ein anderer Platz bestellt,
// herausgenommen oder geändert; seine Bestellung wartet bis zum Commit, dann fehlen die Zeilen. So
// wird keine Zeile zweimal bestellt und keine mit einem überholten Stand. Der Preis zählt nicht
// mit: Er lässt sich nach der Bestellung jederzeit ändern und geht nicht an den Händler.
func nimmAusWarenkorb(ctx context.Context, tx pgx.Tx, auftrag BestellAuftrag) error {
	mengen := make([]int, 0, len(auftrag.Positionen))
	for _, position := range auftrag.Positionen {
		mengen = append(mengen, position.Menge)
	}
	genommen, err := repository.LoescheBestellteAusWarenkorb(ctx, tx, auftrag.Mittel, titelDerPositionen(auftrag.Positionen), mengen)
	if err != nil {
		return err
	}
	if genommen < int64(len(auftrag.Positionen)) {
		return ErrNichtImWarenkorb
	}
	return nil
}

// titelDerPositionen nennt die Titel eines Warenkorbs in seiner Reihenfolge.
func titelDerPositionen(positionen []BestellAuftragPosition) []string {
	titelIDs := make([]string, 0, len(positionen))
	for _, position := range positionen {
		titelIDs = append(titelIDs, position.TitelID)
	}
	return titelIDs
}
