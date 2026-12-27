package leser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"bibliothek/internal/adressabgleich"
	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/closeutil"
	"bibliothek/internal/pkg/csvutil"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// abgaengerKarenzTage liest die Karenzzeit aus den Einstellungen; ohne lesbare
// Einstellungen gilt die Vorgabe — derselbe Rückfall wie im nächtlichen Job.
func (t *Tueren) abgaengerKarenzTage(ctx context.Context) int {
	einst, err := repository.NewEinstellungsAbfragen(t.DB.Pool).Lade(ctx)
	if err != nil {
		return repository.AbgaengerKarenzTageVorgabe
	}
	return repository.AbgaengerKarenzTageOderVorgabe(einst)
}

// ladeKontenFuerKlassenleitungen liest die Konten, unter denen der Lauf die Lehrkräfte der Datei sucht.
func (t *Tueren) ladeKontenFuerKlassenleitungen(ctx context.Context) ([]adressabgleich.Konto, error) {
	alle, err := repository.NewKontoAbfragen(t.DB.Pool).LadeAlle(ctx)
	if err != nil {
		return nil, fmt.Errorf("konten für die klassenleitungen: %w", err)
	}
	konten := make([]adressabgleich.Konto, len(alle))
	for i, k := range alle {
		konten[i] = adressabgleich.Konto{ID: k.ID, Vorname: k.Vorname, Nachname: k.Nachname, Email: k.Email, Aktiv: k.Aktiv}
	}
	return konten, nil
}

// leseLUSDDatei liest die hochgeladene Datei und übergibt sie dem Parser des Pakets lusd.
func leseLUSDDatei(r *http.Request) (lusd.Datei, error) {
	datei, _, err := r.FormFile("csvFile")
	if err != nil {
		return lusd.Datei{}, fmt.Errorf("csv-datei fehlt: %w", err)
	}
	defer closeutil.Schliesse(datei, "lusd upload")

	inhalt, err := io.ReadAll(datei)
	if err != nil {
		return lusd.Datei{}, fmt.Errorf("csv nicht gelesen: %w", err)
	}
	return lusd.LeseDatei(inhalt)
}

// lusdTuer bündelt, was Vorschau und Import gemeinsam haben: Grenze der hochgeladenen Datei,
// Lesen, Zuordnung der Fehler. uebernehmen unterscheidet die beiden Routen.
func (t *Tueren) lusdTuer(uebernehmen bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { t.verarbeiteLUSDDatei(w, r, uebernehmen) }
}

// verarbeiteLUSDDatei liest die Datei, fährt den Lauf und antwortet mit Vorschau oder Ergebnis.
func (t *Tueren) verarbeiteLUSDDatei(w http.ResponseWriter, r *http.Request, uebernehmen bool) {
	r.Body = http.MaxBytesReader(w, r.Body, lusdHoechstens)
	if err := r.ParseMultipartForm(lusdHoechstens); err != nil {
		meldeAbweisung(r, meldungLUSDHochladen)
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungLUSDHochladen, err)
		return
	}
	datei, err := leseLUSDDatei(r)
	if err != nil {
		meldung := lusdDateiMeldung(err)
		meldeAbweisung(r, meldung)
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldung, err)
		return
	}
	lauf := lusd.Lauf{Anwenden: uebernehmen, MassenabgangBestaetigt: uebernehmen && r.FormValue("confirm_graduates") == "true"}
	var klassenVorher []repository.KlasseImPlan
	if uebernehmen {
		if lauf.Umbenennungen, err = leseUmbenennungsWahl(r.FormValue("umbenennungen")); err != nil {
			meldeAbweisung(r, meldungUmbenennungUnlesbar)
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungUmbenennungUnlesbar, err)
			return
		}
		klassenVorher = t.ladeKlassenVorDemImport(r)
	}
	if claims, ok := auth.ClaimsAusKontext(r.Context()); ok {
		lauf.KontoID = claims.KontoID
	}
	// Karenzzeit und Konten vor der Transaktion des Laufs lesen: Sie sind kein Teil des Bestands,
	// den der Lauf ändert.
	lauf.KarenzTage = t.abgaengerKarenzTage(r.Context())
	lauf.SchulDomain = auth.SelbstanmeldeDomain()
	if lauf.Konten, err = t.ladeKontenFuerKlassenleitungen(r.Context()); err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	res, err := lusd.FuehreAus(r.Context(), t.DB.Pool, datei, lauf)
	if err != nil {
		status, meldung := lusdLaufFehler(err)
		// Ein Serverfehler steht schon als Fehler im Log (apierrors), die Abweisung als Warnung.
		if status != http.StatusInternalServerError {
			meldeAbweisung(r, meldung)
		}
		apierrors.AntworteFehlerMitMeldung(w, status, meldung, err)
		return
	}
	if uebernehmen {
		// Der Import ist der einzige Weg, der Schülernamen unumkehrbar anonymisiert. Ins
		// Protokoll gehen Akteur, Modus und Zähler, keine Namen.
		t.protokolliereLUSDImport(r, res, lauf.MassenabgangBestaetigt)
		t.gleicheLMFPlaeneAb(r, klassenVorher)
		// Klassen und Namen ändern sich, die Vormerkungen der Abgänger fallen weg, und der Nächste
		// rückt nach: Jede offene Akte lädt neu, einmal, auch für Fristen aus dem LMF-Plan.
		t.MeldeAusleihAenderung("")
	}
	tuer.AntworteJSON(w, http.StatusOK, res)
}

