package repository

import (
	"context"
	"errors"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/betrag"
)

// SchadensArt ist die Fallgruppe einer Forderung, eines der beiden Kästchen im Formular des
// Bescheids (chk_schaden_art): Sie entscheidet, welches Kästchen der Brief ankreuzt und ob er
// die Rückgabe verlangt. Ein eigener Typ, damit sie in der Parameterliste von Melde nicht mit
// der Beschreibung vertauscht wird.
type SchadensArt string

const (
	// SchadensArtNichtZurueck heißt: verloren oder nicht ordnungsgemäß zurückgegeben.
	SchadensArtNichtZurueck SchadensArt = "nicht_zurueckgegeben"
	// SchadensArtBeschaedigt heißt: so stark beschädigt zurückgegeben, dass es unbrauchbar ist.
	SchadensArtBeschaedigt SchadensArt = "beschaedigt"
)

// IstGueltig meldet, ob a einer der beiden Werte ist.
func (a SchadensArt) IstGueltig() bool {
	return a == SchadensArtNichtZurueck || a == SchadensArtBeschaedigt
}

// SchadensAbfragen bucht einen Verlust oder Schaden an einer Ausleihe und liest die
// Schadensfälle eines Lesers.
type SchadensAbfragen struct {
	db db.Pool
}

// Schadensfall ist eine Zeile der Liste der Forderungen in der Akte eines Lesers. Titel und
// BarcodeID nennen beim Gerät Modell und Gerätenummer; Zeiger, weil die Liste sie über LEFT JOIN
// liest und sich NULL nicht in einen Text lesen lässt.
type Schadensfall struct {
	ID                string      `json:"id"`
	Beschreibung      string      `json:"beschreibung"`
	Betrag            betrag.Cent `json:"betrag"`
	IstBezahlt        bool        `json:"ist_bezahlt"`
	ErstelltAm        time.Time   `json:"erstellt_am"`
	StorniertAm       *time.Time  `json:"storniert_am"`
	Stornierungsgrund *string     `json:"stornierungsgrund"`
	Titel             *string     `json:"titel"`
	BarcodeID         *string     `json:"barcode_id"`
	// BescheidID nennt den Schadensersatz-Bescheid, auf dem die Forderung steht. Die Akte
	// bietet „Bescheid erstellen" nur an, solange eine offene Forderung ohne Brief da ist.
	BescheidID *string `json:"bescheid_id"`
}

// NewSchadensAbfragen liefert die Abfragen der Schadensfälle an Postgres.
func NewSchadensAbfragen(db db.Pool) *SchadensAbfragen {
	return &SchadensAbfragen{db: db}
}

// LadeZuLeser liefert alle Schadensfälle eines Lesers, die neuesten zuerst, für die Liste der
// Forderungen in der Akte. Eine Forderung steht an einem Exemplar oder an einem Gerät
// (check_damage_item), deshalb beide mit LEFT JOIN.
func (a *SchadensAbfragen) LadeZuLeser(ctx context.Context, leserID string) ([]Schadensfall, error) {
	rows, err := a.db.Query(ctx, `
		SELECT sf.id, sf.beschreibung, sf.betrag, sf.ist_bezahlt, sf.erstellt_am,
		       sf.storniert_am, sf.stornierungsgrund, COALESCE(t.titel, g.modellname),
		       COALESCE(e.barcode_id, g.barcode_id), sf.bescheid_id
		FROM schadensfaelle sf
		LEFT JOIN buecher_exemplare e ON sf.exemplar_id = e.id
		LEFT JOIN buecher_titel t ON e.titel_id = t.id
		LEFT JOIN geraete g ON sf.geraet_id = g.id
		WHERE sf.schueler_id = $1
		ORDER BY sf.erstellt_am DESC, COALESCE(t.titel, g.modellname) COLLATE deutsch, sf.id
	`, leserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	faelle := []Schadensfall{}
	for rows.Next() {
		var f Schadensfall
		if err := rows.Scan(&f.ID, &f.Beschreibung, &f.Betrag, &f.IstBezahlt, &f.ErstelltAm,
			&f.StorniertAm, &f.Stornierungsgrund, &f.Titel, &f.BarcodeID, &f.BescheidID); err != nil {
			return nil, err
		}
		faelle = append(faelle, f)
	}
	return faelle, rows.Err()
}

// ErrExemplarNeuVerliehen meldet, dass das Exemplar an jemand anderen ausgeliehen wurde,
// während das Formular der Schadensmeldung offen stand. Die Tür antwortet mit 409.
var ErrExemplarNeuVerliehen = errors.New("exemplar inzwischen neu ausgeliehen")

// ErrAusleiheOhneBuch meldet eine Geräteausleihe am Bescheid, der nur Bücher nimmt, oder eine
// Ausleihe ohne Buch und ohne Gerät. Die Tür antwortet mit 409.
var ErrAusleiheOhneBuch = errors.New("ausleihe ohne buch")

// Melde bucht einen Verlust oder Schaden an einer Ausleihe in eigener Transaktion, für
// „Verlust oder Schaden melden" in der Akte. Schuldner und Exemplar nimmt es nicht entgegen: Beide
// stehen an der Ausleihe. Den Rumpf (meldeSchaden) ruft auch der Bescheid, in seiner Transaktion.
// Geliefert werden der Schadensfall (leer ohne Forderung) und der Leser, dessen Akte sich ändert: der
// der Ausleihe, leer, wenn sie von ihm getrennt ist oder das Buch schon für einen Wartenden im
// Abholfach lag (dann sind es zwei Akten).
//
// 0 € heißt keine Forderung: Gebucht wird nur der Bestand, wie beim Kollegium. So trägt die Schule
// einen Verlust, ohne dass eine offene Forderung über 0 € die Theke warnen und die Löschfrist halten ließe.
func (a *SchadensAbfragen) Melde(ctx context.Context, ausleiheID, bearbeiterID, beschreibung string, art SchadensArt, hoehe betrag.Cent) (schadensID, leserID string, err error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer db.Verwerfe(ctx, tx)

	// Beschädigt zurückgegeben lässt sich auch nach der Rückgabe melden, wenn das Buch schon für
	// den Nächsten im Abholfach liegt; meldeSchaden nimmt es dort heraus.
	schadensID, imAbholfach, err := meldeSchaden(ctx, tx, schadensMeldung{
		ausleiheID:    ausleiheID,
		bearbeiterID:  bearbeiterID,
		beschreibung:  beschreibung,
		art:           art,
		betrag:        hoehe,
		weg:           AussonderungsWegSchaden,
		ohneForderung: hoehe == 0,
	})
	if err != nil {
		return "", "", err
	}
	if err := tx.QueryRow(ctx, `SELECT coalesce(schueler_id::text, '') FROM ausleihen WHERE id = $1`,
		ausleiheID).Scan(&leserID); err != nil {
		return "", "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", "", err
	}
	if imAbholfach {
		leserID = ""
	}
	return schadensID, leserID, nil
}
