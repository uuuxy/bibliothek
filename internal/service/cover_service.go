package service

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"bibliothek/db"
	"bibliothek/inventur"
	"bibliothek/pkg/safego"
)

// CoverService handles fetching book covers asynchronously.
type CoverService struct {
	db db.PgxPoolIface
	// katalog baut den Client für die Katalogdienste. Ein Test stellt die Dienste darüber
	// nach, statt DNB, Google Books und OpenLibrary im Netz zu fragen.
	katalog func() *inventur.MetadatenClient
}

// NewCoverService creates a new CoverService.
func NewCoverService(dbPool db.PgxPoolIface) *CoverService {
	return &CoverService{
		db:      dbPool,
		katalog: inventur.NeuerMetadatenClient,
	}
}

// coverSyncConcurrency bestimmt, wie viele Cover gleichzeitig von den externen Quellen
// (DNB/Google/OpenLibrary) geholt werden. Moderat gewählt: beseitigt den sequenziellen
// Flaschenhals (bei ~20k Titeln von Stunden auf Minuten), ohne die APIs zu überlasten.
const coverSyncConcurrency = 8

// coverSyncMinInterval drosselt die Titel-Rate GLOBAL über alle Worker. Pro Titel fallen
// bis zu ~5 externe HTTP-Calls an (DNB-SRU-Lookup + Cover-Kandidaten). Ungedrosselt
// hämmern 8 Worker beim Altbestands-Backfill (~14.000 Altsoftware-Titel) im zweistelligen
// req/s-Bereich auf die DNB — ein IP-Block dort würde auch den ISBN-Lookup am
// Ausleih-Pult lahmlegen, der über dieselbe Quell-IP läuft. 2 Titel/s ⇒ der komplette
// Altbestand ist in ~2 h durch; die Parallelität glättet dabei nur langsame Downloads.
const coverSyncMinInterval = 500 * time.Millisecond

// coverSyncRunning verhindert überlappende Sync-Läufe (Start, Cron und manueller
// Trigger erzeugen jeweils eine neue CoverService-Instanz) über einen prozessweiten Guard.
var coverSyncRunning atomic.Bool

type missingCover struct {
	ID   string
	ISBN string
}

// coverSyncAuswahl sind die Titel, die der Cover-Sync anfasst: noch nie versuchte
// (PENDING), fehlgeschlagene (FAILED, erneuter Versuch) sowie Alt-Titel mit externer
// Cover-URL (FOUND, aber nicht lokal) — diese werden auf ein lokales WebP migriert, damit
// nichts mehr extern (mit Hotlink-/Bot-Risiko) lädt.
//
// Ein lokales Cover (/uploads/) fasst er NIE an, egal was cover_status sagt: Bis zum
// 10.09.2026 blieb ein neuer Titel nach einem Hand-Upload auf 'PENDING', und der nächste
// Lauf überschrieb das hochgeladene Cover mit dem Treffer der Katalogdienste
// (Bestands-Durchgang, „Maschine gegen Hand").
const coverSyncAuswahl = `
		SELECT id, isbn FROM buecher_titel
		WHERE isbn IS NOT NULL AND isbn != ''
		  AND ` + coverNichtLokal + `
		  AND (
		        cover_status IN ('PENDING', 'FAILED')
		     OR COALESCE(cover_url, '') <> ''
		      )`

// coverNichtLokal heißt: Der Titel trägt kein lokal liegendes Cover. Die Bedingung gilt
// beim Auswählen und noch einmal bei jedem Schreiben. Dazwischen liegt die Laufzeit des
// Abgleichs; ein in dieser Zeit von Hand hochgeladenes Cover bleibt mit seinem Stand stehen.
const coverNichtLokal = `COALESCE(cover_url, '') NOT LIKE '/uploads/%'`

