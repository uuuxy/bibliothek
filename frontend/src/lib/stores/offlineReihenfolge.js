// Die Reihenfolge an der Theke: Was auf diesem Rechner wartet, geht vor dem nächsten Scan hinaus.
// Überholte die Rückgabe am Netz die wartende Ausleihe desselben Buchs, bliebe sie ohne Wirkung, und
// das Buch stünde danach bei einem Kind, das es abgegeben hat.

import { offlineSync } from './offlineSync.svelte.js';
import { ladeWarteschlange } from './offlineWarteschlange.js';
import { buchBarcodes } from './buchBarcodes.svelte.js';
import { ordneScanEin } from '../utils/scanEinordnen.js';

/**
 * Schickt, was wartet, und sagt, ob sich der Scan dahinter einreiht: wenn der Server nicht erreicht
 * wurde oder noch eine Buchung desselben Buchs offen ist. Andere Scans hält ein Eintrag nicht auf,
 * den der Server nicht annimmt; sonst stünde die Theke, bis ihn jemand klärt.
 * @param {string} scan der rohe Scan
 * @returns {Promise<boolean>}
 */
export async function mussInWarteschlange(scan) {
	if (!(await offlineSync.starteAbgleich())) return true;
	if (offlineSync.wartendeAnzahl === 0 || offlineSync.abgelehnt) return false;
	const { nummer } = ordneScanEin(scan, buchBarcodes.istBuch);
	const rest = await ladeWarteschlange().catch(() => []);
	return rest.some((e) => e.barcode === nummer);
}
