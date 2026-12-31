package auskunft

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/leserart"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

const (
	dsgvoDatumFormat = "02.01.2006"
	dsgvoZeitFormat  = "02.01.2006, 15:04 Uhr"
)

// ErzeugeBlatt setzt die Auskunft als PDF, aus demselben Objekt, das die Tür als
// JSON ausliefert: Das Blatt nennt, was die abgerufene Auskunft nennt.
func ErzeugeBlatt(a Antwort, schule pdf.SchuleInfo) ([]byte, error) {
	name := strings.TrimSpace(a.Stammdaten.Vorname + " " + a.Stammdaten.Nachname)
	b := pdf.NewAuskunftBlatt(schule, a.Art, "Stand: "+dsgvoZeit(a.ErstelltAm), name, a.Stammdaten.Klasse)
	b.ZeichneHinweis("Diese Auskunft enthält alle zu der oben genannten Person in diesem System " +
		"gespeicherten personenbezogenen Daten sowie die Pflichtangaben nach Art. 15 Abs. 1 DSGVO.")

	dsgvoStammdatenAbschnitt(b, &a.Stammdaten)
	dsgvoFotoAbschnitt(b, a.Foto)
	dsgvoAusleihAbschnitt(b, a.Ausleihen)
	dsgvoSchadensAbschnitt(b, a.Schadensfaelle)
	dsgvoVormerkAbschnitt(b, a.Vormerkungen)
	dsgvoBescheidAbschnitt(b, a.Bescheide)
	dsgvoNachbuchAbschnitt(b, a.NachbuchMeldungen)
	dsgvoProtokollAbschnitt(b, a.ProtokollEintraege)
	dsgvoVerwaltungAbschnitt(b, a.Verwaltung)
	dsgvoKontoAbschnitt(b, a.Zugangskonto)
	dsgvoFruehereKontenAbschnitt(b, a.FruehereZugangskonten)
	dsgvoVerarbeitungAbschnitt(b, a.Verarbeitungsangaben)
	return b.Bytes()
}

