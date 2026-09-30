// Package repository stellt den Datenzugriff und die Tabellenmodelle der PostgreSQL-Datenbank bereit.
package repository

import (
	"time"
)

// User repräsentiert einen Systemadministrator, Lehrer oder ein Bibliotheks-Teammitglied.
type User struct {
	// ID ist der eindeutige Primärschlüssel (UUID) des Benutzers.
	ID string `json:"id"`
	// BarcodeID ist die gescannte Kennung auf dem Mitarbeiterausweis.
	BarcodeID string `json:"barcode_id"`
	// Vorname ist der Vorname des Benutzers.
	Vorname string `json:"vorname"`
	// Nachname ist der Nachname des Benutzers.
	Nachname string `json:"nachname"`
	// Rolle definiert die Rechteklasse (z. B. "ADMIN", "LEHRER", "HELFER").
	Rolle string `json:"rolle"`
	// Email ist die E-Mail-Adresse für Systembenachrichtigungen.
	Email string `json:"email"`
	// Aktiv zeigt an, ob das Benutzerkonto aktiv ist und sich anmelden darf.
	Aktiv bool `json:"aktiv"`
	// ErstelltAm ist der Zeitstempel der Benutzerregistrierung.
	ErstelltAm time.Time `json:"erstellt_am"`
	// KEIN Permissions-Feld mehr (Sweep 01.09.2026, Fund A4): Es wurde nie
	// befüllt und stand als "permissions": null in jeder Omnibox-Antwort mit
	// Lehrkraft (ActionResponse.Teacher). Die echten Rechte tragen
	// api.UserResponse (Benutzerverwaltung) und auth.LoginResponse (Sitzung).
	// ZugangBeantragtAm: von der Selbstanmeldung gesetzt, von der Freischaltung gelöscht
	// (Migration 086). nil = kein offener Antrag.
	ZugangBeantragtAm *time.Time `json:"zugang_beantragt_am"`
	// LeserID ist die Leserzeile dieses Kontos (Migration 125): Dort stehen Ausweis und
	// Ausleihen. Jedes Konto hat eine — dafür sorgt ein Trigger, nicht der Aufrufer.
	LeserID string `json:"leser_id"`
}

