package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/db"
	"bibliothek/internal/pkg/safego"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/uebernahme"
)

// Was einen Auftrag abweist, bevor ein Lauf beginnt.
var (
	// ErrErstProbelauf heißt: Zu dieser Datei gab es noch keinen Probelauf, der durchging.
	ErrErstProbelauf = errors.New("zu dieser datei gab es noch keinen probelauf")
	// ErrGruppenOhneArt heißt: Das Paket trägt Leser, deren Gruppe keiner Art zugeordnet ist.
	ErrGruppenOhneArt = errors.New("das paket trägt lesergruppen ohne art")
)

// errAbgestuerzt steht am Ergebnis eines Laufs, den ein Fehler im Programm beendete; seine
// Transaktion ist zurückgerollt.
var errAbgestuerzt = errors.New("der lauf der übernahme ist abgestürzt")

// uebernahmeFrist ist die längste Zeit eines Laufs. Er dauert Minuten; die Frist soll nur einen
// beenden, der hängt.
const uebernahmeFrist = 30 * time.Minute

// uebernahmeAktion ist der Eintrag im Protokoll der Verwaltung.
const uebernahmeAktion = "ALTSOFTWARE_IMPORT"

// UebernahmeDienst spielt ein Paket aus der bisherigen Bibliothekssoftware ein. Der Lauf arbeitet im Hintergrund, und die
// Oberfläche fragt nach seinem Stand: Eine Anfrage, die Minuten dauert, bricht ein Proxy vor dem
// Server ab, und der Lauf endete mit ihr.
type UebernahmeDienst struct {
	pool db.Pool

	sperre sync.Mutex
	stand  UebernahmeStand
	// geprueft ist die Prüfsumme der Datei, deren Probelauf zuletzt durchging.
	geprueft [sha256.Size]byte
	laeufe   sync.WaitGroup
}

// NewUebernahmeDienst baut den Dienst.
func NewUebernahmeDienst(pool db.Pool) *UebernahmeDienst {
	return &UebernahmeDienst{pool: pool}
}

// UebernahmeStand ist, was die Oberfläche über die Übernahme zeigt.
type UebernahmeStand struct {
	Laeuft    bool
	Probelauf bool
	// Schritt nennt, woran der Lauf arbeitet.
	Schritt string
	// Ergebnis des letzten Laufs; nil, solange keiner fertig ist.
	Ergebnis *UebernahmeErgebnis
}

// UebernahmeErgebnis ist das Ergebnis eines Laufs. Es steht nur im Speicher: Das Protokoll kann
// Namen nennen.
type UebernahmeErgebnis struct {
	Probelauf bool
	Beendet   time.Time
	Paket     altsoftware.PaketAngaben
	Bericht   altsoftware.Bericht
	// Angehalten heißt: Der Lauf hielt an, bevor er etwas schrieb.
	Angehalten error
	Protokoll  string
}

// UebernahmeAuftrag ist ein Paket, das eingespielt werden soll. Das Konto steht danach im Protokoll
// der Verwaltung.
type UebernahmeAuftrag struct {
	Datei      []byte
	Passwort   string
	Probelauf  bool
	KontoID    string
	Pruefsumme [sha256.Size]byte
}

// Stand liefert den Stand der Übernahme.
func (d *UebernahmeDienst) Stand() UebernahmeStand {
	d.sperre.Lock()
	defer d.sperre.Unlock()
	return d.stand
}

// IstProgrammLeer meldet, ob noch nichts im Programm steht, was eine Übernahme anhielte. Dieselbe
// Prüfung weist den Auftrag ab.
func (d *UebernahmeDienst) IstProgrammLeer(ctx context.Context) (bool, error) {
	err := altsoftware.PruefeLeereDatenbank(ctx, d.pool)
	var belegt *altsoftware.BelegteDatenbankFehler
	if errors.As(err, &belegt) {
		return false, nil
	}
	return err == nil, err
}

