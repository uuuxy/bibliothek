package katalog

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/db"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Eine Sachgruppe (systematik_kategorien) ist ein Fach. Auf der Oberfläche heißt sie so; aus den
// Fächern wählt das Buchformular.

// meldungSachgruppeNichtGeaendert ist die Meldung bei jedem Abbruch der Änderung: Beginn,
// Änderung und Commit sprechen mit einer Stimme, denn für den Benutzer ist es derselbe Vorgang,
// der nicht stattgefunden hat.
const meldungSachgruppeNichtGeaendert = "Fach konnte nicht geändert werden"

// Sätze, die zwei Türen sagen.
const (
	meldungSachgruppeVorhanden     = "Dieses Fach gibt es schon"
	meldungSachgruppeNichtGefunden = "Dieses Fach gibt es nicht mehr"
	meldungSachgruppeAnBuechern    = "Dieses Fach hängt noch an Büchern und kann nicht gelöscht werden"
)

// sachgruppeAnfrage ist die Eingabe für Anlegen und Umbenennen einer Sachgruppe.
type sachgruppeAnfrage struct {
	Bezeichnung string `json:"bezeichnung"`
}

// pruefe nimmt die Leerzeichen am Rand weg und verlangt einen Namen.
func (a *sachgruppeAnfrage) pruefe() error {
	a.Bezeichnung = strings.TrimSpace(a.Bezeichnung)
	if a.Bezeichnung == "" {
		return apierrors.BadRequest("Bitte einen Namen eintragen", nil)
	}
	return nil
}

// sachgruppeAenderung ist die Eingabe für das Ändern einer Sachgruppe. Es ändert sich nur, was die
// Anfrage nennt: Wer die Farbe wählt, schickt keinen Namen mit, den ein anderer Platz inzwischen
// geändert haben kann.
type sachgruppeAenderung struct {
	Bezeichnung  *string `json:"bezeichnung"`
	EtikettFarbe *string `json:"etikett_farbe"`
}

// etikettFarbeMuster ist ein Farbwert wie „#4a86e8“, wie ihn die Datenbank verlangt
// (chk_systematik_etikett_farbe).
var etikettFarbeMuster = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// pruefe verlangt einen Namen, wenn die Anfrage einen nennt, und für die Farbe einen Farbwert oder
// leer für „ohne Farbe“.
func (a *sachgruppeAenderung) pruefe() error {
	if a.Bezeichnung == nil && a.EtikettFarbe == nil {
		return apierrors.BadRequest("Bitte einen Namen oder eine Farbe angeben", nil)
	}
	if a.Bezeichnung != nil {
		name := sachgruppeAnfrage{Bezeichnung: *a.Bezeichnung}
		if err := name.pruefe(); err != nil {
			return err
		}
		a.Bezeichnung = &name.Bezeichnung
	}
	if a.EtikettFarbe != nil {
		farbe := strings.ToLower(strings.TrimSpace(*a.EtikettFarbe))
		if farbe != "" && !etikettFarbeMuster.MatchString(farbe) {
			return apierrors.BadRequest("Die Farbe ist kein Farbwert wie #4a86e8", nil)
		}
		a.EtikettFarbe = &farbe
	}
	return nil
}

// SachgruppeAnlegen legt eine Sachgruppe an.
func (t *Tueren) SachgruppeAnlegen() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		var req sachgruppeAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return nil
		}
		if err := req.pruefe(); err != nil {
			return err
		}

		id, err := repository.LegeSachgruppeAn(r.Context(), t.DB.Pool, req.Bezeichnung)
		if err != nil {
			if errors.Is(err, repository.ErrSachgruppeVorhanden) {
				return apierrors.Conflict(meldungSachgruppeVorhanden, err)
			}
			return apierrors.Internal("Fach konnte nicht angelegt werden", err)
		}

		tuer.AntworteJSON(w, http.StatusCreated, map[string]string{
			"id":          id,
			"bezeichnung": req.Bezeichnung,
		})
		return nil
	})
}

