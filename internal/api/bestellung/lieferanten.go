package bestellung

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/db"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// meldungLieferantNichtGefunden antwortet auf eine Kennung, unter der kein Lieferant steht.
const meldungLieferantNichtGefunden = "Lieferant nicht gefunden"

// lieferantAntwort ist ein Lieferant, wie die Oberfläche ihn zeigt.
type lieferantAntwort struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Kundennummer string    `json:"customerNumber"`
	ErstelltAm   time.Time `json:"erstellt_am"`

	// IstHauptlieferant: Der eine Händler, über den die Schule bestellt. Siehe
	// repository.Lieferant — an diesem einen Merkmal hängen Vorauswahl, Bestelllink und
	// Nachdruck-Liste gemeinsam.
	IstHauptlieferant bool `json:"ist_hauptlieferant"`

	// KundennummerSchultraeger: zweites Kundenkonto für Bestellungen der Schülerbücherei
	// (Mittel des Schulträgers). Leer = dieselbe Nummer (Migration 109).
	KundennummerSchultraeger string `json:"kundennummer_schultraeger"`

	// NachlassLand und NachlassSchultraeger: Prozent Nachlass auf Bestellungen der
	// Lernmittelfreiheit und der Schülerbücherei; eine Spende rechnet wie die Schülerbücherei.
	NachlassLand         int `json:"nachlass_land"`
	NachlassSchultraeger int `json:"nachlass_schultraeger"`
}

// lieferantAnlegenAnfrage ist ein neuer Lieferant.
type lieferantAnlegenAnfrage struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	Kundennummer string `json:"customerNumber"`

	// IstHauptlieferant ist bewusst ein einfaches bool und kein *bool: Fehlt das Feld,
	// gilt false — also ein Händler, der einfach nur die Bestellmail bekommt.
	IstHauptlieferant bool `json:"ist_hauptlieferant"`

	// KundennummerSchultraeger: optional; leer heißt „dieselbe Nummer wie customerNumber".
	//
	// Zeiger, weil das fehlende Feld etwas anderes bedeutet als das leere (Bugklasse
	// „Fehlendes Feld, zwei Bedeutungen"): nil = unverändert lassen, "" = ausdrücklich
	// löschen. Ein einfacher string machte jede Anfrage ohne dieses Feld zum stillen Leeren
	// — eine Kundennummer, die verschwindet, fällt erst auf, wenn der Händler die Rechnung
	// auf das falsche Konto stellt. Beim Anlegen (POST) ist nil schlicht leer.
	KundennummerSchultraeger *string `json:"kundennummer_schultraeger"`

	// NachlassLand und NachlassSchultraeger: Prozent, 0 bis 100; nil heißt die Vorgabe des
	// Schemas (12 und 10).
	NachlassLand         *int `json:"nachlass_land"`
	NachlassSchultraeger *int `json:"nachlass_schultraeger"`
}

// meldungNachlassUngueltig ist die Antwort auf einen Satz Nachlass außerhalb von 0 bis 100.
const meldungNachlassUngueltig = "Der Nachlass ist eine ganze Zahl von 0 bis 100 Prozent"

// nachlassGueltig sagt, ob jeder genannte Satz zwischen 0 und 100 liegt; nil ist nicht genannt.
func nachlassGueltig(saetze ...*int) bool {
	for _, satz := range saetze {
		if satz != nil && (*satz < 0 || *satz > 100) {
			return false
		}
	}
	return true
}

// kundennummerSchultraeger liefert den getrimmten Wert für das Anlegen — dort ist ein
// fehlendes Feld schlicht leer, es gibt noch keinen Stand, der erhalten bleiben könnte.
func kundennummerSchultraeger(req lieferantAnlegenAnfrage) string {
	if req.KundennummerSchultraeger == nil {
		return ""
	}
	return strings.TrimSpace(*req.KundennummerSchultraeger)
}

