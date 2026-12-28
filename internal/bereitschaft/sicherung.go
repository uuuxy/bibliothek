package bereitschaft

import (
	"fmt"
	"time"

	"bibliothek/internal/jobs"
	"bibliothek/internal/pkg/schulzeit"
)

// befundSicherungAus ist der Befund der drei Bereiche der Sicherung, solange die eigene Sicherung
// abgeschaltet ist: kein Mangel, sondern eine Entscheidung der Schule, die sich zurücknehmen lässt.
func befundSicherungAus(bereich, befund string) Befund {
	return Befund{
		Bereich: bereich,
		Stufe:   StufeOK,
		Befund:  befund + " Die eigene Sicherung ist unter Einstellungen → Sicherung abgeschaltet; es gilt die Sicherung des Servers",
	}
}

func pruefeAuslagerung(l Lage) Befund {
	b := Befund{Bereich: "Auslagerung der Backups"}
	if l.SicherungAus {
		return befundSicherungAus(b.Bereich, "Keine Kopie außer Haus.")
	}
	if l.S3Endpunkt != "" && l.S3Zugangsschluessel != "" && l.S3Geheimschluessel != "" && l.S3Bucket != "" {
		b.Stufe = StufeOK
		b.Befund = "Backups werden zusätzlich außer Haus abgelegt: " + l.S3Bucket
		return b
	}
	b.Stufe = StufeKritisch
	b.Befund = "Kein Ziel außer Haus eingerichtet. Der Job überspringt sich still."
	b.Folge = "Alle Backups liegen auf derselben Platte wie die Datenbank. " +
		"Ein Plattenausfall kostet den gesamten Bestand samt aller Sicherungen."
	b.Abhilfe = "S3_ENDPOINT, S3_ACCESS_KEY, S3_SECRET_KEY und S3_BUCKET in der .env setzen und den Stack " +
		"neu starten"
	return b
}

// pruefeRestoreProbe beurteilt das Ergebnis der wöchentlichen Probe (internal/jobs/restore_probe.go).
// Ein Backup, das sich nicht einspielen lässt, ist so viel wert wie keins, und ohne die
// Probe erfährt man es im schlechtesten Moment.
func pruefeRestoreProbe(l Lage, echt bool) Befund {
	b := Befund{Bereich: "Restore-Probe"}
	switch {
	case l.SicherungAus:
		return befundSicherungAus(b.Bereich, "Keine Probe.")
	case !echt:
		b.Stufe = StufeOK
		b.Befund = befundNichtImEchtbetrieb("Keine Restore-Probe", l.Umgebung)
	case l.RestoreProbe == nil:
		b.Stufe = StufeWarnung
		b.Befund = "Noch kein Probelauf verzeichnet"
		b.Folge = "Ob die nächtlichen Backups wiederherstellbar sind, ist unbewiesen"
		b.Abhilfe = "Die Probe läuft jeden Sonntag. Nach dem ersten Lauf verschwindet diese Meldung. " +
			"Bleibt sie über eine Woche stehen, Container-Logs nach 'Restore-Probe' durchsuchen."
	case !l.RestoreProbe.Erfolg:
		b.Stufe = StufeKritisch
		b.Befund = "Die letzte Wiederherstellungs-Probe ist FEHLGESCHLAGEN: " + l.RestoreProbe.Fehler
		b.Folge = "Im Ernstfall ließe sich die Datenbank aus dem jüngsten Backup nicht wiederherstellen"
		b.Abhilfe = "Die Ursache im Befundtext beheben, etwa Schlüssel, Datei oder psql. Nach einem Fehlschlag " +
			"probt der Stack beim nächsten Neustart von selbst erneut, sonst am Sonntag."
	case l.Jetzt.Sub(l.RestoreProbe.Zeitpunkt) > 9*24*time.Hour:
		b.Stufe = StufeKritisch
		b.Befund = fmt.Sprintf("Die letzte erfolgreiche Probe ist %d Tage her. Der Wochenlauf steht still.",
			int(l.Jetzt.Sub(l.RestoreProbe.Zeitpunkt).Hours()/24))
		b.Folge = "Ob die aktuellen Backups wiederherstellbar sind, ist wieder unbewiesen"
		b.Abhilfe = "Container-Logs nach 'Restore-Probe' durchsuchen; läuft der Scheduler?"
	default:
		b.Stufe = StufeOK
		b.Befund = fmt.Sprintf("Probe vom %[3]s: Backup %[1]s mit %[2]d Tabellen erfolgreich wiederhergestellt",
			l.RestoreProbe.BackupDatei, l.RestoreProbe.Tabellen, l.RestoreProbe.Zeitpunkt.In(schulzeit.Zone()).Format("02.01.2006"))
	}
	return b
}

