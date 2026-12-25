package mahnwesen

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/mailservice"
	"bibliothek/internal/pdf"
	"bibliothek/internal/repository"
)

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
		erg := versendeKlassenMahnungen(r.Context(), gewaehlt, schule, erzeugeMahnliste(schule), t.Post().Sende)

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
	schule pdf.SchuleInfo,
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
				pdfDaten, schuelerGesamt, medienGesamt, schule,
			), true
		},
		sendeMail,
		func(kl repository.MahnwesenKlasse, err error) {
			slog.Error("bulk-overdue: Versand an Klasse fehlgeschlagen", "klasse", kl.Klasse, "empfaenger", kl.LehrerEmail, "fehler", err)
		},
	)
}