// Starte prüft den Auftrag und beginnt den Lauf im Hintergrund. Ein Fehler heißt: Es läuft nichts
// an. Geschrieben wird nur eine Datei, deren Probelauf durchging.
func (d *UebernahmeDienst) Starte(ctx context.Context, auftrag UebernahmeAuftrag) error {
	auftrag.Pruefsumme = sha256.Sum256(auftrag.Datei)
	if err := d.belege(auftrag); err != nil {
		return err
	}
	// Auch eine Panik beim Öffnen gibt den Dienst frei: Sonst hieße es bis zum Neustart des
	// Programms, es laufe schon eine Übernahme.
	begonnen := false
	defer func() {
		if !begonnen {
			d.gibFrei()
		}
	}()
	paket, ab, err := d.oeffne(ctx, auftrag)
	if err != nil {
		return err
	}
	// Der Lauf erbt die Werte der Anfrage, nicht ihr Ende.
	laufKontext, abbrechen := context.WithTimeout(context.WithoutCancel(ctx), uebernahmeFrist)
	d.vergissErgebnis()
	begonnen = true
	d.laeufe.Go(func() {
		defer abbrechen()
		defer d.gibFrei()
		defer d.halteAbsturzFest(auftrag, paket)
		defer safego.FangePanic("altsoftware-uebernahme")
		d.fuehreAus(laufKontext, auftrag, paket, ab)
	})
	return nil
}

// vergissErgebnis räumt das Ergebnis des vorigen Laufs weg, wenn der nächste beginnt.
func (d *UebernahmeDienst) vergissErgebnis() {
	d.sperre.Lock()
	defer d.sperre.Unlock()
	d.stand.Ergebnis = nil
}

// halteAbsturzFest gibt einem Lauf, der ohne Ergebnis endete, eins: Sonst sähe die Oberfläche einen
// fertigen Lauf, zu dem es nichts zu zeigen gibt.
func (d *UebernahmeDienst) halteAbsturzFest(auftrag UebernahmeAuftrag, paket *altsoftware.Paket) {
	d.sperre.Lock()
	defer d.sperre.Unlock()
	if d.stand.Ergebnis == nil {
		d.stand.Ergebnis = &UebernahmeErgebnis{Probelauf: auftrag.Probelauf, Beendet: schulzeit.Jetzt(),
			Paket: paket.Angaben, Angehalten: errAbgestuerzt}
	}
}

// belege vermerkt den Lauf, bevor das Paket geöffnet ist: Das dauert Sekunden, in denen ein zweiter
// Auftrag sonst ebenfalls begänne.
func (d *UebernahmeDienst) belege(auftrag UebernahmeAuftrag) error {
	d.sperre.Lock()
	defer d.sperre.Unlock()
	if d.stand.Laeuft {
		return altsoftware.ErrUebernahmeLaeuft
	}
	if !auftrag.Probelauf && auftrag.Pruefsumme != d.geprueft {
		return ErrErstProbelauf
	}
	d.stand.Laeuft, d.stand.Probelauf, d.stand.Schritt = true, auftrag.Probelauf, "Paket öffnen"
	return nil
}

func (d *UebernahmeDienst) gibFrei() {
	d.sperre.Lock()
	defer d.sperre.Unlock()
	d.stand.Laeuft, d.stand.Schritt = false, ""
}

func (d *UebernahmeDienst) melde(schritt string) {
	d.sperre.Lock()
	defer d.sperre.Unlock()
	d.stand.Schritt = schritt
}

// oeffne öffnet das Paket und prüft, was sich ohne Lauf prüfen lässt.
func (d *UebernahmeDienst) oeffne(ctx context.Context, auftrag UebernahmeAuftrag) (*altsoftware.Paket, *altsoftware.Altbestand, error) {
	paket, err := altsoftware.OeffnePaket(auftrag.Datei, auftrag.Passwort)
	if err != nil {
		return nil, nil, err
	}
	if err := altsoftware.PruefeLeereDatenbank(ctx, d.pool); err != nil {
		return nil, nil, err
	}
	ab, err := paket.Altbestand()
	if err != nil {
		return nil, nil, err
	}
	if len(altsoftware.OhneZuordnung(ab)) > 0 {
		return nil, nil, ErrGruppenOhneArt
	}
	return paket, ab, nil
}

