package altsoftware

import (
	"context"
	"fmt"
	"sort"
	"time"

	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/uebernahme"

	"github.com/jackc/pgx/v5"
)

// AusleihBericht ist die Bilanz des Ausleihteils.
type AusleihBericht struct {
	QuellAusleihen  int
	Geschrieben     int
	OhneExemplar    int // das Buch gibt es im übernommenen Bestand nicht
	OhneLeser       int // die Person wurde nicht übernommen
	Doppelbelegung  int // zweite offene Ausleihe desselben Exemplars, beendet mit der jüngeren
	Uebersprungen   int // an einem Schreibfehler gescheitert
	FristVorAusgabe int
	// Frueher zählt die zurückgegebenen Ausleihen der Historie und vom Exemplar, FrueherOhneLeser die
	// darunter, die ohne Person ankommen; beide nicht in QuellAusleihen und Geschrieben.
	QuellFrueher, Frueher, FrueherOhneLeser int

	IstAusleihen int
	AbgleichOK   bool
}

const sqlAusleiheEinfuegen = `
	INSERT INTO ausleihen
		(exemplar_id, schueler_id,
		 ausgeliehen_am, rueckgabe_frist, rueckgabe_am,
		 ist_handapparat, mahnstufe, erfasst_am, letztes_mahndatum)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$3,$8)`

// schreibeAusleihen überträgt die Ausleihen.
//
// Der Fremdschlüssel auf den Leser zeigt in der bisherigen Bibliothekssoftware auf Leser.Buchungsnummer, nicht
// auf die Lesernummer — über die zweite träfe nur ein kleiner Teil der Zeilen, und die
// getroffenen wären die falschen Personen.
//
// Geschrieben wird nur, was beide Enden findet. Eine Ausleihe ins Leere wäre ein
// Fremdschlüsselfehler und risse den Lauf mitten in der Transaktion ab; sie
// stillschweigend zu verwerfen verschwiege, dass ein Buch verliehen war. Also: einzeln
// überspringen und einzeln melden.
func (s *schreiber) schreibeAusleihen(
	ctx context.Context, ab *Altbestand, bestand BestandBericht, personen PersonenBericht,
) (AusleihBericht, error) {
	bericht := AusleihBericht{QuellAusleihen: len(ab.Ausleihen), QuellFrueher: len(ab.Frueher)}

	vorher, err := s.zaehle(ctx, `SELECT count(*) FROM ausleihen`)
	if err != nil {
		return bericht, err
	}

	lauf := &ausleihlauf{s: s, bericht: &bericht,
		exemplare: bestand.ExemplarIDs, entleiher: personen.Zielleser}
	if err := lauf.verarbeiteAlle(ctx, lauf.aussortieren(ab.Ausleihen)); err != nil {
		return bericht, err
	}
	if bericht.Frueher, bericht.FrueherOhneLeser, err = s.schreibeFruehere(ctx, ab, bestand, personen); err != nil {
		return bericht, err
	}

	nachher, err := s.zaehle(ctx, `SELECT count(*) FROM ausleihen`)
	if err != nil {
		return bericht, fmt.Errorf("der Abgleich nach der Übernahme schlug fehl: %w", err)
	}
	bericht.IstAusleihen = nachher - vorher
	bericht.AbgleichOK = bericht.IstAusleihen == bericht.Geschrieben+bericht.Frueher
	return bericht, nil
}

// buchbar ist eine Ausleihe, die beide Enden gefunden hat — mit dem bereits geklärten
// Rückgabedatum. Es wird einmal bestimmt und nicht zweimal, damit die Frage „bleibt diese
// Ausleihe offen" bei der Doppelbelegungsprüfung dieselbe Antwort gibt wie beim INSERT.
type buchbar struct {
	Ausleihe
	RueckgabeAm *time.Time
}

func (b buchbar) istOffen() bool { return b.RueckgabeAm == nil }

type ausleihlauf struct {
	s         *schreiber
	bericht   *AusleihBericht
	exemplare map[string]string    // Exemplar aus der bisherigen Bibliothekssoftware → UUID
	entleiher map[string]Zielleser // Leser aus der bisherigen Bibliothekssoftware → Ziel
}

