package portal

import (
	"cmp"
	"errors"
	"net/http"
	"slices"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// Die Türen des Schülerkontos im Katalog (/katalog, „Deine Ausleihen“). Ein Schüler sieht dort,
// was er ausgeliehen und vorgemerkt hat, verlängert und merkt selbst vor. Seine Antworten tragen nur,
// was er über sich braucht: keine Notiz der Bibliothek, keine Sperre und keine Forderung. Den Barcode
// nennt nur die Ausleihe, denselben wie die Leserakte; eine Vormerkung hat kein Exemplar.

// meldungSchuelerUnbekannt antwortet einem Schüler, dessen Passwort stimmt, zu dem die Leserdatei
// aber keinen eindeutigen Leser hat.
const meldungSchuelerUnbekannt = "Dein Passwort stimmt, aber wir finden dich nicht eindeutig in der Leserdatei. Bitte komm in die Bibliothek."

// schuelerAnmeldungAnfrage ist die Anmeldung mit den Zugangsdaten des Schulportals.
type schuelerAnmeldungAnfrage struct {
	Benutzername string `json:"benutzername" validate:"required,max=255"`
	Passwort     string `json:"passwort" validate:"required"`
}

// SchuelerAnmelden prüft die Zugangsdaten am Verzeichnisdienst der Schule, sucht den Schüler dazu
// und stellt das Token für die übrigen Türen des Schülerkontos aus
// (POST /api/public/schuelerkonto/anmelden).
func (t *Tueren) SchuelerAnmelden() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		offen, err := t.IstSchuelerkontoOffen(r.Context())
		if err != nil {
			return apierrors.Internal(tuer.MeldungEinstellungenUnlesbar, err)
		}
		if !offen {
			return apierrors.NotFound(tuer.MeldungSchuelerkontoZu, nil)
		}
		r.Body = http.MaxBytesReader(w, r.Body, auth.AnmeldeRumpfMaxBytes)
		var anfrage schuelerAnmeldungAnfrage
		if !tuer.LeseAnfrage(w, r, &anfrage) {
			return nil
		}

		person, err := t.Auth.PruefeSchuelerZugang(r.Context(), anfrage.Benutzername, anfrage.Passwort)
		if err != nil {
			return err
		}
		schueler, gefunden, err := service.FindeSchuelerkonto(r.Context(), t.DB.Pool, person.Vorname, person.Nachname, person.Klasse)
		if err != nil {
			return apierrors.Internal("Fehler beim Suchen des Schülers", err)
		}
		if !gefunden {
			return apierrors.New(http.StatusForbidden, meldungSchuelerUnbekannt, nil)
		}
		token, err := t.Auth.ErzeugeSchuelerToken(schueler.ID)
		if err != nil {
			return apierrors.Internal("Fehler beim Anmelden", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, map[string]string{"token": token})
		return nil
	})
}

// schuelerkontoAntwort ist, was „Deine Ausleihen“ zeigt.
type schuelerkontoAntwort struct {
	Name         string                 `json:"name"`
	Klasse       string                 `json:"klasse"`
	Ausleihen    []schuelerAusleihe     `json:"ausleihen"`
	Vormerkungen []schuelerVorgemerktes `json:"vormerkungen"`
}

// schuelerAusleihe ist ein Buch oder Gerät, das der Schüler hat.
type schuelerAusleihe struct {
	AusleiheID     string    `json:"ausleihe_id"`
	BarcodeID      string    `json:"barcode_id"`
	Titel          string    `json:"titel"`
	ISBN           string    `json:"isbn,omitempty"`
	CoverURL       string    `json:"cover_url,omitempty"`
	IstGeraet      bool      `json:"ist_geraet"`
	RueckgabeFrist time.Time `json:"rueckgabe_frist"`
	// GesuchtSeit ist gesetzt, solange die Bibliothek das Buch sucht; die Seite nennt es dann nicht
	// überfällig.
	GesuchtSeit *time.Time `json:"gesucht_seit,omitempty"`
	// Verlaengerbarkeit sagt, ob der Schüler sie selbst verlängern kann, und sonst den Grund. Sie
	// fehlt, wenn die Einstellung das Verlängern der Theke überlässt.
	Verlaengerbarkeit service.Verlaengerbarkeit `json:"verlaengerbarkeit,omitempty"`
	Verlaengerungen   int                       `json:"verlaengerungen"`
	NochVerlaengerbar int                       `json:"noch_verlaengerbar"`
}

func schuelerAusleiheAus(a service.EigeneAusleihe) schuelerAusleihe {
	return schuelerAusleihe{
		AusleiheID: a.AusleiheID, BarcodeID: a.BarcodeID, Titel: a.Titel, ISBN: a.ISBN, CoverURL: a.CoverURL,
		IstGeraet: a.IstGeraet, RueckgabeFrist: a.RueckgabeFrist, GesuchtSeit: a.GesuchtSeit,
		Verlaengerbarkeit: a.Verlaengerbarkeit, Verlaengerungen: a.Verlaengerungen, NochVerlaengerbar: a.NochVerlaengerbar,
	}
}