// meldeAbweisung schreibt einen abgewiesenen Abgleich als Warnung ins Log: Den Grund sieht sonst
// nur, wer den Abgleich gerade macht, und mit dem Schalter alarm_warnungen nennt ihn die
// Alarm-Mail. Der Grund ist der Satz der Antwort; er nennt Zeile, Blatt, Spalte oder Zahlen,
// keine Namen.
func meldeAbweisung(r *http.Request, grund string) {
	slog.Warn("LUSD-Abgleich abgewiesen", "route", r.Pattern, "fehler", grund)
}

// lusdHoechstens ist die Grenze für die Datei aus der LUSD: 20 MB. Ein Bericht mit allen 150
// Spalten und mehreren Zeilen je Schüler wiegt bei 3.000 Schülern knapp 11 MB.
const lusdHoechstens = 20 << 20

// Sätze zum Hochladen und Lesen der Datei aus der LUSD.
const (
	meldungLUSDHochladen       = "Die Datei ließ sich nicht hochladen. Möglich sind CSV und .xlsx bis 20 MB."
	meldungLUSDDateiFehlt      = "Bitte die Exportdatei aus der LUSD auswählen"
	meldungLUSDDateiUnlesbar   = "Die Datei ließ sich nicht lesen"
	meldungUmbenennungUnlesbar = "Die Auswahl der Umbenennungen ließ sich nicht lesen. Bitte die Vorschau neu laden."
)

// lusdDateiMeldung nennt zu einer Datei, die sich nicht lesen lässt, einen Satz mit Anleitung:
// fehlende Datei, altes Excel-Format, fehlende Pflichtspalte, leere Datei oder die Zeile, an der
// das Lesen scheiterte.
func lusdDateiMeldung(err error) string {
	var spalte *lusd.PflichtspalteFehler
	var zeile *lusd.ZeileFehler
	var zuViele *csvutil.ZuVieleZeilen
	switch {
	case errors.As(err, &zuViele):
		return zuViele.Meldung()
	case errors.Is(err, http.ErrMissingFile):
		return meldungLUSDDateiFehlt
	case errors.As(err, &spalte):
		return fmt.Sprintf("In der Kopfzeile fehlt die Pflichtspalte „%s“. Ist das die Exportdatei aus der LUSD?", spalte.Spalte)
	case errors.Is(err, lusd.ErrAltesExcel):
		return "Die Datei hat das alte Excel-Format .xls. " +
			"Bitte in Excel „Speichern unter“ → .xlsx oder CSV wählen und erneut hochladen."
	case errors.Is(err, csvutil.ErrKodierung):
		return csvutil.MeldungKodierung
	case errors.As(err, &zeile):
		return lusdZeilenMeldung(zeile)
	case errors.Is(err, lusd.ErrDateiLeer):
		return "Die Datei ist leer"
	case errors.Is(err, lusd.ErrKeinBlatt):
		return "Die Excel-Datei enthält kein Blatt mit Daten"
	case errors.Is(err, lusd.ErrExcelUnlesbar):
		return "Die Excel-Datei ließ sich nicht öffnen. Bitte als .xlsx oder CSV neu speichern."
	}
	return meldungLUSDDateiUnlesbar
}

// lusdZeilenMeldung nennt die Zeilen, an denen das Lesen scheiterte, und was dort fehlt.
func lusdZeilenMeldung(zeile *lusd.ZeileFehler) string {
	switch {
	case errors.Is(zeile, lusd.ErrPflichtfeldLeer):
		return fmt.Sprintf("In %s ist Vorname, Nachname oder Klasse leer", fundstellenText(zeile))
	case errors.Is(zeile, lusd.ErrGeburtsdatumFehlt):
		return fmt.Sprintf("In %s fehlt das Geburtsdatum oder ist unlesbar. Ohne LUSD-ID ordnen Name und "+
			"Geburtsdatum die Zeile zu, deshalb muss es in jeder Zeile stehen.", fundstellenText(zeile))
	case errors.Is(zeile, lusd.ErrNameMitErsatzzeichen):
		return fmt.Sprintf("In %s steht im Namen ein Fragezeichen. Excel setzt es beim Speichern als „CSV“ "+
			"für Buchstaben wie ş oder ł. Bitte als Excel-Arbeitsmappe oder als „CSV UTF-8“ speichern und "+
			"erneut hochladen.", fundstellenText(zeile))
	}
	// Unlesbar ist nur eine Zeile einer CSV-Datei; sie hat kein Blatt.
	return fmt.Sprintf("Zeile %d der Datei ist nicht lesbar", zeile.Zeile)
}

