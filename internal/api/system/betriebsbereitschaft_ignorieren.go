package system

// Ein Punkt der Betriebsbereitschaft, den die Schule kennt und so lassen will: Er bleibt auf der
// Seite stehen, löst aber keine Alarm-Mail mehr aus. Die Regel steht in
// internal/bereitschaft/ignoriert.go.

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/bereitschaft"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// ignorierteSchluessel ist der Eintrag in system_einstellungen mit den ignorierten Bereichen
// (bereitschaft.Ignorierte).
const ignorierteSchluessel = "bereitschaft_ignoriert"

// betriebsbereitschaftIgnorierenAnfrage nennt den Bereich und die Stufe, die auf der Seite stand:
// Ignoriert wird, was der Mensch gesehen hat, nicht was inzwischen daraus geworden ist.
type betriebsbereitschaftIgnorierenAnfrage struct {
	Bereich   string `json:"bereich" validate:"required"`
	Stufe     string `json:"stufe" validate:"required,oneof=warnung kritisch"`
	Ignoriert bool   `json:"ignoriert"`
}

type betriebsbereitschaftIgnorierenAntwort struct {
	IgnoriertSeit *time.Time `json:"ignoriert_seit"` // null: Der Bereich zählt wieder als offen
}

// BetriebsbereitschaftIgnorieren lässt einen Bereich der Betriebsbereitschaft keinen Alarm mehr
// auslösen oder nimmt das zurück.
// PUT /api/admin/system/betriebsbereitschaft/ignoriert
func (t *Tueren) BetriebsbereitschaftIgnorieren(zustandAbfragen *repository.BetriebszustandAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req betriebsbereitschaftIgnorierenAnfrage
		if !tuer.LeseAnfrageStreng(w, r, &req) {
			return
		}
		if !bereitschaft.IstBereich(req.Bereich) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Diesen Punkt hat die Betriebsbereitschaft nicht", nil)
			return
		}
		ctx := r.Context()
		var antwort betriebsbereitschaftIgnorierenAntwort
		aktion := "BEREITSCHAFT_NICHT_MEHR_IGNORIERT"
		var err error
		if req.Ignoriert {
			aktion = "BEREITSCHAFT_IGNORIERT"
			seit := schulzeit.Jetzt().Truncate(time.Second)
			antwort.IgnoriertSeit = &seit
			err = schreibeIgnorierung(ctx, zustandAbfragen, req.Bereich, bereitschaft.Ignorierung{Seit: seit, Stufe: req.Stufe})
		} else {
			err = zustandAbfragen.LoescheEinstellungsfeld(ctx, ignorierteSchluessel, req.Bereich)
		}
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		t.ProtokolliereVerwaltung(ctx, aktion, map[string]any{"bereich": req.Bereich, "stufe": req.Stufe})
		tuer.AntworteJSON(w, http.StatusOK, antwort)
	}
}

func schreibeIgnorierung(ctx context.Context, zustand *repository.BetriebszustandAbfragen, bereich string, ignorierung bereitschaft.Ignorierung) error {
	wert, err := json.Marshal(ignorierung)
	if err != nil {
		return err
	}
	return zustand.SetzeEinstellungsfeld(ctx, ignorierteSchluessel, bereich, string(wert))
}

// ladeIgnorierte liest die ignorierten Bereiche. Ist der Eintrag nicht lesbar, gilt keiner als
// ignoriert: lieber eine Mail zu viel als ein verschluckter Alarm.
func ladeIgnorierte(ctx context.Context, zustand *repository.BetriebszustandAbfragen) bereitschaft.Ignorierte {
	var ignorierte bereitschaft.Ignorierte
	roh, err := zustand.LadeEinstellungswert(ctx, ignorierteSchluessel)
	if err == nil {
		err = json.Unmarshal([]byte(roh), &ignorierte)
	}
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("Betriebsbereitschaft: ignorierte Punkte nicht lesbar, alle zählen als offen", "fehler", err)
		}
		return nil
	}
	return ignorierte
}

// beendeErledigte nimmt das Ignorieren von den Bereichen, die in Ordnung sind
// (bereitschaft.Ignorierte.Erledigte). Scheitert es, holt der nächste Lauf es nach.
func beendeErledigte(ctx context.Context, zustand *repository.BetriebszustandAbfragen, ignorierte bereitschaft.Ignorierte, befunde []bereitschaft.Befund) {
	for _, bereich := range ignorierte.Erledigte(befunde) {
		if err := zustand.LoescheEinstellungsfeld(ctx, ignorierteSchluessel, bereich); err != nil {
			slog.Warn("Betriebsbereitschaft: das Ignorieren eines behobenen Punkts endet erst beim nächsten Lauf",
				"bereich", bereich, "fehler", err)
			continue
		}
		slog.Info("Betriebsbereitschaft: ein ignorierter Punkt ist in Ordnung, das Ignorieren endet", "bereich", bereich)
	}
}