// lieferantAendernAnfrage nennt, was an einem Lieferanten geändert wird. Ein fehlendes Feld
// bleibt, wie es ist: Die Maske schickt nur, was sie seit dem Öffnen geändert hat, damit sie
// nichts überschreibt, was ein anderer Platz inzwischen gespeichert hat — auch nicht das
// Merkmal Hauptlieferant. Ein unbekanntes Feld lehnt die Tür ab. Eine leere zweite
// Kundennummer heißt „dieselbe wie die erste".
type lieferantAendernAnfrage struct {
	Name                     *string `json:"name"`
	Email                    *string `json:"email"`
	Kundennummer             *string `json:"customerNumber"`
	IstHauptlieferant        *bool   `json:"ist_hauptlieferant"`
	KundennummerSchultraeger *string `json:"kundennummer_schultraeger"`
	NachlassLand             *int    `json:"nachlass_land"`
	NachlassSchultraeger     *int    `json:"nachlass_schultraeger"`
}

// legeLieferantAn legt den Lieferanten an und macht ihn, wenn verlangt, zum Hauptlieferanten, in
// einer Transaktion: Scheitert das Umschalten, bleibt kein halb angelegter Händler stehen, den ein
// zweiter Klick verdoppelte.
//
// Das Merkmal kommt nicht im INSERT: Der Teil-Index idx_lieferanten_ein_hauptlieferant lässt nur
// eine Zeile mit true zu, und SetzeHauptlieferant räumt den bisherigen zuerst.
func (t *Tueren) legeLieferantAn(ctx context.Context, req lieferantAnlegenAnfrage) (repository.LieferantenZeile, error) {
	tx, err := t.DB.Pool.Begin(ctx)
	if err != nil {
		return repository.LieferantenZeile{}, err
	}
	defer db.Verwerfe(ctx, tx)
	z, err := repository.LegeLieferantAn(ctx, tx, req.Name, req.Email, req.Kundennummer, kundennummerSchultraeger(req),
		req.NachlassLand, req.NachlassSchultraeger)
	if err != nil {
		return repository.LieferantenZeile{}, err
	}
	if req.IstHauptlieferant {
		if _, err := repository.SetzeHauptlieferant(ctx, tx, z.ID); err != nil {
			return repository.LieferantenZeile{}, err
		}
		z.IstHauptlieferant = true
	}
	return z, tx.Commit(ctx)
}

// pruefeLieferantenAdresse verlangt eine Adresse, an die eine Bestellmail gehen kann. Eine
// ungültige fiele sonst erst beim Versand auf, wenn die Bestellung hinausgehen soll.
func pruefeLieferantenAdresse(email string) error {
	if adresse, err := mail.ParseAddress(email); err != nil || adresse.Address != email {
		return apierrors.BadRequest(fmt.Sprintf("„%s“ ist keine E-Mail-Adresse. An sie gehen die Bestellungen.", email), nil)
	}
	return nil
}

// Lieferanten liefert alle Lieferanten, den Hauptlieferanten zuerst.
func (t *Tueren) Lieferanten() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Der Hauptlieferant zuerst: Das Bestellformular nimmt sonst den alphabetisch
		// ersten, und die Vorauswahl bliebe wirkungslos.
		zeilen, err := repository.LadeLieferanten(ctx, t.DB.Pool)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		lieferanten := make([]lieferantAntwort, 0, len(zeilen))
		for _, z := range zeilen {
			lieferanten = append(lieferanten, lieferantAntwort(z))
		}

		tuer.AntworteJSON(w, http.StatusOK, lieferanten)
	}
}

// LieferantAnlegen legt einen Lieferanten an.
func (t *Tueren) LieferantAnlegen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req lieferantAnlegenAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return
		}

		req.Name = strings.TrimSpace(req.Name)
		req.Email = strings.TrimSpace(req.Email)
		req.Kundennummer = strings.TrimSpace(req.Kundennummer)
		if req.Name == "" || req.Email == "" || req.Kundennummer == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Bitte Name, E-Mail-Adresse und Kundennummer angeben", nil)
			return
		}
		if err := pruefeLieferantenAdresse(req.Email); err != nil {
			apierrors.AntworteFehler(w, http.StatusBadRequest, err)
			return
		}
		if !nachlassGueltig(req.NachlassLand, req.NachlassSchultraeger) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungNachlassUngueltig, nil)
			return
		}

		ctx := r.Context()

		neu, err := t.legeLieferantAn(ctx, req)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		// An diese Adresse gehen Bestellungen. Der Eintrag nennt den Händler, nicht die Adresse.
		t.ProtokolliereVerwaltung(ctx, tuer.AktionLieferantAngelegt,
			map[string]any{"lieferant_id": neu.ID, "name": req.Name})

		tuer.AntworteJSON(w, http.StatusCreated, lieferantAntwort(neu))
	}
}