// Student repräsentiert einen LESER in der Datenbank (Tabelle `leser`).
//
// Der Typ heißt weiter Student, weil die allermeisten Leser Schüler sind und die Listen,
// Mahnungen und Klassenansichten genau die meinen; sie lesen die Sicht `schueler`. Die
// Theke dagegen fragt nach einem LESER (GetLeserByBarcode, GetLeserByID) und bekommt auch
// Kollegen — unterscheidbar an `Art`.
type Student struct {
	// ID ist der eindeutige Primärschlüssel (UUID) des Lesers.
	ID string `json:"id"`
	// Art: chk_leser_art (Migration 123 und 153). Sie entscheidet keine Rechte,
	// sondern nur, wen der LUSD-Abgleich und der Löschjob erfassen — und was die Theke
	// am Treffer anzeigt. Leer, wo die Abfrage die Sicht `schueler` liest: dort ist
	// jede Zeile ein Schüler.
	Art string `json:"art,omitempty"`
	// BarcodeID ist der eindeutige Barcode des Ausweises.
	BarcodeID string `json:"barcode_id"`
	// Vorname ist der Vorname des Schülers.
	Vorname string `json:"vorname"`
	// Nachname ist der Nachname des Schülers.
	Nachname string `json:"nachname"`
	// Klasse ist die aktuelle Klasse bzw. Kursstufe des Schülers (z. B. "07B").
	Klasse string `json:"klasse"`
	// AbgaengerJahr ist das Jahr, in dem der Schüler voraussichtlich die Schule verlässt.
	// Steuert die DSGVO-Löschung und die Stapel-Archivierung — NICHT die Gültigkeit des
	// Ausweises. Beide Zahlen fallen auseinander: Ein Gymnasialschüler bleibt bis
	// Jahrgang 13, sein Ausweis gilt aber nur bis zum Ende der Mittelstufe.
	AbgaengerJahr int `json:"abgaenger_jahr"`
	// AusweisGueltigBis ist das Jahr, bis zu dem der Schülerausweis gilt (31.07.), aus
	// dem Bildungsgang der Klasse gerechnet (internal/ausweis). Kein Datenbankfeld,
	// sondern beim Lesen gesetzt. nil heißt: aus dieser Klassenbezeichnung nicht
	// ableitbar — dann fragt der Druckdialog nach, statt ein Datum zu erfinden.
	AusweisGueltigBis *int `json:"ausweis_gueltig_bis,omitempty"`
	// IstGesperrt ist die Sperre, die das Programm setzt: Ehemalige (Versetzung, LUSD-Import),
	// Papierkorb, Anonymisierung. Die Theke lässt dann nur die Rückgabe zu, außer beim
	// Lernmittel (service.pruefeAusleihSperren). Offene Forderungen und überfällige Medien
	// setzen sie NICHT — die zählt die Theke bei jeder Ausleihe selbst.
	IstGesperrt bool `json:"ist_gesperrt"`
	// LusdID ist die Schüler-ID aus dem hessischen LUSD-System für automatisierte Abgleiche.
	LusdID *string `json:"lusd_id,omitempty"`
	// IstAbgaenger markiert Schüler, die die Schule bereits verlassen haben.
	IstAbgaenger bool `json:"ist_abgaenger"`
	// Geburtsdatum speichert das Geburtsdatum (Format: DATE in PostgreSQL, als String im Code).
	Geburtsdatum *string `json:"geburtsdatum,omitempty"`
	// ErstelltAm ist der Erstellungszeitpunkt des Schülerdatensatzes.
	ErstelltAm time.Time `json:"erstellt_am"`
	// AktualisiertAm ist der Zeitpunkt der letzten Aktualisierung.
	AktualisiertAm time.Time `json:"aktualisiert_am"`
	// IsManuallyBlocked ist die Sperre von Hand (PATCH /api/admin/students/{id}/lock). Sie gilt
	// auch beim Lernmittel; aufgehoben wird sie in der Akte.
	IsManuallyBlocked bool `json:"is_manually_blocked"`
	// BlockReason ist der Grund der Sperre — von Hand oder vom Programm, eine Spalte für beide.
	BlockReason *string `json:"block_reason,omitempty"`
	// Strasse ist der Straßenname der Postanschrift (optionale Stammdaten).
	Strasse string `json:"strasse"`
	// Hausnummer ergänzt die Straße der Postanschrift.
	Hausnummer string `json:"hausnummer"`
	// Plz ist die Postleitzahl der Postanschrift.
	Plz string `json:"plz"`
	// Ort ist der Wohnort der Postanschrift.
	Ort string `json:"ort"`
	// ElternEmail ist die Kontakt-E-Mail der Erziehungsberechtigten.
	ElternEmail string `json:"eltern_email"`
	// IstAnonymisiert: anonymized_at ist gesetzt, die Zeile ist keine Person mehr. Die Theke
	// gibt ihr nichts aus, auch kein Lernmittel (service.pruefeAusleihSperren) — die Namenssuche
	// findet sie noch („Abgänger Anonymisiert-…"). Gefüllt nur über die Spaltenliste der
	// Leser-Abfragen (repository.spaltenLeser); nicht in der API.
	IstAnonymisiert bool `json:"-"`
}

