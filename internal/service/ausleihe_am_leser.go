package service

import (
	"context"
	"errors"
	"fmt"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// SperreAktivenLeser sperrt die Zeile des Lesers. Gelesen wurde er vor der Transaktion; liegt er
// inzwischen im Papierkorb, kommt ErrNichtGefunden. Sperre und Anonymisierung übernimmt leser aus
// dem Stand unter der Sperre, damit die Prüfung danach (pruefeAusleihSperren, PruefeSperreAmLeser)
// nicht den Stand von vorher liest.
func SperreAktivenLeser(ctx context.Context, tx pgx.Tx, leser *repository.Leser) error {
	st, err := repository.SperreLeserzeile(ctx, tx, leser.ID)
	if errors.Is(err, repository.ErrLeserNichtGefunden) {
		return meldung(ErrNichtGefunden, "Aktiver Leser nicht gefunden")
	}
	if err != nil {
		return err
	}
	leser.IstAnonymisiert = st.Anonymisiert
	leser.IstVonHandGesperrt = st.VonHand
	leser.IstGesperrt = st.VomProgramm
	leser.Sperrgrund = nil
	if st.Grund != "" {
		leser.Sperrgrund = &st.Grund
	}
	return nil
}

// zaehleAktiveSchuelerAusleihen sperrt die Zeile des Lesers (FOR UPDATE), damit zwei
// gleichzeitige Ausleihen das Limit nicht gemeinsam überschreiten, und zählt die Ausleihen eines
// Schülers außer den Lernmitteln. Für alle anderen Leser ist das Ergebnis 0.
func (d *AusleihDienst) zaehleAktiveSchuelerAusleihen(ctx context.Context, tx pgx.Tx, vorgang *ausleihVorgang) (int, error) {
	if err := SperreAktivenLeser(ctx, tx, vorgang.leser); err != nil {
		return 0, err
	}
	if !vorgang.istSchueler() {
		return 0, nil
	}
	// Lernmittel zählen nicht ins Limit.
	return repository.ZaehleOffeneBuechereiAusleihen(ctx, tx, vorgang.leserID)
}

// istEigeneRueckgabe sagt, ob der geöffnete Leser sein eigenes Buch scannt; dann ist es eine
// gewöhnliche Rückgabe und keine Fremdrückgabe.
func istEigeneRueckgabe(vorgang *ausleihVorgang, offeneAusleihe *repository.Ausleihe) bool {
	if offeneAusleihe == nil {
		return false
	}
	return offeneAusleihe.SchuelerID != nil && *offeneAusleihe.SchuelerID == vorgang.leserID
}

// sperreUndPruefeExemplar sperrt die Zeile des Exemplars, nach Leser und Ausleihe wie beim
// Nachbuchen, und liest seinen Stand unter der Sperre neu. Der Scan hat das Exemplar vor der
// Transaktion gelesen; wurde es seitdem ausgesondert oder gesperrt, etwa vom Abschluss einer
// Inventur, entsteht keine Ausleihe, und der nächste Scan holt es zurück wie jedes andere.
func sperreUndPruefeExemplar(ctx context.Context, tx pgx.Tx, exemplarID string, neueAusleihe bool) error {
	stand, err := repository.SperreExemplarzeile(ctx, tx, exemplarID)
	if errors.Is(err, repository.ErrExemplarNichtGefunden) {
		return meldung(ErrNichtGefunden, meldungBuchEbenGeloescht)
	}
	if err != nil || !neueAusleihe {
		return err
	}
	if stand.Ausgesondert {
		return meldung(ErrUngueltigerZustand, "Das Buch wurde eben ausgesondert. Ein zweiter Scan reaktiviert es.")
	}
	if !stand.Ausleihbar {
		return meldung(ErrUngueltigerZustand, "Das Buch wurde eben gesperrt. Ein zweiter Scan reaktiviert es.")
	}
	return nil
}

// pruefeSchuelerAusleihlimit hält das Ausleihlimit eines Schülers. Lernmittel und jede Rückgabe
// sind ausgenommen: Bei einer Rückgabe entsteht keine Ausleihe, die zählen könnte.
func (d *AusleihDienst) pruefeSchuelerAusleihlimit(ctx context.Context, vorgang *ausleihVorgang, exemplar *repository.Exemplar, anzahlOffene int, neueAusleihe bool) error {
	if !vorgang.istSchueler() {
		return nil
	}
	if !neueAusleihe {
		return nil
	}
	einst, err := d.ladeEinstellungen(ctx)
	if err != nil {
		return err
	}
	if !exemplar.IstLernmittel && anzahlOffene >= einst.MaxAusleihenSchueler {
		return Sperre("Ausleihlimit von %d Büchern überschritten, ausgeliehen sind schon %d", einst.MaxAusleihenSchueler, anzahlOffene)
	}
	return nil
}

// pruefeVormerkungKonflikt weist die Ausleihe ab, wenn das Exemplar für einen anderen Schüler
// abholbereit liegt. Bei jeder Rückgabe entfällt die Prüfung, auch bei der Fremdrückgabe, die
// das Exemplar nur zurücknimmt; die Vormerkung bedient danach bedieneVormerkung.
func (d *AusleihDienst) pruefeVormerkungKonflikt(ctx context.Context, tx pgx.Tx, exemplarID string, vorgang *ausleihVorgang, neueAusleihe bool) error {
	if !neueAusleihe {
		return nil
	}
	reserviert, bereit, err := repository.FindeVormerkungAmExemplar(ctx, tx, exemplarID)
	if err != nil {
		return err
	}
	if bereit && (!vorgang.istSchueler() || vorgang.leserID != reserviert.LeserID) {
		return &meldungsfehler{art: ErrKonflikt,
			satz:       fmt.Sprintf("Achtung: dieses Exemplar ist noch für %s %s reserviert", reserviert.Vorname, reserviert.Nachname),
			ohnePerson: "Achtung: dieses Exemplar ist noch für jemand anderen reserviert"}
	}
	return nil
}

// verarbeiteFreiesAmLeser leiht ein freies Exemplar dem geöffneten Leser aus. Warten vor ihm so viele
// Schüler auf den Titel, wie Exemplare im Regal stehen, bekommt er es nicht: Es geht ins Abholfach des
// Ersten von ihnen, wie nach einer Rückgabe.
func (d *AusleihDienst) verarbeiteFreiesAmLeser(ctx context.Context, tx pgx.Tx, exemplar *repository.Exemplar, vorgang *ausleihVorgang, bearbeiterID string, erg *AusleihErgebnis) (*AusleihErgebnis, error) {
	fuerAndere, err := repository.IstFuerAndereVorgemerkt(ctx, tx, exemplar.TitelID, vorgang.leserID)
	if err != nil {
		return nil, err
	}
	if fuerAndere {
		zurueckgelegt, err := d.legeFuerWartendenZurueck(ctx, tx, exemplar, erg, &vorgang.leserID)
		if err != nil {
			return nil, err
		}
		if zurueckgelegt {
			return erg, nil
		}
	}
	return d.verarbeiteAusleihe(ctx, tx, exemplar, vorgang, bearbeiterID, erg)
}

// BucheAmLeser leiht ein freies Exemplar dem geöffneten Leser aus, außer es ist für einen anderen
// zurückzulegen (verarbeiteFreiesAmLeser). Ist es verliehen, ist der Scan eine Rückgabe: beim Leser
// selbst eine gewöhnliche, bei jemand anderem eine Fremdrückgabe; ausleihen kann es dann erst der
// nächste Scan.
func (d *AusleihDienst) BucheAmLeser(
	ctx context.Context,
	exemplar *repository.Exemplar,
	aktiverLeserID *string,
	bearbeiterID string,
	uebergehen bool,
) (*AusleihErgebnis, error) {
	erg := &AusleihErgebnis{}

	// Ob das Exemplar gesperrt ist, prüft sperreUndPruefeExemplar unter der Zeilensperre und nur
	// für eine neue Ausleihe: Ein gesperrtes verliehenes Buch muss sich zurückgeben lassen.

	// Die Sperren prüft erst der Schritt nach dem Lesen der Ausleihe: Sie hängen davon ab, ob
	// das Buch diesem Leser gehört.
	vorgang, err := d.ladeVorgang(ctx, exemplar, aktiverLeserID)
	if err != nil {
		return nil, err
	}

	tx, err := d.ausleihAbfragen.BeginneTx(ctx)
	if err != nil {
		return nil, err
	}
	defer db.Verwerfe(ctx, tx)

	anzahlOffene, err := d.zaehleAktiveSchuelerAusleihen(ctx, tx, vorgang)
	if err != nil {
		return nil, err
	}

	offeneAusleihe, err := d.ausleihAbfragen.SperreOffene(ctx, tx, exemplar.ID)
	if err != nil {
		return nil, err
	}

	istEigene := istEigeneRueckgabe(vorgang, offeneAusleihe)
	// Eine Ausleihe entsteht nur am freien Exemplar. Beide Rückgaben nehmen bloß zurück; die
	// Fremdrückgabe bekommt den Vorgang nicht einmal.
	neueAusleihe := offeneAusleihe == nil

	if err := sperreUndPruefeExemplar(ctx, tx, exemplar.ID, neueAusleihe); err != nil {
		return nil, err
	}

	// Die Schranken der Ausleihe (Sperren, Ausleihlimit, fremde Vormerkung) gelten nur, wenn
	// wirklich eine Ausleihe entsteht: Wer gesperrt oder am Limit ist, muss sein Buch und auch
	// das eines Mitschülers abgeben können. Die Ausleihe liegt hier unter FOR UPDATE, der Fall
	// ändert sich bis zum Commit nicht mehr.
	//
	// Die Sperren gelten der Art des Lesers nach (pruefeAusleihSperren: ein Kollege wird nie
	// gesperrt). Gezählt wird über den Pool; ein einfaches SELECT wartet auf keine Zeilensperre
	// dieser Transaktion.
	if neueAusleihe {
		lage, err := pruefeAusleihSperren(ctx, d.pool, vorgang.leser, exemplar.IstLernmittel, uebergehen)
		if err != nil {
			return nil, err
		}
		vorgang.uebergangen = lage.uebergangen
	}

	if err := d.pruefeSchuelerAusleihlimit(ctx, vorgang, exemplar, anzahlOffene, neueAusleihe); err != nil {
		return nil, err
	}

	if err := d.pruefeVormerkungKonflikt(ctx, tx, exemplar.ID, vorgang, neueAusleihe); err != nil {
		return nil, err
	}

	if offeneAusleihe == nil {
		return d.verarbeiteFreiesAmLeser(ctx, tx, exemplar, vorgang, bearbeiterID, erg)
	}
	if istEigene {
		return d.verarbeiteEigeneRueckgabe(ctx, tx, exemplar, vorgang, offeneAusleihe, bearbeiterID, erg)
	}
	return d.verarbeiteFremdrueckgabe(ctx, tx, exemplar, offeneAusleihe, bearbeiterID, erg)
}
