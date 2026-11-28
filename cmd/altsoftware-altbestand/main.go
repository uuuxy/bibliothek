// Command altsoftware-altbestand überträgt einen Export aus Altsoftware nach PostgreSQL.
//
// Die Quelle sind die CSV-Dateien, die `mdb-export` aus altsoftware_sav.mdb erzeugt (die Namen
// stehen in internal/altsoftware/altbestand.go), nicht die Access-Datei selbst: Deren ODBC-Treiber
// gibt es nur unter Windows, weder auf dem Arbeitsrechner noch im Container.
//
// Aufruf:
//
//	go run ./cmd/altsoftware-altbestand -csv ./altsoftware-export -db postgres://…
//	go run ./cmd/altsoftware-altbestand -csv ./altsoftware-export -trocken
//
// Was übernommen wird, steuern die drei Schalter -bestand, -personen und -ausleihen. Die Vorgabe
// ist nur der Bestand, und das ist Absicht: Der geprüfte Export ist ein Stand von 2010
// (Geburtsjahre der Schüler 1989 bis 2001, letzte Ausleihe 2010, Fristen bis 2011). Wer
// Personen und Ausleihen daraus übernimmt, legt Schüler an, die heute Mitte dreißig sind, und
// meldet ein Viertel des Bestands als verliehen. Für einen aktuellen Export ist beides richtig,
// deshalb die Schalter statt einer Sperre.
//
// Rückgabewerte:
//
//	0 – vollständig übernommen. Warnungen können im Protokoll stehen, aber jeder
//	    Quelldatensatz ist angekommen.
//	1 – abgebrochen. Ab dem gemeldeten Punkt wurde nichts mehr geschrieben. Auch der
//	    Trockenlauf endet so, wenn der echte Lauf mit denselben Schaltern anhielte
//	    (Leser ohne Zuordnung, zuordnungGeprueft).
//	2 – abgeschlossen, aber unvollständig. Welche Datensätze fehlen, steht als
//	    FEHLER-Zeile im Protokoll.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/uebernahme"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	rueckgabeOK             = 0
	rueckgabeAbgebrochen    = 1
	rueckgabeUnvollstaendig = 2
)

const protokollPfad = "altsoftware_import.log"

type schalter struct {
	csvVerzeichnis     string
	datenbankURL       string
	trocken            bool
	bestand            bool
	personen           bool
	ausleihen          bool
	barcodes           string
	batchGroesse       int
	schuljahrEnde      int
	lehrkraefteInaktiv bool
	erzwingen          bool
	// keinStandort: Werte, die der Trockenlauf als Standort listet und die keiner sind.
	keinStandort werteliste
	// gruppen: Zuordnungen „Untergruppe=Art“ für Lesergruppen, die der Trockenlauf ohne Art nennt.
	gruppen werteliste
}

// werteliste sammelt einen Schalter, der mehrfach stehen darf.
type werteliste []string

func (w *werteliste) String() string { return strings.Join(*w, ", ") }

func (w *werteliste) Set(wert string) error {
	*w = append(*w, wert)
	return nil
}

// pruefeAusleihen hält einen Lauf mit -ausleihen ohne -bestand oder -personen an, bevor er
// schreibt: Die Ausleihen finden Buch und Leser über die Kennungen, die derselbe Lauf vergibt
// (BestandBericht.ExemplarIDs, PersonenBericht.Zielleser). Ohne sie schriebe der Lauf erst den
// Katalog und verwürfe dann jede Ausleihe, und ein zweiter Lauf hielte an PruefeZielbestand an.
func (s schalter) pruefeAusleihen() error {
	if s.ausleihen && (!s.bestand || !s.personen) {
		return errors.New("-ausleihen braucht im selben Lauf -bestand und -personen")
	}
	return nil
}

