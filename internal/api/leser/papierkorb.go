package leser

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Papierkorb liefert die Leser im Papierkorb, die jüngsten Löschungen zuerst, höchstens 1000.
func (t *Tueren) Papierkorb() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// LIMIT gegen unbegrenztes Wachstum: Leser im Papierkorb sammeln sich an
		// (die 180-Tage-Anonymisierung leert die Zeile, entfernt sie aber nicht). Der
		// Papierkorb ist zum Wiederherstellen der jüngsten Löschungen da; 1000 ist weit
		// über dem realistischen Bestand einer manuell befüllten Papierkorb-Ansicht. Die
		// Antwort nennt die Grenze, damit die Ansicht eine gekappte Liste als solche zeigt.
		const papierkorbGrenze = 1000
		zeilen, err := repository.LadePapierkorb(ctx, t.DB.Pool, papierkorbGrenze)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		// anonymized_at reist mit: Nach der Anonymisierung weist LeserWiederherstellen das
		// Wiederherstellen mit 409 ab, und ohne das Feld böte die Oberfläche einen Knopf an,
		// der nur scheitern kann.
		leser := make([]map[string]any, 0, len(zeilen))
		for _, z := range zeilen {
			leser = append(leser, map[string]any{
				"id":             z.ID,
				"barcode_id":     z.Barcode,
				"vorname":        z.Vorname,
				"nachname":       z.Nachname,
				"klasse":         z.Klasse,
				"art":            z.Art,
				"abgaenger_jahr": z.AbgaengerJahr,
				"ist_gesperrt":   z.Gesperrt,
				"deleted_at":     z.GeloeschtAm,
				"anonymized_at":  z.AnonymisiertAm,
			})
		}

		tuer.AntworteListe(w, leser, papierkorbGrenze)
	}
}

// Die zwei Gründe, aus denen ein Leser nicht in den Papierkorb geht; die Vorprüfung und die Prüfung
// in der Transaktion nennen sie gleich.
const (
	meldungLoeschenOffeneAusleihen   = "Der Leser hat noch entliehene Exemplare und lässt sich deshalb nicht löschen"
	meldungLoeschenOffeneForderungen = "Der Leser hat noch unbezahlte Forderungen und lässt sich deshalb nicht löschen"
)

// pruefeLeserLoeschbar prüft, ob ein Schüler gelöscht werden darf. Rückgabe
// (0, nil) bedeutet löschbar; andernfalls der passende HTTP-Status samt Fehler.
func (t *Tueren) pruefeLeserLoeschbar(ctx context.Context, id string) (int, error) {
	// `leser` statt der Sicht `schueler`: Die zeigt nur Schüler, und ein Kollege kam hier
	// als „nicht gefunden" zurück, bevor auch nur eine Regel geprüft war.
	leserVorhanden, err := repository.IstLeserVorhanden(ctx, t.DB.Pool, id)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if !leserVorhanden {
		return http.StatusNotFound, apierrors.NotFound(meldungLeserNichtGefunden, nil)
	}

	hatOffeneAusleihen, err := repository.HatLeserOffeneAusleihen(ctx, t.DB.Pool, id)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if hatOffeneAusleihen {
		return http.StatusBadRequest, apierrors.BadRequest(meldungLoeschenOffeneAusleihen, nil)
	}

	hatOffeneSchaeden, err := repository.HatLeserUnbezahlteForderungen(ctx, t.DB.Pool, id)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if hatOffeneSchaeden {
		return http.StatusBadRequest, apierrors.BadRequest(meldungLoeschenOffeneForderungen, nil)
	}

	return 0, nil
}

// Einwände der Kontoregel gegen das Löschen; den Satz setzt antworteLoeschenAbgelehnt.
var (
	errZugangOhneKontenrecht = errors.New("zugang ohne das recht für konten")
	errKontoEinesAdmins      = errors.New("konto eines administrators")
)