// SachgruppeAendern benennt eine Sachgruppe um, setzt die Farbe ihrer Signaturetiketten oder
// beides.
//
// Die Bezeichnung ziehen die Titel mit (buecher_titel.subject, über den Fremdschlüssel), damit
// die Auswahl der Fächer nicht still auseinanderläuft. Die Antwort meldet, wie viele Titel
// mitgezogen wurden (titel_mitgezogen).
func (t *Tueren) SachgruppeAendern() http.HandlerFunc {
	return apierrors.MitFehlerantwort(t.aendereSachgruppe)
}

func (t *Tueren) aendereSachgruppe(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	var req sachgruppeAenderung
	if !tuer.LeseAnfrage(w, r, &req) {
		return nil
	}
	if err := req.pruefe(); err != nil {
		return err
	}

	ctx := r.Context()
	tx, err := t.DB.Pool.Begin(ctx)
	if err != nil {
		return apierrors.Internal(meldungSachgruppeNichtGeaendert, err)
	}
	defer db.Verwerfe(ctx, tx)

	// Die alte Bezeichnung vor dem Ändern lesen: Nur sie verbindet die Sachgruppe mit den offenen
	// Inventurläufen und die Zählung mit den Büchern.
	alteBezeichnung, err := ladeSachgruppenBezeichnung(ctx, tx, id)
	if err != nil {
		return err
	}

	bezeichnung, mitgezogen := alteBezeichnung, int64(0)
	if req.Bezeichnung != nil {
		bezeichnung = *req.Bezeichnung
		if mitgezogen, err = benenneSachgruppeUm(ctx, tx, id, alteBezeichnung, bezeichnung); err != nil {
			return err
		}
	}
	if req.EtikettFarbe != nil {
		if err := setzeSachgruppenFarbe(ctx, tx, id, *req.EtikettFarbe); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return apierrors.Internal(meldungSachgruppeNichtGeaendert, err)
	}

	tuer.AntworteJSON(w, http.StatusOK, map[string]any{
		"id":               id,
		"bezeichnung":      bezeichnung,
		"titel_mitgezogen": mitgezogen,
	})
	return nil
}

// benenneSachgruppeUm gibt der Sachgruppe den neuen Namen und liefert, wie viele Titel ihn
// mitnehmen. Die Titel zieht der Fremdschlüssel mit (buecher_titel.subject →
// systematik_kategorien.bezeichnung, ON UPDATE CASCADE); gezählt wird vor dem Ändern, nur für die
// Antwort.
func benenneSachgruppeUm(ctx context.Context, tx pgx.Tx, id, alt, neu string) (int64, error) {
	var mitgezogen int64
	if alt != neu {
		var err error
		if mitgezogen, err = repository.ZaehleTitelDerSachgruppe(ctx, tx, alt); err != nil {
			return 0, apierrors.Internal("Verwendung des Fachs konnte nicht geprüft werden", err)
		}
	}
	return mitgezogen, schreibeSachgruppenNamen(ctx, tx, id, alt, neu)
}

// setzeSachgruppenFarbe setzt die Farbe der Signaturetiketten; hat ein anderer Platz das Fach seit
// dem Lesen gelöscht, ist das ein 404.
func setzeSachgruppenFarbe(ctx context.Context, tx pgx.Tx, id, farbe string) error {
	err := repository.SetzeSachgruppenFarbe(ctx, tx, id, farbe)
	if errors.Is(err, pgx.ErrNoRows) {
		return apierrors.NotFound(meldungSachgruppeNichtGefunden, err)
	}
	if err != nil {
		return apierrors.Internal(meldungSachgruppeNichtGeaendert, err)
	}
	return nil
}

