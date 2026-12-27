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
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// exemplarNummerMuster ist eine Exemplarnummer mit Vorsatz wie B-00100 oder ohne wie eine
// Mediennummer aus der bisherigen Bibliothekssoftware. Mehr als zwölf Ziffern hat nur der Strichcode eines Etiketts aus der bisherigen Bibliothekssoftware;
// ihn rechnet service.DekodiereAltsoftwareEtikett auf die Nummer zurück.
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
				"Mehr als %s Exemplare auf einmal. Bitte einen kleineren Nummernbereich wählen.", betrag.Ganzzahl(MaxBuchEtiketten)), nil)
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
		bereich, fehler := t.leseNummernBereich(r.Context(), q.Get("von"), q.Get("bis"))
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
func (t *Tueren) leseNummernBereich(ctx context.Context, von, bis string) (repository.ExemplarNummernBereich, error) {
	von, bis = strings.TrimSpace(von), strings.TrimSpace(bis)
	if von == "" || bis == "" {
		return repository.ExemplarNummernBereich{}, apierrors.BadRequest(
			"Bitte ein Fach oder die erste und die letzte Nummer angeben", nil)
	}
	vorsatz, erste, err := t.leseGrenze(ctx, von)
	if err != nil {
		return repository.ExemplarNummernBereich{}, err
	}
	vorsatzBis, letzte, err := t.leseGrenze(ctx, bis)
	if err != nil {
		return repository.ExemplarNummernBereich{}, err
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

// leseGrenze liest eine Grenze. Trägt ein Exemplar den Wert, gefunden wie an der Theke
// (service.ErkenneExemplar), zählt dessen Nummer: So gilt ein Etikett mit Prüfzeichen von Code 39
// ohne das Zeichen und ein Etikett der bisherigen Bibliothekssoftware mit der aufgedruckten Nummer
// (wie in ladeBereich). Sonst zählt der Wert, wie er dasteht. Groß und klein zählen nicht.
func (t *Tueren) leseGrenze(ctx context.Context, text string) (vorsatz string, zahl int64, err error) {
	wert := strings.ToUpper(text)
	treffer, err := service.ErkenneExemplar(ctx, repository.NewKatalogAbfragen(t.DB.Pool), wert)
	if err != nil {
		return "", 0, apierrors.Internal("Fehler beim Lesen der Exemplarnummer", err)
	}
	if treffer != nil {
		wert = treffer.Barcode
		// Ohne ein Exemplar, das den Strichcode trägt, rechnet nichts zurück: Eine ISBN, deren
		// vorletzte Ziffer eine 8 ist, sähe wie ein solches Etikett aus (service.DekodiereAltsoftwareEtikett).
		if nummer, istEtikett := service.DekodiereAltsoftwareEtikett(wert); istEtikett {
			wert = nummer
		}
	}
	vorsatz, zahl, ok := leseExemplarNummer(wert)
	if !ok {
		return "", 0, apierrors.BadRequest(fmt.Sprintf("„%s“ ist keine Exemplarnummer", text), nil)
	}
	return vorsatz, zahl, nil
}

// leseExemplarNummer liest eine Nummer mit oder ohne Vorsatz. Ein Prüfzeichen trennt es nicht ab:
// Ob eines angehängt ist, weiß nur die Suche nach dem Exemplar (leseGrenze); sonst gälte etwa eine
// ISBN, deren letzte Ziffer zufällig wie ein Prüfzeichen aussieht, als zwölfstellige Nummer.
func leseExemplarNummer(wert string) (vorsatz string, zahl int64, ok bool) {
	teile := exemplarNummerMuster.FindStringSubmatch(wert)
	if teile == nil {
		return "", 0, false
	}
	zahl, err := strconv.ParseInt(teile[2], 10, 64)
	return teile[1], zahl, err == nil
}
