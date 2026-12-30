package repository

// Der Teil der Auskunft nach Art. 15 DSGVO, der am Zugangskonto hängt: das Konto selbst, die
// Klassenleitungen, die eigenen Anfragen im Kollegiums-Portal, die Einträge des
// Verwaltungsprotokolls über das Konto und die Vorgänge, die die Person selbst bearbeitet hat
// (dsgvo_konto_vorgaenge.go). Die Auskunft gibt es für jeden Leser, auch für einen Kollegen.
// Den Teil am Leser liest dsgvo_auskunft.go.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// DSGVOZugangskonto ist das Konto, mit dem sich die Person anmeldet, samt allem, was über
// dieses Konto gespeichert ist. Nil in der Auskunft heißt: Auf diesen Leser zeigt kein Konto.
type DSGVOZugangskonto struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Vorname  string `json:"vorname"`
	Nachname string `json:"nachname"`
	Rolle    string `json:"rolle"`
	Aktiv    bool   `json:"aktiv"`
	// MitAbgangDeaktiviert: Das Konto wurde inaktiv, weil die Person als ehemalig markiert wurde.
	MitAbgangDeaktiviert bool       `json:"mit_abgang_deaktiviert"`
	ZugangBeantragtAm    *time.Time `json:"zugang_beantragt_am"`
	ErstelltAm           time.Time  `json:"erstellt_am"`
	AktualisiertAm       time.Time  `json:"aktualisiert_am"`
	// Anmeldeverfahren und LDAPKennung: welcher Server das Passwort prüft und der Name der Person
	// im Verzeichnisdienst.
	Anmeldeverfahren string `json:"anmeldeverfahren"`
	LDAPKennung      string `json:"ldap_kennung"`
	// Zustaendig: aus welchen Bereichen das Konto Klassensätze und Meldungen sieht.
	Zustaendig []string `json:"zustaendig"`
	// Die Klassen, deren Klassenleitung diese Adresse ist (klassen_lehrer_mapping): Dorthin
	// geht die Liste der überfälligen Medien einer Klasse.
	Klassenleitungen []string             `json:"klassenleitungen"`
	Anfragen         []DSGVOAnfrage       `json:"anfragen"`
	Ereignisse       []DSGVOKontoEreignis `json:"ereignisse_im_verwaltungsprotokoll"`
	// Was die Person mit diesem Konto selbst bearbeitet hat — ohne die Daten Dritter
	// (dsgvo_konto_vorgaenge.go).
	EigeneVorgaenge []DSGVOEigenerVorgang `json:"selbst_bearbeitete_vorgaenge"`
}

// DSGVOAnfrage ist ein Wunsch, eine Meldung oder eine Klassensatz-Reservierung, die die
// Person im Kollegiums-Portal gestellt hat.
type DSGVOAnfrage struct {
	Art           string     `json:"art"` // wunsch | meldung | klassensatz
	Titel         string     `json:"titel"`
	ISBN          string     `json:"isbn"`
	Klasse        string     `json:"klasse"`
	Anzahl        int        `json:"anzahl"` // nur beim Klassensatz, sonst 0
	Kommentar     string     `json:"kommentar"`
	ErstelltAm    time.Time  `json:"erstellt_am"`
	Erledigt      bool       `json:"erledigt"`
	ErledigtAm    *time.Time `json:"erledigt_am"` // bei einem alten Klassensatz leer
	ErledigtNotiz string     `json:"erledigt_notiz"`
}

// DSGVOKontoEreignis ist ein Eintrag des Verwaltungsprotokolls über das Konto: angelegt,
// geändert, selbst beantragt. Wer ihn ausgelöst hat (admin_id, IP-Adresse), ist eine andere
// Person und steht deshalb nicht darin.
type DSGVOKontoEreignis struct {
	Aktion    string          `json:"aktion"`
	Zeitpunkt time.Time       `json:"zeitpunkt"`
	Details   json.RawMessage `json:"details"`
}

// dsgvoKontoSQL ist die eine Spaltenliste des Kontos in der Auskunft. Das Spalten-Gate
// (dsgvo_spalten_gate_pg_test.go) hält sie gegen jede Spalte von benutzer.
const dsgvoKontoSQL = `
	SELECT id, email, vorname, nachname, rolle::text, aktiv, mit_abgang_deaktiviert, zugang_beantragt_am,
	       erstellt_am, aktualisiert_am, anmeldeverfahren, coalesce(ldap_kennung, ''), zustaendig
	FROM benutzer
	WHERE leser_id = $1`