func dsgvoStammdatenAbschnitt(b *pdf.AuskunftBlatt, st *Stammdaten) {
	b.ZeichneAbschnitt("1. Stammdaten")
	dsgvoZeile(b, "Interne ID", st.ID)
	// Jedes Feld hat hier seine Zeile; TestBlatt_DrucktJedesStammdatenfeld liest den Quelltext.
	dsgvoZeile(b, "Art des Lesers", dsgvoLeserart(st.Art))
	dsgvoZeile(b, "Ausweisnummer", st.BarcodeID)
	dsgvoZeile(b, "Vorname", st.Vorname)
	dsgvoZeile(b, "Nachname", st.Nachname)
	dsgvoZeile(b, "Klasse", st.Klasse)
	dsgvoZeile(b, "Geburtsdatum", dsgvoTagOderStrich(st.Geburtsdatum))
	dsgvoZeile(b, "Schuleintritt", dsgvoTagOderStrich(st.SchulEintrittAm))
	abgangsjahr := "–"
	if st.AbgaengerJahr != 0 {
		abgangsjahr = fmt.Sprint(st.AbgaengerJahr)
	}
	dsgvoZeile(b, "Abgangsjahr", abgangsjahr)
	dsgvoZeile(b, "Ehemalig seit", dsgvoZeitOderStrich(st.AbgaengerSeit))
	dsgvoZeile(b, "Letzter abgeschlossener Vorgang", dsgvoZeitOderStrich(st.LetzterVorgangAm))
	dsgvoZeile(b, "LUSD-ID", dsgvoTextOderStrich(st.LUSDID))
	dsgvoZeile(b, "Zuletzt im LUSD-Export bestätigt", dsgvoZeitOderStrich(st.LUSDBestaetigtAm))
	dsgvoZeile(b, "Anonymisiert am", dsgvoZeitOderStrich(st.AnonymisiertAm))
	dsgvoZeile(b, "Straße und Hausnummer", strings.TrimSpace(st.Strasse+" "+st.Hausnummer))
	dsgvoZeile(b, "PLZ und Ort", strings.TrimSpace(st.Plz+" "+st.Ort))
	dsgvoZeile(b, "Eltern-E-Mail", st.ElternEmail)
	dsgvoZeile(b, "Telefon", st.Telefon)
	dsgvoZeile(b, "Bemerkung", st.Bemerkung)
	for _, zeile := range altdatenZeilen(st.Altdaten) {
		dsgvoZeile(b, "Aus der bisherigen Bibliothekssoftware: "+zeile.Tabelle, zeile.Werte)
	}
	dsgvoZeile(b, "Gesperrt", dsgvoJaNein(st.IstGesperrt))
	dsgvoZeile(b, "Manuell gesperrt", dsgvoJaNein(st.IstVonHandGesperrt))
	dsgvoZeile(b, "Sperrgrund", dsgvoTextOderStrich(st.Sperrgrund))
	dsgvoZeile(b, "Ehemalig", dsgvoJaNein(st.IstAbgaenger))
	dsgvoZeile(b, "Erfasst am", dsgvoZeit(st.ErstelltAm))
	dsgvoZeile(b, "Zuletzt geändert", dsgvoZeit(st.AktualisiertAm))
	if st.GeloeschtAm != nil {
		dsgvoZeile(b, "Im Papierkorb seit", dsgvoZeit(*st.GeloeschtAm))
	}
	// Die Anmeldedaten selbst stehen nicht hier, sondern in Abschnitt 10 (sie gehören zum
	// Konto, nicht zum Leser); dass es eines gibt, ist aber eine Angabe über diese Person.
	dsgvoZeile(b, "Zugangskonto vorhanden", dsgvoJaNein(st.HatZugangskonto))
	dsgvoZeile(b, "Von einem ähnlichen Leser unterschieden am", dsgvoZeitenOderStrich(st.NichtDoppeltAm))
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

func dsgvoFotoAbschnitt(b *pdf.AuskunftBlatt, foto Foto) {
	b.ZeichneAbschnitt("2. Ausweisfoto")
	dsgvoZeile(b, "Vorhanden", dsgvoJaNein(foto.Vorhanden))
	if foto.AktualisiertAm != nil {
		dsgvoZeile(b, "Aktualisiert am", dsgvoZeit(*foto.AktualisiertAm))
	}
	dsgvoZeile(b, "Hinweis", foto.Hinweis)
}

func dsgvoSchadensAbschnitt(b *pdf.AuskunftBlatt, schaeden []Schadensfall) {
	b.ZeichneAbschnitt("4. Schadens- und Verlustfälle: " + betrag.Ganzzahl(len(schaeden)))
	if len(schaeden) == 0 {
		dsgvoLeer(b)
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
		dsgvoEintrag(b, f.Beschreibung,
			fmt.Sprintf("%s · Barcode: %s · %s", f.Gegenstand, dsgvoWertOderStrich(f.Barcode), dsgvoSchadensart(f.Art)),
			fmt.Sprintf("Betrag: %s · Status: %s · gemeldet: %s", dsgvoBetrag(f.Betrag), status, dsgvoDatum(f.ErstelltAm)))
	}
}

// dsgvoSchadensart schreibt die Fallgruppe aus. Ein unbekannter Wert bleibt stehen.
func dsgvoSchadensart(art string) string {
	switch repository.SchadensArt(art) {
	case repository.SchadensArtNichtZurueck:
		return "nicht zurückgegeben"
	case repository.SchadensArtBeschaedigt:
		return "beschädigt"
	}
	return art
}

func dsgvoVormerkAbschnitt(b *pdf.AuskunftBlatt, vormerkungen []Vormerkung) {
	b.ZeichneAbschnitt("5. Reservierte Bücher: " + betrag.Ganzzahl(len(vormerkungen)))
	if len(vormerkungen) == 0 {
		dsgvoLeer(b)
		return
	}
	for _, v := range vormerkungen {
		bereit := ""
		if v.BereitgestelltBis != nil {
			bereit = " · liegt bereit bis: " + dsgvoDatum(*v.BereitgestelltBis)
		}
		dsgvoEintrag(b, v.Titel, fmt.Sprintf("Status: %s · erstellt: %s%s%s",
			v.Status, dsgvoDatum(v.ErstelltAm), bereit, dsgvoNotiz(v.Notiz)))
	}
}

// dsgvoBescheidAbschnitt nennt die Schadensersatz-Bescheide, die an diese Person gerichtet
// waren. Die Positionen stehen als Schadensfälle in Abschnitt 4; hier steht der Brief selbst
// mit Nummer, Empfänger, Frist, Summe und Zustand.
func dsgvoBescheidAbschnitt(b *pdf.AuskunftBlatt, bescheide []Bescheid) {
	b.ZeichneAbschnitt("6. Schadensersatz-Bescheide: " + betrag.Ganzzahl(len(bescheide)))
	if len(bescheide) == 0 {
		dsgvoLeer(b)
		return
	}
	for _, brief := range bescheide {
		uebergeben := dsgvoDatumOderStrich(brief.UebergebenAm)
		if brief.RueckgabeNachUebergabe {
			uebergeben += " · danach kam ein Buch zurück"
		}
		dsgvoEintrag(b, "Bescheid "+brief.Referenznummer,
			fmt.Sprintf("vom %s · Frist: %s · Betrag: %s · Status: %s",
				dsgvoDatum(brief.BriefDatum), dsgvoDatum(brief.FristBis),
				dsgvoBetrag(brief.Gesamtbetrag), strings.ReplaceAll(brief.Status, "uebergeben", "übergeben")),
			"Empfänger: "+dsgvoEmpfaenger(brief.Empfaenger),
			fmt.Sprintf("übergeben: %s · erledigt: %s · zuletzt gedruckt: %s",
				uebergeben, dsgvoDatumOderStrich(brief.ErledigtAm), dsgvoDatumOderStrich(brief.LetzterDruckAm)))
	}
}

// dsgvoEmpfaenger schreibt Name und Anschrift eines Briefs wie auf dem Umschlag. Jede andere Angabe
// steht mit ihrem Namen dahinter, damit keine still fehlt.
func dsgvoEmpfaenger(roh json.RawMessage) string {
	var angaben map[string]string
	if err := json.Unmarshal(roh, &angaben); err != nil {
		return dsgvoWertOderStrich(string(roh))
	}
	var anschrift []string
	for _, zeile := range []string{
		angaben["an_zeile"] + " " + angaben["name"], angaben["strasse"], angaben["plz"] + " " + angaben["ort"],
	} {
		if zeile = strings.TrimSpace(zeile); zeile != "" {
			anschrift = append(anschrift, zeile)
		}
	}
	text := dsgvoWertOderStrich(strings.Join(anschrift, ", "))
	for _, name := range slices.Sorted(maps.Keys(angaben)) {
		if !slices.Contains([]string{"an_zeile", "name", "strasse", "plz", "ort"}, name) {
			text += " · " + name + ": " + strings.TrimSuffix(angaben[name], ",")
		}
	}
	return text
}

// dsgvoNachbuchAbschnitt nennt die Nachbuch-Meldungen, in denen die Person steht: Die Theke
// hat ohne Netz gescannt, und beim späteren Buchen wich das Ergebnis vom Scan ab. Eine Meldung
// nennt keine andere Person, nur die Rolle, in der diese hier beteiligt war.
func dsgvoNachbuchAbschnitt(b *pdf.AuskunftBlatt, meldungen []NachbuchMeldung) {
	b.ZeichneAbschnitt("7. Meldungen zu Buchungen nach einem Netzausfall: " + betrag.Ganzzahl(len(meldungen)))
	if len(meldungen) == 0 {
		dsgvoLeer(b)
		return
	}
	for _, m := range meldungen {
		ergebnis := dsgvoNachbuchErgebnis(m.Ergebnis)
		grund := ""
		if m.Grund != nil && *m.Grund != "" && *m.Grund != ergebnis {
			grund = " · Grund: " + *m.Grund
		}
		bearbeitet := "noch nicht bearbeitet"
		if m.QuittiertAm != nil {
			bearbeitet = "bearbeitet am " + dsgvoDatum(*m.QuittiertAm)
		}
		ausweis := ""
		if m.Ausweis != nil && *m.Ausweis != "" {
			ausweis = " · Ausweis: " + *m.Ausweis
		}
		dsgvoEintrag(b, ergebnis, fmt.Sprintf("Buch: %s · gescannt: %s · beteiligt als %s%s%s · %s",
			dsgvoWertOderStrich(m.Barcode), dsgvoZeit(m.GescanntAm),
			dsgvoNachbuchRolle(m.Rolle), ausweis, grund, bearbeitet))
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

func dsgvoVerarbeitungAbschnitt(b *pdf.AuskunftBlatt, va Verarbeitungsangaben) {
	b.ZeichneAbschnitt("11. Angaben zur Verarbeitung (Art. 15 Abs. 1 DSGVO)")
	dsgvoZeile(b, "Verarbeitungszwecke", strings.Join(va.Zwecke, "; "))
	dsgvoZeile(b, "Rechtsgrundlage", va.Rechtsgrundlage)
	dsgvoZeile(b, "Empfänger", va.Empfaenger)
	dsgvoZeile(b, "Speicherdauer", va.Speicherdauer)
	dsgvoZeile(b, "Herkunft der Daten", va.Herkunft)
	dsgvoZeile(b, "Betroffenenrechte", va.Betroffenenrechte)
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

// dsgvoTagOderStrich bringt einen Tag, den die Abfrage als Text liefert (Jahr zuerst), in die
// Schreibweise des Blatts; ohne Wert steht ein Strich.
func dsgvoTagOderStrich(s *string) string {
	if s == nil {
		return "–"
	}
	return dsgvoWertOderStrich(dsgvoProtokollZeit(*s))
}

// dsgvoZeitOderStrich liefert den Zeitpunkt oder einen Strich, wie dsgvoTextOderStrich für Texte.
func dsgvoZeitOderStrich(t *time.Time) string {
	if t == nil {
		return "–"
	}
	return dsgvoZeit(*t)
}

// dsgvoDatumOderStrich liefert den Tag oder einen Strich.
func dsgvoDatumOderStrich(t *time.Time) string {
	if t == nil {
		return "–"
	}
	return dsgvoDatum(*t)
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
