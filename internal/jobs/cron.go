// Package jobs fährt die zeitgesteuerten Läufe des Servers: die Löschläufe nach den
// eingestellten Fristen, die Sicherung der Datenbank mit ihrer Restore-Probe, den Verfall von
// Vormerkungen und die Abgleiche der Cover und der Angaben. Der Zeitplan rechnet in UTC.
package jobs

import (
	"context"
	"log/slog"
	"os"
	"sync/atomic"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/safego"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"

	"github.com/robfig/cron/v3"
)

// Zeitplan meldet die Läufe beim Cron an und führt sie aus.
type Zeitplan struct {
	pool              db.Pool
	protokollAbfragen systemProtokoll
	// leserLoeschung löscht einen Leser endgültig; die Vorgabe sind die Abfragen der Leser am
	// Pool, ein Test setzt eine Attrappe ein.
	leserLoeschung leserLoeschung
	cron           *cron.Cron
	// probeLaeuft hält zwei Restore-Proben auseinander (fuehreRestoreProbeAus).
	probeLaeuft atomic.Bool
}

// leserLoeschung sind die zwei Wege, auf denen ein nächtlicher Lauf einen Leser endgültig löscht
// (repository.LeserAbfragen).
type leserLoeschung interface {
	// LoescheAusDemPapierkorb entfernt einen Leser aus dem Papierkorb, wenn er beim
	// Löschen noch löschreif ist; false heißt, er ist es nicht mehr.
	LoescheAusDemPapierkorb(ctx context.Context, leserID string) (bool, error)
	// LoescheAbgaengerEndgueltig entfernt einen Abgänger, den der Lauf zum Zeitpunkt jetzt
	// ausgewählt hat, wenn er beim Löschen noch löschreif ist; false heißt, er ist es nicht mehr.
	LoescheAbgaengerEndgueltig(ctx context.Context, leserID string, jetzt time.Time) (bool, error)
}

// systemProtokoll schreibt die Einträge der nächtlichen Läufe (repository.ProtokollAbfragen).
type systemProtokoll interface {
	// ProtokolliereSystemAktion schreibt einen Eintrag ohne Bearbeiter, für einen Vorgang des
	// Programms selbst.
	ProtokolliereSystemAktion(ctx context.Context, tabelle string, aktion string, kontext string, details map[string]any) error
}

// NewZeitplan baut den Zeitplan.
//
// Er rechnet fest in UTC (WithLocation), nicht in time.Local. Sonst hinge er an der Zeitzone
// des Containers: Setzt jemand TZ=Europe/Berlin (die .env.example empfiehlt es für lesbare
// Logs), liefe die Sicherung "30 2 * * *" in der Nacht der Umstellung auf Sommerzeit ins Leere,
// denn 02:30 Ortszeit gibt es dann nicht, und die Sicherung fiele unbemerkt aus. In UTC gibt es
// keine Umstellung; die Kommentare unten rechnen deshalb in UTC.
func NewZeitplan(pool db.Pool, protokollAbfragen systemProtokoll) *Zeitplan {
	return &Zeitplan{
		pool:              pool,
		protokollAbfragen: protokollAbfragen,
		leserLoeschung:    repository.NewLeserAbfragen(pool),
		cron:              cron.New(cron.WithLocation(time.UTC), cron.WithChain(fangePanic)),
	}
}

// fangePanic ist die Hülle jedes Laufs im Zeitplan: Die Bibliothek fängt kein Panic, und eines
// beendete den ganzen Server. So endet nur der Lauf, und der nächste kommt zu seiner Zeit.
func fangePanic(lauf cron.Job) cron.Job {
	return cron.FuncJob(func() { safego.FuehreAus("zeitplan", lauf.Run) })
}

// Die drei Zeiten der Nacht hängen aneinander: erst die Sicherung, dann die Aufbewahrung des
// Protokolls, dann am Sonntag die Restore-Probe. Die Reihenfolge prüft zeitplan_test.go.
const (
	zeitSicherung             = "30 2 * * *"
	zeitProtokollAufbewahrung = "0 3 * * *"
	zeitRestoreProbe          = "30 3 * * 0"
	// zeitAdressabgleich: am Ersten jedes Monats, nach den Läufen der Nacht.
	zeitAdressabgleich = "30 4 1 * *"
	// zeitVormerkungsVerfall: zur vollen Stunde. Jede Abholfrist endet um 23:59:59 in der Zone
	// der Schule (schulzeit.TagesEnde), und deren Mitternacht ist immer eine volle Stunde in UTC.
	zeitVormerkungsVerfall = "0 * * * *"
)

