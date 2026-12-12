package service

import (
	"context"
	"errors"
	"fmt"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"
)

// versucheReaktivierung behandelt ein gesperrtes oder ausgesondertes Exemplar: Liegt keine
// offene Ausleihe vor, holt der Scan es zurück (Umlauf, Forderung und der nächste Wartende in
// einer Transaktion) und endet mit „info"; ausgeliehen wird erst mit dem nächsten Scan. Ist es verliehen, bleibt der
// Scan eine Rückgabe wie bei Geräten: Die Sperre gilt der Ausleihe, nicht der Rückgabe. fertig
// heißt, dass das Ergebnis steht.
func (d *OmniboxDienst) versucheReaktivierung(ctx context.Context, exemplar *repository.Exemplar, bearbeiterID string, erg *OmniboxErgebnis) (fertig bool, err error) {
	offeneAusleihe, err := d.ausleihAbfragen.FindeOffene(ctx, exemplar.ID)
	if err != nil {
		return false, err
	}

	if offeneAusleihe == nil {
		befund, err := d.holeExemplarZurueck(ctx, exemplar.ID, bearbeiterID)
		if err != nil {
			return false, err
		}
		exemplar.IstAusleihbar = true
		exemplar.IstAusgesondert = false
		exemplar.ZustandNotiz = ""

		erg.Meldung = rueckkehrMeldung(befund)
		erg.AufsichtInformieren = aufsichtHinweis(befund)
		erg.ForderungGeaendert = befund.HatForderungGeaendert()
		// Wartet jemand auf den Titel, liegt das Buch jetzt für ihn bereit: dasselbe Fenster
		// wie nach einer Rückgabe.
		if befund.AbholfachFuer != "" {
			erg.HatVormerkung, erg.VormerkungTitel, erg.VorgemerktFuer = true, exemplar.Titel, befund.AbholfachFuer
		}
		erg.Exemplar = exemplar
		erg.Art = "info"
		return true, nil
	}
	return false, nil
}

// holeExemplarZurueck ist der Scan am Netz über dem Baustein repository.HoleExemplarZurueck, in
// eigener Transaktion, weil hier nichts weiter folgt. Das Nachbuchen legt den Baustein in die
// Transaktion seiner Buchung.
func (d *OmniboxDienst) holeExemplarZurueck(ctx context.Context, exemplarID, bearbeiterID string) (repository.RueckkehrBefund, error) {
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return repository.RueckkehrBefund{}, err
	}
	defer db.Verwerfe(ctx, tx)

	befund, err := repository.HoleExemplarZurueck(ctx, tx, exemplarID, bearbeiterID)
	if errors.Is(err, repository.ErrExemplarNichtGefunden) {
		return repository.RueckkehrBefund{}, meldung(ErrNichtGefunden, meldungBuchEbenGeloescht)
	}
	if err != nil {
		return repository.RueckkehrBefund{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return repository.RueckkehrBefund{}, err
	}
	return befund, nil
}

// rueckkehrMeldung ist der Satz für die Theke. Er nennt die Folge, nicht den Vorgang:
// Die Mitarbeiterin muss wissen, ob das Kind jetzt frei ist — und im Fall der schon
// übergebenen Forderung, dass sie etwas tun muss, das die Anwendung nicht kann.
func rueckkehrMeldung(b repository.RueckkehrBefund) string {
	if b.StornierteForderungen > 0 {
		return fmt.Sprintf("Buch reaktiviert. Die Forderung über %s ist storniert.", b.StornierterBetrag.Euro())
	}
	return "Buch reaktiviert"
}

// aufsichtHinweis ist der Satz für den Fall, den die Anwendung nicht erledigen kann: Der
// Bescheid liegt bei der Schulaufsicht, die Forderung bleibt offen, und jemand muss zum
// Telefon greifen. Leer, wenn nichts zu tun ist.
func aufsichtHinweis(b repository.RueckkehrBefund) string {
	return b.AufsichtHinweis()
}