// standortregel macht aus den Ausnahmen des Aufrufers die Regel der Übernahme.
func (s schalter) standortregel() altsoftware.Standortregel {
	regel := altsoftware.Standortregel{KeinStandort: map[string]bool{}}
	for _, wert := range s.keinStandort {
		regel.KeinStandort[wert] = true
	}
	return regel
}

// gruppenzuordnung macht aus den Zuordnungen des Aufrufers die der Übernahme. Ein Eintrag ohne
// „=“ oder mit einem Ziel, das keine Art benennt, hält den Lauf an, bevor er etwas liest.
func (s schalter) gruppenzuordnung() (altsoftware.Gruppenzuordnung, error) {
	zuordnung := altsoftware.Gruppenzuordnung{}
	for _, eintrag := range s.gruppen {
		gruppe, ziel, ok := strings.Cut(eintrag, "=")
		if !ok || strings.TrimSpace(gruppe) == "" {
			return nil, fmt.Errorf("-gruppe %q: erwartet „Untergruppe=Art“", eintrag)
		}
		zuordnung[strings.TrimSpace(gruppe)] = strings.TrimSpace(ziel)
	}
	return zuordnung, zuordnung.Pruefe()
}

func main() { os.Exit(fuehreAus()) }

// fuehreAus hält die ganze Arbeit, damit die Kette der defer wirklich läuft: Das Protokoll wird
// über einen Puffer von 64 KB geschrieben, und ein os.Exit mitten im Ablauf ließe ihn ungeleert,
// genau in dem Lauf, für den man es braucht.
func fuehreAus() int {
	s := leseSchalter()

	if s.csvVerzeichnis == "" {
		log.Print("FEHLER: -csv fehlt (Verzeichnis mit den mdb-export-CSVs)")
		return rueckgabeAbgebrochen
	}

	zuordnung, err := s.gruppenzuordnung()
	if err != nil {
		log.Printf("FEHLER: %v", err)
		return rueckgabeAbgebrochen
	}
	log.Printf("Lese Altsoftware-Export aus %s …", s.csvVerzeichnis)
	ab, err := altsoftware.LeseAltbestandMit(s.csvVerzeichnis, s.standortregel(), zuordnung)
	if err != nil {
		log.Printf("FEHLER: Export nicht lesbar: %v", err)
		return rueckgabeAbgebrochen
	}
	log.Printf("Gelesen: %d Titel, %d Exemplare, %d Leser, %d Ausleihen",
		len(ab.Titel), len(ab.Exemplare), len(ab.Leser), len(ab.Ausleihen))

	if s.trocken {
		trockenlauf(ab)
		return zuordnungGeprueft(ab, s.personen)
	}
	return uebertrage(s, ab)
}

// zuordnungGeprueft nennt jede Gruppe von Lesern ohne Art und hält einen Lauf mit -personen an,
// im echten Lauf vor dem Protokoll, der Verbindung und dem Bestand, also bevor irgendetwas
// geschrieben ist. Zugeordnet wird in Altsoftware selbst oder in altsoftware.artAusUntergruppe; danach
// der Lauf von vorn. Ohne -personen betrifft es nichts.
func zuordnungGeprueft(ab *altsoftware.Altbestand, personen bool) int {
	offen := altsoftware.OhneZuordnung(ab)
	if len(offen) == 0 {
		return rueckgabeOK
	}
	if !personen {
		log.Printf("  Lesergruppen ohne Zuordnung: %d (ohne -personen ohne Belang)", len(offen))
		return rueckgabeOK
	}
	log.Print("FEHLER: Leser ohne Zuordnung zu Schüler oder Kollegium — es wird nichts geschrieben:")
	for _, b := range offen {
		log.Printf("  %v", b)
	}
	log.Print("       Erst in Altsoftware einer Gruppe zuordnen (oder in altsoftware.artAusUntergruppe), dann erneut starten.")
	return rueckgabeAbgebrochen
}

