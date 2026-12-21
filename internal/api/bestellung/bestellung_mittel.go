package bestellung

import (
	"errors"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Der Rückweg für den Topf einer Bestellung.
//
// Ohne diese Tür ließe sich eine Bestellung im falschen Topf nicht korrigieren: Der Topf wird
// beim Auslösen geschrieben. Für die Berichte, die nach Topf rechnen, stünde sie dauerhaft im
// falschen Block, und Alt-Bestellungen „ohne Zuordnung" (Migration 109, Backfill nur bei
// eindeutigen Fällen) blieben es für immer.
//
// Mit dem Topf wechseln Kundennummer und Nachlass des Lieferanten für diesen Topf, und Summe und
// Einkaufspreise werden neu gerechnet; eine Bestellung von vor dem Nachlass behält ihre Beträge.
// Die Mail, die schon beim Händler ist, bleibt, wie sie war. Deshalb ist der Grund Pflicht, und
// der Eingriff steht im Protokoll der Verwaltung mit von/nach.

// mittelKorrigierenAnfrage ist die Eingabe für BestellungMittelKorrigieren.
type mittelKorrigierenAnfrage struct {
	Mittel string `json:"mittel"`
	Grund  string `json:"grund"`
	// HaendlerInformieren schickt dem Händler eine kurze Mail mit neuem Topf, Nachlass und
	// Kundennummer, dazu die neuen Etiketten, wenn sich der Aufdruck ändert; nur für eine
	// Bestellung, die per Mail bei ihm ist.
	HaendlerInformieren bool `json:"haendler_informieren"`
}

// aktionBestellungMittelKorrigiert ist die Aktion im Protokoll der Verwaltung.
const aktionBestellungMittelKorrigiert = "BESTELLUNG_MITTEL_KORRIGIERT"

// BestellungMittelKorrigieren setzt den Topf einer bestehenden Bestellung neu.
func (t *Tueren) BestellungMittelKorrigieren() http.HandlerFunc {
	return t.korrigiereBestellungMittel
}

// korrigiereBestellungMittel steht wie trageBestaetigungNach auf der obersten Ebene —
// eine Closure zählt für die Komplexitätsmessung als eigene Ebene.
func (t *Tueren) korrigiereBestellungMittel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung der Bestellung fehlt", nil)
		return
	}

	var req mittelKorrigierenAnfrage
	if !tuer.LeseAnfrage(w, r, &req) {
		return
	}
	if !mitteltopf.IstGueltig(req.Mittel) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, mitteltopf.MeldungUngueltig, nil)
		return
	}
	grund := strings.TrimSpace(req.Grund)
	if grund == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Bitte einen Grund für die Korrektur angeben", nil)
		return
	}

	var mail topfmail
	if req.HaendlerInformieren {
		var ok bool
		if mail, ok = t.ladeTopfmail(w, r, id); !ok {
			return
		}
	}

	k, err := repository.KorrigiereBestellungMittel(r.Context(), t.DB.Pool, id, req.Mittel)
	if errors.Is(err, pgx.ErrNoRows) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Bestellung nicht gefunden", nil)
		return
	}
	if errors.Is(err, repository.ErrBestellsummeZuHoch) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungSummeZuHoch, nil)
		return
	}
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}

	von := ""
	if k.Vorher != nil {
		von = *k.Vorher
	}
	geaendert := von != req.Mittel
	informiert := false
	if geaendert && req.HaendlerInformieren {
		informiert = t.informiereHaendler(r.Context(), id, mail, k, req.Mittel, von)
	}
	if geaendert {
		t.ProtokolliereVerwaltung(r.Context(), aktionBestellungMittelKorrigiert, map[string]any{
			"bestellung_id": id, "von": von, "nach": req.Mittel, "grund": grund,
			"kundennummer_von": k.KundennummerVorher, "kundennummer_nach": k.Kundennummer,
			"nachlass_von": k.NachlassVorher, "nachlass_nach": k.Nachlass, "haendler_informiert": informiert,
		})
		t.MeldeBestellstand()
	}

	tuer.AntworteJSON(w, http.StatusOK, map[string]any{
		"id":                  id,
		"mittel":              req.Mittel,
		"von":                 von,
		"geaendert":           geaendert,
		"kundennummer":        k.Kundennummer,
		"nachlass":            k.Nachlass,
		"haendler_informiert": informiert,
	})
}
