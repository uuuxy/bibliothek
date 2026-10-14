package katalog

// copy_admin.go — Handlers for physical book copy and title administration:
// damage notes, deletion, decommissioning and copy listing.
// Part of the admin layer; authentication/authorization is enforced in api/router.go.

import (
	"errors"
	"net/http"
	"time"

	"bibliothek/api/tuer"
	"bibliothek/apierrors"
	"bibliothek/auth"
	"bibliothek/internal/service"
	"bibliothek/pkg/leserart"
	"bibliothek/repository"
)

// DeleteCopyHandler removes a physical copy from circulation.
// @Summary      Delete physical book copy
// @Description  Deletes a specific physical book copy by its ID from the library catalog and registers the deletion in the audit trail.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Book copy ID (UUID)"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /buecher/exemplare/{id} [delete]
func (s *Tueren) DeleteCopyHandler(auditRepo repository.ProtokollAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.GetClaims(r.Context())
		if !ok {
			apierrors.SendHTTPError(w, http.StatusUnauthorized, errors.New("missing session information"))
			return
		}

		id := r.PathValue("id")
		if id == "" {
			apierrors.SendHTTPError(w, http.StatusBadRequest, errors.New("missing copy ID parameter"))
			return
		}

		ctx := r.Context()

		err := auditRepo.SondereExemplarAus(ctx, id, claims.UserID)
		if err != nil {
			// Sentinels statt Textvergleich: Der frühere Vergleich („Exemplar ist
			// aktuell noch verliehen!") traf den Repo-Text nie — ein verliehenes Buch
			// endete als 500, und der Sanitizer verschluckte die Auskunft.
			if errors.Is(err, repository.ErrExemplarNochVerliehen) {
				apierrors.SendHTTPError(w, http.StatusBadRequest, err)
				return
			}
			if errors.Is(err, repository.ErrExemplarNichtGefunden) {
				apierrors.SendHTTPError(w, http.StatusNotFound, err)
				return
			}
			apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
			return
		}

		tuer.AntworteErfolg(w)
	}
}

// DeleteTitleHandler deletes a book title and all its physical copies from the database, creating an audit log.
// @Summary      Delete book title
// @Description  Deletes a specific book title and all associated physical copies, registering the deletion in the audit trail.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Book title ID (UUID)"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /buecher/titel/{id} [delete]
func (s *Tueren) DeleteTitleHandler(auditRepo repository.ProtokollAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.GetClaims(r.Context())
		if !ok {
			apierrors.SendHTTPError(w, http.StatusUnauthorized, errors.New("missing session information"))
			return
		}
		id := r.PathValue("id")
		if id == "" {
			apierrors.SendHTTPError(w, http.StatusBadRequest, errors.New("missing title ID parameter"))
			return
		}

		ctx := r.Context()

		err := auditRepo.LoescheTitel(ctx, id, claims.UserID)
		if err != nil {
			if errors.Is(err, repository.ErrTitelHatAktiveAusleihen) {
				apierrors.SendHTTPError(w, http.StatusBadRequest, err)
			} else if errors.Is(err, repository.ErrTitelNichtGefunden) {
				apierrors.SendHTTPError(w, http.StatusNotFound, err)
			} else {
				apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
			}
			return
		}

		tuer.AntworteErfolg(w)
	}
}

// GetTitleCopiesHandler lists all physical copies belonging to a book title.
// @Summary      List copies for a title
// @Description  Retrieves all physical book copies associated with a given title ID, including availability status.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Book title ID (UUID)"
// @Success      200  {array}   object
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /buecher/titel/{id}/exemplare [get]
func (s *Tueren) GetTitleCopiesHandler(bescheidRepo repository.BescheidAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.handleGetTitleCopies(w, r, bescheidRepo)
	}
}