// SyncMissingCoversAsync lädt für alle Titel ohne lokales Cover die Cover parallel nach.
// Es werden PENDING- (noch nie versucht) UND FAILED-Titel (erneuter Versuch) verarbeitet,
// sodass transiente Fehler bei einem späteren Lauf automatisch nachgeholt werden.
func (s *CoverService) SyncMissingCoversAsync() {
	if !coverSyncRunning.CompareAndSwap(false, true) {
		log.Println("Cover Sync: Lauf bereits aktiv – überspringe.")
		return
	}
	defer coverSyncRunning.Store(false)
	// Panik-Netz für die ÄUSSERE Goroutine (nicht nur die Worker unten): Diese Funktion
	// läuft als `go SyncMissingCoversAsync()` ohne HTTP-Recovery. Ein Panik hier — etwa
	// beim Lesen der DB-Zeilen oder im Dispatch — risse sonst den gesamten Prozess mit.
	// Steht NACH dem Store(false)-Defer, damit auf einem Panik BEIDES läuft: recovern UND
	// das Running-Flag zurücksetzen (sonst überspringt jeder künftige Lauf für immer).
	defer safego.Guard("cover-sync")

	ctx := context.Background()

	// Verarbeitet: noch nie versuchte (PENDING), fehlgeschlagene (FAILED, erneuter Versuch)
	// sowie Alt-Titel mit externer Cover-URL (FOUND, aber nicht lokal) — diese werden auf
	// ein lokales WebP migriert, damit nichts mehr extern (mit Hotlink-/Bot-Risiko) lädt.
	rows, err := s.db.Query(ctx, coverSyncAuswahl)
	if err != nil {
		log.Printf("Cover Sync: Fehler beim Abrufen der fehlenden Cover: %v", err)
		return
	}

	var missing []missingCover
	for rows.Next() {
		var mc missingCover
		if err := rows.Scan(&mc.ID, &mc.ISBN); err == nil {
			missing = append(missing, mc)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		log.Printf("Cover Sync: Fehler beim Lesen der fehlenden Cover: %v", err)
		return
	}
	rows.Close()

	if len(missing) == 0 {
		log.Println("Cover Sync: Keine fehlenden Cover gefunden.")
		return
	}

	log.Printf("Cover Sync: Starte parallelen Download für %d Cover (%d Worker)...", len(missing), coverSyncConcurrency)

	client := s.katalog()

	var found, notFound, failed atomic.Int64
	// Gepuffert auf die Zahl der Aufgaben: Der Dispatcher blockiert damit NIE beim Senden.
	// Stirbt ein Worker (Panik, von seinem eigenen Guard gefangen) und liest nicht mehr,
	// hinge ein ungepufferter Kanal beim `jobs <- mc` für immer — und coverSyncRunning
	// bliebe true, sodass jeder weitere Lauf still übersprungen würde.
	jobs := make(chan missingCover, len(missing))
	var wg sync.WaitGroup

	// Globale Drossel: jeder Worker wartet vor JEDEM Titel auf den Ticker —
	// damit ist die Gesamtrate unabhängig von der Worker-Zahl hart begrenzt.
	throttle := time.NewTicker(coverSyncMinInterval)
	defer throttle.Stop()

	for i := 0; i < coverSyncConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer safego.Guard("cover-sync-worker")
			for mc := range jobs {
				<-throttle.C
				s.processCover(ctx, client, mc, &found, &notFound, &failed)
			}
		}()
	}

	for _, mc := range missing {
		jobs <- mc
	}
	close(jobs)
	wg.Wait()

	log.Printf("Cover Sync: Abgeschlossen. Gefunden: %d, Nicht gefunden: %d, Fehlgeschlagen: %d",
		found.Load(), notFound.Load(), failed.Load())
}

// processCover verarbeitet einen einzelnen Titel: Cover suchen (lädt es bei Erfolg als
// lokales WebP), und den Status in der Datenbank entsprechend setzen.
func (s *CoverService) processCover(ctx context.Context, client *inventur.MetadatenClient, mc missingCover, found, notFound, failed *atomic.Int64) {
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	res, err := client.SucheNachISBN(reqCtx, mc.ISBN)
	cancel()

	switch {
	case err != nil:
		failed.Add(1)
		s.setCoverStatus(ctx, mc.ID, "FAILED")
	case res.CoverURL != "":
		found.Add(1)
		if _, derr := s.db.Exec(ctx, `UPDATE buecher_titel SET cover_url = $1, cover_status = 'FOUND' WHERE id = $2 AND `+coverNichtLokal, res.CoverURL, mc.ID); derr != nil {
			log.Printf("Cover Sync: DB-Update für Titel %s fehlgeschlagen: %v", mc.ID, derr)
		}
	default:
		notFound.Add(1)
		s.setCoverStatus(ctx, mc.ID, "NOT_FOUND")
	}
}

// setCoverStatus aktualisiert den cover_status eines Titels (Best-Effort, geloggt).
func (s *CoverService) setCoverStatus(ctx context.Context, id, status string) {
	if _, err := s.db.Exec(ctx, `UPDATE buecher_titel SET cover_status = $1 WHERE id = $2 AND `+coverNichtLokal, status, id); err != nil {
		log.Printf("Cover Sync: Status %q für Titel %s konnte nicht gesetzt werden: %v", status, id, err)
	}
}
