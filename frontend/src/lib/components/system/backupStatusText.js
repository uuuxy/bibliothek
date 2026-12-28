/**
 * Textaufbereitung für den Backup-Wächter — bewusst ein reines Modul ohne Reaktivität:
 * Meldung und Handlungsanweisung sind eine Funktion des Status, nichts weiter. Damit
 * bleiben die Date-Instanzen hier lokal und kurzlebig (im .svelte.js-Store würden sie
 * gegen svelte/prefer-svelte-reactivity laufen), und die Formatierung ist für sich testbar.
 *
 * @typedef {{ last_backup_at: string | null, encryption_key_set: boolean, encryption_key_weak?: boolean, status: 'ok'|'warning'|'critical'|'aus'|'ignoriert' }} BackupStatus
 */
import { formatDatum, anzahlText } from '../../utils/format.js';

/**
 * Kurzmeldung: im ok-Fall der Zeitpunkt, sonst was fehlt.
 * @param {BackupStatus | null} s
 * @returns {string}
 */
export function backupMessage(s) {
	if (!s) return '';
	// Abgeschaltet (Einstellungen → Sicherung): Ein fehlender Schlüssel ist dann gewollt.
	if (s.status === 'aus') return 'Eigene Sicherung aus';
	if (!s.encryption_key_set) return 'Backup-Verschlüsselungs-Key fehlt';
	if (!s.last_backup_at) return 'Noch kein Backup vorhanden';
	// Nur melden, wenn die Sicherungen ansonsten laufen — steht der Job still, ist das
	// die dringendere Nachricht und sie hat Vorrang (Alters-Zweige weiter unten).
	if (s.encryption_key_weak && s.status === 'warning') return 'Backup-Schlüssel zu kurz';

	const lastMs = Date.parse(s.last_backup_at);
	if (Number.isNaN(lastMs)) return 'Backup-Zeitpunkt unlesbar';
	const last = new Date(lastMs);

	if (s.status === 'ok') {
		const zeit = last.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' });
		const heute = new Date().toDateString() === last.toDateString();
		return heute ? `Letztes Backup: heute ${zeit}` : `Letztes Backup: ${formatDatum(last)} ${zeit}`;
	}

	const ageH = (Date.now() - lastMs) / 3600000;
	const tage = Math.floor(ageH / 24);
	if (tage < 1) {
		return `Letztes Backup vor ${anzahlText(Math.round(ageH), 'Stunde', 'Stunden')}`;
	}
	const dauer = tage === 1 ? 'über 1 Tag' : `${tage} Tagen`;
	return `Seit ${dauer} kein Backup`;
}

/**
 * Handlungsanweisung. Ein Alert ohne Weg zur Behebung ist eine Sackgasse — deshalb
 * trägt jede Meldung ihren eigenen nächsten Schritt.
 * @param {BackupStatus | null} s
 * @returns {string}
 */
export function backupHint(s) {
	if (!s || s.status === 'aus') return '';
	if (!s.encryption_key_set)
		return 'Ohne Schlüssel überspringt der nächtliche Job jedes Backup. BACKUP_ENCRYPTION_KEY in der Datei .env auf dem Server setzen, mindestens 32 Zeichen.';
	if (!s.last_backup_at)
		return 'Es liegt noch kein Sicherungsstand vor. Was zu prüfen ist, steht unter Einstellungen → Betriebsbereitschaft.';
	if (s.encryption_key_weak && s.status === 'warning')
		return 'Die Sicherungen laufen, sind aber mit einer kurzen Passphrase verschlüsselt und dadurch leichter zu knacken. Einen längeren Schlüssel mit mindestens 32 Zeichen in der Datei .env auf dem Server setzen; bereits erstellte Backups bleiben mit dem alten Schlüssel lesbar.';
	return 'Der nächtliche Job läuft nicht wie erwartet. Stand und Konfiguration unter Einstellungen → Betriebsbereitschaft prüfen.';
}