// schuelerVorgemerktes ist ein Titel, auf den der Schüler wartet oder der für ihn bereitliegt.
type schuelerVorgemerktes struct {
	ID                string     `json:"id"`
	TitelID           string     `json:"titel_id"`
	Titel             string     `json:"titel"`
	ISBN              string     `json:"isbn,omitempty"`
	CoverURL          string     `json:"cover_url,omitempty"`
	ErstelltAm        time.Time  `json:"erstellt_am"`
	Status            string     `json:"status"`
	BereitgestelltBis *time.Time `json:"bereitgestellt_bis,omitempty"`
}

// Schuelerkonto liefert dem angemeldeten Schüler seine Ausleihen, die nächste Rückgabe zuerst, und
// seine Vormerkungen (GET /api/public/schuelerkonto).
func (t *Tueren) Schuelerkonto() http.HandlerFunc {
	return mitSchueler(func(w http.ResponseWriter, r *http.Request, schueler repository.AktiverSchueler) error {
		ausleihen, err := service.LadeEigeneAusleihen(r.Context(), t.DB.Pool, schueler.ID, t.Jetzt())
		if err != nil {
			return apierrors.Internal("Fehler beim Laden der Ausleihen", err)
		}
		vormerkungen, err := repository.NewVormerkungsAbfragen(t.DB.Pool).LadeListe(r.Context(), "", schueler.ID)
		if err != nil {
			return apierrors.Internal("Fehler beim Abrufen der Reservierungen", err)
		}

		antwort := schuelerkontoAntwort{
			Name: schueler.Vorname + " " + schueler.Nachname, Klasse: schueler.Klasse,
			Ausleihen:    make([]schuelerAusleihe, 0, len(ausleihen)),
			Vormerkungen: make([]schuelerVorgemerktes, 0, len(vormerkungen)),
		}
		slices.SortStableFunc(ausleihen, func(a, b service.EigeneAusleihe) int {
			return a.RueckgabeFrist.Compare(b.RueckgabeFrist)
		})
		for _, a := range ausleihen {
			antwort.Ausleihen = append(antwort.Ausleihen, schuelerAusleiheAus(a))
		}
		// Was bereitliegt, steht oben: Die Abholfrist läuft.
		slices.SortStableFunc(vormerkungen, func(a, b repository.Vormerkung) int {
			return cmp.Compare(a.Status, b.Status)
		})
		for _, v := range vormerkungen {
			antwort.Vormerkungen = append(antwort.Vormerkungen, schuelerVorgemerktes{
				ID: v.ID, TitelID: v.TitelID, Titel: v.TitelName, ISBN: v.ISBN, CoverURL: v.CoverURL,
				ErstelltAm: v.ErstelltAm, Status: v.Status, BereitgestelltBis: v.BereitgestelltBis,
			})
		}
		tuer.AntworteJSON(w, http.StatusOK, antwort)
		return nil
	})
}

// eigeneVerlaengerungAnfrage nennt die Frist, die der Schüler beim Klick sah.
type eigeneVerlaengerungAnfrage struct {
	FristBisher time.Time `json:"frist_bisher" validate:"required"`
}

// EigeneAusleiheVerlaengern verlängert eine Ausleihe des angemeldeten Schülers und liefert sie, wie sie
// danach in seiner Liste steht; eine fremde findet sie nicht
// (POST /api/public/schuelerkonto/ausleihen/{ausleihe_id}/verlaengern).
func (t *Tueren) EigeneAusleiheVerlaengern() http.HandlerFunc {
	return mitSchueler(func(w http.ResponseWriter, r *http.Request, schueler repository.AktiverSchueler) error {
		var anfrage eigeneVerlaengerungAnfrage
		if !tuer.LeseAnfrage(w, r, &anfrage) {
			return nil
		}
		ausleihe, err := service.VerlaengereEigeneAusleihe(
			r.Context(), t.DB.Pool, schueler.ID, r.PathValue("ausleihe_id"), anfrage.FristBisher, t.Jetzt())
		if errors.Is(err, service.ErrNichtGefunden) {
			return apierrors.NotFound("Dieses Buch ist schon zurückgegeben", err)
		}
		if meldung := meldungVerlaengernAbgelehnt(err); meldung != "" {
			return apierrors.Conflict(meldung, err)
		}
		if err != nil {
			return apierrors.Internal("Fehler beim Verlängern", err)
		}
		t.MeldeAusleihAenderung(schueler.ID)
		tuer.AntworteJSON(w, http.StatusOK, schuelerAusleiheAus(ausleihe))
		return nil
	})
}