// kontoregel hält beim Löschen die Regeln der Benutzerverwaltung (internal/api/benutzer/admin_schutz.go):
// Mit der Leserzeile eines Kollegen fällt sein Konto, und einen Zugang löscht nur, wer Konten
// verwaltet, den eines Administrators nur ein Administrator. Die Rechte stehen vor der
// Transaktion fest; entschieden wird darin, an den Konten, die fallen (LegeLeserInPapierkorb).
// Das Markieren als ehemalig und das Zusammenführen halten dieselbe Regel (setzeEhemalig,
// LeserZusammenfuehren).
func kontoregel(darfKonten, istAdmin bool) func(repository.KontoDerLeserzeile) error {
	return func(konto repository.KontoDerLeserzeile) error {
		switch {
		case !repository.IstZugangskonto(konto.Email, konto.LDAPKennung):
			return nil
		case !darfKonten:
			return errZugangOhneKontenrecht
		case auth.Rolle(konto.Rolle).IstAdmin() && !istAdmin:
			return errKontoEinesAdmins
		}
		return nil
	}
}

// antworteLoeschenAbgelehnt übersetzt das Scheitern des Papierkorbs: ein Einwand der Kontoregel
// mit seinem Satz, ein Leser, den es nicht mehr gibt, als 404, alles andere als Störung.
func antworteLoeschenAbgelehnt(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrLeserNichtGefunden) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungLeserNichtGefunden, nil)
		return
	}
	// Die Transaktion prüft unter der Sperre der Leserzeile noch einmal; dazwischen kann an der
	// Theke eine Ausleihe entstanden sein.
	var blockiert *repository.LoeschenBlockiertFehler
	if errors.As(err, &blockiert) {
		meldung := meldungLoeschenOffeneForderungen
		if blockiert.OffeneAusleihen > 0 {
			meldung = meldungLoeschenOffeneAusleihen
		}
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldung, err)
		return
	}
	if errors.Is(err, errZugangOhneKontenrecht) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusForbidden,
			"Diese Person hat einen Zugang zu „Mein Portal“. Löschen kann sie nur, wer „Benutzer & Rechte verwalten“ darf.", err)
		return
	}
	if errors.Is(err, errKontoEinesAdmins) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusForbidden, "Das Konto eines Administrators löscht nur ein Administrator", err)
		return
	}
	apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
}

// LeserLoeschen legt einen Leser in den Papierkorb, wenn er keine offenen Ausleihen und keine
// offenen Schäden hat, und schreibt den Vorgang ins Protokoll.
func (t *Tueren) LeserLoeschen(leserAbfragen *repository.LeserAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, nil)
			return
		}

		id := r.PathValue("id")
		if id == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungLeserKennungFehlt, nil)
			return
		}

		ctx := r.Context()

		// Niemand löscht seine eigene Leserzeile. Beim Kollegium fiele damit auch das
		// eigene Konto (LegeLeserInPapierkorb) — der Löschende spielte sich mitten im Vorgang
		// selbst aus der Anmeldung. Die Benutzerverwaltung hält dieselbe Regel für Konten
		// (benutzer.Tueren.KontoLoeschen, „eigenes Konto kann nicht gelöscht werden").
		eigene, err := repository.LadeLeserIDVonKonto(ctx, t.DB.Pool, claims.KontoID)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		if eigene != "" && eigene == id {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusForbidden,
				"Der eigene Eintrag lässt sich nicht löschen. Mit ihm fiele der eigene Zugang.", nil)
			return
		}

		if status, err := t.pruefeLeserLoeschbar(ctx, id); err != nil {
			apierrors.AntworteFehler(w, status, err)
			return
		}

		// In den Papierkorb, in einer Transaktion mit dem Eintrag im Protokoll und mit der
		// Kontoregel für das Konto, das dabei fällt; derselbe Weg wie für die angekreuzten Leser.
		auftrag := papierkorbAuftrag{
			kontoID: claims.KontoID, eigene: eigene,
			regel: kontoregel(t.HatRecht(r, "manage_users"), claims.Rolle.IstAdmin()),
		}
		if err := t.legeInPapierkorb(ctx, leserAbfragen, auftrag, id); err != nil {
			antworteLoeschenAbgelehnt(w, err)
			return
		}
		// Er liegt im Papierkorb, sein Abholfach ist geräumt, und der Nächste in der Warteschlange rückt nach.
		t.MeldeAusleihAenderung("")

		tuer.AntworteJSON(w, http.StatusOK, map[string]any{
			"status": "success",
		})
	}
}

