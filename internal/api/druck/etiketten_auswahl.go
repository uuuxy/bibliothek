package druck

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// exemplarNummerMuster ist eine Exemplarnummer mit Vorsatz wie B-00100 oder ohne wie eine
// Mediennummer aus der bisherigen Bibliothekssoftware. Mehr als zwölf Ziffern hat nur der Strichcode eines Etiketts aus der bisherigen Bibliothekssoftware;
// ihn rechnet service.ExemplarKandidaten auf die Nummer zurück.
var exemplarNummerMuster = regexp.MustCompile(`^([A-Z]+-)?([0-9]{1,12})$`)

// EtikettenAuswahl liefert die Exemplare für einen Druck über ein ganzes Fach (?fach=) oder einen
// Bereich von Exemplarnummern (?von=&bis=), höchstens so viele, wie ein Druckauftrag fasst
// (MaxBuchEtiketten). Die Zeilen tragen die Namen der Nachdruck-Liste, damit die Oberfläche sie
// unverändert in den Druckauftrag legt.
func (t *Tueren) EtikettenAuswahl() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		zeilen, err := t.ladeAuswahl(r)
		if err != nil {
			return err
		}
		if len(zeilen) > MaxBuchEtiketten {
			return apierrors.BadRequest(fmt.Sprintf(
				"Mehr als %d Exemplare auf einmal. Bitte einen kleineren Nummernbereich wählen.", MaxBuchEtiketten), nil)
		}
		liste := make([]ExemplarOhneEtikett, 0, len(zeilen))
		for _, z := range zeilen {
			liste = append(liste, ExemplarOhneEtikett(z))
		}
		tuer.AntworteJSON(w, http.StatusOK, liste)
		return nil
	})
}

// ladeAuswahl lädt eine Zeile mehr, als ein Druckauftrag fasst: So erkennt die Tür, dass die Wahl
// zu groß ist, ohne sie zu zählen.
func (t *Tueren) ladeAuswahl(r *http.Request) ([]repository.EtikettExemplar, error) {
	q := r.URL.Query()
	var zeilen []repository.EtikettExemplar
	var err error
	if fach := strings.TrimSpace(q.Get("fach")); fach != "" {
		zeilen, err = repository.LadeEtikettenDesFachs(r.Context(), t.DB.Pool, fach, MaxBuchEtiketten+1)
	} else {
		bereich, fehler := leseNummernBereich(q.Get("von"), q.Get("bis"))
		if fehler != nil {
			return nil, fehler
		}
		zeilen, err = t.ladeBereich(r.Context(), bereich)
	}
	if errors.Is(err, repository.ErrZeileUnlesbar) {
		return nil, apierrors.Internal("Fehler beim Lesen der Exemplare für den Druck", err)
	}
	if err != nil {
		return nil, apierrors.Internal("Fehler beim Laden der Exemplare für den Druck", err)
	}
	return zeilen, nil
}

// ladeBereich lädt die Exemplare im Bereich. Ein übernommenes Exemplar trägt als Nummer den
// Strichcode seines alten Etiketts, im Bereich zählt die Nummer, die darauf gedruckt ist. Sie rechnet
// dieselbe Funktion zurück wie eine gescannte Grenze, so liegen das erste und das letzte gescannte
// Buch immer im Bereich. Diese Etiketten tragen keinen Vorsatz.
func (t *Tueren) ladeBereich(ctx context.Context, bereich repository.ExemplarNummernBereich) ([]repository.EtikettExemplar, error) {
	if bereich.Vorsatz == "" {
		strichcodes, err := repository.LadeAltsoftwareEtikettenImBestand(ctx, t.DB.Pool)
		if err != nil {
			return nil, err
		}
		bereich.Aufgedruckt = map[string]int64{}
		for _, strichcode := range strichcodes {
			nummer, ok := service.DekodiereAltsoftwareEtikett(strichcode)
			if !ok {
				continue
			}
			if zahl, fehler := strconv.ParseInt(nummer, 10, 64); fehler == nil && zahl >= bereich.Von && zahl <= bereich.Bis {
				bereich.Aufgedruckt[strichcode] = zahl
			}
		}
	}
	return repository.LadeEtikettenImBereich(ctx, t.DB.Pool, bereich, MaxBuchEtiketten+1)
}

// leseNummernBereich liest die erste und die letzte Nummer, beide von derselben Art. Steht die
// größere vorn, tauscht es sie: Gemeint ist derselbe Bereich.
func leseNummernBereich(von, bis string) (repository.ExemplarNummernBereich, error) {
	von, bis = strings.TrimSpace(von), strings.TrimSpace(bis)
	if von == "" || bis == "" {
		return repository.ExemplarNummernBereich{}, apierrors.BadRequest(
			"Bitte ein Fach oder die erste und die letzte Nummer angeben", nil)
	}
	vorsatz, erste, ok := leseExemplarNummer(von)
	if !ok {
		return repository.ExemplarNummernBereich{}, apierrors.BadRequest(fmt.Sprintf("„%s“ ist keine Exemplarnummer", von), nil)
	}
	vorsatzBis, letzte, ok := leseExemplarNummer(bis)
	if !ok {
		return repository.ExemplarNummernBereich{}, apierrors.BadRequest(fmt.Sprintf("„%s“ ist keine Exemplarnummer", bis), nil)
	}
	if vorsatz != vorsatzBis {
		return repository.ExemplarNummernBereich{}, apierrors.BadRequest(fmt.Sprintf(
			"„%s“ und „%s“ sind Nummern verschiedener Art", von, bis), nil)
	}
	if erste > letzte {
		erste, letzte = letzte, erste
	}
	return repository.ExemplarNummernBereich{Vorsatz: vorsatz, Von: erste, Bis: letzte}, nil
}

// leseExemplarNummer liest eine Grenze, wie die Theke einen Scan liest (service.ExemplarKandidaten):
// getippt, als Strichcode eines Etiketts aus der bisherigen Bibliothekssoftware oder mit Prüfzeichen. Groß und klein zählen nicht.
func leseExemplarNummer(text string) (vorsatz string, zahl int64, ok bool) {
	for _, kandidat := range service.ExemplarKandidaten(strings.ToUpper(text)) {
		if teile := exemplarNummerMuster.FindStringSubmatch(kandidat); teile != nil {
			zahl, err := strconv.ParseInt(teile[2], 10, 64)
			return teile[1], zahl, err == nil
		}
	}
	return "", 0, false
}