// aussortieren siebt die nicht buchbaren Zeilen aus, bevor auch nur eine Transaktion
// aufgeht — jede von ihnen wird einzeln protokolliert.
//
// Die Doppelbelegung ist die unauffälligste der drei: uniq_ausleihen_aktiv_exemplar
// lässt höchstens eine offene Ausleihe je Exemplar zu, und ein Buch kann nicht bei zwei
// Leuten liegen. Offen bleibt die jüngste; die ältere endet an dem Tag, an dem jene begann.
func (l *ausleihlauf) aussortieren(ausleihen []Ausleihe) []buchbar {
	sortiert := make([]Ausleihe, len(ausleihen))
	copy(sortiert, ausleihen)
	sort.SliceStable(sortiert, func(i, j int) bool {
		return sortiert[i].AusgeliehenAm.After(sortiert[j].AusgeliehenAm)
	})

	offenJeExemplar := map[string]time.Time{}
	liste := make([]buchbar, 0, len(sortiert))
	for _, a := range sortiert {
		if !l.hatBeideEnden(a) {
			continue
		}
		b := buchbar{Ausleihe: a, RueckgabeAm: l.rueckgabeAm(a)}
		juengere, doppelt := offenJeExemplar[a.ExemplarID]
		switch {
		case b.istOffen() && doppelt:
			l.bericht.Doppelbelegung++
			l.s.prot.Warnung(a.ID, a.ExemplarID,
				"zweite offene Ausleihe desselben Exemplars; ein Buch liegt nur bei einer Person, "+
					"diese gilt als zurückgegeben an dem Tag, an dem die jüngere begann")
			b.RueckgabeAm = &juengere
		case b.istOffen():
			// Der Tag, an dem die Ausleihe beginnt, wie verleihdatum ihn setzt: Ohne Verleihdatum ist
			// es der Tag der Übernahme, sonst endete die ältere vor ihrem eigenen Beginn.
			beginn := a.AusgeliehenAm
			if beginn.IsZero() {
				beginn = l.s.opt.Jetzt
			}
			offenJeExemplar[a.ExemplarID] = beginn
		}
		l.meldeFristVorAusgabe(a)
		liste = append(liste, b)
	}
	return liste
}

func (l *ausleihlauf) hatBeideEnden(a Ausleihe) bool {
	if _, ok := l.exemplare[a.ExemplarID]; !ok {
		l.bericht.OhneExemplar++
		l.s.prot.Fehler(a.ID, a.ExemplarID,
			"das ausgeliehene Exemplar steht nicht im übernommenen Bestand, Ausleihe nicht übernommen")
		return false
	}
	if _, ok := l.entleiher[a.LeserID]; !ok {
		l.bericht.OhneLeser++
		l.s.prot.Fehler(a.ID, a.LeserID,
			"der Entleiher wurde nicht übernommen (seine eigene FEHLER-Zeile nennt den Grund, "+
				"oder er fehlt in Leser), Ausleihe nicht übernommen")
		return false
	}
	return true
}

func (l *ausleihlauf) meldeFristVorAusgabe(a Ausleihe) {
	if a.Frist.IsZero() || a.AusgeliehenAm.IsZero() || !a.Frist.Before(a.AusgeliehenAm) {
		return
	}
	l.bericht.FristVorAusgabe++
	l.s.prot.Warnung(a.ID, a.ExemplarID,
		"Rückgabefrist liegt vor dem Verleihdatum; so aus der bisherigen Bibliothekssoftware übernommen, "+
			"die Ausleihe erscheint sofort als überfällig")
}

// rueckgabeAm liefert das Rückgabedatum, aber nur für tatsächlich zurückgegebene Ausleihen.
//
// check_return_date verlangt rueckgabe_am >= ausgeliehen_am. Ein Rückgabedatum vor der
// Ausgabe ist ein Datenfehler in der bisherigen Bibliothekssoftware; die Zeile deswegen zu verlieren wäre unnötig,
// also wird das Datum verworfen und die Ausleihe bleibt offen. Ebenso bei „zurückgegeben"
// ohne Datum: Ohne rueckgabe_am gilt die Zeile in dieser Anwendung als laufend.
func (l *ausleihlauf) rueckgabeAm(a Ausleihe) *time.Time {
	if !a.Zurueckgegeben || a.RueckgabeAm.IsZero() {
		return nil
	}
	if a.RueckgabeAm.Before(a.AusgeliehenAm) {
		l.s.prot.Warnung(a.ID, a.ExemplarID,
			"Rückgabedatum liegt vor dem Verleihdatum; verworfen, die Ausleihe bleibt offen")
		return nil
	}
	t := a.RueckgabeAm
	return &t
}