// handleGetTitleCopies liest die Exemplare eines Titels mit Eigentum und Ersatzwert.
func (s *Tueren) handleGetTitleCopies(w http.ResponseWriter, r *http.Request, bescheidRepo repository.BescheidAbfragen) {
	id := r.PathValue("id")
	if id == "" {
		apierrors.SendHTTPError(w, http.StatusBadRequest, errors.New("missing title ID parameter"))
		return
	}

	ctx := r.Context()

	zeilen, err := repository.LadeExemplareDesTitels(ctx, s.DB.Pool, id)
	if err != nil {
		apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
		return
	}

	// CopyResponse is the per-copy DTO returned by this handler.
	type CopyResponse struct {
		ID           string `json:"id"`
		BarcodeID    string `json:"barcode_id"`
		ZustandNotiz string `json:"zustand_notiz"`
		// ZustandAbwertungProzent ist der erfasste Beschädigungsgrad (Migration 127).
		// Er steht hier, weil die Buchakte ihn anzeigt UND ihr Status-Editor ihn
		// zurückschickt — ohne den Lesewert wäre jedes Speichern eine Neueingabe.
		ZustandAbwertungProzent int  `json:"zustand_abwertung_prozent"`
		IstAusleihbar           bool `json:"ist_ausleihbar"`
		IstAusgesondert         bool `json:"ist_ausgesondert"`
		// ImBestand: zählt zum Bestand des Titels (repository.SQLExemplarImBestand), also
		// weder ausgesondert noch bestellt. Die Buchmaske listet nur diese.
		ImBestand     bool `json:"im_bestand"`
		IstVerfuegbar bool `json:"ist_verfuegbar"`
		// Ersatzwert und Herleitung: was ein Ersatz für DIESES Exemplar heute kostet
		// (OFFEN.md 9.8, Stufe 2b). Gerechnet wird mit service.ErsatzwertVorschlagAus —
		// derselben Funktion wie im Melde-Dialog, damit die Buchakte und die
		// Forderung nie zwei Zahlen für dasselbe Buch zeigen.
		Ersatzwert           float64 `json:"ersatzwert"`
		ErsatzwertHerleitung string  `json:"ersatzwert_herleitung"`
		// ErsatzwertBekannt: Liegt dem Betrag ein Preis zugrunde? Ohne dieses Feld
		// müsste die Karte die Antwort aus dem Herleitungssatz lesen — und 0,00 € heißt
		// zweierlei (Totalschaden oder kein Preis erfasst).
		ErsatzwertBekannt bool `json:"ersatzwert_bekannt"`
		// Eigentum ('land' oder 'schultraeger') und woher es kommt ('altsoftware', 'hand',
		// 'bestellung', 'vorgabe') — dieselbe Regel wie Etikett und Schadensersatz.
		Eigentum         string `json:"eigentum"`
		EigentumHerkunft string `json:"eigentum_herkunft"`
		// AltsoftwareEigentumsvermerk ist der Wortlaut aus Altsoftware (feste Liste), auch wenn er
		// kein Eigentum setzt — die Bücherei sieht, was dort stand.
		AltsoftwareEigentumsvermerk string `json:"altsoftware_eigentumsvermerk"`
		// Standort: wo das Exemplar steht, wenn nicht an seinem Platz nach der Signatur
		// (Migration 158). Leer heißt: nach der Signatur.
		Standort string `json:"standort"`
	}

	copies := make([]CopyResponse, 0, len(zeilen))
	for _, z := range zeilen {
		copies = append(copies, CopyResponse{
			ID:                      z.ID,
			BarcodeID:               z.BarcodeID,
			ZustandNotiz:            z.ZustandNotiz,
			ZustandAbwertungProzent: z.ZustandAbwertungProzent,
			IstAusleihbar:           z.IstAusleihbar,
			IstAusgesondert:         z.IstAusgesondert,
			ImBestand:               z.ImBestand,
			IstVerfuegbar:           z.IstVerfuegbar,
			Eigentum:                z.Eigentum,
			EigentumHerkunft:        z.EigentumHerkunft,
			AltsoftwareEigentumsvermerk: z.AltsoftwareEigentumsvermerk,
			Standort:                z.Standort,
		})
	}

	// Der Ersatzwert je Exemplar: EINE Abfrage für den ganzen Titel, dann die
	// Staffel im Speicher. Ein Aufruf je Karte wäre bei einem Klassensatz mit
	// 30 Bänden 30 Abfragen für eine Seite.
	//
	// Scheitert das, bleibt die Liste stehen und die Werte fehlen: Der Ersatzwert
	// ist eine Auskunft, kein Grund, die Exemplar-Liste zu verweigern.
	if groessen, err := bescheidRepo.LadeGroessenFuerTitel(ctx, id); err == nil {
		quelle := service.LadeErsatzwertPreisquelle(ctx, s.DB.Pool)
		for i := range copies {
			g, da := groessen[copies[i].ID]
			if !da {
				continue
			}
			v := service.ErsatzwertVorschlagAus(g, quelle)
			copies[i].Ersatzwert = v.Betrag
			copies[i].ErsatzwertHerleitung = v.Herleitung
			copies[i].ErsatzwertBekannt = v.Bekannt
		}
	}

	tuer.AntworteJSON(w, http.StatusOK, copies)
}

// TitleBorrower represents a student who is currently borrowing a copy of a title.
type TitleBorrower struct {
	Vorname         string    `json:"schueler_name"`
	Nachname        string    `json:"schueler_nachname"`
	Klasse          string    `json:"klasse"`
	SchuelerBarcode string    `json:"schueler_barcode"`
	ExemplarBarcode string    `json:"exemplar_barcode"`
	AusgeliehenAm   time.Time `json:"ausgeliehen_am"`
	RueckgabeFrist  time.Time `json:"rueckgabe_frist"`
	// IstDauerleihe: Ausleihe an jemanden, der kein Schüler ist (`ausleihen.ist_handapparat`).
	// Ohne das Merkmal färbten die Ausleiher-Liste und ihr Druck die Frist eines Kollegen
	// nach einem Jahr rot — die Akte wusste es seit dem 16.09.2026 besser (OFFEN.md 5.18).
	IstDauerleihe bool `json:"ist_dauerleihe"`
}