// PlaneAdressabgleich meldet den monatlichen Abgleich der Adressen mit dem Webmail an. Er steht
// bei den Türen der Systempflege (internal/api/system/adressabgleich_lauf.go), die erst nach dem Zeitplan
// entstehen; deshalb kommt er nach dem Start dazu.
func (z *Zeitplan) PlaneAdressabgleich(ctx context.Context, lauf func(context.Context)) {
	if _, err := z.cron.AddFunc(zeitAdressabgleich, func() { lauf(ctx) }); err != nil {
		slog.Error("Scheduler: Failed to register address sync job", "fehler", err)
	}
}

// PlaneVormerkungsVerfall meldet den Verfall der Abholfristen beim Cron an und lässt ihn einmal
// gleich laufen. melde sagt den offenen Seiten, dass Vormerkungen verfallen und Wartende nachgerückt
// sind (tuer.Basis.MeldeAusleihAenderung); der Server reicht es nach seinem Aufbau herein.
func (z *Zeitplan) PlaneVormerkungsVerfall(ctx context.Context, melde func(leserID string)) {
	lauf := func() {
		if z.fuehreVormerkungsVerfallAus(ctx) {
			melde("")
		}
	}
	// Stündlich abgelaufene Vormerkungen im Zustand „abholbereit" verfallen lassen (wer nicht
	// abholt, verliert den Platz) und das Exemplar dem nächsten Wartenden zuteilen. Ohne den
	// Lauf bliebe eine nicht abgeholte Vormerkung für immer 'abholbereit', und die Wartenden
	// dahinter kämen nie an die Reihe.
	if _, err := z.cron.AddFunc(zeitVormerkungsVerfall, lauf); err != nil {
		slog.Error("Scheduler: Failed to register vormerkung expiry job", "fehler", err)
	}
	// Einmal beim Start: Lief der Server zur vollen Stunde nach einem Fristende nicht, bliebe das
	// Buch sonst bis zum nächsten Lauf für den reserviert, dessen Frist schon um ist.
	go safego.FuehreAus("zeitplan", lauf)
}