// LieferantAendern ändert die genannten Felder eines Lieferanten; ein fehlendes Feld bleibt.
func (t *Tueren) LieferantAendern() http.HandlerFunc {
	return t.aendereLieferant
}

func (t *Tueren) aendereLieferant(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung des Lieferanten fehlt", nil)
		return
	}

	var req lieferantAendernAnfrage
	// Streng: Ein vertippter Feldname nennte sonst nichts, und die Tür meldete Erfolg.
	if !tuer.LeseAnfrageStreng(w, r, &req) {
		return
	}
	for _, wert := range []*string{req.Name, req.Email, req.Kundennummer} {
		if wert == nil {
			continue
		}
		*wert = strings.TrimSpace(*wert)
		if *wert == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Name, E-Mail-Adresse und Kundennummer dürfen nicht leer sein", nil)
			return
		}
	}
	if req.Email != nil {
		if err := pruefeLieferantenAdresse(*req.Email); err != nil {
			apierrors.AntworteFehler(w, http.StatusBadRequest, err)
			return
		}
	}
	if req.KundennummerSchultraeger != nil {
		getrimmt := strings.TrimSpace(*req.KundennummerSchultraeger)
		req.KundennummerSchultraeger = &getrimmt
	}
	if !nachlassGueltig(req.NachlassLand, req.NachlassSchultraeger) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungNachlassUngueltig, nil)
		return
	}

	ctx := r.Context()
	alt, neu, err := t.schreibeLieferant(ctx, id, req)
	if errors.Is(err, pgx.ErrNoRows) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungLieferantNichtGefunden, nil)
		return
	}
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}

	t.ProtokolliereGeaenderteFelder(ctx, tuer.AktionLieferantGeaendert,
		map[string]any{"lieferant_id": id, "name": neu.Name},
		tuer.GeaenderteFelder(
			tuer.FeldWechsel{Name: "name", Geaendert: alt.Name != neu.Name},
			tuer.FeldWechsel{Name: "email", Geaendert: alt.Email != neu.Email},
			tuer.FeldWechsel{Name: "kundennummer", Geaendert: alt.Kundennummer != neu.Kundennummer},
			tuer.FeldWechsel{Name: "kundennummer_schultraeger", Geaendert: alt.Zweitnummer != neu.Zweitnummer},
			tuer.FeldWechsel{Name: "hauptlieferant", Geaendert: alt.Haupt != neu.Haupt},
			tuer.FeldWechsel{Name: "nachlass_land", Geaendert: alt.NachlassLand != neu.NachlassLand},
			tuer.FeldWechsel{Name: "nachlass_schultraeger", Geaendert: alt.NachlassSchultraeger != neu.NachlassSchultraeger},
		))

	// Die Antwort nennt den gespeicherten Stand, nicht die Eingabe.
	tuer.AntworteJSON(w, http.StatusOK, lieferantAntwort{
		ID:                       id,
		Name:                     neu.Name,
		Email:                    neu.Email,
		Kundennummer:             neu.Kundennummer,
		IstHauptlieferant:        neu.Haupt,
		KundennummerSchultraeger: neu.Zweitnummer,
		NachlassLand:             neu.NachlassLand,
		NachlassSchultraeger:     neu.NachlassSchultraeger,
	})
}