// fundstellenText zählt die Zeilen eines Fehlers auf, höchstens zwanzig; der Rest steht als Zahl da.
func fundstellenText(zeile *lusd.ZeileFehler) string {
	const hoechstens = 20
	stellen := []string{fundstelleText(zeile.Fundstelle)}
	for _, f := range zeile.Weitere {
		text := strconv.Itoa(f.Zeile)
		if f.Blatt != "" {
			text = fundstelleText(f)
		}
		stellen = append(stellen, text)
	}
	switch rest := len(stellen) - hoechstens; {
	case rest == 1:
		stellen = append(stellen[:hoechstens], "einer weiteren")
	case rest > 1:
		stellen = append(stellen[:hoechstens], betrag.Ganzzahl(rest)+" weiteren")
	}
	letzte := len(stellen) - 1
	if letzte == 0 {
		return stellen[0]
	}
	return strings.Join(stellen[:letzte], ", ") + " und " + stellen[letzte]
}

// fundstelleText nennt eine Zeile so, wie das Sekretariat sie in seiner Datei findet; in einer
// Mappe mit mehreren Blättern steht das Blatt dabei, weil jedes Blatt bei Zeile 1 beginnt.
func fundstelleText(f lusd.Fundstelle) string {
	if f.Blatt == "" {
		return fmt.Sprintf("Zeile %d", f.Zeile)
	}
	return fmt.Sprintf("Zeile %d im Blatt „%s“", f.Zeile, f.Blatt)
}

// lusdLaufFehler ordnet den Fehler eines Laufs ein und nennt den Satz dazu: Der Massenabgang
// wartet auf eine Bestätigung (409), eine überholte Umbenennungs-Auswahl ist eine Fehleingabe
// (400), alles andere ein Serverfehler ohne eigenen Satz.
func lusdLaufFehler(err error) (status int, meldung string) {
	var massenabgang *lusd.MassenabgangFehler
	var wahl *lusd.UmbenennungUngueltigFehler
	switch {
	case errors.As(err, &massenabgang):
		return http.StatusConflict, fmt.Sprintf("%s von %s aktiven Schülern würden zu Ehemaligen, die Schwelle liegt bei %d%%. "+
			"Bitte die Datei prüfen. Ist der Massenabgang zum Schuljahreswechsel beabsichtigt, den Import mit "+
			"Bestätigung wiederholen.", betrag.Ganzzahl(massenabgang.Abgaenger), betrag.Ganzzahl(massenabgang.Aktive), massenabgang.SchwelleProzent)
	case errors.As(err, &wahl):
		return http.StatusBadRequest, fmt.Sprintf("Die Zuordnung für %s ist nicht mehr gültig. Bitte die Vorschau neu laden.", fundstelleText(wahl.Fundstelle))
	}
	return http.StatusInternalServerError, ""
}

// leseUmbenennungsWahl liest das Formularfeld `umbenennungen` (JSON-Liste aus Zeile +
// schueler_id). Leer heißt: keine Paare bestätigt.
func leseUmbenennungsWahl(roh string) ([]lusd.UmbenennungWahl, error) {
	if strings.TrimSpace(roh) == "" {
		return nil, nil
	}
	var wahl []lusd.UmbenennungWahl
	if err := json.Unmarshal([]byte(roh), &wahl); err != nil {
		return nil, err
	}
	return wahl, nil
}

// LUSDVorschau liest die CSV und liefert die Vorschau der Änderungen.
func (t *Tueren) LUSDVorschau() http.HandlerFunc { return t.lusdTuer(false) }

// LUSDImport liest die CSV und übernimmt die Änderungen in einer Transaktion.
// Ab der Schwelle des Massenabgangs (lusd.MassenabgangFehler) verlangt er das Formularfeld
// confirm_graduates=true (HTTP 409 sonst) — zweite, bewusste Bestätigung.
func (t *Tueren) LUSDImport() http.HandlerFunc { return t.lusdTuer(true) }

func zaehleBestaetigte(paare []lusd.VorschauUmbenennung) int {
	n := 0
	for _, p := range paare {
		if p.Bestaetigt {
			n++
		}
	}
	return n
}