func leseSchalter() schalter {
	var s schalter
	flag.StringVar(&s.csvVerzeichnis, "csv", "", "Verzeichnis mit den mdb-export-CSVs")
	flag.StringVar(&s.datenbankURL, "db", os.Getenv("DATABASE_URL"), "PostgreSQL-Verbindung")
	flag.BoolVar(&s.trocken, "trocken", false, "nur lesen und berichten, nicht schreiben")
	flag.BoolVar(&s.bestand, "bestand", true, "Titel und Exemplare übernehmen")
	flag.BoolVar(&s.personen, "personen", false,
		"alle Leser übernehmen: Schüler, alle anderen ins Kollegium (hält an bei einer Gruppe ohne Zuordnung)")
	flag.BoolVar(&s.ausleihen, "ausleihen", false, "Ausleihen übernehmen (setzt -bestand und -personen im selben Lauf voraus)")
	flag.StringVar(&s.barcodes, "barcodes", string(altsoftware.BarcodeAltsoftware),
		"altsoftware = EAN-13 vom vorhandenen Etikett (was der Scanner liest), neu = frische B-XXXXX aus barcode_seq")
	flag.IntVar(&s.batchGroesse, "batch", 200, "Datensätze je Transaktion")
	flag.IntVar(&s.schuljahrEnde, "schuljahr-ende", 0,
		"Jahr, in dem das laufende Schuljahr endet (0 = aus dem heutigen Datum)")
	flag.BoolVar(&s.lehrkraefteInaktiv, "lehrer-inaktiv", false,
		"Lehrkräfte auf aktiv=false setzen; sie sind dann am Scanner NICHT auffindbar "+
			"(den Login sperrt ohnehin die Platzhalter-Adresse)")
	flag.BoolVar(&s.erzwingen, "erzwingen", false,
		"trotz vorhandener Altsoftware-Daten in der Zieldatenbank laufen (legt sie ein zweites Mal an)")
	flag.Var(&s.keinStandort, "kein-standort",
		"Wert aus der Standortliste des Trockenlaufs, der kein Standort ist (mehrfach möglich): "+
			"Ein Vermerk am Titel bleibt dann Verfasser, ein Sonderstandort kommt nicht mit")
	flag.Var(&s.gruppen, "gruppe",
		"Zuordnung „Untergruppe=Art“ für eine Lesergruppe ohne Art (mehrfach möglich), etwa "+
			"„Undefinierte Untergruppe=Abgegangen“; Arten wie in Altsoftware: Schüler, Abgegangen, Lehrer …")
	flag.Parse()
	return s
}