// antworteNichtWiederhergestellt erklärt ein Wiederherstellen, das keine Zeile traf: Der Leser
// ist anonymisiert oder liegt nicht im Papierkorb. Die Frage wählt nur die Meldung, geschrieben
// ist nichts.
func (t *Tueren) antworteNichtWiederhergestellt(ctx context.Context, w http.ResponseWriter, id string) {
	anonymisiert, err := repository.IstPapierkorbLeserAnonymisiert(ctx, t.DB.Pool, id)
	switch {
	case err == nil && anonymisiert:
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, "Dieser Datensatz ist bereits anonymisiert (DSGVO) und lässt sich nicht wiederherstellen", nil)
	case err == nil || errors.Is(err, pgx.ErrNoRows):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Schüler nicht im Papierkorb gefunden", nil)
	default:
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
	}
}

// LeserWiederherstellen holt einen Leser aus dem Papierkorb zurück.
func (t *Tueren) LeserWiederherstellen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungLeserKennungFehlt, nil)
			return
		}

		ctx := r.Context()

		// Wiederherstellen: deleted_at zurücknehmen und die Lösch-Sperre aufheben.
		// LegeLeserInPapierkorb setzt ist_gesperrt=true mit block_reason='Systematisch gelöscht';
		// ohne das Aufheben bliebe der wiederhergestellte Schüler dauerhaft gesperrt
		// (Zombie-Sperre) und könnte nichts ausleihen. Eine Sperre aus anderem Grund bleibt
		// bestehen. Eine anonymisierte Zeile holt StelleLeserWiederHer nicht zurück, die Bedingung
		// steht in der Anweisung: Sie ist ein Pseudonym ohne Namen und landete als gesperrter
		// „Anonym" in der aktiven Liste.
		wiederhergestellt, err := repository.StelleLeserWiederHer(ctx, t.DB.Pool, id)
		if err != nil {
			// Drei Teilindizes gelten nur für aktive Zeilen: Namensindex (Migration 108,
			// in der Normalform suchnorm), LUSD-ID und Ausweis-Barcode. Solange die Zeile
			// im Papierkorb liegt, ist ihr Platz frei — ein Import oder eine Handanlage
			// kann ihn besetzen. Dann ist das Wiederherstellen keine Störung, sondern
			// eine Lage, die jemand auflösen muss: 409 mit dem Grund und dem Weg heraus.
			if meldung, ok := wiederherstellungsKollision(err); ok {
				apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldung, err)
				return
			}
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		if wiederhergestellt == 0 {
			t.antworteNichtWiederhergestellt(ctx, w, id)
			return
		}

		t.ProtokolliereVerwaltung(ctx, "RESTORE_STUDENT", map[string]any{"schueler_id": id})

		tuer.AntworteJSON(w, http.StatusOK, map[string]any{
			"status":  "success",
			"message": "Schüler wiederhergestellt",
		})
	}
}

// wiederherstellungsKollision übersetzt die Eindeutigkeits-Verletzung beim Wiederherstellen
// in einen Satz, mit dem die Bibliothek etwas anfangen kann. Ohne ihn stünde dort „Ein Eintrag
// mit denselben Angaben besteht bereits", eine Sackgasse, die weder den Zwilling noch den Weg
// heraus nennt.
//
// Jeder der drei Indizes ist ein Teilindex auf deleted_at IS NULL; sie greifen also genau
// in dem Moment, in dem die Zeile wieder aktiv würde.
func wiederherstellungsKollision(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return "", false
	}
	switch pgErr.ConstraintName {
	case "unique_schueler_name_gebdatum":
		return "Wiederherstellen nicht möglich: Ein aktiver Datensatz trägt bereits denselben Namen und dasselbe Geburtsdatum. Beide in der Leserakte über „Doppelter Datensatz?“ zusammenführen, statt zwei Zeilen für denselben Menschen zu führen.", true
	case "uniq_schueler_barcode_active":
		return "Wiederherstellen nicht möglich: Ein aktiver Datensatz trägt bereits dieselbe Ausweisnummer. Erst die Ausweisnummer des aktiven Datensatzes ändern.", true
	case "uniq_ausweis_ueber_personen":
		return "Wiederherstellen nicht möglich: Eine Lehrkraft trägt inzwischen dieselbe Ausweisnummer. Erst einer der beiden Personen eine andere Nummer geben.", true
	case "uniq_schueler_lusd_id_active":
		return "Wiederherstellen nicht möglich: Ein aktiver Datensatz trägt bereits dieselbe LUSD-ID. Beide in der Leserakte über „Doppelter Datensatz?“ zusammenführen.", true
	case repository.ConstraintNummerUeberBuchUndAusweis:
		return "Wiederherstellen nicht möglich: Die Ausweisnummer ist inzwischen der Barcode eines Buchs. Erst dem Buch eine andere Nummer geben.", true
	}
	return "", false
}

