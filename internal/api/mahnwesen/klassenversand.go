package mahnwesen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/mailservice"
)

// Was die beiden Versände an die Klassenleitungen teilen, die Mahnlisten (mahnlisten_versand.go) und
// die Kontoauszüge der Abgänger (abgaenger_mail.go): Anfrage, Schleife je Klasse, Antwort und
// Protokoll.

// klassenVersandAnfrage ist der Rumpf jedes Massenversands an Klassen (Mahnlauf, Kontoauszüge
// der Abgänger). Ein Typ für beide, damit es die gefährliche Regel darunter nur an einer Stelle
// gibt: Jede Klasse, die Post bekommt, steht in Klassen. Eine Auswahl „alle“ gibt es nicht; die
// Oberfläche schickt die angehakten Klassen.
//
// Eine fehlende oder leere Auswahl heißt „niemand". Sie als „alle" zu lesen, wäre der teuerste
// denkbare Fehlgriff des Systems: ein Klick, hunderte ungewollte Mahnungen.
type klassenVersandAnfrage struct {
	Klassen   []string `json:"klassen"`
	Umleitung string   `json:"override_email"`
}

// klassenVersandAntwort ist die Antwort von POST /api/mail/send-bulk-overdue und
// POST /api/abgaenger/mail. failed_count zählt Klassen, deren Versand fehlschlug, getrennt von
// skipped (keine Adresse, keine Fälle): Sonst sähe ein Ausfall aus wie Absicht.
type klassenVersandAntwort struct {
	Versendet      int    `json:"sent_count"`
	Uebersprungen  int    `json:"skipped_count"`
	Fehlgeschlagen int    `json:"failed_count"`
	Abgebrochen    bool   `json:"abgebrochen"`
	Meldung        string `json:"message"`
}

// leseKlassenVersandAnfrage liest die Auswahl aus dem Rumpf und weist alles zurück, was einen
// Massenversand an den falschen Empfänger schicken würde: einen fehlenden oder kaputten Rumpf,
// ein unbekanntes Feld, eine ungültige Umleitung und eine Auswahl ohne Klasse. Bei einem Fehler
// hat sie mit 400 geantwortet und liefert false.
func leseKlassenVersandAnfrage(w http.ResponseWriter, r *http.Request) (klassenVersandAnfrage, bool) {
	var req klassenVersandAnfrage
	if !tuer.LeseAnfrageStreng(w, r, &req) {
		return req, false
	}

	// Die Adresse kommt von Hand aus einem Eingabefeld. Ein Tippfehler darf hier
	// nicht in einen „erfolgreichen" Lauf ins Leere münden, deshalb dieselbe
	// Prüfung, die auch der Versand selbst anlegt (internal/mailservice/mail_sender.go).
	req.Umleitung = auth.ErgaenzeSchulDomain(strings.TrimSpace(req.Umleitung))
	if req.Umleitung != "" {
		if _, err := mail.ParseAddress(req.Umleitung); err != nil {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, fmt.Sprintf("„%s“ ist keine E-Mail-Adresse", req.Umleitung),
				errors.New("umleitung ist keine e-mail-adresse"))
			return req, false
		}
	}

	gesaeubert := make([]string, 0, len(req.Klassen))
	for _, k := range req.Klassen {
		if k = strings.TrimSpace(k); k != "" {
			gesaeubert = append(gesaeubert, k)
		}
	}
	if len(gesaeubert) == 0 {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Keine Klasse ausgewählt", nil)
		return req, false
	}
	req.Klassen = gesaeubert
	return req, true
}

// versandErgebnis trennt drei Ausgänge: versendet, übersprungen (keine Adresse, keine Fälle:
// Absicht) und fehlgeschlagen (PDF- oder Versandfehler: ein Problem). Abgebrochen: Nach einem
// Mailserver-Fehler (ErrSMTPVersand ohne ErrSMTPAbgelehnt) werden die übrigen Klassen nicht mehr
// versucht, weil jeder weitere Versuch bis zu 70 s am toten Relay hinge; sie zählen als
// fehlgeschlagen.
type versandErgebnis struct {
	Versendet, Uebersprungen, Fehlgeschlagen int
	Abgebrochen                              bool
	// NichtZugestellt nennt die Klassen, deren eigene Mail scheiterte, während der Lauf
	// weiterging. Was nach einem Abbruch nicht mehr versucht wurde, zählt nur in Fehlgeschlagen.
	NichtZugestellt []string
}