// trockenlauf berichtet, was der Export hergibt, ohne die Datenbank anzufassen.
func trockenlauf(ab *altsoftware.Altbestand) {
	log.Print("TROCKENLAUF: es wird nichts geschrieben")
	log.Printf("  Titel mit Signatur:      %d", len(ab.Signaturen))
	log.Printf("  davon uneinheitlich:     %d (häufigster Wert gewinnt)", len(ab.SignaturAbweichend))
	log.Printf("  Verlage / Medienarten:   %d / %d", len(ab.Verlage), len(ab.Medienarten))
	sw := ab.Schlagworte
	log.Printf("  Schlagworte:             %d Zuordnungen an %d Titeln, ohne Wort %d; Verweise %d / %d "+
		"(werden nicht übernommen)", sw.Zuordnungen, len(sw.JeTitel), sw.OhneWort, sw.VerweisWoerter, sw.VerweisZuordnungen)
	ik := ab.Interessenkreise
	log.Printf("  Interessenkreise:        %d Zuordnungen an %d Titeln, ohne Wort %d (kommen als Schlagworte)",
		ik.Zuordnungen, len(ik.JeTitel), ik.OhneWort)
	ausSignatur, ausSchlagworten := altsoftware.ZaehleFachquellen(ab)
	log.Printf("  Fach:                    aus der Signatur %d, aus den Schlagworten %d", ausSignatur, ausSchlagworten)
	berichteStandorte(altsoftware.ZaehleStandorte(ab))

	nach := map[altsoftware.LeserArt]int{}
	for _, l := range ab.Leser {
		nach[l.Art]++
	}
	log.Printf("  Leser: %d Schüler, %d abgegangen; Kollegium: %d Lehrkräfte, %d LiV, %d Praktikum, "+
		"%d Sekretariat, %d U-plus, %d Fachbereich; ohne Zuordnung: %d",
		nach[altsoftware.ArtSchueler], nach[altsoftware.ArtAbgegangen], nach[altsoftware.ArtLehrkraft],
		nach[altsoftware.ArtLiV], nach[altsoftware.ArtPraktikum], nach[altsoftware.ArtSekretariat],
		nach[altsoftware.ArtUPlus], nach[altsoftware.ArtFachbereich], nach[altsoftware.ArtUnbekannt])
	gesperrt, gesperrtKollegium := 0, 0
	for _, l := range ab.Leser {
		if l.Sperrgrund == "" {
			continue
		}
		gesperrt++
		if l.Art != altsoftware.ArtSchueler && l.Art != altsoftware.ArtAbgegangen {
			gesperrtKollegium++
		}
	}
	log.Printf("  Sperren: %d Leser in Altsoftware gesperrt, davon %d im Kollegium (das Programm sperrt Kollegen nicht)",
		gesperrt, gesperrtKollegium)
	log.Printf("  Leer: %d Leser ohne Namen und ohne Ausleihe kommen nicht mit", ab.LeereLeser)

	bekannt := make(map[string]bool, len(ab.Exemplare))
	for _, e := range ab.Exemplare {
		bekannt[e.ID] = true
	}
	log.Printf("  Ausleihen: %d gesamt, %d offen, %d ohne Exemplar, %d ohne Frist",
		len(ab.Ausleihen), len(altsoftware.NurOffene(ab.Ausleihen)),
		len(altsoftware.OhneExemplar(ab.Ausleihen, bekannt)), len(altsoftware.OhneFrist(ab.Ausleihen)))
}

// berichteStandorte listet jeden Wert, der als Standort ankäme. Die Liste ist zum Lesen da:
// Ein Verfasser ohne Komma oder ein Lesername aus einem Rundlauf fällt nur einem Menschen
// auf; er wird mit -kein-standort ausgenommen.
func berichteStandorte(b altsoftware.StandortBilanz) {
	log.Printf("  Standorte:               %d Exemplare mit eigenem Sonderstandort, %d über den Vermerk am Titel; "+
		"%d Titel sind nur nach dem Vermerk Lernmittel", b.ExemplareEigen, b.ExemplareVomTitel, b.LernmittelNurVermerk)
	log.Printf("  Vermerke am Titel (%d Werte, je Wert die Titel) — was kein Standort ist, mit -kein-standort ausnehmen:",
		len(b.Vermerke))
	for _, z := range b.Vermerke {
		log.Printf("    %5d  %s", z.Anzahl, z.Wert)
	}
	log.Printf("  Sonderstandorte der Exemplare (%d Werte, je Wert die Exemplare):", len(b.Sonderstandorte))
	for _, z := range b.Sonderstandorte {
		log.Printf("    %5d  %s", z.Anzahl, z.Wert)
	}
}

