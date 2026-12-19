package leser

import (
	"errors"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/pkg/kennung"
	"bibliothek/internal/repository"
)

// Zusammenführen zweier Schülerdatensätze, das Sicherheitsnetz hinter der
// Umbenennungs-Paarung des LUSD-Imports (internal/lusd/paarung.go). Regeln und SQL stehen in
// internal/repository/leser_zusammenfuehren.go; hier nur Recht, Rumpf, Fehlerbild und Protokoll.
//
// Ein eigenes Recht, merge_students: Es ist ein Eingriff in die Identität zweier Datensätze,
// unumkehrbar, und festgelegt ist, dass ein Admin ihn vornimmt, nicht die Theke.

type leserZusammenfuehrenAnfrage struct {
	QuelleID string `json:"quelle_id"`
}

// LeserZusammenfuehren bedient POST /api/schueler/{id}/zusammenfuehren — {id}
// bleibt, quelle_id geht darin auf.
func (t *Tueren) LeserZusammenfuehren() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		zielID := r.PathValue("id")
		var rumpf leserZusammenfuehrenAnfrage
		if err := tuer.DekodiereRumpf(w, r, &rumpf); err != nil {
			tuer.AntworteUnlesbar(w, err)
			return nil
		}
		if strings.TrimSpace(rumpf.QuelleID) == "" {
			return apierrors.BadRequest("Die Kennung des zweiten Datensatzes fehlt", nil)
		}
		if !kennung.IstUUID(rumpf.QuelleID) {
			return apierrors.BadRequest("Die Kennung des zweiten Datensatzes ist ungültig", nil)
		}

		var bearbeiterID string
		istAdmin := false
		if claims, ok := auth.ClaimsAusKontext(r.Context()); ok {
			bearbeiterID, istAdmin = claims.KontoID, claims.Rolle.IstAdmin()
		}
		erg, err := repository.FuehreLeserZusammen(r.Context(), t.DB.Pool, repository.ZusammenfuehrenAuftrag{
			ZielID: zielID, QuelleID: rumpf.QuelleID, BearbeiterID: bearbeiterID,
			PruefeKonto: kontoregel(t.HatRecht(r, "manage_users"), istAdmin),
		})
		switch {
		case errors.Is(err, errZugangOhneKontenrecht):
			return apierrors.New(http.StatusForbidden, "Eine der beiden Personen hat einen Zugang zu „Mein Portal“. Zusammenführen kann sie nur, wer „Benutzer & Rechte verwalten“ darf.", err)
		case errors.Is(err, errKontoEinesAdmins):
			return apierrors.New(http.StatusForbidden, "Das Konto eines Administrators führt nur ein Administrator zusammen", err)
		case errors.Is(err, repository.ErrZusammenfuehrenGleich):
			return apierrors.BadRequest("Ein Datensatz lässt sich nicht mit sich selbst zusammenführen", err)
		case errors.Is(err, repository.ErrZusammenfuehrenNichtGefunden):
			return apierrors.NotFound("Einer der beiden Schüler wurde nicht gefunden oder liegt im Papierkorb", err)
		case errors.Is(err, repository.ErrZusammenfuehrenAnonymisiert):
			return apierrors.Conflict("Ein anonymisierter Datensatz trägt keine Person mehr und lässt sich nicht zusammenführen", err)
		case errors.Is(err, repository.ErrZusammenfuehrenVerschiedeneArten):
			return apierrors.Conflict("Ein Schüler lässt sich nicht mit einem Kollegen zusammenführen", err)
		case errors.Is(err, repository.ErrZusammenfuehrenZweiKonten):
			return apierrors.Conflict("Beide Datensätze haben ein eigenes Zugangskonto, und beim Zusammenführen ginge eine der beiden Anmeldungen verloren. Erst unter „Benutzer & Rechte“ entscheiden, welches Konto bleibt.", err)
		case err != nil:
			return apierrors.Internal("Zusammenführen fehlgeschlagen", err)
		}

		// Zwei Akten ändern sich: Die eine hat die Ausleihen der anderen, und die gibt es nicht mehr.
		// Fiel eine doppelte Vormerkung, kann ein Dritter ins Abholfach nachgerückt sein.
		if erg.DoppelteVormerkungen > 0 {
			t.MeldeAusleihAenderung("")
		} else {
			t.MeldeAusleihAenderung(erg.ZielID)
			t.MeldeAusleihAenderung(rumpf.QuelleID)
		}

		// Protokoll der Verwaltung (audit_logs): welcher Datensatz in welchem aufging, samt
		// Barcodes. Der Rückweg (Stammdaten der Quelle, gewanderte Zeilen) steht in audit_log am
		// Ziel, geschrieben in der Transaktion (repository.schreibeRueckwegEintrag).
		// Schlüssel `schueler_id` für den verbliebenen (Vokabular der Auskunft/Tilgung).
		t.ProtokolliereVerwaltung(r.Context(), "SCHUELER_ZUSAMMENGEFUEHRT", map[string]any{
			"schueler_id":        erg.ZielID,
			"barcode":            erg.BarcodeID,
			"aufgeloest_id":      rumpf.QuelleID,
			"aufgeloest_barcode": erg.QuelleBarcode,
			"ausleihen":          erg.Ausleihen,
			"schaeden":           erg.Schaeden,
			"vormerkungen":       erg.Vormerkungen,
		})
		if erg.Konto != nil {
			t.ProtokolliereKontoAenderung(r.Context(), erg.Konto.ID, erg.Konto.Stand)
		}
		tuer.AntworteJSON(w, http.StatusOK, erg)
		return nil
	})
}

// Zusammenfuehrungskandidaten bedient GET /api/schueler/{id}/zusammenfuehren-kandidaten?q=
// — Suche über alle nicht gelöschten Schüler (auch Abgänger und Gesperrte), ohne {id}
// selbst. Die Aktivliste der Schülerdatei blendet Abgänger aus; hier sind sie das Ziel.
func (t *Tueren) Zusammenfuehrungskandidaten() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		treffer, err := repository.FindeZusammenfuehrenKandidaten(r.Context(), t.DB.Pool, r.PathValue("id"), r.URL.Query().Get("q"), 20)
		if err != nil {
			return apierrors.Internal("Kandidatensuche fehlgeschlagen", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, treffer)
		return nil
	})
}
