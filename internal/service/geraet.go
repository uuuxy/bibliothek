package service

import (
	"context"
	"errors"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/leserart"
	"bibliothek/internal/pkg/lmfplan"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// geraeteErgebnis ist das Ergebnis eines Scans an einem Gerät: Ausleihe, Rückgabe oder die
// Bitte, die Checkliste des Zubehörs zu bestätigen.
type geraeteErgebnis struct {
	// Art ist "ausleihe", "rueckgabe" oder "geraet_check", wenn erst die Checkliste bestätigt
	// werden muss.
	Art string
	// Geraet ist das gescannte Gerät.
	Geraet *repository.Geraet
	// Leser ist der Leser, an den das Gerät ausgeliehen wurde.
	Leser *repository.Leser
	// Frist ist die Rückgabefrist einer Ausleihe.
	Frist *time.Time
	// AusleiheID ist die Kennung der gebuchten Ausleihe.
	AusleiheID *string
	// Fremdrueckgabe sagt, ob jemand anderes als der Ausleiher das Gerät zurückgebracht hat.
	Fremdrueckgabe bool
	// Vorbesitzer ist bei einer Fremdrückgabe der Leser, der das Gerät ausgeliehen hatte.
	Vorbesitzer *repository.Leser
}

// GeraeteDienst bucht den Scan eines Geräts (Laptop, Tablet).
type GeraeteDienst struct {
	pool              db.Pool
	leserAbfragen     leserAbruf
	ausleihAbfragen   *repository.AusleihAbfragen
	protokollAbfragen buchungsProtokoll
	// jetzt ist die Uhr der Fristen; nil heißt time.Now. Tests setzen einen festen Tag, wie
	// beim AusleihDienst.
	jetzt func() time.Time
}

// heute liefert den Zeitpunkt der Fristen in der Zone der Schule.
func (d *GeraeteDienst) heute() time.Time {
	if d.jetzt != nil {
		return d.jetzt().In(schulzeit.Zone())
	}
	return schulzeit.Jetzt()
}

// NewGeraeteDienst baut den Dienst für Geräte.
func NewGeraeteDienst(pool db.Pool, leserAbfragen leserAbruf, ausleihAbfragen *repository.AusleihAbfragen, protokollAbfragen buchungsProtokoll) *GeraeteDienst {
	return &GeraeteDienst{
		pool:              pool,
		leserAbfragen:     leserAbfragen,
		ausleihAbfragen:   ausleihAbfragen,
		protokollAbfragen: protokollAbfragen,
	}
}

// ladeGeraet lädt das Gerät zu seiner Nummer. Ob es verliehen werden darf, prüft erst der Zweig
// der Ausleihe (pruefeGeraetAusleihbar): Ein verliehenes Gerät, das danach als defekt gemeldet
// wurde, muss sich zurückgeben lassen (geraet_rueckgabe_sperre_pg_test.go).
func (d *GeraeteDienst) ladeGeraet(ctx context.Context, nummer string) (repository.Geraet, error) {
	g, err := repository.LadeGeraetZuNummer(ctx, d.pool, nummer)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return g, meldung(ErrNichtGefunden, "Gerät mit Barcode %s nicht gefunden", nummer)
		}
		return g, err
	}
	return g, nil
}

// sperreUndPruefeGeraet sperrt die Zeile des Geräts nach seiner Ausleihe und prüft den Stand
// darunter neu, wie sperreUndPruefeExemplar beim Buch. Gelesen wurde das Gerät vor der
// Transaktion; wurde es seitdem gesperrt oder ausgesondert, etwa von einer Schadensmeldung,
// entsteht keine Ausleihe.
func sperreUndPruefeGeraet(ctx context.Context, tx pgx.Tx, g *repository.Geraet) error {
	stand, err := repository.SperreGeraetezeile(ctx, tx, g.ID)
	if err != nil {
		return err
	}
	g.IstAusleihbar, g.IstAusgesondert = stand.Ausleihbar, stand.Ausgesondert
	return pruefeGeraetAusleihbar(*g)
}