// protokolliereLUSDImport schreibt den übernehmenden Lauf ins Protokoll der Verwaltung:
// Modus, Zähler je Kategorie und ob der Massenabgang bestätigt wurde. Ohne Namen.
func (t *Tueren) protokolliereLUSDImport(r *http.Request, res *lusd.Vorschau, massenabgangBestaetigt bool) {
	if res == nil {
		return
	}
	klassen, ohneKonto := []string{}, 0
	if k := res.Klassenleitungen; k != nil {
		for _, geaendert := range k.Geaendert {
			klassen = append(klassen, geaendert.Klasse)
		}
		ohneKonto = len(k.OhneKonto)
	}
	t.ProtokolliereVerwaltung(r.Context(), "LUSD_IMPORT", map[string]any{
		"modus":                    res.Modus,
		"zeilen":                   res.ZeilenInDatei,
		"neu":                      len(res.Neuzugaenge),
		"klassenwechsel":           len(res.Klassenwechsel),
		"adoptionen":               len(res.Adoptionen),
		"rueckkehrer":              len(res.Rueckkehrer),
		"abgaenger":                len(res.Abgaenger),
		"nicht_im_export":          len(res.NichtImExport),
		"nicht_abgleichbar":        len(res.NichtAbgleichbar),
		"mehrdeutig":               len(res.Mehrdeutig),
		"dubletten_abweichend":     len(res.DublettenAbweichend),
		"umbenennungen_bestaetigt": zaehleBestaetigte(res.Umbenennungen),
		// Aufgerückt wird nur, wenn die Datei die Klassen des neuen Schuljahrs trug.
		"klassenleitungen_versetzt":   res.Klassenleitungswechsel.Versetzt,
		"klassenleitungen_entfernt":   res.Klassenleitungswechsel.Entfernt,
		"klassenleitungen_konflikte":  res.Klassenleitungswechsel.Konflikte,
		"klassenleitungen_aus_datei":  klassen,
		"klassenleitungen_ohne_konto": ohneKonto,
		"karenz_tage":                 res.KarenzTage,
		"massenabgang_bestaetigt":     massenabgangBestaetigt,
	})
}

// aktionLMFPlanAbgeglichen steht im Protokoll, wenn der Abgleich einen LMF-Plan angepasst hat.
const aktionLMFPlanAbgeglichen = "LMF_PLAN_ABGEGLICHEN"

// ladeKlassenVorDemImport liest die Klassen mit Schülern vor dem Lauf: Aus den LMF-Plänen nimmt der
// Abgleich danach nur Klassen, die dieser Import geleert hat. Ein Lesefehler steht im Log; der
// Abgleich nimmt dann keine Klasse heraus und setzt neue trotzdem ein.
func (t *Tueren) ladeKlassenVorDemImport(r *http.Request) []repository.KlasseImPlan {
	klassen, err := repository.NewLMFAbfragen(t.DB.Pool).LadeKlassenMitSchuelern(r.Context())
	if err != nil {
		slog.Error("Klassen vor dem LUSD-Abgleich nicht gelesen", "fehler", err)
	}
	return klassen
}

// gleicheLMFPlaeneAb passt nach einem übernommenen Abgleich die LMF-Pläne an die Klassen an
// (service.GleicheLMFPlaeneAb) und schreibt jede Änderung ins Protokoll: Sie verschiebt Zeiten und
// beim Büchertausch Fristen, ohne dass jemand gespeichert hat. Der Import ist dann schon
// geschrieben und gilt; ein Fehler am Plan steht im Log, und die Antwort bleibt die des Imports.
// Neue Klassen setzt dann der nächste Abgleich ein; eine geleerte kennt er nicht mehr, sie steht bis
// zum Herausnehmen im Planer da. Der Plan folgt auch, wenn der Browser die Antwort nicht mehr abwartet.
func (t *Tueren) gleicheLMFPlaeneAb(r *http.Request, klassenVorher []repository.KlasseImPlan) {
	ctx := context.WithoutCancel(r.Context())
	abgleiche, err := service.GleicheLMFPlaeneAb(ctx, t.DB.Pool, t.Jetzt(), klassenVorher)
	if err != nil {
		slog.Error("LMF-Plan nach dem LUSD-Abgleich nicht angepasst", "fehler", err)
	}
	if len(abgleiche) == 0 {
		return
	}
	for _, a := range abgleiche {
		t.ProtokolliereVerwaltung(ctx, aktionLMFPlanAbgeglichen, map[string]any{
			"art":               a.Art,
			"plan_id":           a.PlanID,
			"eingeplant":        a.Eingeplant,
			"herausgenommen":    a.Herausgenommen,
			"fristen_angepasst": a.FristenAngepasst,
		})
	}
	// Die Akten, auch die mit verschobener Frist, meldet der Import danach selbst.
	t.MeldeLMFPlanAenderung(0)
}