func uebertrage(s schalter, ab *altsoftware.Altbestand) int {
	if code := zuordnungGeprueft(ab, s.personen); code != rueckgabeOK {
		return code
	}
	if err := s.pruefeAusleihen(); err != nil {
		log.Printf("FEHLER: %v. Es wird nichts geschrieben.", err)
		return rueckgabeAbgebrochen
	}
	if s.datenbankURL == "" {
		log.Print("FEHLER: -db fehlt und DATABASE_URL ist nicht gesetzt")
		return rueckgabeAbgebrochen
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()

	protokoll, err := uebernahme.NewProtokoll(protokollPfad, "altsoftware_id")
	if err != nil {
		log.Printf("FEHLER: Protokoll konnte nicht geöffnet werden: %v", err)
		return rueckgabeAbgebrochen
	}
	defer protokoll.Schliesse()

	pool, err := pgxpool.New(ctx, s.datenbankURL)
	if err != nil {
		log.Printf("FEHLER: Datenbankverbindung: %v", err)
		return rueckgabeAbgebrochen
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Printf("FEHLER: Datenbank nicht erreichbar: %v", err)
		return rueckgabeAbgebrochen
	}

	schreiber := altsoftware.NewSchreiber(pool, protokoll, optionen(s))
	if !s.erzwingen {
		if err := schreiber.PruefeZielbestand(ctx); err != nil {
			log.Printf("FEHLER: %v", err)
			log.Print("       (-erzwingen läuft trotzdem, legt die Daten aber doppelt an)")
			return rueckgabeAbgebrochen
		}
	}

	bericht := schreibeTeile(ctx, schreiber, s, ab)
	bericht.Warnungen, bericht.Fehler = protokoll.Warnungen(), protokoll.FehlerAnzahl()
	drucke(bericht, s)
	legeErgebnisAb(pool, bericht)
	return rueckgabewert(bericht)
}

// legeErgebnisAb hält das Ergebnis des schreibenden Laufs für die Selbstprüfung fest, die es eine
// Woche lang nennt und mailt. Ein Lauf, der vor dem Schreiben abbricht, kommt hier nicht an: Er
// hat nichts verändert und überschriebe sonst das Ergebnis eines guten Laufs. Eigene Frist, weil
// die des Laufs nach einem langen oder abgebrochenen Lauf abgelaufen sein kann.
func legeErgebnisAb(pool *pgxpool.Pool, b altsoftware.Bericht) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := altsoftware.SchreibeErgebnis(ctx, pool, altsoftware.ErgebnisAus(b, time.Now(), protokollPfad)); err != nil {
		log.Printf("WARNUNG: Ergebnis nicht abgelegt, die Selbstprüfung kennt diesen Lauf nicht: %v", err)
	}
}

func optionen(s schalter) altsoftware.Optionen {
	opt := altsoftware.OptionenVorgabe(time.Now())
	opt.Barcodes = altsoftware.Barcodequelle(s.barcodes)
	opt.BatchGroesse = s.batchGroesse
	opt.LehrkraefteInaktiv = s.lehrkraefteInaktiv
	if s.schuljahrEnde > 0 {
		opt.SchuljahrEnde = s.schuljahrEnde
	}
	return opt
}

