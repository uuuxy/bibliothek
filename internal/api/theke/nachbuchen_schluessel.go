package theke

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"

	"bibliothek/internal/pkg/kennung"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// Der Idempotenz-Schlüssel an der Nachbuch-Tür.
//
// Der Theken-Rechner benutzt für einen Scan ein und denselben Schlüssel: zuerst beim
// Online-Versand, und wenn dessen Antwort nicht ankommt, beim Nachbuchen. Die Tür liest darum,
// was unter dem Schlüssel steht, nicht nur, ob etwas steht:
//
//   - nichts: ein gewöhnlicher Offline-Scan — reservieren, buchen, Ergebnis ablegen;
//   - eine Reservierung ohne Antwort: die Online-Buchung läuft noch — „wiederholen";
//   - ein abgelegtes Ergebnis der Tür: eine wiederholte Portion — dieselbe Antwort, nichts neu;
//   - eine Online-Ausleihe oder -Rückgabe, oder der Online-Scan hat ein abgeschriebenes Buch
//     zurückgeholt oder eins aus dem Regal für einen Wartenden zurückgelegt: vollständig gebucht —
//     „bereits_gebucht";
//   - eine Online-Fremdrückgabe zu einer Ausleihe: die Ausleihe fehlt noch — übernehmen und unter
//     der Ausnahme des Wächters buchen;
//   - alles andere (Fehlerantwort, Ausweis- oder Suchantwort): online wurde nichts gebucht —
//     übernehmen und wie einen gewöhnlichen Scan buchen.
//
// Übernehmen heißt: Die gespeicherte Antwort wird zur Reservierung dieser Anfrage
// (repository.UebernimmIdempotenzAntwort). Ein zweiter Aufruf mit derselben Portion findet dann
// die Reservierung und bucht nicht daneben. Scheitert das Buchen am Server, wird die Online-Antwort
// zurückgelegt, sonst verlöre die nächste Runde, dass die Fremdrückgabe schon gebucht ist. Stirbt
// der Server dazwischen, übernimmt nach repository.IdempotenzReservierungsfrist die nächste
// Anfrage die verwaiste Reservierung und bucht wie einen gewöhnlichen Scan: Der Wächter meldet
// dann „veraltet" — laut, nicht still.
//
// Dieselbe Tabelle wie der Online-Versand, derselbe 24-Stunden-Ablauf (internal/jobs/cron.go). Ein
// abgelegtes Ergebnis steht als {"nachbuchen": …} da; eine Online-Antwort trägt dieses Feld nie.

// nachbuchAblage ist die Form eines abgelegten Ergebnisses der Tür in idempotency_keys.
type nachbuchAblage struct {
	Nachbuchen *nachbuchErgebnis `json:"nachbuchen"`
}

// nachbuchSchluesselLage sagt, was mit einem Eintrag geschieht: Entweder steht die Antwort schon
// fest, oder der Schlüssel gehört dieser Anfrage und es wird gebucht.
type nachbuchSchluesselLage struct {
	antwort           *nachbuchErgebnis
	fremdrueckgabeVon *string                       // Ausnahme des Wächters, nur beim Buchen
	online            *repository.IdempotenzAntwort // übernommene Online-Antwort, beim Serverfehler zurücklegen
}

// ergreifeNachbuchSchluessel liest den Schlüssel und entscheidet nach der Liste im Kopf.
func (t *Tueren) ergreifeNachbuchSchluessel(ctx context.Context, e nachbuchEintrag) (nachbuchSchluesselLage, error) {
	reserviert, antwort, err := repository.ReserviereIdempotenzSchluessel(ctx, t.DB.Pool, e.Schluessel)
	if err != nil {
		return nachbuchSchluesselLage{}, err
	}
	if reserviert {
		return nachbuchSchluesselLage{}, nil
	}
	if antwort.IstInArbeit() {
		return nachbuchSchluesselLage{antwort: nachbuchNochInArbeit(e)}, nil
	}
	var ablage nachbuchAblage
	if json.Unmarshal(antwort.Daten, &ablage) == nil && ablage.Nachbuchen != nil {
		return nachbuchSchluesselLage{antwort: ablage.Nachbuchen}, nil
	}

	var fremdrueckgabeVon *string
	if gebucht, ok := onlineGebucht(antwort); ok {
		if !nurFremdrueckgabeVorAusleihe(gebucht, e.Absicht) {
			return nachbuchSchluesselLage{antwort: &nachbuchErgebnis{
				Schluessel: e.Schluessel, Ergebnis: nachbuchBereitsGebucht, Daten: &gebucht,
			}}, nil
		}
		fremdrueckgabeVon = gebucht.AusleiheID
	}

	uebernommen, err := repository.UebernimmIdempotenzAntwort(ctx, t.DB.Pool, e.Schluessel, *antwort)
	if err != nil {
		return nachbuchSchluesselLage{}, err
	}
	if !uebernommen { // ein gleichzeitiger Aufruf war schneller
		return nachbuchSchluesselLage{antwort: nachbuchNochInArbeit(e)}, nil
	}
	return nachbuchSchluesselLage{fremdrueckgabeVon: fremdrueckgabeVon, online: antwort}, nil
}