// Starte meldet alle Läufe beim Cron an und startet ihn. Die Läufe bekommen ctx, den Kontext
// des Servers: Fährt er herunter, brechen sie ab. Die Abgleiche der Cover und der Angaben teilt er
// mit dem Start, damit von keinem zwei Läufe zugleich laufen.
func (z *Zeitplan) Starte(ctx context.Context, coverAbgleich *service.CoverDienst, angabenAbgleich *service.AngabenDienst) {
	// Täglich um Mitternacht: Anonymisierung und Löschung nach DSGVO.
	if _, err := z.cron.AddFunc("0 0 * * *", func() { z.fuehreNaechtlicheDSGVOAus(ctx) }); err != nil {
		slog.Error("Scheduler: Failed to register GDPR jobs", "fehler", err)
		return
	}

	// Täglich um 03:00 UTC die Aufbewahrung des Protokolls, nach der Sicherung (02:30), damit
	// die Sicherung des Tages die Einträge noch vor ihrer Löschung enthält.
	if _, err := z.cron.AddFunc(zeitProtokollAufbewahrung, func() { z.fuehreProtokollAufbewahrungAus(ctx) }); err != nil {
		slog.Error("Scheduler: Failed to register audit retention job", "fehler", err)
	}

	// Täglich um 02:30 UTC die verschlüsselte Sicherung der Datenbank, in einer ruhigen Zeit.
	backup := &BackupLauf{}

	// Beim Start sagen, nicht erst um 02:30 in einer Logzeile, die niemand liest.
	//
	// Ohne BACKUP_ENCRYPTION_KEY überspringt sich die Sicherung (internal/jobs/backup.go) ohne Meldung.
	// Das ist der gefährlichste Zustand des Programms: Alles läuft normal, und erst wenn jemand
	// eine Sicherung braucht, stellt sich heraus, dass es nie eine gab. Der Wächter der
	// Verwaltung (internal/api/system/backup_stand.go) meldet den Fall als "critical", dafür muss aber
	// jemand hinsehen. Diese Zeile steht im Log des Starts. Ist die eigene Sicherung abgeschaltet
	// (Einstellungen → Sicherung), fehlt der Schlüssel mit Absicht.
	switch {
	case z.sicherungAbgeschaltet(ctx):
		slog.Info("Die eigene Sicherung ist abgeschaltet (Einstellungen → Sicherung); es gilt die Sicherung des Servers.")
	case os.Getenv("BACKUP_ENCRYPTION_KEY") == "":
		slog.Error("BACKUP_ENCRYPTION_KEY ist nicht gesetzt — es werden KEINE Datenbank-Backups erstellt. Der nächtliche Job überspringt sich. Variable in der .env setzen und den Stack neu starten.")
	case IstSchluesselSchwach(os.Getenv("BACKUP_ENCRYPTION_KEY")):
		slog.Warn("BACKUP_ENCRYPTION_KEY ist zu kurz. Auch scrypt rettet eine kurze Passphrase nicht — sie ist an einer entwendeten Backup-Datei offline durchprobierbar.", "mindestlaenge", minBackupSchluesselLaenge)
	}

	if _, err := z.cron.AddFunc(zeitSicherung, func() { z.fuehreNachtsicherungAus(ctx, backup) }); err != nil {
		slog.Error("Scheduler: Failed to register backup job", "fehler", err)
	}

	// Stündlich die abgelaufenen Idempotenz-Schlüssel löschen, damit die Tabelle nicht ohne
	// Grenze wächst. 24 Stunden reichen weit über die Wiederholung eines Scans hinaus.
	if _, err := z.cron.AddFunc("17 * * * *", func() {
		z.fuehreIdempotenzBereinigungAus(ctx)
	}); err != nil {
		slog.Error("Scheduler: Failed to register idempotency cleanup job", "fehler", err)
	}

	// Alle sechs Stunden fehlende und gescheiterte Cover nachladen (neu importierte Titel und
	// vorübergehende Fehler, Status FAILED); dabei entsteht das WebP im Haus. Danach leere Angaben
	// aus der DNB ergänzen, nicht zugleich: Beide fragen die DNB. Läuft einer der beiden noch vom
	// Start, entfällt er hier.
	if _, err := z.cron.AddFunc("0 */6 * * *", func() {
		coverAbgleich.GleicheFehlendeCoverAb(ctx)
		angabenAbgleich.ErgaenzeFehlendeAngaben(ctx)
	}); err != nil {
		slog.Error("Scheduler: Failed to register cover resync job", "fehler", err)
	}

	// Wöchentlich die Restore-Probe, Sonntag 03:30 UTC, nach der Sicherung (02:30) und der
	// Aufbewahrung des Protokolls (03:00), damit sie die jüngste Datei prüft und keinem Lauf in
	// die Quere kommt. Sie belegt, dass die echten Dateien auf der Platte sich wiederherstellen
	// lassen; die Übung in der CI belegt nur das Verfahren (internal/jobs/restore_probe.go).
	if _, err := z.cron.AddFunc(zeitRestoreProbe, func() { z.fuehreRestoreProbeAus(ctx) }); err != nil {
		slog.Error("Scheduler: Failed to register restore probe job", "fehler", err)
	}
	// Nach einem gescheiterten Lauf probt der Start erneut, sonst stünde die
	// Betriebsbereitschaft nach der Behebung bis zu sieben Tage auf „kritisch", und die
	// Alarm-Mail käme jeden Tag. Nur nach einem Fehlschlag: Ein gesunder Stack soll nicht bei
	// jedem Neustart eine Datenbank anlegen und einspielen.
	go z.probeBeimStartNachFehlschlag(ctx)

	z.cron.Start()
	slog.Info("Scheduler: GDPR, backup, retention, and idempotency cleanup jobs successfully started.")
}

// Stoppe hält den Cron an.
func (z *Zeitplan) Stoppe() {
	z.cron.Stop()
}