// schreibeTeile arbeitet die eingeschalteten Teile der Reihe nach ab. Die Reihenfolge ist
// zwingend: Ausleihen brauchen die UUIDs aus Bestand und Personen.
func schreibeTeile(
	ctx context.Context, schreiber *altsoftware.Schreiber, s schalter, ab *altsoftware.Altbestand,
) altsoftware.Bericht {
	var b altsoftware.Bericht
	b.Bestand.AbgleichOK, b.Schlagworte.AbgleichOK = true, true
	b.Personen.AbgleichOK, b.Ausleihen.AbgleichOK = true, true

	var err error
	if s.bestand {
		log.Printf("Übernehme Bestand (%d Titel) …", len(ab.Titel))
		if b.Bestand, err = schreiber.SchreibeBestand(ctx, ab); err != nil {
			b.Abbruch = fmt.Errorf("beim Bestand: %w", err)
			return b
		}
		log.Printf("  → %d Titel, %d Exemplare, %d übersprungen",
			b.Bestand.Titel, b.Bestand.Exemplare, b.Bestand.Uebersprungen)

		// Die Schlagworte gehören zum Bestand: Sie brauchen die Titel.
		log.Printf("Übernehme Schlagworte (%d Titel) und Interessenkreise (%d Titel) …",
			len(ab.Schlagworte.JeTitel), len(ab.Interessenkreise.JeTitel))
		if b.Schlagworte, err = schreiber.SchreibeSchlagworte(ctx, ab, b.Bestand); err != nil {
			b.Abbruch = fmt.Errorf("bei den Schlagworten: %w", err)
			return b
		}
		log.Printf("  → %d Zuordnungen an %d Titeln", b.Schlagworte.Zuordnungen, b.Schlagworte.Titel)
	}

	if s.personen {
		log.Printf("Übernehme Personen (%d Leser) …", len(ab.Leser))
		if b.Personen, err = schreiber.SchreibePersonen(ctx, ab); err != nil {
			b.Abbruch = fmt.Errorf("bei den Personen: %w", err)
			return b
		}
		log.Printf("  → %d Schüler, %d ins Kollegium, %d nicht übernommen",
			b.Personen.Schueler, b.Personen.Kollegium, b.Personen.Uebersprungen)
	}

	if s.ausleihen {
		log.Printf("Übernehme Ausleihen (%d) …", len(ab.Ausleihen))
		if b.Ausleihen, err = schreiber.SchreibeAusleihen(ctx, ab, b.Bestand, b.Personen); err != nil {
			b.Abbruch = fmt.Errorf("bei den Ausleihen: %w", err)
			return b
		}
		log.Printf("  → %d übernommen", b.Ausleihen.Geschrieben)
	}
	return b
}

func rueckgabewert(b altsoftware.Bericht) int {
	switch {
	case b.Abbruch != nil:
		return rueckgabeAbgebrochen
	case b.IstVollstaendig():
		return rueckgabeOK
	default:
		return rueckgabeUnvollstaendig
	}
}