// dsgvoAnfragenSQL liest beide Tabellen des Portals, in denen die Person als Anfragende
// steht. Der Titel einer Reservierung kommt aus dem Katalog; der eines Wunsches ist der
// Freitext der Lehrkraft.
const dsgvoAnfragenSQL = `
	SELECT art, titel_text, isbn, klasse, 0, kommentar, erstellt_am,
	       erledigt_am IS NOT NULL, erledigt_am, erledigt_notiz
	FROM lehrer_anliegen
	WHERE angefordert_von = $1
	UNION ALL
	SELECT 'klassensatz', t.titel, COALESCE(t.isbn, ''), k.klasse, k.anzahl,
	       COALESCE(k.notiz, ''), k.erstellt_am, k.erledigt, k.erledigt_am, k.erledigt_notiz
	FROM klassensatz_reservierungen k
	JOIN buecher_titel t ON t.id = k.titel_id
	WHERE k.angefordert_von = $1
	ORDER BY 7 DESC`

// dsgvoKontoEreignisseSQL findet die Einträge über das Konto: Jeder Schreiber setzt die
// Kennung des Kontos als ziel_id. Zwei Formen älterer Zeilen tragen sie nicht: die
// Selbstanmeldung (dort steht das Konto als admin_id) und die Anlage durch die Verwaltung,
// die nur die Adresse trug. Für sie gilt der Vergleich über die Adresse, und nur ab der
// Anlage dieses Kontos: Eine frühere Zeile mit derselben Adresse gehörte zu einem anderen,
// inzwischen gelöschten Konto.
const dsgvoKontoEreignisseSQL = `
	SELECT aktion, zeitstempel, details
	FROM audit_logs
	WHERE details->>'ziel_id' = $1::text
	   OR (aktion = 'SELBSTANMELDUNG' AND admin_id = $1::uuid)
	   OR (aktion = 'USER_CREATE' AND NOT details ? 'ziel_id'
	       AND lower(details->>'email') = lower($2) AND zeitstempel >= $3)
	ORDER BY zeitstempel DESC, id`

const dsgvoKlassenleitungenSQL = `
	SELECT klasse FROM klassen_lehrer_mapping
	WHERE lower(lehrer_email) = lower($1)
	ORDER BY klasse COLLATE deutsch`

// LadeDSGVOZugangskonto liest das Konto, das auf diesen Leser zeigt, samt allem, was daran
// hängt. Ohne Konto: nil, kein Fehler.
func LadeDSGVOZugangskonto(ctx context.Context, q Datenbank, leserID string) (*DSGVOZugangskonto, error) {
	var k DSGVOZugangskonto
	err := q.QueryRow(ctx, dsgvoKontoSQL, leserID).Scan(
		&k.ID, &k.Email, &k.Vorname, &k.Nachname, &k.Rolle, &k.Aktiv, &k.MitAbgangDeaktiviert, &k.ZugangBeantragtAm,
		&k.ErstelltAm, &k.AktualisiertAm, &k.Anmeldeverfahren, &k.LDAPKennung, &k.Zustaendig)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("zugangskonto: %w", err)
	}

	if k.Klassenleitungen, err = sammle(ctx, q, dsgvoKlassenleitungenSQL, func(r pgx.Rows) (string, error) {
		var klasse string
		return klasse, r.Scan(&klasse)
	}, k.Email); err != nil {
		return nil, fmt.Errorf("klassenleitungen: %w", err)
	}
	if k.Anfragen, err = sammle(ctx, q, dsgvoAnfragenSQL, func(r pgx.Rows) (DSGVOAnfrage, error) {
		var a DSGVOAnfrage
		return a, r.Scan(&a.Art, &a.Titel, &a.ISBN, &a.Klasse, &a.Anzahl, &a.Kommentar,
			&a.ErstelltAm, &a.Erledigt, &a.ErledigtAm, &a.ErledigtNotiz)
	}, k.ID); err != nil {
		return nil, fmt.Errorf("anfragen: %w", err)
	}
	if k.Ereignisse, err = sammle(ctx, q, dsgvoKontoEreignisseSQL, func(r pgx.Rows) (DSGVOKontoEreignis, error) {
		var e DSGVOKontoEreignis
		return e, r.Scan(&e.Aktion, &e.Zeitpunkt, &e.Details)
	}, k.ID, k.Email, k.ErstelltAm); err != nil {
		return nil, fmt.Errorf("kontoereignisse: %w", err)
	}
	if k.EigeneVorgaenge, err = ladeDSGVOEigeneVorgaenge(ctx, q, k.ID); err != nil {
		return nil, err
	}
	return &k, nil
}