func (d *UebernahmeDienst) fuehreAus(ctx context.Context, auftrag UebernahmeAuftrag, paket *altsoftware.Paket, ab *altsoftware.Altbestand) {
	var protokoll bytes.Buffer
	prot := uebernahme.NewProtokollIn(&protokoll, "altsoftware_id")
	lauf := altsoftware.Lauf{
		Protokoll: prot,
		Optionen:  altsoftware.OptionenVorgabe(time.Now()),
		Teile:     altsoftware.Teile{Bestand: true, Personen: true, Ausleihen: true},
		Pruefe:    altsoftware.PruefeLeereDatenbank,
		Probelauf: auftrag.Probelauf,
		Schritt:   d.melde,
	}
	bericht, err := lauf.FuehreAus(ctx, d.pool, ab)
	prot.Schliesse()
	ergebnis := &UebernahmeErgebnis{Probelauf: auftrag.Probelauf, Beendet: schulzeit.Jetzt(),
		Paket: paket.Angaben, Bericht: bericht, Angehalten: err, Protokoll: protokoll.String()}
	if err != nil {
		slog.Error("Übernahme aus der bisherigen Bibliothekssoftware hielt an, es ist nichts geschrieben", "fehler", err)
	} else if bericht.Abbruch != nil {
		slog.Error("Übernahme aus der bisherigen Bibliothekssoftware abgebrochen, es ist nichts geschrieben", "fehler", bericht.Abbruch)
	}
	if err == nil && !auftrag.Probelauf {
		d.halteFest(context.WithoutCancel(ctx), auftrag, ergebnis)
	}

	d.sperre.Lock()
	defer d.sperre.Unlock()
	d.stand.Ergebnis = ergebnis
	// Nach dem Schreiben ist die Datei verbraucht: Ein zweites Mal hält die belegte Datenbank an.
	d.geprueft = [sha256.Size]byte{}
	if auftrag.Probelauf && err == nil && bericht.Abbruch == nil {
		d.geprueft = auftrag.Pruefsumme
	}
}

// halteFest legt das Ergebnis des schreibenden Laufs für die Selbstprüfung ab und schreibt den
// Eintrag ins Protokoll der Verwaltung, mit Zahlen und ohne Namen.
func (d *UebernahmeDienst) halteFest(ctx context.Context, auftrag UebernahmeAuftrag, ergebnis *UebernahmeErgebnis) {
	b := ergebnis.Bericht
	if err := altsoftware.SchreibeErgebnis(ctx, d.pool, altsoftware.ErgebnisAus(b, ergebnis.Beendet, "")); err != nil {
		slog.Error("Übernahme aus der bisherigen Bibliothekssoftware: Ergebnis für die Selbstprüfung nicht abgelegt", "fehler", err)
	}
	details, err := json.Marshal(map[string]any{
		"type": "paket", "abgebrochen": b.Abbruch != nil, "titel": b.Bestand.Titel, "exemplare": b.Bestand.Exemplare,
		"schueler": b.Personen.Schueler, "kollegium": b.Personen.Kollegium, "fotos": b.Fotos.Geschrieben,
		"ausleihen": b.Ausleihen.Geschrieben, "warnungen": b.Warnungen, "fehler": b.Fehler,
	})
	if err != nil {
		slog.Error("Übernahme aus der bisherigen Bibliothekssoftware: Eintrag im Protokoll nicht geschrieben", "fehler", err)
		return
	}
	if err := repository.SchreibeAdminProtokoll(ctx, d.pool, auftrag.KontoID, uebernahmeAktion, string(details)); err != nil {
		slog.Error("Übernahme aus der bisherigen Bibliothekssoftware: Eintrag im Protokoll nicht geschrieben", "fehler", err)
	}
}