// BookTitle repräsentiert die beschreibenden Metadaten eines Buchtitels oder Werks (Tabelle `buecher_titel`).
type BookTitle struct {
	// ID ist die UUID des Buchtitels.
	ID string `json:"id"`
	// Titel ist der Haupttitel des Werks.
	Titel string `json:"titel"`
	// Untertitel enthält optionale Zusatzangaben zum Titel.
	Untertitel string `json:"untertitel,omitempty"`
	// Autor ist der Name des Autors oder der Autoren.
	Autor string `json:"autor,omitempty"`
	// ISBN ist die Internationale Standardbuchnummer (ISBN-10 oder ISBN-13).
	ISBN string `json:"isbn,omitempty"`
	// Verlag ist der herausgebende Buchverlag.
	Verlag string `json:"verlag,omitempty"`
	// Erscheinungsjahr ist das Publikationsjahr.
	Erscheinungsjahr int `json:"erscheinungsjahr,omitempty"`
	// Signatur speichert die Bibliothekssignatur (z. B. Standort/Regal).
	Signatur string `json:"signatur,omitempty"`
	// Auflage ist die Auflagenbezeichnung („4. Aufl. 2023", Migration 126). Eine neue
	// Auflage trägt eine eigene ISBN und ist damit ein eigener Titel; dieses Feld sagt,
	// welcher von zwei gleich heißenden Zeilen man vor sich hat.
	Auflage string `json:"auflage,omitempty"`
	// Mehrjahresband (Migration 134, Antwort der Schule vom 22.09.2026): Das Buch bleibt über
	// die Spanne JahrgangVon..JahrgangBis beim Kind; die Frist rechnet bis zum Stichtag des
	// Schuljahres, in dem das Kind JahrgangBis beendet. Die Jahreszahl ist JahrgangBis, eine
	// zweite gibt es nicht.
	Mehrjahresband bool `json:"mehrjahresband"`
	// IstLernmittel: Schulbuch der Lernmittelfreiheit (Migration 093). Die Regeln —
	// Frist, Limit, öffentlicher Katalog, Löschfrist — lesen dieses Feld, nicht den Text.
	IstLernmittel bool `json:"ist_lernmittel"`
	// Fach, JahrgangVon, JahrgangBis kommen NUR aus dem Katalogisat-Import (Zerlegung
	// der Altsoftware-Signatur „LMF Bio 7", Schlagwörter, Zielgruppe) und gehen nur in den
	// Upsert; kein Leser füllt sie. 0 bzw. "" heißt „unbekannt, Bestand nicht anfassen".
	Fach        string `json:"-"`
	JahrgangVon int    `json:"-"`
	JahrgangBis int    `json:"-"`
	// Schlagworte kommen ebenso nur aus dem Katalogisat (MAB 710) und gehen nur in den Upsert:
	// an Titel, die noch keine tragen (docs/OFFEN.md 4.20, Stufe 3).
	Schlagworte []string `json:"-"`
	// Beschreibung enthält eine Inhaltsangabe oder Notizen zum Buch.
	Beschreibung string `json:"beschreibung,omitempty"`
	// CoverURL verweist auf das Bild des Buchumschlags.
	CoverURL string `json:"cover_url,omitempty"`
	// Medientyp klassifiziert die Art des Mediums (z. B. "Buch", "CD", "DVD").
	Medientyp string `json:"medientyp,omitempty"`
	// ErstelltAm ist der Erstellungszeitpunkt.
	ErstelltAm time.Time `json:"erstellt_am"`
	// AktualisiertAm ist der letzte Änderungszeitpunkt.
	AktualisiertAm time.Time `json:"aktualisiert_am"`
	// ErweiterteEigenschaften speichert zusätzliche dynamische Metadaten als JSON-Map.
	ErweiterteEigenschaften map[string]any `json:"erweiterteEigenschaften,omitempty"`

	// Bestand und Verfuegbar füllen NUR die Suchabfragen (SearchTitles,
	// SearchTitlesFuzzy) — Protokoll des Medienzentrums vom 16.09.2026, Punkt 4:
	// „Bücher, zu denen es keine Exemplare gibt, tauchen in der Trefferliste auf."
	// Ein Titel ohne Exemplare ist ein legitimer Zustand (angelegt ohne
	// Bestandsangabe, Altbestand aus Altsoftware) — verstecken wäre falsch, aber die
	// Trefferliste muss es SAGEN.
	//
	// Zeiger, weil „nicht mitgeliefert" und „null Exemplare" zwei verschiedene
	// Dinge sind: Jede andere Abfrage, die einen Titel liefert (Katalog, Import,
	// Bestellwesen), lässt die Felder nil, und die Oberfläche schreibt dann gar
	// nichts statt „0 Exemplare" über einen Titel, dessen Bestand niemand gezählt
	// hat.
	Bestand    *int `json:"bestand,omitempty"`
	Verfuegbar *int `json:"verfuegbar,omitempty"`
	// ImZulauf zählt die bestellten, noch nicht eingetroffenen Exemplare
	// (SQLBestandImZulauf) — gleiche Zeiger-Regel wie Bestand.
	ImZulauf *int `json:"im_zulauf,omitempty"`
}

