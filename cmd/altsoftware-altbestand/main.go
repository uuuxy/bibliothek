// Command altsoftware-altbestand überträgt ein Paket aus altsoftware-paket nach PostgreSQL, am
// Arbeitsrechner und an der Oberfläche vorbei. An der Schule spielt das Programm das Paket ein
// (Einstellungen → Datenverwaltung).
//
// Aufruf; das Passwort des Pakets steht in ALTSOFTWARE_PASSWORT:
//
//	go run ./cmd/altsoftware-altbestand -paket Uebernahme.altsoftware -trocken
//	go run ./cmd/altsoftware-altbestand -paket Uebernahme.altsoftware -personen -ausleihen -db postgres://…
//
// Was übernommen wird, steuern die drei Schalter -bestand, -personen und -ausleihen. Die Vorgabe
// ist nur der Bestand, und das ist Absicht: Aus einem alten Stand legen Personen und Ausleihen
// Schüler an, die längst nicht mehr an der Schule sind, und melden Bücher als verliehen, die im
// Regal stehen. Für einen aktuellen Stand ist beides richtig, deshalb die Schalter statt einer
// Sperre.
//
// Rückgabewerte:
//
//	0 – vollständig übernommen. Warnungen können im Protokoll stehen, aber jeder
//	    Quelldatensatz ist angekommen.
//	1 – abgebrochen, es wurde nichts geschrieben: Der Lauf ist eine Transaktion. Auch der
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

// passwortVariable ist die Umgebungsvariable mit dem Passwort des Pakets; als Schalter stünde es in
// der Prozessliste.
const passwortVariable = "ALTSOFTWARE_PASSWORT"

