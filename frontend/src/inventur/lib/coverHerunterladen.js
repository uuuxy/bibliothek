import { bestaetigen } from '../../lib/stores/bestaetigung.svelte.js';
import { fehlertext } from '../../lib/utils/fehlertext.js';
import { formatZahl } from '../../lib/utils/format.js';
import { holeExterneCover, retryExterneCover } from './admin_api.js';
import { melde } from './store.svelte.js';

/**
 * „Cover herunterladen“ in der Titel-Verwaltung: Cover, die noch aus dem Netz kommen, legt der
 * Server nach einer Rückfrage selbst ab. Danach nennt eine Meldung, was daraus wurde.
 * @param {() => Promise<unknown>} ladeListe lädt die Titelliste neu
 */
export async function ladeCoverHerunter(ladeListe) {
	try {
		const externe = await holeExterneCover();
		if (!externe.length) {
			melde('Keine externen Cover mehr vorhanden', 'info');
			return;
		}
		if (
			!(await bestaetigen({
				titel: `${formatZahl(externe.length)} Cover aus dem Netz herunterladen?`,
				aktion: 'Herunterladen'
			}))
		)
			return;

		const ids = externe.map((/** @type {any} */ b) => b.id);
		const ergebnis = await retryExterneCover(ids);
		await ladeListe();
		melde(
			`Cover heruntergeladen: ${formatZahl(ergebnis.updated)} gespeichert, ${formatZahl(ergebnis.skipped)} übersprungen, ${formatZahl(ergebnis.failed)} Fehler`,
			'info'
		);
	} catch (err) {
		melde(fehlertext(err), 'error');
	}
}
