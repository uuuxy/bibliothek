package repository

import (
	"reflect"
	"slices"
	"strconv"
	"strings"

	"bibliothek/internal/pkg/lmfplan"
)

// EinstellungenPatch ist, was ein Speichern in den Einstellungen schickt: nur die Felder der
// Kategorie, die gerade gespeichert wurde. Jedes Feld ist ein Zeiger. nil heißt „diese
// Kategorie kennt das Feld nicht, der gespeicherte Wert bleibt"; ein gesetzter Zeiger heißt
// „so speichern", auch "" und 0.
//
// Ein eigener Typ neben SystemEinstellungen, weil dort die meisten Felder Werte sind und sich
// false, 0 und "" nicht von „nicht mitgeschickt" unterscheiden lassen: Ein Speichern in einer
// Kategorie setzte sonst die Felder aller anderen zurück und meldete Erfolg.
//
// Mit omitempty trägt der Eintrag im Protokoll genau die Schlüssel, die dieses Speichern
// geändert hat.
type EinstellungenPatch struct {
	FerienLeseclubAktiv     *bool   `json:"ferien_leseclub_aktiv,omitempty" recht:"manage_school_settings"`
	FerienLeseclubZieldatum *string `json:"ferien_leseclub_zieldatum,omitempty" recht:"manage_school_settings"`
	SchuelerkontoAktiv      *bool   `json:"schuelerkonto_aktiv,omitempty" recht:"manage_school_settings"`
	LMFEingangsjahrgaenge   *string `json:"lmf_eingangsjahrgaenge,omitempty" recht:"manage_school_settings"`
	// Sommerferien ist die JSON-Liste eigener Jahre. Die Tür bringt sie vor dem Speichern in
	// Normalform (lmfplan.NormalisiereSommerferien) und lehnt Unlesbares ab.
	Sommerferien               *string `json:"sommerferien,omitempty" recht:"manage_school_settings"`
	MaxAusleihenSchueler       *int    `json:"max_ausleihen_schueler,omitempty" recht:"manage_school_settings"`
	MaxVerlaengerungenSchueler *int    `json:"max_verlaengerungen_schueler,omitempty" recht:"manage_school_settings"`
	FristVerlaengerungTage     *int    `json:"frist_verlaengerung_tage,omitempty" recht:"manage_school_settings"`
	FristBuchTage              *int    `json:"frist_buch_tage,omitempty" recht:"manage_school_settings"`
	FristMedienTage            *int    `json:"frist_medien_tage,omitempty" recht:"manage_school_settings"`
	FristGeraeteTage           *int    `json:"frist_geraete_tage,omitempty" recht:"manage_school_settings"`
	UeberfaelligKarenzTage     *int    `json:"max_overdue_days,omitempty" recht:"manage_school_settings"`
	UeberfaelligSperreAbMedien *int    `json:"max_overdue_items,omitempty" recht:"manage_school_settings"`

	BestellbedarfWarnungAktiv  *bool `json:"bestellbedarf_warnung_aktiv,omitempty" recht:"manage_school_settings"`
	BestelllinkGueltigkeitTage *int  `json:"bestelllink_gueltigkeit_tage,omitempty" recht:"manage_school_settings"`
	PreiseErfassen             *bool `json:"preise_erfassen,omitempty" recht:"manage_school_settings"`
	BestellrueckfrageAktiv     *bool `json:"bestellrueckfrage_aktiv,omitempty" recht:"manage_school_settings"`

	// Name, Anschrift und Eigentumsvermerk schickt nur die Kategorie „Schule". Leer heißt dort
	// leer, damit sich ein falscher Vermerk entfernen lässt.
	SchuleName              *string `json:"schule_name,omitempty" recht:"manage_school_settings"`
	SchuleStrasse           *string `json:"schule_strasse,omitempty" recht:"manage_school_settings"`
	SchulePLZ               *string `json:"schule_plz,omitempty" recht:"manage_school_settings"`
	SchuleOrt               *string `json:"schule_ort,omitempty" recht:"manage_school_settings"`
	EtikettEigentumsvermerk *string `json:"etikett_eigentumsvermerk,omitempty" recht:"manage_school_settings"`
	// EtikettEigentumsvermerkSchuelerbuecherei ist der Vermerk für Bücher der Schülerbücherei;
	// leer heißt kein Vermerk.
	EtikettEigentumsvermerkSchuelerbuecherei *string `json:"etikett_eigentumsvermerk_schuelerbuecherei,omitempty" recht:"manage_school_settings"`

	OeffentlicheAdresse *string `json:"oeffentliche_adresse,omitempty" recht:"manage_settings"`
	AlarmEmpfaenger     *string `json:"alarm_empfaenger,omitempty" recht:"manage_settings"`
	AlarmWarnungen      *bool   `json:"alarm_warnungen,omitempty" recht:"manage_settings"`

	LesehistorieTage            *int `json:"lesehistorie_tage,omitempty" recht:"manage_settings"`
	LesehistorieLernmittelTage  *int `json:"lesehistorie_lernmittel_tage,omitempty" recht:"manage_settings"`
	AnliegenTage                *int `json:"anliegen_tage,omitempty" recht:"manage_settings"`
	AnliegenAnzeigeTage         *int `json:"anliegen_anzeige_tage,omitempty" recht:"manage_settings"`
	ProtokollAufbewahrungMonate *int `json:"audit_aufbewahrung_monate,omitempty" recht:"manage_settings"`
	ThekeLeerenMinuten          *int `json:"theke_leeren_minuten,omitempty" recht:"manage_settings"`
	SperreMinuten               *int `json:"sperre_minuten,omitempty" recht:"manage_settings"`
	AbgaengerKarenzTage         *int `json:"abgaenger_karenz_tage,omitempty" recht:"manage_settings"`

	// Kategorie „Schadensersatz".
	BescheidBereichNr         *string `json:"bescheid_bereich_nr,omitempty" recht:"manage_school_settings"`
	BescheidSchulnummer       *string `json:"bescheid_schulnummer,omitempty" recht:"manage_school_settings"`
	BescheidAufsicht          *string `json:"bescheid_aufsicht,omitempty" recht:"manage_school_settings"`
	BescheidSchulleitung      *string `json:"bescheid_schulleitung,omitempty" recht:"manage_school_settings"`
	BescheidGeschaeftszeichen *string `json:"bescheid_geschaeftszeichen,omitempty" recht:"manage_school_settings"`
	BescheidBearbeiter        *string `json:"bescheid_bearbeiter,omitempty" recht:"manage_school_settings"`
	BescheidDurchwahl         *string `json:"bescheid_durchwahl,omitempty" recht:"manage_school_settings"`
	BescheidZahlstelle        *string `json:"bescheid_zahlstelle,omitempty" recht:"manage_school_settings"`
	BescheidBankverbindung    *string `json:"bescheid_bankverbindung,omitempty" recht:"manage_school_settings"`
	BescheidFristTage         *int    `json:"bescheid_frist_tage,omitempty" recht:"manage_school_settings"`
	// ErsatzwertImmerKaufpreis: Nicht mitgeschickt heißt unangetastet, false heißt
	// ausdrücklich „Listenpreis" (siehe SystemEinstellungen).
	ErsatzwertImmerKaufpreis *bool `json:"ersatzwert_immer_kaufpreis,omitempty" recht:"manage_school_settings"`
	// SicherungAn: Nicht mitgeschickt heißt unangetastet, false heißt „keine eigene Sicherung".
	SicherungAn *bool `json:"sicherung_an,omitempty" recht:"manage_settings"`
}