func drucke(b altsoftware.Bericht, s schalter) {
	log.Print("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	if s.bestand {
		log.Printf("Bestand    Quelle %6d Titel / %6d Exemplare", b.Bestand.QuellTitel, b.Bestand.QuellExemplare)
		log.Printf("           geschrieben %6d / %6d, übersprungen %d, Exemplare ohne Titel %d",
			b.Bestand.Titel, b.Bestand.Exemplare, b.Bestand.Uebersprungen, b.Bestand.OhneTitel)
		meldeAbgleich(b.Bestand.AbgleichOK, fmt.Sprintf("%d Titel / %d Exemplare tatsächlich neu",
			b.Bestand.IstTitel, b.Bestand.IstExemplare))
		log.Printf("           Standort: %d Exemplare aus dem eigenen Sonderstandort, %d aus dem Vermerk am Titel",
			b.Bestand.StandortEigen, b.Bestand.StandortVomTitel)
		log.Printf("           Eigentum aus dem Vermerk: Land %d, Schulträger %d, Spende %d; "+
			"Vermerk ohne Zuordnung %d, nicht in der Liste %d",
			b.Bestand.EigentumLand, b.Bestand.EigentumSchultraeger, b.Bestand.EigentumSpende,
			b.Bestand.VermerkOhneZuordnung, b.Bestand.VermerkUnbekannt)
		log.Printf("           Fach aus der Signatur %d, aus den Schlagworten %d",
			b.Bestand.FachAusSignatur, b.Bestand.FachAusSchlagworten)
		druckeSchlagworte(b.Schlagworte)
	}
	if s.personen {
		log.Printf("Personen   Quelle %6d Leser, dazu %d ohne Namen und ohne Ausleihe (nicht übernommen)",
			b.Personen.QuellLeser, b.Personen.Leer)
		log.Printf("           geschrieben %6d Schüler / %4d Kollegium, nicht übernommen %d",
			b.Personen.Schueler, b.Personen.Kollegium, b.Personen.Uebersprungen)
		log.Printf("           gesperrt wie in Altsoftware %d; Sperre bei Kollegen nicht übernommen %d",
			b.Personen.Gesperrt, b.Personen.SperreKollege)
		meldeAbgleich(b.Personen.AbgleichOK, fmt.Sprintf("%d Schüler / %d Kollegium tatsächlich neu",
			b.Personen.IstSchueler, b.Personen.IstKollegium))
	}
	if s.ausleihen {
		a := b.Ausleihen
		log.Printf("Ausleihen  Quelle %6d", a.QuellAusleihen)
		log.Printf("           geschrieben %6d; ohne Exemplar %d, ohne Entleiher %d, "+
			"Doppelbelegung %d, Fehler %d",
			a.Geschrieben, a.OhneExemplar, a.OhneLeser, a.Doppelbelegung, a.Uebersprungen)
		if a.FristVorAusgabe > 0 {
			log.Printf("           %d Ausleihen tragen eine Frist VOR dem Verleihdatum", a.FristVorAusgabe)
		}
		meldeAbgleich(a.AbgleichOK, fmt.Sprintf("%d Ausleihen tatsächlich neu", a.IstAusleihen))
	}
	log.Print("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Printf("  Warnungen (abgewertet übernommen): %d → %s", b.Warnungen, protokollPfad)
	log.Printf("  Fehler (NICHT übernommen):         %d → %s", b.Fehler, protokollPfad)

	if b.Abbruch != nil {
		log.Printf("⚠  Die Übernahme endete vorzeitig: %v", b.Abbruch)
		log.Print("⚠  Alles ab diesem Punkt wurde NICHT geschrieben. Ursache beheben und erneut starten.")
		return
	}
	if b.Fehler > 0 {
		log.Printf("⚠  %d Datensätze fehlen in der neuen Datenbank: grep FEHLER %s", b.Fehler, protokollPfad)
	}
	if b.Warnungen > 0 {
		log.Printf("ℹ  %d Datensätze wurden abgewertet übernommen: grep WARNUNG %s", b.Warnungen, protokollPfad)
	}
}

// druckeSchlagworte ist der Abschnitt der Schlagworte im Bericht.
func druckeSchlagworte(sw altsoftware.SchlagwortBericht) {
	log.Printf("Schlagworte Quelle %6d Zuordnungen an %d Titeln", sw.QuellZuordnungen, sw.QuellTitel)
	log.Printf("           Interessenkreise %d Zuordnungen an %d Titeln, ohne Wort %d (als Schlagworte)",
		sw.KreisQuellZuordnungen, sw.KreisQuellTitel, sw.KreisOhneWort)
	log.Printf("           geschrieben %6d an %d Titeln; ohne Wort %d, Titel fehlt %d, weggelassen %d, "+
		"gekürzt %d, Fehler %d", sw.Zuordnungen, sw.Titel, sw.OhneWort, sw.OhneTitel, sw.Weggelassen,
		sw.Gekuerzt, sw.Uebersprungen)
	meldeAbgleich(sw.AbgleichOK, fmt.Sprintf("%d Zuordnungen / %d Wörter tatsächlich neu", sw.IstZuordnungen, sw.IstWoerter))
	if sw.VerweisWoerter+sw.VerweisZuordnungen > 0 {
		log.Printf("           ⚠ Verweise nicht übernommen: %d Wörter, %d Zuordnungen (docs/OFFEN.md 4.20)",
			sw.VerweisWoerter, sw.VerweisZuordnungen)
	}
}

// meldeAbgleich meldet die Gegenprobe an der Datenbank. Eine Abweichung heißt: Die Zahlen
// darüber sind falsch, und zwar zugunsten des Werkzeugs. Das muss lauter stehen als sie.
func meldeAbgleich(ok bool, ist string) {
	if ok {
		log.Printf("           ✓ Abgleich: %s", ist)
		return
	}
	log.Printf("           ⚠ ABGLEICH FEHLGESCHLAGEN: %s", ist)
	log.Print("           ⚠ Den Zahlen ist nicht zu trauen. Bestand prüfen, bevor Altsoftware abgeschaltet wird.")
}
