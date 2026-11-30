import { abonniereNeuladen } from '../../liveEvents.js';

/**
 * Lädt die offene Leserakte still neu, sobald sich an den Ausleihen dieses Lesers etwas ändert, und nach
 * einem Abriss der Leitung. Sonst stünde ein an einem anderen Platz zurückgegebenes Buch hier weiter als
 * überfällig. Eine Änderung ohne Leser betrifft mehrere (eine Klasse, einen Mahnlauf) und gilt jeder
 * offenen Akte. Theke und Leserdatei öffnen dieselbe Akte und hören deshalb auf dieselbe Weise zu;
 * solange die Maske „Stammdaten bearbeiten" offen ist, wartet das Neuladen (useLeserakte, ladeAkte).
 * @param {() => string | undefined} offeneId Kennung des Lesers, dessen Akte offen ist
 * @param {() => unknown} ladeNeu lädt still neu und liefert, ob die Antwort kam
 * @returns {() => void} Abmeldung
 */
export function ladeAkteBeiAenderung(offeneId, ladeNeu) {
	return abonniereNeuladen(
		'action',
		() => (offeneId() ? ladeNeu() : true),
		(e) => {
			const { event, student_id: leser } = JSON.parse(e.data);
			return leser ? leser === offeneId() : event === 'aenderung';
		}
	);
}