// sammle liest alle Zeilen einer Abfrage in eine Liste — leer statt nil, damit die
// abgerufene Auskunft „keine" sagt und nicht „unbekannt".
func sammle[T any](ctx context.Context, q Datenbank, sql string, lies func(pgx.Rows) (T, error), args ...any) ([]T, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := lies(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// DSGVOFrueheresZugangskonto ist ein gelöschtes Konto, das auf diesen Leser zeigte, samt den
// Einträgen über das Konto, die nach dem Löschen noch zu finden sind. Nach dem Löschen führt
// kein Fremdschlüssel mehr vom Leser zum Konto; der Weg ist der Löscheintrag
// (konto_loeschspur.go), der die Leserkennung trägt. Ältere Löscheinträge tragen sie nicht und
// bleiben hier unsichtbar.
type DSGVOFrueheresZugangskonto struct {
	ID          string    `json:"id"`
	GeloeschtAm time.Time `json:"geloescht_am"`
	Email       string    `json:"email"`
	Rolle       string    `json:"rolle"`
	// Nur die Einträge, die das Konto als ziel_id tragen (Anlage, Änderung). Was die Person
	// mit dem Konto bearbeitet hat, trug die Kennung des Kontos in einer Spalte mit
	// ON DELETE SET NULL und ist ihr nicht mehr zuzuordnen.
	Ereignisse []DSGVOKontoEreignis `json:"ereignisse_im_verwaltungsprotokoll"`
}

// dsgvoFruehereKontenBedingung findet die gelöschten Konten eines Lesers. Auskunft und Akte lesen
// sie über dieselbe Bedingung: Die Akte sperrt die Auskunft genau dann, wenn der Server ablehnt.
const dsgvoFruehereKontenBedingung = `tabelle = 'benutzer' AND aktion = 'DELETE' AND details->>'schueler_id' = $1::text`

const dsgvoFruehereKontenSQL = `
	SELECT datensatz_id::text, timestamp, coalesce(details->>'email', ''), coalesce(details->>'rolle', '')
	FROM audit_log
	WHERE ` + dsgvoFruehereKontenBedingung + `
	ORDER BY timestamp DESC, id`

const dsgvoFruehereKontoEreignisseSQL = `
	SELECT aktion, zeitstempel, details
	FROM audit_logs
	WHERE details->>'ziel_id' = $1::text
	ORDER BY zeitstempel DESC, id`

// ZaehleFruehereZugangskonten zählt die gelöschten Konten dieses Lesers, ohne sie zu lesen.
func ZaehleFruehereZugangskonten(ctx context.Context, q Datenbank, leserID string) (int, error) {
	var anzahl int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE `+dsgvoFruehereKontenBedingung, leserID).Scan(&anzahl); err != nil {
		return 0, fmt.Errorf("frühere zugangskonten zählen: %w", err)
	}
	return anzahl, nil
}

// LadeDSGVOFruehereZugangskonten liest die gelöschten Konten dieses Lesers. Leer statt nil,
// damit die abgerufene Auskunft „keine" sagt und nicht „unbekannt".
func LadeDSGVOFruehereZugangskonten(ctx context.Context, q Datenbank, leserID string) ([]DSGVOFrueheresZugangskonto, error) {
	konten, err := sammle(ctx, q, dsgvoFruehereKontenSQL, func(r pgx.Rows) (DSGVOFrueheresZugangskonto, error) {
		var k DSGVOFrueheresZugangskonto
		return k, r.Scan(&k.ID, &k.GeloeschtAm, &k.Email, &k.Rolle)
	}, leserID)
	if err != nil {
		return nil, fmt.Errorf("frühere zugangskonten: %w", err)
	}
	for i := range konten {
		if konten[i].Ereignisse, err = sammle(ctx, q, dsgvoFruehereKontoEreignisseSQL, func(r pgx.Rows) (DSGVOKontoEreignis, error) {
			var e DSGVOKontoEreignis
			return e, r.Scan(&e.Aktion, &e.Zeitpunkt, &e.Details)
		}, konten[i].ID); err != nil {
			return nil, fmt.Errorf("einträge eines früheren kontos: %w", err)
		}
	}
	return konten, nil
}
