package repository

// dsgvo_auskunft.go — die Abfragen der Auskunft nach Art. 15 DSGVO, die am Leser hängen:
// Stammdaten, Foto, Ausleihen, Schadensfälle, Vormerkungen, Bescheide, Nachbuch-Meldungen und
// die Einträge beider Protokolle. Den Teil am Zugangskonto liest dsgvo_konto.go.
// internal/repository/dsgvo_paar_vollstaendigkeit_test.go liest diese Datei und verlangt jede Tabelle mit
// Leserbezug in einer ihrer Abfragen.

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// DSGVOStammdatenZeile ist die Leserzeile, wie die Auskunft sie liest; die Felder in der
// Reihenfolge von dsgvoStammdatenSQL.
type DSGVOStammdatenZeile struct {
	ID                 string
	BarcodeID          string
	Vorname            string
	Nachname           string
	Klasse             string
	Geburtsdatum       *string
	AbgaengerJahr      int
	IstGesperrt        bool
	IstAbgaenger       bool
	LUSDID             *string
	Strasse            string
	Hausnummer         string
	Plz                string
	Ort                string
	ElternEmail        string
	Telefon            string
	Bemerkung          string
	Altdaten           json.RawMessage
	IstVonHandGesperrt bool
	Sperrgrund         *string
	ErstelltAm         time.Time
	AktualisiertAm     time.Time
	GeloeschtAm        *time.Time
	SchulEintrittAm    *string
	AbgaengerSeit      *time.Time
	LetzterVorgangAm   *time.Time
	LUSDBestaetigtAm   *time.Time
	AnonymisiertAm     *time.Time
	Art                string
	HatZugangskonto    bool
	NichtDoppeltAm     []time.Time
}

// Das Spalten-Gate (dsgvo_spalten_gate_pg_test.go) hält jede Abfrage hier gegen die Spalten ihrer
// Tabelle in der Datenbank.
//
// Anschrift und Kontakt sind in der Datenbank nullbar und werden in Texte gelesen; ohne
// COALESCE scheiterte das Lesen bei jedem Leser ohne Adresse. Gelesen wird die Tabelle leser,
// nicht die Sicht schueler: Über die Sicht endete die Auskunft für einen Kollegen mit „nicht
// gefunden".
const dsgvoStammdatenSQL = `
		SELECT id, COALESCE(barcode_id, '') AS barcode_id, vorname, nachname,
		       COALESCE(klasse, '') AS klasse, geburtsdatum::text,
		       COALESCE(abgaenger_jahr, 0) AS abgaenger_jahr,
		       ist_gesperrt, ist_abgaenger, ` + sqlLUSDID + ` AS lusd_id,
		       COALESCE(strasse, '') AS strasse, COALESCE(hausnummer, '') AS hausnummer,
		       COALESCE(plz, '') AS plz, COALESCE(ort, '') AS ort,
		       COALESCE(eltern_email, '') AS eltern_email,
		       COALESCE(telefon, '') AS telefon, COALESCE(bemerkung, '') AS bemerkung, altdaten,
		       is_manually_blocked, block_reason,
		       erstellt_am, aktualisiert_am, deleted_at,
		       schul_eintritt_am::text, abgaenger_seit, letzter_vorgang_am,
		       lusd_bestaetigt_am, anonymized_at,
		       art,
		       EXISTS (SELECT 1 FROM benutzer b WHERE b.leser_id = leser.id) AS hat_konto,
		       ARRAY(SELECT n.angelegt_am FROM leser_nicht_doppelt n
		             WHERE leser.id IN (n.leser_id, n.anderer_leser_id) ORDER BY n.angelegt_am) AS nicht_doppelt_am
		FROM leser
		WHERE id = $1`

