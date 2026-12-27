// Die Sicherung der Offline-Scans als Datei: zum Aufheben, bevor jemand den Browser leert, und
// zurück in die Warteschlange.
import {
	ladeWarteschlange,
	enqueueOfflineAction,
	normalisiereEintrag
} from './offlineWarteschlange.js';
import { localISO } from '../utils/datum.js';

/**
 * Legt die wartenden Vorgänge als Datei zum Herunterladen an; ohne wartende Vorgänge keine.
 * Der Tag im Namen ist der Kalendertag am Arbeitsplatz (localISO): toISOString() nähme UTC und
 * schriebe zwischen Mitternacht und zwei Uhr den Vortag.
 */
export async function exportiereWarteschlange() {
	const q = await ladeWarteschlange();
	if (q.length === 0) return;
	const blob = new Blob([JSON.stringify(q, null, 2)], { type: 'application/json' });
	const url = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = url;
	a.download = `offline_scans_backup_${localISO(new Date())}.json`;
	document.body.appendChild(a);
	a.click();
	a.remove();
	URL.revokeObjectURL(url);
}

/**
 * Spielt eine Sicherung zurück in die lokale Warteschlange; der Abgleich schiebt sie danach zum
 * Server.
 *
 * item.id muss mitwandern: Sie ist der Idempotenz-Schlüssel, den der Server kennt
 * (internal/api/theke/nachbuchen_schluessel.go). Ohne sie buchte dieselbe Datei, zweimal
 * eingespielt, jeden Vorgang zweimal.
 *
 * Sicherungen in Format 1 (`action_type`/`barcode_id`) und Format 2 (`art`/`barcode`, mit
 * Scan-Zeitpunkt) werden gleich behandelt.
 * @param {File} file
 * @param {() => Promise<void>} beiEingereiht auch nach einem Abbruch mittendrin: Was eingereiht ist,
 *   zählt und geht hinaus
 * @returns {Promise<number>} wie viele Vorgänge in der Datei standen
 */
export async function importiereWarteschlange(file, beiEingereiht) {
	try {
		const items = JSON.parse(await file.text());
		if (!Array.isArray(items)) throw new Error('Invalid format');

		// Was schon wartet, bleibt stehen: Die zweite Sicherung eines Rechners trägt die Vorgänge
		// der ersten noch einmal. Ein zweites Einreihen derselben ID wiese IndexedDB ab, und die
		// Datei gälte als unlesbar, obwohl ihre übrigen Vorgänge schon eingereiht sind.
		const wartend = new Set((await ladeWarteschlange()).map((e) => e.id));
		let gelesen = 0;
		try {
			for (const roh of items) {
				const eintrag = normalisiereEintrag(roh);
				if (!eintrag) continue;
				gelesen++;
				if (wartend.has(eintrag.id)) continue;
				// Der Uhr-Anker gilt nur auf der Seite, die gescannt hat (offlineNachbuchPayload.js).
				delete eintrag.mono;
				delete eintrag.ursprung;
				wartend.add(eintrag.id);
				await enqueueOfflineAction(eintrag);
			}
		} finally {
			await beiEingereiht();
		}
		return gelesen;
	} catch (e) {
		console.error(e);
		throw new Error('Die Sicherungsdatei ist nicht lesbar');
	}
}