// pruefeGeraetAusleihbar hält ausgesonderte und gesperrte Geräte (z. B. defekt) von der
// Ausleihe fern. Die Rückgabe prüft sie nicht: Eine offene Ausleihe zu schließen ist immer
// richtig, auch für ein Gerät, das inzwischen defekt oder ausgesondert ist.
func pruefeGeraetAusleihbar(g repository.Geraet) error {
	if g.IstAusgesondert {
		return meldung(ErrUngueltigerZustand, "Gerät ist ausgesondert")
	}
	if !g.IstAusleihbar {
		return Sperre("Gerät ist aktuell gesperrt")
	}
	return nil
}

// ladeAkteur lädt den geöffneten Leser und prüft die Sperren der Ausleihe auf demselben Weg wie
// beim Buch (pruefeAusleihSperren). Ein Gerät ist kein Lernmittel: Es gelten die Sperre am
// Leser und beide Hinweise. Die Rückgabe nimmt ladeRueckgeber, weil ein gesperrter Leser sein
// Gerät zurückgeben können muss. Die Lage geht mit zurück: leiheGeraetAus rechnet aus ihren
// Einstellungen die Frist und protokolliert, was übergangen wurde.
func (d *GeraeteDienst) ladeAkteur(ctx context.Context, aktiverLeserID *string, uebergehen bool) (*repository.Leser, sperrLage, error) {
	leser, err := d.ladeRueckgeber(ctx, aktiverLeserID)
	if err != nil || leser == nil {
		return nil, sperrLage{}, err
	}
	lage, err := pruefeAusleihSperren(ctx, d.pool, leser, false, uebergehen)
	if err != nil {
		return nil, sperrLage{}, err
	}
	if lage.einst == nil {
		// Die Prüfung liest die Einstellungen nur für die Überfällig-Automatik, und die läuft
		// bei einem Kollegen nie. Die Frist braucht sie trotzdem: die Sommerferien der Schule.
		if lage.einst, err = ladeAusleihEinstellungen(ctx, d.pool); err != nil {
			return nil, sperrLage{}, err
		}
	}
	return leser, lage, nil
}

// ladeRueckgeber lädt den geöffneten Leser ohne Prüfung der Sperren. Die Rückgabe braucht ihn
// nur, um eine Fremdrückgabe zu erkennen.
func (d *GeraeteDienst) ladeRueckgeber(ctx context.Context, aktiverLeserID *string) (*repository.Leser, error) {
	if aktiverLeserID == nil || *aktiverLeserID == "" {
		return nil, nil
	}
	leser, err := d.leserAbfragen.Finde(ctx, *aktiverLeserID)
	if err != nil {
		return nil, err
	}
	if leser == nil {
		return nil, meldung(ErrNichtGefunden, "Aktiver Leser nicht gefunden")
	}
	return leser, nil
}

// geraeteRueckgabeFrist ist die Leihfrist eines Geräts als Tagesfrist wie die der Bücher
// (frist.go): Tagesende in der Zone der Schule, und fällt der Tag auf ein Wochenende, einen
// Feiertag oder in die Ferien, der nächste Schultag. Ohne das Tagesende fiele die Frist auf die
// Sekunde genau auf den Zeitpunkt in der Zone des Servers, und Mahnlauf und die Anzeige „heute
// fällig" lägen daneben.
func geraeteRueckgabeFrist(ab time.Time, kalender lmfplan.Ferientabelle, tage int) time.Time {
	return kalender.Tagesfrist(ab, tage)
}

// geraeteFrist ist die Frist eines Geräts: bei der Dauerleihe die Jahresfrist wie beim Buch
// (ladeVorgang), sonst die Leihfrist der Geräte oder im Ferien-Leseclub wie beim Buch dessen
// Datum. Für einen Abgänger gilt der Leseclub nicht, und die Frist endet spätestens am letzten
// Schultag vor den Sommerferien (AbgaengerFrist). einst ist nil, wenn die Sperrprüfung keine
// Einstellungen gelesen hat.
func geraeteFrist(leser *repository.Leser, dauerleihe bool, einst *ausleihEinstellungen, heute time.Time) time.Time {
	if dauerleihe {
		return schulzeit.TagesEnde(heute.AddDate(1, 0, 0))
	}
	sommerferien, tage := "", repository.FristGeraeteTageVorgabe
	if einst != nil {
		sommerferien = einst.Sommerferien
		tage = max(einst.FristGeraeteTage, 1)
	}
	kalender := lmfplan.FerientabelleAus(sommerferien)
	frist := geraeteRueckgabeFrist(heute, kalender, tage)
	if einst != nil && !repository.IstAbschlussklasse(leser.Klasse) {
		if datum, ok := leseclubDatum(einst, heute); ok {
			frist = datum
		}
	}
	return AbgaengerFrist(frist, leser.Klasse, kalender, heute)
}

