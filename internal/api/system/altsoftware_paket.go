package system

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/closeutil"
	"bibliothek/internal/service"
)

// paketHoechstens begrenzt die Paketdatei: die Grenze jeder Anfrage (baueKette).
const paketHoechstens = 100 << 20

// Sätze zu einem Paket, das sich nicht einspielen lässt.
const (
	meldungKeinPaket       = "Die Datei ist kein Paket aus der bisherigen Bibliothekssoftware. Es endet auf „.altsoftware“."
	meldungPaketFassung    = "Die Datei gehört zu einer anderen Version des Programms. Bitte das Programm aktualisieren oder die Datei neu erstellen lassen."
	meldungPaketPasswort   = "Das Passwort passt nicht zu dieser Datei, oder die Datei ist beschädigt"
	meldungPaketLaeuft     = "Es läuft schon eine Übernahme oder ein Probelauf"
	meldungErstProbelauf   = "Bitte zuerst den Probelauf mit dieser Datei starten"
	meldungGruppenOhneArt  = "Im Paket stehen Leser ohne Zuordnung. Bitte das Paket neu erstellen lassen."
	meldungPaketUnlesbar   = "Das Paket ließ sich öffnen, aber nicht lesen. Bitte das Paket neu erstellen lassen."
	meldungOhnePasswort    = "Bitte das Passwort des Pakets eingeben"
	meldungKeinProtokoll   = "Es gibt noch kein Protokoll einer Übernahme"
	meldungPaketAbgewiesen = "Das Paket ließ sich nicht einspielen. Es ist nichts geschrieben."
	meldungKeineDatei      = "Bitte eine Datei auswählen"
)

// meldungHochladen antwortet auf ein Formular, das sich nicht lesen ließ, meist eine zu große Datei.
var meldungHochladen = fmt.Sprintf("Die Datei ließ sich nicht hochladen. Möglich sind höchstens %d MB.", paketHoechstens>>20)

// altsoftwarePaketStandAntwort ist der Stand der Übernahme für die Oberfläche. Es sind nur Zahlen; die
// Zeilen mit Namen stehen im Protokoll.
type altsoftwarePaketStandAntwort struct {
	Laeuft    bool                          `json:"laeuft"`
	Probelauf bool                          `json:"probelauf"`
	Schritt   string                        `json:"schritt"`
	Ergebnis  *altsoftwarePaketErgebnisForm `json:"ergebnis"`
	// Leer heißt: Im Programm steht noch nichts, was eine Übernahme anhielte. Nur dann, während
	// eines Laufs und mit seinem Ergebnis zeigt die Oberfläche den Bereich.
	Leer bool `json:"leer"`
}

type altsoftwarePaketErgebnisForm struct {
	Probelauf bool      `json:"probelauf"`
	Beendet   time.Time `json:"beendet"`
	Erstellt  time.Time `json:"erstellt"`
	// Meldung ist gesetzt, wenn der Lauf nicht zu Ende kam; dann ist nichts geschrieben.
	Meldung      string `json:"meldung"`
	Vollstaendig bool   `json:"vollstaendig"`

	Titel             int `json:"titel"`
	Exemplare         int `json:"exemplare"`
	ExemplareBestellt int `json:"exemplare_bestellt"`
	ExemplareGesperrt int `json:"exemplare_gesperrt"`
	ExemplareBedarf   int `json:"exemplare_bedarf"`
	Schueler          int `json:"schueler"`
	Kollegium         int `json:"kollegium"`
	LeserGesperrt     int `json:"leser_gesperrt"`
	LeserLeer         int `json:"leser_leer"`
	Fotos             int `json:"fotos"`
	FotosFehlen       int `json:"fotos_fehlen"`
	Ausleihen         int `json:"ausleihen"`
	AusleihenFehlen   int `json:"ausleihen_fehlen"`
	AusleihenFrueher  int `json:"ausleihen_frueher"`
	Ausgesondert      int `json:"ausgesondert"`
	Bestellungen      int `json:"bestellungen"`
	// AltdatenZeilen zählt, was keinen eigenen Platz im Programm hat, mit und ohne Person.
	AltdatenZeilen int `json:"altdaten_zeilen"`
	Warnungen      int `json:"warnungen"`
	Fehler         int `json:"fehler"`
}

func paketErgebnis(e *service.UebernahmeErgebnis) *altsoftwarePaketErgebnisForm {
	if e == nil {
		return nil
	}
	b := e.Bericht
	form := &altsoftwarePaketErgebnisForm{
		Probelauf: e.Probelauf, Beendet: e.Beendet, Erstellt: e.Paket.Erstellt,
		Vollstaendig: b.IstVollstaendig(),
		Titel:        b.Bestand.Titel, Exemplare: b.Bestand.Exemplare,
		ExemplareBestellt: b.Bestand.Bestellt, ExemplareGesperrt: b.Bestand.Gesperrt,
		ExemplareBedarf: b.Bestand.NurBedarf,
		Schueler:        b.Personen.Schueler, Kollegium: b.Personen.Kollegium,
		LeserGesperrt: b.Personen.Gesperrt, LeserLeer: b.Personen.Leer,
		Fotos: b.Fotos.Geschrieben, FotosFehlen: b.Fotos.Quell - b.Fotos.Geschrieben,
		Ausleihen:        b.Ausleihen.Geschrieben,
		AusleihenFehlen:  b.Ausleihen.QuellAusleihen - b.Ausleihen.Geschrieben + b.Ausleihen.QuellFrueher - b.Ausleihen.Frueher,
		AusleihenFrueher: b.Ausleihen.Frueher, Ausgesondert: b.Ausgesondert.Geschrieben,
		Bestellungen: b.Bestellungen.Geschrieben, AltdatenZeilen: b.Altdaten.Zeilen + b.Altdaten.LeserZeile,
		Warnungen: b.Warnungen, Fehler: b.Fehler,
	}
	if e.Angehalten != nil {
		form.Vollstaendig = false
		_, form.Meldung = paketFehlerantwort(e.Angehalten)
	} else if b.Abbruch != nil {
		form.Meldung = meldungPaketAbgewiesen
	}
	return form
}