// meldungVerlaengernAbgelehnt sagt dem Schüler, warum sich seine Ausleihe nicht verlängern lässt; leer
// für jeden anderen Fehler.
func meldungVerlaengernAbgelehnt(err error) string {
	var geaendert *service.FristGeaendertFehler
	if errors.As(err, &geaendert) {
		return tuer.MeldungFristSteht(geaendert.Frist)
	}
	var abgelehnt *service.VerlaengernAbgelehntFehler
	if !errors.As(err, &abgelehnt) {
		return ""
	}
	switch abgelehnt.Grund {
	case service.VerlaengernAndererWartet:
		return "Ein anderes Kind wartet auf dieses Buch. Bitte gib es pünktlich zurück."
	case service.VerlaengernHoechstzahl:
		return "Öfter kannst du dieses Buch nicht verlängern"
	case service.VerlaengernUeberfaellig:
		return "Dieses Buch ist überfällig. Bitte bring es in die Bibliothek."
	case service.VerlaengernSchuljahrEnde:
		return "Vor den Sommerferien geht es nicht länger"
	}
	return "Dieses Buch lässt sich nur an der Theke verlängern"
}

// eigeneVormerkungAnfrage nennt den Titel, den der Schüler vormerkt.
type eigeneVormerkungAnfrage struct {
	TitelID string `json:"titel_id" validate:"required,uuid_oder_leer"`
}

// EigeneVormerkungAnlegen merkt einen Titel für den angemeldeten Schüler vor, höchstens so viele,
// wie er Bücher ausleihen darf (POST /api/public/schuelerkonto/vormerkungen). Steht das Buch im Regal,
// legt die Bibliothek es für ihn zurück (repository.VormerkungImRegal).
func (t *Tueren) EigeneVormerkungAnlegen() http.HandlerFunc {
	return mitSchueler(func(w http.ResponseWriter, r *http.Request, schueler repository.AktiverSchueler) error {
		var anfrage eigeneVormerkungAnfrage
		if !tuer.LeseAnfrage(w, r, &anfrage) {
			return nil
		}
		einst, err := repository.LadeEinstellungen(r.Context(), t.DB.Pool)
		if err != nil {
			return apierrors.Internal(tuer.MeldungEinstellungenUnlesbar, err)
		}
		id, err := repository.NewVormerkungsAbfragen(t.DB.Pool).LegeEigeneAn(
			r.Context(), anfrage.TitelID, schueler.ID, einst.MaxAusleihenSchueler)
		if errors.Is(err, repository.ErrTitelNichtGefunden) {
			return apierrors.NotFound("Dieses Buch steht nicht mehr im Katalog", err)
		}
		if meldung := meldungVormerkenAbgelehnt(err); meldung != "" {
			return apierrors.Conflict(meldung, err)
		}
		if err != nil {
			return apierrors.Internal("Fehler beim Reservieren", err)
		}
		t.MeldeAusleihAenderung(schueler.ID)
		tuer.AntworteJSON(w, http.StatusCreated, map[string]string{"id": id})
		return nil
	})
}

// meldungVormerkenAbgelehnt sagt dem Schüler, warum sich ein Titel nicht vormerken lässt; leer für
// jeden anderen Fehler. Die Theke liest zu denselben Fällen ihre eigenen Sätze
// (theke.vormerkungsKonflikt).
func meldungVormerkenAbgelehnt(err error) string {
	switch {
	case errors.Is(err, repository.ErrTitelBereitsAusgeliehen):
		return "Dieses Buch hast du schon ausgeliehen"
	case errors.Is(err, repository.ErrVormerkungBereitsVorhanden):
		return "Dieses Buch hast du schon reserviert"
	case errors.Is(err, repository.ErrTitelNichtAusleihbar):
		return "Dieses Buch ist zurzeit nicht ausleihbar"
	case errors.Is(err, repository.ErrZuVieleVormerkungen):
		return "Mehr Bücher kannst du nicht reservieren. Lösche zuerst eine andere Reservierung."
	}
	return ""
}

// EigeneVormerkungLoeschen löscht eine Vormerkung des angemeldeten Schülers; eine fremde findet
// sie nicht (DELETE /api/public/schuelerkonto/vormerkungen/{id}).
func (t *Tueren) EigeneVormerkungLoeschen() http.HandlerFunc {
	return mitSchueler(func(w http.ResponseWriter, r *http.Request, schueler repository.AktiverSchueler) error {
		leserID, err := repository.NewVormerkungsAbfragen(t.DB.Pool).LoescheEigene(r.Context(), r.PathValue("id"), schueler.ID)
		if errors.Is(err, repository.ErrVormerkungNichtGefunden) {
			return apierrors.NotFound("Diese Reservierung gibt es nicht mehr", err)
		}
		if err != nil {
			return apierrors.Internal("Fehler beim Löschen der Reservierung", err)
		}
		t.MeldeAusleihAenderung(leserID)
		tuer.AntworteErfolg(w)
		return nil
	})
}

// mitSchueler reicht der Tür den Schüler, den tuer.Basis.PruefeSchueler durchgelassen hat; ohne
// diese Prüfung vor der Tür antwortet sie 401.
func mitSchueler(fn func(w http.ResponseWriter, r *http.Request, schueler repository.AktiverSchueler) error) http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		schueler, ok := tuer.SchuelerAusKontext(r.Context())
		if !ok {
			return apierrors.Unauthorized(auth.MeldungNichtAngemeldet, nil)
		}
		return fn(w, r, schueler)
	})
}
