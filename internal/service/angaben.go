package service

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"bibliothek/internal/db"
	"bibliothek/internal/katalogdienste"
	"bibliothek/internal/pkg/safego"
	"bibliothek/internal/repository"
)

// AngabenDienst ergänzt im Hintergrund leere Angaben der Titel aus der DNB: Autor, Verlag, Jahr,
// Reihe und Sprache. Ein Feld mit eigenem Eintrag bleibt stehen. Neue Angaben über vorhandene holt nur der Knopf
// neben der ISBN in „Titel bearbeiten“, wo sie jemand vor dem Speichern sieht.
type AngabenDienst struct {
	pool db.Pool
	// katalog baut den Client für die Katalogdienste; ein Test stellt die DNB darüber nach.
	katalog func() *katalogdienste.MetadatenClient
	// takt ist der Abstand zweier Anfragen an die DNB (angabenAbgleichTakt); ein Test kürzt ihn.
	takt time.Duration
	// laeuft verhindert, dass zwei Läufe sich überlappen; Start und Zeitplan teilen sich den Dienst.
	laeuft atomic.Bool
}

// NewAngabenDienst baut den Dienst für den Abgleich der Angaben.
func NewAngabenDienst(pool db.Pool) *AngabenDienst {
	return &AngabenDienst{pool: pool, katalog: katalogdienste.NewMetadatenClient, takt: angabenAbgleichTakt}
}

// angabenAbgleichTakt: ein Titel je Sekunde, eine Anfrage an die DNB je Titel. Die Suche nach der
// ISBN an der Theke fragt dieselbe Adresse; der Altbestand ist so in wenigen Stunden durch. Google
// Books fragt der Lauf nicht: Sein Kontingent für den Tag teilt das Programm mit der Theke.
const angabenAbgleichTakt = time.Second

// angabenAusfallGrenze: So oft in Folge nicht erreichbar heißt, die DNB ist weg. Der Lauf hört
// dann auf, statt jeden übrigen Titel bis zur Zeitgrenze warten zu lassen; der nächste fragt weiter.
const angabenAusfallGrenze = 3

// angabeHoechstlaenge ist die Breite der Spalten autor, verlag, reihe und sprache in Zeichen (schema.sql). Eine
// längere Angabe bleibt draußen, statt das Schreiben der übrigen scheitern zu lassen.
const angabeHoechstlaenge = 255

// angabenStand zählt, wie ein Lauf ausging.
type angabenStand struct {
	ergaenzt, ohneNeues, unbekannt, ausfaelleInFolge int
	// abbruch nennt, warum der Lauf vor dem letzten Titel aufhörte; nil, wenn er durchlief.
	abbruch error
}

// ErgaenzeFehlendeAngaben fragt für jeden Titel der Auswahl die DNB und trägt ihre Angaben in die
// leeren Felder ein. Kennt die DNB eine ISBN nicht, fragt erst eine neue ISBN sie wieder. Weist sie
// ab (gesperrt oder zu viele Anfragen) oder ist sie dreimal in Folge nicht erreichbar, hört der Lauf
// auf; die gefragten Titel sind vermerkt, der nächste Lauf macht mit den übrigen weiter.
func (d *AngabenDienst) ErgaenzeFehlendeAngaben(ctx context.Context) {
	if !d.laeuft.CompareAndSwap(false, true) {
		slog.Info("Angaben-Abgleich: Lauf bereits aktiv – überspringe.")
		return
	}
	defer d.laeuft.Store(false)
	// Nach dem Defer, der den Schalter zurücksetzt, damit bei einer Panik beides läuft (wie beim
	// Cover-Abgleich).
	defer safego.FangePanic("angaben-abgleich")

	auswahl, err := repository.LadeTitelFuerAngabenAbgleich(ctx, d.pool)
	if err != nil {
		// Fährt der Server während des Cover-Abgleichs herunter, beginnt dieser Lauf mit beendetem
		// Kontext; das ist kein Fehler.
		if ctx.Err() == nil {
			slog.Error("Angaben-Abgleich: Auswahl nicht lesbar", "fehler", err)
		}
		return
	}
	if len(auswahl) == 0 {
		return
	}
	slog.Info("Angaben-Abgleich: Beginne", "anzahl", len(auswahl))

	metadaten := d.katalog()
	takt := time.NewTicker(d.takt)
	defer takt.Stop()
	var stand angabenStand
	for _, titel := range auswahl {
		select {
		case <-ctx.Done():
		case <-takt.C:
		}
		if err := ctx.Err(); err != nil {
			stand.abbruch = err
			break
		}
		d.verarbeiteAngaben(ctx, metadaten, titel, &stand)
		if stand.abbruch != nil {
			break
		}
	}

	felder := []any{"ergaenzt", stand.ergaenzt, "ohne_neues", stand.ohneNeues, "unbekannt", stand.unbekannt}
	switch {
	case stand.abbruch == nil:
		slog.Info("Angaben-Abgleich: Abgeschlossen", felder...)
	case ctx.Err() != nil:
		// Der Server fährt herunter; das ist kein Fehler.
		slog.Info("Angaben-Abgleich: Mit dem Server beendet, der nächste Lauf macht weiter", felder...)
	default:
		slog.Warn("Angaben-Abgleich: Abgebrochen, der nächste Lauf macht weiter", append(felder, "fehler", stand.abbruch)...)
	}
}