type schalter struct {
	paket              string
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

func main() { os.Exit(fuehreAus()) }

// fuehreAus hält die ganze Arbeit, damit die Kette der defer wirklich läuft: Das Protokoll wird
// über einen Puffer von 64 KB geschrieben, und ein os.Exit mitten im Ablauf ließe ihn ungeleert,
// genau in dem Lauf, für den man es braucht.
func fuehreAus() int {
	s := leseSchalter()

	ab, err := s.lesePaket()
	if err != nil {
		log.Printf("FEHLER: %v", err)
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

// lesePaket öffnet das Paket. Was über den Stand entschieden ist (Lesergruppen, Standorte,
// Eigentumsvermerke), steht darin.
func (s schalter) lesePaket() (*altsoftware.Altbestand, error) {
	if s.paket == "" {
		return nil, errors.New("-paket fehlt (Datei aus altsoftware-paket)")
	}
	daten, err := os.ReadFile(s.paket) // #nosec G304 - Datei aus dem Aufruf
	if err != nil {
		return nil, fmt.Errorf("paket nicht lesbar: %w", err)
	}
	log.Printf("Öffne das Paket %s …", s.paket)
	paket, err := altsoftware.OeffnePaket(daten, os.Getenv(passwortVariable))
	if err != nil {
		return nil, fmt.Errorf("%w (Passwort in %s)", err, passwortVariable)
	}
	return paket.Altbestand()
}

// zuordnungGeprueft nennt jede Gruppe von Lesern ohne Art und hält einen Lauf mit -personen an,
// im echten Lauf vor dem Protokoll, der Verbindung und dem Bestand, also bevor irgendetwas
// geschrieben ist. Zugeordnet wird in Altsoftware selbst oder beim Bauen des Pakets (altsoftware-paket
// -gruppe); danach der Lauf von vorn. Ohne -personen betrifft es nichts.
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
	log.Print("       Erst in Altsoftware einer Gruppe zuordnen oder das Paket mit -gruppe neu bauen (altsoftware-paket), dann erneut starten.")
	return rueckgabeAbgebrochen
}

func leseSchalter() schalter {
	var s schalter
	flag.StringVar(&s.paket, "paket", "", "Datei aus altsoftware-paket; das Passwort steht in der Umgebung ("+passwortVariable+")")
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
	flag.Parse()
	return s
}

// trockenlauf berichtet, was das Paket hergibt, ohne die Datenbank anzufassen.
func trockenlauf(ab *altsoftware.Altbestand) {
	log.Print("TROCKENLAUF: es wird nichts geschrieben")
	log.Printf("  Titel mit Signatur:      %d", len(ab.Signaturen))
	log.Printf("  davon uneinheitlich:     %d (häufigster Wert gewinnt)", len(ab.SignaturAbweichend))
	log.Printf("  Verlage / Medienarten:   %d / %d", len(ab.Verlage), len(ab.Medienarten))
	sw := ab.Schlagworte
	log.Printf("  Schlagworte:             %d Zuordnungen an %d Titeln, ohne Wort %d; %d Verweise",
		sw.Zuordnungen, len(sw.JeTitel), sw.OhneWort, len(sw.Verweise))
	ik := ab.Interessenkreise
	log.Printf("  Interessenkreise:        %d Zuordnungen an %d Titeln, ohne Wort %d (kommen als Schlagworte)",
		ik.Zuordnungen, len(ik.JeTitel), ik.OhneWort)
	ausSignatur, ausSchlagworten := altsoftware.ZaehleFachquellen(ab)
	log.Printf("  Fach:                    aus der Signatur %d, aus den Schlagworten %d", ausSignatur, ausSchlagworten)
	z := altsoftware.ZaehleZustaende(ab)
	log.Printf("  Zustand der Exemplare:   %d bestellt, %d gesperrt (nicht auffindbar, Präsenzbestand …), davon "+
		"Status unbekannt %d; nur als Bedarf erfasst %d (kommen nicht mit)", z.Bestellt, z.Gesperrt, z.Unbekannt, z.NurBedarf)
	berichteStandorte(altsoftware.ZaehleStandorte(ab))
	for _, z := range altsoftware.ZaehleSpenden(ab) {
		log.Printf("  Spende nach der Erwerbungsart %s: %d Exemplare ohne Eigentumsvermerk", z.Wert, z.Anzahl)
	}
	berichteHinweise(altsoftware.ZaehleHinweise(ab))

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
	angaben := altsoftware.ZaehleLeserangaben(ab)
	log.Printf("  Angaben: Telefon %d, E-Mail der Schüler %d, Bemerkung %d; Kürzel zur Anmeldung %d, nicht eindeutig %d",
		angaben.Telefon, angaben.SchuelerMail, angaben.Bemerkung, angaben.Kuerzel, angaben.KuerzelMehrfach)
	log.Printf("  Fotos: %d", altsoftware.ZaehleFotos(ab))

	bekannt := make(map[string]bool, len(ab.Exemplare))
	for _, e := range ab.Exemplare {
		bekannt[e.ID] = true
	}
	log.Printf("  Ausleihen: %d gesamt, %d offen, %d ohne Exemplar, %d ohne Frist",
		len(ab.Ausleihen), len(altsoftware.NurOffene(ab.Ausleihen)),
		len(altsoftware.OhneExemplar(ab.Ausleihen, bekannt)), len(altsoftware.OhneFrist(ab.Ausleihen)))
	log.Printf("  Dazu: %d frühere Ausleihen (%d ohne Leser), %d ausgesonderte Bücher, %d Bestellungen",
		len(ab.Frueher), altsoftware.FruehereOhneLeser(ab), len(ab.Ausgesondert), len(ab.Bestellungen))
}

// berichteStandorte listet jeden Wert, der als Standort ankäme. Die Liste ist zum Lesen da:
// Ein Verfasser ohne Komma oder ein Lesername aus einem Rundlauf fällt nur einem Menschen
// auf; altsoftware-paket -kein-standort nimmt ihn aus.
func berichteStandorte(b altsoftware.StandortBilanz) {
	log.Printf("  Standorte:               %d Exemplare mit eigenem Sonderstandort, %d über den Vermerk am Titel; "+
		"%d Titel sind nur nach dem Vermerk Lernmittel", b.ExemplareEigen, b.ExemplareVomTitel, b.LernmittelNurVermerk)
	log.Printf("  Vermerke am Titel (%d Werte, je Wert die Titel) — was kein Standort ist, nimmt altsoftware-paket -kein-standort aus:",
		len(b.Vermerke))
	for _, z := range b.Vermerke {
		log.Printf("    %5d  %s", z.Anzahl, z.Wert)
	}
	log.Printf("  Sonderstandorte der Exemplare (%d Werte, je Wert die Exemplare):", len(b.Sonderstandorte))
	for _, z := range b.Sonderstandorte {
		log.Printf("    %5d  %s", z.Anzahl, z.Wert)
	}
}

// berichteHinweise listet jeden Hinweis, der am Exemplar ankäme.
func berichteHinweise(b altsoftware.HinweisBilanz) {
	log.Printf("  Hinweise am Exemplar:    an %d Exemplaren (%d Werte, je Wert die Exemplare):", b.Exemplare, len(b.Texte))
	for _, z := range b.Texte {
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

	lauf := altsoftware.Lauf{
		Protokoll: protokoll,
		Optionen:  optionen(s),
		Teile:     altsoftware.Teile{Bestand: s.bestand, Personen: s.personen, Ausleihen: s.ausleihen},
		Melde:     log.Printf,
	}
	if !s.erzwingen {
		lauf.Pruefe = altsoftware.PruefeZielbestand
	}
	bericht, err := lauf.FuehreAus(ctx, pool, ab)
	if err != nil {
		log.Printf("FEHLER: %v", err)
		log.Print("       Es wird nichts geschrieben. (Tragen die vorhandenen Daten die Marke aus Altsoftware: " +
			"-erzwingen läuft trotzdem, legt sie aber doppelt an.)")
		return rueckgabeAbgebrochen
	}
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
		log.Printf("           geschrieben %6d / %6d, übersprungen %d; Titel, die nur am Exemplar standen: %d",
			b.Bestand.Titel, b.Bestand.Exemplare, b.Bestand.Uebersprungen, b.Bestand.FehlendeTitel)
		meldeAbgleich(b.Bestand.AbgleichOK, fmt.Sprintf("%d Titel / %d Exemplare tatsächlich neu",
			b.Bestand.IstTitel, b.Bestand.IstExemplare))
		log.Printf("           Zustand: %d bestellt, %d gesperrt, davon Status unbekannt %d; nur als Bedarf erfasst %d (ohne Buch, in den Altdaten)",
			b.Bestand.Bestellt, b.Bestand.Gesperrt, b.Bestand.StatusUnbekannt, b.Bestand.NurBedarf)
		log.Printf("           Standort: %d Exemplare aus dem eigenen Sonderstandort, %d aus dem Vermerk am Titel",
			b.Bestand.StandortEigen, b.Bestand.StandortVomTitel)
		log.Printf("           Eigentum aus dem Vermerk: Land %d, Schulträger %d, Spende %d; "+
			"Vermerk ohne Zuordnung %d, nicht in der Liste %d",
			b.Bestand.EigentumLand, b.Bestand.EigentumSchultraeger, b.Bestand.EigentumSpende,
			b.Bestand.VermerkOhneZuordnung, b.Bestand.VermerkUnbekannt)
		log.Printf("           Eigentum aus der Erwerbungsart: Spende %d", b.Bestand.SpendeNachErwerbungsart)
		log.Printf("           Hinweise an %d Exemplaren", b.Bestand.Hinweise)
		log.Printf("           Fach aus der Signatur %d, aus den Schlagworten %d",
			b.Bestand.FachAusSignatur, b.Bestand.FachAusSchlagworten)
		druckeSchlagworte(b.Schlagworte)
		druckeSignaturen(b.Signaturen)
	}
	if s.personen {
		log.Printf("Personen   Quelle %6d Leser, dazu %d ohne Namen und ohne Ausleihe (nicht übernommen)",
			b.Personen.QuellLeser, b.Personen.Leer)
		log.Printf("           geschrieben %6d Schüler / %4d Kollegium, nicht übernommen %d",
			b.Personen.Schueler, b.Personen.Kollegium, b.Personen.Uebersprungen)
		log.Printf("           gesperrt wie in Altsoftware %d; Sperre bei Kollegen nicht übernommen %d",
			b.Personen.Gesperrt, b.Personen.SperreKollege)
		log.Printf("           Konten: %d mit Kürzel zur Anmeldung, %d Kürzel nicht eindeutig; %d Personen an einem Konto, das schon bestand",
			b.Personen.Kuerzel, b.Personen.KuerzelOffen, b.Personen.Vorhanden)
		meldeAbgleich(b.Personen.AbgleichOK, fmt.Sprintf("%d Schüler / %d Kollegium tatsächlich neu",
			b.Personen.IstSchueler, b.Personen.IstKollegium))
		if b.Fotos.Quell > 0 {
			log.Printf("Fotos      Quelle %6d", b.Fotos.Quell)
			log.Printf("           geschrieben %6d; am Konto schon eins %d, ohne Leser %d, kein Bild %d, Fehler %d",
				b.Fotos.Geschrieben, b.Fotos.Vorhanden, b.Fotos.OhneLeser, b.Fotos.Unlesbar, b.Fotos.Uebersprungen)
			meldeAbgleich(b.Fotos.AbgleichOK, fmt.Sprintf("%d Fotos tatsächlich neu", b.Fotos.IstFotos))
		}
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
		log.Printf("           dazu %d frühere von %d, davon %d ohne Leser", a.Frueher, a.QuellFrueher, a.FrueherOhneLeser)
		meldeAbgleich(a.AbgleichOK, fmt.Sprintf("%d Ausleihen tatsächlich neu", a.IstAusleihen))
	}
	if s.bestand && s.personen && s.ausleihen {
		druckeVergangenes(b)
	}
	log.Print("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Printf("  Warnungen (abgewertet übernommen): %d → %s", b.Warnungen, protokollPfad)
	log.Printf("  Fehler (NICHT übernommen):         %d → %s", b.Fehler, protokollPfad)

	if b.Abbruch != nil {
		log.Printf("⚠  Die Übernahme endete vorzeitig: %v", b.Abbruch)
		log.Print("⚠  Es wurde NICHTS geschrieben. Ursache beheben und erneut starten.")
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
	log.Printf("           Verweise %d von %d; %d ohne Ziel oder selbst Schlagwort", sw.Verweise, sw.QuellVerweise, sw.VerweiseOffen)
}

// druckeSignaturen ist der Abschnitt der Namen der Signaturen im Bericht.
func druckeSignaturen(s altsoftware.SignaturBericht) {
	log.Printf("Signaturen Quelle %6d mit Namen", s.Namen)
	meldeAbgleich(s.AbgleichOK, fmt.Sprintf("%d Namen geschrieben", s.Geschrieben))
}

// druckeVergangenes ist der Abschnitt über alles, was nicht mehr läuft oder nicht mehr im Bestand ist.
func druckeVergangenes(b altsoftware.Bericht) {
	a := b.Ausgesondert
	log.Printf("Abgänge    Quelle %6d", a.Quell)
	log.Printf("           geschrieben %6d, davon %d ohne Zugangsdatum; nie eingetroffen %d (in den Altdaten)",
		a.Geschrieben, a.OhneZugang, a.NieEingetroffen)
	meldeAbgleich(a.AbgleichOK, fmt.Sprintf("%d Bücher tatsächlich neu", a.IstBuecher))
	log.Printf("Bestellung Quelle %6d", b.Bestellungen.Quell)
	log.Printf("           geschrieben %6d mit %d Positionen, an %d Exemplaren", b.Bestellungen.Geschrieben,
		b.Bestellungen.Positionen, b.Bestellungen.Exemplare)
	meldeAbgleich(b.Bestellungen.AbgleichOK, fmt.Sprintf("%d Bestellungen tatsächlich neu", b.Bestellungen.Ist))
	d := b.Altdaten
	log.Printf("Altdaten   %d Tabellen, %d Zeilen; %d Zeilen bei %d Lesern, %d über Personen, die es nicht mehr gibt",
		d.Tabellen, d.Zeilen, d.LeserZeile, d.Leser, d.OhnePerson)
	meldeAbgleich(d.AbgleichOK, fmt.Sprintf("%d Zeilen, %d Leser mit Altdaten tatsächlich neu", d.IstZeilen, d.IstLeser))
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
