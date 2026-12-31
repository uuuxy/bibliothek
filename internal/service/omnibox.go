package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/altetikett"
	"bibliothek/internal/pkg/code39"
	"bibliothek/internal/repository"
)

// OmniboxEingabe ist ein Scan oder eine Suche an der Theke mit dem, was die Theke dazu weiß:
// den geöffneten Leser, die bestätigte Checkliste und ob eine Sperre übergangen werden soll.
type OmniboxEingabe struct {
	Text string
	// AktiverLeserID ist der Leser, der gerade an der Theke steht, gleich welcher Art.
	AktiverLeserID       *string
	ChecklisteBestaetigt bool
	BearbeiterID         string
	SperreUebergehen     bool
}

// ausleihBuchung bucht Ausleihe und Rückgabe eines gescannten Exemplars (AusleihDienst).
type ausleihBuchung interface {
	// BucheAmLeser bucht ein Exemplar, das bei geöffnetem Leser gescannt wurde: Ein freies
	// leiht es ihm aus, sein eigenes nimmt es zurück. Steht das Exemplar auf jemand anderem,
	// nimmt es das Exemplar nur dort zurück; ausleihen kann es erst der nächste Scan.
	BucheAmLeser(ctx context.Context, exemplar *repository.Exemplar, aktiverLeserID *string, bearbeiterID string, uebergehen bool) (*AusleihErgebnis, error)
	// NimmZurueck bucht die Rückgabe eines Exemplars, das ohne geöffneten Leser gescannt wurde. Ein
	// freies legt es für einen wartenden Schüler zurück; wartet keiner, ist es ein Fehler.
	NimmZurueck(ctx context.Context, exemplar *repository.Exemplar, bearbeiterID string) (*AusleihErgebnis, error)
}

// OmniboxDienst beantwortet jede Eingabe der Omnibox, des einen Eingabefelds der Theke;
// Ausleihe und Gerät bucht er über deren Dienste.
type OmniboxDienst struct {
	pool            db.Pool
	leserAbfragen   leserErmittlung
	katalogAbfragen katalogErmittlung
	ausleihAbfragen *repository.AusleihAbfragen
	ausleihe        ausleihBuchung
	geraete         *GeraeteDienst
}

// NewOmniboxDienst baut den Dienst der Omnibox.
func NewOmniboxDienst(
	pool db.Pool,
	leserAbfragen leserErmittlung,
	katalogAbfragen katalogErmittlung,
	ausleihAbfragen *repository.AusleihAbfragen,
	ausleihe ausleihBuchung,
	geraete *GeraeteDienst,
) *OmniboxDienst {
	return &OmniboxDienst{
		pool:            pool,
		leserAbfragen:   leserAbfragen,
		katalogAbfragen: katalogAbfragen,
		ausleihAbfragen: ausleihAbfragen,
		ausleihe:        ausleihe,
		geraete:         geraete,
	}
}

// VerarbeiteEingabe beantwortet einen Scan und gibt einem Aufdruck mit Prüfzeichen eine zweite
// Chance. Ältere Karten und Etiketten tragen Code 39 mit Prüfzeichen, und ein Lesegerät gibt
// das Zeichen als Teil der Nummer zurück: Unter der Karte steht „A-10003", gescannt wird
// „A-100037". Ohne die zweite Chance sähe es an der Theke aus, als täte der Scanner nichts.
//
// Die Nachsicht greift nur, wenn der Scan so, wie er kam, nichts ergab: Bei 43 möglichen
// Zeichen sieht jeder 43. gültige Code so aus, als hinge ein Prüfzeichen dran. Erst als zweiter
// Versuch trifft sie nur dort falsch, wo der gekürzte Wert existiert und der volle nicht, und
// genau diesen Fall soll sie auflösen.
//
// Sie steht hier und nicht in den Zweigen, weil der alte Aufdruck jede Form haben kann:
// „A-100037" geht über den Ausweis, „B-100016" über das Buch, eine nackte Nummer aus der bisherigen Bibliothekssoftware über
// die Suche.
func (d *OmniboxDienst) VerarbeiteEingabe(ctx context.Context, eingabe OmniboxEingabe) (*OmniboxErgebnis, error) {
	erg, err := d.verarbeite(ctx, eingabe)
	if !istOhneTreffer(erg, err) {
		return erg, err
	}

	kern, hatPruefzeichen := code39.OhnePruefzeichen(eingabe.Text)
	if !hatPruefzeichen {
		return erg, err
	}

	zweiterVersuch := eingabe
	zweiterVersuch.Text = kern
	erg2, err2 := d.verarbeite(ctx, zweiterVersuch)
	if istOhneTreffer(erg2, err2) {
		// Auch gekürzt nichts. Dann die erste Antwort zurückgeben: Sie nennt die Nummer,
		// die wirklich gescannt wurde. Eine Meldung über „B-10001" wäre verwirrend, wenn
		// auf dem Etikett „B-1000" steht und der Scanner „B-10001" gelesen hat.
		return erg, err
	}
	return erg2, err2
}

