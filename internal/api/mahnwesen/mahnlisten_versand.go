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
	"sync/atomic"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/mailservice"
	"bibliothek/internal/repository"
)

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

// MahnlistenVersenden verschickt die Mahnliste der gewählten überfälligen Klassen
// an die jeweilige Klassenleitung — eine E-Mail pro Klasse an genau eine Adresse.
//
// Datenschutz: Die Liste geht nicht an einzelne, meist minderjährige Schüler, sondern an die
// Lehrkraft, die die Schüler informiert. Jede Lehrkraft erhält nur die eigene Klassenliste, es
// gibt also keine Offenlegung von Empfängern oder Mahnstand über Klassen hinweg (kein TO/CC
// über mehrere Betroffene). Der Massenversand steht im Protokoll (Rechenschaftspflicht,
// Art. 5 (2) DSGVO).
//
// Ausnahme override_email: Damit gehen die Listen aller gewählten Klassen an eine einzige, von
// Hand eingetippte Adresse (Vertretung, Sekretariat, Probelauf). Ein Empfänger sieht dann die
// Namen mehrerer Klassen. Deshalb bleibt es bei einer Mail je Klasse (kein Sammel-PDF, kein
// CC), und die Adresse steht namentlich im Protokoll, nicht nur als Zähler.
//
// Invariante: Der Mailversand erhöht die Mahnstufe nicht. Sie steigt nur beim Druck der
// Mahnbriefe (mahnbriefe.go), dem Verwaltungsakt; die Mail ist eine Erinnerung vor der
// Eskalation. Siehe docs/invarianten.md §1.
// POST /api/mail/send-bulk-overdue
func (t *Tueren) MahnlistenVersenden(mahnAbfragen *repository.MahnwesenAbfragen) http.HandlerFunc {
	// Ein Lauf zur Zeit, für alle Plätze: Er dauert je Klasse eine Mail lang, und ein zweiter
	// Start in dieser Zeit verschickte jede Mahnliste noch einmal.
	var laeuft atomic.Bool
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// 1. Auswahl aus dem Rumpf lesen; ohne genannte Klasse kein Lauf.
		req, ok := t.leseVersandAnfrage(w, r)
		if !ok {
			return
		}

		// 2. Ohne konfigurierten Mailserver kein Massenversand, und keiner neben einem
		//    laufenden.
		if !t.Post().IstKonfiguriert(r.Context()) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusServiceUnavailable, "Der Massenversand ist nicht möglich, weil kein SMTP-Server eingerichtet ist", nil)
			return
		}
		if !laeuft.CompareAndSwap(false, true) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, "Es läuft bereits ein Mahnlauf. Bitte warten, bis er fertig ist.", nil)
			return
		}
		defer laeuft.Store(false)

		// 3. Alle überfälligen Klassen laden (leerer Filter = alle Klassen) und die
		//    Auswahl des Aufrufers darauf anwenden.
		alle, err := mahnAbfragen.LadeUeberfaelligeNachKlasse(ctx, "")
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		gewaehlt, unbekannt := waehleKlassen(nurKlassen(alle), req.Klassen)
		schule, err := tuer.LadeSchule(r.Context(), t.DB.Pool)
		if err != nil {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusInternalServerError, tuer.MeldungEinstellungenUnlesbar, err)
			return
		}

		// 4. Optional: Empfänger auf eine einzelne Adresse umlenken.
		if req.Umleitung != "" {
			gewaehlt = lenkeKlassenUm(gewaehlt, req.Umleitung)
		}

		// 5. Absicht protokollieren, bevor die erste Mail rausgeht. Ein Eintrag erst
		//    danach hätte genau im teuersten Fall eine Lücke: Bricht der Prozess nach
		//    300 versendeten Mahnungen ab, stünde nirgends, wer den Lauf ausgelöst hat
		//    und an welche Adresse er ging.
		t.protokolliereKlassenVersand(r, "BULK_OVERDUE_MAIL", klassenVersandProtokoll{
			Phase:     "start",
			Klassen:   klassennamen(gewaehlt),
			Umleitung: req.Umleitung,
			Unbekannt: unbekannt,
		})

		// 6. Je Klasse eine eigene Mahnliste versenden.
		erg := versendeKlassenMahnungen(r.Context(), gewaehlt, erzeugeMahnliste(schule), t.Post().Sende)

		// 7. Ergebnis protokollieren.
		t.protokolliereKlassenVersand(r, "BULK_OVERDUE_MAIL", klassenVersandProtokoll{
			Phase:          "ende",
			Klassen:        klassennamen(gewaehlt),
			Umleitung:      req.Umleitung,
			Unbekannt:      unbekannt,
			Versendet:      erg.Versendet,
			Uebersprungen:  erg.Uebersprungen,
			Fehlgeschlagen: erg.Fehlgeschlagen,
			Abgebrochen:    erg.Abgebrochen,
		})

		tuer.AntworteJSON(w, http.StatusOK, klassenVersandAntwort{
			Versendet:      erg.Versendet,
			Uebersprungen:  erg.Uebersprungen,
			Fehlgeschlagen: erg.Fehlgeschlagen,
			Abgebrochen:    erg.Abgebrochen,
			Meldung:        mahnlistenMeldung(erg, req.Umleitung),
		})
	}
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

// nurKlassen lässt die Gruppe der Ehemaligen fallen. Sie ist keine Klasse: Ihre Liste geht
// an keine Klassenleitung und auch an keine von Hand genannte Adresse.
func nurKlassen(gruppen []repository.MahnwesenKlasse) []repository.MahnwesenKlasse {
	klassen := make([]repository.MahnwesenKlasse, 0, len(gruppen))
	for _, g := range gruppen {
		if !g.Ehemalige {
			klassen = append(klassen, g)
		}
	}
	return klassen
}