// leiheGeraetAus leiht das freie Gerät dem geöffneten Leser aus.
func (d *GeraeteDienst) leiheGeraetAus(ctx context.Context, tx pgx.Tx, g *repository.Geraet, leser *repository.Leser, lage sperrLage, uebergehen bool, bearbeiterID string) (*geraeteErgebnis, error) {
	if leser == nil {
		return nil, meldung(ErrUngueltigerZustand, "Bitte scannen Sie zuerst einen Ausweis")
	}

	if err := SperreAktivenLeser(ctx, tx, leser); err != nil {
		return nil, err
	}
	// ladeAkteur hat die Sperren vor der Sperre der Zeile geprüft; was inzwischen geschrieben
	// wurde, sieht erst diese Prüfung, auch eine Forderung aus einer Verlustmeldung an einem
	// anderen Platz: Ihr INSERT hält die Leserzeile bis zum Commit. Gezählt wird über den Pool
	// wie beim Buch.
	nachgeprueft, err := pruefeAusleihSperren(ctx, d.pool, leser, false, uebergehen)
	if err != nil {
		return nil, err
	}
	lage.uebergangen = nachgeprueft.uebergangen

	// Wer kein Schüler ist, bekommt das Gerät als Dauerleihe, dieselbe Regel wie beim Buch
	// (legeAusleiheAn).
	dauerleihe := !leserart.IstSchueler(leser.Art)
	frist := geraeteFrist(leser, dauerleihe, lage.einst, d.heute())
	erg := &geraeteErgebnis{Leser: leser}
	ausleiheID, err := repository.LeiheGeraetAus(ctx, tx, repository.GeraeteAusleihe{
		GeraetID:       g.ID,
		LeserID:        leser.ID,
		BearbeiterID:   bearbeiterID,
		RueckgabeFrist: frist,
		IstDauerleihe:  dauerleihe,
	})
	if err != nil {
		// Zwei Plätze leihen dasselbe Gerät zugleich aus: Der zweite verletzt
		// uniq_ausleihen_aktiv_geraet (23505). Es entsteht nur eine Ausleihe; ohne die
		// Übersetzung bekäme der zweite Platz statt des Konflikts einen Serverfehler.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, meldung(ErrKonflikt, "Gerät ist bereits ausgeliehen und woanders verbucht")
		}
		return nil, err
	}

	// Der Eintrag ins Protokoll steht in der Transaktion der Ausleihe.
	if err := d.protokollAbfragen.ProtokolliereAusleihe(ctx, tx, g.ID, leser.ID, "", bearbeiterID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	protokolliereUebergangen(ctx, d.protokollAbfragen, bearbeiterID, leser.ID, lage.uebergangen)

	erg.Art = "ausleihe"
	erg.Geraet = g
	erg.Frist = &frist
	erg.AusleiheID = &ausleiheID
	return erg, nil
}