// onlineGebucht liest aus der Antwort des Online-Versands die gebuchte Wirkung: eine Ausleihe, eine
// Rückgabe, die Rückkehr eines abgeschriebenen Buchs („info") oder ein Buch aus dem Regal, das jetzt für
// einen Wartenden bereitliegt („abholfach"). Wollte der Scan es ausleihen, fehlt nach den letzten beiden
// die Ausleihe wie am Netz; das sagt meldeBereitsGebucht. false bei einer Fehlerantwort und bei einer
// Ausweis- oder Suchantwort: Dort wurde nichts gebucht.
func onlineGebucht(antwort *repository.IdempotenzAntwort) (eingabeAntwort, bool) {
	if antwort.Status < http.StatusOK || antwort.Status >= http.StatusMultipleChoices {
		return eingabeAntwort{}, false
	}
	var gebucht eingabeAntwort
	if json.Unmarshal(antwort.Daten, &gebucht) != nil || !slices.Contains([]string{"ausleihe", "rueckgabe", "info", "abholfach"}, gebucht.Art) {
		return eingabeAntwort{}, false
	}
	return gebucht, true
}

// nurFremdrueckgabeVorAusleihe: Der Online-Versand hat nur die Fremdrückgabe gebucht, und der
// Eintrag will ausleihen — die Ausleihe fehlt noch. Ohne gültige Ausleih-Kennung gibt es keine
// Ausnahme; der Eintrag gilt dann als vollständig gebucht. Die Kennung geht als UUID an Postgres,
// darum die strenge Form (kennung.IstUUID) — uuid.Parse nähme auch `urn:uuid:…` an
// (internal/api/uuid_eingaben_test.go).
func nurFremdrueckgabeVorAusleihe(gebucht eingabeAntwort, absicht string) bool {
	if gebucht.Art != "rueckgabe" || !gebucht.Fremdrueckgabe || absicht != service.NachbuchAbsichtAusleihe || gebucht.AusleiheID == nil {
		return false
	}
	return kennung.IstUUID(*gebucht.AusleiheID)
}

func nachbuchNochInArbeit(e nachbuchEintrag) *nachbuchErgebnis {
	return &nachbuchErgebnis{Schluessel: e.Schluessel, Ergebnis: nachbuchWiederholen, Grund: "wird gerade gebucht"}
}

// legeNachbuchErgebnisAb schreibt das Ergebnis in die Reservierung — mit WithoutCancel wie
// legeAntwortAb: Bricht der Rechner nach dem Buchen ab, soll die Wiederholung das Ergebnis finden.
func (t *Tueren) legeNachbuchErgebnisAb(ctx context.Context, erg nachbuchErgebnis) {
	ctx, abbruch := context.WithTimeout(context.WithoutCancel(ctx), IdempotenzSpeicherfrist)
	defer abbruch()
	daten, err := json.Marshal(nachbuchAblage{Nachbuchen: &erg})
	if err != nil {
		slog.Error("nachbuchen: Ergebnis nicht serialisierbar", "schluessel", erg.Schluessel, "fehler", err)
		return
	}
	if err := repository.SchreibeIdempotenzAntwort(ctx, t.DB.Pool, erg.Schluessel, daten, http.StatusOK); err != nil {
		slog.Error("nachbuchen: Ergebnis nicht abgelegt", "schluessel", erg.Schluessel, "fehler", err)
	}
}

// gibNachbuchSchluesselZurueck räumt nach einem Serverfehler: Eine übernommene Online-Antwort
// kommt zurück, eine eigene Reservierung wird freigegeben.
func (t *Tueren) gibNachbuchSchluesselZurueck(ctx context.Context, schluessel string, lage nachbuchSchluesselLage) {
	ctx, abbruch := context.WithTimeout(context.WithoutCancel(ctx), IdempotenzSpeicherfrist)
	defer abbruch()
	if lage.online != nil {
		if err := repository.StelleIdempotenzAntwortWiederHer(ctx, t.DB.Pool, schluessel, *lage.online); err != nil {
			slog.Error("nachbuchen: Online-Antwort nicht zurückgelegt", "schluessel", schluessel, "fehler", err)
		}
		return
	}
	if _, err := repository.GibIdempotenzSchluesselFrei(ctx, t.DB.Pool, schluessel); err != nil {
		slog.Error("nachbuchen: Schlüssel nicht freigegeben", "schluessel", schluessel, "fehler", err)
	}
}