// istOhneTreffer erkennt den Zustand „der Scanner tut nichts" in seinen zwei
// Formen: der laute Fehler der Vorsilben-Zweige (ErrNichtGefunden) und die stille leere
// Trefferliste, in die eine unbekannte nackte Nummer fällt.
//
// Ein Fehler, der kein ErrNichtGefunden ist (Datenbank weg, Sperre, Gerät ohne Checkliste),
// gilt ausdrücklich nicht als „ohne Treffer": Ihn ein zweites Mal auszulösen hieße, eine
// Sperrmeldung doppelt zu schreiben oder eine echte Störung zu verschleiern.
func istOhneTreffer(erg *OmniboxErgebnis, err error) bool {
	if err != nil {
		return errors.Is(err, ErrNichtGefunden)
	}
	return erg != nil && erg.Art == "search_results" && len(erg.Treffer) == 0
}

// verarbeite ordnet die Eingabe an ihrer Vorsilbe einem Zweig zu. vorsilben_zwilling_test.go
// liest den Rumpf dieser Funktion und hält die Vorsilben gegen die Einordnung der Theke ohne
// Netz; wer sie umbenennt, zieht den Namen dort nach.
func (d *OmniboxDienst) verarbeite(ctx context.Context, eingabe OmniboxEingabe) (*OmniboxErgebnis, error) {
	erg := &OmniboxErgebnis{}

	// A- ist ein Ausweis; S- und L- sind ältere Vorsilben von Ausweisen, die weiter gelesen
	// werden, weil Nummern nie neu vergeben werden. B- ist ein Buch, LMF- ein Lernmittel aus
	// dem Bestand von der bisherigen Bibliothekssoftware, G- ein Gerät. Ohne Netz ordnet die Theke dieselben Vorsilben
	// genauso ein (scanEinordnen.js), denn ein Scan muss mit und ohne Netz dasselbe bedeuten;
	// eine unbekannte LMF-Nummer sagt deshalb „nicht gefunden", statt in die Namenssuche zu
	// laufen.
	//
	// leser: ist keine Vorsilbe eines Strichcodes, sondern die Auswahl aus der Trefferliste der
	// Namenssuche. Sie schickt die Kennung und nicht die Ausweisnummer, weil ein Kollege aus
	// der Selbstanmeldung keine Nummer hat; ein Doppelpunkt kommt in keinem Strichcode vor.
	switch {
	case strings.HasPrefix(eingabe.Text, leserIDPraefix):
		return erg, d.verarbeiteLeserID(ctx, strings.TrimPrefix(eingabe.Text, leserIDPraefix), erg)
	case strings.HasPrefix(eingabe.Text, "A-"), strings.HasPrefix(eingabe.Text, "S-"),
		strings.HasPrefix(eingabe.Text, "L-"):
		return erg, d.verarbeiteAusweis(ctx, eingabe.Text, erg)
	case strings.HasPrefix(eingabe.Text, "B-"), strings.HasPrefix(eingabe.Text, "LMF-"):
		return erg, d.verarbeiteExemplar(ctx, eingabe, erg)
	case strings.HasPrefix(eingabe.Text, "G-"):
		geraeteErg, err := d.geraete.verarbeiteScan(ctx, eingabe.Text, eingabe.AktiverLeserID, eingabe.ChecklisteBestaetigt, eingabe.SperreUebergehen, eingabe.BearbeiterID)
		if err == nil {
			d.uebernimmGeraeteErgebnis(geraeteErg, erg)
		}
		return erg, err
	default:
		return erg, d.verarbeiteOhneVorsilbe(ctx, eingabe, erg)
	}
}

