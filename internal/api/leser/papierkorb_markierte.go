package leser

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/pkg/kennung"
	"bibliothek/internal/repository"
)

// maxLeserJeLoeschen ist die Grenze der ungefilterten Leserliste (repository.LeserListeGrenze). Mehr
// Zeilen zeigt die Liste nur nach einer Suche; wer die alle ankreuzt, bekommt die Meldung.
const maxLeserJeLoeschen = 500

// errEigenerEintrag: Niemand löscht seine eigene Leserzeile (LeserLoeschen).
var errEigenerEintrag = errors.New("eigener eintrag")

// papierkorbAuftrag ist, was eine Tür vor dem ersten Leser einmal feststellt.
type papierkorbAuftrag struct {
	kontoID string
	// eigene ist die Leserzeile des angemeldeten Kontos, leer ohne eine.
	eigene string
	regel  func(repository.KontoDerLeserzeile) error
	// mitVerlust bucht die Ausleihen eines Ehemaligen als Verlust ohne Forderung.
	mitVerlust bool
}

// legeInPapierkorb ist der eine Weg der Türen in den Papierkorb, für einen Leser: Regeln und
// Verluste stehen in der Transaktion (repository.LegeLeserInPapierkorb), die Tür schreibt danach
// das Protokoll der Verwaltung. Den offenen Seiten meldet es der Aufrufer, einmal je Anfrage.
func (t *Tueren) legeInPapierkorb(ctx context.Context, leserAbfragen *repository.LeserAbfragen, auftrag papierkorbAuftrag, id string) error {
	if auftrag.eigene != "" && auftrag.eigene == id {
		return errEigenerEintrag
	}
	var err error
	if auftrag.mitVerlust {
		_, err = leserAbfragen.LegeEhemaligenMitVerlustInPapierkorb(ctx, id, auftrag.kontoID, "Manuelle Löschung", auftrag.regel)
	} else {
		err = leserAbfragen.LegeLeserInPapierkorb(ctx, id, auftrag.kontoID, "Manuelle Löschung", auftrag.regel)
	}
	if err != nil {
		return err
	}
	// Schlüssel `schueler_id` wie überall: Auskunft und Tilgung fragen genau diesen Schlüssel ab
	// (Migration 091 hat die alte `student_id`-Form umgeschlüsselt).
	t.ProtokolliereVerwaltung(ctx, "DELETE_STUDENT", map[string]any{"schueler_id": id})
	return nil
}

// grundGeblieben nennt in wenigen Wörtern, warum ein Leser nicht in den Papierkorb ging; leer
// heißt: kein Einwand, sondern eine Störung.
func grundGeblieben(err error) string {
	var blockiert *repository.LoeschenBlockiertFehler
	switch {
	case errors.As(err, &blockiert) && blockiert.OffeneAusleihen > 0:
		return "offene Ausleihen"
	case errors.As(err, &blockiert):
		return "unbezahlte Forderung"
	case errors.Is(err, errEigenerEintrag):
		return "eigener Eintrag"
	case errors.Is(err, repository.ErrLeserNichtGefunden):
		return "nicht gefunden"
	case errors.Is(err, errZugangOhneKontenrecht):
		return "Zugang zu „Mein Portal“"
	case errors.Is(err, errKontoEinesAdmins):
		return "Konto eines Administrators"
	}
	return ""
}

// gebliebenerLeser ist ein Leser, der nicht in den Papierkorb ging, mit dem Grund.
type gebliebenerLeser struct {
	ID    string `json:"id"`
	Grund string `json:"grund"`
}

// leserLoeschauftrag ist der Rumpf von DELETE /api/schueler.
type leserLoeschauftrag struct {
	IDs     []string `json:"ids"`
	Verlust bool     `json:"verlust"`
}

// papierkorbErgebnis nennt, wer in den Papierkorb ging und wer mit welchem Grund blieb.
type papierkorbErgebnis struct {
	ImPapierkorb []string           `json:"im_papierkorb"`
	Geblieben    []gebliebenerLeser `json:"geblieben"`
}

