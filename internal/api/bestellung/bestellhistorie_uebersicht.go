package bestellung

import (
	"context"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// bestellhistorieUebersicht sind die Kennzahlen im Kopf der Bestellhistorie.
//
// Sie haben einen eigenen Endpunkt, weil die Liste gedeckelt ist (siehe
// bestellhistorieVorgabeGrenze). Würde die Oberfläche ihre Summen aus den geladenen
// Zeilen rechnen, stünde nach dem Deckeln eine zu kleine Zahl im Kopf — und zwar eine,
// die aussieht wie eine Gesamtsumme. Eine falsche Zahl ist schlimmer als keine.
//
// Betrag und Exemplare gelten im laufenden Kalenderjahr: Das Geld der Töpfe gilt je
// Haushaltsjahr, und das ist das Kalenderjahr (§ 2 Abs. 2 Hessische Landeshaushaltsordnung).
// Gesamt zählt alle Bestellungen, weil die Oberfläche daran erkennt, dass die Liste gekürzt ist;
// eine Bestellung, die auf ihre Bestätigung wartet, zählt auch über den Jahreswechsel.
type bestellhistorieUebersicht struct {
	Gesamt               int         `json:"gesamt"`
	Jahr                 int         `json:"jahr"`
	BetragImJahr         betrag.Cent `json:"betrag_im_jahr"`
	ExemplareImJahr      int         `json:"exemplare_im_jahr"`
	OffeneBestaetigungen int         `json:"offene_bestaetigungen"`
	// MailsGescheitert sind die Bestellungen, die der Händler nie bekommen hat.
	MailsGescheitert int `json:"mails_gescheitert"`
	// NachMittel teilt dieselben Zahlen auf die Töpfe auf (Migration 109): Lernmittel
	// aus Landesmitteln, Schülerbücherei aus Mitteln des Schulträgers, dazu die
	// Alt-Bestellungen ohne eindeutige Zuordnung. Immer alle drei Einträge, auch mit
	// Null — eine fehlende Zeile läse sich wie „nichts bestellt", und die Aufteilung
	// muss zusammen wieder die Gesamtzahl darüber ergeben.
	NachMittel []bestellhistorieTopf `json:"nach_mittel"`
}

// bestellhistorieTopf sind die Kennzahlen eines Topfes, mit denselben Zeiträumen wie darüber.
type bestellhistorieTopf struct {
	// Mittel ist der Wert der Spalte; leer = ohne Zuordnung.
	Mittel string `json:"mittel"`
	Gesamt int    `json:"gesamt"`
	// AnzahlImJahr entscheidet, ob der Topf im Kopf eine Zeile bekommt.
	AnzahlImJahr    int         `json:"anzahl_im_jahr"`
	BetragImJahr    betrag.Cent `json:"betrag_im_jahr"`
	ExemplareImJahr int         `json:"exemplare_im_jahr"`
}

// BestellhistorieUebersicht liefert die Kennzahlen im Kopf der Bestellhistorie.
func (t *Tueren) BestellhistorieUebersicht() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		jahr := schulzeit.Jetzt().Year()
		k, err := repository.LadeBestellKennzahlen(r.Context(), t.DB.Pool, jahr)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		u := bestellhistorieUebersicht{
			Gesamt: k.Gesamt, Jahr: jahr, BetragImJahr: k.BetragImJahr, ExemplareImJahr: k.ExemplareImJahr,
			OffeneBestaetigungen: k.OffeneBestaetigungen, MailsGescheitert: k.MailsGescheitert,
		}

		u.NachMittel, err = t.kennzahlenJeTopf(r.Context(), jahr)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		tuer.AntworteJSON(w, http.StatusOK, u)
	}
}

// kennzahlenJeTopf teilt die Kennzahlen auf die Töpfe auf — in der Reihenfolge, in der
// sie überall stehen (Warenkorb, Bericht, Chips): Lernmittel zuerst, dann die
// Schülerbücherei, zuletzt die Alt-Bestellungen ohne Zuordnung.
//
// Eine eigene Abfrage statt eines zweiten Aggregats in der ersten: Die Gesamtzahlen
// darüber sollen nicht davon abhängen, dass die Gruppierung gelingt.
func (t *Tueren) kennzahlenJeTopf(ctx context.Context, jahr int) ([]bestellhistorieTopf, error) {
	gezaehlt, err := repository.LadeBestellKennzahlenJeTopf(ctx, t.DB.Pool, jahr)
	if err != nil {
		return nil, err
	}

	aus := make([]bestellhistorieTopf, 0, len(mitteltopf.Reihenfolge()))
	for _, topf := range mitteltopf.Reihenfolge() {
		if zahlen, ok := gezaehlt[topf]; ok {
			aus = append(aus, bestellhistorieTopf(zahlen))
			continue
		}
		aus = append(aus, bestellhistorieTopf{Mittel: topf})
	}
	return aus, nil
}