// schreibeLieferant schreibt Merkmal und Stammdaten in einer Transaktion und liefert den Stand
// davor und danach. In zwei Schritten wären die Stammdaten schon geschrieben, wenn das
// Merkmal scheitert.
//
// Zuerst das Merkmal, dann die Stammdaten: Der Setzer sperrt den bisherigen Hauptlieferanten
// vor der eigenen Zeile, wie beim Anlegen. Ein unbekannter Lieferant ist pgx.ErrNoRows; was der
// Setzer bis dahin geräumt hat, rollt mit zurück.
func (t *Tueren) schreibeLieferant(ctx context.Context, id string, req lieferantAendernAnfrage) (alt, neu repository.LieferantStand, err error) {
	tx, err := t.DB.Pool.Begin(ctx)
	if err != nil {
		return alt, neu, err
	}
	defer db.Verwerfe(ctx, tx)

	merkmalGeaendert := false
	if req.IstHauptlieferant != nil {
		if *req.IstHauptlieferant {
			merkmalGeaendert, err = repository.SetzeHauptlieferant(ctx, tx, id)
		} else {
			// Abschalten ist erlaubt: „Kein Hauptlieferant" ist ein normaler Zustand.
			merkmalGeaendert, err = repository.NimmHauptlieferant(ctx, tx, id)
		}
		if err != nil {
			return alt, neu, err
		}
	}

	alt, neu, err = repository.AendereLieferantStammdaten(ctx, tx, id, req.Name, req.Email, req.Kundennummer, req.KundennummerSchultraeger,
		req.NachlassLand, req.NachlassSchultraeger)
	if err != nil {
		return alt, neu, err
	}
	alt.Haupt = neu.Haupt != merkmalGeaendert
	return alt, neu, tx.Commit(ctx)
}

// meldungHauptlieferantLoeschen ist die Antwort, wenn das Löschen den Hauptlieferanten träfe.
const meldungHauptlieferantLoeschen = "Dieser Händler ist der Hauptlieferant, über ihn läuft die Bestellung. " +
	"Erst einen anderen zum Hauptlieferanten machen oder den Schalter abwählen, dann löschen."

// antworteLieferantNichtGeloescht erklärt ein Löschen, das keine Zeile traf: Inzwischen ist der
// Händler Hauptlieferant oder nicht mehr da. Die Frage wählt nur die Meldung, gelöscht ist nichts.
func (t *Tueren) antworteLieferantNichtGeloescht(ctx context.Context, w http.ResponseWriter, id string) {
	if istHaupt, _, err := repository.LadeLieferantHauptUndName(ctx, t.DB.Pool, id); err == nil && istHaupt {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldungHauptlieferantLoeschen, nil)
		return
	}
	apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungLieferantNichtGefunden, nil)
}

// LieferantLoeschen löscht einen Lieferanten, den Hauptlieferanten nicht.
func (t *Tueren) LieferantLoeschen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung des Lieferanten fehlt", nil)
			return
		}

		ctx := r.Context()

		// Den Hauptlieferanten nicht einfach wegnehmen.
		//
		// Der Fremdschlüssel `bestellungen_verlauf.lieferant_id -> lieferanten` ist harmlos:
		// Die Bestellung hält Name und E-Mail als eigene Abschrift, SET NULL nimmt ihr nichts.
		// Gefährlich wäre der Löschweg daneben: „Löschen" in der Lieferantenverwaltung fragt
		// nicht nach, und getroffen werden könnte auch der eine Händler, an dem der ganze
		// Bestellweg hängt: Bestellmail, Bestätigungs-Link (bestellbestaetigung.go) und die
		// Etiketten-Entscheidung „der Händler beklebt selbst" (bestellmail_anhaenge.go). Danach
		// gäbe es keinen Hauptlieferanten mehr, und niemand erführe davon; die Oberfläche zeigte
		// nur einen Händler weniger.
		//
		// Kein Sonderfall in der Oberfläche, sondern hier: Die Verwaltung ist nicht die
		// einzige Tür, und ein Hinweis, den nur ein Formular kennt, ist keine Regel. Der
		// Weg bleibt offen — erst einen anderen zum Hauptlieferanten machen (oder den
		// Schalter abwählen), dann löschen.
		istHaupt, name, err := repository.LadeLieferantHauptUndName(ctx, t.DB.Pool, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungLieferantNichtGefunden, nil)
				return
			}
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		if istHaupt {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldungHauptlieferantLoeschen, nil)
			return
		}

		geloescht, err := repository.LoescheLieferant(ctx, t.DB.Pool, id)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		if geloescht == 0 {
			t.antworteLieferantNichtGeloescht(ctx, w, id)
			return
		}
		t.ProtokolliereVerwaltung(ctx, tuer.AktionLieferantGeloescht,
			map[string]any{"lieferant_id": id, "name": name})

		w.WriteHeader(http.StatusNoContent)
	}
}