// versendeJeKlasse ist die Schleife beider Versände an die Klassenleitungen (Mahnlisten und
// Kontoauszüge der Abgänger): Als zwei Schleifen liefen Zählen und Abbrechen zweimal auseinander.
// ohneAuftrag heißt übersprungen, und das ist Absicht (keine Adresse, nichts zu senden).
// Entsteht keine Nachricht (baueNachricht liefert false) oder lehnt der Versand ab, zählt die
// Klasse als fehlgeschlagen: Als „übersprungen“ erklärt, sähe ein toter Mailserver aus wie
// Absicht, und niemand sendete nach. Ein Mailserver-Fehler (ErrSMTPVersand) bricht ab, weil jede
// weitere Klasse sonst bis zur Frist am toten Relay hinge; danach zählt jede Klasse mit Auftrag
// als fehlgeschlagen. Weist der Server nur diese eine Nachricht ab (ErrSMTPAbgelehnt), arbeitet
// er: Der Lauf geht weiter, und die Klasse steht mit ihrem Namen (name) im Ergebnis.
func versendeJeKlasse[K any](
	ctx context.Context,
	klassen []K,
	name func(K) string,
	ohneAuftrag func(K) bool,
	baueNachricht func(K) (mailservice.Nachricht, bool),
	sendeMail func(context.Context, mailservice.Nachricht) error,
	meldeVersandfehler func(K, error),
) versandErgebnis {
	var erg versandErgebnis
	for _, kl := range klassen {
		if ohneAuftrag(kl) {
			erg.Uebersprungen++
			continue
		}
		if erg.Abgebrochen {
			erg.Fehlgeschlagen++
			continue
		}
		nachricht, ok := baueNachricht(kl)
		if !ok {
			erg.Fehlgeschlagen++
			erg.NichtZugestellt = append(erg.NichtZugestellt, name(kl))
			continue
		}
		if err := sendeMail(ctx, nachricht); err != nil {
			meldeVersandfehler(kl, err)
			erg.Fehlgeschlagen++
			if errors.Is(err, mailservice.ErrSMTPVersand) && !errors.Is(err, mailservice.ErrSMTPAbgelehnt) {
				erg.Abgebrochen = true
			} else {
				erg.NichtZugestellt = append(erg.NichtZugestellt, name(kl))
			}
			continue
		}
		erg.Versendet++
	}
	return erg
}

// klassenVersandProtokoll sind die Angaben (details) im Protokoll jedes Massenversands an
// Klassen (BULK_OVERDUE_MAIL, ABGAENGER_KONTOAUSZUG_MAIL).
//
// Er beantwortet die Frage, die im Zweifel jemand von aussen stellt: Wer hat wann
// wie viele Mahnungen an wen geschickt? Die Umleitung steht deshalb im
// Klartext im Log — sie ist der Unterschied zwischen „ging an die Klassenleitungen"
// und „ging an eine von Hand eingetippte Adresse".
type klassenVersandProtokoll struct {
	// Phase trennt Absicht ("start") von Ergebnis ("ende"). Zwei Einträge je Lauf:
	// Nur so bleibt ein mittendrin abgebrochener Versand nachvollziehbar.
	Phase          string   `json:"phase"`
	Klassen        []string `json:"klassen"`
	Umleitung      string   `json:"override_email,omitempty"`
	Unbekannt      []string `json:"unbekannt,omitempty"`
	Versendet      int      `json:"sent"`
	Uebersprungen  int      `json:"skipped"`
	Fehlgeschlagen int      `json:"failed,omitempty"`
	Abgebrochen    bool     `json:"abgebrochen,omitempty"`
}

// protokolliereKlassenVersand schreibt einen Massenversand ins Protokoll (audit_logs). Die
// Aktion kommt vom Aufrufer, die Angaben sind für alle Massenversände an Klassen dieselben.
//
// Die Angaben werden mit json.Marshal erzeugt, nicht zusammengesetzt: Ein Anführungszeichen in
// der frei eingetippten Umleitung machte ein handgebautes JSON-Literal kaputt, der INSERT in die
// jsonb-Spalte scheiterte, und der Lauf verlöre still seinen Eintrag.
func (t *Tueren) protokolliereKlassenVersand(r *http.Request, aktion string, details klassenVersandProtokoll) {
	claims, ok := auth.ClaimsAusKontext(r.Context())
	if !ok {
		return
	}
	inhalt, err := json.Marshal(details)
	if err != nil {
		slog.Error("Audit-Details nicht serialisierbar", "aktion", aktion, "fehler", err)
		return
	}
	// Vom Kontext der Anfrage abgekoppelt: Der Eintrag am Ende kommt nach dem Versand, und ein
	// Lauf über viele Klassen überlebt die 15-s-fristMiddleware; mit r.Context() schlüge der
	// INSERT still fehl, und genau der Eintrag mit den Zahlen fehlte. Die Claims bleiben erhalten
	// (WithoutCancel behält die Werte).
	ctx, abbruch := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
	defer abbruch()
	t.SchreibeAdminProtokoll(ctx, claims.KontoID, aktion, string(inhalt))
}
