package auskunft

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/leserart"
	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/phpdave11/gofpdf"
)

const (
	dsgvoDatumFormat = "02.01.2006"
	dsgvoZeitFormat  = "02.01.2006, 15:04 Uhr"
)

// ErzeugeBlatt setzt die Auskunft als PDF, aus demselben Objekt, das die Tür als
// JSON ausliefert: Das Blatt nennt, was die abgerufene Auskunft nennt.
func ErzeugeBlatt(a Antwort, schule pdf.SchuleInfo) ([]byte, error) {
	p := pdfzeichen.NewDokument()
	p.SetMargins(20, 20, 20)
	p.SetAutoPageBreak(true, 20)
	tr := pdfzeichen.Ersetze
	p.AddPage()

	dsgvoKopf(p, tr, schule, a)
	dsgvoStammdatenAbschnitt(p, tr, &a.Stammdaten)
	dsgvoFotoAbschnitt(p, tr, a.Foto)
	dsgvoAusleihAbschnitt(p, tr, a.Ausleihen)
	dsgvoSchadensAbschnitt(p, tr, a.Schadensfaelle)
	dsgvoVormerkAbschnitt(p, tr, a.Vormerkungen)
	dsgvoBescheidAbschnitt(p, tr, a.Bescheide)
	dsgvoNachbuchAbschnitt(p, tr, a.NachbuchMeldungen)
	dsgvoProtokollAbschnitt(p, tr, a.ProtokollEintraege)
	dsgvoVerwaltungAbschnitt(p, tr, a.Verwaltung)
	dsgvoKontoAbschnitt(p, tr, a.Zugangskonto)
	dsgvoFruehereKontenAbschnitt(p, tr, a.FruehereZugangskonten)
	dsgvoVerarbeitungAbschnitt(p, tr, a.Verarbeitungsangaben)

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func dsgvoKopf(p *gofpdf.Fpdf, tr func(string) string, schule pdf.SchuleInfo, a Antwort) {
	p.SetFont(pdfzeichen.Schrift, "B", 14)
	p.Cell(0, 8, tr(schule.Kopfname()))
	p.Ln(7)
	p.SetFont(pdfzeichen.Schrift, "", 8)
	p.SetTextColor(100, 100, 100)
	p.Cell(0, 4, tr(schule.Anschriftzeile()))
	p.SetTextColor(0, 0, 0)
	p.Ln(11)

	p.SetFont(pdfzeichen.Schrift, "B", 16)
	p.Cell(0, 10, tr(a.Art))
	p.Ln(9)
	p.SetFont(pdfzeichen.Schrift, "", 10)
	p.SetTextColor(90, 90, 90)
	// Ein Kollege hat keine Klasse; bei ihm steht die Art des Lesers in der Klammer.
	st := a.Stammdaten
	zuordnung := "Klasse " + st.Klasse
	if st.Klasse == "" {
		zuordnung = dsgvoLeserart(st.Art)
	}
	p.Cell(0, 6, tr(fmt.Sprintf("Betroffene Person: %s %s, %s", st.Vorname, st.Nachname, zuordnung)))
	p.Ln(5)
	p.Cell(0, 6, tr("Erstellt am: "+dsgvoZeit(a.ErstelltAm)))
	p.SetTextColor(0, 0, 0)
	p.Ln(9)
	p.SetFont(pdfzeichen.Schrift, "", 9)
	p.MultiCell(0, 5, tr("Diese Auskunft enthält alle zu der oben genannten Person in diesem System "+
		"gespeicherten personenbezogenen Daten sowie die Pflichtangaben nach Art. 15 Abs. 1 DSGVO."), "", "L", false)
}

func dsgvoStammdatenAbschnitt(p *gofpdf.Fpdf, tr func(string) string, st *Stammdaten) {
	dsgvoAbschnitt(p, tr, "1. Stammdaten")
	dsgvoZeile(p, tr, "Interne ID", st.ID)
	// Jedes Feld hat hier seine Zeile; TestBlatt_DrucktJedesStammdatenfeld liest den Quelltext.
	dsgvoZeile(p, tr, "Art des Lesers", dsgvoLeserart(st.Art))
	dsgvoZeile(p, tr, "Ausweisnummer", st.BarcodeID)
	dsgvoZeile(p, tr, "Vorname", st.Vorname)
	dsgvoZeile(p, tr, "Nachname", st.Nachname)
	dsgvoZeile(p, tr, "Klasse", st.Klasse)
	dsgvoZeile(p, tr, "Geburtsdatum", dsgvoTextOderStrich(st.Geburtsdatum))
	dsgvoZeile(p, tr, "Schuleintritt", dsgvoTextOderStrich(st.SchulEintrittAm))
	dsgvoZeile(p, tr, "Abgangsjahr", fmt.Sprint(st.AbgaengerJahr))
	dsgvoZeile(p, tr, "Ehemalig seit", dsgvoZeitOderStrich(st.AbgaengerSeit))
	dsgvoZeile(p, tr, "Letzter abgeschlossener Vorgang", dsgvoZeitOderStrich(st.LetzterVorgangAm))
	dsgvoZeile(p, tr, "LUSD-ID", dsgvoTextOderStrich(st.LUSDID))
	dsgvoZeile(p, tr, "Zuletzt im LUSD-Export bestätigt", dsgvoZeitOderStrich(st.LUSDBestaetigtAm))
	dsgvoZeile(p, tr, "Anonymisiert am", dsgvoZeitOderStrich(st.AnonymisiertAm))
	dsgvoZeile(p, tr, "Straße und Hausnummer", strings.TrimSpace(st.Strasse+" "+st.Hausnummer))
	dsgvoZeile(p, tr, "PLZ und Ort", strings.TrimSpace(st.Plz+" "+st.Ort))
	dsgvoZeile(p, tr, "Eltern-E-Mail", st.ElternEmail)
	dsgvoZeile(p, tr, "Telefon", st.Telefon)
	dsgvoZeile(p, tr, "Bemerkung", st.Bemerkung)
	for _, zeile := range altdatenZeilen(st.Altdaten) {
		dsgvoZeile(p, tr, "Aus der bisherigen Bibliothekssoftware: "+zeile.Tabelle, zeile.Werte)
	}
	dsgvoZeile(p, tr, "Gesperrt", dsgvoJaNein(st.IstGesperrt))
	dsgvoZeile(p, tr, "Manuell gesperrt", dsgvoJaNein(st.IstVonHandGesperrt))
	dsgvoZeile(p, tr, "Sperrgrund", dsgvoTextOderStrich(st.Sperrgrund))
	dsgvoZeile(p, tr, "Ehemalig", dsgvoJaNein(st.IstAbgaenger))
	dsgvoZeile(p, tr, "Erfasst am", dsgvoZeit(st.ErstelltAm))
	dsgvoZeile(p, tr, "Zuletzt geändert", dsgvoZeit(st.AktualisiertAm))
	if st.GeloeschtAm != nil {
		dsgvoZeile(p, tr, "Im Papierkorb seit", dsgvoZeit(*st.GeloeschtAm))
	}
	// Die Anmeldedaten selbst stehen nicht hier, sondern in Abschnitt 10 (sie gehören zum
	// Konto, nicht zum Leser); dass es eines gibt, ist aber eine Angabe über diese Person.
	dsgvoZeile(p, tr, "Zugangskonto vorhanden", dsgvoJaNein(st.HatZugangskonto))
	dsgvoZeile(p, tr, "Von einem ähnlichen Leser unterschieden am", dsgvoZeitenOderStrich(st.NichtDoppeltAm))
}

// dsgvoLeserart schreibt die gespeicherte Art aus. Der Wert steht so in der Datenbank
// (leser.art); ein unbekannter bleibt unverändert stehen, statt still zu verschwinden.
func dsgvoLeserart(art string) string {
	switch art {
	case "schueler":
		return "Schülerin oder Schüler"
	case "lehrkraft":
		return "Lehrkraft"
	case "liv":
		return "Lehrkraft im Vorbereitungsdienst"
	case "uplus":
		return "Vertretungskraft im Programm U-plus"
	case "fachbereich":
		return "Sammelkonto eines Fachbereichs"
	}
	// Praktikum und Sekretariat heißen hier wie in der Leserdatei.
	return leserart.Bezeichnung(art)
}

func dsgvoFotoAbschnitt(p *gofpdf.Fpdf, tr func(string) string, foto Foto) {
	dsgvoAbschnitt(p, tr, "2. Ausweisfoto")
	dsgvoZeile(p, tr, "Vorhanden", dsgvoJaNein(foto.Vorhanden))
	if foto.AktualisiertAm != nil {
		dsgvoZeile(p, tr, "Aktualisiert am", dsgvoZeit(*foto.AktualisiertAm))
	}
	dsgvoZeile(p, tr, "Hinweis", foto.Hinweis)
}

func dsgvoSchadensAbschnitt(p *gofpdf.Fpdf, tr func(string) string, schaeden []Schadensfall) {
	dsgvoAbschnitt(p, tr, fmt.Sprintf("4. Schadens- und Verlustfälle: %d", len(schaeden)))
	if len(schaeden) == 0 {
		dsgvoLeer(p, tr)
		return
	}
	for _, f := range schaeden {
		status := "offen"
		if f.IstBezahlt {
			status = "bezahlt"
		}
		// Eine Stornierung steht mit Zeitpunkt und Grund da und geht dem Zahlstatus vor.
		if f.StorniertAm != nil {
			status = "storniert am " + dsgvoDatum(*f.StorniertAm)
			if f.Stornierungsgrund != nil && *f.Stornierungsgrund != "" {
				status += " (Grund: " + *f.Stornierungsgrund + ")"
			}
		}
		dsgvoEintragTitel(p, tr, f.Beschreibung)
		dsgvoEintragZeile(p, tr, fmt.Sprintf("Betrag: %s EUR · Status: %s · gemeldet: %s",
			dsgvoBetrag(f.Betrag), status, dsgvoDatum(f.ErstelltAm)))
	}
}

func dsgvoVormerkAbschnitt(p *gofpdf.Fpdf, tr func(string) string, vormerkungen []Vormerkung) {
	dsgvoAbschnitt(p, tr, fmt.Sprintf("5. Vormerkungen: %d", len(vormerkungen)))
	if len(vormerkungen) == 0 {
		dsgvoLeer(p, tr)
		return
	}
	for _, v := range vormerkungen {
		dsgvoEintragTitel(p, tr, v.Titel)
		dsgvoEintragZeile(p, tr, fmt.Sprintf("Status: %s · erstellt: %s%s",
			v.Status, dsgvoDatum(v.ErstelltAm), dsgvoNotiz(v.Notiz)))
	}
}

// dsgvoBescheidAbschnitt nennt die Schadensersatz-Bescheide, die an diese Person gerichtet
// waren. Die Positionen stehen als Schadensfälle in Abschnitt 4; hier steht der Brief selbst
// mit Nummer, Frist, Summe und Zustand.
func dsgvoBescheidAbschnitt(p *gofpdf.Fpdf, tr func(string) string, bescheide []Bescheid) {
	dsgvoAbschnitt(p, tr, fmt.Sprintf("6. Schadensersatz-Bescheide: %d", len(bescheide)))
	if len(bescheide) == 0 {
		dsgvoLeer(p, tr)
		return
	}
	for _, b := range bescheide {
		dsgvoEintragTitel(p, tr, "Bescheid "+b.Referenznummer)
		dsgvoEintragZeile(p, tr, fmt.Sprintf("vom %s · Frist: %s · Betrag: %s EUR · Status: %s",
			dsgvoDatum(b.BriefDatum), dsgvoDatum(b.FristBis),
			dsgvoBetrag(b.Gesamtbetrag), b.Status))
	}
}

// dsgvoNachbuchAbschnitt nennt die Nachbuch-Meldungen, in denen die Person steht: Die Theke
// hat ohne Netz gescannt, und beim späteren Buchen wich das Ergebnis vom Scan ab. Eine Meldung
// nennt keine andere Person, nur die Rolle, in der diese hier beteiligt war.
func dsgvoNachbuchAbschnitt(p *gofpdf.Fpdf, tr func(string) string, meldungen []NachbuchMeldung) {
	dsgvoAbschnitt(p, tr, fmt.Sprintf("7. Meldungen zu Buchungen nach einem Netzausfall: %d", len(meldungen)))
	if len(meldungen) == 0 {
		dsgvoLeer(p, tr)
		return
	}
	for _, m := range meldungen {
		ergebnis := dsgvoNachbuchErgebnis(m.Ergebnis)
		dsgvoEintragTitel(p, tr, ergebnis)
		grund := ""
		if m.Grund != nil && *m.Grund != "" && *m.Grund != ergebnis {
			grund = " · Grund: " + *m.Grund
		}
		bearbeitet := "noch nicht bearbeitet"
		if m.QuittiertAm != nil {
			bearbeitet = "bearbeitet am " + dsgvoDatum(*m.QuittiertAm)
		}
		dsgvoEintragZeile(p, tr, fmt.Sprintf("Buch: %s · gescannt: %s · beteiligt als %s%s · %s",
			dsgvoWertOderStrich(m.Barcode), dsgvoZeit(m.GescanntAm),
			dsgvoNachbuchRolle(m.Rolle), grund, bearbeitet))
	}
}

// dsgvoNachbuchErgebnis schreibt das Ergebniswort der Nachbuch-Tür aus, mit demselben
// Wortlaut wie die Meldungsliste der Bibliothek (NachbuchMeldungen.svelte). Ein unbekanntes
// Wort bleibt stehen, statt still zu verschwinden.
func dsgvoNachbuchErgebnis(ergebnis string) string {
	switch ergebnis {
	case repository.NachbuchUmgebucht:
		return "lag bei jemand anderem, dort zurückgenommen und neu ausgeliehen"
	case repository.NachbuchNurReaktiviert:
		return "Buch war abgeschrieben und ist wieder im Umlauf"
	case repository.NachbuchNichtGebucht:
		return "nicht gebucht"
	case repository.NachbuchVeraltet:
		return "nicht gebucht, weil es schon eine neuere Buchung gab"
	case repository.NachbuchBereitsAusgeliehen:
		return "war schon ausgeliehen"
	case repository.NachbuchZurueckgegeben:
		return "zurückgegeben"
	case repository.NachbuchAusgeliehen:
		return "ausgeliehen"
	}
	return ergebnis
}

// dsgvoNachbuchRolle sagt, als wer die Person an der Meldung beteiligt war; die Abfrage setzt
// das Wort (repository.LadeDSGVONachbuchMeldungen). Ein unbekannter Wert bleibt stehen.
func dsgvoNachbuchRolle(rolle string) string {
	switch rolle {
	case "ausleiher":
		return "ausleihende Person"
	case "vorbesitzer":
		return "zuvor ausleihende Person"
	}
	return rolle
}

func dsgvoVerarbeitungAbschnitt(p *gofpdf.Fpdf, tr func(string) string, va Verarbeitungsangaben) {
	dsgvoAbschnitt(p, tr, "11. Angaben zur Verarbeitung (Art. 15 Abs. 1 DSGVO)")
	dsgvoAbsatz(p, tr, "Verarbeitungszwecke", strings.Join(va.Zwecke, "; "))
	dsgvoAbsatz(p, tr, "Rechtsgrundlage", va.Rechtsgrundlage)
	dsgvoAbsatz(p, tr, "Empfänger", va.Empfaenger)
	dsgvoAbsatz(p, tr, "Speicherdauer", va.Speicherdauer)
	dsgvoAbsatz(p, tr, "Herkunft der Daten", va.Herkunft)
	dsgvoAbsatz(p, tr, "Betroffenenrechte", va.Betroffenenrechte)
}

// ── Layout-Helfer ────────────────────────────────────────────────────────────

// dsgvoAbschnitt schreibt eine Abschnittsüberschrift mit Trennlinie.
func dsgvoAbschnitt(p *gofpdf.Fpdf, tr func(string) string, titel string) {
	p.Ln(5)
	p.SetFont(pdfzeichen.Schrift, "B", 12)
	p.SetTextColor(30, 30, 30)
	p.Cell(0, 8, tr(titel))
	p.Ln(9)
	y := p.GetY()
	p.SetDrawColor(200, 200, 200)
	p.Line(20, y, 190, y)
	p.Ln(3)
	p.SetTextColor(0, 0, 0)
}

// dsgvoZeile schreibt eine Bezeichnung und ihren Wert nebeneinander. Beide brechen in ihrer
// Spalte um: Eine lange Bezeichnung lief sonst in den Wert hinein. Die Zeile beginnt auf der
// nächsten Seite, wenn sie nicht mehr ganz auf diese passt.
func dsgvoZeile(p *gofpdf.Fpdf, tr func(string) string, bezeichnung, wert string) {
	const spalte, abstand, luft = 55.0, 4.5, 1.5
	links, _, rechts, _ := p.GetMargins()
	seitenBreite, seitenHoehe := p.GetPageSize()
	_, unten := p.GetAutoPageBreak()
	text := dsgvoWertOderStrich(wert)
	p.SetFont(pdfzeichen.Schrift, "B", 9)
	zeilen := len(p.SplitText(tr(bezeichnung), spalte))
	p.SetFont(pdfzeichen.Schrift, "", 9)
	zeilen = max(zeilen, len(p.SplitText(tr(text), seitenBreite-links-rechts-spalte)))
	hoehe := float64(zeilen)*abstand + luft
	if p.GetY()+hoehe > seitenHoehe-unten {
		p.AddPage()
	}
	y, seite := p.GetY(), p.PageNo()
	p.SetXY(links, y+luft/2)
	p.SetFont(pdfzeichen.Schrift, "B", 9)
	p.MultiCell(spalte, abstand, tr(bezeichnung), "", "L", false)
	untenBezeichnung := p.GetY()
	p.SetXY(links+spalte, y+luft/2)
	p.SetFont(pdfzeichen.Schrift, "", 9)
	p.MultiCell(0, abstand, tr(text), "", "L", false)
	// Ein Wert länger als eine Seite läuft auf der nächsten weiter; die Zeile danach folgt ihm dort.
	ende := p.GetY()
	if p.PageNo() == seite {
		ende = max(ende, untenBezeichnung)
	}
	p.SetXY(links, ende+luft/2)
}

// dsgvoAbsatz schreibt einen fetten Titel über einem umbrechenden Fließtext.
func dsgvoAbsatz(p *gofpdf.Fpdf, tr func(string) string, bezeichnung, text string) {
	p.SetFont(pdfzeichen.Schrift, "B", 9)
	p.MultiCell(0, 5, tr(bezeichnung), "", "L", false)
	p.SetFont(pdfzeichen.Schrift, "", 9)
	p.MultiCell(0, 5, tr(text), "", "L", false)
	p.Ln(2)
}

// dsgvoEintragTitel/-Zeile rendern einen Listeneintrag (fetter Titel + graue Detailzeile).
func dsgvoEintragTitel(p *gofpdf.Fpdf, tr func(string) string, titel string) {
	p.SetFont(pdfzeichen.Schrift, "B", 9)
	p.MultiCell(0, 5, tr(dsgvoWertOderStrich(titel)), "", "L", false)
}

func dsgvoEintragZeile(p *gofpdf.Fpdf, tr func(string) string, text string) {
	p.SetFont(pdfzeichen.Schrift, "", 8)
	p.SetTextColor(90, 90, 90)
	p.MultiCell(0, 5, tr(text), "", "L", false)
	p.SetTextColor(0, 0, 0)
	p.Ln(1)
}

func dsgvoLeer(p *gofpdf.Fpdf, tr func(string) string) {
	p.SetFont(pdfzeichen.Schrift, "I", 9)
	p.SetTextColor(120, 120, 120)
	p.MultiCell(0, 5, tr("Keine Einträge vorhanden."), "", "L", false)
	p.SetTextColor(0, 0, 0)
}

func dsgvoTextOderStrich(s *string) string {
	if s == nil {
		return "–"
	}
	return dsgvoWertOderStrich(*s)
}

func dsgvoWertOderStrich(s string) string {
	if strings.TrimSpace(s) == "" {
		return "–"
	}
	return s
}

// dsgvoZeit und dsgvoDatum schreiben einen Zeitpunkt in der Schulzeitzone. Aus der Datenbank
// kommt er über pgx in der Zone des Prozesses an (time.Local), und der Container läuft in UTC:
// Ohne das Umrechnen stünde ein Vorgang kurz nach Mitternacht am Vortag. Ein reines Datum
// (DATE, Mitternacht UTC) bleibt derselbe Tag, weil Berlin vor UTC liegt.
func dsgvoZeit(t time.Time) string {
	return t.In(schulzeit.Zone()).Format(dsgvoZeitFormat)
}

func dsgvoDatum(t time.Time) string {
	return t.In(schulzeit.Zone()).Format(dsgvoDatumFormat)
}

// dsgvoZeitOderStrich liefert den Zeitpunkt oder einen Strich, wie dsgvoTextOderStrich für Texte.
func dsgvoZeitOderStrich(t *time.Time) string {
	if t == nil {
		return "–"
	}
	return dsgvoZeit(*t)
}

func dsgvoJaNein(b bool) string {
	if b {
		return "Ja"
	}
	return "Nein"
}

func dsgvoNotiz(n *string) string {
	if n == nil || *n == "" {
		return ""
	}
	return " · Notiz: " + *n
}