// findeVorbesitzer sagt, ob es eine Fremdrückgabe ist (ein anderer Leser als der Ausleiher ist
// geöffnet), und legt dann den Ausleiher als Vorbesitzer in erg.
func (d *GeraeteDienst) findeVorbesitzer(ctx context.Context, offeneAusleihe *repository.Ausleihe, leser *repository.Leser, erg *geraeteErgebnis) (bool, error) {
	if offeneAusleihe.SchuelerID == nil || leser == nil || *offeneAusleihe.SchuelerID == leser.ID {
		return false, nil
	}
	// Ein gelöschter Vorbesitzer bleibt ohne Namen; eine Fremdrückgabe ist es trotzdem.
	vorbesitzer, err := repository.LadeLeserNameUndKlasse(ctx, d.pool, *offeneAusleihe.SchuelerID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	erg.Vorbesitzer = &vorbesitzer
	return true, nil
}

// gibGeraetZurueck nimmt das verliehene Gerät zurück.
func (d *GeraeteDienst) gibGeraetZurueck(ctx context.Context, tx pgx.Tx, g *repository.Geraet, offeneAusleihe *repository.Ausleihe, leser *repository.Leser, bearbeiterID string) (*geraeteErgebnis, error) {
	erg := &geraeteErgebnis{}

	istFremd, err := d.findeVorbesitzer(ctx, offeneAusleihe, leser, erg)
	if err != nil {
		return nil, err
	}
	// Leser ist wie beim Buch der, dessen Ausleihe endet, gleich wer geöffnet ist: Die
	// Schnellrückgabe sagt, bei wem das Gerät war, und der Rundruf lädt seine Akte an den übrigen
	// Arbeitsplätzen neu.
	if offeneAusleihe.SchuelerID != nil {
		if erg.Leser, err = d.leserAbfragen.Finde(ctx, *offeneAusleihe.SchuelerID); err != nil {
			return nil, err
		}
	}

	if err := repository.BucheGeraeteRueckgabe(ctx, tx, offeneAusleihe.ID, bearbeiterID, istFremd); err != nil {
		return nil, err
	}

	// Der Eintrag ins Protokoll steht in der Transaktion der Rückgabe.
	if offeneAusleihe.SchuelerID != nil {
		if err := d.protokollAbfragen.ProtokolliereRueckgabe(ctx, tx, g.ID, *offeneAusleihe.SchuelerID, "", bearbeiterID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	erg.Art = "rueckgabe"
	erg.Geraet = g
	erg.AusleiheID = &offeneAusleihe.ID
	erg.Fremdrueckgabe = istFremd

	return erg, nil
}

// verarbeiteScan leiht ein freies Gerät dem geöffneten Leser aus und nimmt ein verliehenes
// zurück. Hat das Gerät Zubehör, muss vor der Ausleihe die Checkliste bestätigt sein.
// uebergehen übergeht die Hinweise (offene Forderung, Überfällig-Automatik), nicht die Sperre
// am Leser, wie beim Buch (pruefeAusleihSperren).
func (d *GeraeteDienst) verarbeiteScan(
	ctx context.Context,
	nummer string,
	aktiverLeserID *string,
	checklisteBestaetigt bool,
	uebergehen bool,
	bearbeiterID string,
) (*geraeteErgebnis, error) {
	g, err := d.ladeGeraet(ctx, nummer)
	if err != nil {
		return nil, err
	}

	tx, err := d.ausleihAbfragen.BeginneTx(ctx)
	if err != nil {
		return nil, err
	}
	defer db.Verwerfe(ctx, tx)

	offeneAusleihe, istVerliehen, err := repository.SperreOffeneGeraeteAusleihe(ctx, tx, g.ID)
	if err != nil {
		return nil, err
	}

	// Die Sperren (Gerät defekt oder ausgesondert, Leser gesperrt) gelten der Ausleihe, nicht
	// der Rückgabe: Eine offene Ausleihe muss sich schließen lassen
	// (geraet_rueckgabe_sperre_pg_test.go).
	var leser *repository.Leser
	var lage sperrLage
	if istVerliehen {
		leser, err = d.ladeRueckgeber(ctx, aktiverLeserID)
	} else {
		if err = sperreUndPruefeGeraet(ctx, tx, &g); err != nil {
			return nil, err
		}
		leser, lage, err = d.ladeAkteur(ctx, aktiverLeserID, uebergehen)
	}
	if err != nil {
		return nil, err
	}

	// Hat das Gerät Zubehör und ist die Checkliste noch nicht bestätigt, endet der Scan mit der
	// Bitte darum. Das Übergehen einer Sperre geht dabei nicht verloren: Die Theke schickt
	// override_block mit der Bestätigung erneut (OmniboxPrueflisteDialog.svelte), und
	// protokolliert wird erst in leiheGeraetAus.
	if g.Zubehoer != "" && !checklisteBestaetigt {
		return &geraeteErgebnis{Art: "geraet_check", Geraet: &g}, nil
	}

	if !istVerliehen {
		return d.leiheGeraetAus(ctx, tx, &g, leser, lage, uebergehen, bearbeiterID)
	}
	return d.gibGeraetZurueck(ctx, tx, &g, &offeneAusleihe, leser, bearbeiterID)
}