// verarbeiteAngaben fragt die DNB nach einem Titel, ergänzt seine leeren Felder und vermerkt ihn als
// gefragt. Ein Ausfall der DNB lässt den Titel unvermerkt; der nächste Lauf fragt ihn wieder.
func (d *AngabenDienst) verarbeiteAngaben(ctx context.Context, metadaten *katalogdienste.MetadatenClient, titel repository.TitelMitISBN, stand *angabenStand) {
	anfrageCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	treffer, err := metadaten.SucheDNBNachISBN(anfrageCtx, titel.ISBN)
	cancel()

	switch {
	case errors.Is(err, katalogdienste.ErrDNBWeistAb):
		stand.abbruch = err
		return
	case errors.Is(err, katalogdienste.ErrNichtInDerDNB), errors.Is(err, katalogdienste.ErrUngueltigeISBN):
		stand.ausfaelleInFolge = 0
		stand.unbekannt++
		err = repository.VermerkeAngabenAbgleich(ctx, d.pool, titel.ID, titel.ISBN)
	case err != nil:
		stand.ausfaelleInFolge++
		if stand.ausfaelleInFolge >= angabenAusfallGrenze {
			stand.abbruch = err
		}
		return
	default:
		stand.ausfaelleInFolge = 0
		var ergaenzt bool
		ergaenzt, err = repository.ErgaenzeLeereAngaben(ctx, d.pool, titel.ID, titel.ISBN, angabenAus(treffer))
		if ergaenzt {
			stand.ergaenzt++
		} else {
			stand.ohneNeues++
		}
	}
	if err != nil && ctx.Err() == nil {
		slog.Error("Angaben-Abgleich: Schreiben gescheitert", "titel", titel.ID, "fehler", err)
	}
}

// angabenAus nimmt aus der Antwort der DNB, was der Abgleich einträgt; das Jahr nach derselben Regel
// wie beim Anlegen über die ISBN. Gemessen wird ein Text in der Form, in der die Datenbank ihn
// speichert: Leerraum in Folge ist dort ein Zeichen.
func angabenAus(treffer *katalogdienste.MetadatenErgebnis) repository.TitelAngaben {
	passt := func(wert string) string {
		wert = repository.TiteltextNormalform(wert)
		if utf8.RuneCountInString(wert) > angabeHoechstlaenge {
			return ""
		}
		return wert
	}
	return repository.TitelAngaben{
		Autor:            passt(treffer.Autor),
		Verlag:           passt(treffer.Verlag),
		Erscheinungsjahr: treffer.Erscheinungsjahr(),
		Reihe:            passt(treffer.Reihe),
		Sprache:          passt(treffer.Sprache),
	}
}
