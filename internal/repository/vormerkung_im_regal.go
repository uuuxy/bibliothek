package repository

import (
	"context"
	"time"
)

// sqlVorgemerktImRegal ordnet den wartenden Schülern, die abholen dürfen, die Exemplare zu, die von
// ihrem Titel im Regal stehen: dem Ersten in der Schlange das erste, bis die Schüler oder die Exemplare
// zu Ende sind. Eine Zeile heißt: Dieses Buch ist für diese Vormerkung zurückzulegen. im_regal zählt die
// Exemplare, die dem Schüler nach denen vor ihm noch zur Wahl stehen.
//
// „Verfügbar“ (sqlExemplarNichtVorgemerkt), die Liste der Bibliothek (LadeImRegal) und das Verlängern
// (LadeLaufendeAusleihen) lesen diese eine Zuordnung. Welches Exemplar gemeint ist, ist ein Vorschlag:
// Die Theke nimmt jedes des Titels an. Vorn steht, was an seinem Platz nach der Signatur des Titels steht.
const sqlVorgemerktImRegal = `
	SELECT w.id AS vormerkung_id, f.id AS exemplar_id, f.anzahl - f.platz + 1 AS im_regal
	FROM (
		SELECT v.id, v.titel_id, row_number() OVER (PARTITION BY v.titel_id ORDER BY v.erstellt_am, v.id) AS platz
		FROM vormerkungen v JOIN schueler s ON s.id = v.schueler_id
		WHERE v.status = 'wartend' AND ` + sqlWartenderDarfAbholen + `
	) w
	JOIN (
		SELECT e.id, e.titel_id, count(*) OVER (PARTITION BY e.titel_id) AS anzahl,
		       row_number() OVER (PARTITION BY e.titel_id
		           ORDER BY e.standort IS NOT NULL, e.signatur IS NOT NULL, e.barcode_id) AS platz
		FROM buecher_exemplare e
		WHERE e.titel_id IN (SELECT titel_id FROM vormerkungen WHERE status = 'wartend') AND ` + sqlExemplarImRegal + `
	) f ON f.titel_id = w.titel_id AND f.platz = w.platz`

// VormerkungImRegal ist eine Vormerkung, für die ein Exemplar im Regal steht: Die Bibliothek holt es und
// scannt es an der Theke, dann liegt es für den Schüler im Abholfach.
type VormerkungImRegal struct {
	ID       string `json:"id"`
	TitelID  string `json:"titel_id"`
	Titel    string `json:"titel"`
	ISBN     string `json:"isbn,omitempty"`
	CoverURL string `json:"cover_url,omitempty"`
	// Signatur und Standort sagen, wo das Exemplar steht. Der Standort fehlt an einem Exemplar, das an
	// seinem Platz nach der Signatur steht.
	Signatur     string    `json:"signatur,omitempty"`
	Standort     string    `json:"standort,omitempty"`
	Klasse       string    `json:"klasse"`
	SchuelerName string    `json:"schueler_name"`
	ErstelltAm   time.Time `json:"erstellt_am"`
	// Verfuegbar zählt die Exemplare im Regal ohne die für Schüler, die vor ihm in der Schlange stehen.
	Verfuegbar int `json:"verfuegbar"`
}

// LadeImRegal liefert die Vormerkungen, für die ein Buch aus dem Regal zu holen ist, die älteste zuerst,
// zu den Titeln aus den Bereichen des Kontos kontoID wie bei den Klassensätzen (Reservierung).
func (a *VormerkungsAbfragen) LadeImRegal(ctx context.Context, kontoID string) ([]VormerkungImRegal, error) {
	rows, err := a.db.Query(ctx, `
		SELECT v.id, t.id, t.titel, COALESCE(t.isbn, ''), COALESCE(t.cover_url, ''),
		       COALESCE(e.signatur, t.signatur, ''), COALESCE(e.standort, ''),
		       COALESCE(s.klasse, ''), s.vorname || ' ' || s.nachname, v.erstellt_am, vm.im_regal
		FROM (`+sqlVorgemerktImRegal+`) vm
		JOIN vormerkungen v ON v.id = vm.vormerkung_id
		JOIN schueler s ON s.id = v.schueler_id
		JOIN buecher_titel t ON t.id = v.titel_id
		JOIN buecher_exemplare e ON e.id = vm.exemplar_id
		WHERE `+sqlKontoSiehtTitel("t", "$1")+`
		ORDER BY v.erstellt_am, v.id`, kontoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	liste := []VormerkungImRegal{}
	for rows.Next() {
		var v VormerkungImRegal
		if err := rows.Scan(&v.ID, &v.TitelID, &v.Titel, &v.ISBN, &v.CoverURL, &v.Signatur, &v.Standort,
			&v.Klasse, &v.SchuelerName, &v.ErstelltAm, &v.Verfuegbar); err != nil {
			return nil, zeileUnlesbar(err)
		}
		liste = append(liste, v)
	}
	return liste, rows.Err()
}

// ZaehleImRegal zählt, was LadeImRegal dem Konto liefert, für die Zahl am Menüpunkt.
func (a *VormerkungsAbfragen) ZaehleImRegal(ctx context.Context, kontoID string) (int, error) {
	var anzahl int
	err := a.db.QueryRow(ctx, `
		SELECT count(*)
		FROM (`+sqlVorgemerktImRegal+`) vm
		JOIN vormerkungen v ON v.id = vm.vormerkung_id
		JOIN buecher_titel t ON t.id = v.titel_id
		WHERE `+sqlKontoSiehtTitel("t", "$1"), kontoID).Scan(&anzahl)
	return anzahl, err
}

// IstFuerAndereVorgemerkt sagt, ob vor dem Leser mindestens so viele Schüler auf den Titel warten, wie
// Exemplare im Regal stehen: Dann bekommt er keins davon. Wer selbst vorgemerkt hat, steht an seinem Platz
// in der Schlange. Liegt für ihn schon ein Exemplar im Abholfach, nimmt er mit einem anderen niemandem
// etwas weg: Seines rückt zum Nächsten (LoescheErfuellteVormerkung).
func IstFuerAndereVorgemerkt(ctx context.Context, q Datenbank, titelID, leserID string) (bool, error) {
	var fuerAndere bool
	err := q.QueryRow(ctx, `
		SELECT count(*) > 0 AND count(*) >= (
			SELECT count(*) FROM buecher_exemplare e WHERE e.titel_id = $1 AND `+sqlExemplarImRegal+`)
		FROM vormerkungen v
		JOIN schueler s ON s.id = v.schueler_id
		LEFT JOIN vormerkungen eigene ON eigene.titel_id = v.titel_id AND eigene.schueler_id = $2
		WHERE v.titel_id = $1 AND v.status = 'wartend' AND `+sqlWartenderDarfAbholen+`
		  AND (eigene.id IS NULL OR (eigene.status = 'wartend' AND (v.erstellt_am, v.id) < (eigene.erstellt_am, eigene.id)))`,
		titelID, leserID).Scan(&fuerAndere)
	return fuerAndere, err
}