// fuehreIdempotenzBereinigungAus löscht die Idempotenz-Schlüssel, die älter als 24 Stunden
// sind, damit die Tabelle nicht ohne Grenze wächst. Ein Scanner wiederholt eine Anfrage nach
// Sekunden oder Minuten; 24 Stunden sind großzügig.
func (z *Zeitplan) fuehreIdempotenzBereinigungAus(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	n, err := repository.LoescheAlteIdempotenzSchluessel(ctx, z.pool)
	if err != nil {
		slog.Error("Scheduler Idempotency Cleanup: Fehler beim Löschen abgelaufener Schlüssel", "fehler", err)
		return
	}
	if n > 0 {
		slog.Info("Scheduler Idempotency Cleanup: abgelaufene Idempotenz-Schlüssel entfernt", "anzahl", n)
	}
}

// fuehreVormerkungsVerfallAus lässt abgelaufene Vormerkungen im Zustand „abholbereit"
// verfallen und teilt das Exemplar dem nächsten Wartenden zu (LasseAbgelaufeneVerfallen). Geliefert
// wird, ob sich dabei etwas geändert hat.
func (z *Zeitplan) fuehreVormerkungsVerfallAus(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	verfallen, neuBereit, err := repository.NewVormerkungsAbfragen(z.pool).LasseAbgelaufeneVerfallen(ctx)
	if err != nil {
		slog.Error("Scheduler Vormerkung-Verfall fehlgeschlagen", "fehler", err)
		return false
	}
	if verfallen == 0 && neuBereit == 0 {
		return false
	}
	slog.Info("Scheduler Vormerkung-Verfall: abgelaufene Abhol-Reservierungen verfallen, Exemplare an den nächsten Wartenden zugeteilt", "verfallen", verfallen, "zugeteilt", neuBereit)
	return true
}

// fuehreNaechtlicheDSGVOAus führt die Läufe der Nacht nach DSGVO nacheinander aus. Sie ist
// eine Methode, damit ein Test dieselbe Folge in derselben Reihenfolge fahren kann wie der
// Cron.
func (z *Zeitplan) fuehreNaechtlicheDSGVOAus(ctx context.Context) {
	z.FuehreBearbeiterAnonymisierungAus(ctx)
	// Erst anonymisieren, dann löschen: Die Löschung trifft nur anonymisierte Zeilen
	// (repository.praedikatAbgaengerLoeschung). In dieser Reihenfolge fallen beide in dieselbe
	// Nacht, die Karenz wird am Stichtag nicht abgeschnitten, und der Wächter der
	// Betriebsbereitschaft sieht nie eine anonymisierte Hülle einen Tag lang als Rückstand.
	z.fuehreSchuelerAnonymisierungAus(ctx)
	z.FuehreAbgaengerLoeschungAus(ctx)
	// Gelöschte Leser nach 180 Tagen im Papierkorb endgültig löschen
	// (cron_dsgvo_papierkorb.go); einen Schüler hat der Lauf davor schon anonymisiert.
	z.fuehrePapierkorbLoeschungAus(ctx)
	// Lesehistorie befristen (cron_dsgvo_lesehistorie.go): trennt abgeschlossene Ausleihen nach
	// der Frist vom Leser. Die Fristen stehen in den Einstellungen.
	z.fuehreLesehistorieBefristungAus(ctx)
	// Erledigte Anliegen befristen (cron_dsgvo_anliegen.go): Wünsche und Meldungen aus dem
	// Portal des Kollegiums tragen Freitext, Klasse und den Namen der Lehrkraft.
	z.fuehreAnliegenBefristungAus(ctx)
	// Erledigte Reservierungen von Klassensätzen befristen (cron_dsgvo_anliegen.go), mit
	// derselben Frist wie die Anliegen.
	z.fuehreKlassensatzBefristungAus(ctx)
	// Quittierte Nachbuch-Meldungen befristen (cron_dsgvo_nachbuch.go): Frist der
	// Lesehistorie, höchstens 30 Tage, denn sie nennen Ausleiher und Vorbesitzer mit Namen.
	z.fuehreNachbuchMeldungenBefristungAus(ctx)
}