// verarbeiteOhneVorsilbe ordnet eine Eingabe ohne Vorsilbe in der Reihenfolge Buch, Ausweis,
// Suche zu. Die Vorsilben sind eine Abkürzung und keine Voraussetzung: die bisherige Bibliothekssoftware kennt sie nicht,
// und Ausweise und Etiketten aus dem Altbestand tragen nackte Nummern. Die Formen sind
// verschieden genug, dass die Reihenfolge eindeutig entscheidet: Ein Schülerausweis liefert
// etwa `B12345678901` (verschlüsselter Leserbarcode der bisherigen Bibliothekssoftware), ein Buchetikett eine EAN-13. Ein
// Ausweis wird über LeserAbfragen.FindeZuBarcode gefunden, gleich welcher Art der Leser ist.
//
// Die Suchen liefern ohne Treffer (nil, nil); ein Fehler ist deshalb einer der Datenbank und
// geht weiter (500), statt als „nicht gefunden" zu verschwinden.
func (d *OmniboxDienst) verarbeiteOhneVorsilbe(ctx context.Context, eingabe OmniboxEingabe, erg *OmniboxErgebnis) error {
	exemplar, exemplarErr := d.katalogAbfragen.FindeExemplar(ctx, eingabe.Text)
	if exemplarErr != nil {
		return fmt.Errorf("datenbankfehler bei Barcode-Auflösung: %w", exemplarErr)
	}
	if exemplar != nil {
		return d.verarbeiteExemplar(ctx, eingabe, erg)
	}

	// Buchetikett aus der bisherigen Bibliothekssoftware: Der Strichcode liefert eine EAN-13, im System steht die
	// kurze Mediennummer (siehe altetikett.Dekodiere). Erst rückrechnen, dann
	// erneut nachschlagen — nur ein existierendes Exemplar löst eine Aktion aus,
	// alles andere fällt unverändert zur Ausweis-/Volltextstufe durch.
	if nummer, istEtikett := altetikett.Dekodiere(eingabe.Text); istEtikett {
		dekodiert, dekodiertErr := d.katalogAbfragen.FindeExemplar(ctx, nummer)
		if dekodiertErr != nil {
			return fmt.Errorf("datenbankfehler bei Etikett-Auflösung: %w", dekodiertErr)
		}
		if dekodiert != nil {
			eingabe.Text = nummer
			return d.verarbeiteExemplar(ctx, eingabe, erg)
		}
	}

	leser, leserErr := d.leserAbfragen.FindeZuBarcode(ctx, eingabe.Text)
	if leserErr != nil {
		return fmt.Errorf("datenbankfehler bei Ausweis-Auflösung: %w", leserErr)
	}
	if leser != nil {
		d.zeigeLeser(ctx, leser, erg)
		return nil
	}

	// Kein Buch, kein Ausweis: Was jemand getippt hat, ist eine Suche. Diese Stufe
	// trägt die Titelsuche der Theke und darf nie verschwinden.
	return d.verarbeiteSuche(ctx, eingabe.Text, erg)
}

// verarbeiteAusweis lädt den Leser zu einem Ausweis mit Vorsilbe. Die Vorsilbe sagt nur
// „Ausweis" und nicht die Art des Lesers: Die Übernahme aus der bisherigen Bibliothekssoftware gibt auch einem Schüler
// ohne eindeutige Nummer „L-<Nummer aus der bisherigen Bibliothekssoftware>". Eine unbekannte Nummer bleibt ein lauter Fehler
// und verschwindet nicht in der Suche.
func (d *OmniboxDienst) verarbeiteAusweis(ctx context.Context, nummer string, erg *OmniboxErgebnis) error {
	leser, err := d.leserAbfragen.FindeZuBarcode(ctx, nummer)
	if err != nil {
		return err
	}
	if leser == nil {
		return meldung(ErrNichtGefunden, "Ausweis %s ist nicht registriert", nummer)
	}
	d.zeigeLeser(ctx, leser, erg)
	return nil
}

// leserIDPraefix markiert die Auswahl aus der Trefferliste (siehe verarbeite).
const leserIDPraefix = "leser:"