// paarSammler sammelt die Paare aus Schlüssel und Wert, die ein Patch schreibt. Jedes Feld
// geht durch eine der drei Methoden; so steht die Regel für nil an einer Stelle.
type paarSammler struct{ paare [][2]string }

func (s *paarSammler) text(schluessel string, v *string) {
	if v != nil {
		s.paare = append(s.paare, [2]string{schluessel, *v})
	}
}

func (s *paarSammler) schalter(schluessel string, v *bool) {
	if v == nil {
		return
	}
	wert := "false"
	if *v {
		wert = "true"
	}
	s.paare = append(s.paare, [2]string{schluessel, wert})
}

// zahlen nimmt alle mitgeschickten Zahlen auf. Was erlaubt ist, prüft PruefeZahlen vor dem
// Speichern (einstellungen_zahlen.go); hier wird kein Wert ersetzt.
func (s *paarSammler) zahlen(p *EinstellungenPatch) {
	for _, f := range zahlenFelder(p) {
		if f.wert != nil {
			s.paare = append(s.paare, [2]string{f.schluessel, strconv.Itoa(*f.wert)})
		}
	}
}

// IstLeer meldet, dass der Patch kein einziges Feld trägt. Die Tür lehnt das ab: Eine
// Erfolgsmeldung hinterließe im Protokoll eine Änderung, die es nicht gab, und bescheinigte
// einer kaputten Oberfläche, sie habe gespeichert.
func (p *EinstellungenPatch) IstLeer() bool {
	return len(paareAusPatch(p)) == 0
}

