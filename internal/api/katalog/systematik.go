package katalog

import (
	"context"
	"errors"
	"net/http"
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
const meldungSachgruppeNichtGeaendert = "Fach konnte nicht umbenannt werden"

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

// SachgruppeAendern benennt eine Sachgruppe um.
//
// Die Bezeichnung ziehen die Titel mit (buecher_titel.subject, über den Fremdschlüssel), damit
// die Auswahl der Fächer nicht still auseinanderläuft. Die Antwort meldet, wie viele Titel
// mitgezogen wurden (titel_mitgezogen).
func (t *Tueren) SachgruppeAendern() http.HandlerFunc {
	return apierrors.MitFehlerantwort(t.benenneSachgruppeUm)
}

func (t *Tueren) benenneSachgruppeUm(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	var req sachgruppeAnfrage
	if !tuer.LeseAnfrage(w, r, &req) {
		return nil
	}
	if err := req.pruefe(); err != nil {
		return err
	}

	ctx := r.Context()
	// Die Titel zieht der Fremdschlüssel mit (buecher_titel.subject →
	// systematik_kategorien.bezeichnung, ON UPDATE CASCADE). Die Tür zählt die betroffenen Titel
	// vor dem Ändern, nur für die Antwort (titel_mitgezogen).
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

	var mitgezogen int64
	if alteBezeichnung != req.Bezeichnung {
		if mitgezogen, err = repository.ZaehleTitelDerSachgruppe(ctx, tx, alteBezeichnung); err != nil {
			return apierrors.Internal("Verwendung des Fachs konnte nicht geprüft werden", err)
		}
	}

	if err := schreibeSachgruppenNamen(ctx, tx, id, alteBezeichnung, req.Bezeichnung); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return apierrors.Internal(meldungSachgruppeNichtGeaendert, err)
	}

	tuer.AntworteJSON(w, http.StatusOK, map[string]any{
		"id":               id,
		"bezeichnung":      req.Bezeichnung,
		"titel_mitgezogen": mitgezogen,
	})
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