func (l *ausleihlauf) verarbeiteAlle(ctx context.Context, ausleihen []buchbar) error {
	for i := 0; i < len(ausleihen); i += l.s.opt.BatchGroesse {
		ende := min(i+l.s.opt.BatchGroesse, len(ausleihen))
		if err := l.verarbeiteBatch(ctx, ausleihen[i:ende]); err != nil {
			return fmt.Errorf("abgebrochen ab Ausleihe %s: %w", ausleihen[i].ID, err)
		}
	}
	return nil
}

func (l *ausleihlauf) verarbeiteBatch(ctx context.Context, batch []buchbar) error {
	tx, err := l.s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("konnte die Transaktion nicht öffnen: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() //nolint:errcheck

	for _, a := range batch {
		if err := l.verarbeiteAusleihe(ctx, tx, a); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("der COMMIT schlug fehl – keine Ausleihe dieses Batches wurde geschrieben: %w", err)
	}
	return nil
}

func (l *ausleihlauf) verarbeiteAusleihe(ctx context.Context, tx pgx.Tx, a buchbar) error {
	erg, err := uebernahme.ImSavepoint(ctx, tx, "altsoftware_id="+a.ID, func(sp pgx.Tx) error {
		return l.schreibeAusleihe(ctx, sp, a)
	})
	if err != nil {
		return err
	}
	if !erg.Uebernommen {
		l.bericht.Uebersprungen++
		l.s.prot.Fehler(a.ID, a.ExemplarID,
			"Ausleihe übersprungen: "+uebernahme.BeschreibeFehler(erg.Zurueckgerollt))
		return nil
	}
	l.bericht.Geschrieben++
	return nil
}

func (l *ausleihlauf) schreibeAusleihe(ctx context.Context, tx pgx.Tx, a buchbar) error {
	person := l.entleiher[a.LeserID]
	a.AusgeliehenAm = l.verleihdatum(a)

	// ist_handapparat kennzeichnet die Dauerleihe an jemanden, der kein Schüler ist —
	// dieselbe Bedeutung, die die Anwendung dem Feld gibt.
	_, err := tx.Exec(ctx, sqlAusleiheEinfuegen,
		l.exemplare[a.ExemplarID],
		uebernahme.Nullbar(person.LeserID),
		a.AusgeliehenAm,
		l.frist(a.Ausleihe),
		a.RueckgabeAm,
		!person.IstSchueler,
		a.Mahnungen,
		zeitOderNil(a.LetzteMahnung),
	)
	if err != nil {
		return fmt.Errorf("bei der Ausleihe von Exemplar %s: %w", a.ExemplarID, err)
	}
	return nil
}

func zeitOderNil(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// verleihdatum liefert den Tag der Ausgabe. ausleihen.ausgeliehen_am ist NOT NULL; fehlt er in der bisherigen Bibliothekssoftware,
// gilt der Tag der Rückgabe, bei einer laufenden Ausleihe der Tag der Übernahme. Die Zeile entfällt
// nicht: Sonst stünde das Buch als verfügbar da, während es bei jemandem liegt.
func (l *ausleihlauf) verleihdatum(a buchbar) time.Time {
	if !a.AusgeliehenAm.IsZero() {
		return a.AusgeliehenAm
	}
	if a.RueckgabeAm != nil && !a.RueckgabeAm.IsZero() {
		l.s.prot.Warnung(a.ID, a.ExemplarID, "kein Verleihdatum im Altbestand, Tag der Rückgabe eingesetzt")
		return *a.RueckgabeAm
	}
	l.s.prot.Warnung(a.ID, a.ExemplarID, "kein Verleihdatum im Altbestand, Tag der Übernahme eingesetzt")
	return l.s.opt.Jetzt
}

// frist liefert die Rückgabefrist: den Tag aus der bisherigen Bibliothekssoftware, wie jede Frist des Programms bis zum Ende des
// Tages. ausleihen.rueckgabe_frist ist NOT NULL; im Altbestand trägt jede Zeile eine Frist. Fehlt sie
// doch einmal, gilt das Verleihdatum — die Ausleihe erscheint dann als überfällig, was näher an der
// Wahrheit liegt als eine erfundene Frist in der Zukunft.
func (l *ausleihlauf) frist(a Ausleihe) time.Time {
	if !a.Frist.IsZero() {
		return schulzeit.TagesEnde(a.Frist)
	}
	l.s.prot.Warnung(a.ID, a.ExemplarID,
		"keine Rückgabefrist im Altbestand, Verleihdatum eingesetzt (rueckgabe_frist ist NOT NULL)")
	return schulzeit.TagesEnde(a.AusgeliehenAm)
}