// Rechte nennt die Rechte, die das Speichern dieses Patches verlangt: je mitgeschicktem Feld das
// aus seinem Kennzeichen recht. Am Feld steht es, damit ein neues Feld sein Recht mitbringt und
// die Oberfläche es von dort liest (frontend/src/lib/einstellungen-kategorien.test.js).
func (p *EinstellungenPatch) Rechte() []string {
	wert := reflect.ValueOf(p).Elem()
	var rechte []string
	for i := range wert.NumField() {
		if wert.Field(i).IsNil() {
			continue
		}
		recht := wert.Type().Field(i).Tag.Get("recht")
		if !slices.Contains(rechte, recht) {
			rechte = append(rechte, recht)
		}
	}
	return rechte
}

// paareAusPatch übersetzt den Patch in Paare aus Schlüssel und Wert, nur für die Felder, die
// der Rufer mitgeschickt hat.
func paareAusPatch(p *EinstellungenPatch) [][2]string {
	s := &paarSammler{}

	s.schalter("ferien_leseclub_aktiv", p.FerienLeseclubAktiv)
	s.text("ferien_leseclub_zieldatum", p.FerienLeseclubZieldatum)
	s.schalter("schuelerkonto_aktiv", p.SchuelerkontoAktiv)
	// Leer heißt Vorgabe, nie „niemand": Ohne Eingangsjahrgänge hätte der Ausgabe-Plan keine
	// Klasse, und vor den Ferien gäbe niemand „nur zurück".
	if p.LMFEingangsjahrgaenge != nil && strings.TrimSpace(*p.LMFEingangsjahrgaenge) == "" {
		s.paare = append(s.paare, [2]string{"lmf_eingangsjahrgaenge", lmfEingangsjahrgaengeVorgabe})
	} else {
		s.text("lmf_eingangsjahrgaenge", p.LMFEingangsjahrgaenge)
	}
	s.text(lmfplan.SommerferienSchluessel, p.Sommerferien)

	s.schalter("bestellbedarf_warnung_aktiv", p.BestellbedarfWarnungAktiv)
	s.schalter("preise_erfassen", p.PreiseErfassen)
	s.schalter("bestellrueckfrage_aktiv", p.BestellrueckfrageAktiv)

	s.text("schule_name", p.SchuleName)
	s.text("schule_strasse", p.SchuleStrasse)
	s.text("schule_plz", p.SchulePLZ)
	s.text("schule_ort", p.SchuleOrt)
	s.text("etikett_eigentumsvermerk", p.EtikettEigentumsvermerk)
	s.text("etikett_eigentumsvermerk_schuelerbuecherei", p.EtikettEigentumsvermerkSchuelerbuecherei)

	s.text("bescheid_bereich_nr", p.BescheidBereichNr)
	s.text("bescheid_schulnummer", p.BescheidSchulnummer)
	s.text("bescheid_aufsicht", p.BescheidAufsicht)
	s.text("bescheid_schulleitung", p.BescheidSchulleitung)
	s.text("bescheid_geschaeftszeichen", p.BescheidGeschaeftszeichen)
	s.text("bescheid_bearbeiter", p.BescheidBearbeiter)
	s.text("bescheid_durchwahl", p.BescheidDurchwahl)
	s.text("bescheid_zahlstelle", p.BescheidZahlstelle)
	s.text("bescheid_bankverbindung", p.BescheidBankverbindung)
	s.schalter("ersatzwert_immer_kaufpreis", p.ErsatzwertImmerKaufpreis)
	s.text("oeffentliche_adresse", p.OeffentlicheAdresse)
	s.text("alarm_empfaenger", p.AlarmEmpfaenger)
	s.schalter("alarm_warnungen", p.AlarmWarnungen)
	s.schalter("sicherung_an", p.SicherungAn)

	// Alle Zahlen auf einmal, in der Reihenfolge von zahlenFelder.
	s.zahlen(p)

	return s.paare
}
