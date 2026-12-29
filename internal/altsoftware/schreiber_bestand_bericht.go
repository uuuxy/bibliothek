package altsoftware

import "bibliothek/internal/pkg/mitteltopf"

// BestandBericht ist die Bilanz des Bestandsteils.
type BestandBericht struct {
	QuellTitel     int
	QuellExemplare int
	Titel          int // gemeldet: geschrieben
	Exemplare      int
	Uebersprungen  int
	// FehlendeTitel zählt die Titel, die nur an ihren Exemplaren stehen (ergaenzeFehlendeTitel).
	FehlendeTitel int
	// NurBedarf zählt die Exemplare, die die bisherige Bibliothekssoftware nur als Bedarf führt; sie stehen in
	// QuellExemplare und kommen nicht mit (trenneBedarf).
	NurBedarf int

	// Zustand der geschriebenen Exemplare nach dem Status der bisherigen Bibliothekssoftware (zustandAus): Bestellt stehen im
	// Wareneingang, Gesperrt an der Buchakte mit Notiz. StatusUnbekannt zählt die gesperrten, deren
	// Status die Liste nicht führt.
	Bestellt, Gesperrt, StatusUnbekannt int

	IstTitel     int // tatsächlicher Zeilenzuwachs in PostgreSQL
	IstExemplare int
	AbgleichOK   bool

	// Eigentumsvermerke der geschriebenen Exemplare (eigentum.go): wie viele das Eigentum
	// Land, Schulträger oder Spende ausdrücklich setzen, wie viele einen bekannten Vermerk ohne
	// Zuordnung tragen und wie viele einen unbekannten. Die
	// letzten stehen einzeln im Protokoll, mit Exemplarnummer und ohne den Wortlaut.
	EigentumLand, EigentumSchultraeger, EigentumSpende, VermerkOhneZuordnung, VermerkUnbekannt int
	// SpendeNachErwerbungsart zählt die Exemplare ohne Vermerk, die die bisherige Bibliothekssoftware als Spende führt.
	SpendeNachErwerbungsart int

	// Hinweise zählt die geschriebenen Exemplare mit einem Hinweis aus der bisherigen Bibliothekssoftware (hinweis.go).
	Hinweise int

	// Woher das Fach der geschriebenen Titel kam: aus der Lernmittel-Signatur oder, wo sie
	// keins nennt, aus den Schlagworten (lernmittelUndFach).
	FachAusSignatur, FachAusSchlagworten int

	// Standorte der geschriebenen Exemplare (standort.go): aus dem eigenen Sonderstandort
	// oder aus dem Vermerk am Titel.
	StandortEigen, StandortVomTitel int

	// TitelIDs bildet Titel aus der bisherigen Bibliothekssoftware → UUID ab, ExemplarIDs Exemplar aus der bisherigen Bibliothekssoftware → UUID.
	// Der Ausleihteil braucht die zweite Karte.
	TitelIDs    map[string]string
	ExemplarIDs map[string]string
}

// bucheZustaende zählt die Zustände der Exemplare eines übernommenen Titels und meldet jeden
// Status, den die Liste nicht führt.
func (l *bestandslauf) bucheZustaende(titelID string) {
	for _, e := range l.exemplareJeTitel[titelID] {
		z := zustandAus(e.Status, l.ab.Verliehen[e.ID])
		switch {
		case z.Bestellt:
			l.bericht.Bestellt++
		case z.Gesperrt:
			l.bericht.Gesperrt++
		}
		if z.Unbekannt {
			l.bericht.StatusUnbekannt++
			l.s.prot.Warnung(e.ID, e.Exemplarnummer,
				"Status "+e.Status+" steht nicht in der Liste; gesperrt übernommen, am Regal nachsehen")
		}
	}
}

// bucheStandorte zählt, woher die Standorte der Exemplare eines übernommenen Titels kamen.
func (l *bestandslauf) bucheStandorte(titelID string) {
	for _, e := range l.exemplareJeTitel[titelID] {
		switch standort, vomTitel := standortVon(e, l.ab.Standortvermerke[titelID]); {
		case vomTitel:
			l.bericht.StandortVomTitel++
		case standort != "":
			l.bericht.StandortEigen++
		}
	}
}

// bucheVermerke zählt die Eigentumsvermerke eines übernommenen Titels und meldet jeden, der
// nicht bekannt ist. Erst hier, nach dem Savepoint: Ein übersprungener Titel
// hat keine Exemplare im Bestand, und sein Vermerk ist nichts, dem jemand nachgehen müsste.
//
// Die Meldung nennt die Exemplarnummer, nicht den Wortlaut — der Vermerk ist Freitext und
// kann einen Personennamen tragen; das Protokoll soll ihn nicht weitertragen.
func (l *bestandslauf) bucheVermerke(exemplare []Exemplar) {
	for _, e := range exemplare {
		angabe := l.ab.eigentumVon(e)
		switch {
		case !angabe.Bekannt:
			l.bericht.VermerkUnbekannt++
			l.s.prot.Warnung(e.ID, e.Exemplarnummer,
				"Eigentumsvermerk unbekannt; nicht übernommen, in der bisherigen Bibliothekssoftware nachsehen")
		case angabe.Gespendet:
			l.bericht.SpendeNachErwerbungsart++
		case angabe.Eigentum == mitteltopf.Land:
			l.bericht.EigentumLand++
		case angabe.Eigentum == mitteltopf.Schultraeger:
			l.bericht.EigentumSchultraeger++
		case angabe.Eigentum == mitteltopf.Spende:
			l.bericht.EigentumSpende++
		case angabe.Wortlaut != "":
			l.bericht.VermerkOhneZuordnung++
		}
	}
}

// bucheHinweise zählt die Hinweise eines übernommenen Titels.
func (l *bestandslauf) bucheHinweise(exemplare []Exemplar) {
	for _, e := range exemplare {
		if hinweisVon(e) != "" {
			l.bericht.Hinweise++
		}
	}
}
