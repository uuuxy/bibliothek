package repository

import "strconv"

// Datenschutz- und Sitzungs-Einstellungen (A1/A4 aus docs/datenschutz_offene_punkte.md).
//
// Alle fünf Werte sind Zeiger mit der Semantik von OeffentlicheAdresse: nil heißt „diese
// Sektion kennt das Feld nicht" (gespeicherter Wert bleibt), ein gesetzter Zeiger heißt
// „so speichern" — auch 0. Denn 0 ist hier ein echter Wert (= aus), kein fehlender: Ein
// int ohne Zeiger könnte „nicht mitgeschickt" und „abgeschaltet" nicht unterscheiden, und
// jedes Speichern einer anderen Einstellungs-Sektion hätte die Befristung still
// abgeschaltet (Upsert-Blanking).

const (
	// StandardLesehistorieTage sind die Tage nach der Rückgabe, nach denen eine Schülerbücherei-
	// Ausleihe (Freihand, Medien, Geräte) vom Schüler getrennt wird: einer, der nächtliche Lauf
	// trennt sie, sobald ein voller Tag vergangen ist (Kulanz des Jobs 0). Entschieden am
	// 29.09.2026, „so wie Hessen es empfiehlt": Das HBDI-Muster „Schulbibliothek" verlangt, dass
	// die Daten „unverzüglich gelöscht [werden], sofern sie für die Zwecke … nicht mehr notwendig
	// sind", das Muster der LAG Schulbibliotheken in Hessen nennt für die Ausleihdaten „nach
	// Rückgabe des Mediums Löschung beim Ausleiher" und rät, in Altsoftware keine historischen
	// Verleihdaten zu speichern („Verbot der Möglichkeit, ein ‚Leseprofil' eines Lesers zu
	// erstellen"). So hielt es auch Altsoftware an dieser Schule: Die Sicherung von 2010 enthält nur
	// offene Ausleihen. Bis zum 29.09.2026 waren es 90 Tage, für Nachfragen zu einem später
	// bemerkten Schaden; die sind damit nach der Rückgabe nicht mehr möglich. Eine Ausleihe mit
	// offener Forderung bleibt zugeordnet.
	StandardLesehistorieTage = 1
	// StandardLesehistorieLernmittelTage ist die Lernmittel-Frist: Lernmittel bleiben länger zuordenbar, weil die
	// Bestandskartei Ausleihe UND Rücklauf nachweisen muss (HKM-Leitfaden LMF 11.3) und
	// Schadensersatz öffentlich-rechtlich über die Schulaufsicht läuft (12.3–12.7) —
	// das zieht sich über das Folgeschuljahr. Zwei Jahre nach Rückgabe.
	StandardLesehistorieLernmittelTage = 730
	// StandardAnliegenTage sind die Tage nach der ERLEDIGUNG, nach denen ein Wunsch bzw.
	// eine Meldung aus dem Kollegiums-Portal gelöscht wird. Die Zeile trägt den Freitext
	// der Lehrkraft, ihre Klasse und (über den Fremdschlüssel) ihren Namen; erledigt ist
	// ihr Zweck erreicht. Ein Jahr deckt den Blick zurück über ein Schuljahr — „war der
	// Titel schon mal gewünscht?" — und ist damit dieselbe Abwägung wie bei den anderen
	// Fristen: so lange wie nötig, nicht so lange wie möglich. 0 schaltet ab.
	StandardAnliegenTage = 365
	// StandardThekeLeerenMinuten ist die Inaktivität, nach der die Theken-Ansicht den geladenen
	// Schüler fallen lässt — damit der nächste an der Theke nicht den vorigen sieht.
	StandardThekeLeerenMinuten = 5
	// StandardSperreMinuten ist die Inaktivität, nach der der Sperrbildschirm kommt.
	StandardSperreMinuten = 15
)

func zeiger(n int) *int { return &n }

// datenschutzStandards füllt die Vorgaben der vier Felder.
func datenschutzStandards(s *SystemEinstellungen) {
	s.LesehistorieTage = zeiger(StandardLesehistorieTage)
	s.LesehistorieLernmittelTage = zeiger(StandardLesehistorieLernmittelTage)
	s.AnliegenTage = zeiger(StandardAnliegenTage)
	s.AuditAufbewahrungMonate = zeiger(StandardAuditAufbewahrungMonate)
	s.ThekeLeerenMinuten = zeiger(StandardThekeLeerenMinuten)
	s.SperreMinuten = zeiger(StandardSperreMinuten)
	s.AbgaengerKarenzTage = zeiger(StandardAbgaengerKarenzTage)
}

// setzeIntZeiger übernimmt einen DB-Wert in ein Zeigerfeld; unlesbare Werte lassen die
// Vorgabe stehen. Negative Werte werden wie 0 (aus) behandelt.
func setzeIntZeiger(val *string, ziel **int) {
	if val == nil || *val == "" {
		return
	}
	v, err := strconv.Atoi(*val)
	if err != nil {
		return
	}
	if v < 0 {
		v = 0
	}
	*ziel = zeiger(v)
}

// setzeIntZeigerMitErsatz: wie setzeIntZeiger, aber ein negativer Wert wird zum Ersatz
// statt zur 0 — für Schlüssel, bei denen 0 der schärfste Wert ist.
func setzeIntZeigerMitErsatz(val *string, ziel **int, ersatz int) {
	if val == nil || *val == "" {
		return
	}
	v, err := strconv.Atoi(*val)
	if err != nil {
		return
	}
	if v < 0 {
		v = ersatz
	}
	*ziel = zeiger(v)
}

// anwendenDatenschutzEinstellung meldet true, wenn der Schlüssel hierher gehört.
func anwendenDatenschutzEinstellung(s *SystemEinstellungen, key string, val *string) bool {
	switch key {
	case "lesehistorie_tage":
		setzeIntZeiger(val, &s.LesehistorieTage)
	case "lesehistorie_lernmittel_tage":
		setzeIntZeiger(val, &s.LesehistorieLernmittelTage)
	case "anliegen_tage":
		setzeIntZeiger(val, &s.AnliegenTage)
	case AuditAufbewahrungSchluessel:
		setzeIntZeiger(val, &s.AuditAufbewahrungMonate)
	case "theke_leeren_minuten":
		setzeIntZeiger(val, &s.ThekeLeerenMinuten)
	case "sperre_minuten":
		setzeIntZeiger(val, &s.SperreMinuten)
	case AbgaengerKarenzSchluessel:
		// Negativ/unlesbar → Vorgabe, nie 0 (0 = sofort anonymisieren, s. Patch).
		setzeIntZeigerMitErsatz(val, &s.AbgaengerKarenzTage, StandardAbgaengerKarenzTage)
	default:
		return false
	}
	return true
}

// TageOderStandard liefert den Wert eines Zeigerfelds oder die Vorgabe, wenn es nil ist.
func TageOderStandard(v *int, standard int) int {
	if v == nil {
		return standard
	}
	return *v
}

// AbgaengerKarenzTageOderStandard liefert die Karenzzeit vor der Anonymisierung —
// aus den Einstellungen oder als Vorgabe, wenn sie nicht lesbar sind (nil-sicher, damit
// Import, Job und Wächter denselben Rückfall haben).
func AbgaengerKarenzTageOderStandard(einst *SystemEinstellungen) int {
	if einst == nil {
		return StandardAbgaengerKarenzTage
	}
	return TageOderStandard(einst.AbgaengerKarenzTage, StandardAbgaengerKarenzTage)
}
