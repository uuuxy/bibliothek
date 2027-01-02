package service

import (
	"context"
	"errors"
	"slices"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/lmfplan"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// VerlaengerteFrist rechnet die neue Frist einer Ausleihe, für die Theke und das Schülerkonto: tage ab
// dem späteren von alter Frist und jetzt. Wer vor dem Ablauf verlängert, verliert die übrigen Tage
// nicht, und eine überfällige Ausleihe bekommt keine Frist in der Vergangenheit. Ein Abgänger
// verlängert außer beim Schulbuch nicht über den letzten Schultag vor den Sommerferien hinaus
// (letzterTagDesAbgaengers), in den Ferien also gar nicht; kürzer als bisher wird die Frist dadurch
// nicht. laenger ist false, wenn sie deshalb auf ihrem Tag stehen bleibt: Dann gibt es nichts zu
// verlängern und nichts zu zählen.
func VerlaengerteFrist(alteFrist, jetzt time.Time, tage int, klasse string, lernmittel bool, kalender lmfplan.Ferientabelle) (neueFrist time.Time, laenger bool) {
	basis := jetzt
	if alteFrist.After(basis) {
		basis = alteFrist
	}
	neueFrist = kalender.Tagesfrist(basis, tage)
	if ende, abgaenger := letzterTagDesAbgaengers(klasse, kalender, jetzt); abgaenger && !lernmittel && neueFrist.After(ende) {
		neueFrist = ende
	}
	if neueFrist.Before(jetzt) || !schulzeit.TagesEnde(neueFrist).After(schulzeit.TagesEnde(alteFrist)) {
		return alteFrist, false
	}
	return neueFrist, true
}

// Verlaengerbarkeit sagt, ob ein Schüler eine Ausleihe im Schülerkonto selbst verlängern kann, und
// sonst, warum nicht. Leer heißt: Die Einstellung überlässt das Verlängern der Theke.
type Verlaengerbarkeit string

// Die Werte von Verlaengerbarkeit.
const (
	VerlaengernMoeglich Verlaengerbarkeit = "moeglich"
	// VerlaengernAndererWartet heißt: Ein anderer Schüler hat den Titel vorgemerkt.
	VerlaengernAndererWartet Verlaengerbarkeit = "anderer_wartet"
	VerlaengernHoechstzahl   Verlaengerbarkeit = "hoechstzahl"
	// VerlaengernUeberfaellig heißt: Die Frist ist vorbei. Das Verlängern begänne das Mahnen neu, das
	// entscheidet die Theke.
	VerlaengernUeberfaellig Verlaengerbarkeit = "ueberfaellig"
	VerlaengernSchulbuch    Verlaengerbarkeit = "schulbuch"
	// VerlaengernNurTheke gilt für ein Gerät, ein gesuchtes Buch und bei einer Sperre am Leser. Welcher
	// Fall es ist, sagt das Schülerkonto nicht: Es nennt keine Sperre.
	VerlaengernNurTheke Verlaengerbarkeit = "nur_theke"
	// VerlaengernSchuljahrEnde heißt: Der Abgänger hat schon die letzte Frist vor den Sommerferien.
	VerlaengernSchuljahrEnde Verlaengerbarkeit = "schuljahr_ende"
)

// EigeneAusleihe ist eine laufende Ausleihe im Schülerkonto.
type EigeneAusleihe struct {
	repository.LaufendeAusleihe
	Verlaengerbarkeit Verlaengerbarkeit
	// NochVerlaengerbar zählt, wie oft der Schüler sie nach der Einstellung noch verlängern darf.
	NochVerlaengerbar int
	// neueFrist gilt nach dem Verlängern; gesetzt, wenn es möglich ist.
	neueFrist time.Time
}

// LadeEigeneAusleihen liest die laufenden Ausleihen des Schülers und sagt zu jeder, ob er sie selbst
// verlängern kann. ErrNichtGefunden, wenn er nicht mehr in der Leserdatei steht.
func LadeEigeneAusleihen(ctx context.Context, pool db.Pool, schuelerID string, jetzt time.Time) ([]EigeneAusleihe, error) {
	schueler, err := ladeSchueler(ctx, pool, schuelerID)
	if err != nil {
		return nil, err
	}
	return ladeEigeneAusleihen(ctx, pool, schueler, jetzt)
}

// VerlaengernAbgelehntFehler heißt: Der Schüler kann die Ausleihe nicht selbst verlängern.
type VerlaengernAbgelehntFehler struct {
	Grund Verlaengerbarkeit
}

func (e *VerlaengernAbgelehntFehler) Error() string {
	return "selbst verlängern abgelehnt: " + string(e.Grund)
}

// FristGeaendertFehler heißt: Die Ausleihe hat eine andere Frist als die gezeigte. Ein früherer Auftrag
// hat schon gewirkt, etwa einer, dessen Antwort verloren ging.
type FristGeaendertFehler struct {
	Frist time.Time
}

func (e *FristGeaendertFehler) Error() string {
	return "die frist steht schon auf " + e.Frist.Format(time.DateOnly)
}

// VerlaengereEigeneAusleihe verlängert eine Ausleihe des Schülers um die eingestellten Tage und liefert
// sie mit der neuen Frist. gezeigt ist die Frist, die er beim Klick sah. Eine fremde oder
// zurückgegebene Ausleihe ist ErrNichtGefunden; sonst kommen *FristGeaendertFehler und
// *VerlaengernAbgelehntFehler.
//
// Geurteilt wird unter der Sperre der Leserzeile, die auch die Theke zuerst nimmt: Zwei Klicks zugleich
// rechnen nacheinander, und eine Sperre am Leser im selben Augenblick hält das Verlängern noch an.
func VerlaengereEigeneAusleihe(ctx context.Context, pool db.Pool, schuelerID, ausleiheID string, gezeigt, jetzt time.Time) (EigeneAusleihe, error) {
	schueler, err := ladeSchueler(ctx, pool, schuelerID)
	if err != nil {
		return EigeneAusleihe{}, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return EigeneAusleihe{}, err
	}
	defer db.Verwerfe(ctx, tx)
	if err := SperreAktivenLeser(ctx, tx, schueler); err != nil {
		return EigeneAusleihe{}, err
	}

	ausleihe, err := findeEigeneAusleihe(ctx, tx, schueler, ausleiheID, jetzt)
	if err != nil {
		return EigeneAusleihe{}, err
	}
	if !schulzeit.TagesEnde(gezeigt).Equal(schulzeit.TagesEnde(ausleihe.RueckgabeFrist)) {
		return EigeneAusleihe{}, &FristGeaendertFehler{Frist: ausleihe.RueckgabeFrist}
	}
	if ausleihe.Verlaengerbarkeit != VerlaengernMoeglich {
		return EigeneAusleihe{}, &VerlaengernAbgelehntFehler{Grund: ausleihe.Verlaengerbarkeit}
	}
	_, _, err = repository.VerlaengereAusleihe(ctx, tx, ausleiheID, ausleihe.neueFrist)
	if errors.Is(err, pgx.ErrNoRows) {
		return EigeneAusleihe{}, ErrNichtGefunden
	}
	if err != nil {
		return EigeneAusleihe{}, err
	}
	if ausleihe, err = findeEigeneAusleihe(ctx, tx, schueler, ausleiheID, jetzt); err != nil {
		return EigeneAusleihe{}, err
	}
	return ausleihe, tx.Commit(ctx)
}

// ladeSchueler lädt den Leser mit den Schaltern seiner Sperre; ErrNichtGefunden, wenn er im Papierkorb
// liegt.
func ladeSchueler(ctx context.Context, pool db.Pool, schuelerID string) (*repository.Leser, error) {
	schueler, err := repository.NewLeserAbfragen(pool).Finde(ctx, schuelerID)
	if err == nil && schueler == nil {
		return nil, ErrNichtGefunden
	}
	return schueler, err
}

// findeEigeneAusleihe sucht unter den laufenden Ausleihen des Schülers die genannte.
func findeEigeneAusleihe(ctx context.Context, q repository.Datenbank, schueler *repository.Leser, ausleiheID string, jetzt time.Time) (EigeneAusleihe, error) {
	ausleihen, err := ladeEigeneAusleihen(ctx, q, schueler, jetzt)
	if err != nil {
		return EigeneAusleihe{}, err
	}
	i := slices.IndexFunc(ausleihen, func(a EigeneAusleihe) bool { return a.AusleiheID == ausleiheID })
	if i < 0 {
		return EigeneAusleihe{}, ErrNichtGefunden
	}
	return ausleihen[i], nil
}

func ladeEigeneAusleihen(ctx context.Context, q repository.Datenbank, schueler *repository.Leser, jetzt time.Time) ([]EigeneAusleihe, error) {
	einst, err := repository.LadeEinstellungen(ctx, q)
	if err != nil {
		return nil, err
	}
	laufende, err := repository.LadeLaufendeAusleihen(ctx, q, schueler.ID)
	if err != nil {
		return nil, err
	}
	ausleihen := make([]EigeneAusleihe, 0, len(laufende))
	for _, l := range laufende {
		ausleihen = append(ausleihen, beurteileVerlaengern(l, schueler, einst, jetzt))
	}
	return ausleihen, nil
}

// beurteileVerlaengern sagt zu einer Ausleihe des Schülers, ob er sie selbst verlängern kann. Treffen
// mehrere Gründe zu, nennt sie den, der dem Kind am meisten sagt.
func beurteileVerlaengern(l repository.LaufendeAusleihe, schueler *repository.Leser, einst *repository.SystemEinstellungen, jetzt time.Time) EigeneAusleihe {
	a := EigeneAusleihe{LaufendeAusleihe: l}
	if einst.MaxVerlaengerungenSchueler == 0 {
		return a
	}
	a.NochVerlaengerbar = max(einst.MaxVerlaengerungenSchueler-l.Verlaengerungen, 0)
	switch {
	case l.IstLernmittel:
		a.Verlaengerbarkeit = VerlaengernSchulbuch
	case l.GesuchtSeit != nil:
		// Vor der Frist geprüft: Nach seiner Angabe ist das Buch zurück, er kann es nicht noch einmal bringen.
		a.Verlaengerbarkeit = VerlaengernNurTheke
	case l.RueckgabeFrist.Before(jetzt):
		a.Verlaengerbarkeit = VerlaengernUeberfaellig
	case l.IstGeraet, PruefeSperreAmLeser(schueler, false) != nil:
		a.Verlaengerbarkeit = VerlaengernNurTheke
	case l.AndererWartet:
		a.Verlaengerbarkeit = VerlaengernAndererWartet
	case a.NochVerlaengerbar == 0:
		a.Verlaengerbarkeit = VerlaengernHoechstzahl
	default:
		a.Verlaengerbarkeit = VerlaengernSchuljahrEnde
		neueFrist, laenger := VerlaengerteFrist(l.RueckgabeFrist, jetzt, einst.FristVerlaengerungTage, schueler.Klasse, false,
			lmfplan.FerientabelleAus(einst.Sommerferien))
		if laenger {
			a.Verlaengerbarkeit, a.neueFrist = VerlaengernMoeglich, neueFrist
		}
	}
	return a
}