// BookCopy repräsentiert ein physisches Einzelexemplar eines Buchs (Tabelle `buecher_exemplare`).
// Dieses Struct enthält zur Vereinfachung direkt gejointe Daten aus dem zugehörigen Buchtitel.
type BookCopy struct {
	// ID ist die UUID des konkreten Exemplars.
	ID string `json:"id"`
	// TitelID verweist auf die Metadaten des Buchtitels.
	TitelID string `json:"titel_id"`
	// BarcodeID ist die physische Inventar- oder Barcode-Nummer des Exemplars.
	BarcodeID string `json:"barcode_id"`
	// ZustandNotiz dokumentiert eventuelle Beschädigungen (z. B. "Wasserschaden") oder Reservierungen.
	ZustandNotiz string `json:"zustand_notiz"`
	// ErworbenAm ist das Kaufdatum oder Zugangsdatum des Exemplars.
	ErworbenAm time.Time `json:"erworben_am"`
	// IstAusleihbar gibt an, ob das Buch verliehen werden darf.
	IstAusleihbar bool `json:"ist_ausleihbar"`
	// IstAusgesondert markiert verloren gegangene, beschädigte oder ausgemusterte Bücher.
	IstAusgesondert bool `json:"ist_ausgesondert"`
	// ErstelltAm ist das System-Erfassungsdatum.
	ErstelltAm time.Time `json:"erstellt_am"`
	// AktualisiertAm ist das letzte Änderungsdatum.
	AktualisiertAm time.Time `json:"aktualisiert_am"`

	// Gejointe Felder aus der Tabelle buecher_titel:

	// Titel ist der Haupttitel des Werks.
	Titel string `json:"titel"`
	// Autor ist der Autor des Werks.
	Autor string `json:"autor"`
	// Verlag ist der Verlag des Werks.
	Verlag string `json:"verlag"`
	// ISBN ist die ISBN des Werks.
	ISBN string `json:"isbn"`
	// CoverURL ist das Coverbild des Werks.
	CoverURL string `json:"cover_url,omitempty"`
	// Medientyp ist die Medienart (z. B. "Buch").
	Medientyp string `json:"medientyp,omitempty"`
	// Signatur speichert die Bibliothekssignatur.
	Signatur string `json:"signatur,omitempty"`
	// Mehrjahresband und JahrgangBis kommen vom Titel (Migration 134): Bleibt das Buch über
	// mehrere Schuljahre beim Kind, rechnet die Fristregel bis zum Stichtag des Schuljahres,
	// in dem das Kind JahrgangBis beendet (internal/service/loan_rules.go).
	Mehrjahresband bool `json:"mehrjahresband"`
	JahrgangBis    int  `json:"jahrgang_bis"`
	// IstLernmittel: Schulbuch der Lernmittelfreiheit (buecher_titel.ist_lernmittel,
	// Migration 093) — Schuljahresfrist statt Tage, zählt nicht ins Ausleihlimit.
	IstLernmittel bool `json:"ist_lernmittel"`
	// ErweiterteEigenschaften speichert zusätzliche dynamische Metadaten als JSON-Map.
	ErweiterteEigenschaften map[string]any `json:"erweiterteEigenschaften,omitempty"`
}