// abhilfeBackupGescheitert gilt für jeden Befund eines Backups, das nicht entstanden ist. Den Grund
// schreibt der Job als Zeile der Stufe ERROR („Backup: …“), und die zeigt das Programm selbst.
const abhilfeBackupGescheitert = "Einstellungen → Fehler im Log: nachsehen, woran das Backup in der Nacht gescheitert ist. " +
	"Steht dort nichts, zeigen die Container-Logs, ob der Job überhaupt lief."

// BereichBackup ist der Name des Bereichs, nach dem auch der Hinweis über jeder Seite fragt, ob er
// ignoriert wird (internal/api/system/backup_stand.go).
const BereichBackup = "Nächtliches Backup"

// pruefeBackupAlter bringt den Zustand des Backups in die Befunde und damit in die tägliche
// Alarm-Mail. Die Schwellen stehen nur in jobs.BackupStatus, damit das Abzeichen im Rahmen
// der Anwendung und der Alarm nicht auseinanderlaufen.
func pruefeBackupAlter(l Lage, echt bool) Befund {
	b := Befund{Bereich: BereichBackup}
	if l.SicherungAus {
		return befundSicherungAus(b.Bereich, "Keine Nachtsicherung.")
	}
	if !echt {
		b.Stufe = StufeOK
		b.Befund = befundNichtImEchtbetrieb("Kein Backup-Betrieb", l.Umgebung)
		return b
	}
	switch jobs.BackupStatus(l.BackupSchluesselGesetzt, l.BackupSchluesselSchwach, l.LetztesBackup, l.Jetzt) {
	case "critical":
		b.Stufe = StufeKritisch
		switch {
		case !l.BackupSchluesselGesetzt:
			b.Befund = "BACKUP_ENCRYPTION_KEY fehlt. Der nächtliche Job überspringt sich still."
			b.Folge = "Es entsteht KEIN Backup. Ein Datenbankschaden kostet den gesamten Bestand."
			b.Abhilfe = "BACKUP_ENCRYPTION_KEY mit mindestens 32 Zeichen in der .env setzen und den Schlüssel getrennt verwahren"
		case l.LetztesBackup == nil:
			b.Befund = "Noch nie ein Backup geschrieben"
			b.Folge = "Ein Datenbankschaden kostet den gesamten Bestand"
			b.Abhilfe = abhilfeBackupGescheitert
		default:
			b.Befund = fmt.Sprintf("Letztes Backup vor %s, mehr als %d Stunden alt",
				stundenText(l.Jetzt.Sub(*l.LetztesBackup)), int(jobs.BackupKritischAlter.Hours()))
			b.Folge = "Der Datenverlust-Puffer ist aufgebraucht; der Job steht offenbar still"
			b.Abhilfe = abhilfeBackupGescheitert
		}
	case "warning":
		b.Stufe = StufeWarnung
		if l.LetztesBackup != nil && l.Jetzt.Sub(*l.LetztesBackup) > jobs.BackupWarnAlter {
			b.Befund = fmt.Sprintf("Letztes Backup vor %s. Mindestens ein Lauf wurde verpasst.",
				stundenText(l.Jetzt.Sub(*l.LetztesBackup)))
			b.Folge = "Bleibt es dabei, ist der Datenverlust-Puffer in Kürze aufgebraucht"
			b.Abhilfe = abhilfeBackupGescheitert
		} else {
			b.Befund = "BACKUP_ENCRYPTION_KEY hat weniger als 32 Zeichen"
			b.Folge = "Auch die scrypt-Ableitung rettet eine kurze Passphrase nicht. Eine entwendete Backup-Datei wäre offline durchprobierbar."
			b.Abhilfe = "Einen Schlüssel mit mindestens 32 Zeichen setzen"
		}
	default:
		b.Stufe = StufeOK
		b.Befund = fmt.Sprintf("Letztes Backup vor %s", stundenText(l.Jetzt.Sub(*l.LetztesBackup)))
	}
	return b
}

// stundenText nennt das Alter einer Sicherung in ganzen Stunden, bei einer Stunde in der
// Einzahl.
func stundenText(alter time.Duration) string {
	if h := int(alter.Hours()); h != 1 {
		return fmt.Sprintf("%d Stunden", h)
	}
	return "1 Stunde"
}