// schreibeSachgruppenNamen setzt den neuen Namen an der Sachgruppe und an den offenen Inventurläufen
// mit Filter auf dieses Fach: Ihr Bereich (scope_subject) ist Text, kein Fremdschlüssel. Bliebe er auf
// dem alten Namen, zählte der Lauf ab sofort null Exemplare, und jeder Scan liefe auf 409, weil das
// Exemplar außerhalb des Bereichs läge. Abgeschlossene Läufe bleiben, wie sie sind.
func schreibeSachgruppenNamen(ctx context.Context, tx pgx.Tx, id, alt, neu string) error {
	err := repository.BenenneSachgruppeUm(ctx, tx, id, neu)
	// Ein anderer Platz hat das Fach seit dem Lesen gelöscht.
	if errors.Is(err, pgx.ErrNoRows) {
		return apierrors.NotFound(meldungSachgruppeNichtGefunden, err)
	}
	// Den Namen gibt es schon, auch in anderer Groß- und Kleinschreibung.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return apierrors.Conflict(meldungSachgruppeVorhanden, err)
	}
	if err == nil && alt != neu {
		err = repository.BenenneFachOffenerInventurenUm(ctx, tx, alt, neu)
	}
	if err != nil {
		return apierrors.Internal(meldungSachgruppeNichtGeaendert, err)
	}
	return nil
}

// ladeSachgruppenBezeichnung liest die Bezeichnung einer Sachgruppe; eine unbekannte Kennung ist
// ein 404.
func ladeSachgruppenBezeichnung(ctx context.Context, tx pgx.Tx, id string) (string, error) {
	bezeichnung, err := repository.LadeSachgruppenBezeichnung(ctx, tx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", apierrors.NotFound(meldungSachgruppeNichtGefunden, err)
		}
		return "", apierrors.Internal("Fach konnte nicht geladen werden", err)
	}
	return bezeichnung, nil
}

// SachgruppeLoeschen entfernt eine Sachgruppe, an der kein Titel mehr hängt.
//
// Die Datenbank sperrt das Löschen selbst, solange ein Titel das Fach trägt
// (fk_titel_subject_systematik, ON DELETE RESTRICT). Die Tür zählt vorher und antwortet mit 409
// und einem Satz, der den Grund nennt; schlägt die Sperre trotzdem zu, weil sich zwischen
// Zählung und Löschen ein Titel angehängt hat, ist das derselbe Konflikt.
func (t *Tueren) SachgruppeLoeschen() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		id := r.PathValue("id")

		bezeichnung, err := repository.LadeSachgruppenBezeichnung(r.Context(), t.DB.Pool, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apierrors.NotFound(meldungSachgruppeNichtGefunden, err)
			}
			return apierrors.Internal("Fach konnte nicht geladen werden", err)
		}

		betroffen, err := t.zaehleTitelMitFach(r.Context(), bezeichnung)
		if err != nil {
			return err
		}
		if betroffen > 0 {
			return apierrors.Conflict(
				meldungSachgruppeAnBuechern,
				errors.New("fach noch in verwendung"))
		}

		if err := repository.LoescheSachgruppe(r.Context(), t.DB.Pool, id); err != nil {
			// Rückfallebene zur Zählung oben: Hängt sich zwischen Prüfung und Löschen ein Titel an
			// das Fach, schlägt der Fremdschlüssel zu (ON DELETE RESTRICT); das ist derselbe
			// fachliche Konflikt, kein interner Fehler.
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return apierrors.Conflict(
					meldungSachgruppeAnBuechern, err)
			}
			return apierrors.Internal("Fach konnte nicht gelöscht werden", err)
		}

		w.WriteHeader(http.StatusNoContent)
		return nil
	})
}

// zaehleTitelMitFach zählt Titel, deren Fach (subject) auf die Bezeichnung zeigt.
func (t *Tueren) zaehleTitelMitFach(ctx context.Context, bezeichnung string) (int, error) {
	anzahl, err := repository.ZaehleTitelMitFach(ctx, t.DB.Pool, bezeichnung)
	if err != nil {
		return 0, apierrors.Internal("Verwendung des Fachs konnte nicht geprüft werden", err)
	}
	return anzahl, nil
}
