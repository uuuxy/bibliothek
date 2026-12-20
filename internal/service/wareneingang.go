package service

import (
	"context"
	"errors"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"
)

// EingebuchtesExemplar ist ein Exemplar, das der Wareneingang eingebucht hat.
type EingebuchtesExemplar struct {
	BarcodeID string `json:"barcode_id"`
	Titel     string `json:"titel"`
	Autor     string `json:"autor"`
	// Abholfach nennt den Schüler, für den das Exemplar ins Abholfach gehört; leer heißt ins Regal.
	Abholfach string `json:"abholfach,omitempty"`
}

// WareneingangErgebnis ist, was ein Wareneingang gebucht hat. EtikettenOffen sind die Exemplare, deren
// Druck die Oberfläche danach anbietet: alle eingebuchten derselben Bestellungen ohne Etikett, auch
// die eines früheren Wareneingangs (repository.LadeOffeneEtikettenZumEingang).
type WareneingangErgebnis struct {
	Eingebucht     []EingebuchtesExemplar
	EtikettenOffen []EingebuchtesExemplar
}

// ErrNichtsEinzubuchen meldet, dass keines der genannten Exemplare im Zulauf stand: Ein
// anderer Platz war schneller, oder die Liste ist veraltet. Die Tür antwortet mit 404 und
// erkennt den Fall am Fehlerwert, nicht am Wortlaut der Meldung.
var ErrNichtsEinzubuchen = errors.New("keine zu aktualisierenden Exemplare gefunden (bereits freigegeben?)")

// WareneingangAngaben sind die Angaben eines Wareneingangs. parameter_strukturen_test.go
// verlangt, dass jedes Literal jedes Feld setzt: Ohne Bearbeiter stünde der Eintrag im Protokoll
// ohne ihn.
type WareneingangAngaben struct {
	ExemplarIDs  []string
	BearbeiterID string
}

// BucheWareneingang bucht die genannten Exemplare aus dem Zulauf ein und schreibt einen Eintrag
// ins Protokoll. Scheitert nur der Eintrag, bleibt die Buchung, und der Fehler steht im Log
// (meldeProtokollFehler).
func BucheWareneingang(ctx context.Context, pool db.Pool, protokollAbfragen *repository.ProtokollAbfragen, angaben WareneingangAngaben) (WareneingangErgebnis, error) {
	// Eine Transaktion: Das Exemplar kommt nur zusammen mit der Vormerkung, die es bedient, in
	// den Bestand.
	tx, err := pool.Begin(ctx)
	if err != nil {
		return WareneingangErgebnis{}, err
	}
	defer db.Verwerfe(ctx, tx)
	eingebucht, err := repository.BucheZulaufEin(ctx, tx, angaben.ExemplarIDs)
	if err != nil {
		return WareneingangErgebnis{}, err
	}
	if len(eingebucht) == 0 {
		return WareneingangErgebnis{}, ErrNichtsEinzubuchen
	}
	// Vor dem Festschreiben gelesen: Scheitert es, ist auch nichts eingebucht, und die Meldung stimmt.
	offen, err := repository.LadeOffeneEtikettenZumEingang(ctx, tx, angaben.ExemplarIDs)
	if err != nil {
		return WareneingangErgebnis{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return WareneingangErgebnis{}, err
	}

	meldeProtokollFehler("wareneingang-bulk", protokollAbfragen.ProtokolliereAdminAktion(ctx, angaben.BearbeiterID, "BULK_RECEIVE_ITEMS", map[string]any{
		"received_count": len(eingebucht),
		"message":        "Wareneingang als Massen-Freigabe gebucht",
	}))

	return WareneingangErgebnis{Eingebucht: alsEingebuchte(eingebucht), EtikettenOffen: alsEingebuchte(offen)}, nil
}

// alsEingebuchte liefert die Zeilen in der Form der Antwort, nie nil: Eine leere Liste kommt als [] an.
func alsEingebuchte(zeilen []repository.EingebuchtesExemplar) []EingebuchtesExemplar {
	liste := make([]EingebuchtesExemplar, 0, len(zeilen))
	for _, z := range zeilen {
		liste = append(liste, EingebuchtesExemplar(z))
	}
	return liste
}