// AltsoftwarePaketStand liefert den Stand der Übernahme.
func (t *Tueren) AltsoftwarePaketStand(dienst *service.UebernahmeDienst) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		leer, err := dienst.IstProgrammLeer(r.Context())
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		s := dienst.Stand()
		tuer.AntworteJSON(w, http.StatusOK, altsoftwarePaketStandAntwort{
			Laeuft: s.Laeuft, Probelauf: s.Probelauf, Schritt: s.Schritt, Ergebnis: paketErgebnis(s.Ergebnis), Leer: leer,
		})
	}
}

// AltsoftwarePaketProtokoll zeigt das Protokoll des letzten Laufs im Browser. Es kann Namen nennen:
// Es liegt nur im Speicher und geht nicht von selbst in den Download-Ordner.
func (t *Tueren) AltsoftwarePaketProtokoll(dienst *service.UebernahmeDienst) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		s := dienst.Stand()
		if s.Ergebnis == nil {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungKeinProtokoll, nil)
			return
		}
		tuer.AntworteDatei(w, "text/plain; charset=utf-8", tuer.Zeigen, "altsoftware-protokoll.txt", []byte(s.Ergebnis.Protokoll))
	}
}

// AltsoftwarePaketEinspielen nimmt ein Paket an und beginnt den Probelauf oder die Übernahme im
// Hintergrund. Die Antwort sagt nur, dass der Lauf begonnen hat; das Ergebnis liefert der Stand.
func (t *Tueren) AltsoftwarePaketEinspielen(dienst *service.UebernahmeDienst) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		datei, ok := lesePaketdatei(w, r)
		if !ok {
			return
		}
		passwort := r.FormValue("passwort")
		if passwort == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungOhnePasswort, nil)
			return
		}
		auftrag := service.UebernahmeAuftrag{Datei: datei, Passwort: passwort,
			Probelauf: r.FormValue("probelauf") != "false"}
		if claims, ok := auth.ClaimsAusKontext(r.Context()); ok {
			auftrag.KontoID = claims.KontoID
		}
		if err := dienst.Starte(r.Context(), auftrag); err != nil {
			status, meldung := paketFehlerantwort(err)
			apierrors.AntworteFehlerMitMeldung(w, status, meldung, err)
			return
		}
		s := dienst.Stand()
		tuer.AntworteJSON(w, http.StatusAccepted, altsoftwarePaketStandAntwort{
			Laeuft: s.Laeuft, Probelauf: s.Probelauf, Schritt: s.Schritt, Leer: true})
	}
}

// lesePaketdatei begrenzt die Anfrage und liest die hochgeladene Datei. Bei ok=false ist schon
// geantwortet.
func lesePaketdatei(w http.ResponseWriter, r *http.Request) (inhalt []byte, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, paketHoechstens)
	if err := r.ParseMultipartForm(paketHoechstens); err != nil {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungHochladen, err)
		return nil, false
	}
	datei, _, err := r.FormFile("file")
	if err != nil {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungKeineDatei, err)
		return nil, false
	}
	defer closeutil.Schliesse(datei, "paketdatei")
	if inhalt, err = io.ReadAll(datei); err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return nil, false
	}
	return inhalt, true
}

// paketFehlerantwort ordnet ein, warum ein Paket nicht eingespielt wird.
func paketFehlerantwort(err error) (int, string) {
	var belegt *altsoftware.BelegteDatenbankFehler
	switch {
	case errors.As(err, &belegt):
		return http.StatusConflict, meldungBelegteDatenbank(belegt)
	case errors.Is(err, altsoftware.ErrUebernahmeLaeuft):
		return http.StatusConflict, meldungPaketLaeuft
	case errors.Is(err, service.ErrErstProbelauf):
		return http.StatusConflict, meldungErstProbelauf
	case errors.Is(err, altsoftware.ErrKeinPaket):
		return http.StatusBadRequest, meldungKeinPaket
	case errors.Is(err, altsoftware.ErrPaketFassung):
		return http.StatusBadRequest, meldungPaketFassung
	case errors.Is(err, altsoftware.ErrPaketPasswort):
		return http.StatusBadRequest, meldungPaketPasswort
	case errors.Is(err, service.ErrGruppenOhneArt):
		return http.StatusBadRequest, meldungGruppenOhneArt
	case errors.Is(err, altsoftware.ErrPaketUnlesbar):
		return http.StatusBadRequest, meldungPaketUnlesbar
	}
	return http.StatusInternalServerError, meldungPaketAbgewiesen
}

// meldungBelegteDatenbank nennt, was schon im Programm steht.
func meldungBelegteDatenbank(f *altsoftware.BelegteDatenbankFehler) string {
	return fmt.Sprintf("Im Programm stehen schon %s Titel, %s Exemplare, %s Schüler und %s Ausleihen. "+
		"Die Übernahme braucht ein leeres Programm.", betrag.Ganzzahl(f.Titel), betrag.Ganzzahl(f.Exemplare), betrag.Ganzzahl(f.Schueler), betrag.Ganzzahl(f.Ausleihen))
}
