package service

import (
	"context"
	"fmt"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// bedieneVormerkung stellt das zurückgegebene Buch in der Transaktion der Rückgabe dem nächsten
// Wartenden bereit, der abholen darf, und trägt ihn in das Ergebnis ein.
//
// rueckgeberID ist, wer das Buch gerade zurückgibt (nil ohne Ausleiher). Seine eigene
// Vormerkung wird übergangen: Sonst stellte er sich das Buch beim Zurückgeben selbst wieder
// bereit und hielte die Warteschlange an.
//
// Ein Fehler kommt zurück, und der Aufrufer rollt die Rückgabe zurück: Meldete die Theke „ins
// Abholfach legen", während die Vormerkung wartend bliebe, läge das Buch im Fach und wäre
// zugleich frei ausleihbar. Die Theke wiederholt den Scan.
//
// Ein gesperrtes oder ausgesondertes Buch bekommt niemand: Es kann verliehen gesperrt worden sein
// (etwa „Einband lose“) und kommt so zurück. Die Vormerkung wartet weiter, wie beim Nachrücken
// (repository.RueckeNachMitExemplar); gelesen wird unter der Sperre der Zeile, damit kein
// gleichzeitiges Sperren dazwischenkommt.
func (d *AusleihDienst) bedieneVormerkung(ctx context.Context, tx pgx.Tx, exemplar *repository.Exemplar, erg *AusleihErgebnis, rueckgeberID *string) error {
	stand, err := repository.SperreExemplarzeile(ctx, tx, exemplar.ID)
	if err != nil {
		return fmt.Errorf("stand des exemplars für die vormerkung: %w", err)
	}
	if !stand.Ausleihbar || stand.Ausgesondert {
		return nil
	}

	// Die älteste wartende Vormerkung eines Schülers, der abholen darf; die des Schülers, der
	// gerade zurückgibt, ist ausgenommen.
	wartende, da, err := repository.SperreNaechsteWartendeVormerkung(ctx, tx, exemplar.TitelID, rueckgeberID)
	if err != nil {
		return fmt.Errorf("wartende Vormerkung ermitteln: %w", err)
	}
	if !da {
		return nil // niemand wartet — der Normalfall
	}

	// Das Buch liegt bis zum Ende der Abholfrist bereit, gerechnet ab der Uhr des Dienstes wie
	// beim Nachrücken in der Warteschlange (repository.BestimmeAbholfrist).
	frist, err := repository.BestimmeAbholfrist(ctx, tx, d.heute())
	if err != nil {
		return fmt.Errorf("abholfrist für vormerkung %s: %w", wartende.ID, err)
	}
	if err := repository.StelleVormerkungBereit(ctx, tx, wartende.ID, exemplar.ID, frist); err != nil {
		return fmt.Errorf("vormerkung %s auf 'abholbereit' setzen: %w", wartende.ID, err)
	}

	erg.nenneWartenden(exemplar, wartende.Vorname, wartende.Nachname, wartende.Klasse)
	return nil
}

// nenneWartenden trägt ein, für wen das Exemplar im Abholfach liegt.
func (e *AusleihErgebnis) nenneWartenden(exemplar *repository.Exemplar, vorname, nachname, klasse string) {
	e.HatVormerkung = true
	e.VormerkungTitel = exemplar.Titel
	e.VorgemerktFuer = repository.NameMitKlasse(vorname, nachname, klasse)
}

// legeFuerWartendenZurueck teilt ein Exemplar, das niemand ausgeliehen hat, dem nächsten wartenden
// Schüler zu, der abholen darf, wie eine Rückgabe (bedieneVormerkung), und schreibt es fest. Der Aufrufer
// hat das Exemplar gesperrt und danach gesehen, dass es in keinem Abholfach liegt. ohneLeser nimmt den
// geöffneten Leser aus. false heißt, es ging an niemanden: Keiner wartet, oder ein anderer Platz hat es
// verliehen, während der Scan auf die Sperre wartete.
func (d *AusleihDienst) legeFuerWartendenZurueck(ctx context.Context, tx pgx.Tx, exemplar *repository.Exemplar, erg *AusleihErgebnis, ohneLeser *string) (bool, error) {
	dazwischen, err := d.ausleihAbfragen.FindeOffene(ctx, exemplar.ID)
	if err != nil || dazwischen != nil {
		return false, err
	}
	if err := d.bedieneVormerkung(ctx, tx, exemplar, erg, ohneLeser); err != nil || !erg.HatVormerkung {
		return false, err
	}
	// Das Buch verlässt das Regal. Ohne den Stempel suchte eine laufende Inventur es dort
	// (docs/invarianten.md, Abschnitt 1).
	if err := repository.StempleBewegungZum(ctx, tx, exemplar.ID, nil); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	erg.Art = "abholfach"
	erg.Exemplar = exemplar
	return true, nil
}

// verarbeiteFreiesExemplar beantwortet den Scan eines Buchs, das niemand ausgeliehen hat, ohne
// geöffneten Leser. Wartet ein Schüler darauf, hat die Theke es für ihn aus dem Regal geholt
// (repository.VormerkungImRegal), und es geht ins Abholfach. Liegt es dort schon, nennt die Antwort noch
// einmal, für wen. Hat es niemand abgeholt, kommt es damit aus dem Abholfach zurück wie jedes Buch, das
// ins Regal geht. Sonst ist der Scan ein Fehler: Ein freies Buch lässt sich nicht zurückgeben, und ginge
// es an das angemeldete Konto, sammelte, wer Rückläufer sortiert, Bücher auf seinem eigenen Namen.
//
// Gesperrt wird vor dem Blick ins Abholfach: Scannen zwei Plätze dasselbe Buch zugleich, legte es der
// zweite sonst auch für den Nächsten zurück.
func (d *AusleihDienst) verarbeiteFreiesExemplar(ctx context.Context, tx pgx.Tx, exemplar *repository.Exemplar, erg *AusleihErgebnis) (*AusleihErgebnis, error) {
	if err := sperreUndPruefeExemplar(ctx, tx, exemplar.ID, true); err != nil {
		return nil, err
	}
	liegt, bereit, err := repository.FindeVormerkungAmExemplar(ctx, tx, exemplar.ID)
	if err != nil {
		return nil, err
	}
	if bereit {
		erg.nenneWartenden(exemplar, liegt.Vorname, liegt.Nachname, liegt.Klasse)
		erg.Art, erg.Exemplar, erg.LagSchonImAbholfach = "abholfach", exemplar, true
		return erg, nil
	}
	zurueckgelegt, err := d.legeFuerWartendenZurueck(ctx, tx, exemplar, erg, nil)
	if err != nil {
		return nil, err
	}
	if zurueckgelegt {
		return erg, nil
	}
	nichtAbgeholt, err := repository.NimmAusDemAbholfach(ctx, tx, exemplar.ID)
	if err != nil {
		return nil, err
	}
	if !nichtAbgeholt {
		return nil, meldung(ErrUngueltigerZustand, "Dieses Buchexemplar ist aktuell nicht ausgeliehen")
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	erg.Art, erg.Exemplar = "rueckgabe", exemplar
	return erg, nil
}

// NimmZurueck bucht die Rückgabe eines Exemplars, das ohne geöffneten Leser gescannt wurde. Ein
// freies Exemplar beantwortet verarbeiteFreiesExemplar; ausgeliehen wird über den Ausweis, nicht
// dadurch, dass ein angemeldetes Konto ein Buch scannt.
func (d *AusleihDienst) NimmZurueck(
	ctx context.Context,
	exemplar *repository.Exemplar,
	bearbeiterID string,
) (*AusleihErgebnis, error) {
	erg := &AusleihErgebnis{}

	tx, err := d.ausleihAbfragen.BeginneTx(ctx)
	if err != nil {
		return nil, err
	}
	defer db.Verwerfe(ctx, tx)

	offeneAusleihe, err := d.ausleihAbfragen.SperreOffene(ctx, tx, exemplar.ID)
	if err != nil {
		return nil, err
	}

	if offeneAusleihe == nil {
		return d.verarbeiteFreiesExemplar(ctx, tx, exemplar, erg)
	}

	return d.verarbeiteRueckgabe(ctx, tx, exemplar, offeneAusleihe, bearbeiterID, erg)
}

// verarbeiteRueckgabe bucht die Rückgabe eines verliehenen Buchs samt Vormerkung, gleich wer es
// ausgeliehen hat.
func (d *AusleihDienst) verarbeiteRueckgabe(ctx context.Context, tx pgx.Tx, exemplar *repository.Exemplar, offeneAusleihe *repository.Ausleihe, bearbeiterID string, erg *AusleihErgebnis) (*AusleihErgebnis, error) {
	var ausleiher *repository.Leser
	if offeneAusleihe.SchuelerID != nil {
		var err error
		// Der Ausleiher kann ein Kollege sein: LeserAbfragen.Finde liest alle Leser, die Sicht
		// schueler nur die Schüler.
		ausleiher, err = d.leserAbfragen.Finde(ctx, *offeneAusleihe.SchuelerID)
		if err != nil {
			return nil, err
		}
	}

	if err := d.ausleihAbfragen.BucheRueckgabe(ctx, tx, offeneAusleihe.ID, bearbeiterID, false); err != nil {
		return nil, err
	}

	// Die eigene Vormerkung des Schülers zählt nicht, sonst stellte er sich das Buch selbst
	// wieder bereit.
	if err := d.bedieneVormerkung(ctx, tx, exemplar, erg, offeneAusleihe.SchuelerID); err != nil {
		return nil, err
	}

	// Der Eintrag ins Protokoll steht in der Transaktion der Rückgabe.
	if offeneAusleihe.SchuelerID != nil {
		if err := d.protokollAbfragen.ProtokolliereRueckgabe(ctx, tx, exemplar.ID, *offeneAusleihe.SchuelerID, "", bearbeiterID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	erg.Art = "rueckgabe"
	erg.Exemplar = exemplar
	erg.Leser = ausleiher
	erg.AusleiheID = &offeneAusleihe.ID
	return erg, nil
}