// GetTitleBorrowersHandler lists all active borrowers for a book title.
// @Router       /buecher/titel/{id}/ausleiher [get]
func (s *Tueren) GetTitleBorrowersHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			apierrors.SendHTTPError(w, http.StatusBadRequest, errors.New("missing title ID parameter"))
			return
		}

		ctx := r.Context()

		zeilen, err := repository.LadeAusleiherDesTitels(ctx, s.DB.Pool, id)
		if err != nil {
			apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
			return
		}

		// Beim Kollegen steht statt der Klasse das Wort seiner Art (leserart.KlasseOderArt), dieselbe
		// Auskunft wie in der Titel-Historie; der Klassenfilter des Reiters liest dieses Feld.
		borrowers := make([]TitleBorrower, 0, len(zeilen))
		for _, z := range zeilen {
			borrowers = append(borrowers, TitleBorrower{
				Vorname:         z.Vorname,
				Nachname:        z.Nachname,
				Klasse:          leserart.KlasseOderArt(z.Klasse, z.Art),
				SchuelerBarcode: z.AusleiherBarcode,
				ExemplarBarcode: z.ExemplarBarcode,
				AusgeliehenAm:   z.AusgeliehenAm,
				RueckgabeFrist:  z.RueckgabeFrist,
				IstDauerleihe:   z.IstDauerleihe,
			})
		}

		tuer.AntworteJSON(w, http.StatusOK, borrowers)
	}
}

// TitleHistory represents a historical loan for a copy of a title.
type TitleHistory struct {
	Vorname         string     `json:"schueler_name"`
	Nachname        string     `json:"schueler_nachname"`
	Klasse          string     `json:"klasse"`
	ExemplarBarcode string     `json:"exemplar_barcode"`
	AusgeliehenAm   time.Time  `json:"ausgeliehen_am"`
	RueckgabeAm     *time.Time `json:"rueckgabe_am"` // Can be null if still borrowed
}

// GetTitleHistoryHandler lists all historical loans for a book title.
// @Router       /buecher/titel/{id}/historie [get]
func (s *Tueren) GetTitleHistoryHandler() http.HandlerFunc {
	return s.handleGetTitleHistory
}

// handleGetTitleHistory liefert die letzten 200 Ausleih-Vorgänge eines Titels. Seit der
// Lesehistorie-Befristung (jobs/cron_dsgvo_lesehistorie.go) trägt ein Großteil davon keine
// schueler_id mehr: Name → "Anonym", Klasse leer. Das Wort einer Art („Lehrkraft",
// „Fachbereich" …, leserart.KlasseOderArt) steht nur, wenn wirklich ein Kollege ausgeliehen hat —
// bis zum 22.08.2026 machte COALESCE(s.klasse, 'Lehrer') aus jeder getrennten
// Schüler-Ausleihe eine Lehrer-Ausleihe, bis zum 30.09.2026 hieß jeder Kollege „Lehrer". Als
// Top-Level-Methode ausgelagert (nicht Inline-Closure), damit die Scan-Schleife nicht
// zusätzlich als Verschachtelung zählt (S3776).
func (s *Tueren) handleGetTitleHistory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		apierrors.SendHTTPError(w, http.StatusBadRequest, errors.New("missing title ID parameter"))
		return
	}

	ctx := r.Context()

	zeilen, err := repository.LadeAusleihhistorieDesTitels(ctx, s.DB.Pool, id)
	if err != nil {
		apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
		return
	}

	history := make([]TitleHistory, 0, len(zeilen))
	for _, z := range zeilen {
		history = append(history, TitleHistory{
			Vorname:         stringOrDefault(z.Vorname, "Anonym"),
			Nachname:        stringOrDefault(z.Nachname, ""),
			Klasse:          leserart.KlasseOderArt(stringOrDefault(z.Klasse, ""), stringOrDefault(z.Art, "")),
			ExemplarBarcode: z.ExemplarBarcode,
			AusgeliehenAm:   z.AusgeliehenAm,
			RueckgabeAm:     z.RueckgabeAm,
		})
	}

	tuer.AntworteJSON(w, http.StatusOK, history)
}

// stringOrDefault liefert den Wert von s, oder fallback wenn s nil ist.
func stringOrDefault(s *string, fallback string) string {
	if s != nil {
		return *s
	}
	return fallback
}
