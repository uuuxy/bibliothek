import { apiFetch } from '../apiFetch.js';
import { backupMessage, backupHint } from '../components/system/backupStatusText.js';

/**
 * Backup-Wächter: der nächtliche Job überspringt sich still, wenn
 * BACKUP_ENCRYPTION_KEY fehlt. Der Status wird an zwei Stellen gebraucht —
 * als ruhige Bestätigungszeile im Seitenleiste-Fuß und, bei Handlungsbedarf, als
 * Alert über dem Inhalt. Beide lesen aus diesem Store, damit der Endpunkt
 * einmal pro Sitzung abgefragt wird und nicht zweimal.
 */
export const backupStatus = new (class {
	/** @type {import('../components/system/backupStatusText.js').BackupStatus | null} */
	data = $state(null);

	#loading = false;
	/** Zählt die Abrufe: Es gilt der jüngste, auch wenn der davor später antwortet. */
	#abruf = 0;

	/** Lädt einmalig; weitere Aufrufe sind wirkungslos. */
	async load() {
		if (this.data || this.#loading) return;
		this.#loading = true;
		try {
			await this.#hole();
		} catch {
			/* Netzfehler: kein Badge statt falscher Entwarnung */
		} finally {
			this.#loading = false;
		}
	}

	/** Lädt neu, nachdem jemand die Sicherung umgeschaltet oder einen Punkt ignoriert hat. */
	async aktualisiere() {
		try {
			await this.#hole();
		} catch {
			/* Netzfehler: Der bisherige Stand bleibt stehen */
		}
	}

	async #hole() {
		const meiner = ++this.#abruf;
		const res = await apiFetch('/api/admin/system/backup-status');
		if (res.ok) {
			const daten = await res.json();
			if (meiner === this.#abruf) this.data = daten;
		}
	}

	/** Handlungsbedarf — der Alert erscheint nur dafür. */
	get needsAction() {
		// "aus": Die Schule hat die eigene Sicherung abgeschaltet (Einstellungen → Sicherung).
		// "ignoriert": Sie kennt den Mangel und ignoriert ihn in der Betriebsbereitschaft.
		return !!this.data && !['ok', 'aus', 'ignoriert'].includes(this.data.status);
	}

	get message() {
		return backupMessage(this.data);
	}

	get hint() {
		return backupHint(this.data);
	}
})();