// Loan repräsentiert einen aktiven oder historischen Ausleiheintrag in der Datenbank (Tabelle `ausleihen`).
type Loan struct {
	// ID ist die eindeutige ID (UUID) des Ausleihvorgangs.
	ID string `json:"id"`
	// ExemplarID verweist auf das ausgeliehene Buch (null bei Geräteausleihe).
	ExemplarID *string `json:"exemplar_id,omitempty"`
	// GeraetID verweist auf das ausgeliehene Hardware-Gerät (null bei Buchausleihe).
	GeraetID *string `json:"geraet_id,omitempty"`
	// SchuelerID verweist auf den ausleihenden Schüler (null bei Ausleihe an Lehrkraft).
	SchuelerID *string `json:"schueler_id,omitempty"`
	// AusleiherBenutzerID verweist auf die ausleihende Lehrkraft (null bei Ausleihe an Schüler).
	// AusgeliehenAm ist der genaue Zeitpunkt der Ausleihe.
	AusgeliehenAm time.Time `json:"ausgeliehen_am"`
	// RueckgabeFrist definiert den spätesten Abgabetermin.
	RueckgabeFrist time.Time `json:"rueckgabe_frist"`
	// RueckgabeAm ist der tatsächliche Rückgabezeitpunkt (null bei laufenden Ausleihen).
	RueckgabeAm *time.Time `json:"rueckgabe_am,omitempty"`
	// BearbeiterID verweist auf den Bibliotheksmitarbeiter, der die Ausleihe erfasst hat.
	// Nullbar: die DB-Spalte ist ON DELETE SET NULL, und der GDPR-Anonymisierungs-Job
	// setzt sie auf NULL. Als nicht-nullbarer string scheiterte der Scan mit
	// "cannot scan NULL into *string" → HTTP 500 im Kiosk (Scan/Rückgabe).
	BearbeiterID *string `json:"bearbeiter_id"`
	// RueckgabeBearbeiterID verweist auf den Mitarbeiter, der die Rückgabe erfasst hat (null bei laufenden Ausleihen).
	RueckgabeBearbeiterID *string `json:"rueckgabe_bearbeiter_id,omitempty"`
	// IstFremdrueckgabe zeigt an, ob das Buch von einer anderen Person zurückgebracht wurde.
	IstFremdrueckgabe bool `json:"ist_fremdrueckgabe"`
	// IstHandapparat markiert Dauerleihen (meist an Lehrer) zur Präsenznutzung im Unterricht.
	IstHandapparat bool `json:"ist_handapparat"`
}

// Geraet repräsentiert ein physisches Hardware-Gerät (z. B. Laptop, iPad) der Schule (Tabelle `geraete`).
type Geraet struct {
	// ID ist die UUID des Geräts.
	ID string `json:"id"`
	// Modellname ist der Name des Gerätemodells (z. B. "Lenovo ThinkPad L13").
	Modellname string `json:"modellname"`
	// Seriennummer ist die Hardware-Hersteller-Seriennummer zur eindeutigen Geräteidentifikation.
	Seriennummer *string `json:"seriennummer,omitempty"`
	// BarcodeID ist der Barcode-Aufkleber auf dem Gehäuse.
	BarcodeID string `json:"barcode_id"`
	// Zubehoer listet mitgelieferte Zubehörteile auf, die bei Ausleihe geprüft werden müssen (z. B. "Ladekabel, Stift").
	Zubehoer string `json:"zubehoer"`
	// IstAusleihbar gibt an, ob das Gerät verliehen werden darf (Falsch bei Defekt).
	IstAusleihbar bool `json:"ist_ausleihbar"`
	// IstAusgesondert kennzeichnet Geräte, die dauerhaft aus dem Bestand entfernt wurden.
	IstAusgesondert bool `json:"ist_ausgesondert"`
	// ZustandNotiz beschreibt Vorschäden oder Gebrauchsspuren.
	ZustandNotiz *string `json:"zustand_notiz,omitempty"`
	// ErstelltAm ist das Datum der Geräteerfassung.
	ErstelltAm time.Time `json:"erstellt_am"`
	// AktualisiertAm ist der letzte Aktualisierungszeitpunkt.
	AktualisiertAm time.Time `json:"aktualisiert_am"`
}
