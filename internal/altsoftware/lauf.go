package altsoftware

import (
	"context"
	"errors"
	"fmt"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"
	"bibliothek/internal/uebernahme"

	"github.com/jackc/pgx/v5"
)

// uebernahmeSperre ist der Schlüssel der Advisory-Sperre einer Übernahme: Zwei Läufe zugleich
// sähen beide eine leere Datenbank und legten alles doppelt an.
const uebernahmeSperre int64 = 753_2026

// ErrUebernahmeLaeuft heißt: Ein anderer Lauf hält die Sperre.
var ErrUebernahmeLaeuft = errors.New("eine übernahme aus altsoftware läuft schon")

// Teile sagt, was ein Lauf überträgt. Ausleihen brauchen Bestand und Personen desselben Laufs, die
// Fotos die Personen.
type Teile struct {
	Bestand, Personen, Ausleihen bool
}

// Lauf ist eine Übernahme: was übertragen wird und wie.
type Lauf struct {
	Protokoll *uebernahme.Protokoll
	Optionen  Optionen
	Teile     Teile
	// Pruefe hält den Lauf an, bevor er schreibt, etwa in einer Datenbank, die schon Daten trägt.
	Pruefe func(context.Context, repository.Datenbank) error
	// Probelauf nimmt am Ende alles zurück. Er durchläuft dieselben Schritte wie der echte Lauf
	// und findet deshalb auch, was erst die Datenbank ablehnt.
	Probelauf bool
	// Melde bekommt den Fortschritt mit Zahlen, Schritt nur den Namen des Teils; nil meldet nichts.
	Melde   func(format string, werte ...any)
	Schritt func(name string)
}

// FuehreAus überträgt den Altbestand in einer Transaktion: Entweder kommt der Lauf an, oder die
// Datenbank bleibt, wie sie war. Ohne sie ließe ein abgebrochener Lauf einen halben Bestand
// zurück, den nur eine neu angelegte Datenbank wieder los wird.
//
// Ein Fehler heißt: Der Lauf hielt an, bevor er etwas schrieb. Was danach abbricht, steht im
// Bericht.
func (l Lauf) FuehreAus(ctx context.Context, pool repository.Datenbank, ab *Altbestand) (Bericht, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Bericht{}, fmt.Errorf("transaktion öffnen: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	if err := sperreUebernahme(ctx, tx); err != nil {
		return Bericht{}, err
	}
	if l.Pruefe != nil {
		if err := l.Pruefe(ctx, tx); err != nil {
			return Bericht{}, err
		}
	}
	bericht := l.schreibeTeile(ctx, newSchreiber(tx, l.Protokoll, l.Optionen), ab)
	bericht.Warnungen, bericht.Fehler = l.Protokoll.Warnungen(), l.Protokoll.FehlerAnzahl()
	if bericht.Abbruch != nil || l.Probelauf {
		return bericht, nil
	}
	if err := tx.Commit(ctx); err != nil {
		bericht.Abbruch = fmt.Errorf("der COMMIT schlug fehl: %w", err)
	}
	return bericht, nil
}

func sperreUebernahme(ctx context.Context, tx pgx.Tx) error {
	var frei bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, uebernahmeSperre).Scan(&frei); err != nil {
		return fmt.Errorf("sperre der übernahme: %w", err)
	}
	if !frei {
		return ErrUebernahmeLaeuft
	}
	return nil
}

func (l Lauf) melde(format string, werte ...any) {
	if l.Melde != nil {
		l.Melde(format, werte...)
	}
}

func (l Lauf) beginne(schritt string) {
	if l.Schritt != nil {
		l.Schritt(schritt)
	}
}

// schreibeTeile arbeitet die eingeschalteten Teile der Reihe nach ab. Die Reihenfolge ist
// zwingend: Ausleihen brauchen die Kennungen aus Bestand und Personen, Fotos die der Personen.
func (l Lauf) schreibeTeile(ctx context.Context, s *schreiber, ab *Altbestand) Bericht {
	var b Bericht
	b.Bestand.AbgleichOK, b.Schlagworte.AbgleichOK = true, true
	b.Personen.AbgleichOK, b.Ausleihen.AbgleichOK, b.Fotos.AbgleichOK = true, true, true

	if l.Teile.Bestand {
		if b.Abbruch = l.schreibeBestand(ctx, s, ab, &b); b.Abbruch != nil {
			return b
		}
	}
	if l.Teile.Personen {
		if b.Abbruch = l.schreibePersonen(ctx, s, ab, &b); b.Abbruch != nil {
			return b
		}
	}
	if l.Teile.Ausleihen {
		l.beginne("Ausleihen")
		l.melde("Übernehme Ausleihen: %d …", len(ab.Ausleihen))
		var err error
		if b.Ausleihen, err = s.schreibeAusleihen(ctx, ab, b.Bestand, b.Personen); err != nil {
			b.Abbruch = fmt.Errorf("bei den Ausleihen: %w", err)
			return b
		}
		l.melde("  → %d übernommen", b.Ausleihen.Geschrieben)
	}
	return b
}

// schreibeBestand überträgt Titel und Exemplare und danach die Schlagworte: Sie gehören zum
// Bestand und brauchen die Titel.
func (l Lauf) schreibeBestand(ctx context.Context, s *schreiber, ab *Altbestand, b *Bericht) error {
	l.beginne("Titel und Exemplare")
	l.melde("Übernehme Bestand: %d Titel …", len(ab.Titel))
	var err error
	if b.Bestand, err = s.schreibeBestand(ctx, ab); err != nil {
		return fmt.Errorf("beim Bestand: %w", err)
	}
	l.melde("  → %d Titel, %d Exemplare, %d übersprungen",
		b.Bestand.Titel, b.Bestand.Exemplare, b.Bestand.Uebersprungen)

	l.beginne("Schlagworte")
	l.melde("Übernehme Schlagworte an %d Titeln und Interessenkreise an %d Titeln …",
		len(ab.Schlagworte.JeTitel), len(ab.Interessenkreise.JeTitel))
	if b.Schlagworte, err = s.schreibeSchlagworte(ctx, ab, b.Bestand); err != nil {
		return fmt.Errorf("bei den Schlagworten: %w", err)
	}
	l.melde("  → %d Zuordnungen an %d Titeln", b.Schlagworte.Zuordnungen, b.Schlagworte.Titel)
	return nil
}

// schreibePersonen überträgt die Leser und danach ihre Fotos.
func (l Lauf) schreibePersonen(ctx context.Context, s *schreiber, ab *Altbestand, b *Bericht) error {
	l.beginne("Leser")
	l.melde("Übernehme Personen: %d Leser …", len(ab.Leser))
	var err error
	if b.Personen, err = s.schreibePersonen(ctx, ab); err != nil {
		return fmt.Errorf("bei den Personen: %w", err)
	}
	l.melde("  → %d Schüler, %d ins Kollegium, %d nicht übernommen",
		b.Personen.Schueler, b.Personen.Kollegium, b.Personen.Uebersprungen)
	if ab.Fotos == nil {
		return nil
	}
	l.beginne("Fotos")
	l.melde("Übernehme Fotos …")
	if b.Fotos, err = s.schreibeFotos(ctx, ab, b.Personen); err != nil {
		return fmt.Errorf("bei den Fotos: %w", err)
	}
	l.melde("  → %d Fotos", b.Fotos.Geschrieben)
	return nil
}
