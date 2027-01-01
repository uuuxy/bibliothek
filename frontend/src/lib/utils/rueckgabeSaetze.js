// Was die Ausleihe und die Seite „Anfragen“ (components/anfragen/anfragenScan.js) nach einer Rückgabe sagen.

import { leserMitKlasse } from '../components/leser/leserArt.js';

/**
 * @param {string} titel
 * @param {any} [leser] bei wem das Buch war; ohne, wenn seine Akte daneben steht oder niemand es hatte
 */
export const rueckgabeSatz = (titel, leser) =>
	leser
		? `„${titel}“ zurückgegeben, war bei ${leserMitKlasse(leser)}`
		: `„${titel}“ erfolgreich zurückgegeben`;

/**
 * Die Rückkehr eines abgeschriebenen Buches: `message` sagt, was der Server erledigt hat (Erfolg),
 * `aufsicht_informieren`, was ein Mensch noch tun muss (Warnung).
 * @param {any} daten Antwort von POST /api/action
 */
export const rueckkehrTeile = (daten) => [
	{ text: daten.message, typ: /** @type {const} */ ('success') },
	{ text: daten.aufsicht_informieren, typ: /** @type {const} */ ('warning') }
];