// LadeDSGVOStammdaten liest die Leserzeile. Ohne Zeile: nil, kein Fehler.
func LadeDSGVOStammdaten(ctx context.Context, q Datenbank, id string) (*DSGVOStammdatenZeile, error) {
	var st DSGVOStammdatenZeile
	err := q.QueryRow(ctx, dsgvoStammdatenSQL, id).Scan(
		&st.ID, &st.BarcodeID, &st.Vorname, &st.Nachname, &st.Klasse, &st.Geburtsdatum,
		&st.AbgaengerJahr, &st.IstGesperrt, &st.IstAbgaenger, &st.LUSDID,
		&st.Strasse, &st.Hausnummer, &st.Plz, &st.Ort, &st.ElternEmail, &st.Telefon, &st.Bemerkung, &st.Altdaten,
		&st.IstVonHandGesperrt, &st.Sperrgrund,
		&st.ErstelltAm, &st.AktualisiertAm, &st.GeloeschtAm,
		&st.SchulEintrittAm, &st.AbgaengerSeit, &st.LetzterVorgangAm,
		&st.LUSDBestaetigtAm, &st.AnonymisiertAm,
		&st.Art, &st.HatZugangskonto, &st.NichtDoppeltAm,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &st, nil
}

const dsgvoFotoSQL = `SELECT aktualisiert_am FROM schueler_fotos WHERE schueler_id = $1`

// LadeDSGVOFotoStand nennt, wann das Ausweisfoto zuletzt gespeichert wurde. Ohne Foto: nil,
// kein Fehler.
func LadeDSGVOFotoStand(ctx context.Context, q Datenbank, id string) (*time.Time, error) {
	var aktualisiert time.Time
	err := q.QueryRow(ctx, dsgvoFotoSQL, id).Scan(&aktualisiert)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &aktualisiert, nil
}

// DSGVOAusleiheZeile ist eine Zeile von LadeDSGVOAusleihen.
type DSGVOAusleiheZeile struct {
	Gegenstand        string
	Barcode           string
	AusgeliehenAm     time.Time
	RueckgabeFrist    time.Time
	RueckgabeAm       *time.Time
	IstFremdrueckgabe bool
	IstHandapparat    bool
	Verlaengerungen   int
	Mahnstufe         int
	LetztesMahndatum  *time.Time
	GesuchtSeit       *time.Time
	GesuchtGrund      *string
}

const dsgvoAusleihenSQL = `
		SELECT COALESCE(t.titel, g.modellname, 'Unbekannt') AS gegenstand,
		       COALESCE(e.barcode_id, g.barcode_id, '') AS barcode,
		       a.ausgeliehen_am, a.rueckgabe_frist, a.rueckgabe_am, a.ist_fremdrueckgabe, a.ist_handapparat,
		       a.verlaengerungen, a.mahnstufe, a.letztes_mahndatum,
		       a.gesucht_seit, a.gesucht_grund
		FROM ausleihen a
		LEFT JOIN buecher_exemplare e ON e.id = a.exemplar_id
		LEFT JOIN buecher_titel t ON t.id = e.titel_id
		LEFT JOIN geraete g ON g.id = a.geraet_id
		WHERE a.schueler_id = $1
		ORDER BY a.ausgeliehen_am DESC, COALESCE(t.titel, g.modellname, '') COLLATE deutsch, a.id`

// LadeDSGVOAusleihen liest die Ausleihen des Lesers, die jüngste zuerst. Die Notiz einer Suche
// steht hier, weil ihr Protokolleintrag mit seiner eigenen Frist früher fallen kann als sie.
func LadeDSGVOAusleihen(ctx context.Context, q Datenbank, id string) ([]DSGVOAusleiheZeile, error) {
	return sammle(ctx, q, dsgvoAusleihenSQL, func(r pgx.Rows) (DSGVOAusleiheZeile, error) {
		var a DSGVOAusleiheZeile
		return a, r.Scan(&a.Gegenstand, &a.Barcode, &a.AusgeliehenAm, &a.RueckgabeFrist, &a.RueckgabeAm,
			&a.IstFremdrueckgabe, &a.IstHandapparat,
			&a.Verlaengerungen, &a.Mahnstufe, &a.LetztesMahndatum, &a.GesuchtSeit, &a.GesuchtGrund)
	}, id)
}

// DSGVOSchadensfallZeile ist eine Zeile von LadeDSGVOSchadensfaelle.
type DSGVOSchadensfallZeile struct {
	Gegenstand        string
	Barcode           string
	Art               string
	Beschreibung      string
	Betrag            string
	IstBezahlt        bool
	ErstelltAm        time.Time
	StorniertAm       *time.Time
	Stornierungsgrund *string
}

const dsgvoSchadensfaelleSQL = `
		SELECT COALESCE(t.titel, g.modellname, 'Unbekannt') AS gegenstand,
		       COALESCE(e.barcode_id, g.barcode_id, '') AS barcode, s.art,
		       s.beschreibung, s.betrag::text, s.ist_bezahlt, s.erstellt_am, s.storniert_am, s.stornierungsgrund
		FROM schadensfaelle s
		LEFT JOIN buecher_exemplare e ON e.id = s.exemplar_id
		LEFT JOIN buecher_titel t ON t.id = e.titel_id
		LEFT JOIN geraete g ON g.id = s.geraet_id
		WHERE s.schueler_id = $1
		ORDER BY s.erstellt_am DESC, s.id`

// LadeDSGVOSchadensfaelle liest die Schadens- und Verlustfälle des Lesers.
func LadeDSGVOSchadensfaelle(ctx context.Context, q Datenbank, id string) ([]DSGVOSchadensfallZeile, error) {
	return sammle(ctx, q, dsgvoSchadensfaelleSQL, func(r pgx.Rows) (DSGVOSchadensfallZeile, error) {
		var f DSGVOSchadensfallZeile
		return f, r.Scan(&f.Gegenstand, &f.Barcode, &f.Art, &f.Beschreibung, &f.Betrag, &f.IstBezahlt, &f.ErstelltAm, &f.StorniertAm, &f.Stornierungsgrund)
	}, id)
}

// DSGVOVormerkungZeile ist eine Zeile von LadeDSGVOVormerkungen.
type DSGVOVormerkungZeile struct {
	Titel             string
	Status            string
	Notiz             *string
	ErstelltAm        time.Time
	BereitgestelltBis *time.Time
}

const dsgvoVormerkungenSQL = `
		SELECT t.titel, v.status, v.notiz, v.erstellt_am, v.bereitgestellt_bis
		FROM vormerkungen v
		JOIN buecher_titel t ON t.id = v.titel_id
		WHERE v.schueler_id = $1
		ORDER BY v.erstellt_am DESC`

// LadeDSGVOVormerkungen liest die Vormerkungen des Lesers.
func LadeDSGVOVormerkungen(ctx context.Context, q Datenbank, id string) ([]DSGVOVormerkungZeile, error) {
	return sammle(ctx, q, dsgvoVormerkungenSQL, func(r pgx.Rows) (DSGVOVormerkungZeile, error) {
		var v DSGVOVormerkungZeile
		return v, r.Scan(&v.Titel, &v.Status, &v.Notiz, &v.ErstelltAm, &v.BereitgestelltBis)
	}, id)
}

// DSGVONachbuchZeile ist eine Zeile von LadeDSGVONachbuchMeldungen.
type DSGVONachbuchZeile struct {
	Rolle       string
	Ausweis     *string
	Barcode     string
	Ergebnis    string
	Grund       *string
	GescanntAm  time.Time
	QuittiertAm *time.Time
}

// Der gescannte Ausweis gehört dem Ausleiher: An einer Meldung, in der die Person nur Vorbesitzer ist,
// wäre er die Nummer eines anderen.
const dsgvoNachbuchSQL = `
		SELECT CASE WHEN ausleiher_schueler_id = $1 THEN 'ausleiher' ELSE 'vorbesitzer' END,
		       CASE WHEN ausleiher_schueler_id = $1 THEN ausweis_text END,
		       barcode, ergebnis, grund, gescannt_am, quittiert_am
		FROM nachbuch_meldungen
		WHERE ausleiher_schueler_id = $1 OR vorbesitzer_schueler_id = $1
		ORDER BY gescannt_am DESC`

// forderungAmBuch trifft, was eine Meldung über die Forderung am Buch sagt. Sie gehört dem, der es als
// verloren gemeldet hatte, und das ist selten die Person, die danach mit ihm an der Theke steht. Die
// eigenen Forderungen und Bescheide nennt die Auskunft in ihren Abschnitten.
var forderungAmBuch = regexp.MustCompile(`; Forderung über [^€]*€ storniert|Die Forderung über [^€]*€ ist storniert\. ?|Die Forderung steht auf Bescheid .*$`)

// LadeDSGVONachbuchMeldungen liest die Nachbuch-Meldungen, in denen die Person als Ausleiher
// oder Vorbesitzer steht. Nach der Tilgung findet die Abfrage nichts mehr: Beide
// Personenspalten sind dann NULL.
func LadeDSGVONachbuchMeldungen(ctx context.Context, q Datenbank, id string) ([]DSGVONachbuchZeile, error) {
	return sammle(ctx, q, dsgvoNachbuchSQL, func(r pgx.Rows) (DSGVONachbuchZeile, error) {
		var m DSGVONachbuchZeile
		if err := r.Scan(&m.Rolle, &m.Ausweis, &m.Barcode, &m.Ergebnis, &m.Grund, &m.GescanntAm, &m.QuittiertAm); err != nil {
			return m, err
		}
		if m.Grund != nil {
			*m.Grund = strings.TrimSpace(forderungAmBuch.ReplaceAllString(*m.Grund, ""))
		}
		return m, nil
	}, id)
}

// DSGVOBescheidZeile ist eine Zeile von LadeDSGVOBescheide.
type DSGVOBescheidZeile struct {
	Referenznummer         string
	Empfaenger             json.RawMessage
	BriefDatum             time.Time
	FristBis               time.Time
	Gesamtbetrag           string
	Status                 string
	UebergebenAm           *time.Time
	RueckgabeNachUebergabe bool
	ErledigtAm             *time.Time
	LetzterDruckAm         *time.Time
}

const dsgvoBescheideSQL = `
		SELECT b.referenznummer, b.empfaenger_snapshot, b.brief_datum, b.frist_bis, b.gesamtbetrag::text, ` + bescheidStatus + `,
		       b.uebergeben_am, b.rueckgabe_nach_uebergabe, b.erledigt_am, b.letzter_druck_am
		FROM schadensersatz_bescheide b
		WHERE b.schueler_id = $1
		ORDER BY b.brief_datum DESC, b.erstellt_am DESC, b.id`

// LadeDSGVOBescheide liest die Schadensersatz-Bescheide des Lesers. Nach der Anonymisierung
// findet die Abfrage nichts mehr: schueler_id ist dann NULL, der Brief bleibt als Beleg ohne
// Person.
func LadeDSGVOBescheide(ctx context.Context, q Datenbank, id string) ([]DSGVOBescheidZeile, error) {
	return sammle(ctx, q, dsgvoBescheideSQL, func(r pgx.Rows) (DSGVOBescheidZeile, error) {
		var b DSGVOBescheidZeile
		return b, r.Scan(&b.Referenznummer, &b.Empfaenger, &b.BriefDatum, &b.FristBis, &b.Gesamtbetrag, &b.Status,
			&b.UebergebenAm, &b.RueckgabeNachUebergabe, &b.ErledigtAm, &b.LetzterDruckAm)
	}, id)
}

// DSGVOProtokollZeile ist eine Zeile von LadeDSGVOProtokollEintraege.
type DSGVOProtokollZeile struct {
	Tabelle    string
	Aktion     string
	Akteur     string
	Zeitpunkt  time.Time
	Kontext    *string
	Gegenstand string
	Barcode    string
	Details    json.RawMessage
}

// dsgvoProtokollSQL lässt in details das Konto weg, das gebucht hat, wie die Spalte bearbeiter_id
// (Art. 15 Abs. 4 DSGVO). Nur aus einem Objekt: An einem einfachen Wert bricht der Operator ab.
const dsgvoProtokollSQL = `
		SELECT l.tabelle, l.aktion, l.akteur, l.timestamp, l.kontext,
		       CASE WHEN jsonb_typeof(l.details) = 'object' THEN l.details - '{bearbeiter_id,benutzer_id}'::text[]
		            ELSE COALESCE(l.details, 'null'::jsonb) END,
		       COALESCE(t.titel, g.modellname, ''), COALESCE(e.barcode_id, g.barcode_id, '')
		FROM audit_log l
		LEFT JOIN buecher_exemplare e ON l.tabelle = 'ausleihen' AND e.id = l.datensatz_id
		LEFT JOIN buecher_titel t ON t.id = e.titel_id
		LEFT JOIN geraete g ON l.tabelle = 'ausleihen' AND g.id = l.datensatz_id
		WHERE (l.tabelle = 'schueler' AND l.datensatz_id = $1::uuid)
		   OR (l.tabelle <> 'benutzer' AND l.details->>'schueler_id' = $1::text)
		   OR (l.tabelle = 'schadensfaelle' AND l.datensatz_id IN (SELECT id FROM schadensfaelle WHERE schueler_id = $1::uuid))
		   OR (l.tabelle = 'schadensersatz_bescheide' AND l.datensatz_id IN (SELECT id FROM schadensersatz_bescheide WHERE schueler_id = $1::uuid))
		ORDER BY ` + sqlProtokollJuengsteZuerst

// LadeDSGVOProtokollEintraege liest jeden Eintrag der Datensatz-Historie, der den Leser nennt: die
// Einträge an seiner Leserzeile (datensatz_id) und die jeder anderen Tabelle, die seine Kennung
// in details tragen — Ausleihe und Rückgabe (datensatz_id ist dort das Exemplar oder Gerät), die
// Stornierung einer Forderung, die Spur einer Ausleihe, Forderung oder Vormerkung, deren Titel
// gelöscht wurde. Die Bezahlung einer Forderung und die Rückgabe nach der Übergabe eines Bescheids
// tragen sie nicht und werden über die Forderung und den Bescheid gefunden. Den Löscheintrag eines
// Zugangskontos liest LadeDSGVOFruehereZugangskonten.
func LadeDSGVOProtokollEintraege(ctx context.Context, q Datenbank, id string) ([]DSGVOProtokollZeile, error) {
	return sammle(ctx, q, dsgvoProtokollSQL, func(r pgx.Rows) (DSGVOProtokollZeile, error) {
		var e DSGVOProtokollZeile
		return e, r.Scan(&e.Tabelle, &e.Aktion, &e.Akteur, &e.Zeitpunkt, &e.Kontext, &e.Details, &e.Gegenstand, &e.Barcode)
	}, id)
}

// DSGVOVerwaltungZeile ist eine Zeile von LadeDSGVOVerwaltungsEintraege.
type DSGVOVerwaltungZeile struct {
	Aktion     string
	Zeitpunkt  time.Time
	Gegenstand string
	Barcode    string
	Details    json.RawMessage
}

const dsgvoVerwaltungSQL = `
		SELECT l.aktion, l.zeitstempel, COALESCE(l.details, '{}'::jsonb),
		       COALESCE(t.titel, g.modellname, ''), COALESCE(e.barcode_id, g.barcode_id, '')
		FROM audit_logs l
		LEFT JOIN ausleihen a ON a.id::text = l.details->>'ausleihe_id' AND a.schueler_id = $1::uuid
		LEFT JOIN buecher_exemplare e ON e.id = a.exemplar_id
		LEFT JOIN buecher_titel t ON t.id = e.titel_id
		LEFT JOIN geraete g ON g.id = a.geraet_id
		WHERE l.details->>'schueler_id' = $1::text
		   OR a.id IS NOT NULL
		   OR l.details->>'bescheid_id' IN (SELECT id::text FROM schadensersatz_bescheide WHERE schueler_id = $1::uuid)
		ORDER BY l.zeitstempel DESC, l.id`

// LadeDSGVOVerwaltungsEintraege liest die Einträge des Verwaltungsprotokolls (audit_logs), die
// den Leser betreffen: über details->>'schueler_id', über seine Ausleihe (Frist von Hand, überfällige
// verlängert) oder über seinen Bescheid (übergeben).
func LadeDSGVOVerwaltungsEintraege(ctx context.Context, q Datenbank, id string) ([]DSGVOVerwaltungZeile, error) {
	return sammle(ctx, q, dsgvoVerwaltungSQL, func(r pgx.Rows) (DSGVOVerwaltungZeile, error) {
		var e DSGVOVerwaltungZeile
		return e, r.Scan(&e.Aktion, &e.Zeitpunkt, &e.Details, &e.Gegenstand, &e.Barcode)
	}, id)
}

// ProtokolliereDSGVOAuskunft hält fest, dass die Auskunft erteilt wurde (Rechenschaft).
// bearbeiterID ist nil, wenn kein angemeldetes Konto sie abgerufen hat.
func ProtokolliereDSGVOAuskunft(ctx context.Context, q Datenbank, id string, bearbeiterID *string, akteur string) error {
	_, err := q.Exec(ctx,
		`INSERT INTO audit_log (tabelle, aktion, datensatz_id, bearbeiter_id, akteur)
		 VALUES ('schueler', 'dsgvo_auskunft', $1::uuid, $2, $3)`,
		id, bearbeiterID, akteur,
	)
	return err
}