// LeserEndgueltigLoeschen entfernt einen Leser, der im Papierkorb liegt, endgültig
// (repository.LoescheLeserEndgueltig); offene Ausleihen und unbezahlte Forderungen
// verhindern es.
func (t *Tueren) LeserEndgueltigLoeschen(leserAbfragen *repository.LeserAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungLeserKennungFehlt, nil)
			return
		}

		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, nil)
			return
		}

		ctx := r.Context()
		if err := leserAbfragen.LoescheLeserEndgueltig(ctx, id, claims.KontoID); err != nil {
			// Blockade (offene Ausleihen / unbezahlte Schäden / nicht im Papierkorb) ist ein
			// Konflikt, alles andere nicht: Bekäme jeder Fehler die 409, auch ein
			// Verbindungsabbruch, suchte die Bibliothek einen offenen Vorgang, den es nicht gibt,
			// und der echte Fehler bliebe verdeckt.
			//
			// Die Form (verschachtelte ifs statt eines switch, „nicht gefunden" zuerst) ist die
			// im Haus übliche und keine Geschmacksfrage: Der Fehler-Kollaps-Detektor liest die
			// if-Bedingung und die erste Anweisung des Rumpfs; einen switch darunter sieht er nicht.
			if errors.Is(err, repository.ErrLeserNichtGefunden) {
				apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungLeserNichtGefunden, err)
				return
			}
			var blockiert *repository.LoeschenBlockiertFehler
			if errors.As(err, &blockiert) {
				apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, loeschenBlockiertMeldung(blockiert), err)
				return
			}
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		t.ProtokolliereVerwaltung(ctx, "PURGE_STUDENT", map[string]any{"schueler_id": id})
		// Mit dem Leser gehen seine Vormerkungen, und der Nächste rückt nach (LoescheVormerkungenUndRueckeNach).
		t.MeldeAusleihAenderung("")

		tuer.AntworteJSON(w, http.StatusOK, map[string]any{
			"status":  "success",
			"message": "Schüler endgültig gelöscht",
		})
	}
}

// loeschenBlockiertMeldung nennt, was dem endgültigen Löschen im Weg steht, bei Ausleihen und
// Forderungen mit ihrer Zahl.
func loeschenBlockiertMeldung(e *repository.LoeschenBlockiertFehler) string {
	switch {
	case e.NichtImPapierkorb:
		return "Endgültiges Löschen blockiert: Der Datensatz liegt nicht im Papierkorb. Erst löschen, dann endgültig entfernen."
	case e.OffeneAusleihen == 1:
		return "Endgültiges Löschen blockiert: 1 offene Ausleihe"
	case e.OffeneAusleihen > 1:
		return fmt.Sprintf("Endgültiges Löschen blockiert: %d offene Ausleihen", e.OffeneAusleihen)
	case e.UnbezahlteSchadensfaelle == 1:
		return "Endgültiges Löschen blockiert: 1 unbezahlter Schadensfall"
	}
	return fmt.Sprintf("Endgültiges Löschen blockiert: %d unbezahlte Schadensfälle", e.UnbezahlteSchadensfaelle)
}