// verarbeiteLeserID lädt den Leser, den jemand in der Trefferliste angeklickt hat.
//
// Dieselbe Tür wie der Ausweis-Scan — nur der Schlüssel ist ein anderer: Die
// Trefferliste kennt die ID, der Scanner die Nummer. Beide enden in zeigeLeser, damit
// der Abholfach-Hinweis nicht an einem der beiden Wege fehlt.
//
// Eine unbekannte ID ist ein lauter Fehler und fällt nicht in die Volltextsuche: Dort
// stünde „keine Treffer", und der Klick sähe aus, als sei nichts passiert.
func (d *OmniboxDienst) verarbeiteLeserID(ctx context.Context, id string, erg *OmniboxErgebnis) error {
	leser, err := d.leserAbfragen.Finde(ctx, id)
	if err != nil {
		return fmt.Errorf("datenbankfehler bei der Leser-Auflösung: %w", err)
	}
	if leser == nil {
		return meldung(ErrNichtGefunden, "Dieser Leser steht nicht mehr in der Leserdatei")
	}
	d.zeigeLeser(ctx, leser, erg)
	return nil
}

// zeigeLeser legt den gefundenen Leser in die Antwort, mit dem Abholfach-Hinweis.
//
// Der Hinweis gilt Vormerkungen, und die legen nur Schüler an — für einen Kollegen ist
// die Liste leer, ohne dass es hier einer Fallunterscheidung bedarf.
func (d *OmniboxDienst) zeigeLeser(ctx context.Context, leser *repository.Leser, erg *OmniboxErgebnis) {
	erg.Art = "student"
	erg.Leser = leser
	erg.Abholbereit = d.ladeAbholbereiteVormerkungen(ctx, leser.ID)
}

// ladeAbholbereiteVormerkungen lädt für den Hinweis auf das Abholfach die Bücher, die für den
// Leser bereitliegen. Ein Fehler bricht den Scan nicht ab und steht im Log: Die Theke soll
// wegen eines Hinweises nicht stehen.
func (d *OmniboxDienst) ladeAbholbereiteVormerkungen(ctx context.Context, schuelerID string) []AbholbereiteVormerkung {
	// Die Tests der Weiche bauen den Dienst ohne Pool; dort gibt es nichts zu laden.
	if d.pool == nil {
		return nil
	}
	buecher, err := repository.LadeAbholbereiteTitel(ctx, d.pool, schuelerID)
	if err != nil {
		slog.Warn("omnibox: Abholfach-Hinweis nicht ladbar", "leser", schuelerID, "fehler", err)
		return nil
	}
	var liste []AbholbereiteVormerkung
	for _, b := range buecher {
		liste = append(liste, AbholbereiteVormerkung(b))
	}
	return liste
}

// verarbeiteSuche sucht in Titel, Autor, ISBN und Systematik.
func (d *OmniboxDienst) verarbeiteSuche(ctx context.Context, text string, erg *OmniboxErgebnis) error {
	titel, err := d.katalogAbfragen.FindeTitel(ctx, text)
	if err != nil {
		return err
	}
	erg.Art = "search_results"
	erg.Treffer = titel
	return nil
}

// verarbeiteExemplar bucht den Scan eines Buchs: ohne geöffneten Leser die Rückgabe oder das
// Zurücklegen, mit ihm die Buchung am Leser.
func (d *OmniboxDienst) verarbeiteExemplar(ctx context.Context, eingabe OmniboxEingabe, erg *OmniboxErgebnis) error {
	exemplar, err := d.katalogAbfragen.FindeExemplar(ctx, eingabe.Text)
	if err != nil {
		return err
	}
	if exemplar == nil {
		return meldung(ErrNichtGefunden, "Buchexemplar-Barcode %s wurde nicht gefunden", eingabe.Text)
	}

	// Ein gesperrtes oder ausgesondertes Exemplar holt der Scan zurück, ein verliehenes nimmt er an.
	if !exemplar.IstAusleihbar || exemplar.IstAusgesondert {
		fertig, err := d.versucheReaktivierung(ctx, exemplar, eingabe.BearbeiterID, erg)
		if err != nil {
			return err
		}
		if fertig {
			return nil
		}
	}

	if eingabe.AktiverLeserID != nil && *eingabe.AktiverLeserID != "" {
		ausleihErg, err := d.ausleihe.BucheAmLeser(ctx, exemplar, eingabe.AktiverLeserID, eingabe.BearbeiterID, eingabe.SperreUebergehen)
		if err != nil {
			return err
		}
		d.uebernimmAusleihErgebnis(ausleihErg, erg)
		return nil
	}

	ausleihErg, err := d.ausleihe.NimmZurueck(ctx, exemplar, eingabe.BearbeiterID)
	if err != nil {
		return err
	}
	d.uebernimmAusleihErgebnis(ausleihErg, erg)
	return nil
}