// waehleKlassen schneidet die geladenen Klassen auf die Auswahl zu und meldet
// zurück, welche angeforderten Klassen es gar nicht (mehr) gibt.
//
// Die Unbekannten werden nicht verschluckt, sondern auditiert: Sonst wäre ein
// Format-Versatz zwischen Oberfläche und Datenbank („5a" gegen „05A") ein dauerhaft stiller
// Nullversand: Der Lauf meldet Erfolg, und niemand bekommt Post.
func waehleKlassen(alle []repository.MahnwesenKlasse, auswahl []string) (gewaehlt []repository.MahnwesenKlasse, unbekannt []string) {
	vorhanden := make(map[string]repository.MahnwesenKlasse, len(alle))
	for _, k := range alle {
		vorhanden[k.Klasse] = k
	}

	gewaehlt = make([]repository.MahnwesenKlasse, 0, len(auswahl))
	gesehen := make(map[string]bool, len(auswahl))
	for _, name := range auswahl {
		if gesehen[name] {
			continue // doppelt gesendete Auswahl darf nicht doppelt mahnen
		}
		gesehen[name] = true

		if k, ok := vorhanden[name]; ok {
			gewaehlt = append(gewaehlt, k)
		} else {
			unbekannt = append(unbekannt, name)
		}
	}
	return gewaehlt, unbekannt
}

// lenkeKlassenUm lenkt den Empfänger aller gewählten Klassen auf eine Adresse um.
//
// Die Klassen werden kopiert, nicht verändert: Die geladenen Daten bleiben unangetastet, und
// versendeKlassenMahnungen überspringt weiter Klassen ohne Fälle, auch mit umgeleiteter
// Adresse.
func lenkeKlassenUm(klassen []repository.MahnwesenKlasse, empfaenger string) []repository.MahnwesenKlasse {
	umgelenkt := make([]repository.MahnwesenKlasse, len(klassen))
	copy(umgelenkt, klassen)
	for i := range umgelenkt {
		umgelenkt[i].LehrerEmail = empfaenger
	}
	return umgelenkt
}

// klassennamen reduziert die Klassen auf ihre Kürzel — für das Audit-Log, das den
// Umfang eines Laufs festhalten soll, nicht dessen Inhalt (Datenminimierung: keine
// Schülernamen im Log).
func klassennamen(klassen []repository.MahnwesenKlasse) []string {
	namen := make([]string, 0, len(klassen))
	for _, k := range klassen {
		namen = append(namen, k.Klasse)
	}
	return namen
}

// mahnlistenMeldung formuliert die Rückmeldung so, dass der Empfänger darin
// vorkommt. „12 versendet" allein verrät nicht, ob sie an die Klassenleitungen
// oder an die von Hand eingetippte Adresse gingen.
func mahnlistenMeldung(erg versandErgebnis, umleitung string) string {
	if erg.Versendet == 0 && erg.Uebersprungen == 0 && erg.Fehlgeschlagen == 0 {
		return "Keine der gewählten Klassen hat noch überfällige Fälle. Nichts versendet."
	}
	return alsMeldung(append([]string{fmt.Sprintf(
		"Mahnlisten von %s %s versendet, %d übersprungen: keine E-Mail hinterlegt oder keine Fälle",
		klassen(erg.Versendet), versandZiel(umleitung), erg.Uebersprungen)},
		versandAusfall(erg, "Keine Klasse wird doppelt gemahnt, weil der Mailversand die Mahnstufe nicht erhöht")...)...)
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

// versendeKlassenMahnungen erzeugt je Klasse das Mahn-PDF und mailt es an die hinterlegte
// Klassenleitung; gezählt und abgebrochen wird nach versendeJeKlasse. Klassen ohne E-Mail oder
// ohne überfällige Schüler werden übersprungen, ein gescheitertes PDF zählt als fehlgeschlagen.
//
// erzeugePDF und sendeMail kommen als Parameter (im Betrieb erzeugeMahnliste und Sende),
// damit sich das Überspringen und die Adressierung ohne echten PDF- und Mailversand prüfen
// lassen.
func versendeKlassenMahnungen(
	ctx context.Context,
	klassen []repository.MahnwesenKlasse,
	erzeugePDF func([]repository.MahnwesenKlasse) ([]byte, error),
	sendeMail func(context.Context, mailservice.Nachricht) error,
) versandErgebnis {
	return versendeJeKlasse(ctx, klassen,
		func(kl repository.MahnwesenKlasse) string { return kl.Klasse },
		func(kl repository.MahnwesenKlasse) bool { return kl.LehrerEmail == "" || len(kl.Schueler) == 0 },
		func(kl repository.MahnwesenKlasse) (mailservice.Nachricht, bool) {
			einzelKlasse := []repository.MahnwesenKlasse{kl}
			pdfDaten, err := erzeugePDF(einzelKlasse)
			if err != nil {
				slog.Error("bulk-overdue: PDF für Klasse fehlgeschlagen", "klasse", kl.Klasse, "fehler", err)
				return mailservice.Nachricht{}, false
			}
			schuelerGesamt, medienGesamt := mahnStatistik(einzelKlasse)
			return baueMahnMail(
				mahnlisteEmpfaenger{Klasse: kl.Klasse, Email: kl.LehrerEmail},
				pdfDaten, schuelerGesamt, medienGesamt,
			), true
		},
		sendeMail,
		func(kl repository.MahnwesenKlasse, err error) {
			slog.Error("bulk-overdue: Versand an Klasse fehlgeschlagen", "klasse", kl.Klasse, "empfaenger", kl.LehrerEmail, "fehler", err)
		},
	)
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