// MarkierteLeserLoeschen legt die angekreuzten Leser in den Papierkorb, jeden in eigener
// Transaktion mit den Regeln von LeserLoeschen; wer nicht geht, steht mit seinem Grund in der
// Antwort. Mit "verlust" gehen auch Ehemalige mit Büchern oder Geräten, die dann als Verlust
// ohne Forderung gebucht werden; das verlangt zusätzlich „Leser endgültig löschen“.
func (t *Tueren) MarkierteLeserLoeschen(leserAbfragen *repository.LeserAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var eingabe leserLoeschauftrag
		if err := tuer.DekodiereRumpf(w, r, &eingabe); err != nil {
			tuer.AntworteUnlesbar(w, err)
			return
		}
		ungueltig := slices.ContainsFunc(eingabe.IDs, func(id string) bool { return !kennung.IstUUID(id) })
		if meldung := meldungZuLeserKennungen(eingabe.IDs, ungueltig); meldung != "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldung, nil)
			return
		}
		if eingabe.Verlust && !t.HatRecht(r, "manage_students_admin") {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusForbidden,
				"Bücher als Verlust ausbuchen darf nur, wer „Leser endgültig löschen“ hat", nil)
			return
		}
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, nil)
			return
		}
		eigene, err := repository.LadeLeserIDVonKonto(r.Context(), t.DB.Pool, claims.KontoID)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		auftrag := papierkorbAuftrag{
			kontoID: claims.KontoID, eigene: eigene, mitVerlust: eingabe.Verlust,
			regel: kontoregel(t.HatRecht(r, "manage_users"), claims.Rolle.IstAdmin()),
		}
		ergebnis, err := t.legeMarkierteInPapierkorb(r.Context(), leserAbfragen, auftrag, eingabe.IDs)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		tuer.AntworteJSON(w, http.StatusOK, ergebnis)
	}
}

// legeMarkierteInPapierkorb geht die Leser der Reihe nach durch. Eine Störung bricht ab; die schon
// gelöschten bleiben gelöscht, und die Liste lädt danach ohnehin neu.
func (t *Tueren) legeMarkierteInPapierkorb(ctx context.Context, leserAbfragen *repository.LeserAbfragen, auftrag papierkorbAuftrag, ids []string) (papierkorbErgebnis, error) {
	ergebnis := papierkorbErgebnis{ImPapierkorb: []string{}, Geblieben: []gebliebenerLeser{}}
	// Eine Meldung für alle, auch nach einer Störung: Wer schon im Papierkorb liegt, hat sein
	// Abholfach geräumt, und der Nächste in der Warteschlange ist nachgerückt.
	defer func() {
		if len(ergebnis.ImPapierkorb) > 0 {
			t.MeldeAusleihAenderung("")
		}
	}()
	for _, id := range ids {
		err := t.legeInPapierkorb(ctx, leserAbfragen, auftrag, id)
		if err == nil {
			ergebnis.ImPapierkorb = append(ergebnis.ImPapierkorb, id)
			continue
		}
		grund := grundGeblieben(err)
		if grund == "" {
			return ergebnis, fmt.Errorf("markierte leser löschen nach %d von %d: %w", len(ergebnis.ImPapierkorb), len(ids), err)
		}
		ergebnis.Geblieben = append(ergebnis.Geblieben, gebliebenerLeser{ID: id, Grund: grund})
	}
	return ergebnis, nil
}

// meldungZuLeserKennungen liefert die Meldung zu den Kennungen eines Auftrags, wenn sie nicht
// taugen, sonst "". Ob eine keine UUID ist, prüft die Tür selbst und gibt es mit; eine Kennung
// zweimal zählte im Ergebnis doppelt.
func meldungZuLeserKennungen(ids []string, ungueltig bool) string {
	switch {
	case len(ids) == 0:
		return "Keine Leser ausgewählt"
	case len(ids) > maxLeserJeLoeschen:
		return fmt.Sprintf("Höchstens %d Leser auf einmal", maxLeserJeLoeschen)
	case ungueltig || len(slices.Compact(slices.Sorted(slices.Values(ids)))) != len(ids):
		return "Eine der Kennungen ist ungültig"
	}
	return ""
}
